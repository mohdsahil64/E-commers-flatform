<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import { ArrowRight, Store } from 'lucide-vue-next'
import iconMen from '@/assets/man.png'
import iconWomen from '@/assets/whoman.png'
import iconBoys from '@/assets/boys.png'
import iconGirls from '@/assets/girls.png'
import iconNew from '@/assets/new.png'
import iconCollections from '@/assets/collection.png'
import type { ListingCard, Banner } from '@zolido/types'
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
    const [b, na, tr, su, wi] = await Promise.all([
      pub.banners('home_hero').catch(() => []),
      pub.products({ sort: 'newest',     page_size: 20 }).catch(() => ({ data: [] })),
      pub.products({ sort: 'popularity', page_size: 20 }).catch(() => ({ data: [] })),
      pub.products({ season: 'summer', sort: 'popularity', page_size: 20 }).catch(() => ({ data: [] })),
      pub.products({ season: 'winter', sort: 'popularity', page_size: 20 }).catch(() => ({ data: [] })),
    ])
    // Only DB-configured banners are shown (the hardcoded house promo image
    // has been removed).
    const apiBanners = (b as Banner[]).slice().sort((x, y) => x.sort_order - y.sort_order)
    banners.value = [...apiBanners]
    newArrivals.value = ((na as { data?: ListingCard[] }).data) || []
    trending.value    = ((tr as { data?: ListingCard[] }).data) || []
    summer.value      = ((su as { data?: ListingCard[] }).data) || []
    winter.value      = ((wi as { data?: ListingCard[] }).data) || []
  } finally {
    loading.value = false
  }
})

/* Deliver-to bar lives in the sticky header (AppLayout) — no gap on home. */
const categories = [
  { label: 'Men',         to: '/men',                      icon: iconMen },
  { label: 'Women',       to: '/women',                    icon: iconWomen },
  { label: 'Boys',        to: '/boys',                     icon: iconBoys },
  { label: 'Girls',       to: '/girls',                    icon: iconGirls },
  { label: 'New',         to: '/collections/new-arrivals', icon: iconNew },
  { label: 'Collections', to: '/collections',              icon: iconCollections },
]
</script>

