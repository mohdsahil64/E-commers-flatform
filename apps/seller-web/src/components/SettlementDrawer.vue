<script setup lang="ts">
// One payout in plain language: how much, how it was calculated, where it is
// now, and which orders are in it.
import { ref, watch, computed, onBeforeUnmount } from 'vue'
import { X, Check, Copy } from 'lucide-vue-next'
import type { SettlementDetail } from '@zolido/types'
import { seller } from '@/api'
import { formatINR, formatDate, extractApiError } from '@zolido/shared'

const props = defineProps<{ id: string | null }>()
const emit = defineEmits<{ (e: 'close'): void }>()

const d = ref<SettlementDetail | null>(null)
const loading = ref(false)
const error = ref('')
const copied = ref(false)

watch(() => props.id, async (id) => {
  document.body.style.overflow = id ? 'hidden' : ''
  d.value = null; error.value = ''; copied.value = false
  if (!id) return
  loading.value = true
  try { d.value = await seller.settlement(id) }
  catch (e) { error.value = extractApiError(e) }
  finally { loading.value = false }
}, { immediate: true })

function onKey(e: KeyboardEvent) { if (e.key === 'Escape' && props.id) emit('close') }
window.addEventListener('keydown', onKey)
onBeforeUnmount(() => { window.removeEventListener('keydown', onKey); document.body.style.overflow = '' })

// pending -> being prepared, processing -> sent to bank, settled -> paid
const stepIdx = computed(() => {
  switch (d.value?.status) {
    case 'settled': return 2
    case 'processing': return 1
    case 'pending': return 0
    default: return -1
  }
})
const STEPS = ['Payout created', 'Sent to bank', 'Paid']

const message = computed(() => {
  switch (d.value?.status) {
    case 'pending': return 'Your payout is ready. ZOLIDO will send it to your bank account soon.'
    case 'processing': return 'The money has been sent to your bank. It usually reaches your account within 1 to 2 working days.'
    case 'settled': return 'This payout has been paid to your bank account.'
    case 'failed': return 'The bank transfer did not go through. Please check your bank details in Store Profile. We will try again.'
    case 'reversed': return 'This payout was reversed. Contact Admin Support if you have questions.'
    default: return ''
  }
})

// Totals shown as: Sales - Commission - Delivery = You get
const sales = computed(() => d.value?.gross_amount ?? 0)

async function copyUtr() {
  if (!d.value?.utr_reference) return
  try { await navigator.clipboard?.writeText(d.value.utr_reference); copied.value = true; setTimeout(() => { copied.value = false }, 1500) }
  catch { /* clipboard blocked */ }
}
</script>

