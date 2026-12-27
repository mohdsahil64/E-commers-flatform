<script setup lang="ts">
// Admin payouts. Settlements are created automatically (every few hours) once
// items are 7 days past delivery. This page is where admin sends the money:
// download the bank sheet, pay, then confirm with the bank UTRs in one go.
import { onMounted, ref, computed } from 'vue'
import { Wallet, Download, Copy, Check, Loader2, RefreshCw, ClipboardPaste, AlertTriangle } from 'lucide-vue-next'
import type { Settlement, SettlementGenerateResult, PayoutRow } from '@zolido/types'
import { admin, api } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { formatINR, formatDate, extractApiError } from '@zolido/shared'

const store = useAuthStore()
const canManage = computed(() => store.hasPermission('settlement.manage'))

const payouts     = ref<PayoutRow[]>([])
const history     = ref<Settlement[]>([])
const loading     = ref(true)
const error       = ref('')
const message     = ref('')
const busy        = ref('')
const generating  = ref(false)
const allResults  = ref<SettlementGenerateResult[] | null>(null)

// Selection + the UTR typed for each settlement.
const selected = ref<Set<string>>(new Set())
const utrs     = ref<Record<string, string>>({})
const copiedKey = ref('')

// Paste several "STL-123, UTR" lines at once.
const showPaste = ref(false)
const pasteText = ref('')

async function load() {
  const [open, all] = await Promise.all([
    canManage.value ? admin.payouts().catch(() => [] as PayoutRow[]) : Promise.resolve([] as PayoutRow[]),
    admin.settlements().catch(() => [] as Settlement[]),
  ])
  payouts.value = open ?? []
  history.value = (all ?? []).filter(s => !['pending', 'processing', 'failed'].includes(s.status))
  // Drop selections that are no longer open.
  const ids = new Set(payouts.value.map(p => p.id))
  selected.value = new Set([...selected.value].filter(id => ids.has(id)))
}

const totalOpen = computed(() => payouts.value.reduce((a, p) => a + p.net_payable, 0))
const selectedRows = computed(() => payouts.value.filter(p => selected.value.has(p.id)))
const selectedTotal = computed(() => selectedRows.value.reduce((a, p) => a + p.net_payable, 0))
const allSelected = computed(() => payouts.value.length > 0 && selected.value.size === payouts.value.length)
const missingBank = computed(() => payouts.value.filter(p => !p.bank).length)

function toggle(id: string) {
  const next = new Set(selected.value)
  next.has(id) ? next.delete(id) : next.add(id)
  selected.value = next
}
function toggleAll() {
  selected.value = allSelected.value ? new Set() : new Set(payouts.value.map(p => p.id))
}

async function copy(key: string, text: string) {
  try { await navigator.clipboard?.writeText(text); copiedKey.value = key; setTimeout(() => { copiedKey.value = '' }, 1400) }
  catch { /* clipboard blocked */ }
}

async function generateAll() {
  error.value = ''; message.value = ''; allResults.value = null; generating.value = true
  try {
    allResults.value = (await admin.generateAllSettlements()) ?? []
    const ok = allResults.value.filter(r => r.settlement_id).length
    message.value = allResults.value.length
      ? `Created ${ok} of ${allResults.value.length} payouts`
      : 'Nothing new to create. Items become payable 7 days after delivery.'
    await load()
  } catch (e) { error.value = extractApiError(e) } finally { generating.value = false }
}

async function downloadCsv() {
  error.value = ''; busy.value = 'csv'
  try {
    const blob = await api.getBlob(admin.payoutsCsvURL())
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url; a.download = `payouts-${new Date().toISOString().slice(0, 10)}.csv`
    document.body.appendChild(a); a.click(); a.remove()
    URL.revokeObjectURL(url)
  } catch (e) { error.value = extractApiError(e) } finally { busy.value = '' }
}

