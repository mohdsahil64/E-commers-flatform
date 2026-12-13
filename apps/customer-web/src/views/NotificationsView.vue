<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { Bell } from 'lucide-vue-next'
import type { AppNotification } from '@zolido/types'
import { customer } from '@/api'
import { formatDate } from '@zolido/shared'
import AccountShell from '@/components/AccountShell.vue'

const notifs  = ref<AppNotification[]>([])
const loading = ref(true)

const unread = computed(() => notifs.value.filter(n => !n.is_read).length)

onMounted(async () => {
  try {
    notifs.value = await customer.notifications()
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <AccountShell
    title="Notifications"
    :subtitle="unread ? `${unread} unread` : 'Order & account updates'"
  >
    <div v-if="loading" class="space-y-2.5">
      <div v-for="i in 5" :key="i" class="skeleton h-[4.5rem] w-full rounded-2xl" />
    </div>

    <div v-else-if="!notifs.length" class="flex flex-col items-center justify-center rounded-2xl border border-dashed border-stone-200 bg-white py-14 text-center">
      <span class="mb-3 flex h-14 w-14 items-center justify-center rounded-2xl bg-violet-50 text-violet-700">
        <Bell :size="26" />
      </span>
      <p class="text-sm font-semibold text-ink">No notifications</p>
      <p class="mt-1 max-w-xs text-xs text-stone-500">We’ll ping you about orders, returns, and account activity.</p>
    </div>

    <div v-else class="space-y-2">
      <div
        v-for="n in notifs"
        :key="n.id"
        :class="[
          'flex items-start gap-3 rounded-2xl border p-4 transition-colors',
          n.is_read ? 'border-stone-200 bg-white' : 'border-violet-100 bg-violet-50/40',
        ]"
      >
        <div
          :class="[
            'flex h-10 w-10 shrink-0 items-center justify-center rounded-xl',
            n.is_read ? 'bg-stone-100 text-stone-400' : 'bg-violet-100 text-violet-700',
          ]"
        >
          <Bell :size="16" />
        </div>
        <div class="min-w-0 flex-1">
          <div class="flex items-start justify-between gap-2">
            <p class="text-sm font-semibold text-ink">{{ n.title }}</p>
            <span v-if="!n.is_read" class="mt-1.5 h-2 w-2 shrink-0 rounded-full bg-violet-600" aria-label="Unread" />
          </div>
          <p class="mt-0.5 text-xs leading-relaxed text-stone-500">{{ n.body }}</p>
          <p class="mt-1.5 text-[11px] text-stone-400">{{ formatDate(n.created_at) }}</p>
        </div>
      </div>
    </div>
  </AccountShell>
</template>
