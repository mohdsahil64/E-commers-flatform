<script setup lang="ts">
import { watch } from 'vue'
import { WifiOff, RefreshCw } from 'lucide-vue-next'
import { useOnline } from '@/composables/useOnline'
import { setThemeColor } from '@/composables/useThemeColor'

const { online } = useOnline()

watch(
  online,
  (isOnline) => {
    // Match notch / status bar to the overlay (or restore storefront white).
    setThemeColor(isOnline ? '#ffffff' : '#fafafa')
  },
  { immediate: true },
)

function retry() {
  if (navigator.onLine) {
    window.location.reload()
  }
}
</script>

<template>
  <transition name="offline">
    <div
      v-if="!online"
      class="fixed inset-0 z-[100] flex flex-col bg-stone-50 px-6 pb-[env(safe-area-inset-bottom)] pt-[env(safe-area-inset-top)]"
      role="alert"
      aria-live="assertive"
    >
      <div class="mx-auto flex w-full max-w-md flex-1 flex-col items-center justify-center text-center">
        <div class="flex h-20 w-20 items-center justify-center rounded-full bg-white shadow-sm ring-1 ring-stone-200">
          <WifiOff :size="32" class="text-stone-500" stroke-width="1.5" />
        </div>

        <h1 class="mt-8 text-xl font-semibold text-ink sm:text-2xl">You’re offline</h1>
        <p class="mt-2 max-w-sm text-sm leading-relaxed text-stone-500">
          Mobile data or Wi‑Fi looks turned off. Check your connection, then try again — your cart and wishlist stay saved on this device.
        </p>

        <button
          type="button"
          class="btn-primary mt-8 inline-flex items-center justify-center gap-2"
          @click="retry"
        >
          <RefreshCw :size="16" /> Try again
        </button>

        <p class="mt-4 text-xs text-stone-400">
          This screen closes automatically when you’re back online.
        </p>
      </div>
    </div>
  </transition>
</template>

<style scoped>
.offline-enter-active,
.offline-leave-active {
  transition: opacity 220ms ease, transform 220ms ease;
}
.offline-enter-from,
.offline-leave-to {
  opacity: 0;
  transform: translateY(8px);
}
</style>
