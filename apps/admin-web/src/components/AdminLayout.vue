<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { RouterLink, useRouter, useRoute } from 'vue-router'
import {
  LayoutDashboard, Store, Users, Package,
  FolderTree, ShoppingCart, Truck, RotateCcw,
  CreditCard, Wallet, Ticket, Megaphone, Layers, Image, Box, BarChart3, PanelTop,
  KeyRound, Settings, Menu, X, LogOut, LifeBuoy, Headset,
  PanelLeftClose, PanelLeftOpen,
} from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { BRAND } from '@zolido/shared'
import BrandLogo from '@/components/BrandLogo.vue'

const COLLAPSE_KEY = 'zolido_admin_nav_collapsed'

const store  = useAuthStore()
const router = useRouter()
const route  = useRoute()

const sidebarOpen = ref(false)
const collapsed = ref(true)

/** Fixed tooltip (nav overflow clips absolute tips). */
const tip = ref<{ label: string; x: number; y: number } | null>(null)

function showTip(e: MouseEvent | FocusEvent, label: string) {
  if (!collapsed.value) return
  const el = e.currentTarget as HTMLElement
  const r = el.getBoundingClientRect()
  tip.value = { label, x: r.right + 10, y: r.top + r.height / 2 }
}
function hideTip() {
  tip.value = null
}

onMounted(() => {
  // Default collapsed; only expand if user previously chose expand.
  collapsed.value = localStorage.getItem(COLLAPSE_KEY) !== '0'
})

function toggleCollapse() {
  collapsed.value = !collapsed.value
  tip.value = null
  localStorage.setItem(COLLAPSE_KEY, collapsed.value ? '1' : '0')
}

const groups = [
  {
    title: 'Overview',
    links: [{ label: 'Dashboard', to: '/', icon: LayoutDashboard, end: true }],
  },
  {
    title: 'Marketplace',
    links: [
      { label: 'Sellers',           to: '/sellers',    icon: Store },
      { label: 'Customers',         to: '/customers',  icon: Users },
      { label: 'Products',          to: '/products',   icon: Package },
    ],
  },
  {
    title: 'Operations',
    links: [
      { label: 'Orders',     to: '/orders',    icon: ShoppingCart },
      { label: 'Shipping',   to: '/shipping',  icon: Truck },
      { label: 'Returns & Refunds', to: '/returns', icon: RotateCcw },
      { label: 'Customer Support', to: '/support', icon: LifeBuoy },
      { label: 'Seller Support', to: '/seller-support', icon: Headset },
      { label: 'Packaging',  to: '/packaging', icon: Box },
    ],
  },
  {
    title: 'Finance',
    links: [
      { label: 'Payments',    to: '/payments',    icon: CreditCard },
      { label: 'Settlements', to: '/settlements',  icon: Wallet },
      { label: 'Reports',     to: '/reports',     icon: BarChart3 },
    ],
  },
  {
    title: 'Website Management',
    links: [
      { label: 'Header Management', to: '/website/header', icon: PanelTop },
      { label: 'Banner Management', to: '/banners', icon: Image },
      { label: 'Shop by Category Management', to: '/categories', icon: FolderTree },
      { label: 'Homepage Sections Management', to: '/website/content', icon: Layers },
      { label: 'Footer Management', to: '/website/footer', icon: PanelTop },
    ],
  },
  {
    title: 'Merchandising',
    links: [
      { label: 'Collections', to: '/collections', icon: Layers },
      { label: 'Team & Management', to: '/team',  icon: Users },
      { label: 'Coupons',     to: '/coupons',     icon: Ticket },
      { label: 'Promotions',  to: '/promotions',  icon: Megaphone },
    ],
  },
  {
    title: 'System',
    links: [
      { label: 'Employees & Roles', to: '/roles', icon: KeyRound },
      { label: 'Settings',   to: '/settings',   icon: Settings },
    ],
  },
]

const visibleGroups = computed(() =>
  groups
    .map((g) => ({
      ...g,
      links: g.links.filter((l) => store.canAccess(router.resolve(l.to).name)),
    }))
    .filter((g) => g.links.length > 0),
)

const roleLabel = computed(() => {
  const r = store.user?.roles?.[0]
  if (!r) return ''
  return r.startsWith('CUSTOM_') ? 'Employee' : r.toLowerCase().split('_').map((w) => w[0].toUpperCase() + w.slice(1)).join(' ')
})

watch(() => route.path, () => { sidebarOpen.value = false })

async function logout() {
  await store.logout()
  router.push('/login')
}
</script>

