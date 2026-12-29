<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ChevronLeft, ChevronRight, ArrowRight } from 'lucide-vue-next'
import type { Banner } from '@zolido/types'
import { MEDIA_BASE } from '@/api'
import { resolveMediaUrl } from '@zolido/shared'

const props = withDefaults(defineProps<{ banners: Banner[]; interval?: number }>(), {
  interval: 5000,
})

const router = useRouter()
const index = ref(0)
const paused = ref(false)
const failedImages = ref(new Set<string>())
let timer: ReturnType<typeof setInterval> | undefined

const current = computed(() => props.banners[index.value] || null)
const many = computed(() => props.banners.length > 1)

function go(i: number) {
  if (!props.banners.length) return
  index.value = (i + props.banners.length) % props.banners.length
}
function next() { go(index.value + 1) }
function prev() { go(index.value - 1) }

function start() {
  stop()
  if (props.interval > 0 && many.value) {
    timer = setInterval(() => { if (!paused.value) next() }, props.interval)
  }
}
function stop() { if (timer) { clearInterval(timer); timer = undefined } }

onMounted(() => {
  start()
})
onUnmounted(() => {
  stop()
})

// Build the destination route for a banner from its destination_type + targets.
// Destinations are DB-driven (never hardcoded): product / seller / category /
// collection / gender / search / filter.
function destination(b: Banner): string {
  if (!b) return '/'
  const t = b.destination_type
  const tg = b.targets || {}
  if (tg.url) {
    const value = tg.url.trim()
    if (/^https?:\/\//i.test(value)) return value
    if (value.startsWith('/')) return value
  }
  switch (t) {
    case 'product':    return tg.slug ? `/product/${tg.slug}` : '/'
    case 'seller':     return tg.slug ? `/seller/${tg.slug}` : '/'
    case 'category':   return tg.slug ? `/category/${tg.slug}` : '/'
    case 'collection': return tg.slug ? `/collections/${tg.slug}` : '/'
    case 'gender':     return tg.code ? `/${tg.code}` : (tg.slug ? `/${tg.slug}` : '/')
    case 'search':
    case 'filter': {
      // Map arbitrary targeting keys to storefront listing query params.
      const params = new URLSearchParams()
      if (tg.q) params.set('q', tg.q)
      if (tg.gender) params.set('gender', tg.gender)
      if (tg.category) params.set('category', tg.category)
      if (tg.brand) params.set('brand', tg.brand)
      if (tg.seller) params.set('seller', tg.seller)
      if (tg.season) params.set('season', tg.season)
      if (tg.min_price) params.set('min_price', tg.min_price)
      if (tg.max_price) params.set('max_price', tg.max_price)
      if (tg.sort) params.set('sort', tg.sort)
      if (tg.availability === 'in_stock' || tg.in_stock === 'true') params.set('in_stock', 'true')
      const qs = params.toString()
      return qs ? `/search?${qs}` : '/'
    }
    default: return '/'
  }
}

function open(b: Banner) {
  const to = destination(b)
  if (!to || to === '/') return
  if (/^https?:\/\//i.test(to)) { window.location.assign(to); return }
  router.push(to)
}

// Banners whose image already contains its own headline/CTA can opt out of the
// text overlay by setting targets.overlay = 'off'.
function hasOverlay(b: Banner): boolean {
  return (b.targets || {}).overlay !== 'off'
}

// CTA button label is admin-configurable per banner via targets.cta_label.
// Falls back to a sensible default when the admin leaves it blank.
function hasDestination(b: Banner): boolean {
  return destination(b) !== '/'
}

function ctaLabel(b: Banner): string {
  const label = (b.targets || {}).cta_label
  return (typeof label === 'string' && label.trim()) ? label.trim() : 'Shop now'
}

// Website banners can use separate desktop and mobile-browser artwork.
// App-specific banner assets remain independent in the future App Management area.
function onImageError(b: Banner) { failedImages.value.add(b.id) }

function resolveBannerImage(key: string): string {
  if (!key) return ''
  // Local/public assets and absolute URLs render directly; storage keys resolve against media.
  if (key.startsWith('/') || key.startsWith('http')) return key
  return resolveMediaUrl(MEDIA_BASE, key)
}
// Either website image is sufficient. When only one variant is uploaded, use it as the fallback at both viewport sizes.
function imageFor(b: Banner): string { return resolveBannerImage(b.image_key || b.mobile_image_key) }
function mobileImageFor(b: Banner): string { return resolveBannerImage(b.mobile_image_key || b.image_key) }

// Basic touch swipe support.
let touchStartX = 0
function onTouchStart(e: TouchEvent) { touchStartX = e.changedTouches[0].screenX; paused.value = true }
function onTouchEnd(e: TouchEvent) {
  const dx = e.changedTouches[0].screenX - touchStartX
  if (Math.abs(dx) > 40) (dx < 0 ? next() : prev())
  paused.value = false
}
</script>

<template>
  <section
    class="relative w-full overflow-hidden rounded-2xl bg-[#FDFBF7]"
    aria-label="Featured banners"
    @mouseenter="paused = true"
    @mouseleave="paused = false"
    @touchstart.passive="onTouchStart"
    @touchend.passive="onTouchEnd"
  >
    <div class="relative aspect-[4/5] w-full overflow-hidden sm:aspect-[16/9]">
      <!-- A fixed 16:9 frame keeps the page height stable while the auto-slider changes slides. -->
      <transition-group name="banner-fade">
        <button
          v-for="(b, i) in banners"
          v-show="i === index"
          :key="b.id"
          type="button"
          class="absolute inset-0 block h-full w-full text-left"
          :class="hasDestination(b) ? 'cursor-pointer' : 'cursor-default'"
          :aria-label="b.title || 'Banner'"
          @click="open(b)"
        >
          <template v-if="(imageFor(b) || mobileImageFor(b)) && !failedImages.has(b.id)">
            <img
              :src="imageFor(b)"
              :alt="b.title"
              class="hidden h-full w-full object-contain sm:block"
              :loading="i === 0 ? 'eager' : 'lazy'"
              @error="onImageError(b)"
            />
            <img
              :src="mobileImageFor(b)"
              :alt="b.title"
              class="block h-full w-full object-contain sm:hidden"
              :loading="i === 0 ? 'eager' : 'lazy'"
              @error="onImageError(b)"
            />
          </template>
          <div v-else class="flex h-full w-full items-center justify-center bg-[#FDFBF7] text-sm text-stone-400">Banner image unavailable</div>

          <!-- Overlay content (skipped for image-only banners that bake in
               their own text, e.g. a designed promo image) -->
          <div
            v-if="hasOverlay(b)"
            class="absolute inset-0 bg-gradient-to-t from-black/35 via-transparent to-transparent"
          >
            <div
              class="absolute flex max-w-[75%] flex-col text-left"
              :style="{
                left: Math.min(85, Math.max(0, Number((b.targets || {}).overlay_x ?? 8))) + '%',
                top: Math.min(85, Math.max(0, Number((b.targets || {}).overlay_y ?? 65))) + '%',
              }"
            >
              <p v-if="b.subtitle" class="mb-1 sm:mb-2" :style="{ fontFamily: (b.targets || {}).subtitle_font_family || 'Outfit', fontSize: ((b.targets || {}).subtitle_font_size || '14') + 'px', fontWeight: (b.targets || {}).subtitle_font_weight || '400', color: (b.targets || {}).subtitle_color || '#FFFFFF' }">
                {{ b.subtitle }}
              </p>
              <h2 v-if="b.title" class="max-w-xl leading-tight" :style="{ fontFamily: (b.targets || {}).title_font_family || 'Outfit', fontSize: `clamp(16px, 3vw, ${((b.targets || {}).title_font_size || '36')}px)`, fontWeight: (b.targets || {}).title_font_weight || '700', color: (b.targets || {}).title_color || '#FFFFFF' }">
                {{ b.title }}
              </h2>
              <span v-if="hasDestination(b)" class="mt-3 inline-flex w-fit items-center gap-2 rounded-md px-4 py-2 sm:mt-4 sm:px-5 sm:py-2.5" :style="{ fontFamily: (b.targets || {}).cta_font_family || 'Outfit', fontSize: ((b.targets || {}).cta_font_size || '14') + 'px', fontWeight: (b.targets || {}).cta_font_weight || '600', color: (b.targets || {}).cta_text_color || '#FFFFFF', backgroundColor: (b.targets || {}).cta_bg_color || '#641E2B' }">
                {{ ctaLabel(b) }} <ArrowRight :size="15" />
              </span>
            </div>
          </div>
        </button>
      </transition-group>

      <!-- Controls -->
      <template v-if="many">
        <button
          type="button"
          class="absolute left-3 top-1/2 hidden h-9 w-9 -translate-y-1/2 items-center justify-center rounded-full bg-white/80 text-ink shadow transition-colors hover:bg-white sm:flex"
          aria-label="Previous banner"
          @click.stop="prev"
        ><ChevronLeft :size="18" /></button>
        <button
          type="button"
          class="absolute right-3 top-1/2 hidden h-9 w-9 -translate-y-1/2 items-center justify-center rounded-full bg-white/80 text-ink shadow transition-colors hover:bg-white sm:flex"
          aria-label="Next banner"
          @click.stop="next"
        ><ChevronRight :size="18" /></button>

        <!-- Dots -->
        <div class="absolute bottom-4 left-1/2 flex -translate-x-1/2 gap-1.5">
          <button
            v-for="(_, i) in banners"
            :key="i"
            type="button"
            :class="['h-1.5 rounded-full transition-all', i === index ? 'w-5 bg-accent' : 'w-1.5 bg-white/60']"
            :aria-label="`Go to banner ${i + 1}`"
            @click.stop="go(i)"
          />
        </div>
      </template>
    </div>
  </section>
</template>

<style scoped>
.banner-fade-enter-active,
.banner-fade-leave-active { transition: opacity 0.5s ease; }
.banner-fade-enter-from,
.banner-fade-leave-to { opacity: 0; }
</style>
