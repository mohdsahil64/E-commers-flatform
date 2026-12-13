<script setup lang="ts">
import { ref, computed, watch, onMounted, type Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  SlidersHorizontal, X, Search, ChevronLeft, LayoutGrid,
  Shirt, Footprints, Layers, Sparkles, Baby, UserRound,
} from 'lucide-vue-next'
import type { ListingCard, Brand, Category } from '@zolido/types'
import { pub } from '@/api'
import { seoOrigin, useSeo } from '@/composables/useSeo'
import { humanizeSlug } from '@/seo'
import ProductCard from '@/components/ProductCard.vue'

const props  = defineProps<{ gender?: string }>()
const route  = useRoute()
const router = useRouter()
const { set: setSeo } = useSeo()

const products   = ref<ListingCard[]>([])
const brands     = ref<Brand[]>([])
const total      = ref(0)
const loading    = ref(true)
const error      = ref('')
const page       = ref(1)
const PAGE_SIZE  = 24
const filterOpen = ref(false)

const sortVal     = ref((route.query.sort as string) || 'relevance')
const typeVal     = ref((route.query.category as string) || '')
const brandVal    = ref((route.query.brand as string) || '')
const seasonVal   = ref((route.query.season as string) || '')
const minPrice    = ref((route.query.min_price as string) || '')
const maxPrice    = ref((route.query.max_price as string) || '')
const inStockOnly = ref(route.query.in_stock === '1')

type SubCat = { label: string; slug: string; icon: Component }

function iconForSlug(slug: string, name = ''): Component {
  const s = `${slug} ${name}`.toLowerCase()
  if (/shoe|footwear|sneaker/.test(s)) return Footprints
  if (/jean|trouser|pant|bottom/.test(s)) return Layers
  if (/t-?shirt|shirt|topwear|top\b/.test(s)) return Shirt
  if (/dress|kurta|saree|ethnic|girl|women/.test(s)) return UserRound
  if (/boy|kid|child/.test(s)) return Baby
  return Sparkles
}

/** Gender-specific + shared type categories (all possible filters). */
const FALLBACK_SUBCATS: Record<string, SubCat[]> = {
  men: [
    { label: 'T-Shirts', slug: 'men-tshirts', icon: Shirt },
    { label: 'Shirts', slug: 'men-shirts', icon: Shirt },
    { label: 'Jeans', slug: 'men-jeans', icon: Layers },
    { label: 'Trousers', slug: 'men-trousers', icon: Layers },
    { label: 'Topwear', slug: 'men-topwear', icon: Sparkles },
    { label: 'Bottomwear', slug: 'men-bottomwear', icon: LayoutGrid },
    { label: 'Upperwear', slug: 'upperwear', icon: Shirt },
    { label: 'Innerwear', slug: 'innerwear', icon: Sparkles },
    { label: 'Underwear', slug: 'underwear', icon: LayoutGrid },
    { label: 'Shoes', slug: 'shoes', icon: Footprints },
  ],
  women: [
    { label: 'Kurtas', slug: 'women-kurtas', icon: UserRound },
    { label: 'Sarees', slug: 'women-sarees', icon: Sparkles },
    { label: 'Dresses', slug: 'women-dresses', icon: UserRound },
    { label: 'Tops', slug: 'women-tops', icon: Shirt },
    { label: 'Ethnic', slug: 'women-ethnic', icon: Sparkles },
    { label: 'Western', slug: 'women-western', icon: UserRound },
    { label: 'Upperwear', slug: 'upperwear', icon: Shirt },
    { label: 'Bottomwear', slug: 'bottomwear', icon: Layers },
    { label: 'Innerwear', slug: 'innerwear', icon: Sparkles },
    { label: 'Underwear', slug: 'underwear', icon: LayoutGrid },
    { label: 'Shoes', slug: 'shoes', icon: Footprints },
  ],
  boys: [
    { label: 'T-Shirts', slug: 'boys-tshirts', icon: Baby },
    { label: 'Clothing', slug: 'boys-clothing', icon: Shirt },
    { label: 'Upperwear', slug: 'upperwear', icon: Shirt },
    { label: 'Bottomwear', slug: 'bottomwear', icon: Layers },
    { label: 'Innerwear', slug: 'innerwear', icon: Sparkles },
    { label: 'Underwear', slug: 'underwear', icon: LayoutGrid },
    { label: 'Shoes', slug: 'shoes', icon: Footprints },
  ],
  girls: [
    { label: 'Dresses', slug: 'girls-dresses', icon: Sparkles },
    { label: 'Clothing', slug: 'girls-clothing', icon: UserRound },
    { label: 'Upperwear', slug: 'upperwear', icon: Shirt },
    { label: 'Bottomwear', slug: 'bottomwear', icon: Layers },
    { label: 'Innerwear', slug: 'innerwear', icon: Sparkles },
    { label: 'Underwear', slug: 'underwear', icon: LayoutGrid },
    { label: 'Shoes', slug: 'shoes', icon: Footprints },
  ],
}

