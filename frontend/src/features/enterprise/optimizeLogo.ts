import type { EnterpriseBrandSlot } from '@/types/enterprise'

const maxLogoEdge = 320
const logoSlots = new Set<EnterpriseBrandSlot>(['logo', 'logo_dark', 'compact_icon'])

async function isStaticPNG(file: File): Promise<boolean> {
  // Canvas would drop APNG animation. Walk chunk headers up to the first image data.
  const data = new DataView(await file.arrayBuffer())
  if (data.byteLength < 8 || data.getUint32(0) !== 0x89504e47 || data.getUint32(4) !== 0x0d0a1a0a) return false
  for (let i = 8; i + 12 <= data.byteLength;) {
    const next = i + 12 + data.getUint32(i)
    if (next > data.byteLength) return false
    const chunk = data.getUint32(i + 4)
    if (chunk === 0x6163544c) return false // acTL
    if (chunk === 0x49444154) return true // IDAT
    i = next
  }
  return false
}

/** Prepare display-sized logo files before computing the upload digest. */
export async function optimizeEnterpriseLogo(slot: EnterpriseBrandSlot, original: File): Promise<File> {
  if (!logoSlots.has(slot) || original.size > 5 * 1024 * 1024 || typeof createImageBitmap !== 'function' ||
    (original.type !== 'image/png' && original.type !== 'image/jpeg')) return original

  try {
    if (original.type === 'image/png' && !await isStaticPNG(original)) return original
    const bitmap = await createImageBitmap(original)
    try {
      const { width, height } = bitmap
      const edge = Math.max(width, height)
      // Keep input outside the server's existing policy on the original validation path.
      if (edge <= maxLogoEdge || edge > 8192 || width * height > 16 * 1024 * 1024) return original
      const canvas = document.createElement('canvas')
      canvas.width = Math.max(1, Math.round(width * maxLogoEdge / edge))
      canvas.height = Math.max(1, Math.round(height * maxLogoEdge / edge))
      const context = canvas.getContext('2d')
      if (!context) return original
      context.imageSmoothingQuality = 'high'
      context.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
      const output = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, original.type, 0.9))
      return output && output.type === original.type && output.size < original.size
        ? new File([output], original.name, { type: output.type, lastModified: original.lastModified })
        : original
    } finally {
      bitmap.close()
    }
  } catch {
    return original
  }
}
