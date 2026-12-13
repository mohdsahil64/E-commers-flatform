<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import {
  User, Mail, Phone, ShieldCheck, Check, Package, MapPin,
  Heart, RotateCcw, Bell, HelpCircle, Pencil, ChevronRight,
  Settings as SettingsIcon, Users, X, Plus, Trash2, Star, LogOut,
} from 'lucide-vue-next'
import type { CustomerProfile, Address } from '@zolido/types'
import { customer } from '@/api'
import { extractApiError, BRAND } from '@zolido/shared'
import { useAuthStore } from '@/stores/auth'
import { useCartStore } from '@/stores/cart'
import { useWishlistStore } from '@/stores/wishlist'
import { useToastStore } from '@/stores/toast'

const router = useRouter()
const auth = useAuthStore()
const cart = useCartStore()
const wishlist = useWishlistStore()
const toast = useToastStore()

const profile  = ref<CustomerProfile | null>(null)
const loading  = ref(true)
const saving   = ref(false)
const error    = ref('')

const orderCount = ref<number | null>(null)
const wishlistCount = computed(() => wishlist.count)

const editingName = ref(false)
const form = ref({ display_name: '' })

function startNameEdit() {
  form.value.display_name = profile.value?.display_name || ''
  editingName.value = true
}
function cancelNameEdit() {
  form.value.display_name = profile.value?.display_name || ''
  editingName.value = false
}

const emailStep   = ref<'idle' | 'code'>('idle')
const emailInput  = ref('')
const emailCode   = ref('')
const emailBusy   = ref(false)
const emailError  = ref('')
const emailNotice = ref('')
const editingEmail = ref(false)

const manageOpen = ref(false)

const addresses = ref<Address[]>([])
const addressesLoading = ref(false)
const addrBusy = ref('')
const showAddrForm = ref(false)
const addrForm = ref<Partial<Address>>({
  label: 'Home', contact_name: '', contact_phone: '',
  line1: '', line2: '', city: '', state: '', pincode: '', country: 'India',
})
function resetAddrForm() {
  addrForm.value = {
    label: 'Home', contact_name: '', contact_phone: '',
    line1: '', line2: '', city: '', state: '', pincode: '', country: 'India',
  }
  showAddrForm.value = false
}
async function loadAddresses() {
  addressesLoading.value = true
  try { addresses.value = await customer.addresses() }
  catch { addresses.value = [] }
  finally { addressesLoading.value = false }
}
async function saveAddress() {
  const f = addrForm.value
  if (!f.contact_name || !f.contact_phone || !f.line1 || !f.city || !f.state || !f.pincode) {
    toast.error('Please fill name, phone, address, city, state and pincode.'); return
  }
  addrBusy.value = 'new'
  try {
    await customer.addAddress(f)
    toast.success('Address saved')
    resetAddrForm()
    await loadAddresses()
  } catch (e) { toast.error(extractApiError(e)) } finally { addrBusy.value = '' }
}
async function makeDefault(id: string) {
  addrBusy.value = id
  try { await customer.setDefaultAddress(id); await loadAddresses() }
  catch (e) { toast.error(extractApiError(e)) } finally { addrBusy.value = '' }
}
async function removeAddress(id: string) {
  addrBusy.value = id
  try { await customer.deleteAddress(id); await loadAddresses() }
  catch (e) { toast.error(extractApiError(e)) } finally { addrBusy.value = '' }
}

function openManage() {
  manageOpen.value = true
  if (!addresses.value.length) loadAddresses()
}
function closeManage() {
  manageOpen.value = false
  editingName.value = false
  editingEmail.value = false
  resetAddrForm()
}

const currentEmail = computed(() => profile.value?.email || '')
const hasEmail = computed(() => !!currentEmail.value)
const emailValid = computed(() => /^\S+@\S+\.\S+$/.test(emailInput.value.trim()))
const codeValid  = computed(() => emailCode.value.replace(/\D/g, '').length === 6)

const initials = computed(() => {
  const n = (profile.value?.display_name || '').trim()
  if (!n) return 'Z'
  const parts = n.split(/\s+/).filter(Boolean)
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase()
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase()
})

