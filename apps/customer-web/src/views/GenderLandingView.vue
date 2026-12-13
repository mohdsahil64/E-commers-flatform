<script setup lang="ts">
import { onMounted, ref, computed, watch, type Component } from 'vue'
import { RouterLink } from 'vue-router'
import {
  ArrowUpRight, LayoutGrid, Shirt, Footprints, Layers, Sparkles, Baby, UserRound,
} from 'lucide-vue-next'
import type { Category, ListingCard } from '@zolido/types'
import { pub, MEDIA_BASE } from '@/api'
import { resolveMediaUrl, BRAND } from '@zolido/shared'
import { useSeo } from '@/composables/useSeo'
import iconMen from '@/assets/man.png'
import iconWomen from '@/assets/whoman.png'
import iconBoys from '@/assets/boys.png'
import iconGirls from '@/assets/girls.png'

const props = defineProps<{ gender: string }>()
const { set: setSeo } = useSeo()

type Tile = {
  label: string
  slug: string
  description?: string
  imageKey?: string | null
  /** Resolved product/category cover URL for the tile background. */
  imageUrl?: string
  icon: Component
}

const loading = ref(true)
const tiles = ref<Tile[]>([])

const HERO: Record<string, { title: string; sub: string; icon: string }> = {
  men: {
    title: 'Men',
    sub: 'Sharp staples, weekend fits, and everyday essentials — shop the edit.',
    icon: iconMen,
  },
  women: {
    title: 'Women',
    sub: 'Ethnic, western, and everything in between — looks made to turn heads.',
    icon: iconWomen,
  },
  boys: {
    title: 'Boys',
    sub: 'Play-ready picks and school-day staples — soft, sturdy, and styled.',
    icon: iconBoys,
  },
  girls: {
    title: 'Girls',
    sub: 'Dresses, sets, and cute everyday wear — little looks with big energy.',
    icon: iconGirls,
  },
}

