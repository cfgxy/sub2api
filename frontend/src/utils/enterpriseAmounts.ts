/** Format enterprise money for display only; leave source values unchanged. */
export function formatEnterpriseAmountOrDash(value: string | number | null | undefined): string {
  if (value == null || (typeof value === 'number' && !Number.isFinite(value))) return '—'
  const text = typeof value === 'number' ? value.toLocaleString('en-US', { useGrouping: false, maximumSignificantDigits: 21 }) : value.trim()
  const match = /^([+-]?)(\d+)(?:\.(\d+))?$/.exec(text)
  if (!match) return '—'
  const fraction = (match[3] ?? '').padEnd(3, '0')
  const cents = BigInt(match[2]) * 100n + BigInt(fraction.slice(0, 2)) + (fraction[2] >= '5' ? 1n : 0n)
  const whole = (cents / 100n).toLocaleString('en-US')
  return `${match[1] === '-' && cents > 0n ? '-' : ''}${whole}.${(cents % 100n).toString().padStart(2, '0')}`
}

export function formatEnterpriseCurrencyOrDash(value: string | number | null | undefined): string {
  const amount = formatEnterpriseAmountOrDash(value)
  return amount === '—' ? amount : `$${amount}`
}

export const formatEnterpriseAmount = formatEnterpriseAmountOrDash
export const formatEnterpriseCurrency = formatEnterpriseCurrencyOrDash
