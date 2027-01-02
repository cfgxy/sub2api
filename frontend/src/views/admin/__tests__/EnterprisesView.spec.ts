import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { i18n, loadLocaleMessages } from '@/i18n'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { enterpriseTestLocale } from './enterpriseTestI18n'

import EnterprisesView from '../EnterprisesView.vue'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: (await import('./enterpriseTestI18n')).useEnterpriseTestI18n,
}))

const { list, get, enable, disable, updateHost, refreshSubscriptions } = vi.hoisted(() => ({
  list: vi.fn(),
  get: vi.fn(),
  enable: vi.fn(),
  disable: vi.fn(),
  updateHost: vi.fn(),
  refreshSubscriptions: vi.fn(),
}))

vi.mock('@/api/enterprisePlatform', () => ({
  enterprisePlatformAPI: {
    list,
    get,
    create: vi.fn(),
    disable,
    enable,
    updateHost,
    refreshSubscriptions,
  },
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
}))

// BaseDialog / Select 的浮层走 Teleport 渲染到 body，就地展开后断言才能落在 wrapper 内
function mountView() {
  return mount(EnterprisesView, {
    global: {
      plugins: [i18n],
      stubs: { teleport: true, PlatformEnterpriseShell: { template: '<div><slot /></div>' } },
    },
  })
}

const confirmDialog = (wrapper: ReturnType<typeof mount>) => wrapper.findComponent(ConfirmDialog)

function enterpriseFixture(overrides: Record<string, unknown> = {}) {
  return {
    id: 1,
    name: '云川数据',
    portal_host: 'yunchuan.example.com',
    dedicated_upstream_user_id: 9,
    status: 'active',
    created_at: '2026-01-05T08:00:00Z',
    admin_email: 'admin@yunchuan.example.com',
    employee_count: 3,
    active_employee_count: 2,
    active_session_count: 1,
    active_key_count: 1,
    subscriptions: [{ id: 1, plan: 'Business', status: 'active', weekly_limit: '100', expires_at: '2026-02-01' }],
    ...overrides,
  }
}

