import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ElementPlus from 'element-plus'
import { createPinia, setActivePinia } from 'pinia'
import { i18n, loadLocaleMessages } from '@/i18n'
import EnterpriseCreateView from '../EnterpriseCreateView.vue'
import { enterpriseTestLocale } from './enterpriseTestI18n'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: (await import('./enterpriseTestI18n')).useEnterpriseTestI18n,
}))

const { create, listUsers, listEnterprises, listBrandPresets } = vi.hoisted(() => ({
  create: vi.fn(),
  listUsers: vi.fn(),
  listEnterprises: vi.fn(),
  listBrandPresets: vi.fn(),
}))

vi.mock('@/api/enterprisePlatform', () => ({
  enterprisePlatformAPI: {
    create,
    list: listEnterprises,
    listBrandPresets,
  },
}))
vi.mock('@/api/admin/users', () => ({ list: listUsers }))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn(), showWarning: vi.fn() }),
}))
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  RouterLink: { template: '<a><slot /></a>' },
}))

describe('EnterpriseCreateView 品牌预置选择与独立调整', () => {
  beforeEach(async () => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    vi.stubGlobal('scrollTo', vi.fn())
    await loadLocaleMessages('zh')
    i18n.global.locale.value = 'zh'
    enterpriseTestLocale.value = 'zh'
    listEnterprises.mockResolvedValue([])
    listBrandPresets.mockResolvedValue([
      {
        id: 'preset-painuoyun',
        code: 'painuoyun_default',
        name: '派诺云（默认）',
        is_builtin: true,
        is_default: true,
        status: 'active',
        brand_name: '派诺云',
        title: '企业工作台',
        body: '简介',
        slogan: '标语',
        show_copyright: true,
        copyright_name: '派诺云',
        background_style: 'painuoyun_gradient',
        logo_url: '/brand/painuoyun-logo-light.svg',
        logo_dark_url: '/brand/painuoyun-logo-dark.svg',
        compact_icon_url: '/brand/painuoyun-icon.svg',
        empty_illustration_url: '/brand/painuoyun-empty-state.svg',
        background_url: '/logo.svg',
      },
      {
        id: 'preset-reseller',
        code: 'reseller_default',
        name: '代理商预置',
        is_builtin: true,
        is_default: false,
        status: 'active',
        brand_name: '',
        title: '企业工作台',
        body: '简介',
        slogan: '标语',
        show_copyright: false,
        copyright_name: '',
        background_style: 'neutral',
        logo_url: '',
        logo_dark_url: '',
        compact_icon_url: '',
        empty_illustration_url: '',
        background_url: '/logo.svg',
      },
    ])
  })

  it('defaults to default preset, allows switching preset & overriding copy without overwriting portal_host', async () => {
    const wrapper = mount(EnterpriseCreateView, {
      global: {
        plugins: [i18n, ElementPlus],
        stubs: { teleport: true, PlatformEnterpriseShell: { template: '<div><slot /></div>' } },
      },
    })
    await flushPromises()

    expect((wrapper.vm as unknown as { selectedPresetId: string }).selectedPresetId).toBe('preset-painuoyun')

    const vm = wrapper.vm as unknown as {
      onSelectPreset: (id: string) => void
      form: { name: string; portal_host: string; dedicated_upstream_user_id: number; seat_count: number; reason: string }
      selectedUser: { id: number; status: string; subscriptions: unknown[] }
      submit: () => Promise<void>
    }
    vm.onSelectPreset('preset-reseller')
    await flushPromises()

    await wrapper.get('[data-testid="brand-field-name"]').setValue('Token1024 云')
    await wrapper.get('[data-testid="brand-field-title"]').setValue('代理商门户')

    vm.form.name = 'Token1024'
    vm.form.portal_host = 'token1024.example.com'
    vm.form.dedicated_upstream_user_id = 9
    vm.form.reason = '开通代理商'
    vm.selectedUser = {
      id: 9,
      status: 'active',
      subscriptions: [{ status: 'active', starts_at: '2025-01-01T00:00:00Z', expires_at: '2099-01-01T00:00:00Z', group: { status: 'active', weekly_limit_usd: 10 } }],
    }
    create.mockResolvedValueOnce({ id: 42, dedicated_upstream_user_id: 9, portal_host: 'token1024.example.com' })

    await vm.submit()
    await flushPromises()

    expect(create).toHaveBeenCalledWith(expect.objectContaining({
      portal_host: 'token1024.example.com',
      brand_preset_id: 'preset-reseller',
      brand_override: expect.objectContaining({
        brand_name: 'Token1024 云',
        title: '代理商门户',
        show_copyright: false,
      }),
    }))
    wrapper.unmount()
  })
})