const TYPE_FILTERS: SubCat[] = [
  { slug: 'upperwear', label: 'Upperwear', icon: Shirt },
  { slug: 'bottomwear', label: 'Bottomwear', icon: Layers },
  { slug: 'innerwear', label: 'Innerwear', icon: Sparkles },
  { slug: 'underwear', label: 'Underwear', icon: LayoutGrid },
  { slug: 'shoes', label: 'Shoes', icon: Footprints },
]

const genderSubcats = ref<SubCat[]>([])

function mergeCats(...lists: SubCat[][]): SubCat[] {
  const out: SubCat[] = []
  for (const list of lists) {
    for (const c of list) {
      if (!out.some(x => x.slug === c.slug)) out.push(c)
    }
  }
  return out
}

function flattenGenderCats(nodes: Category[], gender: string, out: SubCat[] = []): SubCat[] {
  const prefix = `${gender}-`
  for (const n of nodes) {
    if (n.children?.length) flattenGenderCats(n.children, gender, out)
    if (n.slug.startsWith(prefix) && n.is_active !== false) {
      if (!out.some(x => x.slug === n.slug)) {
        out.push({ label: n.name, slug: n.slug, icon: iconForSlug(n.slug, n.name) })
      }
    }
  }
  return out
}

function flattenNeutralTypes(nodes: Category[], out: SubCat[] = []): SubCat[] {
  const neutrals = new Set(TYPE_FILTERS.map(t => t.slug))
  for (const n of nodes) {
    if (n.children?.length) flattenNeutralTypes(n.children, out)
    if (neutrals.has(n.slug) && n.is_active !== false && !out.some(x => x.slug === n.slug)) {
      out.push({ label: n.name, slug: n.slug, icon: iconForSlug(n.slug, n.name) })
    }
  }
  return out
}

async function loadGenderSubcats() {
  if (!props.gender) { genderSubcats.value = []; return }
  const fallback = FALLBACK_SUBCATS[props.gender] || []
  try {
    const tree = await pub.categories()
    const fromApi = flattenGenderCats(tree || [], props.gender)
    const neutrals = flattenNeutralTypes(tree || [])
    genderSubcats.value = mergeCats(fromApi, neutrals, fallback)
  } catch {
    genderSubcats.value = fallback
  }
}

/** Icon row: All + every possible category for this page. */
const topIcons = computed(() => {
  if (props.gender) return genderSubcats.value
  return TYPE_FILTERS
})

function selectSubcat(slug: string) {
  // '' = All
  typeVal.value = typeVal.value === slug ? '' : slug
  applyFilters()
}

function selectAll() {
  typeVal.value = ''
  applyFilters()
}

const SORT_OPTIONS = [
  { value: 'relevance',  label: 'Relevance' },
  { value: 'newest',     label: 'Newest' },
  { value: 'popularity', label: 'Most Popular' },
  { value: 'price_asc',  label: 'Price: Low → High' },
  { value: 'price_desc', label: 'Price: High → Low' },
  { value: 'rating',     label: 'Top Rated' },
]

