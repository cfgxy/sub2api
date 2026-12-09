export const DEFAULT_ENTERPRISE_PORTAL_NAME = '企业工作台'

export function isEnterprisePortalRoute(pathname: string): boolean {
  return pathname === '/enterprise' || pathname.startsWith('/enterprise/')
}

export function isPainuoyunEnterprisePortal(pathname: string): boolean {
  return isEnterprisePortalRoute(pathname)
}
