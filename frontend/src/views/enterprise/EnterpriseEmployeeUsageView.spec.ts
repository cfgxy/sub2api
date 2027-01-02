import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import EnterpriseEmployeeUsageView from './EnterpriseEmployeeUsageView.vue'

vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: (await import('@/views/admin/__tests__/enterpriseTestI18n')).useEnterpriseTestI18n,
}))

const { getEmployeeUsage, listEmployeeUsage, getEmployeeUsageTrend } = vi.hoisted(() => ({
  getEmployeeUsage: vi.fn(),
  listEmployeeUsage: vi.fn(),
  getEmployeeUsageTrend: vi.fn(),
}))

vi.mock('@/api/enterprise', () => ({
  onEnterpriseAuthSession: vi.fn(),
  clearEnterpriseKeyMutationRetryState: vi.fn(),
  syncEnterpriseAuthSession: vi.fn(),
  enterpriseAPI: { getEmployeeUsage, listEmployeeUsage, getEmployeeUsageTrend },
}))

const baseUsage = {
  window_type: 'week' as const,
  window_anchor: new Date().toISOString(),
  source_status: 'available' as const,
  allocation: '12.50',
  actual_cost: '2.75',
  remaining: '9.75',
  overage: '0',
  requests: 3,
}
const basePool = {
  source_status: 'available' as const,
  pool_limit: '100',
  pool_used: '30',
  pool_remaining: '70',
  pool_exhausted: false,
  window_anchor: new Date().toISOString(),
}
const baseRecord = {
  request_at: new Date().toISOString(),
  window_anchor: new Date().toISOString(),
  api_key_masked: 'sk-abc...7890',
  generation: 2,
  actual_cost: '1.00',
}

