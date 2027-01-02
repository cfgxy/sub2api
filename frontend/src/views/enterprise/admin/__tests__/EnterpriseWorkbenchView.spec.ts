import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import EnterpriseWorkbenchView from '../EnterpriseWorkbenchView.vue'
import { enterpriseTestLocale } from '@/views/admin/__tests__/enterpriseTestI18n'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: (await import('@/views/admin/__tests__/enterpriseTestI18n')).useEnterpriseTestI18n,
}))

const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { template: '<div/>' } }, { path: '/enterprise/admin/audit', component: { template: '<div/>' } }] })

const { getWorkbenchSummary, listDepartments, listEmployees, listWorkbenchAuditEvents } = vi.hoisted(() => ({
  getWorkbenchSummary: vi.fn(),
  listDepartments: vi.fn(),
  listEmployees: vi.fn(),
  listWorkbenchAuditEvents: vi.fn(),
}))

vi.mock('@/api/enterprise', () => ({
  onEnterpriseAuthSession: vi.fn(),
  clearEnterpriseKeyMutationRetryState: vi.fn(),
  syncEnterpriseAuthSession: vi.fn(),
  enterpriseAPI: { getWorkbenchSummary, listDepartments, listEmployees, listWorkbenchAuditEvents },
}))

function mountView() {
  return mount(EnterpriseWorkbenchView, {
    global: {
      plugins: [router, createPinia()],
      stubs: { EnterpriseUsageTrendChart: { template: '<div class="chart-stub" />' } },
    },
  })
}