const navRows = computed(() => [
  { to: '/orders',        label: 'Orders',              icon: Package,    tint: 'bg-sky-50 text-sky-700',       hint: orderCount.value != null ? `${orderCount.value} order${orderCount.value === 1 ? '' : 's'}` : 'Track & manage your orders' },
  { to: '/wishlist',      label: 'Wishlist',            icon: Heart,      tint: 'bg-rose-50 text-rose-600',     hint: wishlistCount.value ? `${wishlistCount.value} saved style${wishlistCount.value === 1 ? '' : 's'}` : 'Your most loved styles' },
  { to: '/addresses',     label: 'Addresses',           icon: MapPin,     tint: 'bg-emerald-50 text-emerald-700', hint: 'Delivery locations' },
  { to: '/returns',       label: 'Returns & Exchanges', icon: RotateCcw,  tint: 'bg-amber-50 text-amber-700',   hint: 'Requests, exchanges & refunds' },
  { to: '/notifications', label: 'Notifications',       icon: Bell,       tint: 'bg-violet-50 text-violet-700', hint: 'Updates & alerts' },
  { to: '/support',       label: 'Help Center',         icon: HelpCircle, tint: 'bg-stone-100 text-stone-700',  hint: 'FAQs & contact support' },
  { to: '/team',          label: 'Team & Management',   icon: Users,      tint: 'bg-indigo-50 text-indigo-700', hint: 'Meet the people behind ZOLIDO' },
])

const legalLinks = [
  { to: '/about',    label: 'About Us' },
  { to: '/terms',    label: 'Terms' },
  { to: '/privacy',  label: 'Privacy' },
  { to: '/refund',   label: 'Refunds' },
  { to: '/shipping', label: 'Shipping' },
  { to: '/contact',  label: 'Contact' },
]

onMounted(async () => {
  try {
    profile.value = await customer.profile()
    form.value.display_name = profile.value?.display_name || ''
    customer.orders().then(r => { orderCount.value = r.meta?.total ?? (r.data?.length || 0) }).catch(() => {})
    wishlist.refresh().catch(() => {})
  } finally {
    loading.value = false
  }
})

async function save() {
  saving.value  = true
  error.value   = ''
  try {
    await customer.updateProfile({ display_name: form.value.display_name })
    profile.value = await customer.profile()
    editingName.value = false
    toast.success('Profile updated')
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    saving.value = false
  }
}

function startEmailChange() {
  emailStep.value = 'idle'
  emailInput.value = ''
  emailCode.value = ''
  emailError.value = ''
  emailNotice.value = ''
  editingEmail.value = true
}

async function sendEmailCode() {
  emailError.value = ''
  emailNotice.value = ''
  if (!emailValid.value) { emailError.value = 'Enter a valid email address.'; return }
  emailBusy.value = true
  try {
    await customer.requestEmailChange(emailInput.value.trim())
    emailStep.value = 'code'
    emailNotice.value = `We sent a 6-digit code to ${emailInput.value.trim()}.`
  } catch (e) {
    emailError.value = extractApiError(e)
  } finally {
    emailBusy.value = false
  }
}

async function confirmEmailCode() {
  emailError.value = ''
  if (!codeValid.value) { emailError.value = 'Enter the 6-digit code.'; return }
  emailBusy.value = true
  try {
    await customer.confirmEmailChange(emailInput.value.trim(), emailCode.value)
    profile.value = await customer.profile()
    editingEmail.value = false
    emailStep.value = 'idle'
    toast.success('Email verified')
  } catch (e) {
    emailError.value = extractApiError(e)
  } finally {
    emailBusy.value = false
  }
}

function onCodeInput(e: Event) {
  const el = e.target as HTMLInputElement
  emailCode.value = el.value.replace(/\D/g, '').slice(0, 6)
}

async function logout() {
  await auth.logout()
  cart.items = []
  wishlist.server = []
  toast.success('Signed out')
  router.push('/')
}
</script>

