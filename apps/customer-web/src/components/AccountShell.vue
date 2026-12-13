<script setup lang="ts">
import { ChevronLeft } from 'lucide-vue-next'
import { useRouter } from 'vue-router'

const props = withDefaults(defineProps<{
  title: string
  subtitle?: string
  /** Where back goes when history isn't useful. Default: profile hub. */
  backTo?: string
  /** Use browser history when available. */
  history?: boolean
}>(), {
  backTo: '/profile',
  history: true,
})

const router = useRouter()

function goBack() {
  if (props.history) {
    const back = window.history.state?.back
    if (typeof back === 'string' && back.length > 0) {
      router.back()
      return
    }
  }
  router.push(props.backTo)
}
</script>

<template>
  <div class="account-shell mx-auto max-w-2xl">
    <header class="account-shell__head mb-5">
      <div class="flex items-start gap-2">
        <button
          type="button"
          class="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-full border border-stone-200 bg-white text-stone-700 shadow-sm transition-colors hover:bg-stone-50"
          aria-label="Go back"
          @click="goBack"
        >
          <ChevronLeft :size="18" />
        </button>
        <div class="min-w-0 flex-1 pt-0.5">
          <h1 class="font-display text-2xl leading-tight text-ink sm:text-[1.65rem]">{{ title }}</h1>
          <p v-if="subtitle" class="mt-0.5 text-sm text-stone-500">{{ subtitle }}</p>
        </div>
        <div v-if="$slots.action" class="shrink-0 pt-0.5">
          <slot name="action" />
        </div>
      </div>
    </header>
    <slot />
  </div>
</template>

