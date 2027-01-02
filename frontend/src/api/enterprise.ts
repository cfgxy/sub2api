import axios, { type AxiosError, type InternalAxiosRequestConfig } from 'axios'

declare module 'axios' {
  interface AxiosRequestConfig {
    // 显式声明「自行处理加载失败」的调用点：source-unavailable 状态豁免全局会话状态页跳转，默认 false/未设置时行为不变
    enterpriseSuppressUnavailableRedirect?: boolean
    enterprisePublicBrandProbe?: boolean
  }
}
import { getAPIBaseURL } from './url'
import type {
  EmployeeCreateInput,
  EmployeeUpdateInput,
  EnterpriseBrand,
  EnterpriseBrandAsset,
  EnterpriseBrandSlot,
  EnterpriseBrandUpdate,
  EnterpriseAllocationListResult,
  EnterpriseBalanceAllocation,
  EnterpriseBalanceAllocations,
  EnterpriseAllocationPolicy,
  EnterpriseAllocationSummary,
  EnterpriseDepartment,
  EnterpriseDepartmentDeletionImpact,
  EnterpriseEmployee,
  EnterpriseEmployeeDetail,
  EnterpriseEmployeeKey,
  EnterpriseEmployeeKeyMutationResult,
  EnterpriseEmployeeHome,
  EnterpriseEmployeeUsageRecord,
  EnterpriseEmployeeUsagePage,
  EnterpriseEmployeeUsageTrendPoint,
  EnterpriseKeySummary,
  EnterprisePrincipal,
  EnterprisePaginated,
  EnterpriseSession,
  EnterpriseTokenPair,
  EnterpriseWorkbenchAuditEvent,
  EnterpriseWorkbenchSummary,
  EnterpriseWorkbenchUsageRow,
} from '@/types/enterprise'

const ACCESS_KEY = 'enterprise_access_token'
const REFRESH_KEY = 'enterprise_refresh_token'
const PRINCIPAL_KEY = 'enterprise_principal'
const enterpriseKeyMutationPrefix = 'sub2api:enterprise:key-mutation:'
const adminEmployeeKeyMutationPrefix = 'sub2api:enterprise:admin-key-mutation:'
let refreshPromise: Promise<EnterpriseTokenPair> | null = null
const sessionListeners = new Set<(pair: EnterpriseTokenPair) => void>()
const enterpriseKeyMutationKeys = new Map<string, string>()

export type EnterpriseSessionState =
  | 'session-expired'
  | 'employee-disabled'
  | 'enterprise-disabled'
  | 'source-unavailable'
  | 'forbidden'
  | 'not-found'
  | 'cross-enterprise'

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

export function enterpriseSessionStateForError(error: unknown): EnterpriseSessionState | null {
  if (!isRecord(error)) return null
  const response = isRecord(error.response) ? error.response : null
  const responseData = response && isRecord(response.data) ? response.data : null
  const data = responseData || (isRecord(error) ? error : null)
  const reason = typeof data?.reason === 'string' ? data.reason : ''
  if (reason === 'ENTERPRISE_HOST_MISMATCH') return 'cross-enterprise'
  if (reason === 'ENTERPRISE_DISABLED') return 'enterprise-disabled'
  if (reason === 'ENTERPRISE_PRINCIPAL_INACTIVE') return 'employee-disabled'
  if (reason === 'ENTERPRISE_KEY_NOT_FOUND') return null
  if (reason === 'INVALID_CREDENTIALS') return null

  const status = typeof response?.status === 'number' ? response.status : 0
  if (status === 401) return 'session-expired'
  if (status === 403) return 'forbidden'
  if (status === 404) return 'not-found'
  if (status >= 500) return 'source-unavailable'
  if (status === 0 && axios.isAxiosError(error) && !response) return 'source-unavailable'
  return null
}

// 身份/权限/会话类状态（401/403/404 与三个 ENTERPRISE_* reason）始终跳转全局会话状态页；
// 仅 source-unavailable（5xx/传输故障）可被调用方显式声明「自行处理加载失败」而豁免，默认行为不变。
export function shouldRedirectForEnterpriseSessionState(
  state: EnterpriseSessionState | null,
  requestConfig?: { enterpriseSuppressUnavailableRedirect?: boolean },
): boolean {
  if (!state) return false
  if (state === 'source-unavailable' && requestConfig?.enterpriseSuppressUnavailableRedirect) return false
  return true
}

