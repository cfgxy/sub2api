import { flushPromises, mount } from '@vue/test-utils'
import ElementPlus from 'element-plus'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import Icon from '@/components/icons/Icon.vue'
import enterpriseBrandEditorSource from '@/components/enterprise/EnterpriseBrandEditor.vue?raw'

const { getAdminBrand, updateBrand, uploadBrandAsset, restoreBrandDefaults } = vi.hoisted(() => ({
  getAdminBrand: vi.fn(),
  updateBrand: vi.fn(),
  uploadBrandAsset: vi.fn(),
  restoreBrandDefaults: vi.fn(),
}))

vi.mock('@/api/enterprise', () => ({
  enterpriseAPI: {
    getAdminBrand,
    updateBrand,
    uploadBrandAsset,
    restoreBrandDefaults,
  },
}))

const defaultBrand = {
  enterprise_name: 'Acme',
  title: '企业工作台',
  body: '使用企业管理员或员工账号安全访问组织资源。',
  slogan: '安全、统一的企业访问入口',
  show_copyright: true,
  copyright_name: 'Acme',
  background_style: 'painuoyun_gradient',
  logo_url: '',
  logo_dark_url: '',
  compact_icon_url: '',
  empty_illustration_url: '',
  background_url: '/logo.svg',
  background_content_type: '',
  background_sha256: '',
  background_size_bytes: 0,
}

const originalLocation = window.location

async function mountBrandView(hostname = originalLocation.hostname, pathname = '/enterprise/admin/brand') {
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: { ...originalLocation, host: hostname, hostname, pathname },
  })
  vi.resetModules()
  const pinia = createPinia()
  setActivePinia(pinia)
  const { default: EnterpriseBrandView } = await import('../EnterpriseBrandView.vue')
  return mount(EnterpriseBrandView, { global: { plugins: [pinia, ElementPlus] } })
}