const SEASON_OPTIONS = [
  { value: '',       label: 'All seasons' },
  { value: 'summer', label: 'Summer' },
  { value: 'winter', label: 'Winter' },
]

const pageTitle = computed(() => {
  if (props.gender) return props.gender.charAt(0).toUpperCase() + props.gender.slice(1)
  if (route.name === 'search')     return route.query.q ? `“${route.query.q}”` : 'Search'
  if (route.name === 'category')   return String(route.params.slug || '')
  if (route.name === 'collection') return String(route.params.slug || '')
  return 'All Products'
})

const activeFilterCount = computed(() => {
  let n = 0
  if (sortVal.value && sortVal.value !== 'relevance') n++
  if (typeVal.value && route.name !== 'category') n++
  if (brandVal.value) n++
  if (seasonVal.value) n++
  if (minPrice.value || maxPrice.value) n++
  if (inStockOnly.value) n++
  return n
})

function syncFromRoute() {
  sortVal.value = (route.query.sort as string) || 'relevance'
  typeVal.value = route.name === 'category'
    ? String(route.params.slug || '')
    : ((route.query.category as string) || '')
  brandVal.value    = (route.query.brand as string) || ''
  seasonVal.value   = (route.query.season as string) || ''
  minPrice.value    = (route.query.min_price as string) || ''
  maxPrice.value    = (route.query.max_price as string) || ''
  inStockOnly.value = route.query.in_stock === '1'
}

function buildParams() {
  const p: Record<string, unknown> = {
    page: page.value,
    page_size: PAGE_SIZE,
    sort: sortVal.value,
  }
  if (props.gender) p.gender = props.gender
  if (route.name === 'collection') p.collection = route.params.slug
  if (route.name === 'search') p.q = route.query.q
  if (route.name === 'category') p.category = route.params.slug
  else if (typeVal.value) p.category = typeVal.value
  if (brandVal.value) p.brand = brandVal.value
  if (minPrice.value) p.min_price = minPrice.value
  if (maxPrice.value) p.max_price = maxPrice.value
  if (inStockOnly.value) p.in_stock = '1'
  if (seasonVal.value) p.season = seasonVal.value
  if (route.query.seller) p.seller = route.query.seller
  return p
}

function listingLabel(): string {
  if (props.gender === 'men') return "Men's Fashion"
  if (props.gender === 'women') return "Women's Fashion"
  if (props.gender === 'boys') return "Boys' Fashion"
  if (props.gender === 'girls') return "Girls' Fashion"
  if (route.name === 'category' || route.name === 'collection') return humanizeSlug(String(route.params.slug || 'Fashion'))
  return 'Fashion'
}

function applyListingSeo(items: ListingCard[] = []) {
  const label = listingLabel()
  const description = `Shop ${label} on ZOLIDO. Fashion from trusted sellers, with fast delivery and easy returns across India.`
  const origin = seoOrigin()
  const url = origin + route.path
  setSeo({
    title: props.gender ? `${label} — Shop Online` : `${label} — Buy Online`,
    description,
    keywords: `${label}, buy ${label} online, ZOLIDO, ZOLIDO fashion, ${label} India`,
    canonicalPath: route.path,
    jsonLd: {
      '@context': 'https://schema.org',
      '@type': 'CollectionPage',
      name: label,
      description,
      url,
      mainEntity: {
        '@type': 'ItemList',
        itemListElement: items.slice(0, 24).map((item, i) => ({
          '@type': 'ListItem',
          position: i + 1,
          name: item.title,
          url: `${origin}/product/${item.slug}`,
        })),
      },
    },
  })
}

async function load() {
  loading.value = true
  error.value = ''
  applyListingSeo()
  try {
    const res = await pub.products(buildParams())
    products.value = (res.data as ListingCard[]) || []
    total.value = res.meta?.total || 0
    applyListingSeo(products.value)
  } catch {
    error.value = 'Failed to load products. Please try again.'
  } finally {
    loading.value = false
  }
}

