import { apiClient } from './client'
import { optimizeEnterpriseLogo } from '@/features/enterprise/optimizeLogo'
import type {
  EnterpriseBrandAsset,
  EnterpriseBrandOverride,
  EnterpriseBrandPreset,
  EnterpriseBrandPresetInput,
  EnterpriseBrandSlot,
} from '@/types/enterprise'

export interface PlatformEnterprise {
  id: number
  name: string
  portal_host: string
  dedicated_upstream_user_id: number
  status: 'active' | 'disabled'
  created_at: string
  admin_email: string
  employee_count: number
  active_employee_count: number
  active_session_count: number
  active_key_count: number
  seat_count: number
  seat_usage: number
  seat_overage: number
  dedicated_upstream_user_concurrency: number
  subscriptions: PlatformSubscription[]
}

export interface PlatformSubscription {
  id: number
  status: string
  plan: string
  weekly_limit: string
  weekly_window_start?: string
  starts_at: string
  expires_at: string
}

export interface SubscriptionRefreshResult {
  action: 'linked' | 'unlinked' | 'unchanged'
  upstream_user_subscription_id?: number
  enterprise_subscription_id?: number
}

async function computeFileSHA256(file: File): Promise<string> {
  const bytes = await new Promise<ArrayBuffer>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result as ArrayBuffer)
    reader.onerror = () => reject(reader.error)
    reader.readAsArrayBuffer(file)
  })
  const digest = await crypto.subtle.digest('SHA-256', bytes)
  return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, '0')).join('')
}

export const enterprisePlatformAPI = {
  list: (params?: { search?: string; status?: string }) => apiClient.get<PlatformEnterprise[]>('/admin/enterprises', { params }).then((response) => response.data),
  get: (id: number) => apiClient.get<PlatformEnterprise>(`/admin/enterprises/${id}`).then((response) => response.data),
  refreshSubscriptions: (id: number) => apiClient.post<SubscriptionRefreshResult>(`/admin/enterprises/${id}/subscriptions/refresh`).then((response) => response.data),
  create: (input: {
    name: string
    portal_host: string
    dedicated_upstream_user_id: number
    seat_count: number
    reason: string
    brand_preset_id?: string
    brand_override?: EnterpriseBrandOverride
  }) => apiClient.post<PlatformEnterprise>('/admin/enterprises', input).then((response) => response.data),
  disable: (id: number, reason: string) => apiClient.post<{ success: boolean }>(`/admin/enterprises/${id}/disable`, { reason }).then((response) => response.data),
  enable: (id: number, reason: string) => apiClient.post<{ success: boolean }>(`/admin/enterprises/${id}/enable`, { reason }).then((response) => response.data),
  updateHost: (id: number, portal_host: string, reason: string) => apiClient.put<{ success: boolean }>(`/admin/enterprises/${id}/portal-host`, { portal_host, reason }).then((response) => response.data),
  updateSeats: (id: number, seat_count: number, reason: string) => apiClient.put<{ success: boolean }>(`/admin/enterprises/${id}/seats`, { seat_count, reason }).then((response) => response.data),
  listBrandPresets: (includeDisabled = true) =>
    apiClient.get<EnterpriseBrandPreset[]>('/admin/enterprise-brand-presets', { params: { include_disabled: includeDisabled } }).then((response) => response.data),
  getBrandPreset: (id: string) => apiClient.get<EnterpriseBrandPreset>(`/admin/enterprise-brand-presets/${id}`).then((response) => response.data),
  createBrandPreset: (input: EnterpriseBrandPresetInput) =>
    apiClient.post<EnterpriseBrandPreset>('/admin/enterprise-brand-presets', input).then((response) => response.data),
  updateBrandPreset: (id: string, input: EnterpriseBrandPresetInput) =>
    apiClient.put<EnterpriseBrandPreset>(`/admin/enterprise-brand-presets/${id}`, input).then((response) => response.data),
  disableBrandPreset: (id: string) =>
    apiClient.post<EnterpriseBrandPreset>(`/admin/enterprise-brand-presets/${id}/disable`).then((response) => response.data),
  enableBrandPreset: (id: string) =>
    apiClient.post<EnterpriseBrandPreset>(`/admin/enterprise-brand-presets/${id}/enable`).then((response) => response.data),
  uploadBrandPresetAsset: async (slot: EnterpriseBrandSlot, original: File) => {
    const file = await optimizeEnterpriseLogo(slot, original)
    const sha256 = await computeFileSHA256(file)
    const form = new FormData()
    form.append('slot', slot)
    form.append('file', file)
    form.append('sha256', sha256)
    return apiClient
      .post<EnterpriseBrandAsset>('/admin/enterprise-brand-presets/assets', form, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      .then((response) => response.data)
  },
}