async function setStatus(p: PayoutRow, status: 'processing' | 'failed') {
  error.value = ''; message.value = ''; busy.value = p.id
  try {
    await admin.setSettlementStatus(p.id, status)
    message.value = `${p.settlement_number} marked ${status}.`
    await load()
  } catch (e) { error.value = extractApiError(e) } finally { busy.value = '' }
}

// Mark every selected settlement as paid, each with its own UTR.
async function markPaid() {
  error.value = ''; message.value = ''
  const rows = selectedRows.value
  if (!rows.length) return
  const missing = rows.filter(r => !(utrs.value[r.id] || '').trim())
  if (missing.length) {
    error.value = `Enter the bank UTR for: ${missing.map(m => m.settlement_number).join(', ')}`
    return
  }
  if (!window.confirm(`Mark ${rows.length} payout${rows.length === 1 ? '' : 's'} (${formatINR(selectedTotal.value)}) as paid? Sellers will be notified.`)) return
  busy.value = 'pay'
  try {
    const res = await admin.bulkSettle(rows.map(r => ({ id: r.id, utr_reference: utrs.value[r.id].trim() })))
    const failed = (res ?? []).filter(r => !r.ok)
    const okCount = (res ?? []).length - failed.length
    if (failed.length) {
      const names = Object.fromEntries(payouts.value.map(p => [p.id, p.settlement_number]))
      error.value = `${failed.length} failed: ` + failed.map(f => `${names[f.id] || f.id} (${f.error})`).join('; ')
    }
    if (okCount) message.value = `${okCount} payout${okCount === 1 ? '' : 's'} marked as paid.`
    await load()
  } catch (e) { error.value = extractApiError(e) } finally { busy.value = '' }
}

// "STL-2025-123456, UTR12345" per line -> fills the UTR boxes and ticks the rows.
function applyPaste() {
  error.value = ''
  const byNumber = Object.fromEntries(payouts.value.map(p => [p.settlement_number.toLowerCase(), p]))
  const unknown: string[] = []
  const next = new Set(selected.value)
  for (const line of pasteText.value.split(/\r?\n/)) {
    const parts = line.split(/[,\t;]+/).map(s => s.trim()).filter(Boolean)
    if (parts.length < 2) continue
    const row = byNumber[parts[0].toLowerCase()]
    if (!row) { unknown.push(parts[0]); continue }
    utrs.value[row.id] = parts[1]
    next.add(row.id)
  }
  selected.value = next
  if (unknown.length) error.value = `Not found (already paid?): ${unknown.join(', ')}`
  else { showPaste.value = false; pasteText.value = '' }
}

function statusClass(s: string) {
  if (s === 'settled') return 'badge-green'
  if (['failed', 'reversed'].includes(s)) return 'badge-red'
  if (s === 'processing') return 'badge-blue'
  return 'badge-amber'
}

