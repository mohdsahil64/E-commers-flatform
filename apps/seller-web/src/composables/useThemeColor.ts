import { onMounted, onUnmounted, watch, type Ref } from 'vue'

export function setThemeColor(color: string) {
  let meta = document.querySelector('meta[name="theme-color"]') as HTMLMetaElement | null
  if (!meta) {
    meta = document.createElement('meta')
    meta.name = 'theme-color'
    document.head.appendChild(meta)
  }
  meta.content = color
  document.documentElement.style.backgroundColor = color
  document.body.style.backgroundColor = color
}

export function useThemeColor(color: string | Ref<string>) {
  const apply = () => setThemeColor(typeof color === 'string' ? color : color.value)
  onMounted(apply)
  if (typeof color !== 'string') {
    watch(color, apply)
  }
  onUnmounted(() => {
    setThemeColor('#fafafa') // seller desk default (stone-50)
  })
}
