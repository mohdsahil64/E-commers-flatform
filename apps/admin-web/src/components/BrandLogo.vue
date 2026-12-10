<script setup lang="ts">
import logoUrl from '@/assets/zolido-logo.png'
import { BRAND } from '@zolido/shared'

withDefaults(defineProps<{ height?: number }>(), {
  height: 48,
})
</script>

<template>
  <img
    :src="logoUrl"
    :alt="BRAND"
    :style="{ height: height + 'px' }"
    class="mx-auto w-auto max-w-[11rem] object-contain"
    draggable="false"
  />
</template>
