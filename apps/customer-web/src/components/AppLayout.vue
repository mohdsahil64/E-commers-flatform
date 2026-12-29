<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, useRouter, useRoute } from 'vue-router'
import {
  Search, Heart, ShoppingBag, User, Bell, ChevronDown, Camera, X,
  LogOut, Package, MapPin, RotateCcw, HelpCircle, House, LayoutGrid, CircleUser,
} from 'lucide-vue-next'
import type { Category, ListingCard, Gender } from '@zolido/types'
import { pub, MEDIA_BASE } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useCartStore } from '@/stores/cart'
import { useWishlistStore } from '@/stores/wishlist'
import { useUiStore } from '@/stores/ui'
import { BRAND, BUSINESS, resolveMediaUrl } from '@zolido/shared'
import Toaster from '@/components/Toaster.vue'
import BrandLogo from '@/components/BrandLogo.vue'
import CartDrawer from '@/components/CartDrawer.vue'
import DeliveryAddressBar from '@/components/DeliveryAddressBar.vue'

const store = useAuthStore()
const cart = useCartStore()
const wishlist = useWishlistStore()
const ui = useUiStore()
const router = useRouter()
const route = useRoute()

const profileOpen = ref(false)
const taxonomy = ref<Category[]>([])
const departments = ref<Gender[]>([])
const headerNavigation = ref<Array<{id:string;label:string;type:string;target:string;visible:boolean;sort_order:number}>>([])
const footerContent = ref<any>(null)
const defaultFooterContent = {
  tagline: 'A premium multi-vendor fashion & lifestyle marketplace.',
  groups: [
    {id:'support',title:'Customer Support',links:[{label:'Help Centre',url:'/support'},{label:'Track Order',url:'/orders'},{label:'Returns & Exchanges',url:'/returns'},{label:'Shipping Info',url:'/shipping'}]},
    {id:'company',title:'Company',links:[{label:'About Us',url:'/about'},{label:'Contact',url:'/contact'},{label:'Privacy Policy',url:'/privacy'},{label:'Terms & Conditions',url:'/terms'},{label:'Cancellation & Refund',url:'/refund'}]},
    {id:'shop',title:'Shop',links:[{label:'Men',url:'/men'},{label:'Women',url:'/women'},{label:'New Arrivals',url:'/collections/new-arrivals'},{label:'Collections',url:'/collections'},{label:'Boys',url:'/boys'},{label:'Girls',url:'/girls'},{label:'ZOLIDO Seller Register',url:'/seller/register'}]},
  ],
  bottom_links:[{label:'Privacy Policy',url:'/privacy'},{label:'Terms & Conditions',url:'/terms'},{label:'Cancellation & Refund',url:'/refund'},{label:'Shipping',url:'/shipping'},{label:'Cookie Policy',url:'/cookies'}],
}

const activeMegaMenu = ref('')
let megaMenuCloseTimer: ReturnType<typeof setTimeout> | undefined
const headerQuery = ref('')
const headerSuggestions = ref<ListingCard[]>([])
const searchMode = ref(false)
const headerSuggestLoading = ref(false)
const headerSearchInput = ref<HTMLInputElement | null>(null)
const siteHeader = ref<HTMLElement | null>(null)
const searchOverlayTop = ref(56)
let headerSuggestTimer: ReturnType<typeof setTimeout> | undefined
let headerSuggestSeq = 0

// Cart + wishlist counts come from the unified stores (guest or server).
const cartCount = computed(() => cart.count)
const wishlistCount = computed(() => wishlist.count)

function setBodyScrollLocked(locked: boolean) {
  if (typeof document === 'undefined') return
  document.body.style.overflow = locked ? 'hidden' : ''
}

function syncSearchOverlayTop() {
  const h = siteHeader.value?.getBoundingClientRect().height
  searchOverlayTop.value = h && h > 0 ? Math.round(h) : 56
}

function openSearchMode() {
  syncSearchOverlayTop()
  searchMode.value = true
  setBodyScrollLocked(true)
}

function closeSearchMode() {
  searchMode.value = false
  headerSuggestLoading.value = false
  clearTimeout(headerSuggestTimer)
  setBodyScrollLocked(false)
  headerSearchInput.value?.blur()
}

function clearHeaderQuery() {
  headerQuery.value = ''
  headerSuggestions.value = []
  headerSuggestLoading.value = false
  headerSuggestSeq++
  clearTimeout(headerSuggestTimer)
  closeSearchMode()
}

function goSearchResults(term: string) {
  const q = term.trim()
  if (!q) return
  closeSearchMode()
  headerQuery.value = ''
  headerSuggestions.value = []
  router.push({ path: '/search', query: { q } })
}

