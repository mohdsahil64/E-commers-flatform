<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { BRAND } from '@zolido/shared'
// Canonical brand mark: apps/zolido-logo.png (copied into src/assets).
import logoUrl from '@/assets/zolido-logo.png'

// Full logo already includes the Z crest + "ZOLIDO" wordmark + crown.
// Keep `wordmark` off by default so text is not duplicated.
withDefaults(defineProps<{ size?: 'sm' | 'md' | 'lg'; to?: string | null; wordmark?: boolean }>(), {
  size: 'md',
  to: '/',
  wordmark: false,
})

const crest: Record<string, string> = {
  sm: 'h-9',
  md: 'h-11',
  lg: 'h-16',
}
const word: Record<string, string> = {
  sm: 'text-xl',
  md: 'text-2xl',
  lg: 'text-4xl',
}
</script>

<template>
  <component
    :is="to ? RouterLink : 'div'"
    :to="to || undefined"
    class="inline-flex items-center gap-2 transition-opacity hover:opacity-85"
    :aria-label="BRAND"
  >
    <img
      :src="logoUrl"
      :alt="BRAND"
      :class="crest[size]"
      class="w-auto max-w-[9rem] object-contain object-left sm:max-w-none"
      draggable="false"
    />
    <span
      v-if="wordmark"
      class="brand-wordmark font-semibold leading-none tracking-[0.14em]"
      :class="word[size]"
    >{{ BRAND }}</span>
  </component>
</template>

<style scoped>
.brand-wordmark {
  font-family: 'Cormorant Garamond', Georgia, 'Times New Roman', serif;
  font-feature-settings: 'liga' 1, 'kern' 1;
  background: linear-gradient(180deg, #e6c661 0%, #c9a227 45%, #a67c1a 100%);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  color: #c9a227;
}
</style>