export function onEnterpriseAuthSession(listener: (pair: EnterpriseTokenPair) => void) {
  sessionListeners.add(listener)
  return () => sessionListeners.delete(listener)
}

export function syncEnterpriseAuthSession(pair: EnterpriseTokenPair) {
  if (!sameEnterprisePrincipal(readStoredEnterprisePrincipal(), pair.principal)) clearEnterpriseKeyMutationRetryState()
  localStorage.setItem(ACCESS_KEY, pair.access_token)
  localStorage.setItem(REFRESH_KEY, pair.refresh_token)
  localStorage.setItem(PRINCIPAL_KEY, JSON.stringify(pair.principal))
  sessionListeners.forEach((listener) => listener(pair))
}

export const enterpriseClient = axios.create({
  baseURL: getAPIBaseURL(),
  timeout: 30000,
  headers: { 'Content-Type': 'application/json' },
})

enterpriseClient.interceptors.request.use((config) => {
  if (config.enterprisePublicBrandProbe) return config
  const token = localStorage.getItem(ACCESS_KEY)
  if (token && config.headers) config.headers.Authorization = `Bearer ${token}`
  return config
})

enterpriseClient.interceptors.response.use(
  (response) => {
    if (response.data && typeof response.data === 'object' && 'code' in response.data) {
      if (response.data.code !== 0) return Promise.reject(response.data)
      response.data = response.data.data
    }
    return response
  },
  async (error: AxiosError) => {
    const request = error.config as (InternalAxiosRequestConfig & { _enterpriseRetry?: boolean }) | undefined
    if (request?.enterprisePublicBrandProbe) return Promise.reject(error)
    const refreshToken = localStorage.getItem(REFRESH_KEY)
    const isAuthRequest = request?.url?.includes('/enterprise/auth/')
    const isCredentialRejection = isRecord(error.response?.data) && (error.response?.data as Record<string, unknown>).reason === 'INVALID_CREDENTIALS'
    if (error.response?.status === 401 && request && !request._enterpriseRetry && refreshToken && !isAuthRequest && !isCredentialRejection) {
      request._enterpriseRetry = true
      refreshPromise ||= enterpriseAPI.refresh(refreshToken).finally(() => { refreshPromise = null })
      try {
        const pair = await refreshPromise
        syncEnterpriseAuthSession(pair)
        request.headers.Authorization = `Bearer ${pair.access_token}`
        return enterpriseClient(request)
      } catch {
        clearEnterpriseKeyMutationRetryState()
        localStorage.removeItem(ACCESS_KEY)
        localStorage.removeItem(REFRESH_KEY)
        localStorage.removeItem(PRINCIPAL_KEY)
        if (!window.location.pathname.startsWith('/enterprise/login')) window.location.href = '/enterprise/login'
      }
    }
    const data = error.response?.data as Record<string, unknown> | undefined
    const status = error.response?.status ?? 0
    const state = enterpriseSessionStateForError(error)
    if (!isAuthRequest && shouldRedirectForEnterpriseSessionState(state, request) && typeof window !== 'undefined' && !window.location.pathname.startsWith('/enterprise/session-states')) {
      window.location.href = `/enterprise/session-states?state=${state}`
    }
    return Promise.reject({
      status,
      code: data?.code,
      reason: data?.reason,
      message: data?.message || error.message,
      metadata: isRecord(data?.metadata) ? data.metadata : undefined,
    })
  },
)