function filterQuery() {
  return {
    q: route.name === 'search' ? route.query.q : undefined,
    seller: route.query.seller || undefined,
    sort: sortVal.value !== 'relevance' ? sortVal.value : undefined,
    category: route.name !== 'category' && typeVal.value ? typeVal.value : undefined,
    brand: brandVal.value || undefined,
    season: seasonVal.value || undefined,
    min_price: minPrice.value || undefined,
    max_price: maxPrice.value || undefined,
    in_stock: inStockOnly.value ? '1' : undefined,
  }
}

function applyFilters() {
  page.value = 1
  filterOpen.value = false
  router.replace({ path: route.path, query: filterQuery() })
  load()
}

function resetFilters() {
  sortVal.value = 'relevance'
  if (route.name !== 'category') typeVal.value = ''
  brandVal.value = ''
  seasonVal.value = ''
  minPrice.value = ''
  maxPrice.value = ''
  inStockOnly.value = false
  page.value = 1
  filterOpen.value = false
  router.replace({
    path: route.path,
    query: route.name === 'search' ? { q: route.query.q } : {},
  })
  load()
}

function goBack() {
  if (props.gender) {
    router.push(`/${props.gender}`)
    return
  }
  router.push('/')
}

const totalPages = computed(() => Math.ceil(total.value / PAGE_SIZE))

function goPage(n: number) {
  page.value = n
  window.scrollTo({ top: 0, behavior: 'smooth' })
  load()
}

onMounted(async () => {
  syncFromRoute()
  pub.brands().then(b => { brands.value = (b || []).filter(x => x.is_active) }).catch(() => {})
  await Promise.all([loadGenderSubcats(), load()])
})

watch(() => route.fullPath, () => {
  syncFromRoute()
  page.value = 1
  load()
})

watch(() => props.gender, () => { void loadGenderSubcats() })

const skeletonCards = Array.from({ length: 12 })
</script>

