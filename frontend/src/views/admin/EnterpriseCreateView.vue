<template>
  <PlatformEnterpriseShell>
    <div class="mx-auto max-w-5xl space-y-6">
      <div>
        <RouterLink class="text-sm text-gray-500 hover:text-primary-600 dark:text-dark-400 dark:hover:text-primary-400" to="/admin/enterprises">
          ‹ {{ t('admin.enterprise.create.backToList') }}
        </RouterLink>
        <h1 class="mt-3 text-2xl font-bold text-gray-900 dark:text-white">{{ t('admin.enterprise.create.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.create.description') }}</p>
      </div>

      <div v-if="success && created" class="card border-green-200 dark:border-green-900" data-testid="enterprise-create-success">
        <div class="card-body space-y-4">
          <h2 class="text-base font-semibold text-green-700 dark:text-green-400">{{ t('admin.enterprise.create.successTitle') }}</h2>
          <dl class="grid gap-3 sm:grid-cols-2">
            <div>
              <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.common.name') }}</dt>
              <dd class="text-sm font-semibold text-gray-900 dark:text-white">{{ created.name }}</dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.common.portalHost') }}</dt>
              <dd class="text-sm font-semibold text-gray-900 dark:text-white">{{ created.portal_host }}</dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.create.dedicatedAccount') }}</dt>
              <dd class="text-sm font-semibold text-gray-900 dark:text-white">{{ created.admin_email || t('admin.enterprise.create.configured') }}</dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.common.upstreamUserId') }}</dt>
              <dd class="text-sm font-semibold text-gray-900 dark:text-white">{{ created.dedicated_upstream_user_id }}</dd>
            </div>
          </dl>
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.create.successNote') }}</p>
          <button class="btn btn-secondary btn-sm" data-testid="enterprise-create-view-detail" @click="router.push(`/admin/enterprises/${created.id}`)">
            {{ t('admin.enterprise.create.viewDetail') }} ›
          </button>
        </div>
      </div>

      <div class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_300px] lg:items-start">
        <form class="card" novalidate @submit.prevent="submit">
          <section class="card-body space-y-4 border-b border-gray-200 dark:border-dark-700">
            <div class="flex gap-3">
              <span class="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-primary-50 text-xs font-bold text-primary-700 dark:bg-primary-900/30 dark:text-primary-400">1</span>
              <div>
                <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.enterprise.create.basicTitle') }}</h2>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.create.basicDescription') }}</p>
              </div>
            </div>
            <div data-testid="enterprise-create-name">
              <Input
                v-model="form.name"
                :label="t('admin.enterprise.common.name')"
                :placeholder="t('admin.enterprise.create.namePlaceholder')"
                :error="errors.name"
                required
              />
            </div>
            <div data-testid="enterprise-create-host">
              <Input
                v-model="form.portal_host"
                :label="t('admin.enterprise.create.portalLabel')"
                placeholder="enterprise.example.com"
                :error="errors.portal_host"
                required
              />
            </div>
          </section>

          <section class="card-body space-y-4 border-b border-gray-200 dark:border-dark-700">
            <div class="flex gap-3">
              <span class="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-primary-50 text-xs font-bold text-primary-700 dark:bg-primary-900/30 dark:text-primary-400">2</span>
              <div>
                <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.enterprise.create.accountTitle') }}</h2>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.create.accountDescription') }}</p>
              </div>
            </div>
            <div data-testid="enterprise-create-seats">
              <Input
                v-model.number="form.seat_count"
                type="number"
                min="1"
                max="10000"
                :label="t('admin.enterprise.common.seats')"
                :error="errors.seat_count"
                required
              />
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.create.seatsDescription') }}</p>
            </div>
            <div data-testid="enterprise-create-account">
              <label class="mb-1.5 block text-sm font-medium text-gray-700 dark:text-dark-200">
                {{ t('admin.enterprise.create.dedicatedAccount') }}
              </label>
              <Select
                :model-value="form.dedicated_upstream_user_id || null"
                :options="accountOptions"
                remote
                clearable
                :loading="searching"
                :disabled="!enterprisesLoaded"
                :placeholder="t('admin.enterprise.create.searchAccount')"
                :search-placeholder="t('admin.enterprise.create.searchAccount')"
                :error="!!errors.dedicated_upstream_user_id"
                @search="searchUsers"
                @update:model-value="selectUser"
              />
            </div>
            <p v-if="sourceError" class="text-xs text-red-600 dark:text-red-400" role="alert" data-testid="enterprise-create-source-error">
              {{ sourceError }}
            </p>
            <p v-else-if="selectedReason" class="text-xs text-red-600 dark:text-red-400" data-testid="enterprise-create-account-reason">
              {{ selectedReason }}
            </p>
            <!-- Select 的 error 只驱动样式，校验文案在此单独渲染 -->
            <p
              v-else-if="errors.dedicated_upstream_user_id"
              class="text-xs text-red-600 dark:text-red-400"
              role="alert"
              data-testid="enterprise-create-account-error"
            >
              {{ errors.dedicated_upstream_user_id }}
            </p>
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
              <p class="text-xs font-semibold text-gray-700 dark:text-dark-200">{{ t('admin.enterprise.create.sourceTitle') }}</p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.create.sourceDescription') }}</p>
            </div>
          </section>

          <section class="card-body space-y-4 border-b border-gray-200 dark:border-dark-700">
            <div class="flex gap-3">
              <span class="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-primary-50 text-xs font-bold text-primary-700 dark:bg-primary-900/30 dark:text-primary-400">3</span>
              <div>
                <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.enterprise.create.brandTitle') }}</h2>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.create.brandDescription') }}</p>
              </div>
            </div>
            <div v-if="brandPresets.length > 0" data-testid="enterprise-create-brand-preset">
              <label class="mb-1.5 block text-sm font-medium text-gray-700 dark:text-dark-200">
                {{ t('admin.enterprise.create.brandPresetLabel') }}
              </label>
              <Select
                :model-value="selectedPresetId || null"
                :options="presetOptions"
                :placeholder="t('admin.enterprise.create.brandPresetLabel')"
                data-testid="enterprise-create-preset-select"
                @update:model-value="onSelectPreset"
              />
            </div>
            <EnterpriseBrandEditor
              v-if="brandPresetsLoaded && selectedPresetId"
              v-model="brandEditor"
              form-title="品牌预览与初始调整"
              :disabled="saving"
              :uploading-slot="uploadingBrandSlot"
              :validation-error="brandValidationError"
              :show-restore-actions="false"
              @upload-slot="uploadBrandSlot"
            />
          </section>

          <section class="card-body space-y-4">
            <div class="flex gap-3">
              <span class="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-primary-50 text-xs font-bold text-primary-700 dark:bg-primary-900/30 dark:text-primary-400">4</span>
              <div>
                <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.enterprise.create.reasonTitle') }}</h2>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.create.reasonDescription') }}</p>
              </div>
            </div>
            <div data-testid="enterprise-create-reason">
              <TextArea
                v-model="form.reason"
                :label="t('admin.enterprise.create.reasonLabel')"
                :placeholder="t('admin.enterprise.create.reasonPlaceholder')"
                :error="errors.reason"
                :rows="3"
                required
              />
            </div>
          </section>

          <div class="flex justify-end gap-3 border-t border-gray-200 px-6 py-4 dark:border-dark-700">
            <button type="button" class="btn btn-secondary btn-md" @click="router.push('/admin/enterprises')">
              {{ t('admin.enterprise.common.cancel') }}
            </button>
            <button type="submit" class="btn btn-primary btn-md" :disabled="saving" data-testid="enterprise-create-submit">
              {{ t('admin.enterprise.create.title') }}
            </button>
          </div>
        </form>

        <aside class="card">
          <div class="card-body">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.enterprise.create.checksTitle') }}</h3>
            <ul class="mt-4 list-disc space-y-3 pl-5 text-xs leading-5 text-gray-500 dark:text-dark-400">
              <li>{{ t('admin.enterprise.create.checksName') }}</li>
              <li>{{ t('admin.enterprise.create.checksActive') }}</li>
              <li>{{ t('admin.enterprise.create.checksSubscription') }}</li>
              <li>{{ t('admin.enterprise.create.checksPrivacy') }}</li>
            </ul>
            <p class="mt-5 rounded-lg bg-amber-50 p-3 text-xs leading-5 text-amber-700 dark:bg-amber-900/20 dark:text-amber-300">
              {{ t('admin.enterprise.create.note') }}
            </p>
          </div>
        </aside>
      </div>
    </div>
  </PlatformEnterpriseShell>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Input from '@/components/common/Input.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import TextArea from '@/components/common/TextArea.vue'
