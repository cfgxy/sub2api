import type { EnterpriseRole } from '@/types/enterprise'

export interface EnterpriseRouteAccess {
  requiresEnterpriseAuth?: boolean
  enterpriseRole?: 'admin' | 'employee'
}

export interface EnterpriseAuthSnapshot {
  authenticated: boolean
  role?: EnterpriseRole
  forcePasswordChange: boolean
  billingMode?: 'subscription' | 'balance'
}

export function enterpriseHome(role?: EnterpriseRole): string {
	return role === 'enterprise_admin' ? '/enterprise/admin/workbench' : '/enterprise/home'
}

export async function resolveEnterpriseEntry(
  path: string,
  getBrand: () => Promise<unknown>,
  auth: EnterpriseAuthSnapshot,
): Promise<string | null> {
  if (path !== '/' && path !== '/home') return null
  try {
    await getBrand()
  } catch {
    return null
  }
  if (!auth.authenticated) return '/enterprise/login'
  return auth.forcePasswordChange ? '/enterprise/change-password' : enterpriseHome(auth.role)
}

export function resolveEnterpriseNavigation(meta: EnterpriseRouteAccess, path: string, auth: EnterpriseAuthSnapshot): string | null {
  if (!meta.requiresEnterpriseAuth) {
    return path === '/enterprise/login' && auth.authenticated
      ? auth.forcePasswordChange ? '/enterprise/change-password' : enterpriseHome(auth.role)
      : null
  }
  if (!auth.authenticated) return `/enterprise/login?redirect=${encodeURIComponent(path)}`
  if (auth.forcePasswordChange && path !== '/enterprise/change-password') return '/enterprise/change-password'
  if (!auth.forcePasswordChange && path === '/enterprise/change-password') return enterpriseHome(auth.role)
  if (meta.enterpriseRole === 'admin' && auth.role !== 'enterprise_admin') return '/enterprise/sessions'
  if (auth.billingMode === 'balance' && (path === '/enterprise/admin/allocation' || path === '/enterprise/admin/allocation-settings')) {
    return '/enterprise/admin/workbench'
  }
  return null
}
