import { beforeEach, describe, expect, it } from 'vitest'
import { updateFavicon } from '@/utils/branding'

describe('updateFavicon', () => {
  beforeEach(() => {
    document.head.innerHTML = '<link rel="icon" href="/logo.svg">'
  })

  it('replaces the default favicon with the configured logo', () => {
    updateFavicon('https://example.com/custom-logo.png')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.href).toBe('https://example.com/custom-logo.png')
  })

  it('ignores unsafe logo URLs', () => {
    updateFavicon('javascript:alert(1)')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.getAttribute('href')).toBe('/logo.svg')
  })

  it('clears stale multi-size icons when switching tenants or resetting', () => {
    document.head.innerHTML =
      '<link rel="icon" href="/brand/painuoyun-icon.svg">' +
      '<link rel="icon" href="/brand/favicon-32.png" sizes="32x32">' +
      '<link rel="apple-touch-icon" href="/brand/favicon-180.png">' +
      '<link rel="manifest" href="/brand/painuoyun.webmanifest">'

    updateFavicon('/api/v1/enterprise/brand/assets/compact_icon?v=abc123')

    const icons = document.querySelectorAll<HTMLLinkElement>('link[rel="icon"]')
    expect(icons).toHaveLength(1)
    expect(icons[0].getAttribute('href')).toBe('/api/v1/enterprise/brand/assets/compact_icon?v=abc123')
    expect(icons[0].type).toBe('image/png')
    expect(document.querySelector('link[rel="apple-touch-icon"]')).toBeNull()
    expect(document.querySelector('link[rel="manifest"]')).toBeNull()

    updateFavicon('')
    expect(document.querySelector<HTMLLinkElement>('link[rel="icon"]')?.getAttribute('href')).toBe('/logo.svg')
  })
})
