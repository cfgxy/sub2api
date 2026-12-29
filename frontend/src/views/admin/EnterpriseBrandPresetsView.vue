<template>
  <PlatformEnterpriseShell>
    <div class="mx-auto max-w-6xl space-y-6">
      <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <RouterLink class="text-sm text-gray-500 hover:text-primary-600 dark:text-dark-400 dark:hover:text-primary-400" to="/admin/enterprises">
            ‹ {{ t('admin.enterprise.create.backToList') }}
          </RouterLink>
          <h1 class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">{{ t('admin.enterprise.presets.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ t('admin.enterprise.presets.description') }}</p>
        </div>
        <button class="btn btn-primary btn-md" data-testid="brand-preset-create-btn" @click="startCreate">
          <Icon name="plus" size="sm" />
          {{ t('admin.enterprise.presets.create') }}
        </button>
      </div>

      <el-alert
        v-if="loadError"
        :title="loadError"
        type="error"
        :closable="false"
        data-testid="brand-presets-error"
      />

      <div class="grid gap-6 lg:grid-cols-[300px_minmax(0,1fr)] lg:items-start">
        <aside class="card">
          <div class="card-body space-y-3">
            <div class="flex items-center justify-between">
              <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.enterprise.presets.listTitle') }}</h2>
              <button class="btn btn-ghost btn-sm" :disabled="loading" @click="loadPresets">
                <Icon name="refresh" size="sm" :class="loading && 'animate-spin'" />
              </button>
            </div>
            <div v-if="loading && presets.length === 0" class="py-6 text-center text-sm text-gray-500">
              {{ t('admin.enterprise.list.loading') }}
            </div>
            <ul v-else class="space-y-2" data-testid="brand-preset-list">
              <li
                v-for="item in presets"
                :key="item.id"
                class="rounded-lg border p-3 transition-colors"
                :class="selectedId === item.id && !creating ? 'border-primary-500 bg-primary-50/40 dark:bg-primary-900/10' : 'border-gray-200 dark:border-dark-700'"
              >
                <div class="flex items-start justify-between gap-2">
                  <button
                    type="button"
                    class="text-left"
                    :data-testid="`preset-item-${item.code}`"
                    @click="selectPreset(item)"
                  >
                    <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ item.name }}</div>
                    <div class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                      {{ item.brand_name || item.code }}
                    </div>
                  </button>
                  <div class="flex shrink-0 items-center gap-1">
                    <span
                      v-if="item.is_default"
                      class="rounded bg-primary-100 px-1.5 py-0.5 text-[11px] font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
                    >
                      默认
                    </span>
                    <span
                      class="rounded px-1.5 py-0.5 text-[11px] font-medium"
                      :class="item.status === 'active'
                        ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
                        : 'bg-gray-200 text-gray-600 dark:bg-dark-700 dark:text-dark-300'"
                    >
                      {{ item.status === 'active' ? '启用' : '停用' }}
                    </span>
                  </div>
                </div>
                <div v-if="!item.is_default" class="mt-2 flex justify-end">
                  <button
                    type="button"
                    class="text-xs font-medium text-gray-600 hover:text-primary-600 dark:text-dark-400"
                    :disabled="saving"
                    :data-testid="`preset-toggle-${item.code}`"
                    @click="toggleStatus(item)"
                  >
                    {{ item.status === 'active' ? t('admin.enterprise.common.disable') : t('admin.enterprise.common.enable') }}
                  </button>
                </div>
              </li>
            </ul>
          </div>
        </aside>

        <div class="space-y-4">
          <div class="card">
            <div class="card-body space-y-4">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                    {{ creating ? t('admin.enterprise.presets.createTitle') : t('admin.enterprise.presets.editTitle') }}
                  </h2>
                </div>
                <div class="flex gap-2">
                  <el-button v-if="creating && presets.length > 0" :disabled="saving" @click="cancelCreate">
                    {{ t('admin.enterprise.common.cancel') }}
                  </el-button>
                  <el-button
                    type="primary"
                    :loading="saving"
                    :disabled="loading || Boolean(uploadingSlot)"
                    data-testid="brand-preset-save-btn"
                    @click="savePreset"
                  >
                    {{ t('admin.enterprise.presets.save') }}
                  </el-button>
                </div>
              </div>

              <div class="grid gap-4 sm:grid-cols-2">
                <div>
                  <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-dark-200">预置名称</label>
                  <el-input v-model="presetMeta.name" maxlength="100" data-testid="preset-meta-name" />
                </div>
                <div>
                  <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-dark-200">预置标识</label>
                  <el-input
                    v-model="presetMeta.code"
                    maxlength="64"
                    :disabled="!creating"
                    placeholder="自动生成或填写英文标识"
                    data-testid="preset-meta-code"
                  />
                </div>
              </div>
            </div>
          </div>

          <EnterpriseBrandEditor
            v-model="editorModel"
            form-title="预置品牌内容"
            :disabled="loading || saving"
            :uploading-slot="uploadingSlot"
            :validation-error="validationError"
            :show-restore-actions="false"
            @upload-slot="uploadSlot"
          />
        </div>
      </div>
    </div>
  </PlatformEnterpriseShell>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import Icon from '@/components/icons/Icon.vue'
