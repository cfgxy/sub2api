<template>
  <div class="auth-layout" :class="{ 'auth-layout-enterprise': enterprise, 'auth-layout-split': enterprise && splitLayout }">
    <slot name="background" />
    <div class="auth-content">
      <div v-if="$slots.brand || settingsLoaded" class="auth-brand">
        <slot name="brand">
          <div class="auth-logo"><img :src="siteLogo || '/logo.svg'" alt="Logo" /></div>
          <h1>{{ siteName }}</h1>
          <p>{{ siteSubtitle }}</p>
        </slot>
      </div>
      <div class="auth-panel"><slot /></div>
      <div class="auth-footer">
        <slot name="footer" />
        <p v-if="shouldShowCopyright" data-testid="auth-copyright">© {{ currentYear }} {{ footerSiteName }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

const props = withDefaults(
  defineProps<{
    enterprise?: boolean
    splitLayout?: boolean
    showCopyright?: boolean
    copyrightName?: string
  }>(),
  {
    showCopyright: true,
    copyrightName: '',
  },
)

const appStore = useAppStore()
const siteName = computed(() => appStore.siteName || 'Sub2API')
const footerSiteName = computed(() => {
  if (props.enterprise) {
    return props.copyrightName?.trim() || ''
  }
  return siteName.value
})
const shouldShowCopyright = computed(() => {
  if (!props.enterprise) return true
  return props.showCopyright !== false && footerSiteName.value.length > 0
})
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)
const currentYear = computed(() => new Date().getFullYear())

onMounted(() => { if (!props.enterprise) appStore.fetchPublicSettings() })
</script>

<style scoped>
.auth-layout{display:flex;min-height:100vh;align-items:center;justify-content:center;padding:32px 16px;background:#f0f2f5;color:#172033}.auth-content{width:100%;max-width:440px}.auth-brand{margin-bottom:24px;text-align:center}.auth-logo{display:inline-flex;width:48px;height:48px;align-items:center;justify-content:center;overflow:hidden;border:1px solid #dbe5f5;border-radius:8px;background:#fff}.auth-logo img{width:100%;height:100%;object-fit:contain}.auth-brand h1{margin:12px 0 4px;color:#172033;font-size:24px;font-weight:700;line-height:1.3}.auth-brand p{margin:0;color:#667085;font-size:13px}.auth-panel{padding:32px;background:#fff;border:1px solid #dfe3ea;border-radius:8px;box-shadow:0 12px 28px rgba(25,35,55,.06)}.auth-footer{margin-top:18px;color:#667085;text-align:center;font-size:12px}.auth-footer p{margin:14px 0 0;color:#98a2b3;font-size:11px}@media(max-width:480px){.auth-layout{padding:20px 14px}.auth-panel{padding:24px}}
.auth-layout-enterprise{@apply relative isolate bg-gray-50 text-gray-900 dark:bg-dark-950 dark:text-gray-100}
.auth-layout-enterprise .auth-content{@apply relative z-10}
.auth-layout-enterprise .auth-brand h1{@apply text-gray-900 dark:text-gray-100;overflow-wrap:anywhere}
.auth-layout-enterprise .auth-brand p{@apply text-gray-500 dark:text-dark-400}
.auth-layout-enterprise .auth-panel{@apply border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-800}
.auth-layout-enterprise .auth-footer{@apply text-gray-500 dark:text-dark-400}
@media(min-width:768px){
  .auth-layout-split .auth-content{display:grid;max-width:1040px;grid-template-columns:minmax(0,1fr) minmax(340px,440px);column-gap:clamp(32px,6vw,90px);align-items:center}
  .auth-layout-split .auth-brand{margin:0;text-align:left}
  .auth-layout-split .auth-footer{grid-column:2}
  .auth-layout-split .auth-brand :deep(.enterprise-auth-logo){margin-inline:0;justify-content:flex-start}
  .auth-layout-split .auth-brand :deep(.enterprise-auth-logo img){height:48px}
}
</style>
