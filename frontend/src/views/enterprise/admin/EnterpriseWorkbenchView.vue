<template>
  <div class="space-y-6">
    <!-- 页头 -->
    <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
      <div class="min-w-0">
        <p class="text-xs font-semibold uppercase tracking-wider text-gray-400 dark:text-dark-400">
          {{ t('enterprise.workbench.eyebrow') }}
        </p>
        <h2 class="mt-1 text-xl font-bold text-gray-900 dark:text-white">{{ t('enterprise.workbench.title') }}</h2>
      </div>
      <button
        type="button"
        class="btn btn-secondary w-full sm:w-auto"
        :disabled="loading"
        data-testid="workbench-refresh"
        @click="load"
      >
        <Icon name="refresh" size="md" class="mr-2" :class="{ 'animate-spin': loading }" />
        {{ t('enterprise.workbench.refresh') }}
      </button>
    </div>

    <!-- 错误态：数据源不可用 -->
    <div
      v-if="hasSourceIssue"
      role="status"
      class="card flex flex-col gap-1 border-l-4 border-l-amber-500 p-4"
    >
      <span class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.partialTitle') }}</span>
      <span class="text-xs text-gray-500 dark:text-dark-400">
        {{ t('enterprise.workbench.partialHint', { sources: sourceIssueText }) }}
      </span>
      <div>
        <button type="button" class="btn btn-secondary btn-sm mt-2" :disabled="loading" @click="load">
          {{ t('enterprise.workbench.retry') }}
        </button>
      </div>
    </div>

    <!-- 加载态 -->
    <div v-if="loading && !summary" class="flex items-center justify-center py-16">
      <LoadingSpinner />
    </div>

    <template v-else-if="isBalanceMode">
      <div data-testid="workbench-balance-panel" class="space-y-6">
        <!-- 充值型概览指标 -->
        <section class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4" :aria-label="t('enterprise.workbench.overviewAria')">
          <div class="card p-4">
            <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.balance.serviceType') }}</p>
            <p class="mt-2 truncate text-xl font-bold text-gray-900 dark:text-white">{{ t('enterprise.workbench.balance.serviceTypeValue') }}</p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.balance.serviceTypeHint') }}</p>
          </div>
          <div class="card p-4" data-testid="workbench-remaining-balance">
            <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.balance.remainingBalance') }}</p>
            <p
              class="mt-2 truncate text-xl font-bold tabular-nums"
              :class="balanceExhausted ? 'text-red-600 dark:text-red-400' : 'text-gray-900 dark:text-white'"
            >
              {{ formatBalanceDisplay(summary?.remaining_balance) }}
            </p>
            <p class="mt-1 text-xs" :class="balanceExhausted ? 'text-red-600 dark:text-red-400' : 'text-gray-500 dark:text-dark-400'">
              {{ balanceHintText }}
            </p>
          </div>
          <div class="card p-4">
            <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.balance.totalCost') }}</p>
            <p class="mt-2 truncate text-xl font-bold tabular-nums text-gray-900 dark:text-white">
              {{ formatEnterpriseAmount(summary?.total_usage_credit) }}
            </p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.balance.totalCostHint') }}</p>
          </div>
          <div class="card p-4">
            <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.balance.totalRequests') }}</p>
            <p class="mt-2 truncate text-xl font-bold tabular-nums text-gray-900 dark:text-white">
              {{ summary?.total_requests ?? 0 }}
            </p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.balance.totalRequestsHint') }}</p>
          </div>
        </section>

        <!-- 充值型状态摘要 -->
        <section class="grid grid-cols-1 gap-4 lg:grid-cols-2">
          <div class="card flex items-start gap-3 p-4">
            <StatusBadge
              :status="balanceMissing ? 'neutral' : balanceExhausted ? 'error' : 'active'"
              label=""
              class="mt-1"
            />
            <div class="min-w-0">
              <p class="text-sm font-semibold text-gray-900 dark:text-white">{{ balanceStatusTitle }}</p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ balanceStatusNote }}</p>
            </div>
          </div>
          <div class="card flex items-start gap-3 p-4">
            <StatusBadge status="neutral" label="" class="mt-1" />
            <div class="min-w-0">
              <p class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('enterprise.workbench.balance.employeesWithUsage', { count: summary?.employee_count || 0 }) }}
              </p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ t('enterprise.workbench.activeEmployees', { count: summary?.active_employee_count || 0 }) }}
              </p>
            </div>
          </div>
        </section>

        <!-- 趋势与员工消费排行 -->
        <section class="grid grid-cols-1 gap-4 xl:grid-cols-3">
          <div class="card p-4 xl:col-span-2">
            <div class="mb-4 flex flex-wrap items-start justify-between gap-2">
              <div>
                <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.trendTitle') }}</h3>
                <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.trendHint') }}</p>
              </div>
              <span class="whitespace-nowrap text-xs text-gray-500 dark:text-dark-400">{{ trendSourceLabel }}</span>
            </div>
            <div
              v-if="!trendLabels.length"
              class="flex h-56 items-center justify-center text-sm text-gray-500 dark:text-dark-400"
            >
              {{ t('enterprise.workbench.trendEmpty') }}
            </div>
            <EnterpriseUsageTrendChart
              v-else
              :labels="trendLabels"
              :values="trendValues"
              :dataset-label="t('enterprise.workbench.datasetRequests')"
            />
          </div>

          <div class="card p-4">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.balance.employeeSummaryTitle') }}</h3>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.balance.employeeSummaryHint') }}</p>
            <div
              v-if="!topEmployees.length"
              class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-dark-400"
            >
              {{ t('enterprise.workbench.employeeUsageEmpty') }}
            </div>
            <div v-else class="mt-4 space-y-3">
              <div v-for="item in topEmployees" :key="item.employee_id" class="border-b border-gray-100 pb-2.5 last:border-b-0 dark:border-dark-800">
                <p class="truncate text-xs font-medium text-gray-900 dark:text-white" :title="item.email">{{ item.email }}</p>
                <dl class="mt-2 grid grid-cols-2 gap-2">
                  <EnterpriseBalanceMetrics v-bind="{ allocation: item.configured_credit, used: item.usage_credit, remaining: item.remaining_credit, overage: item.overage_credit }" />
                </dl>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('enterprise.common.requestCount', { count: item.requests }) }}</p>
              </div>
            </div>
          </div>
        </section>

        <!-- 最近操作 -->
        <section class="card p-4">
          <div class="mb-4 flex flex-wrap items-start justify-between gap-2">
            <div>
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.recentTitle') }}</h3>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.recentHint') }}</p>
            </div>
            <RouterLink
              to="/enterprise/admin/audit"
              class="whitespace-nowrap text-xs font-semibold text-primary-600 hover:text-primary-700 dark:text-primary-400"
            >
              {{ t('enterprise.workbench.viewAudit') }}
            </RouterLink>
          </div>
          <div
            v-if="activityState === 'unavailable'"
            class="flex h-32 items-center justify-center text-sm text-gray-500 dark:text-dark-400"
          >
            {{ t('enterprise.workbench.auditUnavailable') }}
          </div>
          <div
            v-else-if="!recentAuditEvents.length"
            class="flex h-32 items-center justify-center text-sm text-gray-500 dark:text-dark-400"
          >
            {{ t('enterprise.workbench.recentEmpty') }}
          </div>
          <ul v-else class="space-y-4 border-l border-gray-200 pl-5 dark:border-dark-700">
            <li v-for="event in recentAuditEvents" :key="event.id" class="relative">
              <span
                class="absolute -left-[23px] top-1.5 h-2 w-2 rounded-full bg-primary-500 ring-2 ring-white dark:ring-dark-900"
                aria-hidden="true"
              ></span>
              <p class="text-xs font-semibold text-gray-900 dark:text-white" :title="`${event.event_type} · ${event.entity_type}`">
                {{ auditEventLabel(event.event_type, t) }}
                <span v-if="event.entity_type" class="font-normal text-gray-500 dark:text-dark-400">
                  · {{ auditEntityLabel(event.entity_type, t) }}
                </span>
              </p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ auditActorLabel(event.actor_ref, t) }} · {{ formatDate(event.created_at) }}
              </p>
            </li>
          </ul>
        </section>

        <!-- 员工消费概况 -->
        <section class="card p-4">
          <div class="mb-4">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.balance.overviewTitle') }}</h3>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.balance.overviewHint') }}</p>
          </div>
          <DataTable
            :columns="balanceEmployeeColumns"
            :data="employeeSummaries"
            :loading="loading"
            row-key="employee_id"
          >
            <template #cell-configured_credit="{ value }">{{ formatEnterpriseAmount(value) }}</template>
            <template #cell-usage_credit="{ value }">{{ formatEnterpriseAmount(value) }}</template>
            <template #cell-remaining_credit="{ value }">{{ formatEnterpriseAmount(value) }}</template>
            <template #cell-overage_credit="{ value }">
              <span :class="isPositiveAmount(value) ? 'font-semibold text-red-600 dark:text-red-400' : 'text-gray-500 dark:text-dark-400'">
                {{ formatEnterpriseAmount(value) }}
              </span>
            </template>
            <template #empty>
              <EmptyState :title="t('enterprise.workbench.balance.overviewEmptyTitle')" :description="t('enterprise.workbench.balance.overviewEmptyDescription')" />
            </template>
          </DataTable>
        </section>
      </div>
    </template>

    <template v-else>
      <!-- 概览指标 -->
      <section class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4" :aria-label="t('enterprise.workbench.overviewAria')">
        <div class="card p-4">
          <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.currentSubscription') }}</p>
          <p class="mt-2 truncate text-xl font-bold text-gray-900 dark:text-white">
            {{ summary?.subscription_plan || t('enterprise.workbench.notRetrieved') }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
            {{ subscriptionStatusText }}
          </p>
        </div>
        <div class="card p-4">
          <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ terms.pool }}</p>
          <p class="mt-2 truncate text-xl font-bold text-gray-900 dark:text-white">
            {{ formatEnterpriseAmount(summary?.enterprise_pool_limit) }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
            {{ t('enterprise.workbench.poolHint', { quota: terms.quota, source: poolSourceLabel }) }}{{ poolObservedAtLabel ? ` · ${poolObservedAtLabel}` : '' }}
          </p>
        </div>
        <div class="card p-4">
          <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.poolRemaining', { remaining: terms.remaining }) }}</p>
          <p
            class="mt-2 truncate text-xl font-bold"
            :class="summary?.enterprise_pool_exhausted ? 'text-red-600 dark:text-red-400' : 'text-gray-900 dark:text-white'"
          >
            {{ formatEnterpriseAmount(summary?.enterprise_pool_remaining) }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
            {{ t(summary?.enterprise_pool_exhausted ? 'enterprise.workbench.poolExhaustedHint' : 'enterprise.workbench.poolRemainingHint') }}
          </p>
        </div>
        <div class="card p-4">
          <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.totalPoolUsed') }}</p>
          <p class="mt-2 truncate text-xl font-bold text-gray-900 dark:text-white">
            {{ formatEnterpriseAmount(summary?.enterprise_pool_used) }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
            {{ t('enterprise.workbench.totalPoolUsedHint') }}
          </p>
        </div>
      </section>

      <!-- 状态摘要 -->
      <section class="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <div class="card flex items-start gap-3 p-4">
          <StatusBadge
            :status="summary?.enterprise_pool_exhausted ? 'error' : 'active'"
            label=""
            class="mt-1"
          />
          <div class="min-w-0">
            <p class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t(summary?.enterprise_pool_exhausted ? 'enterprise.workbench.poolExhausted' : 'enterprise.workbench.poolAvailable', { pool: terms.pool }) }}
            </p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ summary?.enterprise_pool_exhausted
                ? t('enterprise.workbench.poolExhaustedNote', { overage: terms.overage })
                : t('enterprise.workbench.poolAvailableNote', { quota: terms.quota, allocation: terms.allocation }) }}
            </p>
          </div>
        </div>
        <div class="card flex items-start gap-3 p-4">
          <StatusBadge status="neutral" label="" class="mt-1" />
          <div class="min-w-0">
            <p class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('enterprise.workbench.employeesWithUsage', { count: summary?.employee_count || 0 }) }}
            </p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ t('enterprise.workbench.activeEmployees', { count: summary?.active_employee_count || 0 }) }}
            </p>
          </div>
        </div>
        <div class="card flex items-start gap-3 p-4">
          <StatusBadge status="neutral" label="" class="mt-1" />
          <div class="min-w-0">
            <p class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.subscriptionExpiry') }}</p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ subscriptionExpiryText }}
            </p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ weeklyResetText }}
            </p>
          </div>
        </div>
        <div v-if="summary?.scheduled_subscription_since" class="card flex items-start gap-3 p-4">
          <StatusBadge status="neutral" label="" class="mt-1" />
          <div class="min-w-0">
            <p class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('enterprise.workbench.scheduledPlan', { plan: summary.scheduled_subscription_plan || t('enterprise.workbench.unknownPlan') }) }}
            </p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ t('enterprise.workbench.scheduledSince', { time: formatOptionalDate(summary.scheduled_subscription_since) }) }}
            </p>
          </div>
        </div>
      </section>

      <!-- 趋势与员工额度 -->
      <section class="grid grid-cols-1 gap-4 xl:grid-cols-3">
        <div class="card p-4 xl:col-span-2">
          <div class="mb-4 flex flex-wrap items-start justify-between gap-2">
            <div>
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.trendTitle') }}</h3>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
                {{ t('enterprise.workbench.trendHint') }}
              </p>
            </div>
            <span class="whitespace-nowrap text-xs text-gray-500 dark:text-dark-400">
              {{ trendSourceLabel }}
            </span>
          </div>
          <div
            v-if="!trendLabels.length"
            class="flex h-56 items-center justify-center text-sm text-gray-500 dark:text-dark-400"
          >
            {{ t('enterprise.workbench.trendEmpty') }}
          </div>
          <EnterpriseUsageTrendChart
            v-else
            :labels="trendLabels"
            :values="trendValues"
            :dataset-label="t('enterprise.workbench.datasetRequests')"
          />
        </div>

        <div class="card p-4">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.employeeUsageTitle', { allocation: terms.allocation }) }}</h3>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
            {{ t('enterprise.workbench.employeeUsageHint', { allocation: terms.allocation }) }}
          </p>
          <div
            v-if="!topEmployees.length"
            class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-dark-400"
          >
            {{ t('enterprise.workbench.employeeUsageEmpty') }}
          </div>
          <div v-else class="mt-4 space-y-4">
            <div v-for="item in topEmployees" :key="item.employee_id">
              <div class="flex items-baseline justify-between gap-3 text-xs">
                <span class="truncate font-medium text-gray-900 dark:text-white" :title="item.email">
                  {{ item.email }}
                </span>
                <span class="whitespace-nowrap text-gray-500 dark:text-dark-400">
                  {{ formatEnterpriseAmount(item.usage_credit) }} / {{ formatEnterpriseAmount(item.configured_credit) }}
                </span>
              </div>
              <div
                class="progress mt-2"
                role="progressbar"
                :aria-valuenow="usagePercentage(item)"
                aria-valuemin="0"
                aria-valuemax="100"
                :aria-label="t('enterprise.workbench.usageRateAria', { email: item.email, allocation: terms.allocation })"
              >
                <div
                  class="progress-bar"
                  :class="{ 'from-red-500 to-red-400': isPositiveAmount(item.overage_credit) }"
                  :style="{ width: `${usagePercentage(item)}%` }"
                ></div>
              </div>
              <div class="mt-1.5 flex justify-between gap-3 text-xs text-gray-500 dark:text-dark-400">
                <span>{{ terms.remaining }} {{ formatEnterpriseAmount(item.remaining_credit) }}</span>
                <span
                  v-if="isPositiveAmount(item.overage_credit)"
                  class="font-semibold text-red-600 dark:text-red-400"
                >
                  {{ terms.overage }} {{ formatEnterpriseAmount(item.overage_credit) }}
                </span>
                <span v-else class="truncate">{{ t('admin.enterprise.terms.withinAllocation') }}</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- 最近操作 -->
      <section class="card p-4">
        <div class="mb-4 flex flex-wrap items-start justify-between gap-2">
          <div>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.recentTitle') }}</h3>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">{{ t('enterprise.workbench.recentHint') }}</p>
          </div>
          <RouterLink
            to="/enterprise/admin/audit"
            class="whitespace-nowrap text-xs font-semibold text-primary-600 hover:text-primary-700 dark:text-primary-400"
          >
            {{ t('enterprise.workbench.viewAudit') }}
          </RouterLink>
        </div>
        <div
          v-if="activityState === 'unavailable'"
          class="flex h-32 items-center justify-center text-sm text-gray-500 dark:text-dark-400"
        >
          {{ t('enterprise.workbench.auditUnavailable') }}
        </div>
        <div
          v-else-if="!recentAuditEvents.length"
          class="flex h-32 items-center justify-center text-sm text-gray-500 dark:text-dark-400"
        >
          {{ t('enterprise.workbench.recentEmpty') }}
        </div>
        <ul v-else class="space-y-4 border-l border-gray-200 pl-5 dark:border-dark-700">
          <li v-for="event in recentAuditEvents" :key="event.id" class="relative">
            <span
              class="absolute -left-[23px] top-1.5 h-2 w-2 rounded-full bg-primary-500 ring-2 ring-white dark:ring-dark-900"
              aria-hidden="true"
            ></span>
            <p class="text-xs font-semibold text-gray-900 dark:text-white" :title="`${event.event_type} · ${event.entity_type}`">
              {{ auditEventLabel(event.event_type, t) }}
              <span v-if="event.entity_type" class="font-normal text-gray-500 dark:text-dark-400">
                · {{ auditEntityLabel(event.entity_type, t) }}
              </span>
            </p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ auditActorLabel(event.actor_ref, t) }} · {{ formatDate(event.created_at) }}
            </p>
          </li>
        </ul>
      </section>

      <!-- 员工分配概况 -->
      <section class="card p-4">
        <div class="mb-4">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('enterprise.workbench.overviewTitle') }}</h3>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
            {{ t('enterprise.workbench.overviewHint', { pool: terms.pool, overage: terms.overage }) }}
          </p>
        </div>
        <DataTable
          :columns="employeeColumns"
          :data="employeeSummaries"
          :loading="loading"
          row-key="employee_id"
        >
          <template #cell-overage_credit="{ value }">
            <span
              :class="isPositiveAmount(value) ? 'font-semibold text-red-600 dark:text-red-400' : 'text-gray-500 dark:text-dark-400'"
            >
              {{ formatEnterpriseAmount(value) }}
            </span>
          </template>
          <template #cell-configured_credit="{ value }">{{ formatEnterpriseAmount(value) }}</template>
          <template #cell-usage_credit="{ value }">{{ formatEnterpriseAmount(value) }}</template>
          <template #cell-remaining_credit="{ value }">{{ formatEnterpriseAmount(value) }}</template>
          <template #cell-recommendation="{ row }">
            <span :class="isPositiveAmount(row.overage_credit) ? 'text-red-600 dark:text-red-400' : 'text-gray-500 dark:text-dark-400'">
              {{ isPositiveAmount(row.overage_credit) ? t('admin.enterprise.terms.reviewOverage') : t('admin.enterprise.terms.withinAllocation') }}
            </span>
          </template>
          <template #empty>
            <EmptyState :title="t('enterprise.workbench.overviewEmptyTitle')" :description="t('enterprise.workbench.overviewEmptyDescription')" />
          </template>
        </DataTable>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import EnterpriseUsageTrendChart from '@/components/charts/EnterpriseUsageTrendChart.vue'
