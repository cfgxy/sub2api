export type EnterpriseRole = 'enterprise_admin' | 'enterprise_employee'

export interface EnterprisePrincipal {
  enterprise_id: number
  principal_type: 'admin' | 'employee'
  principal_id: number
  email: string
  role: EnterpriseRole
  force_password_change: boolean
  billing_mode?: 'subscription' | 'balance'
}

export interface EnterpriseTokenPair {
  access_token: string
  refresh_token: string
  token_type: 'Bearer'
  expires_in: number
  principal: EnterprisePrincipal
}

export interface EnterpriseSession {
  id: string
  user_agent: string
  ip_address: string
  last_seen_at: string
  created_at: string
  expires_at: string
  revoked_at?: string
  current: boolean
}

export interface EnterpriseDepartment { id: number; name: string; created_at: string }

export interface EnterpriseDepartmentDeletionImpact {
  department_id: number
  department_name: string
  affected_employees: number
}

export interface EnterpriseEmployee {
  id: number
  email: string
  status: 'active' | 'disabled' | 'terminated'
  department_id?: number | null
  must_change_password: boolean
  terminated_at?: string
  version: number
}

export interface EnterpriseEmployeeDetail extends EnterpriseEmployee {
  department_name?: string
  created_at: string
  current_key?: EnterpriseEmployeeKey | null
}

export interface EnterpriseEmployeeUsageSummary {
  subscription_id?: number
  window_type: 'week' | 'balance'
  window_anchor?: string
  source_status: 'available' | 'unavailable'
  unavailable_reason?: 'subscription_expired' | 'no_active_subscription' | 'data_unavailable' | 'window_mismatch'
  allocation: string
  actual_cost: string
  remaining: string
  overage: string
  requests: number
}

export interface EnterpriseEmployeeUsageRecord {
  request_at: string
  window_anchor: string
  api_key_masked: string
  generation: number
  actual_cost: string
}

export interface EnterpriseEnterprisePoolStatus {
  source_status: 'available' | 'unavailable'
  unavailable_reason?: 'subscription_expired' | 'no_active_subscription' | 'data_unavailable' | 'window_mismatch'
  pool_limit: string
  pool_used: string
  pool_remaining: string
  pool_exhausted: boolean
  window_anchor?: string
}

export interface EnterpriseEmployeeUsagePage {
  usage: EnterpriseEmployeeUsageSummary
  enterprise_pool: EnterpriseEnterprisePoolStatus
}

export interface EnterpriseEmployeeUsageTrendPoint {
  at: string
  requests: number
  actual_cost: string
}

export interface EnterpriseAllocationPolicy {
  enterprise_id: number
  allow_employee_allocation_overcommit: boolean
}

export interface EnterpriseAllocationSummary {
  allocation_id: number
  allocation_version: number
  configured_credit: string
  usage_credit: string
  remaining_credit: string
  overage_credit: string
  allocated_total: string
  authoritative_limit?: string | null
  overallocated_by: string
  warning?: string
}

export interface EnterpriseEmployeeHome {
  usage: EnterpriseEmployeeUsageSummary
  enterprise_pool: EnterpriseEnterprisePoolStatus
  recent_trend: EnterpriseEmployeeUsageTrendPoint[]
  key: EnterpriseEmployeeKey | null
}

export interface EnterpriseKeySummary {
  assignment_id: number
  api_key_id: number
  employee_id: number
  employee_email: string
  generation: number
  status: 'active' | 'disabled'
  in_use: boolean
  created_at: string
  updated_at: string
}

export type EnterpriseBrandSlot =
  | 'logo'
  | 'logo_dark'
  | 'compact_icon'
  | 'empty_illustration'
  | 'background'

