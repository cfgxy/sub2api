import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import shellSource from './EnterpriseAuthShell.vue?raw'

const getBrand = vi.hoisted(() => vi.fn())

vi.mock('@/api/enterprise', () => ({
  enterpriseAPI: { getBrand },
}))

class FakeImage {
  onload: (() => void) | null = null
  onerror: (() => void) | null = null
  private _src = ''
  get src() { return this._src }
  set src(value: string) {
    this._src = value
    queueMicrotask(() => FakeImage.behavior(this))
  }
  static behavior: (image: FakeImage) => void = (image) => image.onload?.()
}

const brandResponse = {
  enterprise_name: 'Acme',
  title: 'Acme 工作台',
  body: '企业访问',
  slogan: '安全入口',
  show_copyright: true,
  copyright_name: 'Acme',
  background_style: 'painuoyun_gradient',
  logo_url: '',
  logo_dark_url: '',
  compact_icon_url: '',
  empty_illustration_url: '',
  background_url: '/api/v1/enterprise/brand/background',
  background_content_type: 'image/png',
  background_sha256: 'a'.repeat(64),
  background_size_bytes: 128,
}

const originalLocation = window.location

async function mountShell(hostname = originalLocation.hostname, pathname = '/enterprise/login', props: { authLayout?: boolean; configurableLayout?: boolean } = {}) {
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: { ...originalLocation, host: hostname, hostname, pathname },
  })
  vi.resetModules()
  const pinia = createPinia()
  setActivePinia(pinia)
  const { default: EnterpriseAuthShell } = await import('./EnterpriseAuthShell.vue')
  return mount(EnterpriseAuthShell, {
    props,
    global: { plugins: [pinia] },
    slots: { default: '<div>登录表单</div>' },
  })
}

afterEach(() => {
  Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
  vi.unstubAllGlobals()
  vi.resetModules()
})

describe('EnterpriseAuthShell brand background & normalization', () => {
  it.each([
    ['split', true, true],
    ['stacked', true, false],
    [undefined, true, false],
    ['split', false, false],
  ] as const)('applies the layout %s only on opted-in auth screens', async (loginLayout, configurableLayout, expectSplit) => {
    getBrand.mockResolvedValue({ ...brandResponse, login_layout: loginLayout, background_url: '/logo.svg', logo_url: '/brand/acme.png' })
    const wrapper = await mountShell('tenant.example.com', '/enterprise/login', { authLayout: true, configurableLayout })
    await flushPromises()
    expect(wrapper.find('.auth-layout-split').exists()).toBe(expectSplit)
    expect(wrapper.get('.enterprise-auth-logo img').attributes('src')).toBe('/brand/acme.png')
    expect(wrapper.get('.auth-panel').text()).toContain('登录表单')
    expect(wrapper.find('.auth-masthead').exists()).toBe(expectSplit)
    if (expectSplit) {
      expect(wrapper.get('.auth-masthead').text()).toContain('Acme')
      expect(wrapper.get('.auth-brand h1').text()).toBe('Acme 工作台')
      expect(wrapper.get('.auth-panel [data-testid="enterprise-safety-notice"]').text()).toContain('仅限授权企业成员访问')
      expect(wrapper.find('.enterprise-auth-background').exists()).toBe(false)
    }
    expect(wrapper.get('[data-testid="enterprise-safety-notice"]').text()).toContain('仅限授权企业成员访问')
    wrapper.unmount()
  })
  it('applies the controlled background resource and its content hash once the image is verified loadable', async () => {
    FakeImage.behavior = (image) => image.onload?.()
    vi.stubGlobal('Image', FakeImage)
    getBrand.mockResolvedValue(brandResponse)

    const wrapper = await mountShell()
    await flushPromises()
    await flushPromises()

    expect(wrapper.get('.auth-background').attributes('style')).toContain(
      'url("/api/v1/enterprise/brand/background?v=' + 'a'.repeat(64) + '")',
    )
    expect(wrapper.text()).toContain('Acme 工作台')
    wrapper.unmount()
  })

  it('falls back to painuoyun gradient only when background_style is painuoyun_gradient and image load fails', async () => {
    FakeImage.behavior = (image) => image.onerror?.()
    vi.stubGlobal('Image', FakeImage)
    getBrand.mockResolvedValue(brandResponse)

    const wrapper = await mountShell()
    await flushPromises()
    await flushPromises()

    const style = wrapper.get('.auth-background').attributes('style') || ''
    expect(wrapper.get('.auth-background').classes()).toContain('painuoyun-default-background')
    expect(style).not.toContain('/api/v1/enterprise/brand/background')
    wrapper.unmount()
  })

  it('renders title, body, custom logo, and hides copyright while retaining safety notice in authLayout mode', async () => {
    getBrand.mockResolvedValue({
      ...brandResponse,
      enterprise_name: 'Token1024 代理商',
      title: '代理商专用登录',
      body: '请使用代理商企业账号登录',
      slogan: '极速接入',
      show_copyright: false,
      copyright_name: '',
      background_style: 'neutral',
      logo_url: '/api/v1/enterprise/brand/assets/logo?v=abc',
      logo_dark_url: '/api/v1/enterprise/brand/assets/logo_dark?v=def',
      background_url: '/logo.svg',
    })

    const wrapper = await mountShell('token1024.top', '/enterprise/login', { authLayout: true })
    await flushPromises()

    expect(wrapper.text()).toContain('Token1024 代理商')
    expect(wrapper.text()).toContain('代理商专用登录')
    expect(wrapper.text()).toContain('请使用代理商企业账号登录')
    expect(wrapper.text()).toContain('极速接入')
    expect(wrapper.find('[data-testid="enterprise-brand-intro"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="enterprise-safety-notice"]').text()).toContain('仅限授权企业成员访问')
    expect(wrapper.find('[data-testid="auth-copyright"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('派诺云')
    expect(wrapper.find('img[src="/api/v1/enterprise/brand/assets/logo?v=abc"]').exists()).toBe(true)
    expect(wrapper.find('img[src="/api/v1/enterprise/brand/assets/logo_dark?v=def"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('positions .enterprise-auth-background full-bleed and marks custom background visible in authLayout mode', async () => {
    expect(shellSource).toContain('.enterprise-auth-background{position:absolute;inset:0;')
    expect(shellSource).toContain('background-size:cover')

    FakeImage.behavior = (image) => image.onload?.()
    vi.stubGlobal('Image', FakeImage)
    getBrand.mockResolvedValue({ ...brandResponse, background_style: 'neutral' })

    const wrapper = await mountShell('token1024.example.com', '/enterprise/login', { authLayout: true })
    await flushPromises()
    await flushPromises()

    const bg = wrapper.get('.enterprise-auth-background')
    expect(bg.classes()).toContain('has-custom-background')
    expect(bg.attributes('style')).toContain('url("/api/v1/enterprise/brand/background?v=' + 'a'.repeat(64) + '")')
    wrapper.unmount()
  })
})
