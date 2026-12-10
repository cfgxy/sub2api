import { describe, expect, it, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'

import EnterpriseLayout from '../EnterpriseLayout.vue'
import { useAppStore } from '@/stores/app'
import { useEnterpriseAuthStore } from '@/stores/enterpriseAuth'
import { useEnterpriseBrandStore } from '@/stores/enterpriseBrand'
import { enterpriseTestLocale } from '@/views/admin/__tests__/enterpriseTestI18n'
import type { EnterprisePrincipal } from '@/types/enterprise'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: (await import('@/views/admin/__tests__/enterpriseTestI18n')).useEnterpriseTestI18n,
}))

const getBrand = vi.hoisted(() => vi.fn())
vi.mock('@/api/enterprise', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/enterprise')>()
  return {
    ...actual,
    enterpriseAPI: { ...actual.enterpriseAPI, getBrand },
  }
})

const CJK = /[\u3400-\u9fff\uff00-\uffef]/
const Empty = { template: '<div />' }

const NAV_PATHS = [
  '/enterprise/admin/workbench',
  '/enterprise/admin/usage',
  '/enterprise/admin/audit',
  '/enterprise/admin/allocation',
  '/enterprise/admin/allocation-settings',
  '/enterprise/admin/employees',
  '/enterprise/admin/keys',
  '/enterprise/admin/departments',
  '/enterprise/admin/brand',
  '/enterprise/admin/sessions',
  '/enterprise/home',
  '/enterprise/usage',
  '/enterprise/keys',
  '/enterprise/settings',
]

function buildRouter(): Router {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      ...NAV_PATHS.map((path) => ({ path, component: Empty, meta: { title: '页面', titleKey: 'enterprise.shell.routeTitle.home' } })),
      { path: '/enterprise/login', component: Empty },
    ],
  })
}

function mountShell(role: EnterprisePrincipal['role']) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const auth = useEnterpriseAuthStore()
  auth.principal = { id: 1, email: 'owner@example.com', name: '示例用户', role } as EnterprisePrincipal
  const app = useAppStore()
  const router = buildRouter()
  const wrapper = mount(EnterpriseLayout, { global: { plugins: [pinia, router] } })
  return { wrapper, app, auth, router }
}

async function mountShellOnHome(role: EnterprisePrincipal['role']) {
  const shell = mountShell(role)
  await shell.router.push('/enterprise/home')
  await shell.router.isReady()
  return shell
}

