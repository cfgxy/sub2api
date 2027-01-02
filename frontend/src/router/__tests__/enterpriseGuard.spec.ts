import { describe, expect, it } from 'vitest'
import { resolveEnterpriseNavigation } from '@/router/enterpriseGuard'

describe('enterprise route guard', () => {
  it('forces employees with an initial password onto the change page', () => {
    expect(resolveEnterpriseNavigation(
      { requiresEnterpriseAuth: true, enterpriseRole: 'employee' },
      '/enterprise/sessions',
      { authenticated: true, role: 'enterprise_employee', forcePasswordChange: true },
    )).toBe('/enterprise/change-password')
  })

  it('keeps enterprise employees out of admin routes', () => {
    expect(resolveEnterpriseNavigation(
      { requiresEnterpriseAuth: true, enterpriseRole: 'admin' },
      '/enterprise/admin/employees',
      { authenticated: true, role: 'enterprise_employee', forcePasswordChange: false },
    )).toBe('/enterprise/sessions')
  })

  it('redirects balance-mode admins away from subscription-only allocation pages', () => {
    expect(resolveEnterpriseNavigation(
      { requiresEnterpriseAuth: true, enterpriseRole: 'admin' },
      '/enterprise/admin/allocation',
      { authenticated: true, role: 'enterprise_admin', forcePasswordChange: false, billingMode: 'balance' },
    )).toBe('/enterprise/admin/workbench')
    expect(resolveEnterpriseNavigation(
      { requiresEnterpriseAuth: true, enterpriseRole: 'admin' },
      '/enterprise/admin/allocation-settings',
      { authenticated: true, role: 'enterprise_admin', forcePasswordChange: false, billingMode: 'balance' },
    )).toBe('/enterprise/admin/workbench')
    expect(resolveEnterpriseNavigation(
      { requiresEnterpriseAuth: true, enterpriseRole: 'admin' },
      '/enterprise/admin/allocation',
      { authenticated: true, role: 'enterprise_admin', forcePasswordChange: false, billingMode: 'subscription' },
    )).toBeNull()
  })
})