/** Enter / form submit → open results for the typed text. */
function submitHeaderSearch() {
  goSearchResults(headerQuery.value)
}

function pickHeaderSuggestion(s: ListingCard) {
  closeSearchMode()
  headerQuery.value = ''
  headerSuggestions.value = []
  router.push(`/product/${s.slug}`)
}

function pickHeaderQueryText() {
  goSearchResults(headerQuery.value)
}

async function fetchHeaderSuggestions(raw: string) {
  const q = raw.trim()
  if (q.length < 2) {
    headerSuggestions.value = []
    headerSuggestLoading.value = false
    return
  }
  const seq = ++headerSuggestSeq
  headerSuggestLoading.value = true
  try {
    const res = await pub.products({ q, page_size: 12 })
    if (seq !== headerSuggestSeq) return
    headerSuggestions.value = (res.data as ListingCard[]) || []
  } catch {
    if (seq !== headerSuggestSeq) return
    headerSuggestions.value = []
  } finally {
    if (seq === headerSuggestSeq) headerSuggestLoading.value = false
  }
}

function onHeaderSearchInput() {
  clearTimeout(headerSuggestTimer)
  const q = headerQuery.value.trim()
  // Overlay only after the user actually types something.
  if (!q) {
    headerSuggestSeq++
    headerSuggestions.value = []
    headerSuggestLoading.value = false
    closeSearchMode()
    return
  }
  openSearchMode()
  if (q.length < 2) {
    headerSuggestSeq++
    headerSuggestions.value = []
    headerSuggestLoading.value = false
    return
  }
  headerSuggestLoading.value = true
  headerSuggestTimer = setTimeout(() => { void fetchHeaderSuggestions(headerQuery.value) }, 280)
}

// Persistent mobile bottom nav on storefront pages (hidden on checkout so the
// pay CTA isn't covered). Admin is a separate app and is untouched.
const showBottomNav = computed(() => route.name !== 'checkout')

// Deliver-to bar on shop surfaces (home, listings, product, search, cart…).
// Hidden on account/auth/legal pages where it isn't useful.
const DELIVER_BAR_ROUTES = new Set([
  'home', 'men', 'women', 'boys', 'girls',
  'men-shop', 'women-shop', 'boys-shop', 'girls-shop',
  'category', 'product',
  'seller-store', 'search', 'collections', 'collection', 'cart', 'wishlist',
])
const showDeliverBar = computed(() => DELIVER_BAR_ROUTES.has(String(route.name || '')))

onMounted(async () => {
  if (store.isAuthenticated) { cart.refresh(); wishlist.refresh() }
  // Keep each storefront data source independent: a category or footer API
  // failure must never clear a successfully loaded header navigation.
  const [categories, genders, nav, content] = await Promise.all([
    pub.categories().catch(() => []),
    pub.genders().catch(() => []),
    pub.headerNavigation().catch(() => ({ items: [] })),
    pub.storefrontContent().catch(() => null),
  ])
  taxonomy.value = categories
  departments.value = genders
  headerNavigation.value = nav.items || []
  footerContent.value = content?.footer || defaultFooterContent
})
watch(() => store.isAuthenticated, (v) => { if (v) { cart.refresh(); wishlist.refresh() } })