import { useAppStore } from '@/stores/app'
import { useEnterpriseAuthStore } from '@/stores/enterpriseAuth'
import { enterpriseAPI } from '@/api/enterprise'
import EnterpriseBalanceMetrics from '@/components/enterprise/EnterpriseBalanceMetrics.vue'
import { formatEnterpriseAmount, formatEnterpriseCurrencyOrDash as formatBalanceDisplay } from '@/utils/enterpriseAmounts'
import { auditActorLabel, auditEntityLabel, auditEventLabel, sourceStatusLabel, subscriptionStatusLabel } from '@/utils/enterpriseDisplay'
import { subscriptionDaysHoursRemaining, subscriptionDaysRemaining } from '@/utils/subscriptionTime'
import type { Column } from '@/components/common/types'
import type {
  EnterpriseDepartment,
  EnterpriseEmployee,
  EnterpriseWorkbenchAuditEvent,
  EnterpriseWorkbenchEmployeeSummary,
  EnterpriseWorkbenchSummary
} from '@/types/enterprise'

const { t, locale } = useI18n()
const appStore = useAppStore()
const auth = useEnterpriseAuthStore()

const isBalanceMode = computed(() => summary.value?.billing_mode === 'balance' || auth.isBalanceMode)
const balanceMissing = computed(() => summary.value?.remaining_balance == null)
const balanceExhausted = computed(() => {
  if (summary.value?.remaining_balance == null) return false
  return summary.value?.enterprise_pool_exhausted === true || Number(summary.value.remaining_balance) <= 0
})
const balanceHintText = computed(() => {
  if (balanceMissing.value) return t('enterprise.workbench.balance.balanceMissingHint')
  if (balanceExhausted.value) return t('enterprise.workbench.balance.balanceExhaustedHint')
  return t('enterprise.workbench.balance.balanceAvailableHint')
})
const balanceStatusTitle = computed(() => {
  if (balanceMissing.value) return t('enterprise.workbench.balance.statusMissingTitle')
  if (balanceExhausted.value) return t('enterprise.workbench.balance.statusExhaustedTitle')
  return t('enterprise.workbench.balance.statusAvailableTitle')
})
const balanceStatusNote = computed(() => {
  if (balanceMissing.value) return t('enterprise.workbench.balance.statusMissingNote')
  if (balanceExhausted.value) return t('enterprise.workbench.balance.statusExhaustedNote')
  return t('enterprise.workbench.balance.statusAvailableNote')
})
const balanceEmployeeColumns = computed<Column[]>(() => [
  { key: 'email', label: t('enterprise.workbench.columnEmployee') },
  { key: 'requests', label: t('enterprise.workbench.columnRequests') },
  { key: 'configured_credit', label: terms.value.allocation },
  { key: 'usage_credit', label: t('enterprise.workbench.balance.columnCost') },
  { key: 'remaining_credit', label: terms.value.remaining },
  { key: 'overage_credit', label: terms.value.overage },
])