import PlatformEnterpriseShell from '@/components/admin/PlatformEnterpriseShell.vue'
import EnterpriseBrandEditor, { type BrandEditorModel } from '@/components/enterprise/EnterpriseBrandEditor.vue'
import { enterprisePlatformAPI, type PlatformEnterprise } from '@/api/enterprisePlatform'
import { validateBrand, validateImageFile } from '@/features/enterprise/validation'
import { list as listUsers } from '@/api/admin/users'
import { useAppStore } from '@/stores/app'
import type { AdminUser } from '@/types'
import type { EnterpriseBrandOverride, EnterpriseBrandPreset, EnterpriseBrandSlot } from '@/types/enterprise'

const router = useRouter()
const { t, locale } = useI18n({ useScope: 'global' })
const appStore = useAppStore()
const saving = ref(false)
const success = ref(false)
const created = ref<PlatformEnterprise>()
const searching = ref(false)
const enterprisesLoaded = ref(false)
const sourceError = ref('')
const existingEnterprises = ref<PlatformEnterprise[]>([])
const candidates = ref<AdminUser[]>([])
const selectedUser = ref<AdminUser>()
const brandPresets = ref<EnterpriseBrandPreset[]>([])
const brandPresetsLoaded = ref(false)
const selectedPresetId = ref('')
const manualPresetSelection = ref(false)
const uploadingBrandSlot = ref('')
const brandValidationError = ref('')
const brandAssetOverrides = reactive<Partial<Record<EnterpriseBrandSlot, string>>>({})
const brandEditor = ref<BrandEditorModel>({
  enterprise_name: '',
  title: '企业工作台',
  body: '使用企业管理员或员工账号安全访问组织资源。',
  slogan: '安全、统一的企业访问入口',
  show_copyright: true,
  copyright_name: '',
  background_style: 'painuoyun_gradient',
  logo_url: '',
  logo_dark_url: '',
  compact_icon_url: '',
  empty_illustration_url: '',
  background_url: '/logo.svg',
})
const token1024PresetCode = 'token1024_default'
let searchSequence = 0
const form = reactive<{ name: string; portal_host: string; dedicated_upstream_user_id: number | ''; seat_count: number; reason: string }>({ name: '', portal_host: '', dedicated_upstream_user_id: '', seat_count: 1, reason: '' })
const errors = reactive({ name: '', portal_host: '', dedicated_upstream_user_id: '', seat_count: '', reason: '' })
const userOptions = computed(() => candidates.value.filter((user) => Number.isInteger(user.id) && user.id > 0).map((user) => ({ user, reason: ineligibleReason(user) })))
const accountOptions = computed<SelectOption[]>(() => userOptions.value.map((option) => ({
  value: option.user.id,
  label: optionLabel(option),
  disabled: !!option.reason,
})))
const selectedReason = computed(() => selectedUser.value ? ineligibleReason(selectedUser.value) : '')

