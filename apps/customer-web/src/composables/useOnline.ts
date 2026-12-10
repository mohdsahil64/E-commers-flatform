import { onMounted, onUnmounted, ref } from 'vue'

/** Tracks browser online/offline (airplane mode / mobile data off). */
export function useOnline() {
  const online = ref(typeof navigator === 'undefined' ? true : navigator.onLine)

  function sync() {
    online.value = navigator.onLine
  }

  onMounted(() => {
    sync()
    window.addEventListener('online', sync)
    window.addEventListener('offline', sync)
  })

  onUnmounted(() => {
    window.removeEventListener('online', sync)
    window.removeEventListener('offline', sync)
  })

  return { online }
}
