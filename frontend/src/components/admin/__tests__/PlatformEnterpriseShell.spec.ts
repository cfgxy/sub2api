import { describe, expect, it, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'

import PlatformEnterpriseShell from '../PlatformEnterpriseShell.vue'
import { useAppStore } from '@/stores/app'
import { enterpriseTestLocale } from '@/views/admin/__tests__/enterpriseTestI18n'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: (await import('@/views/admin/__tests__/enterpriseTestI18n')).useEnterpriseTestI18n,
}))

const Empty = { template: '<div />' }

function mountShell() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const app = useAppStore()
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/admin/dashboard', component: Empty, meta: { title: '管理控制台' } },
      { path: '/admin/enterprises', component: Empty, meta: { title: '企业管理' } },
      { path: '/admin/audit-logs', component: Empty },
    ],
  })
  const wrapper = mount(PlatformEnterpriseShell, { global: { plugins: [pinia, router] } })
  return { wrapper, app }
}

beforeEach(() => {
  enterpriseTestLocale.value = 'zh'
  localStorage.clear()
  document.documentElement.classList.remove('dark')
  // setup.ts 的 matchMedia polyfill 对一切查询返回 matches: true；
  // 这里覆盖为「桌面视口 true、prefers-color-scheme: dark false」，
  // 使主题初始化与亮色默认行为可断言。
  window.matchMedia = ((query: string) => ({
    matches: !query.includes('prefers-color-scheme'),
    media: query,
    onchange: null,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    dispatchEvent: vi.fn(),
  })) as unknown as typeof window.matchMedia
})

describe('PlatformEnterpriseShell（L1 外壳重制）', () => {
  it('语言切换后侧栏、页面标题与健康提示保持同一语言', async () => {
    const { wrapper } = mountShell()
    enterpriseTestLocale.value = 'en'
    await wrapper.vm.$nextTick()

    expect(wrapper.find('nav').text()).toContain('Enterprises')
    expect(wrapper.find('nav').text()).toContain('Platform audit')
    expect(wrapper.find('header').text()).toContain('Platform administration / Enterprises')
    expect(wrapper.find('header').text()).toContain('Platform service is healthy')
    expect(wrapper.text()).not.toContain('平台管理')
  })
  it('侧边栏渲染仪表盘、企业管理、品牌预置管理与平台审计导航', () => {
    const { wrapper } = mountShell()
    const links = wrapper.findAll('nav a')
    expect(links).toHaveLength(4)
    expect(links[0].attributes('href')).toBe('/admin/dashboard')
    expect(links[0].text()).toContain('管理控制台')
    expect(links[1].text()).toContain('企业管理')
    expect(links[2].attributes('href')).toBe('/admin/enterprises/brand-presets')
    expect(links[2].text()).toContain('品牌预置管理')
    expect(links[3].text()).toContain('平台审计')
  })

  it('点击折叠按钮通过 appStore 切换宽度（72px ↔ 256px）', async () => {
    const { wrapper, app } = mountShell()
    const aside = wrapper.find('aside')
    expect(aside.classes()).toContain('w-64')

    await wrapper.find('[data-testid="sidebar-collapse"]').trigger('click')
    expect(app.sidebarCollapsed).toBe(true)
    expect(aside.classes()).toContain('w-[72px]')
    expect(wrapper.find('[data-testid="main-area"]').classes()).toContain('lg:ml-[72px]')
  })

  it('移动端遮罩点击后关闭抽屉', async () => {
    const { wrapper, app } = mountShell()
    app.mobileOpen = true
    await wrapper.vm.$nextTick()

    const overlay = wrapper.find('[data-testid="mobile-overlay"]')
    expect(overlay.exists()).toBe(true)
    await overlay.trigger('click')
    expect(app.mobileOpen).toBe(false)
  })

  it('侧边栏底部提供主题切换（亮暗双态）', async () => {
    const { wrapper } = mountShell()
    await wrapper.find('[data-testid="theme-toggle"]').trigger('click')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })
})
