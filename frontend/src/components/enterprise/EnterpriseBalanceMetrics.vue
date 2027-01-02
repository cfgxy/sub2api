<template>
  <div v-for="metric in metrics" :key="metric.key" class="min-w-0">
    <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t(`admin.enterprise.terms.${metric.key}`) }}</dt>
    <dd class="mt-1 text-base font-semibold tabular-nums" :class="metric.key === 'overage' && Number(metric.value) > 0 ? 'text-red-600 dark:text-red-400' : 'text-gray-900 dark:text-white'">
      {{ formatEnterpriseAmountOrDash(metric.value) }}
    </dd>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatEnterpriseAmountOrDash } from '@/utils/enterpriseAmounts'

const props = defineProps<{ allocation?: string | null; used?: string | null; remaining?: string | null; overage?: string | null }>()
const { t } = useI18n()
const metrics = computed(() => [
  { key: 'allocation', value: props.allocation }, { key: 'actualCost', value: props.used },
  { key: 'remaining', value: props.remaining }, { key: 'overage', value: props.overage },
])
</script>