import PlatformEnterpriseShell from '@/components/admin/PlatformEnterpriseShell.vue'
import EnterpriseBrandEditor, { type BrandEditorModel } from '@/components/enterprise/EnterpriseBrandEditor.vue'
import { enterprisePlatformAPI } from '@/api/enterprisePlatform'
import { validateBrand, validateImageFile } from '@/features/enterprise/validation'
import type { EnterpriseBrandPreset, EnterpriseBrandPresetInput, EnterpriseBrandSlot } from '@/types/enterprise'

const { t } = useI18n({ useScope: 'global' })

const loading = ref(false)
const saving = ref(false)
const creating = ref(false)
const uploadingSlot = ref('')
const loadError = ref('')
const validationError = ref('')
const presets = ref<EnterpriseBrandPreset[]>([])
const selectedId = ref('')

const presetMeta = reactive<{
  code: string
  name: string
  is_default: boolean
  logo_asset_id: string
  logo_dark_asset_id: string
  compact_icon_asset_id: string
  empty_illustration_asset_id: string
  background_asset_id: string
  logo_static_path: string
  logo_dark_static_path: string
  compact_icon_static_path: string
  empty_illustration_static_path: string
  background_static_path: string
}>({
  code: '',
  name: '',
  is_default: false,
  logo_asset_id: '',
  logo_dark_asset_id: '',
  compact_icon_asset_id: '',
  empty_illustration_asset_id: '',
  background_asset_id: '',
  logo_static_path: '',
  logo_dark_static_path: '',
  compact_icon_static_path: '',
  empty_illustration_static_path: '',
  background_static_path: '',
})

const editorModel = ref<BrandEditorModel>({
  enterprise_name: '',
  title: '企业工作台',
  body: '使用企业管理员或员工账号安全访问组织资源。',
  slogan: '安全、统一的企业访问入口',
  show_copyright: false,
  copyright_name: '',
  background_style: 'neutral',
  logo_url: '',
  logo_dark_url: '',
  compact_icon_url: '',
  empty_illustration_url: '',
  background_url: '/logo.svg',
})

function selectPreset(item: EnterpriseBrandPreset) {
  creating.value = false
  selectedId.value = item.id
  validationError.value = ''
  presetMeta.code = item.code
  presetMeta.name = item.name
  presetMeta.is_default = item.is_default
  presetMeta.logo_asset_id = item.logo_asset_id || ''
  presetMeta.logo_dark_asset_id = item.logo_dark_asset_id || ''
  presetMeta.compact_icon_asset_id = item.compact_icon_asset_id || ''
  presetMeta.empty_illustration_asset_id = item.empty_illustration_asset_id || ''
  presetMeta.background_asset_id = item.background_asset_id || ''
  presetMeta.logo_static_path = item.logo_static_path || ''
  presetMeta.logo_dark_static_path = item.logo_dark_static_path || ''
  presetMeta.compact_icon_static_path = item.compact_icon_static_path || ''
  presetMeta.empty_illustration_static_path = item.empty_illustration_static_path || ''
  presetMeta.background_static_path = item.background_static_path || ''
  editorModel.value = {
    enterprise_name: item.brand_name,
    title: item.title,
    body: item.body,
    slogan: item.slogan,
    show_copyright: item.show_copyright,
    copyright_name: item.copyright_name,
    background_style: item.background_style || 'neutral',
    logo_url: item.logo_url || '',
    logo_dark_url: item.logo_dark_url || '',
    compact_icon_url: item.compact_icon_url || '',
    empty_illustration_url: item.empty_illustration_url || '',
    background_url: item.background_url || '/logo.svg',
  }
}

function startCreate() {
  creating.value = true
  selectedId.value = ''
  validationError.value = ''
  presetMeta.code = ''
  presetMeta.name = ''
  presetMeta.is_default = false
  presetMeta.logo_asset_id = ''
  presetMeta.logo_dark_asset_id = ''
  presetMeta.compact_icon_asset_id = ''
  presetMeta.empty_illustration_asset_id = ''
  presetMeta.background_asset_id = ''
  presetMeta.logo_static_path = ''
  presetMeta.logo_dark_static_path = ''
  presetMeta.compact_icon_static_path = ''
  presetMeta.empty_illustration_static_path = ''
  presetMeta.background_static_path = ''
  editorModel.value = {
    enterprise_name: '',
    title: '企业工作台',
    body: '使用企业管理员或员工账号安全访问组织资源。',
    slogan: '安全、统一的企业访问入口',
    show_copyright: false,
    copyright_name: '',
    background_style: 'neutral',
    logo_url: '',
    logo_dark_url: '',
    compact_icon_url: '',
    empty_illustration_url: '',
    background_url: '/logo.svg',
  }
}

function cancelCreate() {
  if (presets.value.length > 0) {
    selectPreset(presets.value[0])
  }
}

