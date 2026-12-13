<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { MapPin, Plus, ChevronDown, X, Check, ChevronLeft } from 'lucide-vue-next'
import type { Address } from '@zolido/types'
import { customer } from '@/api'
import { extractApiError } from '@zolido/shared'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import { INDIA_STATES, DEFAULT_COUNTRY } from '@/constants/india'

const auth  = useAuthStore()
const toast = useToastStore()
const router = useRouter()

const addresses   = ref<Address[]>([])
const addrLoading = ref(false)
const selectingId = ref('')

const defaultAddress = computed<Address | null>(() => {
  if (!addresses.value.length) return null
  return addresses.value.find(a => a.is_default) || addresses.value[0]
})

const addressLine = computed(() => formatLine(defaultAddress.value))

const deliverName = computed(() => {
  const a = defaultAddress.value
  if (!a) return ''
  return (a.contact_name || '').trim() || 'you'
})

const deliverPlace = computed(() => {
  const a = defaultAddress.value
  if (!a) return ''
  const city = a.city?.trim() || ''
  const pin = a.pincode?.trim() || ''
  if (city && pin) return `${city} ${pin}`
  if (city || pin) return [city, pin].filter(Boolean).join(' ')
  return addressLine.value
})

function formatLine(a: Address | null | undefined) {
  if (!a) return ''
  return [a.line1, a.line2, a.landmark, a.city, a.state, a.pincode]
    .filter(Boolean).join(', ')
}

async function loadAddresses() {
  if (!auth.isAuthenticated) { addresses.value = []; return }
  addrLoading.value = true
  try {
    addresses.value = (await customer.addresses()) || []
  } catch {
    addresses.value = []
  } finally {
    addrLoading.value = false
  }
}

const showModal = ref(false)
const modalMode = ref<'pick' | 'add'>('pick')
const savingAddr = ref(false)
const addrError  = ref('')
const newAddr = ref({
  contact_name: '', contact_phone: '', line1: '', line2: '',
  landmark: '', city: '', state: '', pincode: '', country: DEFAULT_COUNTRY, is_default: true,
})

function resetNewAddr() {
  newAddr.value = {
    contact_name: '', contact_phone: '', line1: '', line2: '',
    landmark: '', city: '', state: '', pincode: '', country: DEFAULT_COUNTRY, is_default: true,
  }
  addrError.value = ''
}

function openSheet() {
  if (!auth.isAuthenticated) {
    toast.info('Please sign in to save a delivery address.')
    router.push('/login')
    return
  }
  addrError.value = ''
  if (addresses.value.length) {
    modalMode.value = 'pick'
  } else {
    modalMode.value = 'add'
    resetNewAddr()
  }
  showModal.value = true
  void loadAddresses()
}

function openAddForm() {
  resetNewAddr()
  modalMode.value = 'add'
}

function backToPick() {
  addrError.value = ''
  modalMode.value = addresses.value.length ? 'pick' : 'add'
}

function closeSheet() {
  showModal.value = false
  modalMode.value = 'pick'
  addrError.value = ''
}

async function selectAddress(a: Address) {
  if (a.is_default || selectingId.value) {
    closeSheet()
    return
  }
  selectingId.value = a.id
  addrError.value = ''
  try {
    await customer.setDefaultAddress(a.id)
    await loadAddresses()
    toast.success('Delivery address updated')
    closeSheet()
  } catch (e) {
    addrError.value = extractApiError(e)
  } finally {
    selectingId.value = ''
  }
}

async function saveNewAddr() {
  if (!newAddr.value.contact_name.trim()) { addrError.value = 'Please enter the full name.'; return }
  if (!newAddr.value.line1.trim())        { addrError.value = 'Please enter address line 1.'; return }
  if (!newAddr.value.city.trim())         { addrError.value = 'Please enter the city.'; return }
  if (!/^\d{6}$/.test(newAddr.value.pincode.trim())) { addrError.value = 'Please enter a valid 6-digit pincode.'; return }
  savingAddr.value = true
  addrError.value = ''
  try {
    await customer.addAddress({ ...newAddr.value, label: 'Home', address_type: 'home' })
    await loadAddresses()
    toast.success('Address added')
    closeSheet()
  } catch (e) {
    addrError.value = extractApiError(e)
  } finally {
    savingAddr.value = false
  }
}

