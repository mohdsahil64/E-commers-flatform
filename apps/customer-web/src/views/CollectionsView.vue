<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import { ArrowUpRight, Layers, Sparkles } from 'lucide-vue-next'
import type { Collection, ListingCard } from '@zolido/types'
import { pub, MEDIA_BASE } from '@/api'
import { resolveMediaUrl, BRAND } from '@zolido/shared'

type Tile = Collection & { coverUrl?: string }

const collections = ref<Tile[]>([])
const loading = ref(true)

const featured = computed(() => collections.value[0] || null)
const rest = computed(() => collections.value.slice(1))
const heroBg = computed(() => featured.value?.coverUrl || '')

function media(key: string) {
  return key ? resolveMediaUrl(MEDIA_BASE, key) : ''
}

function cover(c: Tile) {
  return c.coverUrl || (c.image_key ? media(c.image_key) : '')
}

async function hydrateCovers(list: Collection[]): Promise<Tile[]> {
  return Promise.all(list.map(async (c) => {
    if (c.image_key) {
      return { ...c, coverUrl: media(c.image_key) }
    }
    // Fallback: first product photo in this collection
    try {
      const res = await pub.products({ collection: c.slug, sort: 'popularity', page_size: 1 })
      const img = (res.data as ListingCard[] | undefined)?.[0]?.primary_image
      if (img) return { ...c, coverUrl: media(img) }
    } catch {
      /* keep empty */
    }
    try {
      const cards = await pub.collectionProducts(c.slug)
      const img = (cards as { image?: string }[])?.[0]?.image
      if (img) return { ...c, coverUrl: media(img) }
    } catch {
      /* keep empty */
    }
    return { ...c, coverUrl: '' }
  }))
}