function optionLabel(option: { user: AdminUser; reason: string }) {
  const account = `${option.user.username} · ${option.user.email}`
  if (!option.reason) return account
  return locale.value === 'zh' ? `${account}（${option.reason}）` : `${account} (${option.reason})`
}

function applySelectedPreset(preset: EnterpriseBrandPreset) {
  selectedPresetId.value = preset.id
  brandAssetOverrides.logo = undefined
  brandAssetOverrides.logo_dark = undefined
  brandAssetOverrides.compact_icon = undefined
  brandAssetOverrides.empty_illustration = undefined
  brandAssetOverrides.background = undefined
  brandValidationError.value = ''
  brandEditor.value = {
    enterprise_name: preset.brand_name || form.name.trim(),
    title: preset.title || '企业工作台',
    body: preset.body || '使用企业管理员或员工账号安全访问组织资源。',
    slogan: preset.slogan || '安全、统一的企业访问入口',
    show_copyright: preset.show_copyright,
    copyright_name: preset.copyright_name || '',
    background_style: preset.background_style || 'neutral',
    logo_url: preset.logo_url || '',
    logo_dark_url: preset.logo_dark_url || '',
    compact_icon_url: preset.compact_icon_url || '',
    empty_illustration_url: preset.empty_illustration_url || '',
    background_url: preset.background_url || '/logo.svg',
  }
}