<template>
  <div class="mx-auto max-w-2xl pb-8">
    <h1 class="mb-4 text-lg font-semibold text-ink">Profile</h1>

    <div v-if="loading" class="space-y-3">
      <div class="skeleton h-24 w-full rounded-xl" />
      <div v-for="i in 5" :key="i" class="skeleton h-14 w-full rounded-xl" />
    </div>

    <template v-else>
      <!-- Identity card -->
      <div class="rounded-xl border border-stone-200 bg-white p-4">
        <div class="flex items-center gap-3.5">
          <div class="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-stone-100 text-sm font-semibold text-ink">
            {{ initials }}
          </div>
          <div class="min-w-0 flex-1">
            <div v-if="editingName" class="flex flex-wrap items-center gap-2">
              <input
                v-model="form.display_name"
                class="input h-9 min-w-0 flex-1 py-1"
                placeholder="Your name"
                @keyup.enter="save"
              />
              <button class="btn-primary btn-sm shrink-0" :disabled="saving" @click="save">{{ saving ? '…' : 'Save' }}</button>
              <button class="btn-ghost btn-sm shrink-0" @click="cancelNameEdit">Cancel</button>
            </div>
            <div v-else class="flex items-center gap-2">
              <p class="truncate text-base font-semibold text-ink">{{ profile?.display_name || 'Add your name' }}</p>
              <button type="button" class="shrink-0 text-stone-400 hover:text-ink" aria-label="Edit name" @click="startNameEdit">
                <Pencil :size="14" />
              </button>
            </div>
            <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-0.5 text-sm text-stone-500">
              <span class="inline-flex items-center gap-1.5">
                <Phone :size="13" /> {{ profile?.phone }}
                <ShieldCheck :size="13" class="text-emerald-600" />
              </span>
              <span v-if="hasEmail" class="inline-flex min-w-0 items-center gap-1.5 truncate">
                <Mail :size="13" /> {{ currentEmail }}
              </span>
            </p>
          </div>
        </div>

        <div class="mt-4 grid grid-cols-3 gap-2 border-t border-stone-100 pt-3">
          <RouterLink to="/orders" class="rounded-lg bg-stone-50 px-2 py-2.5 text-center transition-colors hover:bg-stone-100">
            <p class="text-base font-semibold text-ink">{{ orderCount ?? '—' }}</p>
            <p class="text-[11px] text-stone-500">Orders</p>
          </RouterLink>
          <RouterLink to="/wishlist" class="rounded-lg bg-stone-50 px-2 py-2.5 text-center transition-colors hover:bg-stone-100">
            <p class="text-base font-semibold text-ink">{{ wishlistCount }}</p>
            <p class="text-[11px] text-stone-500">Wishlist</p>
          </RouterLink>
          <button type="button" class="rounded-lg bg-stone-50 px-2 py-2.5 text-center transition-colors hover:bg-stone-100" @click="openManage">
            <p class="text-base font-semibold text-ink">Edit</p>
            <p class="text-[11px] text-stone-500">Account</p>
          </button>
        </div>
      </div>

      <p v-if="error" class="mt-2 text-sm text-red-600">{{ error }}</p>

      <!-- Nav list -->
      <div class="mt-4 overflow-hidden rounded-xl border border-stone-200 bg-white">
        <button
          type="button"
          class="flex w-full items-center gap-3 px-3.5 py-3 text-left transition-colors hover:bg-stone-50"
          @click="openManage"
        >
          <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-stone-100 text-stone-700">
            <SettingsIcon :size="17" />
          </span>
          <span class="min-w-0 flex-1">
            <span class="block text-sm font-semibold text-ink">Manage Account</span>
            <span class="block text-xs text-stone-500">Name, email &amp; addresses</span>
          </span>
          <ChevronRight :size="16" class="shrink-0 text-stone-300" />
        </button>

        <RouterLink
          v-for="r in navRows"
          :key="r.to"
          :to="r.to"
          class="flex items-center gap-3 border-t border-stone-100 px-3.5 py-3 transition-colors hover:bg-stone-50"
        >
          <span :class="['flex h-9 w-9 shrink-0 items-center justify-center rounded-lg', r.tint]">
            <component :is="r.icon" :size="17" />
          </span>
          <span class="min-w-0 flex-1">
            <span class="block text-sm font-semibold text-ink">{{ r.label }}</span>
            <span class="block truncate text-xs text-stone-500">{{ r.hint }}</span>
          </span>
          <ChevronRight :size="16" class="shrink-0 text-stone-300" />
        </RouterLink>
      </div>

      <div class="mt-4 rounded-xl bg-stone-50 px-4 py-3.5">
        <p class="mb-2.5 text-[10px] font-semibold uppercase tracking-wide text-stone-400">More from {{ BRAND }}</p>
        <div class="flex flex-wrap gap-x-4 gap-y-2">
          <RouterLink
            v-for="l in legalLinks"
            :key="l.label"
            :to="l.to"
            class="text-xs font-medium text-stone-500 hover:text-ink"
          >
            {{ l.label }}
          </RouterLink>
        </div>
      </div>

      <button
        type="button"
        class="mt-4 flex w-full items-center justify-center gap-2 rounded-xl border border-red-200 bg-white py-3 text-sm font-semibold text-accent hover:bg-red-50"
        @click="logout"
      >
        <LogOut :size="15" /> Log out
      </button>
    </template>

    <!-- Manage Account sheet -->
    <transition name="fade">
      <div v-if="manageOpen" class="fixed inset-0 z-50 flex items-end justify-center bg-black/45 p-0 sm:items-center sm:p-4" @click.self="closeManage">
        <div class="flex max-h-[92vh] w-full max-w-md flex-col rounded-t-2xl bg-white shadow-xl sm:rounded-2xl">
          <div class="flex items-center justify-between border-b border-stone-100 px-5 py-4">
            <h3 class="flex items-center gap-2 text-base font-semibold text-ink">
              <SettingsIcon :size="18" class="text-stone-500" /> Manage Account
            </h3>
            <button type="button" class="rounded-full p-1.5 text-stone-400 hover:bg-stone-50 hover:text-ink" aria-label="Close" @click="closeManage"><X :size="18" /></button>
          </div>

          <div class="flex-1 space-y-5 overflow-y-auto px-5 py-4">
            <div>
              <p class="mb-1.5 text-xs font-semibold uppercase tracking-wide text-stone-400">Name</p>
              <div v-if="editingName" class="flex items-center gap-2">
                <input v-model="form.display_name" class="input h-9 py-1" placeholder="Your name" @keyup.enter="save" />
                <button class="btn-primary btn-sm shrink-0" :disabled="saving" @click="save">{{ saving ? '…' : 'Save' }}</button>
                <button class="btn-ghost btn-sm shrink-0" @click="cancelNameEdit">Cancel</button>
              </div>
              <div v-else class="flex items-center justify-between rounded-xl border border-stone-200 px-3 py-2.5">
                <span class="flex items-center gap-2 text-sm text-ink"><User :size="15" class="text-stone-400" /> {{ profile?.display_name || 'Add your name' }}</span>
                <button class="shrink-0 text-sm font-medium text-accent" @click="startNameEdit">Edit</button>
              </div>
            </div>

            <div>
              <div class="mb-1.5 flex items-center justify-between">
                <p class="text-xs font-semibold uppercase tracking-wide text-stone-400">Email</p>
                <span v-if="hasEmail" class="inline-flex items-center gap-1 text-xs text-emerald-600"><Check :size="13" /> Verified</span>
              </div>

              <div v-if="hasEmail && !editingEmail" class="flex items-center justify-between rounded-xl border border-stone-200 px-3 py-2.5">
                <span class="flex items-center gap-2 truncate text-sm text-ink"><Mail :size="15" class="shrink-0 text-stone-400" /> {{ currentEmail }}</span>
                <button class="shrink-0 text-sm font-medium text-accent" @click="startEmailChange">Change</button>
              </div>
              <button v-if="!hasEmail && !editingEmail" type="button" class="btn-ghost btn-sm" @click="startEmailChange"><Mail :size="14" /> Add Email</button>

              <div v-if="editingEmail" class="space-y-3 rounded-xl border border-stone-200 bg-stone-50/60 p-4">
                <template v-if="emailStep === 'idle'">
                  <label class="label">New Email</label>
                  <div class="relative">
                    <Mail class="absolute left-3 top-1/2 -translate-y-1/2 text-stone-400" :size="15" />
                    <input v-model="emailInput" type="email" class="input pl-9" placeholder="you@example.com" autocomplete="email" />
                  </div>
                  <div class="flex gap-2">
                    <button class="btn-primary btn-sm" :disabled="emailBusy || !emailValid" @click="sendEmailCode">{{ emailBusy ? 'Sending…' : 'Send Code' }}</button>
                    <button class="btn-ghost btn-sm" @click="editingEmail = false">Cancel</button>
                  </div>
                </template>
                <template v-else>
                  <p class="text-xs text-stone-500">{{ emailNotice }}</p>
                  <label class="label">Verification Code</label>
                  <input :value="emailCode" type="text" inputmode="numeric" maxlength="6" class="input text-center font-semibold tracking-[0.4em]" placeholder="······" @input="onCodeInput" />
                  <p class="field-hint">For testing use code <span class="font-medium">123456</span>.</p>
                  <div class="flex gap-2">
                    <button class="btn-primary btn-sm" :disabled="emailBusy || !codeValid" @click="confirmEmailCode">{{ emailBusy ? 'Verifying…' : 'Verify & Save' }}</button>
                    <button class="btn-ghost btn-sm" @click="emailStep = 'idle'">Back</button>
                  </div>
                </template>
                <p v-if="emailError" class="text-sm text-red-600">{{ emailError }}</p>
              </div>
            </div>

            <div>
              <div class="mb-1.5 flex items-center justify-between">
                <p class="text-xs font-semibold uppercase tracking-wide text-stone-400">Addresses</p>
                <div class="flex items-center gap-3">
                  <RouterLink to="/addresses" class="text-xs font-medium text-stone-500 hover:text-ink" @click="closeManage">View all</RouterLink>
                  <button v-if="!showAddrForm" type="button" class="inline-flex items-center gap-1 text-sm font-medium text-accent hover:text-accent-dark" @click="showAddrForm = true"><Plus :size="14" /> Add</button>
                </div>
              </div>

              <div v-if="addressesLoading" class="space-y-2">
                <div v-for="i in 2" :key="i" class="skeleton h-16 w-full rounded-lg" />
              </div>

              <div v-else class="space-y-2">
                <div v-for="a in addresses" :key="a.id" class="rounded-xl border border-stone-200 p-3">
                  <div class="flex items-start justify-between gap-2">
                    <div class="min-w-0">
                      <p class="flex items-center gap-1.5 text-sm font-medium text-ink">
                        <MapPin :size="13" class="text-stone-400" /> {{ a.label || 'Address' }}
                        <span v-if="a.is_default" class="rounded-full bg-accent-soft px-1.5 py-0.5 text-[10px] font-semibold text-accent">Default</span>
                      </p>
                      <p class="mt-0.5 text-xs text-stone-600">{{ a.contact_name }} · {{ a.contact_phone }}</p>
                      <p class="mt-0.5 text-xs text-stone-500">{{ a.line1 }}<span v-if="a.line2">, {{ a.line2 }}</span>, {{ a.city }}, {{ a.state }} – {{ a.pincode }}</p>
                    </div>
                  </div>
                  <div class="mt-2 flex items-center gap-3">
                    <button v-if="!a.is_default" type="button" class="inline-flex items-center gap-1 text-xs font-medium text-stone-500 hover:text-ink" :disabled="addrBusy === a.id" @click="makeDefault(a.id)"><Star :size="12" /> Set default</button>
                    <button type="button" class="inline-flex items-center gap-1 text-xs font-medium text-red-500 hover:text-red-600" :disabled="addrBusy === a.id" @click="removeAddress(a.id)"><Trash2 :size="12" /> Remove</button>
                  </div>
                </div>
                <p v-if="!addresses.length && !showAddrForm" class="rounded-xl border border-dashed border-stone-200 py-4 text-center text-xs text-stone-400">No saved addresses yet.</p>
              </div>

              <div v-if="showAddrForm" class="mt-2 space-y-2.5 rounded-xl border border-stone-200 bg-stone-50/60 p-3">
                <input v-model="addrForm.label" class="input" placeholder="Label (Home / Work)" />
                <div class="flex gap-2">
                  <input v-model="addrForm.contact_name" class="input" placeholder="Full name" />
                  <input v-model="addrForm.contact_phone" class="input" inputmode="numeric" placeholder="Phone" />
                </div>
                <input v-model="addrForm.line1" class="input" placeholder="House no, building, street" />
                <input v-model="addrForm.line2" class="input" placeholder="Area, landmark (optional)" />
                <div class="flex gap-2">
                  <input v-model="addrForm.city" class="input" placeholder="City" />
                  <input v-model="addrForm.state" class="input" placeholder="State" />
                  <input v-model="addrForm.pincode" class="input" inputmode="numeric" placeholder="Pincode" />
                </div>
                <div class="flex gap-2">
                  <button type="button" class="btn-ghost btn-sm flex-1" @click="resetAddrForm">Cancel</button>
                  <button type="button" class="btn-primary btn-sm flex-1" :disabled="addrBusy === 'new'" @click="saveAddress">{{ addrBusy === 'new' ? 'Saving…' : 'Save address' }}</button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </transition>
  </div>
</template>

<style scoped>
.fade-enter-active, .fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