<template>
  <teleport to="body">
    <transition name="sheet">
      <div v-if="id" class="fixed inset-0 z-50 flex items-end justify-center sm:items-stretch sm:justify-end" role="dialog" aria-modal="true" aria-labelledby="stl-title">
        <div class="absolute inset-0 bg-black/45" @click="emit('close')" />

        <div class="sheet-panel relative flex max-h-[92vh] w-full flex-col overflow-hidden rounded-t-2xl bg-white shadow-xl sm:max-h-none sm:max-w-md sm:rounded-none">
          <div class="mx-auto mt-2 h-1 w-10 rounded-full bg-stone-200 sm:hidden" aria-hidden="true" />

          <header class="flex items-start justify-between gap-3 border-b border-stone-100 px-4 pb-3 pt-3 sm:pt-4">
            <div class="min-w-0">
              <p class="text-label-sm">Payout</p>
              <h2 id="stl-title" class="truncate text-base font-semibold text-ink">
                <span v-if="d">{{ d.settlement_number }}</span>
                <span v-else class="skeleton inline-block h-5 w-28 align-middle" />
              </h2>
            </div>
            <button type="button" class="rounded-md p-2 text-stone-500 hover:bg-stone-100" aria-label="Close" @click="emit('close')"><X :size="18" /></button>
          </header>

          <div class="flex-1 space-y-5 overflow-y-auto px-4 py-4">
            <div v-if="loading" class="space-y-3">
              <div class="skeleton h-24 w-full rounded-xl" /><div class="skeleton h-32 w-full rounded-xl" />
            </div>
            <p v-if="error" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert">{{ error }}</p>

            <template v-if="d">
              <!-- You get -->
              <div class="rounded-xl bg-ink p-4 text-white">
                <p class="text-xs uppercase tracking-wide text-white/60">You get</p>
                <p class="mt-1 text-3xl font-semibold">{{ formatINR(d.net_payable) }}</p>
                <p class="mt-2 text-sm text-white/80">{{ message }}</p>
              </div>

              <!-- Progress -->
              <ol v-if="stepIdx >= 0" class="flex items-start" aria-label="Payout progress">
                <li v-for="(s, i) in STEPS" :key="s" class="relative flex flex-1 flex-col items-center text-center">
                  <span v-if="i > 0" :class="['absolute right-1/2 top-3 h-0.5 w-full', i <= stepIdx ? 'bg-emerald-500' : 'bg-stone-200']" aria-hidden="true" />
                  <span :class="['relative z-10 flex h-6 w-6 items-center justify-center rounded-full border-2 text-[10px] font-semibold',
                    i < stepIdx || (i === stepIdx && d.status === 'settled') ? 'border-emerald-500 bg-emerald-500 text-white' : i === stepIdx ? 'border-ink bg-ink text-white' : 'border-stone-300 bg-white text-stone-400']">
                    <Check v-if="i < stepIdx || (i === stepIdx && d.status === 'settled')" :size="12" /><span v-else>{{ i + 1 }}</span>
                  </span>
                  <span :class="['mt-1.5 text-[11px] leading-tight', i === stepIdx ? 'font-semibold text-ink' : 'text-stone-500']">{{ s }}</span>
                </li>
              </ol>

              <!-- UTR -->
              <div v-if="d.utr_reference" class="rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm">
                <p class="text-xs text-emerald-700">Bank reference (UTR). Use this to find the payment in your bank statement.</p>
                <p class="mt-1 flex items-center gap-2 font-medium text-ink">
                  <span class="break-all">{{ d.utr_reference }}</span>
                  <button type="button" class="shrink-0 text-stone-500 hover:text-ink" :aria-label="copied ? 'Copied' : 'Copy UTR'" @click="copyUtr">
                    <Check v-if="copied" :size="14" class="text-emerald-600" /><Copy v-else :size="14" />
                  </button>
                </p>
                <p v-if="d.processed_at" class="mt-1 text-xs text-stone-500">Paid on {{ formatDate(d.processed_at) }}</p>
              </div>

              <!-- How it was calculated -->
              <section>
                <h3 class="mb-2 text-sm font-semibold text-ink">How this amount is calculated</h3>
                <dl class="space-y-2 rounded-lg border border-stone-200 p-3 text-sm">
                  <div class="flex justify-between"><dt class="text-stone-600">Product sales</dt><dd>{{ formatINR(sales) }}</dd></div>
                  <div class="flex justify-between"><dt class="text-stone-600">ZOLIDO commission</dt><dd class="text-red-600">− {{ formatINR(d.commission_amount) }}</dd></div>
                  <div v-if="d.shipping_deduction > 0" class="flex justify-between"><dt class="text-stone-600">Delivery charge (Shiprocket)</dt><dd class="text-red-600">− {{ formatINR(d.shipping_deduction) }}</dd></div>
                  <div v-if="d.other_fees > 0" class="flex justify-between"><dt class="text-stone-600">Other fees</dt><dd class="text-red-600">− {{ formatINR(d.other_fees) }}</dd></div>
                  <div class="flex justify-between border-t border-stone-100 pt-2 font-semibold"><dt>You get</dt><dd>{{ formatINR(d.net_payable) }}</dd></div>
                </dl>
              </section>

              <!-- Orders -->
              <section>
                <h3 class="mb-2 text-sm font-semibold text-ink">Orders in this payout ({{ d.items.length }})</h3>
                <ul class="divide-y divide-stone-100 rounded-lg border border-stone-200">
                  <li v-for="(it, i) in d.items" :key="i" class="flex items-start justify-between gap-3 p-3 text-sm">
                    <div class="min-w-0">
                      <p class="truncate font-medium text-ink">{{ it.product_title }} <span class="text-stone-400">× {{ it.quantity }}</span></p>
                      <p class="text-xs text-stone-500">
                        {{ it.order_number }}<template v-if="it.delivered_at"> · delivered {{ formatDate(it.delivered_at) }}</template>
                      </p>
                      <p class="mt-0.5 text-[11px] text-stone-400">
                        Sale {{ formatINR(it.gross_amount) }} · commission {{ formatINR(it.commission) }}<template v-if="it.shipping > 0"> · delivery {{ formatINR(it.shipping) }}</template>
                      </p>
                    </div>
                    <span class="shrink-0 font-semibold text-ink">{{ formatINR(it.net_payable) }}</span>
                  </li>
                </ul>
              </section>
            </template>
          </div>
        </div>
      </div>
    </transition>
  </teleport>
</template>

<style scoped>
.sheet-enter-active, .sheet-leave-active { transition: opacity 180ms ease; }
.sheet-enter-active .sheet-panel, .sheet-leave-active .sheet-panel { transition: transform 220ms cubic-bezier(.2,.8,.2,1); }
.sheet-enter-from, .sheet-leave-to { opacity: 0; }
.sheet-enter-from .sheet-panel, .sheet-leave-to .sheet-panel { transform: translateY(40px); }
@media (min-width: 640px) {
  .sheet-enter-from .sheet-panel, .sheet-leave-to .sheet-panel { transform: translateX(100%); }
}
@media (prefers-reduced-motion: reduce) {
  .sheet-enter-active, .sheet-leave-active,
  .sheet-enter-active .sheet-panel, .sheet-leave-active .sheet-panel { transition: none; }
}
</style>
