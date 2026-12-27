<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import {
  RotateCcw, Check, X, Package, CheckCircle2, XCircle, Clock, IndianRupee,
  Search, SlidersHorizontal, ChevronDown, Inbox, Hourglass, Layers,
} from 'lucide-vue-next'
import type { ReturnRecord } from '@zolido/types'
import { seller, MEDIA_BASE } from '@/api'
import { formatINR, formatDate, returnReasonLabel, returnStatusLabel, resolveMediaUrl, extractApiError } from '@zolido/shared'

const returns = ref<ReturnRecord[]>([])
const loading = ref(true)
const busy    = ref('')
const message = ref('')
const error   = ref('')

// ── Filters ────────────────────────────────────────────
const tab       = ref('')          // status group
const typeF     = ref('')          // '' | return | exchange
const query     = ref('')
const dateFrom  = ref('')
const dateTo    = ref('')
const showFilters = ref(false)
const expanded  = ref<Set<string>>(new Set())

const GROUPS: Record<string, string[]> = {
  pending:  ['requested'],
  approved: ['approved', 'picked'],
  refund:   ['received', 'refund_processing'],
  done:     ['refunded', 'completed'],
  rejected: ['rejected'],
}
const tabs = computed(() => [
  { value: '',         label: 'All',        n: returns.value.length },
  { value: 'pending',  label: 'To review',  n: countGroup('pending') },
  { value: 'approved', label: 'To receive', n: countGroup('approved') },
  { value: 'refund',   label: 'Refund',     n: countGroup('refund') },
  { value: 'done',     label: 'Completed',  n: countGroup('done') },
  { value: 'rejected', label: 'Rejected',   n: countGroup('rejected') },
])
function countGroup(g: string) {
  return returns.value.filter(r => GROUPS[g].includes(r.status)).length
}

// Reject reason dropdown (seller side).
const SELLER_REJECT_REASONS = [
  'Return window has passed',
  'Item shows signs of use / wash',
  'Tags or packaging missing',
  'Not the item we shipped',
  'No defect found on inspection',
  'Reason not valid for return policy',
  'Other',
]
const rejectTarget = ref<ReturnRecord | null>(null)
const rejectReason = ref('')
const rejectNote = ref('')

async function load() {
  loading.value = true
  try { returns.value = await seller.returns() }
  catch { returns.value = [] }
  finally { loading.value = false }
}
onMounted(load)

async function approve(id: string) {
  busy.value = id; error.value = ''; message.value = ''
  try { await seller.approveReturn(id); message.value = 'Return approved.'; await load() }
  catch (e) { error.value = extractApiError(e) } finally { busy.value = '' }
}
async function received(id: string) {
  busy.value = id; error.value = ''; message.value = ''
  try { await seller.receiveReturn(id); message.value = 'Marked received; refund is now pending admin payout.'; await load() }
  catch (e) { error.value = extractApiError(e) } finally { busy.value = '' }
}
function openReject(r: ReturnRecord) { rejectTarget.value = r; rejectReason.value = ''; rejectNote.value = ''; error.value = '' }
async function submitReject() {
  if (!rejectTarget.value) return
  if (!rejectReason.value) { error.value = 'Please choose a rejection reason.'; return }
  const reason = rejectReason.value === 'Other' && rejectNote.value ? rejectNote.value : rejectReason.value
  busy.value = rejectTarget.value.id; error.value = ''; message.value = ''
  try {
    await seller.rejectReturn(rejectTarget.value.id, reason)
    message.value = 'Return rejected.'
    rejectTarget.value = null
    await load()
  } catch (e) { error.value = extractApiError(e) } finally { busy.value = '' }
}

// ── Derived data ───────────────────────────────────────
function refundTotal(r: ReturnRecord) {
  return (r.items || []).reduce((a, it) => a + (it.refund_amount || 0), 0)
}

const kpi = computed(() => {
  const active = returns.value.filter(r => r.status !== 'rejected')
  return {
    total: returns.value.length,
    pending: countGroup('pending'),
    inProgress: countGroup('approved') + countGroup('refund'),
    value: active.reduce((a, r) => a + refundTotal(r), 0),
  }
})