const isToken1024Host = computed(() => {
  const host = form.portal_host.trim().toLowerCase().replace(/\.$/, '')
  return /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.token1024\.top$/.test(host) &&
    host !== 'www.token1024.top' && host !== 'api.token1024.top'
})
const eligiblePresets = computed(() => brandPresets.value.filter((preset) =>
  preset.code !== token1024PresetCode || isToken1024Host.value,
))
const presetOptions = computed<SelectOption[]>(() => eligiblePresets.value.map((preset) => ({
  value: preset.id,
  label: preset.name,
})))
const automaticPreset = computed(() => isToken1024Host.value
  ? eligiblePresets.value.find((preset) => preset.code === token1024PresetCode)
  : eligiblePresets.value.find((preset) => preset.is_default),
)

watch([automaticPreset, eligiblePresets], ([preset, eligible]) => {
  if (manualPresetSelection.value && eligible.some((item) => item.id === selectedPresetId.value)) return
  manualPresetSelection.value = false
  if (preset && preset.id !== selectedPresetId.value) applySelectedPreset(preset)
  else if (!preset) selectedPresetId.value = ''
})

function onSelectPreset(value: SelectOption['value']) {
  const id = typeof value === 'string' ? value : String(value || '')
  const matched = eligiblePresets.value.find((item) => item.id === id)
  if (matched) {
    manualPresetSelection.value = true
    applySelectedPreset(matched)
  }
}

async function uploadBrandSlot(slot: EnterpriseBrandSlot, file: File) {
  if (!enterprisePlatformAPI.uploadBrandPresetAsset) return
  const error = validateImageFile(file)
  if (error) {
    brandValidationError.value = error
    return
  }
  uploadingBrandSlot.value = slot
  brandValidationError.value = ''
  try {
    const asset = await enterprisePlatformAPI.uploadBrandPresetAsset(slot, file)
    brandAssetOverrides[slot] = asset.asset_id
    if (slot === 'logo') brandEditor.value = { ...brandEditor.value, logo_url: asset.url }
    else if (slot === 'logo_dark') brandEditor.value = { ...brandEditor.value, logo_dark_url: asset.url }
    else if (slot === 'compact_icon') brandEditor.value = { ...brandEditor.value, compact_icon_url: asset.url }
    else if (slot === 'empty_illustration') brandEditor.value = { ...brandEditor.value, empty_illustration_url: asset.url }
    else if (slot === 'background') {
      brandEditor.value = {
        ...brandEditor.value,
        background_url: asset.url,
        background_content_type: asset.content_type,
        background_sha256: asset.sha256,
        background_size_bytes: asset.size_bytes,
      }
    }
  } catch {
    brandValidationError.value = '素材上传失败，当前预览未更改'
  } finally {
    uploadingBrandSlot.value = ''
  }
}

function buildBrandOverride(): EnterpriseBrandOverride | undefined {
  if (!brandPresetsLoaded.value || !selectedPresetId.value) return undefined
  const override: EnterpriseBrandOverride = {
    brand_name: brandEditor.value.enterprise_name.trim(),
    title: brandEditor.value.title.trim(),
    body: brandEditor.value.body.trim(),
    slogan: brandEditor.value.slogan.trim(),
    show_copyright: brandEditor.value.show_copyright,
    copyright_name: brandEditor.value.copyright_name.trim(),
    background_style: brandEditor.value.background_style,
  }
  if (brandAssetOverrides.logo) override.logo_asset_id = brandAssetOverrides.logo
  if (brandAssetOverrides.logo_dark) override.logo_dark_asset_id = brandAssetOverrides.logo_dark
  if (brandAssetOverrides.compact_icon) override.compact_icon_asset_id = brandAssetOverrides.compact_icon
  if (brandAssetOverrides.empty_illustration) override.empty_illustration_asset_id = brandAssetOverrides.empty_illustration
  if (brandAssetOverrides.background) override.background_asset_id = brandAssetOverrides.background
  return override
}

