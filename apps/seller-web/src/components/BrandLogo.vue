<script setup lang="ts">
// Canonical brand mark: apps/zolido-logo.png (copied into src/assets).
//   <BrandLogo :height="32" />
//   <BrandLogo :height="28" theme="light" label />  logo + "Seller Desk"
import logoUrl from '@/assets/zolido-logo.png'
import { BRAND } from '@zolido/shared'

const props = withDefaults(defineProps<{
  height?: number
  label?: boolean
  theme?: 'dark' | 'light'
  /** Square Z mark (favicon), used in the collapsed rail. */
  mark?: boolean
}>(), {
  height: 36,
  label: false,
  theme: 'dark',
  mark: false,
})

const markUrl = `${import.meta.env.BASE_URL}favicon-96x96.png`
</script>

<template>
  <div class="inline-flex items-center gap-2.5 select-none">
    <img
      :src="props.mark ? markUrl : logoUrl"
      :alt="BRAND"
      :style="props.mark
        ? { height: props.height + 'px', width: props.height + 'px' }
        : { height: props.height + 'px' }"
      class="mx-auto w-auto shrink-0 object-contain"
      :class="props.mark ? '' : 'max-w-[11rem]'"
      draggable="false"
    />
    <span
      v-if="label"
      :class="['text-sm font-medium', theme === 'light' ? 'text-stone-300' : 'text-stone-500']"
    >
      Seller Desk
    </span>
  </div>
</template>