describe('EnterprisesView 信息结构补齐', () => {
  beforeEach(async () => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    await loadLocaleMessages('zh')
    await loadLocaleMessages('en')
    i18n.global.locale.value = 'zh'
    enterpriseTestLocale.value = 'zh'
  })

  it('展示创建时间、订阅摘要列，以及客户端统计的企业数量', async () => {
    list.mockResolvedValueOnce([enterpriseFixture()])
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toMatch(/2026.*01.*05/)
    expect(wrapper.text()).not.toContain('2026-01-05T08:00:00Z')
    expect(wrapper.text()).toContain('Business')
    expect(wrapper.text()).toContain('启用')
    expect(wrapper.text()).not.toContain('（active）')
    expect(wrapper.find('[data-testid="enterprises-count"]').text()).toContain('共 1 家企业')
  })

  it.each([
    ['12.34567890', '充值型 · 余额 $12.35'],
    ['0', '充值型 · 余额 $0.00'],
    [undefined, '充值型 · 余额 —'],
  ])('充值型在订阅摘要显示剩余余额 %s 且隐藏刷新订阅按钮', async (remaining_balance, expected) => {
    list.mockResolvedValueOnce([enterpriseFixture({ billing_mode: 'balance', remaining_balance, subscriptions: [] })])
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-testid="enterprise-list-balance"]').text()).toBe(expected)
    expect(wrapper.find('[data-testid="enterprise-refresh-subscriptions"]').exists()).toBe(false)
  })

  it('停用充值型企业时弹窗展示余额而非无订阅文案', async () => {
    list.mockResolvedValueOnce([enterpriseFixture({ id: 9, name: '余额企业', billing_mode: 'balance', remaining_balance: '8.75000000', subscriptions: [] })])
    get.mockResolvedValueOnce(enterpriseFixture({ id: 9, name: '余额企业', billing_mode: 'balance', remaining_balance: '8.75000000', subscriptions: [] }))
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="enterprise-disable"]').trigger('click')
    await flushPromises()
    const message = confirmDialog(wrapper).props('message')
    expect(message).toContain('充值型')
    expect(message).toContain('$8.75')
    expect(message).not.toContain('$8.75000000')
    expect(message).not.toContain('无活动或待生效订阅')
  })

  it('切换英文后列表状态、订阅摘要和列头同时更新', async () => {
    list.mockResolvedValueOnce([enterpriseFixture()])
    const wrapper = mountView()
    await flushPromises()
    i18n.global.locale.value = 'en'
    enterpriseTestLocale.value = 'en'
    await flushPromises()
    expect(wrapper.text()).toContain('Enabled')
    expect(wrapper.text()).toContain('Business (Active, weekly limit 100.00)')
    expect(wrapper.text()).not.toContain('创建时间')
  })

  it('活动企业展示停用入口、不展示启用入口', async () => {
    list.mockResolvedValueOnce([enterpriseFixture()])
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="enterprise-enable"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="enterprise-disable"]').exists()).toBe(true)
  })

  it('停用企业展示启用入口，确认后调用启用接口并刷新列表', async () => {
    list.mockResolvedValue([enterpriseFixture({ status: 'disabled' })])
    enable.mockResolvedValueOnce({ success: true })
    const wrapper = mountView()
    await flushPromises()

    const enableButton = wrapper.find('[data-testid="enterprise-enable"]')
    expect(enableButton.exists()).toBe(true)
    await enableButton.trigger('click')
    await flushPromises()

    expect(confirmDialog(wrapper).props('show')).toBe(true)
    expect(confirmDialog(wrapper).props('title')).toBe('启用企业')
    expect(confirmDialog(wrapper).props('message')).toContain('启用 云川数据')
    expect(enable).not.toHaveBeenCalled()

    confirmDialog(wrapper).vm.$emit('confirm')
    await flushPromises()

    expect(enable).toHaveBeenCalledWith(1, '平台运营确认启用')
    expect(list).toHaveBeenCalledTimes(2)
  })

  it('停用前先拉取实时影响面，取消确认时不调用停用接口', async () => {
    list.mockResolvedValue([enterpriseFixture()])
    get.mockResolvedValueOnce(enterpriseFixture())
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="enterprise-disable"]').trigger('click')
    await flushPromises()

    expect(get).toHaveBeenCalledWith(1)
    expect(confirmDialog(wrapper).props('title')).toBe('停用企业')
    expect(confirmDialog(wrapper).props('message')).toContain('停用 云川数据')

    confirmDialog(wrapper).vm.$emit('cancel')
    await flushPromises()
    expect(confirmDialog(wrapper).props('show')).toBe(false)
    expect(disable).not.toHaveBeenCalled()
  })

  it('刷新订阅会调用同步接口并以重新加载的数据替换展示结果', async () => {
    list.mockResolvedValue([enterpriseFixture({ subscriptions: [] })])
    refreshSubscriptions.mockResolvedValueOnce({ action: 'linked', upstream_user_subscription_id: 2, enterprise_subscription_id: 3 })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="enterprise-refresh-subscriptions"]').trigger('click')
    await flushPromises()

    expect(refreshSubscriptions).toHaveBeenCalledWith(1)
    expect(list).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-testid="enterprise-no-subscriptions"]').text()).toBe('无订阅')
  })

  it('同步成功但重新加载失败时清空旧显示并提示来源不可用', async () => {
    list.mockResolvedValueOnce([enterpriseFixture()]).mockRejectedValueOnce(new Error('service unavailable'))
    refreshSubscriptions.mockResolvedValueOnce({ action: 'unchanged', upstream_user_subscription_id: 1, enterprise_subscription_id: 1 })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="enterprise-refresh-subscriptions"]').trigger('click')
    await flushPromises()

    expect(refreshSubscriptions).toHaveBeenCalledWith(1)
    expect(wrapper.find('[data-testid="enterprises-source-unavailable"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="enterprise-no-subscriptions"]').exists()).toBe(false)
  })

  it('改域名弹窗输入新域名后调用修改接口', async () => {
    list.mockResolvedValue([enterpriseFixture()])
    updateHost.mockResolvedValueOnce({ success: true })
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="enterprise-update-host"]').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('yunchuan.example.com')
    await wrapper.get('[data-testid="enterprise-host-input"] input').setValue('Renamed.Example.COM')
    await wrapper.get('[data-testid="enterprise-host-submit"]').trigger('click')
    await flushPromises()

    expect(updateHost).toHaveBeenCalledWith(1, 'renamed.example.com', '平台运营修改入口域名')
  })

  it('改域名弹窗对非法域名就地报错且不调用接口', async () => {
    list.mockResolvedValue([enterpriseFixture()])
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="enterprise-update-host"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="enterprise-host-input"] input').setValue('bad host!')
    await wrapper.get('[data-testid="enterprise-host-submit"]').trigger('click')
    await flushPromises()

    expect(updateHost).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('域名格式不正确')
  })
})
