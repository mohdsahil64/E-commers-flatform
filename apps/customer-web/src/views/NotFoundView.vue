<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { Home, Search, ArrowLeft } from 'lucide-vue-next'
import BrandLogo from '@/components/BrandLogo.vue'
import { useThemeColor } from '@/composables/useThemeColor'

useThemeColor('#ffffff')
</script>

<template>
  <div class="flex min-h-[100dvh] flex-col bg-white px-6 pb-[env(safe-area-inset-bottom)] pt-[env(safe-area-inset-top)]">
    <div class="mx-auto flex w-full max-w-md flex-1 flex-col items-center justify-center text-center">
      <BrandLogo size="md" to="/" />

      <div class="mt-10 flex h-20 w-20 items-center justify-center rounded-full bg-stone-50 ring-1 ring-stone-200">
        <Search :size="32" class="text-stone-400" stroke-width="1.5" />
      </div>

      <p class="mt-6 text-6xl font-semibold tracking-tight text-stone-200 sm:text-7xl">404</p>
      <h1 class="mt-3 text-xl font-semibold text-ink sm:text-2xl">Page not found</h1>
      <p class="mt-2 max-w-sm text-sm leading-relaxed text-stone-500">
        This link doesn’t exist, or the page has moved. Check the URL, or head back to the store.
      </p>

      <div class="mt-8 flex w-full flex-col gap-2.5 sm:flex-row sm:justify-center">
        <RouterLink to="/" class="btn-primary inline-flex justify-center gap-2">
          <Home :size="16" /> Back to Home
        </RouterLink>
        <RouterLink to="/search" class="btn-ghost inline-flex justify-center gap-2">
          <Search :size="16" /> Search products
        </RouterLink>
      </div>

      <button
        type="button"
        class="mt-6 inline-flex items-center gap-1.5 text-sm text-stone-500 hover:text-ink"
        @click="$router.back()"
      >
        <ArrowLeft :size="15" /> Go back
      </button>
    </div>
  </div>
</template>
