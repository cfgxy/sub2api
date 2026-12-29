import { describe, expect, it } from 'vitest'
import {
  DEFAULT_ENTERPRISE_PORTAL_NAME,
  isEnterprisePortalRoute,
  isPainuoyunEnterprisePortal,
} from '../enterpriseBranding'

describe('企业门户路径识别', () => {
  it.each([
    ['/enterprise/login', true],
    ['/enterprise', true],
    ['/enterprise/', true],
    ['/enterprise/admin/workbench', true],
    ['/admin/enterprises', false],
    ['/dashboard', false],
    ['/enterprise-login', false],
  ])('仅识别 %s', (pathname, expected) => {
    expect(isEnterprisePortalRoute(pathname)).toBe(expected)
    expect(isPainuoyunEnterprisePortal(pathname)).toBe(expected)
  })

  it('提供中性的未加载默认门户名（不含硬编码品牌）', () => {
    expect(DEFAULT_ENTERPRISE_PORTAL_NAME).toBe('企业工作台')
  })
})