async function loadPresets() {
  loading.value = true
  loadError.value = ''
  try {
    const list = await enterprisePlatformAPI.listBrandPresets(true)
    presets.value = list
    if (list.length > 0 && !creating.value) {
      const target = list.find((item) => item.id === selectedId.value) || list[0]
      selectPreset(target)
    }
  } catch {
    loadError.value = t('admin.enterprise.presets.loadFailed')
  } finally {
    loading.value = false
  }
}

async function uploadSlot(slot: EnterpriseBrandSlot, file: File) {
  const error = validateImageFile(file)
  if (error) {
    validationError.value = error
    return
  }
  uploadingSlot.value = slot
  validationError.value = ''
  try {
    const asset = await enterprisePlatformAPI.uploadBrandPresetAsset(slot, file)
    if (slot === 'logo') {
      presetMeta.logo_asset_id = asset.asset_id
      presetMeta.logo_static_path = ''
      editorModel.value = { ...editorModel.value, logo_url: asset.url }
    } else if (slot === 'logo_dark') {
      presetMeta.logo_dark_asset_id = asset.asset_id
      presetMeta.logo_dark_static_path = ''
      editorModel.value = { ...editorModel.value, logo_dark_url: asset.url }
    } else if (slot === 'compact_icon') {
      presetMeta.compact_icon_asset_id = asset.asset_id
      presetMeta.compact_icon_static_path = ''
      editorModel.value = { ...editorModel.value, compact_icon_url: asset.url }
    } else if (slot === 'empty_illustration') {
      presetMeta.empty_illustration_asset_id = asset.asset_id
      presetMeta.empty_illustration_static_path = ''
      editorModel.value = { ...editorModel.value, empty_illustration_url: asset.url }
    } else if (slot === 'background') {
      presetMeta.background_asset_id = asset.asset_id
      presetMeta.background_static_path = ''
      editorModel.value = {
        ...editorModel.value,
        background_url: asset.url,
        background_content_type: asset.content_type,
        background_sha256: asset.sha256,
        background_size_bytes: asset.size_bytes,
      }
    }
    ElMessage.success('素材上传成功')
  } catch {
    validationError.value = '素材上传失败，当前预览未更改'
  } finally {
    uploadingSlot.value = ''
  }
}

async function savePreset() {
  if (!presetMeta.name.trim()) {
    validationError.value = '请输入预置名称'
    return
  }
  validationError.value = validateBrand({
    enterprise_name: editorModel.value.enterprise_name,
    title: editorModel.value.title,
    body: editorModel.value.body,
    slogan: editorModel.value.slogan,
    copyright_name: editorModel.value.copyright_name,
    background_url: editorModel.value.background_url,
  })
  if (validationError.value) return

  const payload: EnterpriseBrandPresetInput = {
    code: presetMeta.code.trim() || undefined,
    name: presetMeta.name.trim(),
    brand_name: editorModel.value.enterprise_name.trim(),
    title: editorModel.value.title.trim(),
    body: editorModel.value.body.trim(),
    slogan: editorModel.value.slogan.trim(),
    show_copyright: editorModel.value.show_copyright,
    copyright_name: editorModel.value.copyright_name.trim(),
    background_style: editorModel.value.background_style || 'neutral',
    logo_asset_id: presetMeta.logo_asset_id || undefined,
    logo_dark_asset_id: presetMeta.logo_dark_asset_id || undefined,
    compact_icon_asset_id: presetMeta.compact_icon_asset_id || undefined,
    empty_illustration_asset_id: presetMeta.empty_illustration_asset_id || undefined,
    background_asset_id: presetMeta.background_asset_id || undefined,
    logo_static_path: presetMeta.logo_static_path || undefined,
    logo_dark_static_path: presetMeta.logo_dark_static_path || undefined,
    compact_icon_static_path: presetMeta.compact_icon_static_path || undefined,
    empty_illustration_static_path: presetMeta.empty_illustration_static_path || undefined,
    background_static_path: presetMeta.background_static_path || undefined,
  }

  saving.value = true
  try {
    const saved = creating.value
      ? await enterprisePlatformAPI.createBrandPreset(payload)
      : await enterprisePlatformAPI.updateBrandPreset(selectedId.value, payload)
    ElMessage.success(t('admin.enterprise.presets.saveSuccess'))
    await loadPresets()
    selectPreset(saved)
  } catch {
    validationError.value = t('admin.enterprise.presets.saveFailed')
  } finally {
    saving.value = false
  }
}

async function toggleStatus(item: EnterpriseBrandPreset) {
  saving.value = true
  try {
    const updated = item.status === 'active'
      ? await enterprisePlatformAPI.disableBrandPreset(item.id)
      : await enterprisePlatformAPI.enableBrandPreset(item.id)
    presets.value = presets.value.map((entry) => (entry.id === updated.id ? updated : entry))
    if (selectedId.value === updated.id) {
      selectPreset(updated)
    }
    ElMessage.success(updated.status === 'active' ? '预置已启用' : '预置已停用')
  } catch {
    loadError.value = t('admin.enterprise.presets.statusFailed')
  } finally {
    saving.value = false
  }
}

onMounted(loadPresets)
</script>