const navItems = computed<Array<{ id:string; label: string; to: string; gender?: string }>>(() => {
  const configured = headerNavigation.value.filter(item => item.visible).sort((a,b) => a.sort_order-b.sort_order)
  if (!configured.length) return [
    { id:'home', label:'Home', to:'/' },
    ...departments.value.map(department => ({ id:`department:${department.code}`, label:department.name, to:['men','women','boys','girls'].includes(department.code) ? `/${department.code}` : `/department/${department.code}`, gender:department.code })),
    { id:'new-arrivals', label:'New Arrivals', to:'/collections/new-arrivals' },
    { id:'collections', label:'Collections', to:'/collections' },
  ]
  const configuredItems = configured.flatMap(item => {
    if (item.type==='home') return [{id:item.id,label:item.label,to:'/'}]
    if (item.type==='department') {
      const d=departments.value.find(x=>x.code===item.target)
      const code = item.target
      return [{id:item.id,label:item.label?.trim() || d?.name || code,to:['men','women','boys','girls'].includes(code) ? `/${code}` : `/department/${code}`,gender:code}]
    }
    if (item.type==='collection') return [{id:item.id,label:item.label,to:`/collections/${item.target}`}]
    return [{id:item.id,label:item.label,to:item.target || '/collections'}]
  })
  const configuredDepartments = new Set(configured.filter(x=>x.type==='department').map(x=>x.target))
  const newlyAddedDepartments = departments.value
    .filter(d=>d.is_active!==false && !configuredDepartments.has(d.code))
    .map((d,i)=>({id:`department:${d.code}`,label:d.name,to:['men','women','boys','girls'].includes(d.code) ? `/${d.code}` : `/department/${d.code}`,gender:d.code,sort_order:configured.length+i}))
  return [...configuredItems,...newlyAddedDepartments]
})
const megaMenuGroups = computed(() => {
  if (!activeMegaMenu.value) return []
  const department = departments.value.find(item => item.code === activeMegaMenu.value)
  if (!department) return []
  return taxonomy.value
    .filter(category => !category.parent_id && category.is_active !== false &&
      (category.gender_id === department.id || category.slug.startsWith(`${activeMegaMenu.value}-`)))
    .sort((a, b) => a.sort_order - b.sort_order || a.name.localeCompare(b.name))
})
function openMegaMenu(gender?: string) {
  clearTimeout(megaMenuCloseTimer)
  activeMegaMenu.value = gender || ''
}
function closeMegaMenu() {
  clearTimeout(megaMenuCloseTimer)
  activeMegaMenu.value = ''
}
function scheduleCloseMegaMenu() {
  clearTimeout(megaMenuCloseTimer)
  megaMenuCloseTimer = setTimeout(() => { activeMegaMenu.value = '' }, 180)
}
function cancelCloseMegaMenu() {
  clearTimeout(megaMenuCloseTimer)
}
function categoryMenuTo(category: Category) {
  return `/category/${category.slug}`
}

function closeProfile() { profileOpen.value = false }

// Close dropdowns on route change
watch(() => route.path, () => {
  profileOpen.value = false
  activeMegaMenu.value = ''
  closeSearchMode()
})

function handleOutsideClick(e: MouseEvent) {
  const target = e.target as HTMLElement
  if (!target.closest('[data-profile-dropdown]')) profileOpen.value = false
}
onMounted(() => document.addEventListener('click', handleOutsideClick))
onUnmounted(() => {
  document.removeEventListener('click', handleOutsideClick)
  clearTimeout(headerSuggestTimer)
  setBodyScrollLocked(false)
})

async function logout() {
  await store.logout()
  cart.items = []
  wishlist.server = []
  router.push('/')
}
</script>