onMounted(async () => {
  try {
    existingEnterprises.value = await enterprisePlatformAPI.list()
    enterprisesLoaded.value = true
  } catch {
    sourceError.value = t('admin.enterprise.create.listFailed')
  }
  if (enterprisePlatformAPI.listBrandPresets) {
    try {
      const presets = await enterprisePlatformAPI.listBrandPresets(false)
      brandPresets.value = presets
      brandPresetsLoaded.value = presets.length > 0
    } catch {
      brandPresets.value = []
    }
  }
})

function ineligibleReason(user: AdminUser): string {
  if (!enterprisesLoaded.value) return t('admin.enterprise.create.loadingAccount')
  if (user.status !== 'active') return t('admin.enterprise.create.disabledAccount')
  if (existingEnterprises.value.some((item) => item.dedicated_upstream_user_id === user.id)) return t('admin.enterprise.create.linkedAccount')
  const now = Date.now()
  if (!user.subscriptions?.some((item) => item.status === 'active'
    && Date.parse(item.starts_at) <= now && Date.parse(item.expires_at || '') > now
    && item.group?.status === 'active' && Number(item.group.weekly_limit_usd) > 0)) {
    return t('admin.enterprise.create.noWeeklySubscription')
  }
  return ''
}

async function searchUsers(query: string) {
  const sequence = ++searchSequence
  candidates.value = []
  if (!query.trim() || !enterprisesLoaded.value) return
  sourceError.value = ''
  searching.value = true
  try {
    const response = await listUsers(1, 20, { search: query.trim(), include_subscriptions: true })
    if (sequence === searchSequence) candidates.value = response.items
  } catch {
    if (sequence === searchSequence) sourceError.value = t('admin.enterprise.create.searchFailed')
  } finally {
    if (sequence === searchSequence) searching.value = false
  }
}

function selectUser(value: SelectOption['value']) {
  const id = typeof value === 'number' ? value : Number(value)
  form.dedicated_upstream_user_id = Number.isInteger(id) && id > 0 ? id : ''
  selectedUser.value = userOptions.value.find((option) => option.user.id === form.dedicated_upstream_user_id)?.user
}

function validate() {
  errors.name = form.name.trim() ? '' : t('admin.enterprise.create.nameRequired')
  errors.portal_host = !form.portal_host.trim()
    ? t('admin.enterprise.create.hostRequired')
    : /^[a-z0-9.-]+$/.test(form.portal_host.trim()) ? '' : t('admin.enterprise.create.hostInvalid')
  errors.dedicated_upstream_user_id = Number(form.dedicated_upstream_user_id) >= 1 ? '' : t('admin.enterprise.create.accountRequired')
  errors.seat_count = Number.isInteger(form.seat_count) && form.seat_count >= 1 && form.seat_count <= 10000 ? '' : t('admin.enterprise.create.seatsInvalid')
  errors.reason = form.reason.trim() ? '' : t('admin.enterprise.create.reasonRequired')
  return !Object.values(errors).some(Boolean)
}

async function submit() {
  if (!validate()) return
  if (brandPresetsLoaded.value && selectedPresetId.value) {
    brandValidationError.value = validateBrand({
      enterprise_name: brandEditor.value.enterprise_name,
      title: brandEditor.value.title,
      body: brandEditor.value.body,
      slogan: brandEditor.value.slogan,
      copyright_name: brandEditor.value.copyright_name,
      background_url: brandEditor.value.background_url,
    })
    if (brandValidationError.value) return
  }
  // 二次校验：下拉选中值必须与已核验的候选账号一致，且该账号无不合格理由
  if (!enterprisesLoaded.value || !selectedUser.value || form.dedicated_upstream_user_id !== selectedUser.value.id || selectedReason.value) {
    appStore.showError(selectedReason.value || sourceError.value || t('admin.enterprise.create.accountRequired'))
    return
  }
  saving.value = true
  success.value = false
  try {
    const brand_override = buildBrandOverride()
    created.value = await enterprisePlatformAPI.create({
      ...form,
      dedicated_upstream_user_id: selectedUser.value.id,
      ...(selectedPresetId.value ? { brand_preset_id: selectedPresetId.value } : {}),
      ...(brand_override ? { brand_override } : {}),
    })
    success.value = true
    appStore.showSuccess(t('admin.enterprise.create.createSuccess'))
    window.scrollTo({ top: 0, behavior: 'smooth' })
  } catch {
    appStore.showError(t('admin.enterprise.create.createFailed'))
  } finally {
    saving.value = false
  }
}
</script>