const visible = computed(() => {
  const q = query.value.trim().toLowerCase()
  const from = dateFrom.value ? new Date(dateFrom.value + 'T00:00:00').getTime() : null
  const to   = dateTo.value   ? new Date(dateTo.value + 'T23:59:59').getTime() : null
  return returns.value.filter(r => {
    if (tab.value && !GROUPS[tab.value].includes(r.status)) return false
    if (typeF.value && r.type !== typeF.value) return false
    if (q && !(
      r.return_number.toLowerCase().includes(q) ||
      (r.order_number || '').toLowerCase().includes(q) ||
      (r.items || []).some(it => it.product_title.toLowerCase().includes(q))
    )) return false
    const t = new Date(r.created_at).getTime()
    if (from !== null && t < from) return false
    if (to !== null && t > to) return false
    return true
  })
})

const activeFilters = computed(() => (typeF.value ? 1 : 0) + (dateFrom.value || dateTo.value ? 1 : 0))
function clearFilters() { typeF.value = ''; dateFrom.value = ''; dateTo.value = '' }

function toggle(id: string) {
  const s = new Set(expanded.value)
  s.has(id) ? s.delete(id) : s.add(id)
  expanded.value = s
}

function statusChip(s: string) {
  if (['refunded', 'completed', 'received'].includes(s)) return 'bg-emerald-50 text-emerald-700 ring-emerald-100'
  if (s === 'rejected') return 'bg-red-50 text-red-600 ring-red-100'
  if (['approved', 'picked', 'refund_processing'].includes(s)) return 'bg-blue-50 text-blue-700 ring-blue-100'
  return 'bg-amber-50 text-amber-700 ring-amber-100'
}
function accentBar(s: string) {
  if (['refunded', 'completed', 'received'].includes(s)) return 'bg-emerald-400'
  if (s === 'rejected') return 'bg-red-400'
  if (['approved', 'picked', 'refund_processing'].includes(s)) return 'bg-blue-400'
  return 'bg-amber-400'
}
function eventDot(s: string) {
  if (['refunded', 'completed', 'received', 'approved'].includes(s)) return 'bg-emerald-500'
  if (s === 'rejected') return 'bg-red-500'
  if (s === 'refund_processing') return 'bg-blue-500'
  return 'bg-accent'
}
function eventIcon(s: string) {
  if (['refunded', 'completed'].includes(s)) return IndianRupee
  if (['received', 'approved'].includes(s)) return CheckCircle2
  if (s === 'rejected') return XCircle
  return Clock
}
</script>

