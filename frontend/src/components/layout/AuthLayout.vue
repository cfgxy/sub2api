<template>
  <div class="auth-layout" :class="{ 'auth-layout-enterprise': enterprise, 'auth-layout-split': enterprise && splitLayout }">
    <slot name="background" />
    <div class="auth-content">
      <header v-if="enterprise && splitLayout" class="auth-masthead"><slot name="masthead" /></header>
      <div v-if="$slots.brand || settingsLoaded" class="auth-brand">
        <slot name="brand">
          <div class="auth-logo"><img :src="siteLogo || '/logo.svg'" alt="Logo" /></div>
          <h1>{{ siteName }}</h1>
          <p>{{ siteSubtitle }}</p>
        </slot>
      </div>
      <div class="auth-panel">
        <slot />
        <slot v-if="enterprise && splitLayout" name="panel-notice" />
      </div>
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
.auth-layout-split{
  --split-ink:#152d29;--split-muted:#4b655d;--split-accent:#066654;--split-line:#c9d9d4;--split-paper:#fff;--split-input:#839f94;
  padding:0;color:var(--split-ink);font:16px/1.55 system-ui,-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;
  background:radial-gradient(ellipse at 27% 21%,#e6fcf1 0,transparent 48%),linear-gradient(145deg,#f4fbf8,#e8f1ef);
}
:global(.dark) .auth-layout-split{
  --split-ink:#edf8f4;--split-muted:#adcdc3;--split-accent:#88dbc4;--split-line:#405f56;--split-paper:#122e28;--split-input:#6c8d83;
  background:radial-gradient(ellipse at 27% 21%,#173f34 0,transparent 48%),linear-gradient(145deg,#0c231e,#142b26);
}
.auth-layout-split .auth-content{
  display:grid;max-width:75rem;min-height:100vh;min-height:100dvh;padding:clamp(1.15rem,4vw,3rem);
  grid-template-columns:minmax(0,1fr) minmax(0,27rem);grid-template-rows:auto minmax(min-content,1fr) auto;
  grid-template-areas:"masthead masthead" "brand panel" "footer footer";
  column-gap:clamp(2rem,8vw,7rem);align-items:center;
}
.auth-layout-split .auth-masthead{grid-area:masthead}
.auth-layout-split .auth-brand{grid-area:brand;margin:0;text-align:left;min-width:0;padding-block:clamp(2rem,7vh,5rem)}
.auth-layout-split .auth-panel{grid-area:panel;min-width:0;padding:clamp(1.3rem,5vw,2rem);border:1px solid var(--split-line);border-radius:1.25rem;background:var(--split-paper);box-shadow:0 1rem 3rem #183c3020;margin-block:clamp(2rem,7vh,5rem)}
.auth-layout-split .auth-footer{grid-area:footer;margin:0;text-align:left;font-size:.83rem;color:var(--split-muted)}
.auth-layout-split .auth-panel :deep(header){text-align:left}
.auth-layout-split .auth-panel :deep(h2){font-size:1.45rem;color:var(--split-ink)}
.auth-layout-split .auth-panel :deep(.input-label){font-size:.9rem;color:var(--split-ink)}
.auth-layout-split .auth-panel :deep(.input){min-height:3rem;border-color:var(--split-input);border-radius:.62rem;background:var(--split-paper);color:var(--split-ink)}
.auth-layout-split .auth-panel :deep(.btn-primary){min-height:3rem;border-radius:.62rem;background:#066654;border-color:#066654;color:#fff;font-weight:700;box-shadow:none;transition-property:transform}
.auth-layout-split .auth-panel :deep(.btn-primary:hover){background:#045847;border-color:#045847}
.auth-layout-split .auth-panel :deep(a:not(.btn)){color:var(--split-accent)}
@media(max-width:767px){
  .auth-layout-split .auth-content{grid-template-columns:minmax(0,1fr);grid-template-rows:auto auto 1fr auto;grid-template-areas:"masthead" "brand" "panel" "footer";gap:1.5rem;align-items:start}
  .auth-layout-split .auth-brand{padding:0}
  .auth-layout-split .auth-panel{margin:0}
}
</style>
