<script setup lang="ts">
import logoUrl from '@/assets/zolido-logo.png'
import { BRAND } from '@zolido/shared'

const props = withDefaults(defineProps<{
  height?: number
  /** Square Z mark (favicon), used in the collapsed rail. */
  mark?: boolean
}>(), {
  height: 48,
  mark: false,
})

const markUrl = `${import.meta.env.BASE_URL}favicon-96x96.png`
</script>

<template>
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
</template>