onMounted(loadAddresses)
watch(() => auth.isAuthenticated, loadAddresses)
</script>

<template>
  <div class="border-t border-stone-100 bg-[#fff0f3]">
    <div class="mx-auto flex w-full max-w-7xl items-center gap-1.5 px-3 py-1 sm:px-6 lg:px-8">
      <button
        type="button"
        class="flex min-w-0 flex-1 items-center gap-1 text-left"
        @click="openSheet"
      >
        <MapPin :size="13" class="shrink-0 text-accent" stroke-width="2.25" />
        <span class="min-w-0 truncate text-[11px] leading-none text-stone-700">
          <template v-if="defaultAddress">
            <span class="font-semibold text-ink">Deliver to {{ deliverName }}</span>
            <span v-if="deliverPlace" class="text-stone-500"> · {{ deliverPlace }}</span>
          </template>
          <template v-else-if="!addrLoading">
            <span class="font-semibold text-ink">Deliver to</span>
            <span class="text-stone-500"> · Add address</span>
          </template>
          <template v-else>
            <span class="text-stone-400">Loading…</span>
          </template>
        </span>
        <ChevronDown :size="12" class="shrink-0 text-stone-400" />
      </button>
      <button
        type="button"
        class="inline-flex h-6 shrink-0 items-center gap-0.5 rounded-md border border-stone-200 bg-white px-1.5 text-[10px] font-semibold text-ink"
        @click="openSheet"
      >
        <Plus :size="10" class="text-accent" stroke-width="2.5" />
        {{ defaultAddress ? 'Change' : 'Add' }}
      </button>
    </div>
  </div>

  <Teleport to="body">
    <div
      v-if="showModal"
      class="fixed inset-0 z-[60] flex items-end justify-center bg-black/40 p-0 sm:items-center sm:p-4"
      @click.self="closeSheet"
    >
      <div class="flex max-h-[90vh] w-full flex-col overflow-hidden rounded-t-2xl bg-white sm:max-w-lg sm:rounded-2xl">
        <!-- Header -->
        <div class="flex items-center justify-between gap-2 border-b border-stone-200 p-4">
          <div class="flex min-w-0 items-center gap-2">
            <button
              v-if="modalMode === 'add' && addresses.length"
              type="button"
              class="rounded-md p-1 text-stone-500 hover:bg-stone-50 hover:text-ink"
              aria-label="Back"
              @click="backToPick"
            >
              <ChevronLeft :size="20" />
            </button>
            <h3 class="truncate text-base font-semibold text-ink">
              {{ modalMode === 'pick' ? 'Choose delivery address' : 'Add delivery address' }}
            </h3>
          </div>
          <button type="button" class="text-stone-400 hover:text-ink" aria-label="Close" @click="closeSheet">
            <X :size="20" />
          </button>
        </div>

        <!-- Pick saved address -->
        <div v-if="modalMode === 'pick'" class="flex-1 overflow-y-auto p-3 sm:p-4">
          <p v-if="addrLoading && !addresses.length" class="py-8 text-center text-sm text-stone-400">Loading…</p>
          <ul v-else class="space-y-2">
            <li v-for="a in addresses" :key="a.id">
              <button
                type="button"
                class="flex w-full items-start gap-3 rounded-xl border p-3 text-left transition-colors"
                :class="a.is_default
                  ? 'border-accent bg-accent-soft/30'
                  : 'border-stone-200 hover:border-stone-300 hover:bg-stone-50'"
                :disabled="!!selectingId"
                @click="selectAddress(a)"
              >
                <span
                  class="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full border"
                  :class="a.is_default ? 'border-accent bg-accent text-white' : 'border-stone-300'"
                >
                  <Check v-if="a.is_default" :size="12" stroke-width="3" />
                </span>
                <span class="min-w-0 flex-1">
                  <span class="flex flex-wrap items-center gap-2">
                    <span class="text-sm font-semibold text-ink">{{ a.contact_name || 'Address' }}</span>
                    <span v-if="a.is_default" class="rounded bg-accent/10 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-accent">Default</span>
                  </span>
                  <span class="mt-0.5 block text-xs leading-relaxed text-stone-500">{{ formatLine(a) }}</span>
                  <span v-if="a.contact_phone" class="mt-0.5 block text-[11px] text-stone-400">{{ a.contact_phone }}</span>
                </span>
                <span v-if="selectingId === a.id" class="shrink-0 text-[11px] text-stone-400">Saving…</span>
              </button>
            </li>
          </ul>
          <p v-if="addrError" class="mt-3 text-sm text-red-600">{{ addrError }}</p>
        </div>

        <!-- Add new form -->
        <div v-else class="flex-1 overflow-y-auto p-4">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="label">Full name</label>
              <input v-model="newAddr.contact_name" class="input" placeholder="e.g. Rahul Sharma" />
            </div>
            <div>
              <label class="label">Phone</label>
              <input v-model="newAddr.contact_phone" class="input" type="tel" inputmode="numeric" maxlength="10" placeholder="10-digit mobile" />
            </div>
            <div class="sm:col-span-2">
              <label class="label">Flat / House no, Building, Area</label>
              <input v-model="newAddr.line1" class="input" placeholder="House/flat no, building, street" />
            </div>
            <div class="sm:col-span-2">
              <label class="label">Area / Locality <span class="text-stone-400">(optional)</span></label>
              <input v-model="newAddr.line2" class="input" placeholder="Colony, sector, locality" />
            </div>
            <div class="sm:col-span-2">
              <label class="label">Landmark <span class="text-stone-400">(optional)</span></label>
              <input v-model="newAddr.landmark" class="input" placeholder="Near school, temple, landmark…" />
            </div>
            <div>
              <label class="label">Pincode</label>
              <input v-model="newAddr.pincode" class="input" inputmode="numeric" maxlength="6" placeholder="6-digit pincode" />
            </div>
            <div>
              <label class="label">City</label>
              <input v-model="newAddr.city" class="input" placeholder="City / town" />
            </div>
            <div>
              <label class="label">State</label>
              <select v-model="newAddr.state" class="select">
                <option value="" disabled>Select state</option>
                <option v-for="s in INDIA_STATES" :key="s" :value="s">{{ s }}</option>
              </select>
            </div>
            <div>
              <label class="label">Country</label>
              <input :value="newAddr.country" class="input bg-stone-50 text-stone-500" disabled />
            </div>
          </div>
          <label class="mt-3 flex cursor-pointer items-center gap-2 text-sm">
            <input v-model="newAddr.is_default" type="checkbox" class="accent-ink" />
            Set as default address
          </label>
          <p v-if="addrError" class="mt-2 text-sm text-red-600">{{ addrError }}</p>
        </div>

        <!-- Footer -->
        <div class="flex gap-3 border-t border-stone-200 p-4">
          <template v-if="modalMode === 'pick'">
            <button type="button" class="btn-ghost flex-1" @click="closeSheet">Close</button>
            <button type="button" class="btn-primary flex-1" @click="openAddForm">
              <Plus :size="15" /> Add new
            </button>
          </template>
          <template v-else>
            <button type="button" class="btn-ghost flex-1" :disabled="savingAddr" @click="addresses.length ? backToPick() : closeSheet()">
              {{ addresses.length ? 'Back' : 'Cancel' }}
            </button>
            <button type="button" class="btn-primary flex-1" :disabled="savingAddr" @click="saveNewAddr">
              {{ savingAddr ? 'Saving…' : 'Save address' }}
            </button>
          </template>
        </div>
      </div>
    </div>
  </Teleport>
</template>
