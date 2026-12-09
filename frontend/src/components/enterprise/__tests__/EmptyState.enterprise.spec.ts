import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import EmptyState from '@/components/common/EmptyState.vue'
import { useEnterpriseBrandStore } from '@/stores/enterpriseBrand'

vi.mock('@/i18n', () => ({}))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

const originalLocation = window.location

describe('EmptyState & EnterpriseSessionStatesView 品牌插画归一', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
  })

  it('企业门户下 EmptyState 使用企业配置插画或企业 Logo，主站保持通用图标', async () => {
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { ...originalLocation, host: 'reseller.example.com', pathname: '/enterprise/admin/employees' },
    })
    const brandStore = useEnterpriseBrandStore()
    brandStore.setBrand({
      enterprise_name: '代理商',
      title: '工作台',
      body: '简介',
      slogan: '标语',
      logo_url: '/api/v1/enterprise/brand/assets/logo?v=123',
      empty_illustration_url: '',
      background_url: '/logo.svg',
      background_content_type: '',
      background_sha256: '',
      background_size_bytes: 0,
    })

    const enterpriseWrapper = mount(EmptyState, { props: { title: '暂无数据' } })
    expect(enterpriseWrapper.get('[data-testid="enterprise-empty-illustration"]').attributes('src')).toBe(
      '/api/v1/enterprise/brand/assets/logo?v=123',
    )
    enterpriseWrapper.unmount()

    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { ...originalLocation, host: 'main.example.com', pathname: '/admin/users' },
    })
    const mainWrapper = mount(EmptyState, { props: { title: '暂无数据' } })
    expect(mainWrapper.find('[data-testid="enterprise-empty-illustration"]').exists()).toBe(false)
    mainWrapper.unmount()
  })

  it('EnterpriseSessionStatesView source-unavailable 使用企业插画/Logo，不硬编码派诺云图片', async () => {
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { ...originalLocation, host: 'reseller.example.com', pathname: '/enterprise/session-states' },
    })
    const brandStore = useEnterpriseBrandStore()
    brandStore.setBrand({
      enterprise_name: '代理商',
      title: '工作台',
      body: '简介',
      slogan: '标语',
      logo_url: '/api/v1/enterprise/brand/assets/logo?v=999',
      empty_illustration_url: '/api/v1/enterprise/brand/assets/empty_illustration?v=888',
      background_url: '/logo.svg',
      background_content_type: '',
      background_sha256: '',
      background_size_bytes: 0,
    })

    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        {
          path: '/enterprise/session-states',
          component: () => import('@/views/enterprise/EnterpriseSessionStatesView.vue'),
        },
      ],
    })
    await router.push('/enterprise/session-states?state=source-unavailable')
    await router.isReady()

    const { default: EnterpriseSessionStatesView } = await import('@/views/enterprise/EnterpriseSessionStatesView.vue')
    const wrapper = mount(EnterpriseSessionStatesView, {
      global: {
        plugins: [router],
        stubs: { EnterpriseAuthShell: { template: '<div><slot /></div>' } },
      },
    })
    await flushPromises()

    expect(wrapper.get('[data-testid="session-state-illustration"]').attributes('src')).toBe(
      '/api/v1/enterprise/brand/assets/empty_illustration?v=888',
    )
    wrapper.unmount()
  })
})