const data = <T>(request: Promise<{ data: T }>) => request.then((response) => response.data)
type EnterpriseReadOptions = { suppressUnavailableRedirect?: boolean }
const suppressUnavailable = (options?: EnterpriseReadOptions) => (options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : undefined)
const newIdempotencyKey = () => globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`
type EnterpriseKeyMutationOperation = 'create' | 'disable' | 'rotate'
type AdminEmployeeKeyMutationOperation = 'create' | 'rotate' | 'revoke'

function readStoredEnterprisePrincipal(): EnterprisePrincipal | null {
  try {
    const raw = globalThis.localStorage?.getItem(PRINCIPAL_KEY)
    if (!raw) return null
    const principal: unknown = JSON.parse(raw)
    if (typeof principal !== 'object' || principal === null) return null
    const candidate = principal as Partial<EnterprisePrincipal>
    if (
      typeof candidate.enterprise_id !== 'number'
      || !Number.isSafeInteger(candidate.enterprise_id)
      || candidate.enterprise_id <= 0
      || typeof candidate.principal_id !== 'number'
      || !Number.isSafeInteger(candidate.principal_id)
      || candidate.principal_id <= 0
      || !(
        (candidate.principal_type === 'employee' && candidate.role === 'enterprise_employee')
        || (candidate.principal_type === 'admin' && candidate.role === 'enterprise_admin')
      )
    ) return null
    return candidate as EnterprisePrincipal
  } catch {
    return null
  }
}

function readEnterprisePrincipal(): EnterprisePrincipal | null {
  const principal = readStoredEnterprisePrincipal()
  return principal?.principal_type === 'employee' && principal.role === 'enterprise_employee' ? principal : null
}

function readEnterpriseAdminPrincipal(): EnterprisePrincipal | null {
  const principal = readStoredEnterprisePrincipal()
  return principal?.principal_type === 'admin' && principal.role === 'enterprise_admin' ? principal : null
}

function sameEnterprisePrincipal(previous: EnterprisePrincipal | null, next: EnterprisePrincipal): boolean {
  return previous?.enterprise_id === next.enterprise_id
    && previous.principal_id === next.principal_id
    && previous.principal_type === next.principal_type
    && previous.role === next.role
}

function enterpriseKeyMutationScope(operation: EnterpriseKeyMutationOperation, expectedAPIKeyID = 0): string | null {
  const principal = readEnterprisePrincipal()
  if (!principal || (operation !== 'create' && (!Number.isSafeInteger(expectedAPIKeyID) || expectedAPIKeyID <= 0))) return null
  return `${enterpriseKeyMutationPrefix}${principal.enterprise_id}:${principal.principal_id}:${operation}:${expectedAPIKeyID}`
}

function adminEmployeeKeyMutationScope(
  employeeID: number,
  operation: AdminEmployeeKeyMutationOperation,
  expectedAPIKeyID = 0,
): string | null {
  const principal = readEnterpriseAdminPrincipal()
  if (
    !principal
    || !Number.isSafeInteger(employeeID)
    || employeeID <= 0
    || (operation !== 'create' && (!Number.isSafeInteger(expectedAPIKeyID) || expectedAPIKeyID <= 0))
  ) return null
  return `${adminEmployeeKeyMutationPrefix}${principal.enterprise_id}:${principal.principal_id}:${employeeID}:${operation}:${expectedAPIKeyID}`
}

function readEnterpriseKeyMutationKey(scope: string): string | null {
  try {
    return enterpriseKeyMutationKeys.get(scope) ?? globalThis.sessionStorage?.getItem(scope) ?? null
  } catch {
    return enterpriseKeyMutationKeys.get(scope) ?? null
  }
}

function storeEnterpriseKeyMutationKey(scope: string, key: string | null): void {
  if (key) enterpriseKeyMutationKeys.set(scope, key)
  else enterpriseKeyMutationKeys.delete(scope)
  try {
    if (key) globalThis.sessionStorage?.setItem(scope, key)
    else globalThis.sessionStorage?.removeItem(scope)
  } catch {
    // 存储不可用时仍在当前页面生命周期内保留重试键。
  }
}

export function clearEnterpriseKeyMutationRetryState(): void {
  enterpriseKeyMutationKeys.clear()
  try {
    const keys = Array.from({ length: globalThis.sessionStorage?.length ?? 0 }, (_, index) => globalThis.sessionStorage?.key(index))
    for (const key of keys) {
      if (key?.startsWith(enterpriseKeyMutationPrefix) || key?.startsWith(adminEmployeeKeyMutationPrefix)) {
        globalThis.sessionStorage?.removeItem(key)
      }
    }
  } catch {
    // sessionStorage 不可用时内存状态已清理。
  }
}

export function isEnterpriseEmployeeVersionConflict(error: unknown): boolean {
  if (typeof error !== 'object' || error === null) return false
  const candidate = error as { reason?: unknown }
  return candidate.reason === 'EMPLOYEE_VERSION_CONFLICT'
}

export function isEnterpriseEmployeeDepartmentInvalid(error: unknown): boolean {
  if (typeof error !== 'object' || error === null) return false
  const candidate = error as { reason?: unknown }
  return candidate.reason === 'ENTERPRISE_EMPLOYEE_DEPARTMENT_INVALID'
}

export function isEnterpriseKeyMutationStateConflict(error: unknown): boolean {
	if (typeof error !== 'object' || error === null) return false
	const candidate = error as { status?: unknown; code?: unknown; reason?: unknown }
	if (candidate.reason === 'ENTERPRISE_KEY_VERSION_CONFLICT'
		|| candidate.reason === 'ENTERPRISE_KEY_ALREADY_ACTIVE'
		|| candidate.reason === 'ENTERPRISE_KEY_NOT_FOUND') return true
	return candidate.status === 404 || candidate.status === 409 || candidate.code === 404 || candidate.code === 409
}

async function withEnterpriseKeyMutation<T>(
  operation: EnterpriseKeyMutationOperation,
  expectedAPIKeyID: number,
  request: (idempotencyKey: string) => Promise<T>,
): Promise<T> {
  const scope = enterpriseKeyMutationScope(operation, expectedAPIKeyID)
  if (!scope) throw new Error('authenticated enterprise employee is required for API key mutation')
  const idempotencyKey = readEnterpriseKeyMutationKey(scope) ?? newIdempotencyKey()
  storeEnterpriseKeyMutationKey(scope, idempotencyKey)
	try {
		const result = await request(idempotencyKey)
		storeEnterpriseKeyMutationKey(scope, null)
		return result
	} catch (error) {
		if (isEnterpriseKeyMutationStateConflict(error)) storeEnterpriseKeyMutationKey(scope, null)
		throw error
	}
}

async function withAdminEmployeeKeyMutation<T>(
  employeeID: number,
  operation: AdminEmployeeKeyMutationOperation,
  expectedAPIKeyID: number,
  request: (idempotencyKey: string) => Promise<T>,
): Promise<T> {
  const scope = adminEmployeeKeyMutationScope(employeeID, operation, expectedAPIKeyID)
  if (!scope) throw new Error('authenticated enterprise administrator and active employee target are required for API key mutation')
  const idempotencyKey = readEnterpriseKeyMutationKey(scope) ?? newIdempotencyKey()
  storeEnterpriseKeyMutationKey(scope, idempotencyKey)
  try {
    const result = await request(idempotencyKey)
    storeEnterpriseKeyMutationKey(scope, null)
    return result
  } catch (error) {
    if (isEnterpriseKeyMutationStateConflict(error)) storeEnterpriseKeyMutationKey(scope, null)
    throw error
  }
}

const idempotencyHeaders = (idempotencyKey: string) => ({ headers: { 'Idempotency-Key': idempotencyKey } })

export interface EnterpriseGuideModel {
  id: string
  platform: string
}

export async function fetchEnterpriseGuideModels(signal?: AbortSignal): Promise<EnterpriseGuideModel[]> {
  const payload: unknown = await data<unknown>(enterpriseClient.get('/enterprise/guide/models', {
    signal,
    enterpriseSuppressUnavailableRedirect: true,
  }))
  if (!isRecord(payload) || !Array.isArray(payload.data)) {
    throw { status: 502, reason: 'ENTERPRISE_GUIDE_MODEL_RESPONSE_INVALID', message: 'Model response is invalid' }
  }
  return payload.data.flatMap((item): EnterpriseGuideModel[] => {
    if (!isRecord(item) || typeof item.id !== 'string' || typeof item.platform !== 'string') return []
    const id = item.id.trim()
    return id ? [{ id, platform: item.platform.trim() }] : []
  })
}

export const enterpriseAPI = {
  getBrand: () => data<EnterpriseBrand>(enterpriseClient.get('/enterprise/brand', { enterprisePublicBrandProbe: true })),
  login: (input: { email: string; password: string }) => data<EnterpriseTokenPair>(enterpriseClient.post('/enterprise/auth/login', input)),
  refresh: (refresh_token: string) => data<EnterpriseTokenPair>(enterpriseClient.post('/enterprise/auth/refresh', { refresh_token })),
  logout: (refresh_token: string) => data<{ success: boolean }>(enterpriseClient.post('/enterprise/auth/logout', { refresh_token })),
  forgotPassword: (email: string) => data<{ success: boolean }>(enterpriseClient.post('/enterprise/auth/forgot-password', { email })),
  resetPassword: (token: string, password: string) => data<{ success: boolean }>(enterpriseClient.post('/enterprise/auth/reset-password', { token, password })),
  changeInitialPassword: (new_password: string) => data<{ success: boolean }>(enterpriseClient.post('/enterprise/password/first-change', { new_password })),
  changePassword: (current_password: string, new_password: string, options?: EnterpriseReadOptions) => data<{ success: boolean }>(enterpriseClient.post('/enterprise/password/change', { current_password, new_password }, suppressUnavailable(options))),
  listSessions: (options?: EnterpriseReadOptions) => data<EnterpriseSession[]>(enterpriseClient.get('/enterprise/sessions', suppressUnavailable(options))),
  revokeSession: (id: string) => data<{ success: boolean }>(enterpriseClient.delete(`/enterprise/sessions/${id}`)),
  revokeAllSessions: () => data<{ success: boolean }>(enterpriseClient.delete('/enterprise/sessions')),
  getCurrentKey: (options?: EnterpriseReadOptions) => data<EnterpriseEmployeeKey | null>(enterpriseClient.get('/enterprise/keys/current', suppressUnavailable(options))),
  getEmployeeHome: (options?: EnterpriseReadOptions) => data<EnterpriseEmployeeHome>(enterpriseClient.get('/enterprise/home', suppressUnavailable(options))),
  getEmployeeUsage: (options?: EnterpriseReadOptions) => data<EnterpriseEmployeeUsagePage>(enterpriseClient.get('/enterprise/usage/me', suppressUnavailable(options))),
  listEmployeeUsage: (params?: { start_at?: string; end_at?: string; page?: number; page_size?: number }, options?: { suppressUnavailableRedirect?: boolean }) =>
    data<EnterprisePaginated<EnterpriseEmployeeUsageRecord>>(enterpriseClient.get('/enterprise/usage/me/details', { params, ...(options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : {}) })),
  getEmployeeUsageTrend: (params?: { start_at?: string; end_at?: string }, options?: EnterpriseReadOptions) =>
    data<EnterpriseEmployeeUsageTrendPoint[]>(enterpriseClient.get('/enterprise/usage/me/trend', { params, ...(suppressUnavailable(options) ?? {}) })),
  getEmployeeProfile: (options?: EnterpriseReadOptions) => data<EnterpriseEmployee>(enterpriseClient.get('/enterprise/profile', suppressUnavailable(options))),
  getAllocationPolicy: (enterpriseId: number, options?: EnterpriseReadOptions) => data<EnterpriseAllocationPolicy>(enterpriseClient.get('/enterprise/subscriptions/allocation-policy', { params: { enterprise_id: enterpriseId }, ...(suppressUnavailable(options) ?? {}) })),
  updateAllocationPolicy: (input: EnterpriseAllocationPolicy) => data<EnterpriseAllocationPolicy>(enterpriseClient.put('/enterprise/subscriptions/allocation-policy', input)),
  listBalanceAllocations: (enterpriseId: number) => data<EnterpriseBalanceAllocations>(enterpriseClient.get('/enterprise/balance/allocations', { params: { enterprise_id: enterpriseId }, ...suppressUnavailable({ suppressUnavailableRedirect: true }) })),
  setBalanceAllocation: (employeeId: number, input: { enterprise_id: number; credit: string; expected_version: number; reason: string }) => data<EnterpriseBalanceAllocation>(enterpriseClient.put(`/enterprise/balance/allocations/${employeeId}`, input, suppressUnavailable({ suppressUnavailableRedirect: true }))),
  setAllocation: (subscriptionId: number, employeeId: number, input: { enterprise_id: number; window_type: 'week'; window_anchor: string; credit: string; expected_version: number; reason: string }) => data<{ id: number; version: number }>(enterpriseClient.put(`/enterprise/subscriptions/${subscriptionId}/allocations/${employeeId}`, input)),
  getAllocationSummary: (subscriptionId: number, employeeId: number, params: { enterprise_id: number; window_type: 'week'; window_anchor: string }, options?: EnterpriseReadOptions) => data<EnterpriseAllocationSummary>(enterpriseClient.get(`/enterprise/subscriptions/${subscriptionId}/allocations/${employeeId}`, { params, ...(suppressUnavailable(options) ?? {}) })),
  listSubscriptionAllocations: (subscriptionId: number, params: { enterprise_id: number; window_type: 'week'; window_anchor: string }, options?: { suppressUnavailableRedirect?: boolean }) => data<EnterpriseAllocationListResult>(enterpriseClient.get(`/enterprise/subscriptions/${subscriptionId}/allocations`, { params, ...(options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : {}) })),
  createKey: () => withEnterpriseKeyMutation('create', 0, (idempotencyKey) => data<EnterpriseEmployeeKeyMutationResult>(
    enterpriseClient.post('/enterprise/keys', undefined, idempotencyHeaders(idempotencyKey)),
  )),
  disableKey: (expected_api_key_id: number) => withEnterpriseKeyMutation('disable', expected_api_key_id, (idempotencyKey) => data<EnterpriseEmployeeKeyMutationResult>(
    enterpriseClient.post('/enterprise/keys/disable', { expected_api_key_id }, idempotencyHeaders(idempotencyKey)),
  )),
  rotateKey: (expected_api_key_id: number) => withEnterpriseKeyMutation('rotate', expected_api_key_id, (idempotencyKey) => data<EnterpriseEmployeeKeyMutationResult>(
    enterpriseClient.post('/enterprise/keys/rotate', { expected_api_key_id }, idempotencyHeaders(idempotencyKey)),
  )),
  listDepartments: (options?: { suppressUnavailableRedirect?: boolean }) => data<EnterpriseDepartment[]>(enterpriseClient.get('/enterprise/admin/departments', options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : undefined)),
  createDepartment: (name: string) => data<EnterpriseDepartment>(enterpriseClient.post('/enterprise/admin/departments', { name })),
  deleteDepartment: (id: number) => data<{ success: boolean }>(enterpriseClient.delete(`/enterprise/admin/departments/${id}`)),
  getDepartmentDeletionImpact: (id: number) => data<EnterpriseDepartmentDeletionImpact>(enterpriseClient.get(`/enterprise/admin/departments/${id}/deletion-impact`)),
  listEmployees: (options?: { suppressUnavailableRedirect?: boolean }) => data<EnterpriseEmployee[]>(enterpriseClient.get('/enterprise/admin/employees', options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : undefined)),
  getEmployee: (id: number, options?: { suppressUnavailableRedirect?: boolean }) => data<EnterpriseEmployeeDetail>(enterpriseClient.get(`/enterprise/admin/employees/${id}`, options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : undefined)),
  createEmployee: (input: EmployeeCreateInput) => data<EnterpriseEmployee>(enterpriseClient.post('/enterprise/admin/employees', input)),
  createEmployeeKeyAsAdmin: (employeeId: number) => withAdminEmployeeKeyMutation(employeeId, 'create', 0, (idempotencyKey) => data<EnterpriseEmployeeKeyMutationResult>(
    enterpriseClient.post(`/enterprise/admin/employees/${employeeId}/keys`, undefined, idempotencyHeaders(idempotencyKey)),
  )),
  rotateEmployeeKeyAsAdmin: (employeeId: number, expected_api_key_id: number) => withAdminEmployeeKeyMutation(employeeId, 'rotate', expected_api_key_id, (idempotencyKey) => data<EnterpriseEmployeeKeyMutationResult>(
    enterpriseClient.post(`/enterprise/admin/employees/${employeeId}/keys/rotate`, { expected_api_key_id }, idempotencyHeaders(idempotencyKey)),
  )),
  revokeEmployeeKeyAsAdmin: (employeeId: number, apiKeyId: number) => withAdminEmployeeKeyMutation(employeeId, 'revoke', apiKeyId, (idempotencyKey) => data<EnterpriseEmployeeKeyMutationResult>(
    enterpriseClient.post(`/enterprise/admin/keys/${apiKeyId}/revoke`, undefined, idempotencyHeaders(idempotencyKey)),
  )),
  resetEmployeePassword: (id: number) => data<{ initial_password: string; must_change_password: boolean }>(enterpriseClient.post(`/enterprise/admin/employees/${id}/reset-password`)),
  updateEmployee: (id: number, input: EmployeeUpdateInput) => data<{ success: boolean }>(enterpriseClient.patch(`/enterprise/admin/employees/${id}`, input)),
  terminateEmployee: (id: number) => data<{ success: boolean }>(enterpriseClient.delete(`/enterprise/admin/employees/${id}`)),
  getAdminBrand: (options?: EnterpriseReadOptions) => data<EnterpriseBrand>(enterpriseClient.get('/enterprise/admin/brand', suppressUnavailable(options))),
  updateBrand: (input: EnterpriseBrandUpdate) => data<EnterpriseBrand>(enterpriseClient.put('/enterprise/admin/brand', input)),
  uploadBrandAsset: async (slot: EnterpriseBrandSlot, file: File) => {
    const bytes = await new Promise<ArrayBuffer>((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(reader.result as ArrayBuffer)
      reader.onerror = () => reject(reader.error)
      reader.readAsArrayBuffer(file)
    })
    const digest = await crypto.subtle.digest('SHA-256', bytes)
    const sha256 = Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, '0')).join('')
    const form = new FormData()
    form.append('file', file)
    form.append('sha256', sha256)
    return data<EnterpriseBrandAsset>(
      enterpriseClient.post(`/enterprise/admin/brand/assets/${slot}`, form, { headers: { 'Content-Type': 'multipart/form-data' } }),
    )
  },
  restoreBrandDefaults: (slot: EnterpriseBrandSlot | 'all' = 'all') =>
    data<EnterpriseBrand>(enterpriseClient.post('/enterprise/admin/brand/restore-defaults', { slot })),
  uploadBrandBackground: async (file: File) => {
    const bytes = await new Promise<ArrayBuffer>((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(reader.result as ArrayBuffer)
      reader.onerror = () => reject(reader.error)
      reader.readAsArrayBuffer(file)
    })
    const digest = await crypto.subtle.digest('SHA-256', bytes)
    const sha256 = Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, '0')).join('')
    const form = new FormData()
    form.append('file', file)
    form.append('sha256', sha256)
    return data<Pick<EnterpriseBrand, 'background_url' | 'background_content_type' | 'background_sha256' | 'background_size_bytes'>>(
      enterpriseClient.post('/enterprise/admin/brand/background', form, { headers: { 'Content-Type': 'multipart/form-data' } }),
    )
  },
  listAdminKeys: (options?: { suppressUnavailableRedirect?: boolean }) => data<EnterpriseKeySummary[]>(enterpriseClient.get('/enterprise/admin/keys', options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : undefined)),
  revokeAdminKey: (id: number, idempotencyKey: string) => data<EnterpriseEmployeeKeyMutationResult>(enterpriseClient.post(`/enterprise/admin/keys/${id}/revoke`, undefined, idempotencyHeaders(idempotencyKey))),
  getWorkbenchSummary: (params?: Record<string, string | number>, options?: { suppressUnavailableRedirect?: boolean }) => data<EnterpriseWorkbenchSummary>(enterpriseClient.get('/enterprise/admin/workbench/summary', { params, ...(options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : {}) })),
  listWorkbenchUsage: (params?: Record<string, string | number>, options?: { suppressUnavailableRedirect?: boolean }) => data<EnterprisePaginated<EnterpriseWorkbenchUsageRow>>(enterpriseClient.get('/enterprise/admin/workbench/usage', { params, ...(options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : {}) })),
  listWorkbenchAuditEvents: (params?: Record<string, string | number>, options?: { suppressUnavailableRedirect?: boolean }) => data<EnterprisePaginated<EnterpriseWorkbenchAuditEvent>>(enterpriseClient.get('/enterprise/admin/workbench/audit-events', { params, ...(options?.suppressUnavailableRedirect ? { enterpriseSuppressUnavailableRedirect: true } : {}) })),
}
