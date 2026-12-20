// Haptic feedback helper (Android WebView vibrates when supported).
export function hapticTick(): void {
  try {
    if (typeof navigator !== "undefined" && typeof navigator.vibrate === "function") {
      navigator.vibrate(8);
    }
  } catch {
    /* vibration unavailable */
  }
}

export function hapticSuccess(): void {
  try {
    if (typeof navigator !== "undefined" && typeof navigator.vibrate === "function") {
      navigator.vibrate([12, 40, 18]);
    }
  } catch {
    /* vibration unavailable */
  }
}
