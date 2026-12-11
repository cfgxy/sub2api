<template>
  <div class="brand-grid">
    <div class="content-panel">
      <div class="panel-head">
        <h2>{{ formTitle }}</h2>
      </div>
      <el-form label-position="top" :disabled="disabled">
        <el-form-item label="品牌名称">
          <el-input
            :model-value="modelValue.enterprise_name"
            maxlength="255"
            show-word-limit
            data-testid="brand-field-name"
            @update:model-value="patch({ enterprise_name: $event })"
          />
        </el-form-item>

        <el-form-item v-if="showLoginLayout" label="登录页布局" for="enterprise-brand-login-layout">
          <select
            id="enterprise-brand-login-layout"
            class="input"
            :value="modelValue.login_layout || 'stacked'"
            :disabled="disabled"
            aria-describedby="enterprise-brand-layout-help"
            @change="patch({ login_layout: ($event.target as HTMLSelectElement).value === 'split' ? 'split' : 'stacked' })"
          >
            <option value="split">左右布局</option>
            <option value="stacked">上下布局</option>
          </select>
          <p id="enterprise-brand-layout-help" class="text-xs text-gray-500">适用于登录、找回密码和重置密码页；手机端自动上下排列。</p>
        </el-form-item>

        <el-form-item label="Logo">
          <div class="asset-row">
            <div class="asset-thumb" data-testid="brand-preview-logo">
              <img v-if="modelValue.logo_url" :src="modelValue.logo_url" alt="" />
              <span v-else>{{ monogram }}</span>
            </div>
            <label class="dropzone flex-1" :class="{ busy: uploadingSlot === 'logo' }">
              <input
                class="file-input"
                type="file"
                accept="image/jpeg,image/png,image/webp"
                data-testid="brand-upload-logo"
                :disabled="disabled || Boolean(uploadingSlot)"
                @change="onFileSelect('logo', $event)"
              >
              <strong>{{ uploadingSlot === 'logo' ? '上传中…' : (modelValue.logo_url ? '替换 Logo' : '上传 Logo') }}</strong>
              <span>建议 160 × 160 像素，优先使用透明 PNG；左右布局的 Logo 显示区约为 40 × 40 像素</span>
              <span>JPG / PNG / WebP，建议不超过 2 MB</span>
            </label>
          </div>
          <el-button
            v-if="canRestoreSlot('logo')"
            size="small"
            class="restore-btn"
            data-testid="brand-restore-logo"
            :disabled="disabled || Boolean(uploadingSlot)"
            @click="$emit('restore-slot', 'logo')"
          >
            恢复默认
          </el-button>
        </el-form-item>

        <el-form-item label="登录页背景">
          <label class="dropzone" :class="{ busy: uploadingSlot === 'background' }">
            <input
              class="file-input"
              type="file"
              accept="image/jpeg,image/png,image/webp"
              data-testid="brand-upload-background"
              :disabled="disabled || Boolean(uploadingSlot)"
              @change="onFileSelect('background', $event)"
            >
            <strong>{{ uploadingSlot === 'background' ? '上传中…' : (usingCustomBackground ? '替换背景图' : '上传背景图') }}</strong>
            <span>JPG / PNG / WebP，文件不超过 5 MB（支持 2 MB 以内 PNG）</span>
          </label>
          <el-button
            v-if="canRestoreSlot('background')"
            size="small"
            class="restore-btn"
            data-testid="brand-restore-background"
            :disabled="disabled || Boolean(uploadingSlot)"
            @click="$emit('restore-slot', 'background')"
          >
            恢复默认背景
          </el-button>
          <div v-if="modelValue.background_sha256 && usingCustomBackground" class="metadata">
            <span>{{ modelValue.background_content_type }}</span>
            <span>{{ modelValue.background_size_bytes }} bytes</span>
            <code>{{ modelValue.background_sha256 }}</code>
          </div>
        </el-form-item>

        <el-form-item label="标题">
          <el-input
            :model-value="modelValue.title"
            maxlength="40"
            show-word-limit
            data-testid="brand-field-title"
            @update:model-value="patch({ title: $event })"
          />
        </el-form-item>

        <el-form-item label="简介">
          <el-input
            :model-value="modelValue.body"
            type="textarea"
            :rows="3"
            maxlength="120"
            show-word-limit
            data-testid="brand-field-body"
            @update:model-value="patch({ body: $event })"
          />
        </el-form-item>

        <el-form-item label="标语">
          <el-input
            :model-value="modelValue.slogan"
            maxlength="60"
            show-word-limit
            data-testid="brand-field-slogan"
            @update:model-value="patch({ slogan: $event })"
          />
        </el-form-item>

        <el-form-item label="显示版权">
          <div class="copyright-row">
            <el-switch
              :model-value="modelValue.show_copyright"
              data-testid="brand-field-show-copyright"
              @update:model-value="patch({ show_copyright: Boolean($event) })"
            />
          </div>
        </el-form-item>

        <el-form-item v-if="modelValue.show_copyright" label="版权署名" data-testid="brand-field-copyright-name-wrap">
          <el-input
            :model-value="modelValue.copyright_name"
            maxlength="255"
            placeholder="留空则使用品牌名称"
            data-testid="brand-field-copyright-name"
            @update:model-value="patch({ copyright_name: $event })"
          />
        </el-form-item>

        <details class="more-assets" data-testid="brand-more-assets">
          <summary>更多素材（可选）</summary>
          <div class="more-assets-body">
            <el-form-item label="紧凑图标">
              <div class="asset-row">
                <div class="asset-thumb">
                  <img v-if="modelValue.compact_icon_url" :src="modelValue.compact_icon_url" alt="" />
                  <span v-else>{{ monogram }}</span>
                </div>
                <label class="dropzone flex-1" :class="{ busy: uploadingSlot === 'compact_icon' }">
                  <input
                    class="file-input"
                    type="file"
                    accept="image/jpeg,image/png,image/webp"
                    data-testid="brand-upload-compact-icon"
                    :disabled="disabled || Boolean(uploadingSlot)"
                    @change="onFileSelect('compact_icon', $event)"
                  >
                  <strong>{{ uploadingSlot === 'compact_icon' ? '上传中…' : '上传紧凑图标' }}</strong>
                  <span>建议 128 × 128 像素，用于收起侧栏与浏览器标签图标</span>
                </label>
              </div>
              <el-button
                v-if="canRestoreSlot('compact_icon')"
                size="small"
                class="restore-btn"
                data-testid="brand-restore-compact-icon"
                :disabled="disabled || Boolean(uploadingSlot)"
                @click="$emit('restore-slot', 'compact_icon')"
              >
                恢复默认
              </el-button>
            </el-form-item>

            <el-form-item label="深色 Logo">
              <div class="asset-row">
                <div class="asset-thumb dark">
                  <img v-if="modelValue.logo_dark_url" :src="modelValue.logo_dark_url" alt="" />
                  <span v-else>{{ monogram }}</span>
                </div>
                <label class="dropzone flex-1" :class="{ busy: uploadingSlot === 'logo_dark' }">
                  <input
                    class="file-input"
                    type="file"
                    accept="image/jpeg,image/png,image/webp"
                    data-testid="brand-upload-logo-dark"
                    :disabled="disabled || Boolean(uploadingSlot)"
                    @change="onFileSelect('logo_dark', $event)"
                  >
                  <strong>{{ uploadingSlot === 'logo_dark' ? '上传中…' : '上传深色 Logo' }}</strong>
                  <span>建议 160 × 160 像素，深色模式下优先使用；左右布局的 Logo 显示区约为 40 × 40 像素</span>
                </label>
              </div>
              <el-button
                v-if="canRestoreSlot('logo_dark')"
                size="small"
                class="restore-btn"
                data-testid="brand-restore-logo-dark"
                :disabled="disabled || Boolean(uploadingSlot)"
                @click="$emit('restore-slot', 'logo_dark')"
              >
                恢复默认
              </el-button>
            </el-form-item>

            <el-form-item label="空状态插画">
              <div class="asset-row">
                <div class="asset-thumb wide">
                  <img v-if="modelValue.empty_illustration_url" :src="modelValue.empty_illustration_url" alt="" />
                  <span v-else>无</span>
                </div>
                <label class="dropzone flex-1" :class="{ busy: uploadingSlot === 'empty_illustration' }">
                  <input
                    class="file-input"
                    type="file"
                    accept="image/jpeg,image/png,image/webp"
                    data-testid="brand-upload-empty-illustration"
                    :disabled="disabled || Boolean(uploadingSlot)"
                    @change="onFileSelect('empty_illustration', $event)"
                  >
                  <strong>{{ uploadingSlot === 'empty_illustration' ? '上传中…' : '上传空状态插画' }}</strong>
                  <span>用于无数据与服务不可用页</span>
                </label>
              </div>
              <el-button
                v-if="canRestoreSlot('empty_illustration')"
                size="small"
                class="restore-btn"
                data-testid="brand-restore-empty-illustration"
                :disabled="disabled || Boolean(uploadingSlot)"
                @click="$emit('restore-slot', 'empty_illustration')"
              >
                恢复默认
              </el-button>
            </el-form-item>
          </div>
        </details>

        <el-alert
          v-if="validationError"
          :title="validationError"
          type="error"
          :closable="false"
          class="mt-3"
          data-testid="brand-validation-error"
        />
      </el-form>
    </div>

    <div class="preview-panel">
      <div class="panel-head">
        <h2>效果预览</h2>
        <span class="tag">桌面端</span>
      </div>
      <div
        class="preview"
        :class="{ 'painuoyun-default-background': isPainuoyunGradient && !usingCustomBackground }"
        :style="previewStyle"
      >
        <div class="preview-shade" />
        <div class="preview-copy">
          <div class="preview-logo" v-if="modelValue.logo_url">
            <img :src="modelValue.logo_url" :alt="modelValue.enterprise_name" />
          </div>
          <small>{{ modelValue.enterprise_name || '企业工作台' }}</small>
          <h2>{{ modelValue.title || '企业工作台' }}</h2>
          <strong>{{ modelValue.slogan || '安全、统一的企业访问入口' }}</strong>
          <p>{{ modelValue.body || '使用企业管理员或员工账号安全访问组织资源。' }}</p>
          <div class="preview-footer" data-testid="brand-preview-footer">
            <span>仅限授权企业成员访问</span>
            <span v-if="modelValue.show_copyright && (modelValue.copyright_name || modelValue.enterprise_name)">
              © {{ currentYear }} {{ modelValue.copyright_name || modelValue.enterprise_name }}
            </span>
          </div>
        </div>
      </div>
      <dl class="preview-summary">
        <div><dt>背景显示</dt><dd>{{ usingCustomBackground ? '自定义背景' : '默认外观' }}</dd></div>
        <div><dt>标题上限</dt><dd>40 字符</dd></div>
        <div><dt>正文上限</dt><dd>120 字符</dd></div>
        <div><dt>Slogan 上限</dt><dd>60 字符</dd></div>
      </dl>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { EnterpriseBrandSlot, EnterpriseLoginLayout } from '@/types/enterprise'