export interface EnterpriseBrandSnapshot {
  enterprise_name: string
  title: string
  body: string
  slogan: string
  show_copyright: boolean
  copyright_name: string
  background_style: string
  logo_asset_id?: string
  logo_dark_asset_id?: string
  compact_icon_asset_id?: string
  empty_illustration_asset_id?: string
  background_asset_id?: string
  logo_static_path?: string
  logo_dark_static_path?: string
  compact_icon_static_path?: string
  empty_illustration_static_path?: string
  background_static_path?: string
}

export interface EnterpriseBrand {
  enterprise_name: string
  title: string
  body: string
  slogan: string
  show_copyright?: boolean
  copyright_name?: string
  background_style?: string
  logo_url?: string
  logo_dark_url?: string
  compact_icon_url?: string
  empty_illustration_url?: string
  logo_sha256?: string
  logo_dark_sha256?: string
  compact_icon_sha256?: string
  empty_illustration_sha256?: string
  background_url: string
  background_content_type: string
  background_sha256: string
  background_size_bytes: number
  defaults?: EnterpriseBrandSnapshot
}

export interface EnterpriseBrandUpdate {
  enterprise_name: string
  title: string
  body: string
  slogan: string
  show_copyright?: boolean
  copyright_name?: string
  background_style?: string
  background_url: string
  logo_url?: string
  logo_dark_url?: string
  compact_icon_url?: string
  empty_illustration_url?: string
}

export interface EnterpriseBrandAsset {
  asset_id: string
  slot: EnterpriseBrandSlot
  url: string
  content_type: string
  sha256: string
  size_bytes: number
}

export interface EnterpriseBrandPreset {
  id: string
  code: string
  name: string
  is_builtin: boolean
  is_default: boolean
  status: 'active' | 'disabled'
  brand_name: string
  title: string
  body: string
  slogan: string
  show_copyright: boolean
  copyright_name: string
  background_style: string
  logo_asset_id?: string
  logo_dark_asset_id?: string
  compact_icon_asset_id?: string
  empty_illustration_asset_id?: string
  background_asset_id?: string
  logo_static_path?: string
  logo_dark_static_path?: string
  compact_icon_static_path?: string
  empty_illustration_static_path?: string
  background_static_path?: string
  logo_url: string
  logo_dark_url: string
  compact_icon_url: string
  empty_illustration_url: string
  background_url: string
  created_at: string
  updated_at: string
}

export interface EnterpriseBrandPresetInput {
  code?: string
  name: string
  is_default?: boolean
  brand_name: string
  title: string
  body: string
  slogan: string
  show_copyright: boolean
  copyright_name: string
  background_style: string
  logo_asset_id?: string
  logo_dark_asset_id?: string
  compact_icon_asset_id?: string
  empty_illustration_asset_id?: string
  background_asset_id?: string
  logo_static_path?: string
  logo_dark_static_path?: string
  compact_icon_static_path?: string
  empty_illustration_static_path?: string
  background_static_path?: string
}

export interface EnterpriseBrandOverride {
  brand_name?: string
  title?: string
  body?: string
  slogan?: string
  show_copyright?: boolean
  copyright_name?: string
  background_style?: string
  logo_asset_id?: string
  logo_dark_asset_id?: string
  compact_icon_asset_id?: string
  empty_illustration_asset_id?: string
  background_asset_id?: string
  logo_static_path?: string
  logo_dark_static_path?: string
  compact_icon_static_path?: string
  empty_illustration_static_path?: string
  background_static_path?: string
}

export interface EmployeeCreateInput {
  email: string
  initial_password: string
  department_id: number | null
}

export interface EmployeeUpdateInput {
  status: 'active' | 'disabled'
  department_id: number | null
  version: number
}

export interface EnterpriseEmployeeKey {
  id: number
  key?: string
  masked_key: string
  name: string
  status: 'active' | 'disabled' | 'quota_exhausted' | 'expired'
  quota: number
  quota_used: number
  group_id?: number | null
  expires_at?: string
  rate_limit_5h: number
  rate_limit_1d: number
  rate_limit_7d: number
  usage_5h: number
  usage_1d: number
  usage_7d: number
  window_5h_start?: string
  window_1d_start?: string
  window_7d_start?: string
  reset_5h_at?: string
  reset_1d_at?: string
  reset_7d_at?: string
  created_at: string
  updated_at: string
}

