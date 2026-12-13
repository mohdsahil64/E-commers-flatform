<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { MapPin, Plus, Trash2, Star, Pencil, Home } from 'lucide-vue-next'
import type { Address } from '@zolido/types'
import { customer } from '@/api'
import { extractApiError } from '@zolido/shared'
import { useToastStore } from '@/stores/toast'
import { INDIA_STATES, DEFAULT_COUNTRY } from '@/constants/india'
import AccountShell from '@/components/AccountShell.vue'

const toast = useToastStore()
const addresses = ref<Address[]>([])
const loading   = ref(true)
const showForm  = ref(false)
const saving    = ref(false)
const error     = ref('')
const editingId = ref<string | null>(null)

const form = ref({
  contact_name:'', contact_phone:'', line1:'', line2:'',
  landmark:'', city:'', state:'', pincode:'', country: DEFAULT_COUNTRY, is_default: false,
})

function resetForm() {
  form.value = { contact_name:'', contact_phone:'', line1:'', line2:'', landmark:'', city:'', state:'', pincode:'', country: DEFAULT_COUNTRY, is_default:false }
  editingId.value = null
}

function openAdd() {
  resetForm()
  showForm.value = true
}

function openEdit(a: Address) {
  form.value = {
    contact_name: a.contact_name || '',
    contact_phone: a.contact_phone || '',
    line1: a.line1 || '',
    line2: a.line2 || '',
    landmark: a.landmark || '',
    city: a.city || '',
    state: a.state || '',
    pincode: a.pincode || '',
    country: a.country || DEFAULT_COUNTRY,
    is_default: a.is_default || false,
  }
  editingId.value = a.id
  showForm.value = true
}

function cancelForm() {
  showForm.value = false
  resetForm()
  error.value = ''
}

async function load() {
  loading.value = true
  try { addresses.value = (await customer.addresses()) || [] }
  catch (e) { toast.error(extractApiError(e)) }
  finally { loading.value = false }
}

function validate(): string | null {
  if (!form.value.contact_name.trim()) return 'Please enter the full name.'
  if (!form.value.line1.trim()) return 'Please enter address line 1.'
  if (!form.value.city.trim()) return 'Please enter the city.'
  if (!/^\d{6}$/.test(form.value.pincode.trim())) return 'Please enter a valid 6-digit pincode.'
  return null
}

async function save() {
  const v = validate()
  if (v) { error.value = v; return }
  saving.value = true
  error.value  = ''
  try {
    await customer.addAddress({ ...form.value, label: 'Home', address_type: 'home' })
    if (editingId.value) {
      try { await customer.deleteAddress(editingId.value) } catch { /* ignore */ }
    }
    await load()
    toast.success(editingId.value ? 'Address updated' : 'Address added')
    showForm.value = false
    resetForm()
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    saving.value = false
  }
}

async function setDefault(id: string) {
  try {
    await customer.setDefaultAddress(id)
    await load()
    toast.success('Default address updated')
  } catch (e) {
    toast.error(extractApiError(e))
  }
}

async function remove(id: string) {
  if (!confirm('Delete this address?')) return
  try {
    await customer.deleteAddress(id)
    await load()
    toast.success('Address removed')
  } catch (e) {
    toast.error(extractApiError(e))
  }
}

onMounted(load)
</script>