const terms = computed(() => ({
  allocation: t('admin.enterprise.terms.allocation'),
  remaining: t('admin.enterprise.terms.remaining'),
  overage: t('admin.enterprise.terms.overage'),
  quota: t('admin.enterprise.terms.quota'),
  actualCost: t('admin.enterprise.terms.actualCost'),
  pool: t('admin.enterprise.terms.pool')
}))

type SourceState = 'loading' | 'ready' | 'unavailable'
const departments = ref<EnterpriseDepartment[]>([])
const employees = ref<EnterpriseEmployee[]>([])
const summary = ref<EnterpriseWorkbenchSummary>()
const recentAuditEvents = ref<EnterpriseWorkbenchAuditEvent[]>([])
const activityState = ref<SourceState>('loading')
const sourceStates = reactive({ summary: 'loading' as SourceState, directories: 'loading' as SourceState })
const loading = ref(false)
const now = ref(new Date())
let countdownTimer: number | undefined

const hasSourceIssue = computed(() => Object.values(sourceStates).some((state) => state === 'unavailable'))
const sourceIssueText = computed(() =>
  Object.entries(sourceStates)
    .filter(([, state]) => state === 'unavailable')
    .map(([name]) => t(name === 'summary' ? 'enterprise.workbench.sourceSummary' : 'enterprise.workbench.sourceDirectories'))
    .join(t('enterprise.workbench.sourceSeparator'))
)
const subscriptionStatusText = computed(() =>
  summary.value?.subscription_status
    ? subscriptionStatusLabel(summary.value.subscription_status, t)
    : t('enterprise.workbench.subscriptionUnavailable')
)
const poolSourceLabel = computed(
  () => t('enterprise.workbench.poolSource', { status: sourceStatusLabel(summary.value?.pool_source_status || 'unavailable', t) })
)
const poolObservedAtLabel = computed(() =>
  summary.value?.pool_observed_at
    ? t('enterprise.workbench.poolObservedAt', { time: new Intl.DateTimeFormat(locale.value, { hour: '2-digit', minute: '2-digit', hour12: false }).format(new Date(summary.value.pool_observed_at)) })
    : ''
)
const trendSourceLabel = computed(() =>
  t(sourceStates.summary === 'ready' ? 'enterprise.workbench.trendSource' : 'enterprise.workbench.trendSourceUnavailable')
)
const subscriptionExpiryText = computed(() => {
  const expiresAt = summary.value?.subscription_expires_at
  const days = subscriptionDaysRemaining(expiresAt, now.value)
  if (!expiresAt || days === null) return t('enterprise.workbench.subscriptionExpiryUnavailable')
  if (days === 0) return t('enterprise.workbench.subscriptionExpired')
  return t('enterprise.workbench.subscriptionExpiresAt', { time: formatDate(expiresAt), days })
})
const weeklyResetText = computed(() => {
  const remaining = subscriptionDaysHoursRemaining(summary.value?.weekly_reset_at, now.value)
  if (!remaining) return t('enterprise.workbench.weeklyResetUnavailable')
  return t('enterprise.workbench.weeklyReset', { days: remaining.days, hours: remaining.hours })
})