beforeEach(() => {
  getBrand.mockReset()
  getBrand.mockResolvedValue({
    enterprise_name: '',
    title: '',
    body: '',
    slogan: '',
    background_url: '/logo.svg',
    background_content_type: '',
    background_sha256: '',
    background_size_bytes: 0,
  })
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

describe('EnterpriseLayout（L1 外壳重制）', () => {
  it('派诺云品牌配置展开态只渲染一套字标，折叠后只保留紧凑图标', async () => {
    const { wrapper, app } = mountShell('enterprise_admin')
    const brandStore = useEnterpriseBrandStore()
    brandStore.setBrand({
      enterprise_name: '派诺云',
      title: '企业工作台',
      body: '简介',
      slogan: '标语',
      logo_url: '/brand/painuoyun-logo-light.svg',
      logo_dark_url: '/brand/painuoyun-logo-dark.svg',
      compact_icon_url: '/brand/painuoyun-icon.svg',
      background_url: '/logo.svg',
      background_content_type: '',
      background_sha256: '',
      background_size_bytes: 0,
    })
    await wrapper.vm.$nextTick()

    expect(wrapper.findAll('[data-testid="sidebar-brand-wordmark"]')).toHaveLength(2)
    expect(wrapper.find('[data-testid="sidebar-brand-icon"]').exists()).toBe(false)

    app.sidebarCollapsed = true
    await wrapper.vm.$nextTick()
    expect(wrapper.findAll('[data-testid="sidebar-brand-wordmark"]')).toHaveLength(0)
    expect(wrapper.find('[data-testid="sidebar-brand-icon"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="sidebar-brand-icon"] img').attributes('src')).toBe('/brand/painuoyun-icon.svg')
    wrapper.unmount()
  })

  it('代理商自定义品牌在管理员/员工侧栏、展开/收起及深浅色下显示自定义 Logo 与名称', async () => {
    const { wrapper, app } = mountShell('employee')
    const brandStore = useEnterpriseBrandStore()
    brandStore.setBrand({
      enterprise_name: 'Token1024',
      title: '代理商门户',
      body: '简介',
      slogan: '标语',
      logo_url: '/api/v1/enterprise/brand/assets/logo?v=111',
      logo_dark_url: '/api/v1/enterprise/brand/assets/logo_dark?v=222',
      compact_icon_url: '/api/v1/enterprise/brand/assets/compact_icon?v=333',
      background_url: '/logo.svg',
      background_content_type: '',
      background_sha256: '',
      background_size_bytes: 0,
    })
    await wrapper.vm.$nextTick()

    expect(wrapper.text()).toContain('Token1024')
    expect(wrapper.find('[data-testid="sidebar-brand-icon"] img.dark\\:hidden').attributes('src')).toBe('/api/v1/enterprise/brand/assets/logo?v=111')
    expect(wrapper.find('[data-testid="sidebar-brand-icon"] img.dark\\:block').attributes('src')).toBe('/api/v1/enterprise/brand/assets/logo_dark?v=222')

    app.sidebarCollapsed = true
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="sidebar-brand-icon"] img.dark\\:hidden').attributes('src')).toBe('/api/v1/enterprise/brand/assets/compact_icon?v=333')
    wrapper.unmount()
  })

  it('只上传深色 Logo 时，亮色和侧栏收起也不使用派诺云素材', async () => {
    const { wrapper, app } = mountShell('enterprise_admin')
    const logo = '/api/v1/enterprise/brand/assets/logo_dark?v=custom'
    useEnterpriseBrandStore().setBrand({
      enterprise_name: '代理商', title: '', body: '', slogan: '',
      logo_url: '/brand/painuoyun-logo-light.svg',
      logo_dark_url: logo,
      compact_icon_url: '/brand/painuoyun-icon.svg',
      background_url: '/logo.svg', background_content_type: '', background_sha256: '', background_size_bytes: 0,
    })
    await wrapper.vm.$nextTick()
    const iconSources = () => wrapper.findAll('[data-testid="sidebar-brand-icon"] img').map(img => img.attributes('src'))
    expect(iconSources()).toEqual([logo, logo])
    app.sidebarCollapsed = true
    await wrapper.vm.$nextTick()
    expect(iconSources()).toEqual([logo, logo])
    wrapper.unmount()
  })

  it('非企业路径保持既有 Sub2API 侧栏品牌', () => {
    const { wrapper } = mountShell('enterprise_admin')
    expect(wrapper.text()).toContain('Sub2API')
    expect(wrapper.find('[data-testid="sidebar-brand-wordmark"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('管理员侧边栏将部门、品牌和系统设置收进我的会话后的可展开系统设置菜单', async () => {
    const admin = mountShell('enterprise_admin')
    expect(admin.wrapper.findAll('nav a')).toHaveLength(7)
    const toggle = admin.wrapper.get('[data-testid="system-settings-menu-toggle"]')
    expect(toggle.text()).toContain('系统设置')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(admin.wrapper.find('[data-testid="system-settings-submenu"]').exists()).toBe(false)

    await toggle.trigger('click')
    const links = admin.wrapper.findAll('nav a')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(links).toHaveLength(10)
    expect(links.map((link) => link.attributes('href'))).toEqual([
      '/enterprise/admin/workbench',
      '/enterprise/admin/usage',
      '/enterprise/admin/audit',
      '/enterprise/admin/allocation',
      '/enterprise/admin/employees',
      '/enterprise/admin/keys',
      '/enterprise/admin/sessions',
      '/enterprise/admin/departments',
      '/enterprise/admin/brand',
      '/enterprise/admin/allocation-settings',
    ])
    admin.wrapper.unmount()

    const employee = mountShell('employee')
    expect(employee.wrapper.findAll('nav a')).toHaveLength(5)
    expect(employee.wrapper.find('[data-testid="system-settings-menu-toggle"]').exists()).toBe(false)
    employee.wrapper.unmount()
  })

  it('点击折叠按钮通过 appStore 切换宽度（72px ↔ 256px）', async () => {
    const { wrapper, app } = mountShell('enterprise_admin')
    const aside = wrapper.find('aside')
    expect(aside.classes()).toContain('w-64')

    await wrapper.find('[data-testid="sidebar-collapse"]').trigger('click')
    expect(app.sidebarCollapsed).toBe(true)
    expect(aside.classes()).toContain('w-[72px]')
    expect(wrapper.find('[data-testid="main-area"]').classes()).toContain('lg:ml-[72px]')

    await wrapper.find('[data-testid="sidebar-collapse"]').trigger('click')
    expect(app.sidebarCollapsed).toBe(false)
    expect(aside.classes()).toContain('w-64')
  })

  it('移动端遮罩点击后关闭抽屉', async () => {
    const { wrapper, app } = mountShell('employee')
    app.mobileOpen = true
    await wrapper.vm.$nextTick()

    const overlay = wrapper.find('[data-testid="mobile-overlay"]')
    expect(overlay.exists()).toBe(true)
    await overlay.trigger('click')
    expect(app.mobileOpen).toBe(false)
  })

  it('顶栏移动端菜单按钮切换抽屉，桌面端隐藏', async () => {
    const { wrapper, app } = mountShell('employee')
    const menuBtn = wrapper.find('[data-testid="mobile-menu-toggle"]')
    expect(menuBtn.classes()).toContain('lg:hidden')

    await menuBtn.trigger('click')
    expect(app.mobileOpen).toBe(true)
  })

  it('退出登录调用 auth.logout 并跳转 /enterprise/login', async () => {
    const { wrapper, auth, router } = mountShell('enterprise_admin')
    const logoutSpy = vi.spyOn(auth, 'logout').mockResolvedValue()

    await wrapper.find('[data-testid="user-dropdown-toggle"]').trigger('click')
    await wrapper.find('[data-testid="logout"]').trigger('click')
    await vi.waitFor(() => {
      expect(router.currentRoute.value.path).toBe('/enterprise/login')
    })
    expect(logoutSpy).toHaveBeenCalledTimes(1)
  })

  it('侧边栏底部提供主题切换（亮暗双态）', async () => {
    const { wrapper } = mountShell('employee')
    expect(document.documentElement.classList.contains('dark')).toBe(false)

    await wrapper.find('[data-testid="theme-toggle"]').trigger('click')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(localStorage.getItem('theme')).toBe('dark')
  })

  it('zh 下外壳文案来自词条（企业控制台/个人功能/暗色模式/收起侧边栏）', async () => {
    const { wrapper } = await mountShellOnHome('employee')
    const text = wrapper.text()
    expect(text).toContain('企业控制台')
    expect(text).toContain('个人功能')
    expect(text).toContain('暗色模式')
    expect(text).toContain('收起侧边栏')
    expect(wrapper.find('[aria-label="用户菜单"]').exists()).toBe(true)
    expect(wrapper.find('[aria-label="切换菜单"]').exists()).toBe(true)
    expect(wrapper.get('h1').text()).toBe('个人概览')
  })

  describe.each([['enterprise_admin', 'Enterprise management', 'Enterprise admin'], ['employee', 'Personal', 'Enterprise employee']] as const)(
    'en 语言下（%s）外壳不出现任何中文',
    (role, section, roleLabel) => {
      it('文本、aria-label、title 全部为英文词条', async () => {
        enterpriseTestLocale.value = 'en'
        const { wrapper, app } = await mountShellOnHome(role)
        await wrapper.find('[data-testid="user-dropdown-toggle"]').trigger('click')
        app.sidebarCollapsed = true
        await wrapper.vm.$nextTick()

        const html = wrapper.html().replace(/<!--[\s\S]*?-->/g, '')
        expect(html).not.toMatch(CJK)
        expect(wrapper.text()).toContain('Enterprise console')
        expect(wrapper.text()).toContain(section)
        expect(wrapper.text()).toContain(roleLabel)
        expect(wrapper.text()).toContain('Sign out')
        expect(wrapper.text()).toContain('Light mode'.replace('Light', 'Dark'))
        expect(wrapper.find('[aria-label="User menu"]').exists()).toBe(true)
        expect(wrapper.find('[aria-label="Toggle menu"]').exists()).toBe(true)
        expect(wrapper.find('[data-testid="theme-toggle"]').attributes('title')).toBe('Switch to dark mode')
        expect(wrapper.find('[data-testid="sidebar-collapse"]').attributes('title')).toBe('Expand sidebar')
        expect(wrapper.get('h1').text()).toBe('Personal overview')
        wrapper.unmount()
      })
    },
  )
})