<template>
  <div class="space-y-8 sm:space-y-12">
    <h1 class="sr-only">ZOLIDO — Premium Fashion &amp; Lifestyle Marketplace</h1>

    <!-- ── CATEGORY TILES ── -->
    <section aria-label="Shop by category" class="!mt-0">
      <div class="flex gap-2.5 overflow-x-auto pb-0.5 scrollbar-hide sm:gap-3">
        <RouterLink
          v-for="c in categories"
          :key="c.to"
          :to="c.to"
          class="group flex w-[4.25rem] shrink-0 flex-col items-center gap-1 sm:w-[4.75rem]"
          :aria-label="`Shop ${c.label}`"
        >
          <img
            :src="c.icon"
            :alt="c.label"
            class="h-14 w-14 object-contain transition-transform group-hover:-translate-y-0.5 group-active:scale-[0.97] sm:h-16 sm:w-16"
            loading="lazy"
          />
          <span class="w-full truncate text-center text-[10px] font-semibold leading-tight text-stone-700 sm:text-[11px]">
            {{ c.label }}
          </span>
        </RouterLink>
      </div>
    </section>

    <!-- ── HERO BANNER (admin-controlled, auto-sliding) ───────── -->
    <div v-if="loading">
      <div class="skeleton h-40 w-full rounded-2xl xs:h-44 sm:h-64 lg:h-80" />
    </div>
    <BannerSlider v-else-if="banners.length" :banners="banners" />
    <!-- Fallback when no banners are configured -->
    <section v-else class="overflow-hidden rounded-2xl">
      <div class="flex h-40 flex-col items-start justify-end bg-gradient-to-br from-accent to-accent-dark p-5 xs:h-44 sm:h-64 sm:p-8 lg:h-80">
        <p class="mb-2 text-xs font-medium uppercase tracking-widest text-white/70">New Season</p>
        <h2 class="max-w-lg text-3xl font-semibold text-white sm:text-4xl">Everyday fashion, thoughtfully made.</h2>
        <RouterLink to="/women" class="mt-5 inline-flex items-center gap-2 rounded-md bg-white px-5 py-2.5 text-sm font-medium text-ink hover:bg-stone-100">
          Shop now <ArrowRight :size="15" />
        </RouterLink>
      </div>
    </section>

    <!-- ── NEW ARRIVALS ──────────────────────────────────────── -->
    <section aria-labelledby="new-arrivals-heading">
      <div class="mb-4 flex items-center justify-between">
        <h2 id="new-arrivals-heading" class="text-h3">New Arrivals</h2>
        <RouterLink to="/search?sort=newest" class="flex items-center gap-1 text-sm font-medium text-accent hover:text-accent-dark">
          View all <ArrowRight :size="14" />
        </RouterLink>
      </div>
      <div v-if="!loading && !newArrivals.length" class="rounded-xl border border-stone-200 bg-stone-50 p-8 text-center">
        <p class="text-sm text-stone-500">No new arrivals yet. Check back soon.</p>
      </div>
      <ProductCarousel v-else :products="newArrivals" :loading="loading" />
    </section>

    <!-- ── TRENDING NOW ──────────────────────────────────────── -->
    <section v-if="loading || trending.length" aria-labelledby="trending-heading">
      <div class="mb-4 flex items-center justify-between">
        <h2 id="trending-heading" class="text-h3">Trending Now</h2>
        <RouterLink to="/search?sort=popularity" class="flex items-center gap-1 text-sm font-medium text-accent hover:text-accent-dark">
          View all <ArrowRight :size="14" />
        </RouterLink>
      </div>
      <ProductCarousel :products="trending" :loading="loading" />
    </section>

    <!-- ── TRENDING SELLERS ──────────────────────────────────── -->
    <section v-if="trendingSellers.length" aria-labelledby="sellers-heading">
      <h2 id="sellers-heading" class="mb-4 text-h3">Trending Sellers</h2>
      <div class="space-y-6">
        <div
          v-for="s in trendingSellers"
          :key="s.slug"
          class="rounded-xl border border-stone-200 p-3 sm:p-4"
        >
          <div class="mb-3 flex items-center justify-between gap-2">
            <RouterLink :to="`/seller/${s.slug}`" class="group flex min-w-0 items-center gap-2.5">
              <span class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-full bg-stone-100">
                <img v-if="s.logoKey" :src="resolveMediaUrl(MEDIA_BASE, s.logoKey)" :alt="s.name" class="h-full w-full object-cover" loading="lazy" />
                <Store v-else :size="17" class="text-stone-500" />
              </span>
              <span class="min-w-0">
                <span class="block truncate text-sm font-semibold text-ink group-hover:underline">{{ s.name }}</span>
                <span class="block text-xs text-stone-400">Verified seller</span>
              </span>
            </RouterLink>
            <RouterLink :to="`/seller/${s.slug}`" class="flex shrink-0 items-center gap-1 text-xs font-medium text-accent hover:text-accent-dark">
              Visit <ArrowRight :size="13" />
            </RouterLink>
          </div>
          <ProductCarousel :products="s.products" />
        </div>
      </div>
    </section>

    <!-- ── SUMMER COLLECTION ─────────────────────────────────── -->
    <section v-if="summer.length" aria-labelledby="summer-heading">
      <div class="mb-4 flex items-center justify-between">
        <h2 id="summer-heading" class="text-h3">Summer Collection</h2>
        <RouterLink to="/search?season=summer&sort=popularity" class="flex items-center gap-1 text-sm font-medium text-accent hover:text-accent-dark">
          View all <ArrowRight :size="14" />
        </RouterLink>
      </div>
      <ProductCarousel :products="summer" :loading="loading" />
    </section>

    <!-- ── WINTER COLLECTION ─────────────────────────────────── -->
    <section v-if="winter.length" aria-labelledby="winter-heading">
      <div class="mb-4 flex items-center justify-between">
        <h2 id="winter-heading" class="text-h3">Winter Collection</h2>
        <RouterLink to="/search?season=winter&sort=popularity" class="flex items-center gap-1 text-sm font-medium text-accent hover:text-accent-dark">
          View all <ArrowRight :size="14" />
        </RouterLink>
      </div>
      <ProductCarousel :products="winter" :loading="loading" />
    </section>

  </div>
</template>

<style scoped>
.scrollbar-hide { -ms-overflow-style: none; scrollbar-width: none; }
.scrollbar-hide::-webkit-scrollbar { display: none; }
</style>