export interface BrandEditorModel {
  enterprise_name: string
  title: string
  body: string
  slogan: string
  show_copyright: boolean
  copyright_name: string
  background_style: string
  login_layout?: EnterpriseLoginLayout
  logo_url: string
  logo_dark_url: string
  compact_icon_url: string
  empty_illustration_url: string
  background_url: string
  background_content_type?: string
  background_sha256?: string
  background_size_bytes?: number
}

const props = withDefaults(
  defineProps<{
    modelValue: BrandEditorModel
    formTitle?: string
    disabled?: boolean
    uploadingSlot?: string
    validationError?: string
    showRestoreActions?: boolean
    showLoginLayout?: boolean
  }>(),
  {
    formTitle: '品牌内容',
    disabled: false,
    uploadingSlot: '',
    validationError: '',
    showRestoreActions: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: BrandEditorModel]
  'upload-slot': [slot: EnterpriseBrandSlot, file: File]
  'restore-slot': [slot: EnterpriseBrandSlot]
}>()

const currentYear = new Date().getFullYear()

function patch(partial: Partial<BrandEditorModel>) {
  emit('update:modelValue', { ...props.modelValue, ...partial })
}

function onFileSelect(slot: EnterpriseBrandSlot, event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) {
    emit('upload-slot', slot, file)
  }
  input.value = ''
}

