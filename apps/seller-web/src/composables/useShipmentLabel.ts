import { ref } from 'vue'
import { seller, api } from '@/api'
import { extractApiError } from '@zolido/shared'

const isMobile = () =>
  /Android|iPhone|iPad|iPod/i.test(navigator.userAgent) ||
  (navigator.maxTouchPoints > 1 && /Mac/i.test(navigator.platform))

/** Print the PDF through a hidden same-origin frame; falls back to a new tab. */
function printPdf(url: string) {
  const frame = document.createElement('iframe')
  frame.setAttribute('aria-hidden', 'true')
  frame.style.cssText = 'position:fixed;right:0;bottom:0;width:1px;height:1px;border:0;opacity:0;pointer-events:none'
  frame.src = url
  frame.onload = () => {
    try {
      frame.contentWindow?.focus()
      frame.contentWindow?.print()
    } catch {
      window.open(url, '_blank')
    }
  }
  document.body.appendChild(frame)
  // Keep the frame alive long enough for the print dialog, then clean up.
  setTimeout(() => { frame.remove(); URL.revokeObjectURL(url) }, 5 * 60 * 1000)
}

/**
 * Prints the Shiprocket shipping label from any page. On desktop the browser's
 * print dialog opens straight away. On phones/tablets (which can't print from
 * script) the label opens in a new tab with the share/print option.
 */
export function useShipmentLabel() {
  const labelBusyId = ref('')
  const labelError = ref('')

  async function openLabel(shipmentId: string) {
    if (!shipmentId || labelBusyId.value) return
    labelBusyId.value = shipmentId
    labelError.value = ''
    const mobile = isMobile()
    // Mobile: open the tab synchronously on click so popup blockers allow it.
    const tab = mobile ? window.open('', '_blank') : null
    try {
      const blob = await api.getBlob(seller.shipmentLabelPdfURL(shipmentId))
      const url = URL.createObjectURL(new Blob([blob], { type: 'application/pdf' }))
      if (mobile) {
        if (tab) tab.location.href = url
        else window.location.href = url
      } else {
        printPdf(url)
      }
    } catch (e) {
      tab?.close()
      labelError.value = await readError(e)
    } finally {
      labelBusyId.value = ''
    }
  }

  return { labelBusyId, labelError, openLabel }
}

// Blob responses carry the API error as a Blob; read its message when present.
async function readError(e: unknown): Promise<string> {
  const data = (e as { response?: { data?: unknown } })?.response?.data
  if (data instanceof Blob) {
    try {
      const j = JSON.parse(await data.text())
      const msg = j?.error?.message || j?.message
      if (msg) return String(msg)
    } catch { /* not JSON */ }
    return 'Label is not available yet. Please try again in a moment.'
  }
  return extractApiError(e)
}