<template>
  <div class="flex min-h-screen w-full max-w-full flex-col">

    <!-- ── HEADER ─────────────────────────────────────────────── -->
    <header
      ref="siteHeader"
      class="sticky top-0 z-50 border-b border-[#c9aa70] bg-[#fffdf8] pt-[env(safe-area-inset-top)]"
    >

      <!-- Top row: logo left · search + icons right -->
      <div class="w-full border-b border-[#b99555] bg-gradient-to-r from-[#3b0d1e] via-[#4b1428] to-[#5b1b33] text-white">
      <div class="mx-auto flex w-full min-w-0 max-w-7xl items-center gap-3 px-3 py-2 sm:gap-4 sm:px-6 sm:py-2.5 lg:px-8">

        <BrandLogo size="sm" class="min-w-0 shrink-0 md:hidden [&_img]:max-w-[5.75rem] [&_img]:h-8" />
        <BrandLogo size="md" class="hidden md:inline-flex" />


        <!-- Search stretches from logo to the right icons -->
        <div
          class="relative mx-1.5 min-w-0 flex-1 sm:mx-3"
          data-header-search
        >
          <form class="relative header-search-form" role="search" @submit.prevent="submitHeaderSearch">
            <Search
              :size="14"
              class="pointer-events-none absolute left-2 top-1/2 z-[1] -translate-y-1/2 text-[#8a6b3f]"
              aria-hidden="true"
            />
            <input
              ref="headerSearchInput"
              v-model="headerQuery"
              type="text"
              inputmode="search"
              enterkeyhint="search"
              autocomplete="off"
              placeholder="Search products…"
              class="header-search-input h-8 w-full min-w-0 rounded-full border border-[#d8c5a0] bg-[#fffdf8] py-1 pl-7 pr-16 font-sans text-xs font-normal leading-none text-[#3b0d1e] placeholder:font-sans placeholder:text-xs placeholder:font-normal placeholder:text-stone-400 outline-none ring-0 transition-colors focus:border-[#b99555] focus:bg-white focus:outline-none focus:ring-1 focus:ring-[#b99555]/30 sm:h-9 sm:rounded-lg sm:pl-8 sm:pr-9 sm:text-[13px] sm:placeholder:text-[13px]"
              aria-label="Search products"
              aria-autocomplete="list"
              :aria-expanded="searchMode"
              @input="onHeaderSearchInput"
            />
            <button
              v-if="headerQuery.length"
              type="button"
              class="absolute right-8 top-1/2 flex h-7 w-7 -translate-y-1/2 items-center justify-center rounded-full text-stone-500 hover:bg-stone-100 hover:text-ink"
              aria-label="Clear search"
              @click.stop="clearHeaderQuery"
            >
              <X :size="15" aria-hidden="true" />
            </button>
            <button
              type="submit"
              class="absolute right-1 top-1/2 flex h-6 w-6 -translate-y-1/2 items-center justify-center rounded-full bg-[#4b1428] text-[#fff8ec] transition-colors hover:bg-[#63213a] sm:right-1.5 sm:h-7 sm:w-7"
              aria-label="Search"
              title="Search"
            >
              <Search :size="14" aria-hidden="true" />
            </button>
          </form>
        </div>

        <!-- Right icons — bell + bag (+ desktop extras) -->
        <div class="flex shrink-0 items-center gap-0.5 sm:gap-1">

          <!-- Bell — always on the right -->
          <RouterLink
            :to="store.isAuthenticated ? '/notifications' : '/login'"
            class="relative flex h-9 w-9 items-center justify-center rounded-md text-[#fff8ec] hover:bg-white/10 hover:text-white"
            aria-label="Notifications"
          >
            <Bell :size="20" />
          </RouterLink>

          <!-- Wishlist (desktop/tablet — mobile uses bottom nav) -->
          <RouterLink
            to="/wishlist"
            class="relative hidden min-w-0 flex-col items-center justify-center gap-0.5 rounded-md px-1.5 py-1 text-[#fff8ec] hover:bg-white/10 hover:text-white md:flex lg:flex-row lg:gap-1.5 lg:px-2"
            aria-label="Wishlist"
          >
            <Heart :size="18" class="shrink-0" />
            <span class="max-w-[4.5rem] truncate text-[10px] font-medium leading-none lg:max-w-[5.5rem] lg:text-xs">Wishlist</span>
            <span
              v-if="wishlistCount > 0"
              class="absolute right-0 top-0 flex h-4 min-w-4 items-center justify-center rounded-full bg-accent px-1 text-white lg:-right-0.5 lg:-top-0.5"
              style="font-size:10px; font-weight:600;"
            >{{ wishlistCount > 9 ? '9+' : wishlistCount }}</span>
          </RouterLink>

          <!-- Cart (opens slide-in drawer) -->
          <button
            type="button"
            class="relative flex min-w-0 flex-col items-center justify-center gap-0.5 rounded-md px-1.5 py-1 text-[#fff8ec] hover:bg-white/10 hover:text-white lg:flex-row lg:gap-1.5 lg:px-2"
            aria-label="Bag"
            @click="ui.openCart()"
          >
            <ShoppingBag :size="18" class="shrink-0" />
            <span class="hidden max-w-[3.5rem] truncate text-[10px] font-medium leading-none sm:inline lg:max-w-[4rem] lg:text-xs">Bag</span>
            <span
              v-if="cartCount > 0"
              class="absolute right-0 top-0 flex h-4 min-w-4 items-center justify-center rounded-full bg-accent px-1 text-white lg:-right-0.5 lg:-top-0.5"
              style="font-size:10px; font-weight:600;"
            >{{ cartCount > 99 ? '99+' : cartCount }}</span>
          </button>

          <!-- Authenticated user menu (desktop/tablet) -->
          <template v-if="store.isAuthenticated">
            <div class="relative hidden md:block" data-profile-dropdown>
              <button
                type="button"
                class="flex min-w-0 items-center gap-1 rounded-md px-1.5 py-1 text-[#fff8ec] hover:bg-white/10 hover:text-white lg:gap-1.5 lg:px-2"
                aria-label="Account"
                @click.stop="profileOpen = !profileOpen"
              >
                <span class="flex flex-col items-center gap-0.5 lg:flex-row lg:gap-1.5">
                  <User :size="18" class="shrink-0" />
                  <span class="max-w-[4rem] truncate text-[10px] font-medium leading-none lg:max-w-[5rem] lg:text-xs">Account</span>
                </span>
                <ChevronDown :size="14" class="hidden shrink-0 lg:inline" />
              </button>

              <transition name="fade">
                <div
                  v-if="profileOpen"
                  class="absolute right-0 top-full mt-1 w-52 rounded-lg border border-stone-200 bg-white py-1 shadow-md"
                  role="menu"
                >
                  <div class="border-b border-stone-100 px-4 py-2.5">
                    <p class="text-sm font-medium text-ink">{{ store.user?.full_name }}</p>
                    <p class="truncate text-xs text-stone-500">{{ store.user?.email }}</p>
                  </div>
                  <RouterLink to="/profile" class="flex items-center gap-3 px-4 py-2 text-sm text-stone-700 hover:bg-stone-50" @click="closeProfile">
                    <User :size="15" /> My Profile
                  </RouterLink>
                  <RouterLink to="/orders" class="flex items-center gap-3 px-4 py-2 text-sm text-stone-700 hover:bg-stone-50" @click="closeProfile">
                    <Package :size="15" /> My Orders
                  </RouterLink>
                  <RouterLink to="/addresses" class="flex items-center gap-3 px-4 py-2 text-sm text-stone-700 hover:bg-stone-50" @click="closeProfile">
                    <MapPin :size="15" /> Addresses
                  </RouterLink>
                  <RouterLink to="/returns" class="flex items-center gap-3 px-4 py-2 text-sm text-stone-700 hover:bg-stone-50" @click="closeProfile">
                    <RotateCcw :size="15" /> Returns
                  </RouterLink>
                  <RouterLink to="/support" class="flex items-center gap-3 px-4 py-2 text-sm text-stone-700 hover:bg-stone-50" @click="closeProfile">
                    <HelpCircle :size="15" /> Support
                  </RouterLink>
                  <div class="mt-1 border-t border-stone-100">
                    <button
                      class="flex w-full items-center gap-3 px-4 py-2 text-sm text-stone-600 hover:bg-stone-50"
                      @click="logout"
                    >
                      <LogOut :size="15" /> Sign out
                    </button>
                  </div>
                </div>
              </transition>
            </div>
          </template>

          <RouterLink
            v-else
            to="/login"
            class="hidden rounded-md border border-[#d8c5a0] bg-[#fffdf8] px-3 py-1.5 text-xs font-semibold text-[#4b1428] shadow-sm transition-colors hover:bg-[#f8f1e7] md:inline-flex"
          >
            Sign in
          </RouterLink>
        </div>

        <div v-if="showDeliverBar" class="hidden shrink-0 lg:inline-flex">
          <DeliveryAddressBar />
        </div>
      </div>
      </div>

      <!-- Desktop department navigation row. -->
      <nav
        class="relative hidden w-full border-b border-[#e6d7bd] bg-[#fffdf8] md:block"
        aria-label="Category navigation"
        @mouseleave="scheduleCloseMegaMenu"
        @keydown.esc="closeMegaMenu"
      >
        <div class="mx-auto flex max-w-7xl items-center justify-center gap-2 overflow-x-auto px-4 py-2 scrollbar-hide sm:gap-3 sm:px-6 lg:px-8">
          <RouterLink
            v-for="item in navItems"
            :key="item.id"
            :to="item.to"
            class="shrink-0 text-sm font-medium transition-colors duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#b99555] focus-visible:ring-offset-2"
            :class="[
              item.gender
                ? 'rounded-full border border-[#c9aa70] bg-[#fffdf8] px-4 py-1.5 text-xs font-semibold text-[#4b1428] shadow-sm hover:border-[#9c7845] hover:bg-[#f8f1e7]'
                : 'rounded-full px-3 py-1.5 text-xs font-semibold text-[#4b1428] hover:bg-[#f4ecdf]',
              activeMegaMenu === item.gender && item.gender
                ? 'border-[#9c7845] bg-[#4b1428] text-white shadow-sm'
                : '',
            ]"
            :active-class="item.gender ? 'border-[#9c7845] bg-[#4b1428] text-white shadow-sm' : 'bg-white/15 text-white'"
            :style="activeMegaMenu === item.gender && item.gender ? { backgroundColor: '#4b1428', borderColor: '#9c7845', color: '#ffffff' } : { color: '#4b1428' }"
            :exact-active-class="item.to === '/' ? 'text-[#7a2945] underline decoration-[#b99555] decoration-2 underline-offset-4' : ''"
            @mouseenter="openMegaMenu(item.gender)"
            @focus="openMegaMenu(item.gender)"
            @click="closeMegaMenu"
          >
            {{ item.label }}
          </RouterLink>
        </div>
        <div
          v-if="activeMegaMenu && megaMenuGroups.length"
          class="absolute left-0 right-0 top-full z-[60] border-t border-[#d8c5a0] bg-[#fffdf8] text-[#4b1428] shadow-[0_16px_32px_-18px_rgba(45,20,28,0.28)]"
          @mouseenter="cancelCloseMegaMenu"
          @mouseleave="scheduleCloseMegaMenu"
        >
          <div class="mx-auto grid max-h-[min(58vh,28rem)] max-w-6xl grid-cols-2 gap-x-6 gap-y-4 overflow-y-auto px-5 py-5 sm:px-7 lg:grid-cols-4 lg:gap-x-8 lg:px-8">
            <section v-for="group in megaMenuGroups" :key="group.id" class="min-w-0">
              <RouterLink
                :to="categoryMenuTo(group)"
                class="mb-2 block text-xs font-bold uppercase tracking-wide text-[#7a2945] hover:text-[#4b1428] hover:underline"
                @click="closeMegaMenu"
              >
                {{ group.name }}
              </RouterLink>
              <ul v-if="group.children?.length" class="space-y-1.5">
                <li v-for="child in group.children" :key="child.id">
                  <RouterLink
                    :to="categoryMenuTo(child)"
                    class="block text-sm text-stone-600 transition-colors hover:text-[#7a2945]"
                    @click="closeMegaMenu"
                  >
                    {{ child.name }}
                  </RouterLink>
                </li>
              </ul>
              <RouterLink
                v-else
                :to="categoryMenuTo(group)"
                class="text-xs text-stone-500 hover:text-ink"
                @click="closeMegaMenu"
              >
                Shop all {{ group.name }}
              </RouterLink>
            </section>
          </div>
        </div>
      </nav>


    </header>

    <!-- Full-page suggestion layer — covers home/content under the header -->
    <transition name="fade">
      <div
        v-if="searchMode"
        class="fixed inset-x-0 bottom-0 z-40 flex flex-col bg-white"
        :style="{ top: `${searchOverlayTop}px` }"
        role="listbox"
        aria-label="Search suggestions"
      >
        <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-3 pb-[max(1rem,env(safe-area-inset-bottom))] pt-2 sm:px-6 lg:px-8">
          <div class="mx-auto w-full max-w-2xl">
            <p class="mb-2 px-1 text-[11px] font-semibold uppercase tracking-wide text-stone-400">Suggestions</p>

            <div v-if="headerQuery.trim().length < 2" class="flex flex-col items-center justify-center px-4 py-16 text-center">
              <Search :size="36" class="mb-3 text-stone-300" stroke-width="1.5" />
              <p class="text-sm font-medium text-stone-700">Search products</p>
              <p class="mt-1 text-xs text-stone-500">Type at least 2 letters to see suggestions</p>
            </div>

            <div v-else-if="headerSuggestLoading" class="space-y-3 py-2">
              <div v-for="i in 6" :key="i" class="flex items-center gap-3 px-1">
                <div class="h-11 w-9 shrink-0 animate-pulse rounded-md bg-stone-100" />
                <div class="min-w-0 flex-1 space-y-2">
                  <div class="h-3 w-3/4 max-w-[14rem] animate-pulse rounded bg-stone-100" />
                  <div class="h-2.5 w-1/3 max-w-[7rem] animate-pulse rounded bg-stone-100" />
                </div>
              </div>
            </div>

            <ul v-else class="divide-y divide-stone-100">
              <li>
                <button
                  type="button"
                  class="flex w-full items-center gap-3 rounded-lg px-2 py-3 text-left hover:bg-stone-50 active:bg-stone-100"
                  @click="pickHeaderQueryText"
                >
                  <span class="flex h-11 w-9 shrink-0 items-center justify-center rounded-md bg-stone-100 text-stone-500">
                    <Search :size="16" />
                  </span>
                  <span class="min-w-0 flex-1 text-sm text-ink">
                    Search for “<span class="font-semibold">{{ headerQuery.trim() }}</span>”
                  </span>
                </button>
              </li>
              <li v-for="s in headerSuggestions" :key="s.product_id">
                <button
                  type="button"
                  class="flex w-full items-center gap-3 rounded-lg px-2 py-3 text-left hover:bg-stone-50 active:bg-stone-100"
                  @click="pickHeaderSuggestion(s)"
                >
                  <div class="h-11 w-9 shrink-0 overflow-hidden rounded-md bg-stone-100">
                    <img
                      v-if="s.primary_image"
                      :src="resolveMediaUrl(MEDIA_BASE, s.primary_image)"
                      :alt="s.title"
                      class="h-full w-full object-cover"
                      loading="lazy"
                    />
                  </div>
                  <div class="min-w-0 flex-1">
                    <p class="truncate text-sm font-medium text-ink">{{ s.title }}</p>
                    <p v-if="s.brand_name" class="truncate text-xs text-stone-400">{{ s.brand_name }}</p>
                  </div>
                </button>
              </li>
              <li
                v-if="!headerSuggestions.length"
                class="px-2 py-8 text-center text-xs text-stone-500"
              >
                No matching products — tap “Search for…” above for results
              </li>
            </ul>
          </div>
        </div>
      </div>
    </transition>

    <!-- ── MAIN ───────────────────────────────────────────────── -->
    <main
      class="mx-auto w-full min-w-0 max-w-7xl flex-1 px-3 sm:px-6 lg:px-8"
      :class="[
        showBottomNav ? 'pb-24 md:pb-6' : 'pb-6',
        showDeliverBar ? 'pt-2 sm:pt-3' : 'py-4 sm:py-6',
      ]"
      :aria-hidden="searchMode || undefined"
    >
      <slot />
    </main>

    <!-- ── MOBILE BOTTOM NAV ── -->
    <nav
      v-if="showBottomNav"
      class="bottom-nav fixed bottom-0 left-0 right-0 z-20 md:hidden"
      aria-label="Primary"
    >
      <div class="bottom-nav__bar mx-auto grid max-w-lg grid-cols-5 gap-0.5 px-1.5 pb-[max(0.35rem,env(safe-area-inset-bottom))] pt-1.5">
        <RouterLink
          to="/"
          class="bottom-nav__item"
          :class="{ 'bottom-nav__item--active': route.path === '/' }"
          aria-label="Home"
        >
          <span class="bottom-nav__icon-wrap">
            <House
              :size="22"
              :stroke-width="route.path === '/' ? 2.25 : 1.75"
              class="shrink-0"
              :class="route.path === '/' ? 'fill-current opacity-90' : ''"
            />
          </span>
          <span class="bottom-nav__label">Home</span>
        </RouterLink>

        <RouterLink
          to="/collections"
          class="bottom-nav__item"
          :class="{ 'bottom-nav__item--active': route.path.startsWith('/collections') || route.path.startsWith('/men') || route.path.startsWith('/women') || route.path.startsWith('/boys') || route.path.startsWith('/girls') }"
          aria-label="Categories"
        >
          <span class="bottom-nav__icon-wrap">
            <LayoutGrid :size="22" stroke-width="1.75" class="shrink-0" />
          </span>
          <span class="bottom-nav__label">Categories</span>
        </RouterLink>

        <RouterLink
          to="/wishlist"
          class="bottom-nav__item"
          :class="{ 'bottom-nav__item--active': route.path.startsWith('/wishlist') }"
          aria-label="Wishlist"
        >
          <span class="bottom-nav__icon-wrap">
            <Heart
              :size="22"
              stroke-width="1.75"
              class="shrink-0"
              :class="route.path.startsWith('/wishlist') ? 'fill-current' : ''"
            />
            <span v-if="wishlistCount > 0" class="bottom-nav__badge">{{ wishlistCount > 9 ? '9+' : wishlistCount }}</span>
          </span>
          <span class="bottom-nav__label">Wishlist</span>
        </RouterLink>

        <button
          type="button"
          class="bottom-nav__item"
          :class="{ 'bottom-nav__item--active': ui.cartOpen }"
          aria-label="Bag"
          @click="ui.openCart()"
        >
          <span class="bottom-nav__icon-wrap">
            <ShoppingBag :size="22" stroke-width="1.75" class="shrink-0" />
            <span v-if="cartCount > 0" class="bottom-nav__badge">{{ cartCount > 99 ? '99+' : cartCount }}</span>
          </span>
          <span class="bottom-nav__label">Bag</span>
        </button>

        <RouterLink
          :to="store.isAuthenticated ? '/profile' : '/login'"
          class="bottom-nav__item"
          :class="{ 'bottom-nav__item--active': ['/profile', '/login', '/orders', '/addresses', '/notifications'].some(p => route.path.startsWith(p)) }"
          :aria-label="store.isAuthenticated ? 'Account' : 'Login'"
        >
          <span class="bottom-nav__icon-wrap">
            <CircleUser :size="22" stroke-width="1.75" class="shrink-0" />
          </span>
          <span class="bottom-nav__label">{{ store.isAuthenticated ? 'Account' : 'Login' }}</span>
        </RouterLink>
      </div>
    </nav>

    <!-- ── RESPONSIVE FOOTER ─────────────────────────────────── -->
    <footer class="hidden border-t border-stone-200 bg-stone-50 md:block">
      <div class="mx-auto max-w-7xl px-4 py-10 sm:px-6 lg:px-8">
        <div class="grid grid-cols-2 gap-6 sm:gap-8 lg:grid-cols-4">

          <!-- Brand (full width on mobile) -->
          <div class="col-span-2 lg:col-span-1">
            <BrandLogo size="md" :to="null" />
            <p class="mt-3 text-sm leading-relaxed text-stone-500">
              {{ footerContent?.tagline || 'A premium multi-vendor fashion & lifestyle marketplace.' }}
            </p>
            <div class="mt-4 space-y-1 text-xs text-stone-500">
              <p>{{ BUSINESS.legalName }}</p>
              <p>{{ BUSINESS.addressLine }}</p>
              <p>
                <a :href="`mailto:${BUSINESS.email}`" class="hover:text-ink">{{ BUSINESS.email }}</a>
                ·
                <a :href="`tel:${BUSINESS.phoneHref}`" class="hover:text-ink">{{ BUSINESS.phone }}</a>
              </p>
            </div>
          </div>

          <div v-for="group in (footerContent?.groups || [])" :key="group.id">
            <p class="mb-3 text-xs font-semibold uppercase tracking-wide text-stone-400">{{ group.title }}</p>
            <ul class="space-y-2">
              <li v-for="link in group.links || []" :key="link.label + link.url">
                <a v-if="link.url?.startsWith('http') || link.url?.startsWith('/seller/register')" :href="link.url" class="text-sm text-stone-600 hover:text-ink">{{ link.label }}</a>
                <RouterLink v-else :to="link.url || '/'" class="text-sm text-stone-600 hover:text-ink">{{ link.label }}</RouterLink>
              </li>
            </ul>
          </div>
        </div>

        <div class="mt-8 flex flex-col items-start justify-between gap-4 border-t border-stone-200 pt-6 sm:flex-row sm:items-center">
          <p class="text-xs text-stone-400">© {{ new Date().getFullYear() }} {{ BRAND }}. All rights reserved.</p>
          <div class="flex flex-wrap gap-x-4 gap-y-2">
            <template v-for="link in (footerContent?.bottom_links || [])" :key="link.label + link.url">
              <a v-if="link.url?.startsWith('http')" :href="link.url" class="text-xs text-stone-500 hover:text-ink">{{ link.label }}</a>
              <RouterLink v-else :to="link.url || '/'" class="text-xs text-stone-500 hover:text-ink">{{ link.label }}</RouterLink>
            </template>
          </div>
        </div>
      </div>
    </footer>

    <!-- Global cart drawer + toast stack -->
    <CartDrawer />
    <Toaster />
  </div>