export interface EnterpriseEmployeeKeyMutationResult {
  key: EnterpriseEmployeeKey
  plaintext?: string
  replayed: boolean
}

export interface EnterpriseWorkbenchSummary {
  billing_mode?: 'subscription' | 'balance'
  remaining_balance?: string | null
  allocated_total?: string
  allocated_remaining_total?: string
  unallocated_balance?: string | null
  total_overage_credit?: string
  total_usage_credit: string
  total_requests: number
  employee_count: number
  active_employee_count: number
  subscription_id?: number | null
  subscription_status: string
  subscription_plan: string
  subscription_expires_at?: string
  weekly_reset_at?: string
  enterprise_pool_limit: string
  enterprise_pool_used: string
  enterprise_pool_remaining: string
  enterprise_pool_exhausted: boolean
  pool_source_status: 'available' | 'unavailable'
  pool_source: string
  pool_window_type: string
  pool_window_anchor?: string
  pool_observed_at?: string
  scheduled_subscription_plan?: string
  scheduled_subscription_since?: string
  employee_summaries: EnterpriseWorkbenchEmployeeSummary[]
  usage_trend: EnterpriseWorkbenchUsageTrendPoint[]
}

export interface EnterpriseWorkbenchEmployeeSummary {
  employee_id: number
  email: string
  department_id?: number | null
  requests: number
  usage_credit: string
  configured_credit?: string
  remaining_credit: string
  overage_credit: string
  recommendation: string
}

export interface EnterpriseWorkbenchUsageTrendPoint {
  at: string
  requests: number
  usage_credit: string
}

export interface EnterpriseWorkbenchUsageRow {
  attribution_id: number
  usage_log_id: number
  employee_id?: number | null
  employee_email?: string
  department_id?: number | null
  api_key_id: number
  api_key_masked: string
  model?: string
  window_type: 'day' | 'week' | 'month' | 'balance'
  window_anchor?: string | null
  request_at: string
  classification: 'employee' | 'controlled_external'
  assignment_generation: number
  usage_credit: string
  configured_credit: string
}

export interface EnterpriseWorkbenchAuditEvent {
  id: number
  event_type: string
  entity_type: string
  entity_id?: number | null
  result: string
  reason?: string
  payload: Record<string, unknown>
  actor_ref: string
  created_at: string
}

export interface EnterpriseBalanceAllocation {
  employee_id: number
  email: string
  employee_status: string
  department_id: number | null
  allocation_id: number | null
  version: number
  configured_credit: string
  usage_credit: string
  remaining_credit: string
  overage_credit: string
  updated_at: string | null
}

export interface EnterpriseBalanceAllocations {
  enterprise_id: number
  billing_mode: 'balance'
  remaining_balance: string | null
  balance_source_status: 'available' | 'unavailable'
  allocated_total: string
  allocated_remaining_total: string
  unallocated_balance: string | null
  total_usage_credit: string
  total_overage_credit: string
  items: EnterpriseBalanceAllocation[]
}

export interface EnterpriseAllocationListItem {
  employee_id: number
  email: string
  department_id?: number | null
  allocation_id: number
  allocation_version: number
  configured_credit: string
  usage_credit: string
  remaining_credit: string
  overage_credit: string
  status: 'normal' | 'overage'
}

export interface EnterpriseAllocationListResult {
  subscription_id: number
  window_type: 'week'
  window_anchor: string
  authoritative_limit?: string | null
  allocated_total: string
  unallocated_total: string
  overallocated_by: string
  pool_source_status: 'available' | 'unavailable'
  warning?: string
  items: EnterpriseAllocationListItem[]
}

export interface EnterprisePaginated<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  pages: number
}