<template>
  <div class="listing">
    <!-- Compact top bar: back · title · filters -->
    <header class="listing__bar sticky top-0 z-10 -mx-3 mb-3 flex items-center gap-2 border-b border-stone-100 bg-white/95 px-3 py-2 backdrop-blur-sm sm:-mx-6 sm:px-0">
      <button
        type="button"
        class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-stone-600 hover:bg-stone-100"
        :aria-label="props.gender ? `Back to ${props.gender}` : 'Back to home'"
        @click="goBack"
      >
        <ChevronLeft :size="20" />
      </button>

      <div class="min-w-0 flex-1">
        <h1 class="truncate text-sm font-semibold capitalize leading-tight text-ink sm:text-base">{{ pageTitle }}</h1>
        <p class="text-[11px] leading-none text-stone-400">{{ loading ? '…' : `${total} items` }}</p>
      </div>

      <button
        type="button"
        class="relative inline-flex h-8 shrink-0 items-center gap-1 rounded-full border border-stone-200 bg-white px-3 text-xs font-semibold text-ink hover:bg-stone-50"
        aria-label="Open filters"
        @click="filterOpen = true"
      >
        <SlidersHorizontal :size="14" />
        Filter
        <span
          v-if="activeFilterCount"
          class="flex h-4 min-w-4 items-center justify-center rounded-full bg-accent px-1 text-[9px] font-bold text-white"
        >{{ activeFilterCount }}</span>
      </button>
    </header>

    <!-- Compact Lucide category chips — All + every possible type -->
    <section v-if="topIcons.length" class="mb-6 sm:mb-8" aria-label="Categories">
      <div class="flex gap-2 overflow-x-auto pb-0.5 scrollbar-hide">
        <button
          type="button"
          class="group flex w-[3.35rem] shrink-0 flex-col items-center gap-0.5"
          aria-label="All products"
          @click="selectAll"
        >
          <span
            :class="[
              'flex h-9 w-9 items-center justify-center rounded-xl transition-transform group-hover:-translate-y-0.5',
              !typeVal ? 'bg-ink text-white shadow-sm' : 'bg-accent-soft text-accent ring-1 ring-accent/15',
            ]"
          >
            <LayoutGrid :size="16" stroke-width="1.75" />
          </span>
          <span class="w-full truncate text-center text-[9px] font-semibold leading-tight text-stone-700">All</span>
        </button>

        <button
          v-for="c in topIcons"
          :key="c.slug"
          type="button"
          class="group flex w-[3.35rem] shrink-0 flex-col items-center gap-0.5"
          :aria-label="c.label"
          :aria-pressed="typeVal === c.slug"
          @click="selectSubcat(c.slug)"
        >
          <span
            :class="[
              'flex h-9 w-9 items-center justify-center rounded-xl transition-transform group-hover:-translate-y-0.5',
              typeVal === c.slug ? 'bg-ink text-white shadow-sm' : 'bg-accent-soft text-accent ring-1 ring-accent/15',
            ]"
          >
            <component :is="c.icon" :size="16" stroke-width="1.75" />
          </span>
          <span class="w-full truncate text-center text-[9px] font-semibold leading-tight text-stone-700">{{ c.label }}</span>
        </button>
      </div>
    </section>

    <!-- Error -->
    <div v-if="error" class="rounded-lg border border-red-200 bg-red-50 p-4 text-center">
      <p class="text-sm text-red-600">{{ error }}</p>
      <button type="button" class="btn-ghost btn-sm mt-2" @click="load">Try again</button>
    </div>

    <!-- Loading grid -->
    <div v-else-if="loading" class="grid grid-cols-2 gap-2.5 xs:grid-cols-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
      <div v-for="(_, i) in skeletonCards" :key="i" class="overflow-hidden rounded-lg border border-stone-200">
        <div class="skeleton aspect-[3/4] w-full" />
        <div class="space-y-2 p-2">
          <div class="skeleton h-2.5 w-1/2 rounded" />
          <div class="skeleton h-3 w-full rounded" />
          <div class="skeleton h-3 w-1/3 rounded" />
        </div>
      </div>
    </div>

    <!-- Empty -->
    <div v-else-if="!products.length" class="flex flex-col items-center justify-center rounded-xl bg-stone-50 py-14 text-center">
      <Search :size="32" class="mb-2 text-stone-300" />
      <p class="text-sm font-medium text-stone-700">No products found</p>
      <button type="button" class="mt-3 text-xs font-semibold text-accent" @click="resetFilters">Clear filters</button>
    </div>

    <!-- Multi-row grid (not one horizontal slide) -->
    <div v-else>
      <div class="grid grid-cols-2 items-stretch gap-2.5 xs:grid-cols-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
        <ProductCard v-for="p in products" :key="p.product_id" :product="p" compact />
      </div>
      <div v-if="totalPages > 1" class="mt-5 flex items-center justify-center gap-2">
        <button type="button" class="btn-ghost btn-sm" :disabled="page <= 1" @click="goPage(page - 1)">Prev</button>
        <span class="text-xs text-stone-500">{{ page }} / {{ totalPages }}</span>
        <button type="button" class="btn-ghost btn-sm" :disabled="page >= totalPages" @click="goPage(page + 1)">Next</button>
      </div>
    </div>

    <!-- Unified filter sheet — Type (Upperwear…) lives only here -->
    <transition name="overlay">
      <div v-if="filterOpen" class="fixed inset-0 z-40 bg-black/40" @click="filterOpen = false" />
    </transition>

    <transition name="drawer">
      <div
        v-if="filterOpen"
        class="fixed inset-x-0 bottom-0 z-50 max-h-[86vh] overflow-y-auto rounded-t-2xl bg-white shadow-lg sm:inset-y-0 sm:left-auto sm:right-0 sm:max-h-none sm:w-[20.5rem] sm:rounded-none sm:rounded-l-2xl"
        role="dialog"
        aria-label="Filters"
      >
        <div class="sticky top-0 z-[1] flex items-center justify-between border-b border-stone-100 bg-white px-4 py-3">
          <p class="text-sm font-semibold text-ink">Filters</p>
          <button type="button" class="rounded-md p-1 text-stone-400 hover:bg-stone-50 hover:text-ink" aria-label="Close" @click="filterOpen = false">
            <X :size="18" />
          </button>
        </div>

        <div class="space-y-4 px-4 py-4 pb-[max(1rem,env(safe-area-inset-bottom))]">
          <div>
            <p class="mb-1.5 text-xs font-semibold uppercase tracking-wide text-stone-400">Sort</p>
            <select v-model="sortVal" class="select w-full">
              <option v-for="o in SORT_OPTIONS" :key="o.value" :value="o.value">{{ o.label }}</option>
            </select>
          </div>

          <div v-if="route.name !== 'category' && topIcons.length">
            <p class="mb-1.5 text-xs font-semibold uppercase tracking-wide text-stone-400">Category</p>
            <div class="flex flex-wrap gap-1.5">
              <button
                type="button"
                :class="[
                  'rounded-full border px-2.5 py-1 text-xs font-medium transition-colors',
                  !typeVal ? 'border-ink bg-ink text-white' : 'border-stone-200 text-stone-600',
                ]"
                @click="typeVal = ''"
              >All</button>
              <button
                v-for="t in topIcons"
                :key="t.slug"
                type="button"
                :class="[
                  'rounded-full border px-2.5 py-1 text-xs font-medium transition-colors',
                  typeVal === t.slug ? 'border-ink bg-ink text-white' : 'border-stone-200 text-stone-600',
                ]"
                @click="typeVal = typeVal === t.slug ? '' : t.slug"
              >{{ t.label }}</button>
            </div>
          </div>

          <div>
            <p class="mb-1.5 text-xs font-semibold uppercase tracking-wide text-stone-400">Brand</p>
            <select v-model="brandVal" class="select w-full">
              <option value="">All brands</option>
              <option v-for="b in brands" :key="b.id" :value="b.slug">{{ b.name }}</option>
            </select>
          </div>

          <div>
            <p class="mb-1.5 text-xs font-semibold uppercase tracking-wide text-stone-400">Season</p>
            <select v-model="seasonVal" class="select w-full">
              <option v-for="o in SEASON_OPTIONS" :key="o.value || 'all'" :value="o.value">{{ o.label }}</option>
            </select>
          </div>

          <div>
            <p class="mb-1.5 text-xs font-semibold uppercase tracking-wide text-stone-400">Price</p>
            <div class="flex items-center gap-2">
              <input v-model="minPrice" type="number" inputmode="numeric" placeholder="Min ₹" class="input" min="0" />
              <span class="text-stone-300">–</span>
              <input v-model="maxPrice" type="number" inputmode="numeric" placeholder="Max ₹" class="input" min="0" />
            </div>
          </div>

          <label class="flex cursor-pointer items-center gap-2">
            <input v-model="inStockOnly" type="checkbox" class="h-4 w-4 rounded border-stone-300 accent-accent" />
            <span class="text-sm text-stone-700">In stock only</span>
          </label>

          <div class="flex gap-2 pt-1">
            <button type="button" class="btn-ghost flex-1" @click="resetFilters">Reset</button>
            <button type="button" class="btn-primary flex-1" @click="applyFilters">Apply</button>
          </div>
        </div>
      </div>
    </transition>
  </div>
</template>

<style scoped>
.overlay-enter-active, .overlay-leave-active { transition: opacity 180ms ease; }
.overlay-enter-from, .overlay-leave-to { opacity: 0; }

.drawer-enter-active, .drawer-leave-active { transition: transform 240ms ease; }
.drawer-enter-from, .drawer-leave-to { transform: translateY(100%); }
@media (min-width: 640px) {
  .drawer-enter-from, .drawer-leave-to { transform: translateX(100%); }
}
</style>
