<template>
  <section>
    <div class="page-heading">
      <div>
        <h1>品牌设置</h1>
      </div>
      <div class="heading-actions">
        <el-button :disabled="loading || saving || Boolean(uploadingSlot) || restoring" @click="restoreAll">恢复默认设置</el-button>
        <el-button :disabled="loading || saving || Boolean(uploadingSlot) || restoring" @click="load">放弃更改</el-button>
        <el-button type="primary" :loading="saving" :disabled="loading || Boolean(uploadingSlot) || restoring" @click="save">保存设置</el-button>
      </div>
    </div>
    <el-alert
      v-if="savedSummary"
      type="success"
      title="品牌设置已保存"
      :description="savedSummary"
      show-icon
      :closable="false"
      class="saved-banner"
      data-testid="brand-saved-banner"
    />
    <EnterpriseBrandEditor
      v-model="editorModel"
      form-title="品牌内容"
      :disabled="loading || saving || Boolean(uploadingSlot) || restoring"
      :uploading-slot="uploadingSlot"
      :validation-error="validationError"
      :show-restore-actions="true"
      show-login-layout
      @upload-slot="uploadSlot"
      @restore-slot="restoreSlot"
    />
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getActivePinia } from 'pinia'
import { ElMessage } from 'element-plus'
import { enterpriseAPI } from '@/api/enterprise'
import EnterpriseBrandEditor, { type BrandEditorModel } from '@/components/enterprise/EnterpriseBrandEditor.vue'
import { validateBrand, validateImageFile } from '@/features/enterprise/validation'
import { useEnterpriseBrandStore } from '@/stores/enterpriseBrand'
import type { EnterpriseBrand, EnterpriseBrandSlot } from '@/types/enterprise'

const loading = ref(false)
const saving = ref(false)
const uploadingSlot = ref('')
const restoring = ref(false)
const validationError = ref('')
const savedSummary = ref('')

const defaultBrand: EnterpriseBrand = {
  enterprise_name: '企业工作台',
  title: '企业工作台',
  body: '使用企业管理员或员工账号安全访问组织资源。',
  slogan: '安全、统一的企业访问入口',
  show_copyright: true,
  copyright_name: '',
  background_style: 'neutral',
  logo_url: '',
  logo_dark_url: '',
  compact_icon_url: '',
  empty_illustration_url: '',
  background_url: '/logo.svg',
  background_content_type: 'image/svg+xml',
  background_sha256: '',
  background_size_bytes: 0,
}

const editorModel = ref<BrandEditorModel>({
  enterprise_name: defaultBrand.enterprise_name,
  title: defaultBrand.title,
  body: defaultBrand.body,
  slogan: defaultBrand.slogan,
  show_copyright: true,
  copyright_name: '',
  background_style: 'neutral',
  logo_url: '',
  logo_dark_url: '',
  compact_icon_url: '',
  empty_illustration_url: '',
  background_url: defaultBrand.background_url,
  background_content_type: defaultBrand.background_content_type,
  background_sha256: defaultBrand.background_sha256,
  background_size_bytes: defaultBrand.background_size_bytes,
})

function applyBrand(response: EnterpriseBrand) {
  editorModel.value = {
    enterprise_name: response.enterprise_name?.trim() || defaultBrand.enterprise_name,
    title: response.title?.trim() || defaultBrand.title,
    body: response.body?.trim() || defaultBrand.body,
    slogan: response.slogan?.trim() || defaultBrand.slogan,
    show_copyright: response.show_copyright ?? true,
    copyright_name: response.copyright_name || '',
    background_style: response.background_style || 'neutral',
    login_layout: response.login_layout === 'split' ? 'split' : 'stacked',
    logo_url: response.logo_url || '',
    logo_dark_url: response.logo_dark_url || '',
    compact_icon_url: response.compact_icon_url || '',
    empty_illustration_url: response.empty_illustration_url || '',
    background_url: response.background_url || '/logo.svg',
    background_content_type: response.background_content_type || '',
    background_sha256: response.background_sha256 || '',
    background_size_bytes: response.background_size_bytes || 0,
  }
  if (getActivePinia()) {
    useEnterpriseBrandStore().setBrand(response)
  }
}

