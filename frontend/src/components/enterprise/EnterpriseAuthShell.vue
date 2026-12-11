<template>
  <AuthLayout
    v-if="authLayout"
    enterprise
    :split-layout="splitLayout"
    :show-copyright="brand.show_copyright"
    :copyright-name="brand.copyright_name || brand.enterprise_name"
  >
    <template #background>
      <div
        v-if="!splitLayout || usingCustomBackground || hasPresetBackground"
        class="enterprise-auth-background"
        :class="{
          'painuoyun-default-background': isPainuoyunGradient && !usingCustomBackground,
          'has-custom-background': usingCustomBackground,
        }"
        :style="backgroundStyle"
        aria-hidden="true"
      />
    </template>
    <template #masthead>
      <div v-if="splitLayout" class="enterprise-split-masthead">
        <span class="enterprise-auth-logo enterprise-split-mark">
          <template v-if="hasLogo">
            <img :src="lightLogoUrl" alt="" class="dark:hidden" />
            <img :src="darkLogoUrl" alt="" class="hidden dark:block" />
          </template>
          <span v-else aria-hidden="true">{{ brandMonogram }}</span>
        </span>
        <span>{{ brand.enterprise_name }}</span>
      </div>
    </template>
    <template #brand>
      <div v-if="splitLayout" class="enterprise-split-lead" data-testid="enterprise-brand-intro">
        <p class="enterprise-split-tag">{{ brand.enterprise_name }} 企业 AI 服务</p>
        <h1>{{ brand.title }}</h1>
        <p v-if="brand.body" class="enterprise-split-intro">{{ brand.body }}</p>
        <p v-if="brand.slogan" class="enterprise-split-slogan">{{ brand.slogan }}</p>
      </div>
      <template v-else>
        <div v-if="hasLogo" class="enterprise-auth-logo mx-auto flex h-12 items-center justify-center">
          <img :src="lightLogoUrl" :alt="brand.enterprise_name || '企业工作台'" class="h-10 w-auto max-w-[220px] object-contain dark:hidden" />
          <img :src="darkLogoUrl" :alt="brand.enterprise_name || '企业工作台'" class="hidden h-10 w-auto max-w-[220px] object-contain dark:block" />
        </div>
        <div
          v-else
          class="enterprise-auth-logo mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-gradient-to-br from-primary-500 to-primary-600 text-lg font-bold text-white shadow-sm"
        >
          {{ brandMonogram }}
        </div>
        <h1
          v-if="showBrandHeading"
          class="mt-3 text-2xl font-bold text-gray-900 dark:text-gray-100"
        >
          {{ brand.enterprise_name }}
        </h1>
        <p v-if="brand.slogan" class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ brand.slogan }}</p>
        <div
          v-if="brand.title || brand.body"
          data-testid="enterprise-brand-intro"
          class="mt-3 rounded-lg border border-gray-200/70 bg-white/80 px-3.5 py-2.5 text-left backdrop-blur-sm dark:border-dark-700/70 dark:bg-dark-800/80"
        >
          <p v-if="brand.title" class="text-sm font-semibold text-gray-900 dark:text-gray-100">{{ brand.title }}</p>
          <p v-if="brand.body" class="mt-0.5 text-xs leading-5 text-gray-600 dark:text-dark-300">{{ brand.body }}</p>
        </div>
      </template>
    </template>
    <slot />
    <template #panel-notice>
      <p v-if="splitLayout" class="enterprise-split-notice" data-testid="enterprise-safety-notice">仅限授权企业成员访问</p>
    </template>
    <template #footer>
      <slot name="footer" />
      <p v-if="splitLayout" class="enterprise-split-help">无法登录？请联系您的企业管理员。</p>
      <p v-else class="mt-2" data-testid="enterprise-safety-notice">仅限授权企业成员访问</p>
    </template>
  </AuthLayout>
  <main v-else class="enterprise-auth">
    <header class="topbar">
      <div class="wordmark">
        <img v-if="compactOrLightLogo" :src="compactOrLightLogo" :alt="brand.enterprise_name || '企业工作台'" class="h-7 w-7 object-contain" />
        <span v-else class="mark">{{ brandMonogram }}</span>
        <strong>{{ brand.enterprise_name }}</strong>
      </div>
      <span class="topbar-note">{{ brand.slogan }}</span>
    </header>
    <div
      class="auth-background"
      :class="{ 'painuoyun-default-background': isPainuoyunGradient && !usingCustomBackground }"
      :style="backgroundStyle"
      aria-hidden="true"
    />
    <div class="stage">
      <section class="auth-card">
        <p v-if="brand.title || brand.body" class="brand-intro">
          {{ brand.title }}<template v-if="brand.title && brand.body"> · </template>{{ brand.body }}
        </p>
        <slot />
      </section>
    </div>
    <footer class="auth-footer">仅限授权企业成员访问 · 不会在页面显示密码、Token 或完整 API Key</footer>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { getActivePinia } from 'pinia'