<template>
  <div>
    <div class="page-header">
      <h1 class="page-title">Return Requests</h1>
      
    </div>

    <!-- KPI cards -->
    <div class="mb-3 grid grid-cols-2 gap-2 lg:grid-cols-4">
      <div class="stat !px-3 !py-2">
        <div class="flex items-center justify-between">
          <p class="text-label-sm truncate">Total requests</p>
          <span class="flex h-6 w-6 items-center justify-center rounded-md bg-stone-100 text-stone-500"><Layers :size="13" /></span>
        </div>
        <div v-if="loading" class="skeleton mt-1 h-5 w-12 rounded" />
        <p v-else class="text-lg font-semibold leading-tight text-ink">{{ kpi.total }}</p>
      </div>
      <button type="button" class="stat !px-3 !py-2 text-left transition-shadow hover:shadow-sm" @click="tab = 'pending'">
        <div class="flex items-center justify-between">
          <p class="text-label-sm truncate">Needs review</p>
          <span class="flex h-6 w-6 items-center justify-center rounded-md bg-amber-50 text-amber-600"><Hourglass :size="13" /></span>
        </div>
        <div v-if="loading" class="skeleton mt-1 h-5 w-12 rounded" />
        <p v-else :class="['text-lg font-semibold leading-tight', kpi.pending ? 'text-amber-600' : 'text-ink']">{{ kpi.pending }}</p>
      </button>
      <div class="stat !px-3 !py-2">
        <div class="flex items-center justify-between">
          <p class="text-label-sm truncate">In progress</p>
          <span class="flex h-6 w-6 items-center justify-center rounded-md bg-blue-50 text-blue-600"><RotateCcw :size="13" /></span>
        </div>
        <div v-if="loading" class="skeleton mt-1 h-5 w-12 rounded" />
        <p v-else class="text-lg font-semibold leading-tight text-ink">{{ kpi.inProgress }}</p>
      </div>
      <div class="stat !px-3 !py-2">
        <div class="flex items-center justify-between">
          <p class="text-label-sm truncate">Refund value</p>
          <span class="flex h-6 w-6 items-center justify-center rounded-md bg-emerald-50 text-emerald-600"><IndianRupee :size="13" /></span>
        </div>
        <div v-if="loading" class="skeleton mt-1 h-5 w-20 rounded" />
        <p v-else class="truncate text-lg font-semibold leading-tight text-ink">{{ formatINR(kpi.value) }}</p>
      </div>
    </div>

    <!-- Search + filter toggle -->
    <div class="mb-3 flex items-center gap-2">
      <div class="relative min-w-0 flex-1">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 text-stone-400" :size="15" />
        <input v-model="query" class="input pl-9" placeholder="Search return #, order # or product…" aria-label="Search returns" />
      </div>
      <button
        type="button"
        class="btn-ghost btn-sm shrink-0"
        :class="showFilters || activeFilters ? 'border-ink text-ink' : ''"
        @click="showFilters = !showFilters"
      >
        <SlidersHorizontal :size="15" />
        <span class="hidden xs:inline">Filters</span>
        <span v-if="activeFilters" class="flex h-4 min-w-[1rem] items-center justify-center rounded-full bg-ink px-1 text-[10px] font-semibold text-white">{{ activeFilters }}</span>
      </button>
    </div>

    <!-- Filter panel -->
    <transition name="panel">
      <div v-if="showFilters" class="mb-3 space-y-3 rounded-xl border border-stone-200 bg-stone-50 p-3">
        <div>
          <p class="label mb-1.5 text-xs">Request type</p>
          <div class="flex gap-2">
            <button
              v-for="t in [{ v: '', l: 'All' }, { v: 'return', l: 'Return' }, { v: 'exchange', l: 'Exchange' }]"
              :key="t.v || 'all'"
              type="button"
              :class="['rounded-full border px-3.5 py-1.5 text-sm transition-colors', typeF === t.v ? 'border-ink bg-ink text-white' : 'border-stone-300 bg-white text-stone-600 hover:border-stone-400']"
              @click="typeF = t.v"
            >{{ t.l }}</button>
          </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div class="min-w-0">
            <label class="label text-xs" for="r-from">From date</label>
            <input id="r-from" v-model="dateFrom" type="date" class="input py-1.5" />
          </div>
          <div class="min-w-0">
            <label class="label text-xs" for="r-to">To date</label>
            <input id="r-to" v-model="dateTo" type="date" class="input py-1.5" />
          </div>
        </div>
        <button v-if="activeFilters" type="button" class="btn-ghost btn-sm" @click="clearFilters"><X :size="13" /> Clear filters</button>
      </div>
    </transition>

    <!-- Status tabs -->
    <div class="-mx-3 mb-4 flex gap-2 overflow-x-auto px-3 pb-1 sm:mx-0 sm:px-0">
      <button
        v-for="t in tabs"
        :key="t.value || 'all'"
        type="button"
        :class="['inline-flex shrink-0 items-center gap-1.5 rounded-full border px-3.5 py-1.5 text-sm transition-colors', tab === t.value ? 'border-ink bg-ink text-white' : 'border-stone-300 text-stone-600 hover:border-stone-400']"
        @click="tab = t.value"
      >
        {{ t.label }}
        <span :class="['rounded-full px-1.5 text-[11px] font-medium leading-5', tab === t.value ? 'bg-white/20 text-white' : 'bg-stone-100 text-stone-500']">{{ t.n }}</span>
      </button>
    </div>

    <p v-if="message" class="mb-4 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-700">{{ message }}</p>
    <p v-if="error && !rejectTarget" class="mb-4 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600">{{ error }}</p>

    <!-- Loading -->
    <div v-if="loading" class="space-y-3">
      <div v-for="i in 4" :key="i" class="skeleton h-36 w-full rounded-xl" />
    </div>

    <!-- Empty -->
    <div v-else-if="!visible.length" class="flex flex-col items-center justify-center rounded-xl border border-stone-200 bg-stone-50 px-4 py-12 text-center">
      <Inbox :size="40" class="mb-3 text-stone-300" />
      <p class="text-sm font-medium text-stone-700">{{ returns.length ? 'No requests match your filters' : 'No return requests' }}</p>
      <p class="mt-1 text-xs text-stone-500">
        {{ returns.length ? 'Try a different status or clear filters.' : 'Return and exchange requests from customers will appear here.' }}
      </p>
    </div>

    <!-- Cards -->
    <div v-else class="space-y-2">
      <article v-for="r in visible" :key="r.id" class="relative overflow-hidden rounded-xl border border-stone-200 bg-white">
        <span :class="['absolute inset-y-0 left-0 w-1', accentBar(r.status)]" />

        <!-- Header -->
        <div class="flex items-start justify-between gap-2 py-2 pl-3.5 pr-3">
          <div class="min-w-0">
            <p class="truncate text-sm font-semibold text-ink">{{ r.return_number }}</p>
            <p class="mt-0.5 truncate text-xs text-stone-500">{{ r.order_number }} · {{ formatDate(r.created_at) }}</p>
          </div>
          <div class="flex shrink-0 flex-col items-end gap-1">
            <span :class="['rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset', statusChip(r.status)]">{{ returnStatusLabel(r.status) }}</span>
            <span class="text-[11px] font-medium capitalize text-stone-400">{{ r.type }}</span>
          </div>
        </div>

        <!-- Items -->
        <div class="space-y-2 border-t border-stone-100 py-2 pl-3.5 pr-3">
          <div v-for="it in r.items" :key="it.order_item_id" class="flex items-center gap-3">
            <div class="h-10 w-9 shrink-0 overflow-hidden rounded-md bg-stone-100">
              <img v-if="it.image" :src="resolveMediaUrl(MEDIA_BASE, it.image)" :alt="it.product_title" class="h-full w-full object-cover" loading="lazy" />
              <div v-else class="flex h-full w-full items-center justify-center text-stone-300"><Package :size="14" /></div>
            </div>
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-medium text-ink">{{ it.product_title }}</p>
              <p class="mt-0.5 truncate text-xs text-stone-500"><span v-if="it.variant_label">{{ it.variant_label }} · </span>Qty {{ it.quantity }}</p>
            </div>
            <p class="shrink-0 text-sm font-semibold text-ink">{{ formatINR(it.refund_amount) }}</p>
          </div>

          <p class="truncate rounded-md bg-stone-50 px-2.5 py-1 text-xs text-stone-600">
            <span class="font-medium text-stone-700">Reason:</span> {{ returnReasonLabel(r.reason_code) || r.reason }}
            <template v-if="r.reason && r.reason !== returnReasonLabel(r.reason_code)"><br /><span class="text-stone-500">“{{ r.reason }}”</span></template>
          </p>

          <p v-if="r.status === 'rejected' && r.reject_reason" class="text-xs text-red-500">Rejected: {{ r.reject_reason }}</p>
          <p v-else-if="r.status === 'refund_processing'" class="text-xs text-blue-600">Awaiting admin refund payout</p>
          <p v-else-if="r.status === 'refunded'" class="text-xs text-emerald-600">Refund completed</p>
        </div>

        <!-- Actions -->
        <div
          v-if="r.status === 'requested' || r.status === 'approved' || r.status === 'picked'"
          class="flex gap-2 border-t border-stone-100 py-2 pl-3.5 pr-3"
        >
          <template v-if="r.status === 'requested'">
            <button class="btn-danger btn-sm flex-1" :disabled="busy === r.id" @click="openReject(r)"><X :size="14" /> Reject</button>
            <button class="btn-success btn-sm flex-1" :disabled="busy === r.id" @click="approve(r.id)"><Check :size="14" /> Approve</button>
          </template>
          <button v-else class="btn-primary btn-sm flex-1" :disabled="busy === r.id" @click="received(r.id)">
            <Package :size="14" /> Mark received
          </button>
        </div>

        <!-- Details toggle -->
        <button
          type="button"
          class="flex w-full items-center justify-center gap-1 border-t border-stone-100 py-1.5 text-[11px] font-medium text-stone-500 transition-colors hover:bg-stone-50 hover:text-ink"
          :aria-expanded="expanded.has(r.id)"
          @click="toggle(r.id)"
        >
          {{ expanded.has(r.id) ? 'Hide details' : 'View details' }}
          <ChevronDown :size="14" :class="['transition-transform', expanded.has(r.id) ? 'rotate-180' : '']" />
        </button>

        <!-- Details -->
        <div v-if="expanded.has(r.id)" class="space-y-4 border-t border-stone-100 bg-stone-50/50 py-3 pl-3.5 pr-3">
          <div v-if="r.photos.length">
            <p class="mb-1.5 text-xs font-semibold text-stone-500">Customer photos</p>
            <div class="flex flex-wrap gap-2">
              <a v-for="(p, i) in r.photos" :key="i" :href="resolveMediaUrl(MEDIA_BASE, p.file_key)" target="_blank" rel="noopener">
                <img :src="resolveMediaUrl(MEDIA_BASE, p.file_key)" alt="Proof" class="h-16 w-16 rounded-md border border-stone-200 object-cover" loading="lazy" />
              </a>
            </div>
          </div>

          <div v-if="r.type === 'return'" class="rounded-lg border border-stone-200 bg-white p-3 text-xs text-stone-600">
            <p class="font-medium text-stone-700">Customer refund destination</p>
            <p v-if="r.refund_method === 'upi'" class="mt-0.5 break-all">UPI: {{ r.refund_upi }}</p>
            <template v-else-if="r.refund_method === 'bank'">
              <p class="mt-0.5">{{ r.refund_acc_name }}</p>
              <p>A/C {{ r.refund_acc_no }} · {{ r.refund_ifsc }}</p>
            </template>
            <p v-if="r.refund_utr" class="mt-1 text-emerald-600">Refund paid · UTR {{ r.refund_utr }}</p>
          </div>

          <div v-if="r.events.length">
            <p class="mb-2 text-xs font-semibold text-stone-500">Timeline</p>
            <ol class="relative ml-1 border-l-2 border-stone-200 pl-5">
              <li v-for="(e, i) in r.events" :key="i" class="relative pb-3 last:pb-0">
                <span :class="['absolute -left-[26px] top-0 flex h-4 w-4 items-center justify-center rounded-full ring-4 ring-stone-50', eventDot(e.status)]">
                  <component :is="eventIcon(e.status)" :size="9" class="text-white" />
                </span>
                <p class="text-xs font-medium text-ink">{{ returnStatusLabel(e.status) }} <span class="font-normal text-stone-400">· {{ e.actor_role }}</span></p>
                <p v-if="e.note" class="text-xs text-stone-500">{{ e.note }}</p>
                <p class="text-[11px] text-stone-400">{{ formatDate(e.created_at) }}</p>
              </li>
            </ol>
          </div>
        </div>
      </article>
    </div>

    <!-- Reject sheet (bottom sheet on mobile, centered modal on desktop) -->
    <div v-if="rejectTarget" class="fixed inset-0 z-50 flex items-end justify-center bg-black/40 sm:items-center sm:p-4" @click.self="rejectTarget = null">
      <div class="w-full max-w-md rounded-t-2xl bg-white p-5 pb-[max(1.25rem,env(safe-area-inset-bottom))] shadow-lg sm:rounded-2xl">
        <div class="mb-4 flex items-center justify-between">
          <h3 class="text-h4">Reject return</h3>
          <button class="rounded-lg p-1.5 text-stone-400 hover:bg-stone-100 hover:text-ink" aria-label="Close" @click="rejectTarget = null"><X :size="18" /></button>
        </div>
        <p class="mb-3 text-sm text-stone-600">{{ rejectTarget.return_number }}. The customer will see this reason.</p>
        <label class="label">Reason</label>
        <select v-model="rejectReason" class="select w-full">
          <option value="" disabled>Select a reason…</option>
          <option v-for="r in SELLER_REJECT_REASONS" :key="r" :value="r">{{ r }}</option>
        </select>
        <div v-if="rejectReason === 'Other'" class="mt-3">
          <label class="label">Details</label>
          <textarea v-model="rejectNote" class="textarea" rows="3" maxlength="500" placeholder="Explain why this return is being rejected…"></textarea>
        </div>
        <p v-if="error" class="mt-3 text-xs text-red-600">{{ error }}</p>
        <div class="mt-4 flex gap-3">
          <button class="btn-ghost flex-1" @click="rejectTarget = null">Cancel</button>
          <button class="btn-danger flex-1" :disabled="!!busy" @click="submitReject">Reject return</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.panel-enter-active, .panel-leave-active { transition: opacity 160ms ease, transform 160ms ease; }
.panel-enter-from, .panel-leave-to { opacity: 0; transform: translateY(-4px); }
</style>
