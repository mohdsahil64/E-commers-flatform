<script setup lang="ts">
// Canonical brand mark: apps/zolido-logo.png (copied into src/assets).
//   <BrandLogo :height="32" />
//   <BrandLogo :height="28" theme="light" label />  logo + "Seller Desk"
import logoUrl from '@/assets/zolido-logo.png'
import { BRAND } from '@zolido/shared'

withDefaults(defineProps<{
  height?: number
  label?: boolean
  theme?: 'dark' | 'light'
}>(), {
  height: 36,
  label: false,
  theme: 'dark',
})
</script>

<template>
  <div class="inline-flex items-center gap-2.5 select-none">
    <img
      :src="logoUrl"
      :alt="BRAND"
      :style="{ height: height + 'px' }"
      class="w-auto max-w-[10rem] object-contain object-left"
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