onMounted(async () => {
  try {
    const list = await pub.collections()
    collections.value = await hydrateCovers(list || [])
  } catch {
    collections.value = []
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="collections-page -mx-3 sm:-mx-6 lg:-mx-8">
    <!-- ── HERO (full-bleed) ───────────────────────────────── -->
    <header class="collections-hero relative overflow-hidden px-4 pb-10 pt-6 sm:px-8 sm:pb-14 sm:pt-8 lg:px-10">
      <img
        v-if="heroBg"
        :src="heroBg"
        alt=""
        class="absolute inset-0 h-full w-full object-cover opacity-35"
        aria-hidden="true"
      />
      <div class="collections-hero__scrim" aria-hidden="true" />
      <div class="collections-hero__glow" aria-hidden="true" />
      <div class="collections-hero__grain" aria-hidden="true" />

      <nav class="relative z-[1] mb-8 flex items-center gap-2 text-[11px] uppercase tracking-[0.18em] text-white/55" aria-label="Breadcrumb">
        <RouterLink to="/" class="transition-colors hover:text-white">Home</RouterLink>
        <span class="text-white/35">/</span>
        <span class="text-white">Collections</span>
      </nav>

      <div class="relative z-[1] mx-auto max-w-7xl">
        <p class="collections-hero__brand animate-in">{{ BRAND }}</p>
        <h1 class="collections-hero__title animate-in animate-in--delay-1">
          Collections
        </h1>
        <p class="collections-hero__sub animate-in animate-in--delay-2">
          Curated drops, seasonal edits, and looks worth saving — shop by vibe, not just category.
        </p>
        <RouterLink
          v-if="featured"
          :to="`/collections/${featured.slug}`"
          class="mt-6 inline-flex items-center gap-1.5 rounded-full border border-white/40 bg-white/10 px-5 py-2.5 text-sm font-semibold text-white backdrop-blur-sm transition-all hover:-translate-y-0.5 hover:border-white hover:bg-white/20"
        >
          Explore featured
          <ArrowUpRight :size="15" />
        </RouterLink>
      </div>
    </header>

    <div class="mx-auto max-w-7xl px-4 pb-12 sm:px-8 lg:px-10">
      <!-- Loading -->
      <div v-if="loading" class="space-y-4">
        <div class="skeleton h-[min(52vw,22rem)] w-full rounded-none sm:rounded-2xl" />
        <div class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-3">
          <div v-for="i in 6" :key="i" class="skeleton aspect-[3/4] w-full rounded-xl" />
        </div>
      </div>

      <!-- Empty -->
      <div
        v-else-if="!collections.length"
        class="flex flex-col items-center justify-center border border-dashed border-stone-200 bg-stone-50/80 px-6 py-20 text-center"
      >
        <Layers :size="40" class="mb-4 text-stone-300" />
        <p class="font-display text-2xl text-ink">No collections yet</p>
        <p class="mt-2 max-w-sm text-sm text-stone-500">New curated edits will land here. Meanwhile, browse the full catalogue.</p>
        <RouterLink to="/" class="btn-primary mt-6">Shop home</RouterLink>
      </div>

      <template v-else>
        <!-- Featured (first collection) — large editorial tile -->
        <RouterLink
          v-if="featured"
          :to="`/collections/${featured.slug}`"
          class="featured group relative mb-4 block overflow-hidden sm:mb-6 sm:rounded-2xl"
        >
          <div class="relative aspect-[16/10] w-full sm:aspect-[21/9]">
            <img
              v-if="cover(featured)"
              :src="cover(featured)"
              :alt="featured.name"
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
                  <Sparkles :size="11" /> Featured edit
                </span>
                <h2 class="font-display text-3xl leading-tight text-white sm:text-4xl lg:text-5xl">
                  {{ featured.name }}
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
            </div>
          </div>
        </RouterLink>

        <!-- Section label -->
        <div v-if="rest.length" class="mb-4 flex items-end justify-between gap-3 sm:mb-5">
          <div>
            <p class="text-[10px] font-semibold uppercase tracking-[0.2em] text-stone-400">Browse all</p>
            <h2 class="font-display text-xl text-ink sm:text-2xl">More collections</h2>
          </div>
          <p class="text-xs text-stone-400">{{ collections.length }} edits</p>
        </div>

        <!-- Myntra-style tile grid -->
        <div class="grid grid-cols-2 gap-2.5 sm:gap-4 lg:grid-cols-3 lg:gap-5">
          <RouterLink
            v-for="(c, i) in rest"
            :key="c.id"
            :to="`/collections/${c.slug}`"
            class="collection-tile group relative overflow-hidden bg-stone-100"
            :class="i % 5 === 0 ? 'sm:row-span-2' : ''"
          >
            <div
              class="relative w-full overflow-hidden"
              :class="i % 5 === 0 ? 'aspect-[3/4] sm:aspect-auto sm:h-full sm:min-h-[28rem]' : 'aspect-[3/4]'"
            >
              <img
                v-if="cover(c)"
                :src="cover(c)"
                :alt="c.name"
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
                <p class="font-display text-base leading-snug text-white sm:text-lg lg:text-xl">
                  {{ c.name }}
                </p>
                <p v-if="c.description" class="mt-0.5 line-clamp-1 text-[11px] text-white/70 sm:text-xs">
                  {{ c.description }}
                </p>
                <span class="mt-2 inline-flex items-center gap-1 text-[11px] font-semibold uppercase tracking-wider text-white/90 opacity-0 translate-y-1 transition-all duration-300 group-hover:translate-y-0 group-hover:opacity-100">
                  Shop now <ArrowUpRight :size="12" />
                </span>
              </div>
            </div>
          </RouterLink>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.collections-page {
  background:
    radial-gradient(1200px 500px at 10% -10%, rgba(232, 90, 110, 0.08), transparent 55%),
    radial-gradient(900px 400px at 90% 0%, rgba(20, 20, 20, 0.04), transparent 50%),
    #faf9f7;
}

.collections-hero {
  background: linear-gradient(180deg, #111111 0%, #1c1c1c 55%, #faf9f7 100%);
  color: #fff;
}

.collections-hero__scrim {
  position: absolute;
  inset: 0;
  background: linear-gradient(180deg, rgba(17, 17, 17, 0.75) 0%, rgba(28, 28, 28, 0.7) 50%, #faf9f7 100%);
  pointer-events: none;
}

.collections-hero__glow {
  position: absolute;
  inset: -20% 20% auto;
  height: 70%;
  background: radial-gradient(ellipse at center, rgba(232, 90, 110, 0.35), transparent 65%);
  pointer-events: none;
}

.collections-hero__grain {
  position: absolute;
  inset: 0;
  opacity: 0.35;
  pointer-events: none;
  background-image: url("data:image/svg+xml,%3Csvg viewBox='0 0 200 200' xmlns='http://www.w3.org/2000/svg'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.9' numOctaves='3' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)' opacity='0.4'/%3E%3C/svg%3E");
  mix-blend-mode: overlay;
}

.collections-hero__brand {
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.35em;
  text-transform: uppercase;
  color: rgba(255, 255, 255, 0.55);
}

.collections-hero__title {
  margin-top: 0.65rem;
  font-family: 'Cormorant Garamond', Georgia, serif;
  font-size: clamp(2.75rem, 9vw, 5rem);
  font-weight: 600;
  line-height: 0.95;
  letter-spacing: -0.03em;
  color: #fff;
}

.collections-hero__sub {
  margin-top: 0.85rem;
  max-width: 28rem;
  font-size: 0.95rem;
  line-height: 1.55;
  color: rgba(255, 255, 255, 0.65);
}

.collection-tile {
  border-radius: 0.75rem;
}

@media (min-width: 640px) {
  .collection-tile {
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
