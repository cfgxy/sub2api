<template>
  <TablePageLayout>
    <template #actions>
      <div class="flex items-center justify-between gap-3">
        <h2 class="text-xl font-bold">{{ t('enterprise.balanceAllocation.title') }}</h2>
        <button class="btn btn-secondary" :disabled="loading || saving" @click="load">{{ t('enterprise.balanceAllocation.refresh') }}</button>
      </div>
    </template>
    <template #table>
      <div v-if="result" class="mb-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4" data-testid="balance-allocation-totals">
        <dl v-for="card in cards" :key="card.label" class="card p-4">
          <dt class="text-sm text-gray-500">{{ t(card.label) }}</dt>
          <dd class="mt-2 text-lg font-semibold tabular-nums">{{ money(card.value) }}</dd>
        </dl>
      </div>
      <p v-if="loadFailed" role="alert" class="mb-3 text-sm text-red-600">{{ t('enterprise.balanceAllocation.unavailable') }}</p>
      <DataTable :columns="columns" :data="result?.items ?? []" :loading="loading" row-key="employee_id">
        <template #cell-configured_credit="{ value }">{{ money(value) }}</template>
        <template #cell-usage_credit="{ value }">{{ money(value) }}</template>
        <template #cell-remaining_credit="{ value }">{{ money(value) }}</template>
        <template #cell-overage_credit="{ value }">{{ money(value) }}</template>
        <template #cell-actions="{ row }">
          <button type="button" class="btn btn-secondary" :disabled="row.employee_status !== 'active'" @click="edit(row)">{{ t('enterprise.balanceAllocation.edit') }}</button>
        </template>
      </DataTable>
    </template>
  </TablePageLayout>
  <BaseDialog :show="editing !== null" :title="t('enterprise.balanceAllocation.edit')" @close="close">
    <form id="balance-allocation-form" class="space-y-4" @submit.prevent="save">
      <p class="break-all text-sm">{{ editing?.email }}</p>
      <label class="block">
        <span class="input-label">{{ t('admin.enterprise.terms.allocation') }}</span>
        <input v-model.trim="credit" class="input" inputmode="decimal" :disabled="saving" required maxlength="21" pattern="[0-9]{1,12}(\.[0-9]{1,8})?" />
      </label>
      <label class="block">
        <span class="input-label">{{ t('enterprise.balanceAllocation.reason') }}</span>
        <textarea v-model.trim="reason" class="input" :disabled="saving" required maxlength="200" />
      </label>
      <p v-if="error" role="alert" class="text-sm text-red-600">{{ t(error) }}</p>
    </form>
    <template #footer>
      <button type="button" class="btn btn-secondary" :disabled="saving" @click="close">{{ t('common.cancel') }}</button>
      <button form="balance-allocation-form" type="submit" class="btn btn-primary" :disabled="saving || stale || !reason || !credit">{{ t('common.save') }}</button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { isAxiosError } from 'axios'
import { enterpriseAPI } from '@/api/enterprise'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import type { Column } from '@/components/common/types'
import type { EnterpriseBalanceAllocation, EnterpriseBalanceAllocations } from '@/types/enterprise'
import { formatEnterpriseCurrencyOrDash as money } from '@/utils/enterpriseAmounts'

const props = defineProps<{ enterpriseId: number }>()
const { t } = useI18n()
const result = ref<EnterpriseBalanceAllocations>()
const loading = ref(false)
const loadFailed = ref(false)
const saving = ref(false)
const editing = ref<EnterpriseBalanceAllocation | null>(null)
const credit = ref('')
const reason = ref('')
const error = ref('')
const stale = ref(false)

const cards = computed(() => [
  { label: 'enterprise.balanceAllocation.balance', value: result.value?.remaining_balance },
  { label: 'enterprise.balanceAllocation.allocatedRemaining', value: result.value?.allocated_remaining_total },
  { label: 'enterprise.balanceAllocation.unallocated', value: result.value?.unallocated_balance },
  { label: 'enterprise.balanceAllocation.overage', value: result.value?.total_overage_credit },
])
const columns = computed<Column[]>(() => [
  { key: 'email', label: t('enterprise.balanceAllocation.employee') },
  { key: 'configured_credit', label: t('admin.enterprise.terms.allocation') },
  { key: 'usage_credit', label: t('admin.enterprise.terms.actualCost') },
  { key: 'remaining_credit', label: t('admin.enterprise.terms.remaining') },
  { key: 'overage_credit', label: t('admin.enterprise.terms.overage') },
  { key: 'actions', label: t('enterprise.balanceAllocation.edit') },
])

async function load() {
  loading.value = true
  loadFailed.value = false
  try {
    result.value = await enterpriseAPI.listBalanceAllocations(props.enterpriseId)
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

function edit(row: EnterpriseBalanceAllocation) {
  editing.value = row
  credit.value = row.configured_credit
  reason.value = ''
  error.value = ''
  stale.value = false
}

function close() {
  if (!saving.value) editing.value = null
}

async function save() {
  const row = editing.value
  if (!row || saving.value || stale.value || !reason.value.trim() || !/^\d{1,12}(\.\d{1,8})?$/.test(credit.value)) return
  saving.value = true
  error.value = ''
  try {
    await enterpriseAPI.setBalanceAllocation(row.employee_id, { enterprise_id: props.enterpriseId, credit: credit.value, expected_version: row.version, reason: reason.value.trim() })
    editing.value = null
    await load()
  } catch (e) {
    const status = isAxiosError(e) ? e.response?.status : (e as { status?: number })?.status
    const message = isAxiosError(e) ? e.response?.data?.message : (e as { message?: string })?.message
    if (status === 409 && /version/i.test(message ?? '')) {
      stale.value = true
      error.value = 'enterprise.balanceAllocation.conflict'
      await load()
    } else {
      error.value = status === 409 ? 'enterprise.balanceAllocation.exceeded' : 'enterprise.balanceAllocation.saveFailed'
    }
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
