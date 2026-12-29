import { sanitizeUrl } from '@/utils/url'

function inferIconMimeType(url: string): string {
  const path = url.split('?')[0].toLowerCase()
  if (path.endsWith('.svg')) return 'image/svg+xml'
  if (path.endsWith('.png')) return 'image/png'
  if (path.endsWith('.webp')) return 'image/webp'
  if (path.endsWith('.jpg') || path.endsWith('.jpeg')) return 'image/jpeg'
  if (path.startsWith('/api/v1/enterprise/brand/')) return 'image/png'
  return 'image/x-icon'
}

export function updateFavicon(logoUrl: string): void {
  const trimmed = (logoUrl || '').trim()
  if (!trimmed) {
    // Clear any tenant-specific icon links when switching back to neutral/unbound state.
    document.querySelectorAll('link[rel="apple-touch-icon"], link[rel="manifest"]').forEach((node) => node.remove())
    const icons = document.querySelectorAll<HTMLLinkElement>('link[rel="icon"]')
    icons.forEach((node, idx) => {
      if (idx === 0) {
        node.type = 'image/svg+xml'
        node.href = '/logo.svg'
      } else {
        node.remove()
      }
    })
    return
  }

  const sanitizedLogoUrl = sanitizeUrl(trimmed, {
    allowRelative: true,
    allowDataUrl: true,
  })
  if (!sanitizedLogoUrl) {
    return
  }

  // Remove stale multi-size icons/manifests from previous tenant visits.
  document.querySelectorAll('link[rel="apple-touch-icon"], link[rel="manifest"]').forEach((node) => node.remove())
  const existingIcons = Array.from(document.querySelectorAll<HTMLLinkElement>('link[rel="icon"]'))
  let link = existingIcons[0]
  existingIcons.slice(1).forEach((extra) => extra.remove())
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    document.head.appendChild(link)
  }

  link.type = inferIconMimeType(sanitizedLogoUrl)
  link.href = sanitizedLogoUrl
}
