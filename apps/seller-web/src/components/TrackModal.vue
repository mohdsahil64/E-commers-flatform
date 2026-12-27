<script setup lang="ts">
// Popup with the LIVE courier (Shiprocket) status and tracking history for one
// shipment. Opening it pulls the latest status from the courier. Sellers cannot
// edit anything here; status only comes from the courier.
import { ref, watch, onBeforeUnmount } from 'vue'
import { X, Check, RefreshCw, Copy, Truck, AlertTriangle, MapPin } from 'lucide-vue-next'
import type { ShipmentDetail } from '@zolido/types'
import { seller } from '@/api'
import {
  extractApiError, shipmentStatusLabel, shipmentBadgeClass, shipmentSteps, shipmentStepIndex, formatDateTime,
} from '@zolido/shared'

const props = defineProps<{ id: string | null }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'changed'): void }>()

const d = ref<ShipmentDetail | null>(null)
const loading = ref(false)
const refreshing = ref(false)
const error = ref('')
const copied = ref(false)

async function load() {
  if (!props.id) return
  loading.value = true; error.value = ''; d.value = null
  try {
    d.value = await seller.shipment(props.id)
    loading.value = false
    await refresh(true)
  } catch (e) { error.value = extractApiError(e) } finally { loading.value = false }
}

async function refresh(quiet = false) {
  if (!props.id || !d.value) return
  if (!d.value.awb_number) return
  refreshing.value = true
  if (!quiet) error.value = ''
  try {
    d.value = await seller.refreshShipment(props.id)
    emit('changed')
  } catch (e) {
    if (!quiet) error.value = extractApiError(e)
  } finally { refreshing.value = false }
}

watch(() => props.id, (id) => {
  copied.value = false
  document.body.style.overflow = id ? 'hidden' : ''
  if (id) load(); else d.value = null
}, { immediate: true })

function onKey(e: KeyboardEvent) { if (e.key === 'Escape' && props.id) emit('close') }
window.addEventListener('keydown', onKey)
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  document.body.style.overflow = ''
})

async function copyAwb() {
  if (!d.value?.awb_number) return
  try { await navigator.clipboard?.writeText(d.value.awb_number); copied.value = true; setTimeout(() => { copied.value = false }, 1500) }
  catch { /* clipboard blocked */ }
}

const steps = () => shipmentSteps(d.value?.ship_type || 'courier')
const stepIdx = () => shipmentStepIndex(d.value?.ship_type || 'courier', d.value?.status || '')
const problem = () => ['failed', 'rto'].includes(d.value?.status || '')
</script>