describe('EnterpriseWorkbenchView', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    enterpriseTestLocale.value = 'zh'
    listWorkbenchAuditEvents.mockResolvedValue({
      items: [{ id: 1, event_type: 'allocation.update', entity_type: 'employee', result: 'success', payload: {}, actor_ref: 'admin@example.com', created_at: new Date().toISOString() }],
      total: 1, page: 1, page_size: 5, pages: 1,
    })
    getWorkbenchSummary.mockResolvedValue({
      total_usage_credit: '2.75', total_requests: 1, employee_count: 1, active_employee_count: 1,
      subscription_status: 'active', subscription_plan: 'Business', subscription_expires_at: new Date(Date.now() + 14 * 24 * 60 * 60 * 1000).toISOString(), weekly_reset_at: new Date(Date.now() + 34 * 60 * 60 * 1000).toISOString(), enterprise_pool_limit: '100', enterprise_pool_used: '42.50', enterprise_pool_remaining: '57.50', enterprise_pool_exhausted: false, pool_source_status: 'available', pool_source: 'upstream subscription', pool_window_type: 'week', pool_window_anchor: new Date().toISOString(),
      employee_summaries: [{ employee_id: 22, email: 'employee@example.com', requests: 1, configured_credit: '12.50', usage_credit: '2.75', remaining_credit: '9.75', overage_credit: '0', recommendation: '当前额度范围内' }], usage_trend: [],
    })
    listDepartments.mockResolvedValue([])
    listEmployees.mockResolvedValue([])
  })

  it('shows authoritative total-pool usage and subscription timing instead of internal weekly anchor text', async () => {
    const wrapper = mountView()
    await flushPromises()

    const text = wrapper.text()
    expect(text).toContain('总池已用额度')
    expect(text).toContain('42.50')
    expect(text).toContain('套餐到期')
    expect(text).toMatch(/\d+d \d+h 后重置/)
    expect(text).not.toContain('统计窗口：每周')
    expect(text).not.toContain('窗口锚点')
    wrapper.unmount()
  })

  it('keeps expiry context but hides reset countdown when the upstream subscription is expired', async () => {
    getWorkbenchSummary.mockResolvedValueOnce({
      total_usage_credit: '0', total_requests: 0, employee_count: 0, active_employee_count: 0,
      subscription_status: 'active', subscription_plan: 'Business', subscription_expires_at: new Date(Date.now() - 60 * 60 * 1000).toISOString(),
      enterprise_pool_limit: '0', enterprise_pool_used: '0', enterprise_pool_remaining: '0', enterprise_pool_exhausted: false,
      pool_source_status: 'unavailable', employee_summaries: [], usage_trend: [],
    })
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('已到期')
    expect(wrapper.text()).toContain('周重置时间暂不可用')
    expect(wrapper.text()).not.toMatch(/\d+d \d+h 后重置/)
    wrapper.unmount()
  })

  it('uses weekly as the explicit MVP query and renders the employee allocation overview', async () => {
    const wrapper = mountView()
    await flushPromises()

    const summaryParams = getWorkbenchSummary.mock.calls[0]?.[0] as Record<string, unknown>
    expect(summaryParams).not.toHaveProperty('window_type')
    expect(wrapper.text()).toContain('employee@example.com')
    expect(wrapper.text()).toContain('调整额度')
    expect(wrapper.text()).toContain('当前额度分配范围内')
    expect(wrapper.text()).not.toContain('当前额度范围内')
    expect(wrapper.text()).not.toContain('allocation.update')
    expect(wrapper.text()).toContain('admin@example.com')
    wrapper.unmount()
  })

  it('shows unknown audit types as localized labels with inspectable technical identifiers', async () => {
    listWorkbenchAuditEvents.mockResolvedValueOnce({
      items: [{ id: 2, event_type: 'custom.future', entity_type: 'custom_entity', result: 'success', payload: {}, actor_ref: 'admin@example.com', created_at: new Date().toISOString() }],
      total: 1, page: 1, page_size: 5, pages: 1,
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('未知事件')
    expect(wrapper.text()).toContain('未知对象')
    expect(wrapper.get('[title="custom.future · custom_entity"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('renders the glossary-mapped column headers instead of raw English enum words', async () => {
    const wrapper = mountView()
    await flushPromises()

    const text = wrapper.text()
    expect(text).toContain('剩余额度')
    expect(text).toContain('超用量')
    expect(text).toContain('实际费用')
    expect(text).not.toContain('actual cost')
    wrapper.unmount()
  })

  it('renders cumulative employee amounts without subscription expiry in balance mode', async () => {
    getWorkbenchSummary.mockResolvedValueOnce({
      billing_mode: 'balance', remaining_balance: '8.75000000',
      total_usage_credit: '9.25', total_requests: 6, employee_count: 7, active_employee_count: 7,
      subscription_status: '', subscription_plan: '',
      enterprise_pool_limit: '0', enterprise_pool_used: '0', enterprise_pool_remaining: '8.75000000',
      enterprise_pool_exhausted: false, pool_source_status: 'available', pool_source: 'upstream balance', pool_window_type: 'balance',
      employee_summaries: [
        ...Array.from({ length: 4 }, (_, i) => ({ employee_id: i + 1, email: `top${i}@example.com`, requests: 1, configured_credit: '2', usage_credit: '2', remaining_credit: '0', overage_credit: '0' })),
        { employee_id: 22, email: 'staff@example.com', requests: 2, configured_credit: '1.23456789', usage_credit: '1.25456789', remaining_credit: '0.00000000', overage_credit: '0.02000000' },
        { employee_id: 23, email: 'new@example.com', requests: 0, configured_credit: '5.67890000', usage_credit: '0', remaining_credit: '5.67890000', overage_credit: '0' },
        { employee_id: 24, email: 'missing@example.com', requests: 0, configured_credit: null, remaining_credit: null, overage_credit: null },
      ],
      usage_trend: [],
    })
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="workbench-balance-panel"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="workbench-remaining-balance"]').text()).toContain('$8.75')
    expect(wrapper.get('[data-testid="workbench-remaining-balance"]').text()).not.toContain('$8.75000000')
    expect(wrapper.text()).toContain('充值型')
    expect(wrapper.text()).not.toContain('套餐到期')
    expect(wrapper.text()).not.toContain('周重置时间')

    const table = wrapper.get('[data-testid="workbench-balance-panel"] table')
    expect(table.findAll('thead th').map((cell) => cell.text())).toEqual(['员工', '请求数', '额度', '实际费用', '剩余额度', '超用量'])
    const cellsFor = (email: string) => table.findAll('tbody tr').find((row) => row.find('td').text() === email)!.findAll('td')
    const overageCells = cellsFor('staff@example.com')
    expect(overageCells.map((cell) => cell.text())).toEqual(['staff@example.com', '2', '1.23', '1.25', '0.00', '0.02'])
    expect(overageCells[5].get('span').classes()).toContain('text-red-600')
    const unusedCells = cellsFor('new@example.com')
    expect(unusedCells.map((cell) => cell.text())).toEqual(['new@example.com', '0', '5.68', '0.00', '5.68', '0.00'])
    expect(unusedCells[5].get('span').classes()).not.toContain('text-red-600')
    expect(cellsFor('missing@example.com').map((cell) => cell.text())).toEqual(['missing@example.com', '0', '—', '—', '—', '—'])
    wrapper.unmount()
  })

  it('shows exhausted warning for zero balance and dash for missing balance', async () => {
    getWorkbenchSummary.mockResolvedValueOnce({
      billing_mode: 'balance', remaining_balance: '0',
      total_usage_credit: '10', total_requests: 4, employee_count: 1, active_employee_count: 1,
      subscription_status: '', subscription_plan: '',
      enterprise_pool_limit: '0', enterprise_pool_used: '0', enterprise_pool_remaining: '0',
      enterprise_pool_exhausted: true, pool_source_status: 'available', pool_source: 'upstream balance', pool_window_type: 'balance',
      employee_summaries: [], usage_trend: [],
    })
    const zeroWrapper = mountView()
    await flushPromises()
    expect(zeroWrapper.get('[data-testid="workbench-remaining-balance"]').text()).toContain('$0')
    expect(zeroWrapper.text()).toContain('余额已耗尽')
    zeroWrapper.unmount()

    getWorkbenchSummary.mockResolvedValueOnce({
      billing_mode: 'balance', remaining_balance: null,
      total_usage_credit: '0', total_requests: 0, employee_count: 0, active_employee_count: 1,
      subscription_status: '', subscription_plan: '',
      enterprise_pool_limit: '0', enterprise_pool_used: '0', enterprise_pool_remaining: '0',
      enterprise_pool_exhausted: false, pool_source_status: 'unavailable', pool_source: 'upstream balance', pool_window_type: 'balance',
      employee_summaries: [], usage_trend: [],
    })
    const missingWrapper = mountView()
    await flushPromises()
    expect(missingWrapper.get('[data-testid="workbench-remaining-balance"]').text()).toContain('—')
    expect(missingWrapper.text()).toContain('未按零处理')
    missingWrapper.unmount()
  })

  it('shows the recent-activity source-unavailable state without blocking the summary panels', async () => {
    listWorkbenchAuditEvents.mockRejectedValue(new Error('audit source unavailable'))
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('审计数据源暂时不可用')
    expect(wrapper.text()).toContain('employee@example.com')
    wrapper.unmount()
  })

  it('clears prior results and marks the source unavailable after a reload failure', async () => {
    const wrapper = mountView()
    await flushPromises()
    getWorkbenchSummary.mockRejectedValueOnce(new Error('source unavailable'))
    await wrapper.get('[data-testid="workbench-refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('部分数据源暂时不可用')
    expect(wrapper.text()).not.toContain('employee@example.com')
    wrapper.unmount()
  })

  describe('en locale renders no hard-coded Chinese', () => {
    const CJK = /[\u3400-\u9fff\uff00-\uffef]/
    const renderedHtml = (wrapper: ReturnType<typeof mountView>) => wrapper.html().replace(/<!--[\s\S]*?-->/g, '')

    async function mountEnglish(options: { failSummary?: boolean; empty?: boolean } = {}) {
      enterpriseTestLocale.value = 'en'
      if (options.failSummary) {
        getWorkbenchSummary.mockRejectedValue(new Error('source unavailable'))
        listDepartments.mockRejectedValue(new Error('source unavailable'))
      }
      if (options.empty) {
        listWorkbenchAuditEvents.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 5, pages: 0 })
        getWorkbenchSummary.mockResolvedValue({
          total_usage_credit: '0', total_requests: 0, employee_count: 0, active_employee_count: 0,
          subscription_status: 'active', subscription_plan: 'Business', subscription_expires_at: new Date(Date.now() + 14 * 24 * 60 * 60 * 1000).toISOString(), weekly_reset_at: new Date(Date.now() + 34 * 60 * 60 * 1000).toISOString(), enterprise_pool_limit: '100', enterprise_pool_used: '100',
          enterprise_pool_remaining: '0', enterprise_pool_exhausted: true, pool_source_status: 'available', pool_window_type: 'week',
          pool_window_anchor: new Date().toISOString(), pool_observed_at: new Date().toISOString(),
          scheduled_subscription_since: new Date().toISOString(), scheduled_subscription_plan: '',
          employee_summaries: [], usage_trend: [],
        })
      }
      const wrapper = mountView()
      await flushPromises()
      return wrapper
    }

    it('populated state: headings, table headers, cards and dates are English', async () => {
      const wrapper = await mountEnglish()
      const text = wrapper.text()
      expect(text).toContain('Recommended action')
      expect(text).toContain('Employee allocation overview')
      expect(text).toContain('Usage trend')
      expect(text).toContain('Admin workbench')
      expect(renderedHtml(wrapper)).not.toMatch(CJK)
      wrapper.unmount()
    })

    it('empty and exhausted state (incl. aria-label, empty-state copy, scheduled plan) has no Chinese', async () => {
      const wrapper = await mountEnglish({ empty: true })
      const text = wrapper.text()
      expect(text).toContain('No usage for the current filter')
      expect(text).toContain('No trend data for the current filter')
      expect(text).toContain('No recent activity')
      expect(text).toContain('Unknown plan')
      expect(renderedHtml(wrapper)).not.toMatch(CJK)
      wrapper.unmount()
    })

    it('source-unavailable state and its toast are English', async () => {
      const wrapper = await mountEnglish({ failSummary: true })
      expect(wrapper.text()).toContain('Some data sources are temporarily unavailable')
      expect(wrapper.text()).toContain('Summary')
      expect(wrapper.text()).toContain('Organization directory')
      expect(renderedHtml(wrapper)).not.toMatch(CJK)
      wrapper.unmount()
    })
  })
})