const employeeSummaries = computed(() => summary.value?.employee_summaries || [])
const topEmployees = computed(() =>
  [...employeeSummaries.value].sort((a, b) => Number(b.usage_credit) - Number(a.usage_credit)).slice(0, 4)
)

const employeeColumns = computed<Column[]>(() => [
  { key: 'email', label: t('enterprise.workbench.columnEmployee') },
  { key: 'requests', label: t('enterprise.workbench.columnRequests') },
  { key: 'configured_credit', label: terms.value.allocation },
  { key: 'usage_credit', label: terms.value.actualCost },
  { key: 'remaining_credit', label: terms.value.remaining },
  { key: 'overage_credit', label: terms.value.overage },
  { key: 'recommendation', label: t('enterprise.workbench.columnRecommendation') }
])

// 后端以 NUMERIC(20,8) 定长字符串返回（零值为 "0.00000000"），按数值判断而非字符串比较
const isPositiveAmount = (value?: string | null) => Number(value ?? 0) > 0

// 概览汇总有意不传 window_type：它反映整体快照，与用量页的窗口筛选口径不同
const params = (): Record<string, string | number> => ({})
const formatDate = (value: string | Date) =>
  new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value))
const formatOptionalDate = (value?: string) => (value ? formatDate(value) : t('enterprise.workbench.notRetrieved'))
const trendLabel = (value: string) =>
  new Intl.DateTimeFormat(locale.value, { month: 'numeric', day: 'numeric' }).format(new Date(value))
