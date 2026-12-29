<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import { ArrowRight, Store } from 'lucide-vue-next'
import type { ListingCard, Banner, Category } from '@zolido/types'
import { pub, MEDIA_BASE } from '@/api'
import { resolveMediaUrl } from '@zolido/shared'
import ProductCarousel from '@/components/ProductCarousel.vue'
import BannerSlider from '@/components/BannerSlider.vue'

/* ── Data ─────────────────────────────────────────────────── */
const banners      = ref<Banner[]>([])
const newArrivals  = ref<ListingCard[]>([])
const trending     = ref<ListingCard[]>([])
const summer       = ref<ListingCard[]>([])
const winter       = ref<ListingCard[]>([])
const categoryCards = ref<Category[]>([])
const homeSections = ref<Array<{id:string;title:string;visible:boolean;sort_order:number;feed:string;view_all_label:string;view_all_url:string}>>([])
const taxonomyCategories = ref<Category[]>([])
const loading      = ref(true)

// Derived seller summaries ("Trending Sellers") built from the popular feed —
// no fabricated numbers, just real sellers that have live products.
interface SellerSummary {
  slug: string
  name: string
  logoKey: string
  products: ListingCard[]
}
const trendingSellers = computed<SellerSummary[]>(() => {
  const map = new Map<string, SellerSummary>()
  for (const p of trending.value) {
    if (!p.seller_slug) continue
    let s = map.get(p.seller_slug)
    if (!s) { s = { slug: p.seller_slug, name: p.seller_name, logoKey: p.seller_logo_key || '', products: [] }; map.set(p.seller_slug, s) }
    if (s.products.length < 12) s.products.push(p)
  }
  return Array.from(map.values()).slice(0, 6)
})

onMounted(async () => {
  try {
    const [b, na, tr, su, wi, cats, genderItems, content] = await Promise.all([
      pub.banners('home_hero').catch(() => []),
      pub.products({ sort: 'newest',     page_size: 20 }).catch(() => ({ data: [] })),
      pub.products({ sort: 'popularity', page_size: 20 }).catch(() => ({ data: [] })),
      pub.products({ season: 'summer', sort: 'popularity', page_size: 20 }).catch(() => ({ data: [] })),
      pub.products({ season: 'winter', sort: 'popularity', page_size: 20 }).catch(() => ({ data: [] })),
      pub.categories().catch(() => []),
      pub.genders().catch(() => []),
      pub.storefrontContent().catch(() => null),
    ])
    // Only DB-configured banners are shown (the hardcoded house promo image
    // has been removed).
    // Do not render seeded/demo media keys as live homepage slides.
    // A hero appears only after a real banner image has been uploaded in CMS.
    const apiBanners = (b as Banner[])
      .filter(item => !!item.image_key && !item.image_key.startsWith('seed/'))
      .slice()
      .sort((x, y) => x.sort_order - y.sort_order)
    banners.value = [...apiBanners]
    newArrivals.value = ((na as { data?: ListingCard[] }).data) || []
    trending.value    = ((tr as { data?: ListingCard[] }).data) || []
    summer.value      = ((su as { data?: ListingCard[] }).data) || []
    winter.value      = ((wi as { data?: ListingCard[] }).data) || []
    const defaults = [
      {id:'new-arrivals',title:'New Arrivals',visible:true,sort_order:1,feed:'newest',view_all_label:'View all',view_all_url:'/search?sort=newest'},
      {id:'trending-now',title:'Trending Now',visible:true,sort_order:2,feed:'popularity',view_all_label:'View all',view_all_url:'/search?sort=popularity'},
      {id:'trending-sellers',title:'Trending Sellers',visible:true,sort_order:3,feed:'seller-popularity',view_all_label:'View all',view_all_url:'/search?sort=popularity'},
      {id:'summer-collection',title:'Summer Collection',visible:true,sort_order:4,feed:'summer',view_all_label:'View all',view_all_url:'/search?season=summer&sort=popularity'},
      {id:'winter-collection',title:'Winter Collection',visible:true,sort_order:5,feed:'winter',view_all_label:'View all',view_all_url:'/search?season=winter&sort=popularity'}
    ]
    const configured = (content?.home?.sections || []) as any[]
    homeSections.value = defaults.map(fallback => ({...fallback, ...(configured.find(x => x.id===fallback.id) || {})})).sort((a:any,b:any)=>a.sort_order-b.sort_order)
    taxonomyCategories.value = cats as Category[]
    // Match Admin Catalog Taxonomy: departments first in the configured gender
    // order, then each department's categories in catalog sort_order/name order.
    const genderOrder = new Map((genderItems as Array<{ id: string; sort_order: number; name: string }>).map((g, index) => [g.id, index]))
    categoryCards.value = taxonomyCategories.value
      .filter(c => !c.parent_id && c.is_active !== false && !!c.image_key && c.show_on_home !== false)
      .sort((a, b) => (genderOrder.get(a.gender_id || '') ?? Number.MAX_SAFE_INTEGER) - (genderOrder.get(b.gender_id || '') ?? Number.MAX_SAFE_INTEGER) || a.sort_order - b.sort_order || a.name.localeCompare(b.name) || a.slug.localeCompare(b.slug))
  } finally {
    loading.value = false
  }
})

