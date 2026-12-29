import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ElementPlus from 'element-plus'
import { createPinia, setActivePinia } from 'pinia'
import { i18n, loadLocaleMessages } from '@/i18n'
import EnterpriseBrandPresetsView from '../EnterpriseBrandPresetsView.vue'
import { enterpriseTestLocale } from './enterpriseTestI18n'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: (await import('./enterpriseTestI18n')).useEnterpriseTestI18n,
}))

const { listBrandPresets, createBrandPreset, updateBrandPreset, disableBrandPreset, enableBrandPreset, uploadBrandPresetAsset } = vi.hoisted(() => ({
  listBrandPresets: vi.fn(),
  createBrandPreset: vi.fn(),
  updateBrandPreset: vi.fn(),
  disableBrandPreset: vi.fn(),
  enableBrandPreset: vi.fn(),
  uploadBrandPresetAsset: vi.fn(),
}))

vi.mock('@/api/enterprisePlatform', () => ({
  enterprisePlatformAPI: {
    listBrandPresets,
    createBrandPreset,
    updateBrandPreset,
    disableBrandPreset,
    enableBrandPreset,
    uploadBrandPresetAsset,
  },
}))

vi.mock('vue-router', () => ({
  RouterLink: { template: '<a><slot /></a>' },
}))

const builtinPainuoyun = {
  id: '00000000-0000-0000-0000-000000000599',
  code: 'painuoyun_default',
  name: '派诺云（默认）',
  is_builtin: true,
  is_default: true,
  status: 'active' as const,
  brand_name: '派诺云',
  title: '企业工作台',
  body: '使用企业管理员或员工账号安全访问组织资源。',
  slogan: '安全、统一的企业访问入口',
  show_copyright: true,
  copyright_name: '派诺云',
  background_style: 'painuoyun_gradient',
  logo_url: '/brand/painuoyun-logo-light.svg',
  logo_dark_url: '/brand/painuoyun-logo-dark.svg',
  compact_icon_url: '/brand/painuoyun-icon.svg',
  empty_illustration_url: '/brand/painuoyun-empty-state.svg',
  background_url: '/logo.svg',
  created_at: '2026-12-08T00:00:00Z',
  updated_at: '2026-12-08T00:00:00Z',
}

const builtinReseller = {
  ...builtinPainuoyun,
  id: '00000000-0000-0000-0000-000000000598',
  code: 'reseller_default',
  name: '代理商预置',
  is_default: false,
  brand_name: '',
  show_copyright: false,
  copyright_name: '',
  background_style: 'neutral',
  logo_url: '',
  logo_dark_url: '',
  compact_icon_url: '',
  empty_illustration_url: '',
}

describe('EnterpriseBrandPresetsView', () => {
  beforeEach(async () => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    await loadLocaleMessages('zh')
    i18n.global.locale.value = 'zh'
    enterpriseTestLocale.value = 'zh'
    listBrandPresets.mockResolvedValue([builtinPainuoyun, builtinReseller])
  })

  it('lists presets, allows creating a new preset, and toggles non-default preset status', async () => {
    const wrapper = mount(EnterpriseBrandPresetsView, {
      global: {
        plugins: [i18n, ElementPlus],
        stubs: { PlatformEnterpriseShell: { template: '<div><slot /></div>' } },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="preset-item-painuoyun_default"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="preset-item-reseller_default"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="preset-toggle-painuoyun_default"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="preset-toggle-reseller_default"]').exists()).toBe(true)

    disableBrandPreset.mockResolvedValueOnce({ ...builtinReseller, status: 'disabled' })
    await wrapper.get('[data-testid="preset-toggle-reseller_default"]').trigger('click')
    await flushPromises()
    expect(disableBrandPreset).toHaveBeenCalledWith(builtinReseller.id)

    await wrapper.get('[data-testid="brand-preset-create-btn"]').trigger('click')
    await wrapper.get('[data-testid="preset-meta-name"]').setValue('华东代理商')
    await wrapper.get('[data-testid="brand-field-name"]').setValue('华东云')
    createBrandPreset.mockResolvedValueOnce({ ...builtinReseller, id: 'preset-new', code: 'huadong', name: '华东代理商', brand_name: '华东云' })
    await wrapper.get('[data-testid="brand-preset-save-btn"]').trigger('click')
    await flushPromises()

    expect(createBrandPreset).toHaveBeenCalledWith(expect.objectContaining({
      name: '华东代理商',
      brand_name: '华东云',
      show_copyright: false,
    }))
    wrapper.unmount()
  })
})