const trendLabels = computed(() => (summary.value?.usage_trend || []).map((point) => trendLabel(point.at)))
const trendValues = computed(() => (summary.value?.usage_trend || []).map((point) => point.requests))

const usagePercentage = (item: EnterpriseWorkbenchEmployeeSummary) =>
  Math.min(100, Math.round((Number(item.usage_credit) / Math.max(Number(item.configured_credit), 1)) * 100))
const resetData = () => {
  summary.value = undefined
  sourceStates.summary = 'loading'
}

async function loadSummary() {
  try {
    summary.value = await enterpriseAPI.getWorkbenchSummary(params(), { suppressUnavailableRedirect: true })
    auth.syncBillingMode(summary.value?.billing_mode)
    sourceStates.summary = 'ready'
  } catch {
    sourceStates.summary = 'unavailable'
    throw new Error('summary')
  }
}

async function loadDirectories() {
  try {
    [departments.value, employees.value] = await Promise.all([
      enterpriseAPI.listDepartments({ suppressUnavailableRedirect: true }),
      enterpriseAPI.listEmployees({ suppressUnavailableRedirect: true })
    ])
    sourceStates.directories = 'ready'
  } catch {
    sourceStates.directories = 'unavailable'
    throw new Error('directories')
  }
}

async function loadRecentActivity() {
  activityState.value = 'loading'
  try {
    const result = await enterpriseAPI.listWorkbenchAuditEvents(
      { page: 1, page_size: 5 },
      { suppressUnavailableRedirect: true }
    )
    recentAuditEvents.value = result.items
    activityState.value = 'ready'
  } catch {
    recentAuditEvents.value = []
    activityState.value = 'unavailable'
  }
}

async function load() {
  loading.value = true
  resetData()
  const results = await Promise.allSettled([loadSummary(), loadDirectories()])
  if (results.some((result) => result.status === 'rejected')) {
    appStore.showError(t('enterprise.workbench.partialToast'))
  }
  loading.value = false
}

onMounted(() => {
  load()
  loadRecentActivity()
  countdownTimer = window.setInterval(() => { now.value = new Date() }, 60 * 1000)
})

onUnmounted(() => {
  if (countdownTimer !== undefined) window.clearInterval(countdownTimer)
})
</script>