const usingCustomBackground = computed(() => {
  const url = props.modelValue.background_url
  return Boolean(url) && url !== '/logo.svg'
})

const isPainuoyunGradient = computed(() => props.modelValue.background_style === 'painuoyun_gradient')
const monogram = computed(() => (props.modelValue.enterprise_name || 'E').trim().slice(0, 1).toUpperCase())

function canRestoreSlot(slot: EnterpriseBrandSlot): boolean {
  if (!props.showRestoreActions) return false
  if (slot === 'background') return usingCustomBackground.value
  if (slot === 'logo') return Boolean(props.modelValue.logo_url)
  if (slot === 'logo_dark') return Boolean(props.modelValue.logo_dark_url)
  if (slot === 'compact_icon') return Boolean(props.modelValue.compact_icon_url)
  if (slot === 'empty_illustration') return Boolean(props.modelValue.empty_illustration_url)
  return false
}

const previewStyle = computed(() => {
  if (!usingCustomBackground.value) return {}
  const url = props.modelValue.background_url
  const sha = props.modelValue.background_sha256 || ''
  const version = url === '/api/v1/enterprise/brand/background' && /^[a-f\d]{64}$/i.test(sha)
    ? `?v=${sha}`
    : ''
  return { backgroundImage: `url("${url}${version}")` }
})
</script>