onMounted(async () => { await load(); loading.value = false })
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h1 class="page-title">Settlements</h1>
        <p class="mt-0.5 text-sm text-stone-500">Payouts are created automatically 7 days after delivery. Send the money, then confirm with the bank UTR.</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <button class="btn-ghost" :disabled="generating" @click="generateAll">
          <Loader2 v-if="generating" :size="15" class="animate-spin" /><RefreshCw v-else :size="15" /> Check for new payouts
        </button>
        <button v-if="canManage" class="btn-primary" :disabled="busy === 'csv' || !payouts.length" @click="downloadCsv">
          <Loader2 v-if="busy === 'csv'" :size="15" class="animate-spin" /><Download v-else :size="15" /> Bank sheet (CSV)
        </button>
      </div>
    </div>

    <p v-if="message" class="mb-4 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-700">{{ message }}</p>
    <p v-if="error" class="mb-4 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert">{{ error }}</p>
    <ul v-if="allResults?.some(r => r.error)" class="mb-4 space-y-1 rounded-lg border border-stone-200 bg-stone-50 p-3 text-sm">
      <li v-for="r in allResults.filter(x => x.error)" :key="r.seller_id" class="text-red-600">{{ r.store_name }}: {{ r.error }}</li>
    </ul>

    <!-- Summary -->
    <div class="mb-6 grid gap-3 sm:grid-cols-3 sm:gap-4">
      <div class="stat">
        <p class="text-label-sm mb-2">To pay now</p>
        <div v-if="loading" class="skeleton h-6 w-24 rounded" />
        <p v-else class="text-xl font-semibold text-amber-600">{{ formatINR(totalOpen) }}</p>
        <p class="mt-1 text-xs text-stone-500">{{ payouts.length }} payout{{ payouts.length === 1 ? '' : 's' }}</p>
      </div>
      <div class="stat">
        <p class="text-label-sm mb-2">Selected</p>
        <p class="text-xl font-semibold">{{ formatINR(selectedTotal) }}</p>
        <p class="mt-1 text-xs text-stone-500">{{ selected.size }} selected</p>
      </div>
      <div class="stat">
        <p class="text-label-sm mb-2">Paid so far</p>
        <div v-if="loading" class="skeleton h-6 w-24 rounded" />
        <p v-else class="text-xl font-semibold text-emerald-600">{{ formatINR(history.filter(h => h.status === 'settled').reduce((a, h) => a + h.net_payable, 0)) }}</p>
        <p class="mt-1 text-xs text-stone-500">{{ history.filter(h => h.status === 'settled').length }} paid</p>
      </div>
    </div>

    <!-- Payouts to send -->
    <h2 class="text-h4 mb-3">Payouts to send</h2>

    <div v-if="loading" class="space-y-2">
      <div v-for="i in 4" :key="i" class="skeleton h-16 w-full rounded-lg" />
    </div>

    <div v-else-if="!payouts.length" class="mb-8 flex flex-col items-center justify-center rounded-xl border border-stone-200 bg-stone-50 py-10">
      <Wallet :size="36" class="mb-3 text-stone-300" />
      <p class="text-sm font-medium text-stone-700">Nothing to pay right now</p>
      <p class="mt-1 text-xs text-stone-500">New payouts appear here on their own once orders are 7 days past delivery.</p>
    </div>

    <template v-else>
      <p v-if="missingBank" class="mb-3 flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800">
        <AlertTriangle :size="16" class="mt-0.5 shrink-0" />
        {{ missingBank }} seller{{ missingBank === 1 ? ' has' : 's have' }} no bank account on file. Ask them to add one in Store Profile.
      </p>

      <div class="mb-3 flex flex-wrap items-center gap-2">
        <button class="btn-primary btn-sm" :disabled="busy === 'pay' || !selected.size" @click="markPaid">
          <Loader2 v-if="busy === 'pay'" :size="14" class="animate-spin" /><Check v-else :size="14" /> Mark {{ selected.size || '' }} as paid
        </button>
        <button class="btn-ghost btn-sm" @click="showPaste = !showPaste"><ClipboardPaste :size="14" /> Paste UTRs</button>
        <span class="text-xs text-stone-500">Tick payouts, type the UTR for each, then mark as paid.</span>
      </div>

      <div v-if="showPaste" class="card mb-3 p-4">
        <p class="mb-2 text-sm text-stone-600">One per line: <code>settlement number, UTR</code> (from your bank statement).</p>
        <textarea v-model="pasteText" rows="4" class="textarea font-mono text-xs" placeholder="STL-2025-123456, UTIB0000012345" />
        <div class="mt-2 flex gap-2">
          <button class="btn-primary btn-sm" :disabled="!pasteText.trim()" @click="applyPaste">Fill UTRs</button>
          <button class="btn-ghost btn-sm" @click="showPaste = false">Close</button>
        </div>
      </div>

      <div class="table-wrap mb-8 rounded-lg border border-stone-200">
        <table class="table">
          <thead>
            <tr>
              <th class="w-8"><input type="checkbox" :checked="allSelected" aria-label="Select all" @change="toggleAll" /></th>
              <th>Seller</th>
              <th class="hidden lg:table-cell">Bank</th>
              <th>Amount</th>
              <th>UTR</th>
              <th>Status</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in payouts" :key="p.id">
              <td><input type="checkbox" :checked="selected.has(p.id)" :aria-label="`Select ${p.settlement_number}`" @change="toggle(p.id)" /></td>
              <td>
                <p class="font-medium text-ink">{{ p.seller_name || '—' }}</p>
                <p class="text-xs text-stone-500">{{ p.settlement_number }} · {{ p.item_count }} item{{ p.item_count === 1 ? '' : 's' }}</p>
              </td>
              <td class="hidden lg:table-cell text-xs">
                <template v-if="p.bank">
                  <p class="text-ink">{{ p.bank.account_holder }}</p>
                  <p class="flex items-center gap-1 text-stone-600">
                    {{ p.bank.account_number }}
                    <button type="button" class="text-stone-400 hover:text-ink" aria-label="Copy account number" @click="copy(p.id + 'a', p.bank.account_number)">
                      <Check v-if="copiedKey === p.id + 'a'" :size="12" class="text-emerald-600" /><Copy v-else :size="12" />
                    </button>
                  </p>
                  <p class="flex items-center gap-1 text-stone-500">
                    {{ p.bank.ifsc }} · {{ p.bank.bank_name }}
                    <button type="button" class="text-stone-400 hover:text-ink" aria-label="Copy IFSC" @click="copy(p.id + 'i', p.bank.ifsc)">
                      <Check v-if="copiedKey === p.id + 'i'" :size="12" class="text-emerald-600" /><Copy v-else :size="12" />
                    </button>
                  </p>
                </template>
                <span v-else class="text-red-600">No bank account</span>
              </td>
              <td>
                <p class="flex items-center gap-1 font-semibold">
                  {{ formatINR(p.net_payable) }}
                  <button type="button" class="text-stone-400 hover:text-ink" aria-label="Copy amount" @click="copy(p.id + 'm', String(p.net_payable))">
                    <Check v-if="copiedKey === p.id + 'm'" :size="12" class="text-emerald-600" /><Copy v-else :size="12" />
                  </button>
                </p>
              </td>
              <td><input v-model="utrs[p.id]" class="input py-1.5 text-xs" style="min-width: 9rem" placeholder="Bank UTR" maxlength="64" /></td>
              <td><span :class="['badge', statusClass(p.status)]">{{ p.status }}</span></td>
              <td class="whitespace-nowrap text-right">
                <button v-if="p.status !== 'processing'" class="btn-ghost btn-sm" :disabled="busy === p.id" title="Money sent to bank, waiting for confirmation" @click="setStatus(p, 'processing')">Sent</button>
                <button v-if="p.status !== 'failed'" class="btn-ghost btn-sm text-red-600" :disabled="busy === p.id" @click="setStatus(p, 'failed')">Failed</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- History -->
    <h2 class="text-h4 mb-3">Paid &amp; closed</h2>
    <div v-if="!loading && !history.length" class="rounded-lg border border-stone-200 bg-stone-50 p-4 text-sm text-stone-500">No paid settlements yet.</div>
    <div v-else-if="history.length" class="table-wrap rounded-lg border border-stone-200">
      <table class="table">
        <thead>
          <tr>
            <th>Settlement #</th>
            <th>Seller</th>
            <th class="hidden md:table-cell">Paid on</th>
            <th class="hidden sm:table-cell">Commission</th>
            <th>Net</th>
            <th>UTR</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in history" :key="s.id">
            <td class="font-medium">{{ s.settlement_number }}</td>
            <td class="text-stone-600">{{ s.seller_name || '—' }}</td>
            <td class="hidden md:table-cell text-xs text-stone-500">{{ s.processed_at ? formatDate(s.processed_at) : '—' }}</td>
            <td class="hidden sm:table-cell text-stone-500">{{ formatINR(s.commission_amount) }}</td>
            <td class="font-semibold">{{ formatINR(s.net_payable) }}</td>
            <td class="text-xs text-stone-600">{{ s.utr_reference || '—' }}</td>
            <td><span :class="['badge', statusClass(s.status)]">{{ s.status }}</span></td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
