import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { enterpriseAPI } from '@/api/enterprise'
import type { EnterpriseBrand } from '@/types/enterprise'

export const DEFAULT_ENTERPRISE_TITLE = '企业工作台'
export const DEFAULT_ENTERPRISE_BODY = '使用企业管理员或员工账号安全访问组织资源。'
export const DEFAULT_ENTERPRISE_SLOGAN = '安全、统一的企业访问入口'

const platformBrandArtwork = new Set([
  '/logo.svg',
  '/brand/painuoyun-logo-light.svg',
  '/brand/painuoyun-logo-dark.svg',
  '/brand/painuoyun-icon.svg',
  '/brand/painuoyun-empty-state.svg',
])

export function resolveEnterpriseLogoAssets(brand: EnterpriseBrand | null) {
  const light = brand?.logo_url || ''
  const dark = brand?.logo_dark_url || ''
  const compact = brand?.compact_icon_url || ''
  const illustration = brand?.empty_illustration_url || ''
  const isCustom = (url: string) => Boolean(url) && !platformBrandArtwork.has(url)
  const customLogo = [light, dark, compact].find(isCustom)
  if (customLogo) {
    // A tenant can replace just one slot while the other slots still point to platform artwork.
    return {
      light: isCustom(light) ? light : customLogo,
      dark: isCustom(dark) ? dark : customLogo,
      compact: isCustom(compact) ? compact : customLogo,
      illustration: isCustom(illustration) ? illustration : customLogo,
    }
  }
  return { light, dark: dark || light, compact: compact || light, illustration: illustration || light }
}

function currentLocationHost(): string {
  if (typeof window === 'undefined') return ''
  return (window.location.host || '').trim().toLowerCase()
}

export function normalizeEnterpriseBrand(response: EnterpriseBrand): EnterpriseBrand {
  return {
    enterprise_name: response.enterprise_name?.trim() || '',
    title: response.title?.trim() || DEFAULT_ENTERPRISE_TITLE,
    body: response.body?.trim() || DEFAULT_ENTERPRISE_BODY,
    slogan: response.slogan?.trim() || DEFAULT_ENTERPRISE_SLOGAN,
    show_copyright: response.show_copyright ?? true,
    copyright_name: response.copyright_name?.trim() || '',
    background_style: response.background_style || 'neutral',
    login_layout: response.login_layout === 'split' ? 'split' : 'stacked',
    logo_url: response.logo_url?.trim() || '',
    logo_dark_url: response.logo_dark_url?.trim() || '',
    compact_icon_url: response.compact_icon_url?.trim() || '',
    empty_illustration_url: response.empty_illustration_url?.trim() || '',
    logo_sha256: response.logo_sha256 || '',
    logo_dark_sha256: response.logo_dark_sha256 || '',
    compact_icon_sha256: response.compact_icon_sha256 || '',
    empty_illustration_sha256: response.empty_illustration_sha256 || '',
    background_url: response.background_url || '/logo.svg',
    background_content_type: response.background_content_type || '',
    background_sha256: response.background_sha256 || '',
    background_size_bytes: response.background_size_bytes || 0,
    defaults: response.defaults,
  }
}

export const useEnterpriseBrandStore = defineStore('enterpriseBrand', () => {
  const host = ref<string>('')
  const brand = ref<EnterpriseBrand | null>(null)
  const loaded = ref(false)
  const loading = ref(false)
  const unavailable = ref(false)
  let inflight: Promise<EnterpriseBrand | null> | null = null
  let inflightHost = ''

  function syncHostScope(): string {
    const activeHost = currentLocationHost()
    if (host.value && host.value !== activeHost) {
      reset()
    }
    return activeHost
  }

  function reset() {
    host.value = ''
    brand.value = null
    loaded.value = false
    loading.value = false
    unavailable.value = false
    inflight = null
    inflightHost = ''
  }

  function setBrand(next: EnterpriseBrand) {
    host.value = currentLocationHost()
    brand.value = normalizeEnterpriseBrand(next)
    loaded.value = true
    unavailable.value = false
  }

  async function ensureLoaded(force = false): Promise<EnterpriseBrand | null> {
    const activeHost = syncHostScope()
    if (!force && loaded.value && host.value === activeHost) {
      return brand.value
    }
    if (!force && inflight && inflightHost === activeHost) {
      return inflight
    }
    loading.value = true
    inflightHost = activeHost
    const currentPromise = enterpriseAPI
      .getBrand()
      .then((res) => {
        if (currentLocationHost() !== activeHost) {
          return null
        }
        host.value = activeHost
        brand.value = normalizeEnterpriseBrand(res)
        loaded.value = true
        unavailable.value = false
        return brand.value
      })
      .catch(() => {
        if (currentLocationHost() !== activeHost) {
          return null
        }
        host.value = activeHost
        brand.value = null
        loaded.value = true
        unavailable.value = true
        return null
      })
      .finally(() => {
        if (inflight === currentPromise) {
          inflight = null
          inflightHost = ''
          loading.value = false
        }
      })
    inflight = currentPromise
    return currentPromise
  }

  const activeBrand = computed(() => {
    const activeHost = currentLocationHost()
    if (host.value && host.value !== activeHost) return null
    return brand.value
  })

  const enterpriseName = computed(() => activeBrand.value?.enterprise_name || DEFAULT_ENTERPRISE_TITLE)
  const logoAssets = computed(() => resolveEnterpriseLogoAssets(activeBrand.value))
  const lightLogoUrl = computed(() => logoAssets.value.light)
  const darkLogoUrl = computed(() => logoAssets.value.dark)
  const compactIconUrl = computed(() => logoAssets.value.compact)
  const emptyIllustrationUrl = computed(() => logoAssets.value.illustration)
  const faviconUrl = compactIconUrl
  const showCopyright = computed(() => activeBrand.value ? activeBrand.value.show_copyright !== false : false)
  const copyrightName = computed(() => activeBrand.value?.copyright_name || activeBrand.value?.enterprise_name || '')
  const isPainuoyunGradient = computed(() => activeBrand.value?.background_style === 'painuoyun_gradient')

  return {
    host,
    brand,
    loaded,
    loading,
    unavailable,
    activeBrand,
    enterpriseName,
    lightLogoUrl,
    darkLogoUrl,
    compactIconUrl,
    emptyIllustrationUrl,
    faviconUrl,
    showCopyright,
    copyrightName,
    isPainuoyunGradient,
    syncHostScope,
    ensureLoaded,
    setBrand,
    reset,
  }
})
