export type StatusTone = "success" | "warning" | "danger" | "info" | "neutral"

/** Statuses with a translation under common:status, and the tone they show in. */
const STATUS_TONES = {
  active: "success",
  inactive: "neutral",
  suspended: "danger",
  pending: "warning",
  approved: "success",
  rejected: "danger",
  cancelled: "neutral",
  completed: "success",
  failed: "danger",
  probation: "info",
  resigned: "neutral",
  terminated: "neutral",
} as const satisfies Record<string, StatusTone>

export type KnownStatus = keyof typeof STATUS_TONES

export const KNOWN_STATUSES = Object.keys(STATUS_TONES) as KnownStatus[]

function isKnownStatus(value: string): value is KnownStatus {
  return Object.hasOwn(STATUS_TONES, value)
}

function humanizeStatus(status: string) {
  const words = status.trim().toLowerCase().replaceAll("_", " ")
  return words === "" ? "—" : words.charAt(0).toUpperCase() + words.slice(1)
}

/**
 * Resolves an API status for display. A status this map does not know keeps
 * its own name in a neutral tone; it must never be shown as another status.
 */
export function resolveStatusBadge(status: string | null | undefined): {
  known: KnownStatus | null
  tone: StatusTone
  fallbackLabel: string
} {
  const raw = status ?? ""
  const normalized = raw.trim().toLowerCase()
  if (isKnownStatus(normalized)) {
    return {
      known: normalized,
      tone: STATUS_TONES[normalized],
      fallbackLabel: humanizeStatus(raw),
    }
  }

  return { known: null, tone: "neutral", fallbackLabel: humanizeStatus(raw) }
}