function categoryCardTitle(category: Category) {
  // Homepage cards always identify their audience, even when the category name
  // is unique today. This prevents ambiguity if another gender gets the same name.
  if (category.slug.startsWith('men-')) return `Men's ${category.name}`
  if (category.slug.startsWith('women-')) return `Women's ${category.name}`
  if (category.slug.startsWith('boys-')) return `Boys' ${category.name}`
  if (category.slug.startsWith('girls-')) return `Girls' ${category.name}`
  return category.name
}

</script>

<template>
  <div class="space-y-8 sm:space-y-12">
    <h1 class="sr-only">ZOLIDO — Premium Fashion &amp; Lifestyle Marketplace</h1>


    <!-- ── HERO BANNER (admin-controlled, auto-sliding) ───────── -->
    <div v-if="loading">
      <div class="skeleton h-40 w-full rounded-2xl xs:h-44 sm:h-64 lg:h-80" />
    </div>
    <BannerSlider v-else-if="banners.length" :banners="banners" />
    <!-- Hero slideshow frame stays in place; only the banner photo is pending. -->
    <section v-else aria-label="Hero banner slideshow" class="relative h-40 w-full overflow-hidden rounded-2xl bg-stone-100 xs:h-44 sm:h-64 lg:h-80" />

    <!-- ── SHOP BY CATEGORY (admin-managed category cards) ── -->
    <section v-if="loading || categoryCards.length" aria-labelledby="shop-by-category-heading">
      <h2 id="shop-by-category-heading" class="mb-5 text-3xl font-semibold uppercase tracking-wide text-ink sm:text-4xl">Shop by Category</h2>
      <div v-if="loading" class="grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-5" aria-hidden="true">
        <div v-for="i in 5" :key="'category-skeleton-' + i" class="overflow-hidden rounded-xl border border-stone-200">
          <div class="skeleton aspect-square w-full" />
          <div class="space-y-2 p-3">
            <div class="skeleton mx-auto h-3 w-3/4 rounded" />
            <div class="skeleton mx-auto h-3 w-1/2 rounded" />
            <div class="skeleton mx-auto h-6 w-2/3 rounded" />
          </div>
        </div>
      </div>
      <div v-else class="grid auto-rows-fr grid-cols-2 gap-3 md:grid-cols-3 lg:[grid-template-columns:repeat(5,minmax(0,1fr))]">
        <component :is="category.destination_url ? 'a' : RouterLink" v-for="category in categoryCards" :key="category.id"
          v-bind="category.destination_url ? { href: category.destination_url, target: category.destination_url.startsWith('http') ? '_blank' : undefined, rel: category.destination_url.startsWith('http') ? 'noopener noreferrer' : undefined } : { to: `/category/${category.destination_slug || category.slug}` }"
          class="group flex h-full min-w-0 flex-col overflow-hidden rounded-xl border text-center shadow-sm transition duration-200 hover:-translate-y-0.5 hover:shadow-md" :style="{ backgroundColor: category.card_bg_color || '#FFFDF8', borderColor: category.card_border_color || '#C6A15B' }">
          <div class="aspect-square overflow-hidden bg-stone-100">
            <img :src="resolveMediaUrl(MEDIA_BASE, category.image_key || '')" :alt="categoryCardTitle(category)"
              class="h-full w-full object-contain transition-transform duration-300 group-hover:scale-[1.02]" loading="lazy"/>
          </div>
          <div class="flex flex-1 flex-col items-center gap-1.5 px-2 py-3">
            <h3 class="leading-tight" :style="{ fontFamily: category.heading_font_family || 'Outfit', fontSize: (category.heading_font_size || 14) + 'px', color: category.heading_color || '#241D1B', fontWeight: 600 }">{{ categoryCardTitle(category) }}</h3>
            <p v-if="category.offer_text" class="uppercase leading-tight" :style="{ fontFamily: category.offer_font_family || 'Cormorant Garamond', fontSize: (category.offer_font_size || 20) + 'px', color: category.offer_color || '#641E2B', fontWeight: 700 }">{{ category.offer_text }}</p>
            <span class="mt-auto inline-flex items-center gap-1 rounded-sm px-2 py-1" :style="{ fontFamily: category.button_font_family || 'Outfit', fontSize: (category.button_font_size || 12) + 'px', color: category.button_text_color || '#FFFDF8', backgroundColor: category.button_bg_color || '#641E2B', fontWeight: 600 }">{{ category.cta_text || 'SHOP NOW' }} <ArrowRight :size="11"/></span>
          </div>
        </component>
      </div>
    </section>

    <!-- ── CMS-MANAGED HOMEPAGE SECTIONS ─────────────────────── -->
    <template v-for="section in homeSections.filter(s => s.visible)" :key="section.id">
    <section v-if="loading || section.id === 'new-arrivals' || section.id === 'trending-now' || (section.id === 'trending-sellers' ? trendingSellers.length > 0 : section.id === 'summer-collection' ? summer.length > 0 : winter.length > 0)" :aria-label="section.title">
      <div class="mb-4 flex items-center justify-between">
        <h2 class="text-h3">{{ section.title }}</h2>
        <RouterLink v-if="section.id !== 'trending-sellers'" :to="section.view_all_url || '/search'" class="flex items-center gap-1 text-sm font-medium text-accent hover:text-accent-dark">
          {{ section.view_all_label || 'View all' }} <ArrowRight :size="14" />
        </RouterLink>
      </div>
      <ProductCarousel v-if="section.id==='new-arrivals'" :products="newArrivals" :loading="loading" />
      <ProductCarousel v-else-if="section.id==='trending-now'" :products="section.feed==='newest'?newArrivals:trending" :loading="loading" />
      <div v-else-if="section.id==='trending-sellers'">
        <div v-if="loading" class="space-y-6" aria-hidden="true">
          <div class="rounded-xl border border-stone-200 p-3 sm:p-4"><div class="mb-3 flex items-center gap-2.5"><div class="skeleton h-9 w-9 rounded-full" /><div class="space-y-2"><div class="skeleton h-3 w-28 rounded" /><div class="skeleton h-2.5 w-20 rounded" /></div></div><ProductCarousel :products="[]" :loading="true" :skeleton-count="5" /></div>
        </div>
        <div v-else-if="trendingSellers.length" class="space-y-6">
          <div v-for="seller in trendingSellers" :key="seller.slug" class="rounded-xl border border-stone-200 p-3 sm:p-4">
            <div class="mb-3 flex items-center justify-between gap-2">
              <RouterLink :to="`/seller/${seller.slug}`" class="group flex min-w-0 items-center gap-2.5">
                <span class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-full bg-stone-100"><img v-if="seller.logoKey" :src="resolveMediaUrl(MEDIA_BASE, seller.logoKey)" :alt="seller.name" class="h-full w-full object-cover" loading="lazy" /><Store v-else :size="17" class="text-stone-500" /></span>
                <span class="min-w-0"><span class="block truncate text-sm font-semibold text-ink group-hover:underline">{{ seller.name }}</span><span class="block text-xs text-stone-400">Verified seller</span></span>
              </RouterLink>
              <RouterLink :to="`/seller/${seller.slug}`" class="flex shrink-0 items-center gap-1 text-xs font-medium text-accent hover:text-accent-dark">Visit <ArrowRight :size="13" /></RouterLink>
            </div>
            <ProductCarousel :products="seller.products" />
          </div>
        </div>
      </div>
      <ProductCarousel v-else-if="section.id==='summer-collection'" :products="summer" :loading="loading" :skeleton-count="5" />
      <ProductCarousel v-else-if="section.id==='winter-collection'" :products="winter" :loading="loading" :skeleton-count="5" />
    </section>
    </template>

  </div>
</template>

<style scoped>
.scrollbar-hide { -ms-overflow-style: none; scrollbar-width: none; }
.scrollbar-hide::-webkit-scrollbar { display: none; }
</style>
