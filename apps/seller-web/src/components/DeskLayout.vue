<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { RouterLink, useRouter, useRoute } from 'vue-router'
import {
  LayoutDashboard, Package, Boxes, ShoppingCart, Truck, RotateCcw,
  Wallet, Box, Store, Settings, Menu, X, LogOut, LifeBuoy, Headset,
  PanelLeftClose, PanelLeftOpen,
} from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import BrandLogo from '@/components/BrandLogo.vue'

const COLLAPSE_KEY = 'zolido_seller_nav_collapsed'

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

const nav = [
  { label: 'Dashboard',   to: '/',           icon: LayoutDashboard, end: true },
  { label: 'Products',    to: '/products',   icon: Package },
  { label: 'Inventory',   to: '/inventory',  icon: Boxes },
  { label: 'Orders',      to: '/orders',     icon: ShoppingCart },
  { label: 'Shipments',   to: '/shipments',  icon: Truck },
  { label: 'Returns',     to: '/returns',    icon: RotateCcw },
  { label: 'Customer Issues', to: '/support', icon: LifeBuoy },
  { label: 'Admin Support', to: '/admin-support', icon: Headset },
  { label: 'Settlements', to: '/settlements',icon: Wallet },
  { label: 'Packaging',   to: '/packaging',  icon: Box },
]

const bottomNav = [
  { label: 'Store Profile', to: '/profile',  icon: Store },
  { label: 'Settings',      to: '/settings', icon: Settings },
]

const linkBase =
  'group relative flex items-center gap-3 rounded-lg px-3 py-2.5 text-[13.5px] font-medium text-stone-600 transition-all duration-150 hover:bg-stone-100/80 hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-stone-300'
const linkCollapsed = 'lg:justify-center lg:gap-0 lg:px-0'
const linkActive = 'bg-stone-900 !text-white shadow-sm hover:!bg-stone-900'

watch(() => route.path, () => { sidebarOpen.value = false })

async function logout() {
  await store.logout()
  router.push('/login')
}
</script>