describe('EnterpriseEmployeeUsageView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.resetAllMocks()
    getEmployeeUsage.mockResolvedValue({ usage: baseUsage, enterprise_pool: basePool })
    listEmployeeUsage.mockResolvedValue({ items: [baseRecord], total: 1, page: 1, page_size: 20, pages: 1 })
    getEmployeeUsageTrend.mockResolvedValue([{ at: new Date().toISOString(), requests: 3, actual_cost: '2.75' }])
  })

  it('renders personal allocation next to enterprise pool figures without fabricating values', async () => {
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    expect(wrapper.text()).toContain('12.50')
    expect(wrapper.text()).toContain('100')
    expect(wrapper.text()).toContain('70')
    expect(wrapper.text()).toContain('sk-abc...7890')
    expect(wrapper.text()).toContain('2')
    wrapper.unmount()
  })

  it('does not expose the internal weekly window anchor in employee-facing copy or table columns', async () => {
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    expect(wrapper.text()).toContain('额度用量按当前套餐周期统计')
    expect(wrapper.text()).not.toContain('每周窗口')
    expect(wrapper.text()).not.toContain('窗口锚点')
    wrapper.unmount()
  })

  it('rounds both overview amounts and the usage-detail cell to two decimals', async () => {
    getEmployeeUsage.mockResolvedValue({
      usage: { ...baseUsage, allocation: '12.34567890', actual_cost: '2.99999999', remaining: '9.34567890', overage: '0.00499999' },
      enterprise_pool: { ...basePool, pool_limit: '100.12345678', pool_used: '30.98765432', pool_remaining: '69.13580246' },
    })
    listEmployeeUsage.mockResolvedValue({
      items: [{ ...baseRecord, actual_cost: '0.00000001' }], total: 1, page: 1, page_size: 20, pages: 1,
    })

    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    expect(wrapper.text()).toContain('12.35')
    expect(wrapper.text()).toContain('100.12')
    expect(wrapper.text()).not.toContain('12.34567890')
    expect(wrapper.text()).not.toContain('100.12345678')
    expect(wrapper.get('tbody tr td:last-child').text()).toBe('0.00')
    expect(wrapper.text()).not.toContain('0.00000001')
    wrapper.unmount()
  })

  it('marks personal and enterprise-pool sections unavailable separately instead of showing zeros as real data', async () => {
    getEmployeeUsage.mockResolvedValue({
      usage: { ...baseUsage, source_status: 'unavailable', allocation: '0', actual_cost: '0', remaining: '0', overage: '0', requests: 0 },
      enterprise_pool: basePool,
    })
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    expect(wrapper.text()).toContain('当前没有可核验的订阅窗口')
    expect(wrapper.text()).toContain('70')
    wrapper.unmount()
  })

  it('does not mark a fixed-precision zero overage as exceeded', async () => {
    getEmployeeUsage.mockResolvedValue({
      usage: { ...baseUsage, overage: '0.00000000' },
      enterprise_pool: basePool,
    })
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    expect(wrapper.html()).not.toContain('text-red-600')
    wrapper.unmount()
  })

  it('shows an explicit empty state for the trend chart instead of a fabricated zero series', async () => {
    getEmployeeUsageTrend.mockResolvedValue([])
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    expect(wrapper.text()).toContain('当前筛选范围暂无趋势数据')
    wrapper.unmount()
  })

  it('sends the selected time window to both the detail and trend queries on filter apply', async () => {
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    const vm = wrapper.vm as unknown as { dateRange: string[] }
    vm.dateRange = ['2026-09-01T00:00:00Z', '2026-09-08T00:00:00Z']
    await wrapper.vm.$nextTick()
    await wrapper.get('[data-testid="usage-filter-apply"]').trigger('click')
    await flushPromises()

    const detailParams = listEmployeeUsage.mock.calls.at(-1)?.[0] as Record<string, unknown>
    const trendParams = getEmployeeUsageTrend.mock.calls.at(-1)?.[0] as Record<string, unknown>
    expect(detailParams.start_at).toBe('2026-09-01T00:00:00Z')
    expect(detailParams.end_at).toBe('2026-09-08T00:00:00Z')
    expect(trendParams.start_at).toBe('2026-09-01T00:00:00Z')
    expect(trendParams.end_at).toBe('2026-09-08T00:00:00Z')
    expect(getEmployeeUsage).toHaveBeenLastCalledWith({ suppressUnavailableRedirect: true })
    expect(getEmployeeUsageTrend.mock.calls.at(-1)?.[1]).toEqual({ suppressUnavailableRedirect: true })
    expect(listEmployeeUsage.mock.calls.at(-1)?.[1]).toEqual({ suppressUnavailableRedirect: true })
    wrapper.unmount()
  })

  it('paginates the detail table using the page and page_size params', async () => {
    listEmployeeUsage.mockResolvedValue({ items: [baseRecord], total: 45, page: 1, page_size: 20, pages: 3 })
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    const vm = wrapper.vm as unknown as { page: number; loadDetail: () => Promise<void> }
    vm.page = 2
    await vm.loadDetail()
    await flushPromises()

    const lastCallParams = listEmployeeUsage.mock.calls.at(-1)?.[0] as Record<string, unknown>
    expect(lastCallParams.page).toBe(2)
    wrapper.unmount()
  })

  it('clears prior data and marks sources unavailable after a reload failure, without stale values lingering', async () => {
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()
    expect(wrapper.text()).toContain('sk-abc...7890')

    getEmployeeUsage.mockRejectedValueOnce(new Error('source unavailable'))
    listEmployeeUsage.mockRejectedValueOnce(new Error('source unavailable'))
    getEmployeeUsageTrend.mockRejectedValueOnce(new Error('source unavailable'))
    await wrapper.get('[data-testid="usage-refresh"]').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('部分数据源暂时不可用')
    expect(wrapper.text()).not.toContain('sk-abc...7890')
    wrapper.unmount()
  })

  it('shows the trend loading state before the trend query resolves', async () => {
    let resolveTrend: (value: unknown) => void = () => undefined
    getEmployeeUsageTrend.mockReturnValue(new Promise((resolve) => { resolveTrend = resolve }))
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await nextTick()

    expect(wrapper.find('[data-testid="usage-trend-loading"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="usage-trend-empty"]').exists()).toBe(false)

    resolveTrend([])
    await flushPromises()
    expect(wrapper.find('[data-testid="usage-trend-loading"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="usage-trend-empty"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('shows an explicit empty state for the detail table instead of a fabricated row', async () => {
    listEmployeeUsage.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20, pages: 1 })
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    expect(wrapper.find('[data-testid="usage-detail-empty"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('never renders platform-admin-only fields that leak into the detail payload', async () => {
    const platformOnly = 'PLATFORM-ONLY-SENTINEL-7781'
    listEmployeeUsage.mockResolvedValue({
      // 后端若误带平台管理员专属字段，员工页面不得渲染
      items: [{ ...baseRecord, employee_email: platformOnly, enterprise_name: platformOnly }],
      total: 1, page: 1, page_size: 20, pages: 1,
    })
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    // 正向对照：同一断言方式确实能检出已渲染文本，证明下面的负向断言不是空断言
    expect(wrapper.text()).toContain('sk-abc...7890')
    expect(wrapper.text()).not.toContain(platformOnly)
    wrapper.unmount()
  })

  it('shows personal balance spending summary without subscription quota errors in balance mode', async () => {
    getEmployeeUsage.mockResolvedValue({
      usage: { window_type: 'balance', source_status: 'available', allocation: '0', actual_cost: '4.50', remaining: '0', overage: '0', requests: 7 },
      enterprise_pool: { source_status: 'unavailable', pool_limit: '0', pool_used: '0', pool_remaining: '0', pool_exhausted: false },
    })
    const wrapper = mount(EnterpriseEmployeeUsageView)
    await flushPromises()

    expect(wrapper.find('[data-testid="usage-balance-summary"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('4.50')
    expect(wrapper.text()).toContain('7')
    expect(wrapper.text()).not.toContain('当前没有可核验的订阅窗口')
    expect(wrapper.text()).not.toContain('企业总池来源暂不可用')
    wrapper.unmount()
  })
})