import { enterpriseAPI } from '@/api/enterprise'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import {
  DEFAULT_ENTERPRISE_BODY,
  DEFAULT_ENTERPRISE_SLOGAN,
  DEFAULT_ENTERPRISE_TITLE,
  normalizeEnterpriseBrand,
  resolveEnterpriseLogoAssets,
  useEnterpriseBrandStore,
} from '@/stores/enterpriseBrand'
import type { EnterpriseBrand } from '@/types/enterprise'

const props = defineProps<{ authLayout?: boolean; configurableLayout?: boolean }>()

const brand = reactive<EnterpriseBrand>({
  enterprise_name: '企业工作台',
  title: DEFAULT_ENTERPRISE_TITLE,
  body: DEFAULT_ENTERPRISE_BODY,
  slogan: DEFAULT_ENTERPRISE_SLOGAN,
  show_copyright: false,
  copyright_name: '',
  background_style: 'neutral',
  logo_url: '',
  logo_dark_url: '',
  compact_icon_url: '',
  empty_illustration_url: '',
  background_url: '/logo.svg',
  background_content_type: '',
  background_sha256: '',
  background_size_bytes: 0,
})

const customBackgroundVerified = ref(false)
const splitLayout = computed(() => props.configurableLayout === true && brand.login_layout === 'split')
const hasPresetBackground = computed(() => Boolean(brand.background_url?.startsWith('/brand/')))

function applyBrand(response: EnterpriseBrand) {
  const normalized = normalizeEnterpriseBrand(response)
  Object.assign(brand, normalized)
  if (!brand.enterprise_name) {
    brand.enterprise_name = DEFAULT_ENTERPRISE_TITLE
  }
}

// 数据库仍保留 background_object_key 不代表对象存储中的素材可读；先用 Image 探测真实加载结果，
// 加载失败（对象已删除/读取报错）时回退默认背景，避免入口消费失效 URL。
function verifyCustomBackground(url: string) {
  customBackgroundVerified.value = false
  if (typeof window === 'undefined' || typeof window.Image === 'undefined') return
  const probe = new window.Image()
  probe.onload = () => { customBackgroundVerified.value = true }
  probe.onerror = () => { customBackgroundVerified.value = false }
  probe.src = url
}

const isPainuoyunGradient = computed(() => brand.background_style === 'painuoyun_gradient')
const logoAssets = computed(() => resolveEnterpriseLogoAssets(brand))
const lightLogoUrl = computed(() => logoAssets.value.light)
const darkLogoUrl = computed(() => logoAssets.value.dark)
const compactOrLightLogo = computed(() => logoAssets.value.compact)
const hasLogo = computed(() => Boolean(lightLogoUrl.value))
const brandMonogram = computed(() => (brand.enterprise_name || 'E').trim().slice(0, 1).toUpperCase())
const showBrandHeading = computed(() => {
  if (!brand.enterprise_name) return false
  if (lightLogoUrl.value.includes('painuoyun-logo-') && brand.enterprise_name === '派诺云') return false
  return true
})

const usingCustomBackground = computed(() =>
  brand.background_url === '/api/v1/enterprise/brand/background' && customBackgroundVerified.value,
)

const backgroundStyle = computed(() => {
  if (!usingCustomBackground.value && isPainuoyunGradient.value) return {}
  if (!usingCustomBackground.value) {
    const fallbackUrl = brand.background_url && brand.background_url !== '/api/v1/enterprise/brand/background'
      ? brand.background_url
      : '/logo.svg'
    return { backgroundImage: `url("${fallbackUrl}")` }
  }
  const version = /^[a-f\d]{64}$/i.test(brand.background_sha256)
    ? `?v=${brand.background_sha256}`
    : ''
  return { backgroundImage: `url("${brand.background_url}${version}")` }
})

function syncBackgroundProbe() {
  if (brand.background_url === '/api/v1/enterprise/brand/background') {
    const version = /^[a-f\d]{64}$/i.test(brand.background_sha256) ? `?v=${brand.background_sha256}` : ''
    verifyCustomBackground(`${brand.background_url}${version}`)
  } else {
    customBackgroundVerified.value = false
  }
}

onMounted(async () => {
  if (getActivePinia()) {
    const brandStore = useEnterpriseBrandStore()
    watch(
      () => brandStore.activeBrand,
      (next) => {
        if (next) {
          applyBrand(next)
          syncBackgroundProbe()
        }
      },
      { immediate: true },
    )
    await brandStore.ensureLoaded()
    return
  }
  try {
    const response = await enterpriseAPI.getBrand()
    applyBrand(response)
    syncBackgroundProbe()
  } catch { /* 品牌来源不可用时保留受控默认值 */ }
})
</script>

