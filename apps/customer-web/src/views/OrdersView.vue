<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import { Package, ChevronRight } from 'lucide-vue-next'
import type { Order } from '@zolido/types'
import { customer, MEDIA_BASE } from '@/api'
import { formatINR, formatDate, orderStatusLabel, resolveMediaUrl } from '@zolido/shared'
import { orderStatusStyle } from '@/composables/orderStatus'
import AccountShell from '@/components/AccountShell.vue'

const orders  = ref<Order[]>([])
const loading = ref(true)

onMounted(async () => {
  try {
    const res    = await customer.orders()
    orders.value = (res.data as Order[]) || []
  } finally {
    loading.value = false
  }
})

const statusMeta = orderStatusStyle

function firstItem(o: Order) {
  return o.items && o.items.length ? o.items[0] : null
}
function extraCount(o: Order) {
  const n = o.items?.length || 0
  return n > 1 ? n - 1 : 0
}
const hasOrders = computed(() => orders.value.length > 0)
</script>

<template>
  <AccountShell title="My Orders" subtitle="Track, return, or review your purchases">
    <div v-if="loading" class="space-y-3">
      <div v-for="i in 3" :key="i" class="rounded-2xl border border-stone-200 bg-white p-3.5">
        <div class="flex gap-3">
          <div class="skeleton h-[4.5rem] w-14 shrink-0 rounded-xl" />
          <div class="flex-1 space-y-2 pt-1">
            <div class="skeleton h-3.5 w-2/3 rounded" />
            <div class="skeleton h-3 w-1/3 rounded" />
            <div class="skeleton h-3 w-1/4 rounded" />
          </div>
        </div>
      </div>
    </div>

    <div v-else-if="!hasOrders" class="flex flex-col items-center justify-center rounded-2xl border border-dashed border-stone-200 bg-white py-14 text-center">
      <span class="mb-3 flex h-14 w-14 items-center justify-center rounded-2xl bg-sky-50 text-sky-700">
        <Package :size="26" />
      </span>
      <p class="text-sm font-semibold text-ink">No orders yet</p>
      <p class="mt-1 max-w-xs text-xs text-stone-500">When you place an order, it’ll show up here with live status.</p>
      <RouterLink to="/" class="btn-primary btn-sm mt-5">Start shopping</RouterLink>
    </div>

    <div v-else class="space-y-3">
      <RouterLink
        v-for="o in orders"
        :key="o.id"
        :to="`/orders/${o.id}`"
        class="group block rounded-2xl border border-stone-200 bg-white p-3.5 shadow-[0_1px_0_rgba(0,0,0,0.03)] transition-all hover:border-stone-300 hover:shadow-md"
        :aria-label="`Order ${o.order_number}`"
      >
        <div class="mb-2.5 flex items-center justify-between gap-2">
          <p class="text-[11px] font-medium uppercase tracking-wide text-stone-400">
            {{ o.order_number }} · {{ formatDate(o.placed_at || o.created_at) }}
          </p>
          <span :class="['rounded-full px-2 py-0.5 text-[10px] font-semibold', statusMeta(o.status).chip]">
            {{ orderStatusLabel(o.status) }}
          </span>
        </div>

        <div class="flex items-center gap-3.5">
          <div class="h-[4.5rem] w-14 shrink-0 overflow-hidden rounded-xl bg-stone-100">
            <img
              v-if="firstItem(o)?.image"
              :src="resolveMediaUrl(MEDIA_BASE, firstItem(o)!.image!)"
              :alt="firstItem(o)?.product_title"
              class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
              loading="lazy"
            />
            <div v-else class="flex h-full w-full items-center justify-center text-stone-300">
              <Package :size="20" />
            </div>
          </div>

          <div class="min-w-0 flex-1">
            <p class="truncate text-sm font-semibold text-ink">{{ firstItem(o)?.product_title || o.order_number }}</p>
            <p v-if="firstItem(o)" class="mt-0.5 truncate text-xs text-stone-500">
              <span v-if="firstItem(o)?.variant_label">{{ firstItem(o)?.variant_label }} · </span>Qty {{ firstItem(o)?.quantity }}
              <span v-if="extraCount(o)"> · +{{ extraCount(o) }} more</span>
            </p>
            <p class="mt-2 text-sm font-semibold text-ink">{{ formatINR(o.grand_total) }}</p>
          </div>

          <ChevronRight :size="18" class="shrink-0 text-stone-300 transition-transform group-hover:translate-x-0.5" />
        </div>
      </RouterLink>
    </div>
  </AccountShell>
</template>
