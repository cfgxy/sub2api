import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useEnterpriseBrandStore } from '../enterpriseBrand'

const getBrand = vi.hoisted(() => vi.fn())

vi.mock('@/api/enterprise', () => ({
  enterpriseAPI: { getBrand },
}))

const originalLocation = window.location

function setHost(host: string) {
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: { ...originalLocation, host, hostname: host.split(':')[0], pathname: '/enterprise/login' },
  })
}

describe('useEnterpriseBrandStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    setHost('tenant-a.example.com')
  })

  it('scopes cached brand to current host and resets cleanly when switching hosts in one browser', async () => {
    getBrand.mockResolvedValueOnce({
      enterprise_name: '企业 A',
      title: 'A 工作台',
      body: 'A 简介',
      slogan: 'A 标语',
      show_copyright: true,
      copyright_name: '企业 A',
      background_style: 'painuoyun_gradient',
      logo_url: '/api/v1/enterprise/brand/assets/logo?v=111',
      background_url: '/logo.svg',
      background_content_type: '',
      background_sha256: '',
      background_size_bytes: 0,
    })

    const store = useEnterpriseBrandStore()
    await store.ensureLoaded()
    expect(store.enterpriseName).toBe('企业 A')
    expect(store.lightLogoUrl).toBe('/api/v1/enterprise/brand/assets/logo?v=111')

    // Switching host to Tenant B must never leak Tenant A brand.
    setHost('tenant-b.example.com')
    store.syncHostScope()
    expect(store.activeBrand).toBeNull()

    getBrand.mockResolvedValueOnce({
      enterprise_name: '代理商 B',
      title: 'B 工作台',
      body: 'B 简介',
      slogan: 'B 标语',
      show_copyright: false,
      copyright_name: '',
      background_style: 'neutral',
      logo_url: '/api/v1/enterprise/brand/assets/logo?v=222',
      background_url: '/logo.svg',
      background_content_type: '',
      background_sha256: '',
      background_size_bytes: 0,
    })

    await store.ensureLoaded()
    expect(getBrand).toHaveBeenCalledTimes(2)
    expect(store.enterpriseName).toBe('代理商 B')
    expect(store.showCopyright).toBe(false)
    expect(store.lightLogoUrl).toBe('/api/v1/enterprise/brand/assets/logo?v=222')
  })

  it.each([
    { logo_url: '/api/v1/enterprise/brand/assets/logo?v=custom' },
    { logo_dark_url: '/api/v1/enterprise/brand/assets/logo_dark?v=custom' },
    { compact_icon_url: '/api/v1/enterprise/brand/assets/compact_icon?v=custom' },
  ])('reuses a custom logo instead of inherited platform artwork: %j', (override) => {
    const store = useEnterpriseBrandStore()
    const customLogoUrl = Object.values(override)[0]
    store.setBrand({
      enterprise_name: '企业 A', title: '', body: '', slogan: '',
      logo_url: '/brand/painuoyun-logo-light.svg',
      logo_dark_url: '/brand/painuoyun-logo-dark.svg',
      compact_icon_url: '/brand/painuoyun-icon.svg',
      empty_illustration_url: '/brand/painuoyun-empty-state.svg',
      background_url: '/logo.svg', background_content_type: '', background_sha256: '', background_size_bytes: 0,
      ...override,
    })

    expect(store.lightLogoUrl).toBe(customLogoUrl)
    expect(store.darkLogoUrl).toBe(customLogoUrl)
    expect(store.compactIconUrl).toBe(customLogoUrl)
    expect(store.faviconUrl).toBe(customLogoUrl)
    expect(store.emptyIllustrationUrl).toBe(customLogoUrl)
  })

  it('clears tenant brand on unbound host error without falling back to another tenant', async () => {
    getBrand.mockRejectedValueOnce(new Error('unbound host'))
    const store = useEnterpriseBrandStore()
    await store.ensureLoaded()

    expect(store.unavailable).toBe(true)
    expect(store.activeBrand).toBeNull()
    expect(store.lightLogoUrl).toBe('')
    expect(store.showCopyright).toBe(false)
  })
})
