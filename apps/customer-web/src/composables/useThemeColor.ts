import { onMounted, onUnmounted, watch, type Ref } from 'vue'

/**
 * Keeps the iOS / Android status-bar (notch) tint in sync with the page
 * background so the top chrome feels edge-to-edge with the screen color.
 */
export function setThemeColor(color: string) {
  let meta = document.querySelector('meta[name="theme-color"]') as HTMLMetaElement | null
  if (!meta) {
    meta = document.createElement('meta')
    meta.name = 'theme-color'
    document.head.appendChild(meta)
  }
  meta.content = color
  // Paint the document behind the status bar the same colour.
  document.documentElement.style.backgroundColor = color
  document.body.style.backgroundColor = color
}

/** Reactive helper — pass a string or a ref of the colour. */
export function useThemeColor(color: string | Ref<string>) {
  const apply = () => setThemeColor(typeof color === 'string' ? color : color.value)
  onMounted(apply)
  if (typeof color !== 'string') {
    watch(color, apply)
  }
  onUnmounted(() => {
    // Restore storefront default (white) when the special screen unmounts.
    setThemeColor('#ffffff')
  })
}