const FALLBACK: Record<string, Tile[]> = {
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

const NEUTRAL_SLUGS = new Set(['upperwear', 'bottomwear', 'innerwear', 'underwear', 'shoes'])

const meta = computed(() => HERO[props.gender] || {
  title: props.gender,
  sub: 'Shop the latest drops and everyday essentials.',
  icon: iconMen,
})

const featured = computed(() => tiles.value[0] || null)
const rest = computed(() => tiles.value.slice(1))
const shopAllTo = computed(() => `/${props.gender}/shop`)

function iconForSlug(slug: string, name = ''): Component {
  const s = `${slug} ${name}`.toLowerCase()
  if (/shoe|footwear|sneaker/.test(s)) return Footprints
  if (/jean|trouser|pant|bottom/.test(s)) return Layers
  if (/t-?shirt|shirt|topwear|top\b/.test(s)) return Shirt
  if (/dress|kurta|saree|ethnic|girl|women/.test(s)) return UserRound
  if (/boy|kid|child/.test(s)) return Baby
  return Sparkles
}

function cover(t: Tile) {
  if (t.imageUrl) return t.imageUrl
  if (t.imageKey) return resolveMediaUrl(MEDIA_BASE, t.imageKey)
  return ''
}

function tileTo(slug: string) {
  return { path: `/${props.gender}/shop`, query: { category: slug } }
}

function mediaUrl(key: string) {
  return key ? resolveMediaUrl(MEDIA_BASE, key) : ''
}

/** Fill tile BGs with real product photos (category match first, then gender pool). */
async function hydrateProductCovers(list: Tile[]): Promise<Tile[]> {
  const poolRes = await pub.products({
    gender: props.gender,
    sort: 'popularity',
    page_size: 48,
  }).catch(() => ({ data: [] as ListingCard[] }))
  const pool = ((poolRes as { data?: ListingCard[] }).data || []).filter(p => p.primary_image)
  const used = new Set<string>()
  let poolIdx = 0

  function nextPoolUrl(): string {
    if (!pool.length) return ''
    for (let i = 0; i < pool.length; i++) {
      const p = pool[(poolIdx + i) % pool.length]
      if (!used.has(p.product_id)) {
        used.add(p.product_id)
        poolIdx = (poolIdx + i + 1) % pool.length
        return mediaUrl(p.primary_image)
      }
    }
    // All used — cycle again
    const p = pool[poolIdx % pool.length]
    poolIdx++
    return mediaUrl(p.primary_image)
  }

  const filled = await Promise.all(list.map(async (t) => {
    if (t.imageKey) {
      return { ...t, imageUrl: mediaUrl(t.imageKey) }
    }
    try {
      const res = await pub.products({
        gender: props.gender,
        category: t.slug,
        sort: 'popularity',
        page_size: 1,
      })
      const img = (res.data as ListingCard[] | undefined)?.[0]?.primary_image
      if (img) return { ...t, imageUrl: mediaUrl(img) }
    } catch {
      /* use pool below */
    }
    return { ...t, imageUrl: nextPoolUrl() }
  }))

  return filled
}

function flattenGenderCats(nodes: Category[], gender: string, out: Tile[] = []): Tile[] {
  const prefix = `${gender}-`
  for (const n of nodes) {
    if (n.children?.length) flattenGenderCats(n.children, gender, out)
    if (n.slug.startsWith(prefix) && n.is_active !== false) {
      if (!out.some(x => x.slug === n.slug)) {
        out.push({
          label: n.name,
          slug: n.slug,
          description: n.description || undefined,
          imageKey: n.image_key,
          icon: iconForSlug(n.slug, n.name),
        })
      }
    }
  }
  return out
}

function flattenNeutrals(nodes: Category[], out: Tile[] = []): Tile[] {
  for (const n of nodes) {
    if (n.children?.length) flattenNeutrals(n.children, out)
    if (NEUTRAL_SLUGS.has(n.slug) && n.is_active !== false && !out.some(x => x.slug === n.slug)) {
      out.push({
        label: n.name,
        slug: n.slug,
        description: n.description || undefined,
        imageKey: n.image_key,
        icon: iconForSlug(n.slug, n.name),
      })
    }
  }
  return out
}

function mergeTiles(...lists: Tile[][]): Tile[] {
  const out: Tile[] = []
  for (const list of lists) {
    for (const t of list) {
      if (!out.some(x => x.slug === t.slug)) out.push(t)
    }
  }
  return out
}

function applySeo() {
  const label = `${meta.value.title}'s Fashion`
  setSeo({
    title: `${label} — Shop Online`,
    description: `Shop ${label} on ZOLIDO. ${meta.value.sub}`,
    keywords: `${meta.value.title}, ${label}, ZOLIDO fashion`,
    canonicalPath: `/${props.gender}`,
  })
}

async function load() {
  loading.value = true
  applySeo()
  const fallback = FALLBACK[props.gender] || []
  let list = fallback
  try {
    const tree = await pub.categories()
    const fromApi = flattenGenderCats(tree || [], props.gender)
    const neutrals = flattenNeutrals(tree || [])
    list = mergeTiles(fromApi, neutrals, fallback)
  } catch {
    list = fallback
  }
  try {
    tiles.value = await hydrateProductCovers(list)
  } catch {
    tiles.value = list
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.gender, load)
</script>

<template>
  <div class="gender-page -mx-3 sm:-mx-6 lg:-mx-8">
    <header class="gender-hero relative overflow-hidden px-4 pb-10 pt-6 sm:px-8 sm:pb-14 sm:pt-8 lg:px-10">
      <div class="gender-hero__glow" aria-hidden="true" />
      <div class="gender-hero__grain" aria-hidden="true" />

      <nav class="relative z-[1] mb-8 flex items-center gap-2 text-[11px] uppercase tracking-[0.18em] text-white/55" aria-label="Breadcrumb">
        <RouterLink to="/" class="transition-colors hover:text-white">Home</RouterLink>
        <span class="text-white/35">/</span>
        <span class="text-white">{{ meta.title }}</span>
      </nav>

      <div class="relative z-[1] mx-auto flex max-w-7xl items-end justify-between gap-6">
        <div class="min-w-0">
          <p class="gender-hero__brand animate-in">{{ BRAND }}</p>
          <h1 class="gender-hero__title animate-in animate-in--delay-1">
            {{ meta.title }}
          </h1>
          <p class="gender-hero__sub animate-in animate-in--delay-2">
            {{ meta.sub }}
          </p>
          <RouterLink
            :to="shopAllTo"
            class="mt-6 inline-flex items-center gap-1.5 rounded-full border border-white/40 bg-white/10 px-5 py-2.5 text-sm font-semibold text-white backdrop-blur-sm transition-all hover:-translate-y-0.5 hover:border-white hover:bg-white/20"
          >
            Shop all
            <ArrowUpRight :size="15" />
          </RouterLink>
        </div>
        <img
          :src="meta.icon"
          :alt="meta.title"
          class="gender-hero__mascot hidden shrink-0 sm:block"
          aria-hidden="true"
        />
      </div>
    </header>

    <div class="mx-auto max-w-7xl px-4 pb-12 sm:px-8 lg:px-10">
      <div v-if="loading" class="space-y-4">
        <div class="skeleton h-[min(52vw,22rem)] w-full rounded-none sm:rounded-2xl" />
        <div class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-3">
          <div v-for="i in 6" :key="i" class="skeleton aspect-[3/4] w-full rounded-xl" />
        </div>
      </div>

      <template v-else>
        <!-- Featured subcategory -->
        <RouterLink
          v-if="featured"
          :to="tileTo(featured.slug)"
          class="featured group relative mb-4 block overflow-hidden sm:mb-6 sm:rounded-2xl"
        >
          <div class="relative aspect-[16/10] w-full sm:aspect-[21/9]">
            <img
              v-if="cover(featured)"
              :src="cover(featured)"
              :alt="featured.label"
              class="absolute inset-0 h-full w-full object-cover transition-transform duration-700 ease-out group-hover:scale-[1.04]"
              loading="eager"
            />
            <div
              v-else
              class="absolute inset-0 bg-gradient-to-br from-stone-800 via-stone-700 to-ink"
            />
            <div class="absolute inset-0 bg-gradient-to-t from-black/75 via-black/25 to-transparent" />
            <div class="absolute inset-0 bg-gradient-to-r from-black/40 via-transparent to-transparent" />

            <div class="absolute inset-x-0 bottom-0 flex items-end justify-between gap-4 p-5 sm:p-8 lg:p-10">
              <div class="min-w-0">
                <span class="mb-2 inline-flex items-center gap-1.5 rounded-full bg-white/15 px-2.5 py-1 text-[10px] font-semibold uppercase tracking-[0.16em] text-white backdrop-blur-sm">
                  <Sparkles :size="11" /> Top pick
                </span>
                <h2 class="font-display text-3xl leading-tight text-white sm:text-4xl lg:text-5xl">
                  {{ featured.label }}
                </h2>
                <p v-if="featured.description" class="mt-2 max-w-xl text-sm text-white/75 line-clamp-2 sm:text-base">
                  {{ featured.description }}
                </p>
                <span class="mt-4 inline-flex items-center gap-1.5 text-sm font-semibold text-white">
                  Explore
                  <ArrowUpRight
                    :size="16"
                    class="transition-transform duration-300 group-hover:-translate-y-0.5 group-hover:translate-x-0.5"
                  />
                </span>
              </div>
              <component
                :is="featured.icon"
                :size="36"
                class="hidden shrink-0 text-white/40 sm:block"
                stroke-width="1.25"
              />
            </div>
          </div>
        </RouterLink>

        <div v-if="rest.length" class="mb-4 flex items-end justify-between gap-3 sm:mb-5">
          <div>
            <p class="text-[10px] font-semibold uppercase tracking-[0.2em] text-stone-400">Browse by type</p>
            <h2 class="font-display text-xl text-ink sm:text-2xl">Shop {{ meta.title.toLowerCase() }}</h2>
          </div>
          <p class="text-xs text-stone-400">{{ tiles.length }} categories</p>
        </div>

        <div class="grid grid-cols-2 gap-2.5 sm:gap-4 lg:grid-cols-3 lg:gap-5">
          <RouterLink
            v-for="(t, i) in rest"
            :key="t.slug"
            :to="tileTo(t.slug)"
            class="gender-tile group relative overflow-hidden bg-stone-100"
            :class="i % 5 === 0 ? 'sm:row-span-2' : ''"
          >
            <div
              class="relative w-full overflow-hidden"
              :class="i % 5 === 0 ? 'aspect-[3/4] sm:aspect-auto sm:h-full sm:min-h-[28rem]' : 'aspect-[3/4]'"
            >
              <img
                v-if="cover(t)"
                :src="cover(t)"
                :alt="t.label"
                class="absolute inset-0 h-full w-full object-cover transition-transform duration-500 ease-out group-hover:scale-105"
                loading="lazy"
              />
              <div
                v-else
                class="absolute inset-0"
                :style="{ background: `linear-gradient(145deg, hsl(${(i * 47) % 360} 18% 28%), hsl(${(i * 47 + 40) % 360} 22% 18%))` }"
              />
              <div class="absolute inset-0 bg-gradient-to-t from-black/70 via-black/10 to-transparent opacity-90 transition-opacity duration-300 group-hover:opacity-100" />

              <div class="absolute inset-x-0 bottom-0 p-3 sm:p-4">
                <div class="mb-1.5 flex h-8 w-8 items-center justify-center rounded-lg bg-white/15 text-white backdrop-blur-sm">
                  <component :is="t.icon" :size="16" stroke-width="1.75" />
                </div>
                <p class="font-display text-base leading-snug text-white sm:text-lg lg:text-xl">
                  {{ t.label }}
                </p>
                <p v-if="t.description" class="mt-0.5 line-clamp-1 text-[11px] text-white/70 sm:text-xs">
                  {{ t.description }}
                </p>
                <span class="mt-2 inline-flex items-center gap-1 text-[11px] font-semibold uppercase tracking-wider text-white/90 opacity-0 translate-y-1 transition-all duration-300 group-hover:translate-y-0 group-hover:opacity-100">
                  Shop now <ArrowUpRight :size="12" />
                </span>
              </div>
            </div>
          </RouterLink>
        </div>

        <!-- Shop-all strip -->
        <RouterLink
          :to="shopAllTo"
          class="group mt-6 flex items-center justify-between gap-4 border border-stone-200 bg-white px-4 py-4 transition-colors hover:border-ink sm:rounded-2xl sm:px-6"
        >
          <div>
            <p class="text-[10px] font-semibold uppercase tracking-[0.18em] text-stone-400">Full catalogue</p>
            <p class="font-display text-xl text-ink sm:text-2xl">See all {{ meta.title.toLowerCase() }} products</p>
          </div>
          <span class="flex h-10 w-10 items-center justify-center rounded-full bg-ink text-white transition-transform group-hover:-translate-y-0.5 group-hover:translate-x-0.5">
            <ArrowUpRight :size="18" />
          </span>
        </RouterLink>
      </template>
    </div>
  </div>
</template>

<style scoped>
.gender-page {
  background:
    radial-gradient(1200px 500px at 10% -10%, rgba(232, 90, 110, 0.08), transparent 55%),
    radial-gradient(900px 400px at 90% 0%, rgba(20, 20, 20, 0.04), transparent 50%),
    #faf9f7;
}

.gender-hero {
  background: linear-gradient(180deg, #111111 0%, #1c1c1c 55%, #faf9f7 100%);
  color: #fff;
}

.gender-hero__glow {
  position: absolute;
  inset: -20% 20% auto;
  height: 70%;
  background: radial-gradient(ellipse at center, rgba(232, 90, 110, 0.35), transparent 65%);
  pointer-events: none;
}

.gender-hero__grain {
  position: absolute;
  inset: 0;
  opacity: 0.35;
  pointer-events: none;
  background-image: url("data:image/svg+xml,%3Csvg viewBox='0 0 200 200' xmlns='http://www.w3.org/2000/svg'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.9' numOctaves='3' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)' opacity='0.4'/%3E%3C/svg%3E");
  mix-blend-mode: overlay;
}

.gender-hero__brand {
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.35em;
  text-transform: uppercase;
  color: rgba(255, 255, 255, 0.55);
}

.gender-hero__title {
  margin-top: 0.65rem;
  font-family: 'Cormorant Garamond', Georgia, serif;
  font-size: clamp(2.75rem, 9vw, 5rem);
  font-weight: 600;
  line-height: 0.95;
  letter-spacing: -0.03em;
  color: #fff;
  text-transform: capitalize;
}

.gender-hero__sub {
  margin-top: 0.85rem;
  max-width: 28rem;
  font-size: 0.95rem;
  line-height: 1.55;
  color: rgba(255, 255, 255, 0.65);
}

.gender-hero__mascot {
  width: 7.5rem;
  height: 7.5rem;
  object-fit: contain;
  filter: drop-shadow(0 12px 24px rgba(0, 0, 0, 0.35));
  opacity: 0.95;
}

.gender-tile {
  border-radius: 0.75rem;
}

@media (min-width: 640px) {
  .gender-tile {
    border-radius: 1rem;
  }
}

.animate-in {
  animation: rise 0.7s ease-out both;
}
.animate-in--delay-1 { animation-delay: 0.08s; }
.animate-in--delay-2 { animation-delay: 0.16s; }

@keyframes rise {
  from {
    opacity: 0;
    transform: translateY(12px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .animate-in,
  .animate-in--delay-1,
  .animate-in--delay-2 {
    animation: none;
  }
  .group:hover img {
    transform: none !important;
  }
}
</style>