<style scoped>
.enterprise-split-masthead{display:flex;align-items:center;gap:.7rem;font-weight:740;letter-spacing:.01em;overflow-wrap:anywhere}
.enterprise-split-mark{display:grid;place-items:center;flex:none;width:2.45rem;height:2.45rem;border-radius:.72rem;background:#0d634f;color:#fff;font-weight:820;overflow:hidden}
.enterprise-split-mark:has(img){background:transparent}
.enterprise-split-mark img{width:100%;height:100%;object-fit:contain}
.enterprise-split-lead{container-type:inline-size;max-width:34rem;overflow-wrap:anywhere}
.enterprise-split-lead .enterprise-split-tag{margin:0 0 1rem;color:var(--split-accent);font-weight:720;letter-spacing:.1em;font-size:.86rem}
/* Keep 12 full-width glyphs on a line without clipping longer titles. */
.enterprise-split-lead h1{font-size:2.5rem;font-size:min(2.5rem,8cqi);line-height:1.12;margin:0 0 1rem;letter-spacing:-.02em;color:var(--split-ink);font-weight:700}
.enterprise-split-lead .enterprise-split-intro,.enterprise-split-lead .enterprise-split-slogan{margin:0;max-width:26rem;color:var(--split-muted);font-size:1rem}
.enterprise-split-lead .enterprise-split-slogan{margin-top:.45rem;font-size:.9rem}
.enterprise-split-notice{border-top:1px solid var(--split-line);padding-top:.95rem;margin:1.15rem 0 0;color:var(--split-ink);font-size:.9rem;font-weight:700}
.enterprise-split-help{margin:.5rem 0 0;color:var(--split-muted)}
@media(max-width:767px){.enterprise-split-lead .enterprise-split-tag{margin-bottom:.45rem}.enterprise-split-lead h1{margin-bottom:.65rem}}
.enterprise-auth-background{position:absolute;inset:0;z-index:0;background-position:center;background-size:cover;background-repeat:no-repeat;pointer-events:none;opacity:.08}
.enterprise-auth-background.has-custom-background{opacity:.35}
.enterprise-auth-background.painuoyun-default-background,.auth-background.painuoyun-default-background{opacity:1;background:radial-gradient(circle at 18% 14%,rgba(94,234,212,.5),transparent 28%),linear-gradient(135deg,#f0fdfa,#ccfbf1 52%,#99f6e4)}
:global(.dark) .enterprise-auth-background.painuoyun-default-background,:global(.dark) .auth-background.painuoyun-default-background{background:radial-gradient(circle at 18% 14%,rgba(20,184,166,.28),transparent 32%),linear-gradient(135deg,#042f2e,#0f172a 58%,#020617)}
.enterprise-auth{position:relative;min-height:100vh;background:#f0f2f5;color:#172033;isolation:isolate}.auth-background{position:absolute;inset:64px 0 0;z-index:-1;background-position:center;background-size:cover;opacity:.16}.topbar{position:relative;z-index:1;display:flex;align-items:center;justify-content:space-between;height:64px;padding:0 max(20px,calc((100vw - 1328px)/2));background:#fff;border-bottom:1px solid #dfe3ea}.wordmark{display:flex;align-items:center;gap:10px;font-size:17px}.wordmark strong{font-weight:750}.mark{display:grid;width:28px;height:28px;place-items:center;border-radius:7px;background:#2563eb;color:#fff;font-size:14px;font-weight:800}.topbar-note{color:#667085;font-size:12px}.stage{position:relative;z-index:1;display:grid;place-items:center;min-height:calc(100vh - 64px - 52px);padding:48px 24px}.auth-card{position:relative;width:440px;max-width:100%;padding:32px 32px 28px;background:#fff;border:1px solid #dfe3ea;border-radius:8px;box-shadow:0 18px 42px rgba(25,35,55,.08)}.auth-card:before{content:"";position:absolute;left:0;top:28px;bottom:28px;width:3px;background:#2563eb;border-radius:0 2px 2px 0}.brand-intro{margin:0 0 16px 8px;color:#667085;font-size:12px;line-height:1.6}.auth-card :deep(.auth-panel h2){margin:0 0 8px;font-size:24px;line-height:1.3}.auth-card :deep(.subtitle){margin:0 0 24px;color:#667085;line-height:1.6}.auth-card :deep(.el-button){min-height:40px}.auth-card :deep(.auth-links){display:flex;justify-content:flex-end;gap:16px;margin-top:18px;font-size:13px}.auth-card :deep(a){color:#2563eb;text-decoration:none}.auth-footer{position:relative;z-index:1;padding:0 0 28px;color:#98a2b3;text-align:center;font-size:11px}@media(max-width:760px){.topbar{padding:0 20px}.topbar-note{display:none}.stage{padding:28px 16px}.auth-card{width:100%;padding:24px}}
</style>