<style scoped>
.brand-grid{display:grid;grid-template-columns:minmax(0,520px) minmax(320px,1fr);gap:28px;align-items:start}
.content-panel,.preview-panel{background:white;border:1px solid #ebeef5;border-radius:8px;padding:20px}
.panel-head{display:flex;justify-content:space-between;align-items:center;margin-bottom:16px}
.panel-head h2{margin:0;font-size:16px;font-weight:600;color:#0f172a}
.panel-head .tag{font-size:12px;color:#64748b;background:#f1f5f9;padding:2px 8px;border-radius:999px}
.asset-row{display:flex;align-items:center;gap:12px;width:100%}
.asset-thumb{display:flex;align-items:center;justify-content:center;width:52px;height:52px;flex-shrink:0;border:1px solid #e2e8f0;border-radius:8px;background:#f8fafc;color:#475569;font-weight:700;overflow:hidden}
.asset-thumb.dark{background:#0f172a;color:#f8fafc;border-color:#334155}
.asset-thumb.wide{width:72px}
.asset-thumb img{max-width:100%;max-height:100%;object-fit:contain}
.dropzone{display:flex;flex-direction:column;gap:4px;border:1px dashed #dcdfe6;border-radius:6px;padding:12px 14px;cursor:pointer;position:relative;width:100%}
.dropzone.busy{opacity:.6;cursor:progress}
.dropzone strong{font-size:13px;color:#0f172a}
.dropzone span{font-size:12px;color:#64748b}
.file-input{position:absolute;inset:0;opacity:0;cursor:pointer}
.restore-btn{margin-top:8px}
.copyright-row{display:flex;align-items:center;gap:12px}
.more-assets{border:1px solid #e2e8f0;border-radius:6px;padding:10px 12px;margin-top:8px}
.more-assets summary{cursor:pointer;font-size:13px;font-weight:500;color:#334155}
.more-assets-body{margin-top:12px}
.metadata{display:grid;grid-template-columns:1fr 1fr;gap:6px 12px;margin:10px 0 0;color:#64748b;font-size:12px}
.metadata code{grid-column:1/-1;overflow-wrap:anywhere}
.preview{position:relative;aspect-ratio:16/10;border-radius:8px;background:#173f3d center/cover;color:white;overflow:hidden}
.preview.painuoyun-default-background{background:radial-gradient(circle at 18% 14%,rgba(94,234,212,.5),transparent 28%),linear-gradient(135deg,#0f766e,#134e4a 58%,#0f172a)}
.preview-shade{position:absolute;inset:0;background:rgba(9,31,31,.72)}
.preview-copy{position:absolute;left:0;right:0;bottom:0;padding:24px}
.preview-logo{margin-bottom:10px;height:32px;display:flex;align-items:center}
.preview-logo img{max-height:32px;width:auto;object-fit:contain}
.preview-copy small{display:block;margin:0 0 6px;color:#a7f3d0}
.preview-copy h2{margin:0 0 8px;font-size:24px;overflow-wrap:anywhere}
.preview-copy strong{display:block;margin-bottom:6px;color:#a7f3d0}
.preview-copy p{color:#d1fae5;line-height:1.5;margin:0;font-size:13px}
.preview-footer{display:flex;flex-wrap:wrap;gap:12px;margin-top:12px;font-size:11px;color:#cbd5e1}
.preview-summary{display:grid;grid-template-columns:1fr 1fr;gap:10px 16px;margin:18px 0 0;font-size:13px}
.preview-summary dt{color:#94a3b8}
.preview-summary dd{margin:2px 0 0;color:#1e293b;font-weight:500}
@media(max-width:900px){.brand-grid{grid-template-columns:1fr}}
</style>
