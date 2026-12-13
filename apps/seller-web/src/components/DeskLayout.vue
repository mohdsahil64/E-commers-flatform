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
        'fixed inset-y-0 left-0 z-40 flex flex-col border-r border-stone-200 bg-white pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)] transition-[width,transform] duration-200 ease-out lg:static lg:translate-x-0',
        sidebarOpen ? 'translate-x-0' : '-translate-x-full',
        // Mobile drawer always full-width labels; desktop respects collapse.
        'w-[min(15rem,85vw)]',
        collapsed ? 'lg:w-[4.25rem]' : 'lg:w-60',
      ]"
      role="navigation"
      aria-label="Seller desk navigation"
      :aria-expanded="!collapsed"
    >
      <!-- Logo + collapse / close (top) -->
      <div
        class="flex items-center border-b border-stone-200 py-3"
        :class="collapsed ? 'lg:flex-col lg:gap-2 lg:px-2' : 'justify-between gap-2 px-3'"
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
          class="hidden shrink-0 rounded-md p-1.5 text-stone-500 hover:bg-stone-50 hover:text-ink lg:inline-flex"
          :aria-label="collapsed ? 'Expand sidebar' : 'Collapse sidebar'"
          :title="collapsed ? 'Expand' : 'Collapse'"
          @click="toggleCollapse"
        >
          <PanelLeftOpen v-if="collapsed" :size="18" />
          <PanelLeftClose v-else :size="18" />
        </button>
        <!-- Mobile: close drawer -->
        <button
          class="rounded p-1 text-stone-400 hover:bg-stone-50 lg:hidden"
          @click="sidebarOpen = false"
          aria-label="Close menu"
        >
          <X :size="18" />
        </button>
      </div>

      <!-- Seller info -->
      <div
        v-if="store.user"
        class="border-b border-stone-100 py-3"
        :class="collapsed ? 'lg:flex lg:justify-center lg:px-2' : 'px-4'"
      >
        <div
          class="flex items-center gap-3"
          :class="collapsed ? 'lg:justify-center' : ''"
          :title="collapsed ? `${store.user.full_name} · ${store.user.email}` : undefined"
        >
          <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-stone-900">
            <Store :size="14" class="text-white" />
          </div>
          <div class="min-w-0 lg:data-[hide]:hidden" :class="collapsed ? 'lg:hidden' : ''">
            <p class="truncate text-xs font-semibold text-ink">{{ store.user.full_name }}</p>
            <p class="truncate text-xs text-stone-400">{{ store.user.email }}</p>
          </div>
        </div>
      </div>

      <!-- Main nav -->
      <nav class="flex-1 overflow-y-auto p-2" aria-label="Main navigation">
        <RouterLink
          v-for="n in nav"
          :key="n.to"
          :to="n.to"
          :end="n.end"
          class="flex items-center rounded-md py-2 text-sm text-stone-600 transition-colors hover:bg-stone-50 hover:text-ink"
          :class="collapsed ? 'lg:justify-center lg:px-0' : 'gap-3 px-3'"
          active-class="bg-stone-100 text-ink font-medium"
          :aria-label="n.label"
          @mouseenter="showTip($event, n.label)"
          @mouseleave="hideTip"
          @focus="showTip($event, n.label)"
          @blur="hideTip"
        >
          <component :is="n.icon" :size="16" class="shrink-0" />
          <span :class="collapsed ? 'lg:hidden' : ''">{{ n.label }}</span>
        </RouterLink>
      </nav>

      <!-- Bottom nav -->
      <div class="border-t border-stone-200 p-2">
        <RouterLink
          v-for="n in bottomNav"
          :key="n.to"
          :to="n.to"
          class="flex items-center rounded-md py-2 text-sm text-stone-600 transition-colors hover:bg-stone-50 hover:text-ink"
          :class="collapsed ? 'lg:justify-center lg:px-0' : 'gap-3 px-3'"
          active-class="bg-stone-100 text-ink font-medium"
          :aria-label="n.label"
          @mouseenter="showTip($event, n.label)"
          @mouseleave="hideTip"
          @focus="showTip($event, n.label)"
          @blur="hideTip"
        >
          <component :is="n.icon" :size="16" class="shrink-0" />
          <span :class="collapsed ? 'lg:hidden' : ''">{{ n.label }}</span>
        </RouterLink>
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
          <LogOut :size="16" class="shrink-0" />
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
