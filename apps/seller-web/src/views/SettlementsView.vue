<script setup lang="ts">
// Seller payouts in plain language: how much is coming, when, and how.
import { onMounted, ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import {
  Wallet, PackageCheck, Clock, Landmark, ChevronRight, Hourglass, Send, CircleCheck,
  Truck, Building2, HelpCircle, AlertTriangle,
} from 'lucide-vue-next'
import type { Settlement, SettlementSummary } from '@zolido/types'
import { seller } from '@/api'
import SettlementDrawer from '@/components/SettlementDrawer.vue'
import { formatINR, formatDate } from '@zolido/shared'

const settlements = ref<Settlement[]>([])
const summary     = ref<SettlementSummary | null>(null)
const loading     = ref(true)
const openId      = ref<string | null>(null)

onMounted(async () => {
  const [list, sum] = await Promise.all([
    seller.settlements().catch(() => [] as Settlement[]),
    seller.settlementSummary().catch(() => null),
  ])
  settlements.value = list ?? []
  summary.value = sum
  loading.value = false
})

const holdDays = computed(() => summary.value?.hold_days ?? 7)

// pending = payout created, processing = sent to bank
const sentToBank = computed(() =>
  settlements.value.filter(s => s.status === 'processing').reduce((a, s) => a + s.net_payable, 0))
const beingPrepared = computed(() =>
  settlements.value.filter(s => s.status === 'pending').reduce((a, s) => a + s.net_payable, 0)
  + (summary.value?.ready_amount ?? 0))
const failedAmount = computed(() =>
  settlements.value.filter(s => s.status === 'failed').reduce((a, s) => a + s.net_payable, 0))
const waiting = computed(() => Math.max(0, (summary.value?.upcoming_amount ?? 0) - (summary.value?.ready_amount ?? 0)))
const waitingCount = computed(() => Math.max(0, (summary.value?.upcoming_count ?? 0) - (summary.value?.ready_count ?? 0)))
const inProgress = computed(() => summary.value?.processing_amount ?? 0)
const paid = computed(() => summary.value?.paid_amount ?? 0)

// Next date money becomes payable (only while something is still in the wait).
const nextDate = computed(() => (waitingCount.value > 0 ? summary.value?.next_payout_date ?? null : null))

const comingToYou = computed(() => sentToBank.value + beingPrepared.value)

const headline = computed(() => {
  if (sentToBank.value > 0) return { t: `${formatINR(sentToBank.value)} is on its way to your bank`, s: 'Sent by ZOLIDO. It usually reaches your account in 1 to 2 working days.' }
  if (beingPrepared.value > 0) return { t: `${formatINR(beingPrepared.value)} will be sent to your bank soon`, s: 'Your payout is ready. ZOLIDO sends it by bank transfer.' }
  if (waiting.value > 0) return { t: `${formatINR(waiting.value)} is in the ${holdDays.value}-day wait`, s: nextDate.value ? `The first part becomes payable on ${formatDate(nextDate.value)}.` : 'It becomes payable after the wait.' }
  if (inProgress.value > 0) return { t: `${formatINR(inProgress.value)} is waiting for delivery`, s: 'Once the customer receives the order, the payout clock starts.' }
  return { t: 'No payout yet', s: 'Your first payout starts after an order is delivered.' }
})

function statusInfo(s: string) {
  switch (s) {
    case 'settled':    return { label: 'Paid', cls: 'badge-green' }
    case 'processing': return { label: 'Sent to bank', cls: 'badge-blue' }
    case 'pending':    return { label: 'Being prepared', cls: 'badge-amber' }
    case 'failed':     return { label: 'Needs attention', cls: 'badge-red' }
    case 'reversed':   return { label: 'Reversed', cls: 'badge-red' }
    default:           return { label: s, cls: 'badge-gray' }
  }
}
function statusHint(s: Settlement) {
  switch (s.status) {
    case 'settled':    return s.processed_at ? `Paid on ${formatDate(s.processed_at)}` : 'Paid'
    case 'processing': return 'On its way, 1 to 2 working days'
    case 'pending':    return 'ZOLIDO will send this soon'
    case 'failed':     return 'Check your bank details'
    default:           return ''
  }
}
</script>

<template>
  <div class="mx-auto max-w-3xl">
    <div class="page-header">
      <h1 class="page-title">Payouts</h1>
    </div>

    <!-- Hero: what is coming -->
    <section class="mb-5 overflow-hidden rounded-2xl bg-ink p-5 text-white">
      <p class="text-xs uppercase tracking-wide text-white/60">Money coming to you</p>
      <div v-if="loading" class="skeleton mt-2 h-9 w-40 rounded bg-white/20" />
      <p v-else class="mt-1 text-3xl font-semibold sm:text-4xl">{{ formatINR(comingToYou) }}</p>
      <template v-if="!loading">
        <p class="mt-3 text-base font-medium">{{ headline.t }}</p>
        <p class="mt-1 text-sm text-white/70">{{ headline.s }}</p>
        <p v-if="summary?.last_paid_at" class="mt-3 border-t border-white/15 pt-3 text-xs text-white/60">
          Last paid {{ formatDate(summary.last_paid_at) }}<template v-if="summary.last_utr"> · UTR {{ summary.last_utr }}</template>
        </p>
      </template>
    </section>

    <p v-if="failedAmount > 0" class="mb-5 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700">
      <AlertTriangle :size="16" class="mt-0.5 shrink-0" />
      <span>A payout of {{ formatINR(failedAmount) }} could not reach your bank. Please check your <RouterLink to="/profile" class="font-medium underline">bank details</RouterLink>.</span>
    </p>

    <!-- Where is my money -->
    <section class="mb-6">
      <h2 class="text-h4 mb-3">Where is my money?</h2>
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="stat min-w-0">
          <div class="mb-2 flex items-center justify-between"><p class="text-label-sm truncate">In orders</p><Truck :size="16" class="shrink-0 text-stone-400" /></div>
          <div v-if="loading" class="skeleton h-6 w-20 rounded" /><p v-else class="text-lg font-semibold text-ink">{{ formatINR(inProgress) }}</p>
          <p class="mt-1 text-[11px] leading-snug text-stone-500">Orders not delivered yet</p>
        </div>
        <div class="stat min-w-0">
          <div class="mb-2 flex items-center justify-between"><p class="text-label-sm truncate">{{ holdDays }}-day wait</p><Hourglass :size="16" class="shrink-0 text-stone-400" /></div>
          <div v-if="loading" class="skeleton h-6 w-20 rounded" /><p v-else class="text-lg font-semibold text-amber-600">{{ formatINR(waiting) }}</p>
          <p class="mt-1 text-[11px] leading-snug text-stone-500">Delivered, waiting out the return period</p>
        </div>
        <div class="stat min-w-0">
          <div class="mb-2 flex items-center justify-between"><p class="text-label-sm truncate">Payable</p><Send :size="16" class="shrink-0 text-stone-400" /></div>
          <div v-if="loading" class="skeleton h-6 w-20 rounded" /><p v-else class="text-lg font-semibold text-sky-600">{{ formatINR(comingToYou) }}</p>
          <p class="mt-1 text-[11px] leading-snug text-stone-500">Ready or sent to your bank</p>
        </div>
        <div class="stat min-w-0">
          <div class="mb-2 flex items-center justify-between"><p class="text-label-sm truncate">Paid</p><CircleCheck :size="16" class="shrink-0 text-stone-400" /></div>
          <div v-if="loading" class="skeleton h-6 w-20 rounded" /><p v-else class="text-lg font-semibold text-emerald-600">{{ formatINR(paid) }}</p>
          <p class="mt-1 text-[11px] leading-snug text-stone-500">{{ summary?.paid_count ?? 0 }} payout{{ (summary?.paid_count ?? 0) === 1 ? '' : 's' }} received</p>
        </div>
      </div>
    </section>

    <!-- How you get paid -->
    <section class="mb-6 rounded-xl border border-stone-200 bg-white p-4">
      <h2 class="text-h4 mb-3">How you get paid</h2>
      <ol class="space-y-3">
        <li class="flex gap-3">
          <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-stone-100 text-stone-600"><PackageCheck :size="16" /></span>
          <div><p class="text-sm font-medium text-ink">1. Customer receives the order</p><p class="text-xs text-stone-500">Shiprocket marks it delivered automatically.</p></div>
        </li>
        <li class="flex gap-3">
          <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-stone-100 text-stone-600"><Clock :size="16" /></span>
          <div><p class="text-sm font-medium text-ink">2. Wait {{ holdDays }} days</p><p class="text-xs text-stone-500">This is the customer's return period. If there is a return, that order is held back.</p></div>
        </li>
        <li class="flex gap-3">
          <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-stone-100 text-stone-600"><Wallet :size="16" /></span>
          <div><p class="text-sm font-medium text-ink">3. Payout is created</p><p class="text-xs text-stone-500">Automatically. You will see it below as "Being prepared".</p></div>
        </li>
        <li class="flex gap-3">
          <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-emerald-100 text-emerald-700"><Landmark :size="16" /></span>
          <div><p class="text-sm font-medium text-ink">4. Money reaches your bank</p><p class="text-xs text-stone-500">ZOLIDO sends a bank transfer. You get an email and a UTR number as proof.</p></div>
        </li>
      </ol>
      <RouterLink to="/profile" class="mt-4 flex items-center justify-between gap-3 rounded-lg bg-stone-50 p-3 text-sm hover:bg-stone-100">
        <span class="flex items-center gap-2 text-stone-700"><Building2 :size="16" class="text-stone-400" /> Money goes to the bank account in your Store Profile</span>
        <span class="shrink-0 text-xs font-medium text-ink">Check</span>
      </RouterLink>
    </section>

    <!-- Payout history -->
    <h2 class="text-h4 mb-3">Your payouts</h2>

    <div v-if="loading" class="space-y-2">
      <div v-for="i in 3" :key="i" class="skeleton h-20 w-full rounded-xl" />
    </div>

    <div v-else-if="!settlements.length" class="flex flex-col items-center justify-center rounded-xl border border-stone-200 bg-stone-50 px-4 py-10 text-center">
      <Wallet :size="36" class="mb-3 text-stone-300" />
      <p class="text-sm font-medium text-stone-700">No payouts yet</p>
      <p class="mt-1 max-w-xs text-xs text-stone-500">When an order is delivered and the {{ holdDays }}-day wait is over, your payout appears here.</p>
    </div>

    <div v-else class="space-y-2.5">
      <button v-for="s in settlements" :key="s.id" type="button"
        class="block w-full rounded-xl border border-stone-200 bg-white p-4 text-left transition-shadow hover:shadow-sm" @click="openId = s.id">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <p class="text-xl font-semibold text-ink">{{ formatINR(s.net_payable) }}</p>
            <p class="mt-0.5 truncate text-xs text-stone-500">{{ s.settlement_number }} · {{ s.item_count ?? 0 }} item{{ s.item_count === 1 ? '' : 's' }} · {{ formatDate(s.created_at) }}</p>
          </div>
          <span :class="['badge shrink-0', statusInfo(s.status).cls]">{{ statusInfo(s.status).label }}</span>
        </div>
        <div class="mt-3 flex items-center justify-between gap-2 border-t border-stone-100 pt-3 text-xs text-stone-500">
          <span class="min-w-0 truncate">
            {{ statusHint(s) }}<template v-if="s.status === 'settled' && s.utr_reference"> · UTR {{ s.utr_reference }}</template>
          </span>
          <span class="inline-flex shrink-0 items-center gap-0.5 font-medium text-ink">Details <ChevronRight :size="14" /></span>
        </div>
      </button>
    </div>

    <!-- Quick answers -->
    <section class="mt-8">
      <h2 class="text-h4 mb-3 flex items-center gap-2"><HelpCircle :size="16" class="text-stone-400" /> Common questions</h2>
      <div class="divide-y divide-stone-100 rounded-xl border border-stone-200 bg-white text-sm">
        <details class="group p-4">
          <summary class="cursor-pointer list-none font-medium text-ink">Why do I wait {{ holdDays }} days after delivery?</summary>
          <p class="mt-2 text-stone-600">Customers can return an item within {{ holdDays }} days. We pay after that period so a payout never has to be taken back.</p>
        </details>
        <details class="group p-4">
          <summary class="cursor-pointer list-none font-medium text-ink">What is cut from my payout?</summary>
          <p class="mt-2 text-stone-600">ZOLIDO commission and the actual Shiprocket delivery charge for that order. Open any payout to see the exact amount for each order.</p>
        </details>
        <details class="group p-4">
          <summary class="cursor-pointer list-none font-medium text-ink">How do I know the money was sent?</summary>
          <p class="mt-2 text-stone-600">The payout shows "Paid" with a UTR number. Search that UTR in your bank statement. You also get an email.</p>
        </details>
        <details class="group p-4">
          <summary class="cursor-pointer list-none font-medium text-ink">An order has a return. What happens?</summary>
          <p class="mt-2 text-stone-600">That order is held back until the return is closed. Other orders are paid as usual.</p>
        </details>
        <details class="group p-4">
          <summary class="cursor-pointer list-none font-medium text-ink">My payout has not arrived.</summary>
          <p class="mt-2 text-stone-600">First check your bank details in <RouterLink to="/profile" class="underline">Store Profile</RouterLink>. If they are right, write to us in <RouterLink to="/admin-support" class="underline">Admin Support</RouterLink> with the payout number.</p>
        </details>
      </div>
    </section>

    <SettlementDrawer :id="openId" @close="openId = null" />
  </div>
</template>
