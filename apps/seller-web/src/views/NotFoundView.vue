<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { LayoutDashboard, ArrowLeft, FileQuestion } from 'lucide-vue-next'
import BrandLogo from '@/components/BrandLogo.vue'
import { useThemeColor } from '@/composables/useThemeColor'

useThemeColor('#fafafa')
</script>

<template>
  <div class="flex min-h-[100dvh] flex-col bg-stone-50 px-6 pb-[env(safe-area-inset-bottom)] pt-[env(safe-area-inset-top)]">
    <div class="mx-auto flex w-full max-w-md flex-1 flex-col items-center justify-center text-center">
      <BrandLogo :height="32" />

      <div class="mt-10 flex h-20 w-20 items-center justify-center rounded-full bg-white shadow-sm ring-1 ring-stone-200">
        <FileQuestion :size="32" class="text-stone-400" stroke-width="1.5" />
      </div>

      <p class="mt-6 text-6xl font-semibold tracking-tight text-stone-200 sm:text-7xl">404</p>
      <h1 class="mt-3 text-xl font-semibold text-ink sm:text-2xl">Page not found</h1>
      <p class="mt-2 max-w-sm text-sm leading-relaxed text-stone-500">
        This seller desk link doesn’t exist. Go back to your dashboard to keep managing orders and products.
      </p>

      <div class="mt-8 flex w-full flex-col gap-2.5 sm:flex-row sm:justify-center">
        <RouterLink to="/" class="btn-primary inline-flex justify-center gap-2">
          <LayoutDashboard :size="16" /> Dashboard
        </RouterLink>
        <button
          type="button"
          class="btn-ghost inline-flex justify-center gap-2"
          @click="$router.back()"
        >
          <ArrowLeft :size="16" /> Go back
        </button>
      </div>
    </div>
  </div>
</template>