<template>
  <AccountShell title="Addresses" subtitle="Where we deliver your orders">
    <template #action>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-full bg-ink px-3.5 py-2 text-xs font-semibold text-white transition-opacity hover:opacity-90"
        @click="openAdd"
      >
        <Plus :size="14" /> Add
      </button>
    </template>

    <div v-if="showForm" class="mb-5 space-y-4 rounded-2xl border border-stone-200 bg-white p-5 shadow-sm">
      <h2 class="text-sm font-semibold text-ink">{{ editingId ? 'Edit address' : 'New address' }}</h2>
      <div class="grid gap-3 sm:grid-cols-2">
        <div>
          <label class="label">Full Name</label>
          <input v-model="form.contact_name" class="input" placeholder="e.g. Rahul Sharma" required />
        </div>
        <div>
          <label class="label">Phone</label>
          <input v-model="form.contact_phone" class="input" type="tel" inputmode="numeric" maxlength="10" placeholder="10-digit mobile" required />
        </div>
        <div class="sm:col-span-2">
          <label class="label">Flat / House no, Building, Area</label>
          <input v-model="form.line1" class="input" placeholder="House/flat no, building, street" required />
        </div>
        <div class="sm:col-span-2">
          <label class="label">Area / Locality <span class="text-stone-400">(optional)</span></label>
          <input v-model="form.line2" class="input" placeholder="Colony, sector, locality" />
        </div>
        <div class="sm:col-span-2">
          <label class="label">Landmark <span class="text-stone-400">(optional)</span></label>
          <input v-model="form.landmark" class="input" placeholder="Near school, temple, landmark…" />
        </div>
        <div>
          <label class="label">Pincode</label>
          <input v-model="form.pincode" class="input" inputmode="numeric" maxlength="6" placeholder="6-digit pincode" required />
        </div>
        <div>
          <label class="label">City</label>
          <input v-model="form.city" class="input" placeholder="City / town" required />
        </div>
        <div>
          <label class="label">State</label>
          <select v-model="form.state" class="select" required>
            <option value="" disabled>Select state</option>
            <option v-for="s in INDIA_STATES" :key="s" :value="s">{{ s }}</option>
          </select>
        </div>
        <div>
          <label class="label">Country</label>
          <input :value="form.country" class="input bg-stone-50 text-stone-500" disabled />
        </div>
      </div>
      <label class="flex cursor-pointer items-center gap-2 text-sm">
        <input v-model="form.is_default" type="checkbox" class="accent-ink" />
        Set as default
      </label>
      <p v-if="error" class="text-sm text-red-600">{{ error }}</p>
      <div class="flex gap-3">
        <button type="button" class="btn-ghost" @click="cancelForm">Cancel</button>
        <button type="button" class="btn-primary" :disabled="saving" @click="save">
          {{ saving ? 'Saving…' : (editingId ? 'Update address' : 'Save address') }}
        </button>
      </div>
    </div>

    <div v-if="loading" class="space-y-3">
      <div v-for="i in 2" :key="i" class="skeleton h-28 w-full rounded-2xl" />
    </div>

    <div v-else-if="!addresses.length && !showForm" class="flex flex-col items-center justify-center rounded-2xl border border-dashed border-stone-200 bg-white py-14 text-center">
      <span class="mb-3 flex h-14 w-14 items-center justify-center rounded-2xl bg-emerald-50 text-emerald-600">
        <MapPin :size="26" />
      </span>
      <p class="text-sm font-semibold text-ink">No saved addresses</p>
      <p class="mt-1 max-w-xs text-xs text-stone-500">Add a delivery address for faster checkout.</p>
      <button type="button" class="btn-primary btn-sm mt-5" @click="openAdd">Add your first address</button>
    </div>

    <div v-else class="space-y-3">
      <div
        v-for="a in addresses"
        :key="a.id"
        class="rounded-2xl border border-stone-200 bg-white p-4 shadow-[0_1px_0_rgba(0,0,0,0.03)] transition-shadow hover:shadow-sm"
        :class="a.is_default ? 'ring-1 ring-emerald-200' : ''"
      >
        <div class="flex items-start gap-3">
          <span class="mt-0.5 flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-emerald-50 text-emerald-700">
            <Home :size="18" />
          </span>
          <div class="min-w-0 flex-1">
            <div class="mb-1 flex flex-wrap items-center gap-2">
              <span class="text-sm font-semibold text-ink">{{ a.contact_name }}</span>
              <span v-if="a.is_default" class="rounded-full bg-emerald-50 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-emerald-700">Default</span>
            </div>
            <p class="text-sm text-stone-600">{{ a.contact_phone }}</p>
            <p class="mt-1 text-sm leading-relaxed text-stone-600">
              {{ a.line1 }}<span v-if="a.line2">, {{ a.line2 }}</span><br />
              {{ a.city }}, {{ a.state }} – {{ a.pincode }}
            </p>
            <div class="mt-3 flex flex-wrap items-center gap-2">
              <button
                v-if="!a.is_default"
                type="button"
                class="inline-flex items-center gap-1 rounded-full border border-stone-200 px-2.5 py-1 text-xs font-medium text-stone-600 hover:border-ink hover:text-ink"
                @click="setDefault(a.id)"
              >
                <Star :size="12" /> Set default
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded-full border border-stone-200 px-2.5 py-1 text-xs font-medium text-stone-600 hover:border-ink hover:text-ink"
                @click="openEdit(a)"
              >
                <Pencil :size="12" /> Edit
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded-full border border-red-100 px-2.5 py-1 text-xs font-medium text-red-500 hover:bg-red-50"
                @click="remove(a.id)"
              >
                <Trash2 :size="12" /> Delete
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AccountShell>
</template>