</template>

<style scoped>
.drawer-enter-active,
.drawer-leave-active { transition: transform 250ms ease; }
.drawer-enter-from,
.drawer-leave-to { transform: translateX(-100%); }

.overlay-enter-active,
.overlay-leave-active { transition: opacity 200ms ease; }
.overlay-enter-from,
.overlay-leave-to { opacity: 0; }

.fade-enter-active,
.fade-leave-active { transition: opacity 150ms ease, transform 150ms ease; }
.fade-enter-from,
.fade-leave-to { opacity: 0; transform: translateY(-4px); }

/* Mobile bottom toolbar */
.bottom-nav {
  pointer-events: none;
}
.bottom-nav__bar {
  pointer-events: auto;
  border-radius: 1.1rem 1.1rem 0 0;
  border: 1px solid rgb(231 229 228);
  border-bottom: none;
  background: color-mix(in srgb, white 92%, transparent);
  box-shadow:
    0 -8px 28px -12px rgb(28 25 23 / 0.18),
    0 -1px 0 rgb(255 255 255 / 0.8) inset;
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
}
.bottom-nav__item {
  position: relative;
  display: flex;
  min-width: 0;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.2rem;
  padding: 0.35rem 0.15rem 0.4rem;
  border-radius: 0.85rem;
  color: rgb(120 113 108);
  transition: color 160ms ease, background-color 160ms ease, transform 120ms ease;
  -webkit-tap-highlight-color: transparent;
}
.bottom-nav__item:active {
  transform: scale(0.96);
}
.bottom-nav__icon-wrap {
  position: relative;
  display: inline-flex;
  height: 2rem;
  width: 2.75rem;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  transition: background-color 160ms ease, color 160ms ease;
}
.bottom-nav__label {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.01em;
  line-height: 1.1;
}
.bottom-nav__badge {
  position: absolute;
  top: -0.15rem;
  right: 0.15rem;
  display: flex;
  min-width: 1rem;
  height: 1rem;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: #ff3f6c;
  padding: 0 0.25rem;
  font-size: 9px;
  font-weight: 700;
  line-height: 1;
  color: #fff;
  box-shadow: 0 0 0 2px #fff;
}
.bottom-nav__item--active {
  color: #ff3f6c;
}
.bottom-nav__item--active .bottom-nav__icon-wrap {
  background: #fff0f3;
  color: #ff3f6c;
}
.bottom-nav__item--active .bottom-nav__label {
  font-weight: 700;
}
</style>