<template>
  <div class="flex min-h-screen w-full max-w-full">

    <!-- ── OVERLAY (mobile) ──────────────────────────────── -->
    <transition name="overlay">
      <div
        v-if="sidebarOpen"
        class="fixed inset-0 z-30 bg-black/40 lg:hidden"
        aria-hidden="true"
        @click="sidebarOpen = false"
      />
    </transition>

    <!-- ── SIDEBAR ───────────────────────────────────────── -->
    <aside
      :class="[
        'fixed inset-y-0 left-0 z-40 flex flex-col border-r border-stone-200/80 bg-white shadow-xl lg:shadow-none pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)] transition-[width,transform] duration-200 ease-out lg:static lg:translate-x-0',
        sidebarOpen ? 'translate-x-0' : '-translate-x-full',
        // Mobile drawer always full-width labels; desktop respects collapse.
        'w-[min(17rem,85vw)]',
        collapsed ? 'lg:w-[4.5rem]' : 'lg:w-64',
      ]"
      role="navigation"
      aria-label="Seller desk navigation"
      :aria-expanded="!collapsed"
    >
      <!-- Logo + collapse / close (top) -->
      <div
        class="flex items-center border-b border-stone-100 py-4"
        :class="collapsed ? 'justify-between gap-2 px-4 lg:flex-col lg:gap-2 lg:px-2' : 'justify-between gap-2 px-4'"
      >
        <RouterLink
          to="/"
          class="flex min-w-0 flex-1 items-center justify-center overflow-hidden lg:justify-start"
          :class="collapsed ? 'lg:flex-none lg:justify-center' : ''"
          :title="collapsed ? 'ZOLIDO' : undefined"
        >
          <BrandLogo
            v-if="collapsed"
            mark
            class="hidden shrink-0 lg:block"
            :height="32"
          />
          <BrandLogo
            v-else
            class="hidden shrink-0 lg:block"
            :height="36"
            label
          />
          <BrandLogo class="shrink-0 lg:hidden" :height="36" label />
        </RouterLink>
        <!-- Desktop: collapse / expand at top -->
        <button
          type="button"
          class="hidden shrink-0 rounded-lg p-1.5 text-stone-400 transition-colors hover:bg-stone-100 hover:text-ink lg:inline-flex"
          :aria-label="collapsed ? 'Expand sidebar' : 'Collapse sidebar'"
          :title="collapsed ? 'Expand' : 'Collapse'"
          @click="toggleCollapse"
        >
          <PanelLeftOpen v-if="collapsed" :size="18" />
          <PanelLeftClose v-else :size="18" />
        </button>
        <!-- Mobile: close drawer -->
        <button
          class="rounded-lg p-1.5 text-stone-400 transition-colors hover:bg-stone-100 hover:text-ink lg:hidden"
          @click="sidebarOpen = false"
          aria-label="Close menu"
        >
          <X :size="18" />
        </button>
      </div>

      <!-- Seller info -->
      <div
        v-if="store.user"
        class="px-3 pt-3"
        :class="collapsed ? 'lg:px-2' : ''"
      >
        <div
          class="flex items-center gap-3 rounded-xl border border-stone-100 bg-stone-50/70 p-2.5"
          :class="collapsed ? 'lg:justify-center lg:border-transparent lg:bg-transparent lg:p-0' : ''"
          :title="collapsed ? `${store.user.full_name} · ${store.user.email}` : undefined"
        >
          <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-stone-700 to-stone-950 shadow-sm ring-2 ring-white">
            <Store :size="15" class="text-white" />
          </div>
          <div class="min-w-0" :class="collapsed ? 'lg:hidden' : ''">
            <p class="truncate text-[13px] font-semibold leading-tight text-ink">{{ store.user.full_name }}</p>
            <p class="truncate text-xs text-stone-400">{{ store.user.email }}</p>
          </div>
        </div>
      </div>

      <!-- Main nav -->
      <nav class="flex-1 space-y-1 overflow-y-auto px-3 py-3" :class="collapsed ? 'lg:px-2' : ''" aria-label="Main navigation">
        <RouterLink
          v-for="n in nav"
          :key="n.to"
          :to="n.to"
          :end="n.end"
          :class="[linkBase, collapsed ? linkCollapsed : '']"
          :active-class="linkActive"
          :aria-label="n.label"
          @mouseenter="showTip($event, n.label)"
          @mouseleave="hideTip"
          @focus="showTip($event, n.label)"
          @blur="hideTip"
        >
          <component :is="n.icon" :size="18" :stroke-width="1.9" class="shrink-0" />
          <span :class="collapsed ? 'lg:hidden' : ''">{{ n.label }}</span>
        </RouterLink>
      </nav>

      <!-- Bottom nav -->
      <div class="space-y-1 border-t border-stone-100 px-3 py-3" :class="collapsed ? 'lg:px-2' : ''">
        <RouterLink
          v-for="n in bottomNav"
          :key="n.to"
          :to="n.to"
          :class="[linkBase, collapsed ? linkCollapsed : '']"
          :active-class="linkActive"
          :aria-label="n.label"
          @mouseenter="showTip($event, n.label)"
          @mouseleave="hideTip"
          @focus="showTip($event, n.label)"
          @blur="hideTip"
        >
          <component :is="n.icon" :size="18" :stroke-width="1.9" class="shrink-0" />
          <span :class="collapsed ? 'lg:hidden' : ''">{{ n.label }}</span>
        </RouterLink>
        <button
          type="button"
          :class="[linkBase, 'w-full hover:!bg-red-50 hover:!text-red-600', collapsed ? linkCollapsed : '']"
          aria-label="Sign out"
          @mouseenter="showTip($event, 'Sign out')"
          @mouseleave="hideTip"
          @focus="showTip($event, 'Sign out')"
          @blur="hideTip"
          @click="logout"
        >
          <LogOut :size="18" :stroke-width="1.9" class="shrink-0" />
          <span :class="collapsed ? 'lg:hidden' : ''">Sign out</span>
        </button>
      </div>
    </aside>

    <!-- Collapsed nav tooltip (teleported so overflow can't clip it) -->
    <Teleport to="body">
      <div
        v-if="tip && collapsed"
        role="tooltip"
        class="pointer-events-none fixed z-[100] -translate-y-1/2 whitespace-nowrap rounded-md bg-ink px-2.5 py-1.5 text-xs font-medium text-white shadow-lg"
        :style="{ left: tip.x + 'px', top: tip.y + 'px' }"
      >{{ tip.label }}</div>
    </Teleport>

    <!-- ── MAIN CONTENT ──────────────────────────────────── -->
    <div class="flex min-w-0 flex-1 flex-col">
      <header class="flex items-center gap-3 border-b border-stone-200 bg-white px-3 py-3 pt-[max(0.75rem,env(safe-area-inset-top))] sm:px-4 lg:hidden">
        <button
          class="shrink-0 rounded-md p-1.5 text-stone-600 hover:bg-stone-50"
          aria-label="Open menu"
          @click="sidebarOpen = true"
        >
          <Menu :size="22" />
        </button>
        <BrandLogo :height="40" label />
      </header>

      <main class="min-w-0 flex-1 overflow-x-auto p-3 sm:p-6 lg:overflow-x-visible lg:p-8">
        <slot />
      </main>
    </div>
  </div>
</template>

<style scoped>
.overlay-enter-active, .overlay-leave-active { transition: opacity 200ms ease; }
.overlay-enter-from, .overlay-leave-to { opacity: 0; }
</style>