<template>
  <teleport to="body">
    <transition name="sheet">
      <div v-if="id" class="fixed inset-0 z-[60] flex items-end justify-center sm:items-center sm:p-4" role="dialog" aria-modal="true" aria-labelledby="track-title">
        <div class="absolute inset-0 bg-black/45" @click="emit('close')" />

        <div class="sheet-panel relative flex max-h-[88vh] w-full flex-col overflow-hidden rounded-t-2xl bg-white shadow-xl sm:max-h-[85vh] sm:max-w-md sm:rounded-2xl">
          <!-- drag handle (mobile) -->
          <div class="mx-auto mt-2 h-1 w-10 rounded-full bg-stone-200 sm:hidden" aria-hidden="true" />

          <header class="flex items-start justify-between gap-3 border-b border-stone-100 px-4 pb-3 pt-3 sm:pt-4">
            <div class="min-w-0">
              <p class="text-label-sm">Shipment tracking</p>
              <h2 id="track-title" class="truncate text-base font-semibold text-ink">
                <span v-if="d">{{ d.order_number }}</span>
                <span v-else class="skeleton inline-block h-5 w-24 align-middle" />
              </h2>
            </div>
            <div class="flex shrink-0 items-center gap-1">
              <button
                v-if="d && d.awb_number"
                type="button" class="rounded-md p-2 text-stone-500 hover:bg-stone-100 disabled:opacity-50"
                :disabled="refreshing" aria-label="Refresh status" @click="refresh(false)"
              >
                <RefreshCw :size="16" :class="{ 'animate-spin': refreshing }" />
              </button>
              <button type="button" class="rounded-md p-2 text-stone-500 hover:bg-stone-100" aria-label="Close" @click="emit('close')">
                <X :size="18" />
              </button>
            </div>
          </header>

          <div class="flex-1 space-y-5 overflow-y-auto px-4 py-4">
            <div v-if="loading" class="space-y-3">
              <div class="skeleton h-16 w-full rounded-lg" /><div class="skeleton h-24 w-full rounded-lg" /><div class="skeleton h-32 w-full rounded-lg" />
            </div>

            <p v-if="error" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert">{{ error }}</p>

            <template v-if="d">
              <!-- Live status -->
              <div class="rounded-xl border border-stone-200 bg-stone-50 p-3.5">
                <div class="flex items-center justify-between gap-2">
                  <span :class="['badge px-3 py-1', shipmentBadgeClass(d.status)]">{{ shipmentStatusLabel(d.status, d.ship_type) }}</span>
                  <span class="text-[11px] text-stone-500">{{ refreshing ? 'Updating from Shiprocket…' : 'Live from Shiprocket' }}</span>
                </div>
                <div class="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
                  <span class="inline-flex items-center gap-1.5 font-medium text-ink"><Truck :size="14" class="text-stone-400" />{{ d.courier_name || 'Courier' }}</span>
                  <span v-if="d.awb_number" class="inline-flex items-center gap-1 text-stone-600">
                    AWB <span class="font-medium text-ink">{{ d.awb_number }}</span>
                    <button type="button" class="text-stone-400 hover:text-ink" :aria-label="copied ? 'Copied' : 'Copy AWB'" @click="copyAwb">
                      <Check v-if="copied" :size="13" class="text-emerald-600" /><Copy v-else :size="13" />
                    </button>
                  </span>
                </div>
                <p class="mt-2 flex items-start gap-1.5 text-xs text-stone-500">
                  <MapPin :size="12" class="mt-0.5 shrink-0" /> {{ d.ship_city }}, {{ d.ship_state }} – {{ d.ship_pincode }}
                </p>
              </div>

              <div v-if="problem()" class="flex items-start gap-2.5 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700">
                <AlertTriangle :size="16" class="mt-0.5 shrink-0" />
                <p>{{ d.status === 'rto' ? 'This parcel is returning to you (RTO).' : 'Delivery failed. Check the history below.' }}</p>
              </div>

              <!-- Progress -->
              <ol v-if="stepIdx() >= 0" class="flex items-start" aria-label="Shipment progress">
                <li v-for="(s, i) in steps()" :key="s.key" class="relative flex flex-1 flex-col items-center text-center">
                  <span v-if="i > 0" :class="['absolute right-1/2 top-3 h-0.5 w-full', i <= stepIdx() ? 'bg-emerald-500' : 'bg-stone-200']" aria-hidden="true" />
                  <span :class="['relative z-10 flex h-6 w-6 items-center justify-center rounded-full border-2 text-[10px] font-semibold',
                    i < stepIdx() ? 'border-emerald-500 bg-emerald-500 text-white' : i === stepIdx() ? 'border-ink bg-ink text-white' : 'border-stone-300 bg-white text-stone-400']">
                    <Check v-if="i < stepIdx() || (i === stepIdx() && d.status === 'delivered')" :size="12" /><span v-else>{{ i + 1 }}</span>
                  </span>
                  <span :class="['mt-1.5 px-0.5 text-[10px] leading-tight', i === stepIdx() ? 'font-semibold text-ink' : 'text-stone-500']">{{ s.label }}</span>
                </li>
              </ol>

              <!-- History -->
              <section>
                <h3 class="mb-2 text-sm font-semibold text-ink">Tracking history</h3>
                <p v-if="!d.events.length" class="rounded-lg bg-stone-50 p-3 text-sm text-stone-500">No courier updates yet. Check again after pickup.</p>
                <ol v-else class="relative ml-2 space-y-4 border-l border-stone-200 pl-5">
                  <li v-for="(ev, i) in d.events" :key="i" class="relative">
                    <span :class="['absolute -left-[26px] top-1 h-2.5 w-2.5 rounded-full ring-4 ring-white', i === 0 ? 'bg-ink' : 'bg-stone-300']" aria-hidden="true" />
                    <p :class="['text-sm', i === 0 ? 'font-medium text-ink' : 'text-stone-700']">{{ ev.description || shipmentStatusLabel(ev.status) }}</p>
                    <p class="text-xs text-stone-500">{{ formatDateTime(ev.event_time) }}<span v-if="ev.location"> · {{ ev.location }}</span></p>
                  </li>
                </ol>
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
@media (prefers-reduced-motion: reduce) {
  .sheet-enter-active, .sheet-leave-active,
  .sheet-enter-active .sheet-panel, .sheet-leave-active .sheet-panel { transition: none; }
}
</style>