async function load() {
  loading.value = true
  validationError.value = ''
  savedSummary.value = ''
  try {
    applyBrand(await enterpriseAPI.getAdminBrand({ suppressUnavailableRedirect: true }))
  } catch {
    validationError.value = '品牌信息加载失败，当前展示默认值'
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
    if (slot === 'background' && !enterpriseAPI.uploadBrandAsset) {
      const bg = await enterpriseAPI.uploadBrandBackground(file)
      editorModel.value = { ...editorModel.value, ...bg }
    } else {
      const asset = await enterpriseAPI.uploadBrandAsset(slot, file)
      if (slot === 'logo') editorModel.value = { ...editorModel.value, logo_url: asset.url }
      else if (slot === 'logo_dark') editorModel.value = { ...editorModel.value, logo_dark_url: asset.url }
      else if (slot === 'compact_icon') editorModel.value = { ...editorModel.value, compact_icon_url: asset.url }
      else if (slot === 'empty_illustration') editorModel.value = { ...editorModel.value, empty_illustration_url: asset.url }
      else if (slot === 'background') {
        editorModel.value = {
          ...editorModel.value,
          background_url: asset.url,
          background_content_type: asset.content_type,
          background_sha256: asset.sha256,
          background_size_bytes: asset.size_bytes,
        }
      }
      if (getActivePinia() && enterpriseAPI.getAdminBrand) {
        try {
          const layout = editorModel.value.login_layout
          applyBrand(await enterpriseAPI.getAdminBrand({ suppressUnavailableRedirect: true }))
          if (layout) editorModel.value.login_layout = layout
        } catch { /* ignore */ }
      }
    }
    ElMessage.success(slot === 'background' ? '背景图片已上传' : '素材已上传')
  } catch {
    validationError.value = '图片上传失败，当前预览未更改'
    ElMessage.error('图片上传失败')
  } finally {
    uploadingSlot.value = ''
  }
}

async function restoreSlot(slot: EnterpriseBrandSlot) {
  restoring.value = true
  validationError.value = ''
  try {
    if (enterpriseAPI.restoreBrandDefaults) {
      applyBrand(await enterpriseAPI.restoreBrandDefaults(slot))
    } else {
      const payload = {
        enterprise_name: editorModel.value.enterprise_name,
        title: editorModel.value.title,
        body: editorModel.value.body,
        slogan: editorModel.value.slogan,
        background_url: slot === 'background' ? '/logo.svg' : editorModel.value.background_url,
      }
      applyBrand(await enterpriseAPI.updateBrand(payload))
    }
    ElMessage.success('已恢复默认')
  } catch {
    validationError.value = '恢复默认失败，当前预览未更改'
    ElMessage.error('恢复默认失败')
  } finally {
    restoring.value = false
  }
}

async function restoreAll() {
  restoring.value = true
  validationError.value = ''
  savedSummary.value = ''
  try {
    applyBrand(await enterpriseAPI.restoreBrandDefaults('all'))
    ElMessage.success('已恢复创建时的默认品牌设置')
  } catch {
    validationError.value = '恢复默认设置失败，请重试'
    ElMessage.error('恢复默认设置失败')
  } finally {
    restoring.value = false
  }
}

async function save() {
  validationError.value = validateBrand({
    enterprise_name: editorModel.value.enterprise_name,
    title: editorModel.value.title,
    body: editorModel.value.body,
    slogan: editorModel.value.slogan,
    copyright_name: editorModel.value.copyright_name,
    background_url: editorModel.value.background_url,
  })
  if (validationError.value) return
  saving.value = true
  try {
    const saved = await enterpriseAPI.updateBrand({
      enterprise_name: editorModel.value.enterprise_name,
      title: editorModel.value.title,
      body: editorModel.value.body,
      slogan: editorModel.value.slogan,
      show_copyright: editorModel.value.show_copyright,
      copyright_name: editorModel.value.copyright_name,
      background_style: editorModel.value.background_style,
      login_layout: editorModel.value.login_layout,
      background_url: editorModel.value.background_url,
    })
    applyBrand(saved)
    savedSummary.value = `已保存企业品牌「${editorModel.value.enterprise_name}」${editorModel.value.background_url === '/api/v1/enterprise/brand/background' ? '，含自定义背景图' : ''}。`
    ElMessage.success('企业品牌已保存')
  } catch {
    validationError.value = '企业品牌保存失败，请重试'
    ElMessage.error('企业品牌保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.page-heading{display:flex;justify-content:space-between;gap:20px;margin-bottom:16px}
.page-heading h1{margin:0 0 6px;font-size:26px}
.heading-actions{display:flex;gap:12px;align-items:flex-start;flex-wrap:wrap}
.saved-banner{margin-bottom:18px}
@media(max-width:640px){.page-heading{flex-direction:column}.heading-actions{width:100%}.heading-actions .el-button{flex:1}}
</style>
