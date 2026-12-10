/**
 * Success haptic / vibration for order confirmation.
 * Android Chrome supports navigator.vibrate; iOS Safari does not, so we
 * fall back to a very short Web Audio "tick" that still feels like feedback.
 */
export function successHaptic(): void {
  if (typeof window === 'undefined') return
  if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return

  try {
    if (typeof navigator.vibrate === 'function') {
      // short-pause-short-pause-strong — reads as a "success" double-tap
      navigator.vibrate([35, 45, 35, 45, 70])
      return
    }
  } catch {
    /* ignore */
  }

  // iOS / unsupported browsers: soft success tick
  try {
    const AC = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
    if (!AC) return
    const ctx = new AC()
    const osc = ctx.createOscillator()
    const gain = ctx.createGain()
    osc.type = 'sine'
    osc.frequency.value = 880
    osc.connect(gain)
    gain.connect(ctx.destination)
    const t = ctx.currentTime
    gain.gain.setValueAtTime(0.0001, t)
    gain.gain.exponentialRampToValueAtTime(0.07, t + 0.012)
    gain.gain.exponentialRampToValueAtTime(0.0001, t + 0.11)
    osc.start(t)
    osc.stop(t + 0.12)
    window.setTimeout(() => { void ctx.close() }, 180)
  } catch {
    /* ignore */
  }
}