describe('EnterpriseBrandView', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    getAdminBrand.mockResolvedValue({ ...defaultBrand })
  })

  afterEach(() => {
    Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
    vi.resetModules()
  })

  it('renders the preview without a shield icon and shows the static field limits', async () => {
    const wrapper = await mountBrandView()
    expect(getAdminBrand).toHaveBeenCalledWith({ suppressUnavailableRedirect: true })
    await flushPromises()

    expect(wrapper.findComponent(Icon).exists()).toBe(false)
    expect(wrapper.text()).toContain('标题上限')
    expect(wrapper.text()).toContain('40 字符')
    expect(wrapper.text()).toContain('正文上限')
    expect(wrapper.text()).toContain('120 字符')
    expect(wrapper.text()).toContain('Slogan 上限')
    expect(wrapper.text()).toContain('60 字符')
    wrapper.unmount()
  })

  it('keeps the preview container and copy positioned for both the default and custom background', async () => {
    const wrapper = await mountBrandView('tenant.ainoriahub.com')
    await flushPromises()

    const preview = wrapper.get('.preview')
    expect(enterpriseBrandEditorSource).toContain('.preview{position:relative;aspect-ratio:16/10;border-radius:8px;background:#173f3d center/cover;color:white;overflow:hidden}')
    expect(enterpriseBrandEditorSource).toContain('.preview-copy{position:absolute;left:0;right:0;bottom:0;padding:24px}')
    expect(preview.classes()).toContain('painuoyun-default-background')

    getAdminBrand.mockResolvedValue({
      ...defaultBrand,
      background_style: 'neutral',
      background_url: '/api/v1/enterprise/brand/background',
      background_sha256: 'a'.repeat(64),
    })
    await wrapper.findAll('.heading-actions button')[1].trigger('click')
    await flushPromises()

    expect(wrapper.get('.preview').classes()).not.toContain('painuoyun-default-background')
    expect(wrapper.get('.preview').attributes('style')).toContain('/api/v1/enterprise/brand/background')
    wrapper.unmount()
  })

  it('shows recommended pixel dimensions at the corresponding logo upload controls', async () => {
    const wrapper = await mountBrandView()
    await flushPromises()

    const uploadHint = (slot: string) => wrapper.get(`label:has([data-testid="brand-upload-${slot}"])`).text()
    expect(uploadHint('logo')).toContain('建议 160 × 160 像素，优先使用透明 PNG')
    expect(uploadHint('logo')).toContain('JPG / PNG / WebP，建议不超过 2 MB')
    wrapper.get('[data-testid="brand-more-assets"]').element.setAttribute('open', '')
    expect(uploadHint('logo-dark')).toContain('建议 160 × 160 像素')
    expect(uploadHint('compact-icon')).toContain('建议 128 × 128 像素')
    expect(uploadHint('background')).not.toContain('像素')
    wrapper.unmount()
  })

  it('persists the selected login layout with the existing brand and reads it back', async () => {
    getAdminBrand.mockResolvedValueOnce({ ...defaultBrand, login_layout: 'stacked', logo_url: '/brand/tenant.png' })
    updateBrand.mockResolvedValue({ ...defaultBrand, login_layout: 'split', logo_url: '/brand/tenant.png' })
    const wrapper = await mountBrandView()
    await flushPromises()
    const layout = wrapper.get<HTMLSelectElement>('#enterprise-brand-login-layout')
    expect(layout.element.value).toBe('stacked')
    await layout.setValue('split')
    expect(updateBrand).not.toHaveBeenCalled()
    await wrapper.get('button.el-button--primary').trigger('click')
    await flushPromises()
    expect(updateBrand).toHaveBeenCalledWith(expect.objectContaining({ login_layout: 'split', background_url: defaultBrand.background_url }))
    expect(layout.element.value).toBe('split')
    expect(wrapper.get('[data-testid="brand-preview-logo"] img').attributes('src')).toBe('/brand/tenant.png')
    wrapper.unmount()
  })

  it('submits updated brand copy and copyright fields', async () => {
    const storedBrand = {
      ...defaultBrand,
      enterprise_name: 'Acme Sub2API 团队',
      title: 'Sub2API 专属工作台',
      body: '保留 Sub2API 作为企业业务文案',
      slogan: 'Sub2API 企业入口',
    }
    getAdminBrand.mockResolvedValue(storedBrand)
    updateBrand.mockResolvedValue({ ...storedBrand, title: '已调整的企业标题' })
    const wrapper = await mountBrandView('tenant.ainoriahub.com')
    await flushPromises()

    await wrapper.get('[data-testid="brand-field-title"]').setValue('已调整的企业标题')
    await wrapper.get('button.el-button--primary').trigger('click')
    await flushPromises()

    expect(updateBrand).toHaveBeenCalledWith(expect.objectContaining({
      enterprise_name: storedBrand.enterprise_name,
      title: '已调整的企业标题',
      body: storedBrand.body,
      slogan: storedBrand.slogan,
      show_copyright: true,
      copyright_name: 'Acme',
    }))
    expect(wrapper.find('[data-testid="brand-saved-banner"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('supports restore-defaults and preserves existing preview when upload fails', async () => {
    const wrapper = await mountBrandView()
    await flushPromises()

    uploadBrandAsset.mockRejectedValueOnce(new Error('storage failed'))
    const fileInput = wrapper.get('[data-testid="brand-upload-background"]')
    const pngFile = new File([new Uint8Array([137, 80, 78, 71])], 'bg.png', { type: 'image/png' })
    Object.defineProperty(fileInput.element, 'files', { value: [pngFile], configurable: true })
    await fileInput.trigger('change')
    await flushPromises()

    expect(wrapper.get('[data-testid="brand-validation-error"]').text()).toContain('上传失败')
    expect(wrapper.get('.preview').classes()).toContain('painuoyun-default-background')

    restoreBrandDefaults.mockResolvedValueOnce({ ...defaultBrand, enterprise_name: '初始默认' })
    await wrapper.findAll('.heading-actions button')[0].trigger('click')
    await flushPromises()
    expect(restoreBrandDefaults).toHaveBeenCalledWith('all')
    expect(wrapper.text()).toContain('初始默认')
    wrapper.unmount()
  })
})