<template>
  <div class="flex min-h-screen w-full max-w-full overflow-x-hidden">

    <transition name="overlay">
      <div v-if="sidebarOpen" class="fixed inset-0 z-30 bg-black/40 lg:hidden" @click="sidebarOpen = false" aria-hidden="true" />
    </transition>

    <aside
      :class="[
        'fixed inset-y-0 left-0 z-40 flex h-screen flex-col border-r border-stone-200 bg-white transition-[width,transform] duration-200 ease-out lg:sticky lg:top-0 lg:self-start lg:translate-x-0',
        sidebarOpen ? 'translate-x-0' : '-translate-x-full',
        'w-64',
        collapsed ? 'lg:w-[4.25rem]' : 'lg:w-64',
      ]"
      role="navigation"
      aria-label="Admin navigation"
      :aria-expanded="!collapsed"
    >
      <div
        class="flex items-center border-b border-stone-200 py-3"
        :class="collapsed ? 'lg:flex-col lg:gap-2 lg:px-2' : 'justify-between gap-2 px-3'"
      >
        <RouterLink
          to="/"
          class="flex min-w-0 flex-1 items-center overflow-hidden"
          :class="collapsed ? 'lg:flex-none lg:justify-center' : ''"
          :title="collapsed ? BRAND : undefined"
        >
          <BrandLogo
            v-if="collapsed"
            mark
            class="hidden shrink-0 lg:block"
            :height="32"
          />
          <div v-else class="hidden min-w-0 items-center gap-2 lg:flex">
            <BrandLogo class="shrink-0" :height="36" />
          </div>
          <div class="min-w-0 lg:hidden">
            <BrandLogo class="shrink-0" :height="32" />
          </div>
        </RouterLink>
        <button
          type="button"
          class="hidden shrink-0 rounded-md p-1.5 text-stone-500 hover:bg-stone-50 hover:text-ink lg:inline-flex"
          :aria-label="collapsed ? 'Expand sidebar' : 'Collapse sidebar'"
          :title="collapsed ? 'Expand' : 'Collapse'"
          @click="toggleCollapse"
        >
          <PanelLeftOpen v-if="collapsed" :size="18" />
          <PanelLeftClose v-else :size="18" />
        </button>
        <button class="rounded p-1 text-stone-400 hover:bg-stone-50 lg:hidden" @click="sidebarOpen = false" aria-label="Close menu">
          <X :size="18" />
        </button>
      </div>

      <nav class="flex-1 overflow-y-auto p-2">
        <div v-for="g in visibleGroups" :key="g.title" class="mb-3">
          <p
            class="px-3 pb-1.5 text-[10px] font-semibold uppercase tracking-wide text-stone-400"
            :class="collapsed ? 'lg:hidden' : ''"
          >{{ g.title }}</p>
          <div
            v-if="collapsed"
            class="mx-auto mb-1.5 hidden h-px w-6 bg-stone-200 lg:block"
            aria-hidden="true"
          />
          <RouterLink
            v-for="l in g.links"
            :key="l.to"
            :to="l.to"
            :end="(l as any).end === true"
            class="flex items-center rounded-md py-2 text-sm text-stone-600 transition-colors hover:bg-stone-50 hover:text-ink"
            :class="collapsed ? 'lg:justify-center lg:px-0' : 'gap-3 px-3'"
            active-class="bg-stone-100 text-ink font-medium"
            :aria-label="l.label"
            @mouseenter="showTip($event, l.label)"
            @mouseleave="hideTip"
            @focus="showTip($event, l.label)"
            @blur="hideTip"
          >
            <component :is="l.icon" :size="15" class="shrink-0" />
            <span :class="collapsed ? 'lg:hidden' : ''">{{ l.label }}</span>
          </RouterLink>
        </div>
      </nav>

      <div class="border-t border-stone-200 p-2">
        <div
          class="mb-2 px-2"
          :class="collapsed ? 'lg:hidden' : ''"
        >
          <p class="truncate text-xs font-medium text-stone-600">{{ store.user?.full_name || store.user?.email }}</p>
          <p class="truncate text-xs text-stone-400">
            {{ roleLabel }}
            <span v-if="roleLabel && store.user?.full_name"> · </span>
            <span v-if="store.user?.full_name">{{ store.user?.email }}</span>
          </p>
        </div>
        <button
          type="button"
          class="flex w-full items-center rounded-md py-2 text-sm text-stone-600 hover:bg-stone-50 hover:text-ink"
          :class="collapsed ? 'lg:justify-center lg:px-0' : 'gap-3 px-3'"
          aria-label="Sign out"
          @mouseenter="showTip($event, 'Sign out')"
          @mouseleave="hideTip"
          @focus="showTip($event, 'Sign out')"
          @blur="hideTip"
          @click="logout"
        >
          <LogOut :size="15" class="shrink-0" />
          <span :class="collapsed ? 'lg:hidden' : ''">Sign out</span>
        </button>
      </div>
    </aside>

    <Teleport to="body">
      <div
        v-if="tip && collapsed"
        role="tooltip"
        class="pointer-events-none fixed z-[100] -translate-y-1/2 whitespace-nowrap rounded-md bg-ink px-2.5 py-1.5 text-xs font-medium text-white shadow-lg"
        :style="{ left: tip.x + 'px', top: tip.y + 'px' }"
      >{{ tip.label }}</div>
    </Teleport>

    <div class="flex min-w-0 flex-1 flex-col">
      <header class="flex items-center justify-between border-b border-stone-200 bg-white px-4 py-3 lg:hidden">
        <div class="flex items-center gap-3">
          <button class="rounded-md p-1.5 text-stone-600 hover:bg-stone-50" @click="sidebarOpen = true" aria-label="Open menu">
            <Menu :size="20" />
          </button>
          <BrandLogo mark :height="28" />
          <span class="text-xs text-stone-400">Admin</span>
        </div>
      </header>

      <main class="min-w-0 flex-1 overflow-x-hidden p-4 sm:p-6 lg:p-8">
        <slot />
      </main>
    </div>
  </div>
</template>

<style scoped>
.overlay-enter-active, .overlay-leave-active { transition: opacity 200ms ease; }
.overlay-enter-from, .overlay-leave-to { opacity: 0; }
</style>
