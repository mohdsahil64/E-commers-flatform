<script setup lang="ts">
import { onMounted, ref, computed, watch } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import {
  Heart, ShoppingBag, ChevronLeft, ChevronRight,
  Star, Truck, RotateCcw, Store, ShieldCheck, BadgeCheck, Ruler, X,
} from 'lucide-vue-next'
import type { Product, Variant, ListingCard } from '@zolido/types'
import { pub, customer, MEDIA_BASE } from '@/api'
import { formatINR, resolveMediaUrl, extractApiError, discountPercent } from '@zolido/shared'
import { useAuthStore } from '@/stores/auth'
import { useCartStore } from '@/stores/cart'
import { useWishlistStore } from '@/stores/wishlist'
import { useToastStore } from '@/stores/toast'
import { seoOrigin, useSeo } from '@/composables/useSeo'
import ProductCarousel from '@/components/ProductCarousel.vue'
import PageBack from '@/components/PageBack.vue'

const route  = useRoute()
const router = useRouter()
const store  = useAuthStore()
const cart   = useCartStore()
const wishlist = useWishlistStore()
const toast  = useToastStore()
const { set: setSeo } = useSeo()

interface ReviewRow {
  rating?: number
  title?: string
  body?: string
  review_text?: string
  is_verified_purchase?: boolean
  author_name?: string
  customer_name?: string
  created_at?: string
  photos?: string[]
}

const product     = ref<Product | null>(null)
const reviews     = ref<ReviewRow[]>([])
const related     = ref<ListingCard[]>([])
const loading     = ref(true)
const addingCart  = ref(false)
const selectedVariant = ref<Variant | null>(null)
const activeImg   = ref(0)
const pincode          = ref('')
const deliveryMsg      = ref('')
const deliveryChecking = ref(false)
const deliveryOk       = ref(false)
const sizeChartOpen    = ref(false)
let pincodeLookupSeq   = 0

type SizeChartKind = 'apparel' | 'pants' | 'shoes' | 'kids'
type SizeChartRow = { label: string; cols: string[] }

const SIZE_CHARTS: Record<SizeChartKind, { title: string; headers: string[]; rows: SizeChartRow[]; tip: string }> = {
  apparel: {
    title: 'Apparel Size Chart',
    headers: ['Size', 'Chest (in)', 'Waist (in)', 'Hip (in)', 'Length (in)'],
    rows: [
      { label: 'XS', cols: ['34', '28', '36', '26'] },
      { label: 'S',  cols: ['36', '30', '38', '27'] },
      { label: 'M',  cols: ['38', '32', '40', '28'] },
      { label: 'L',  cols: ['40', '34', '42', '29'] },
      { label: 'XL', cols: ['42', '36', '44', '30'] },
      { label: 'XXL', cols: ['44', '38', '46', '31'] },
    ],
    tip: 'Measure around the fullest part of your chest and waist. Compare with the chart.',
  },
  pants: {
    title: 'Bottoms Size Chart',
    headers: ['Size', 'Waist (in)', 'Hip (in)', 'Inseam (in)', 'Thigh (in)'],
    rows: [
      { label: '28', cols: ['28', '34', '30', '20'] },
      { label: '30', cols: ['30', '36', '30', '21'] },
      { label: '32', cols: ['32', '38', '31', '22'] },
      { label: '34', cols: ['34', '40', '31', '23'] },
      { label: '36', cols: ['36', '42', '32', '24'] },
      { label: '38', cols: ['38', '44', '32', '25'] },
      { label: '40', cols: ['40', '46', '33', '26'] },
    ],
    tip: 'Waist is measured at the navel. Inseam is inner leg length from crotch to hem.',
  },
  shoes: {
    title: 'Footwear Size Chart',
    headers: ['UK', 'EU', 'US', 'Foot length (cm)'],
    rows: [
      { label: '6',  cols: ['40', '7', '25.0'] },
      { label: '7',  cols: ['41', '8', '25.5'] },
      { label: '8',  cols: ['42', '9', '26.5'] },
      { label: '9',  cols: ['43', '10', '27.5'] },
      { label: '10', cols: ['44', '11', '28.5'] },
      { label: '11', cols: ['45', '12', '29.5'] },
      { label: '12', cols: ['46', '13', '30.5'] },
    ],
    tip: 'Measure foot length heel-to-toe in cm. Pick the closest UK size if between sizes.',
  },
  kids: {
    title: 'Kids Size Chart',
    headers: ['Size', 'Age', 'Chest (in)', 'Waist (in)', 'Height (cm)'],
    rows: [
      { label: '2–3Y', cols: ['2–3 yrs', '21', '20', '92–98'] },
      { label: '4–5Y', cols: ['4–5 yrs', '23', '21', '104–110'] },
      { label: '6–7Y', cols: ['6–7 yrs', '25', '22', '116–122'] },
      { label: '8–9Y', cols: ['8–9 yrs', '27', '24', '128–134'] },
      { label: '10–11Y', cols: ['10–11 yrs', '29', '26', '140–146'] },
      { label: '12–13Y', cols: ['12–13 yrs', '31', '28', '152–158'] },
    ],
    tip: 'Use age as a guide; height and chest give a better fit for growing kids.',
  },
}

// Real seller identity for this product (resolved from the storefront listing,
// since the product-detail payload only carries created_by_seller as a UUID).
const seller = ref<{ name: string; slug: string; logo_key: string } | null>(null)

function plainText(value: string) {
  return value.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

function clipText(value: string, max = 155) {
  if (value.length <= max) return value
  const cut = value.slice(0, max - 1)
  const space = cut.lastIndexOf(' ')
  return `${space > 80 ? cut.slice(0, space) : cut}…`
}

function applyProductSeo(p: Product) {
  const brand = p.brand_name?.trim() || ''
  const titleHasBrand = brand && p.title.toLowerCase().includes(brand.toLowerCase())
  const name = (titleHasBrand ? p.title : `${brand ? `${brand} ` : ''}${p.title}`).trim()
  const raw = plainText(p.description || '')
  const description = clipText(
    raw || `Buy ${name} online at ZOLIDO. Fashion from a trusted seller, with fast delivery and easy returns across India.`,
  )
  const price = selectedVariant.value?.selling_price
    ?? p.variants?.find(v => (v.available_quantity ?? 0) > 0)?.selling_price
    ?? p.variants?.[0]?.selling_price
    ?? 0
  const qty = selectedVariant.value?.available_quantity
    ?? p.variants?.reduce((sum, v) => sum + (v.available_quantity ?? 0), 0)
    ?? 0
  const origin = seoOrigin()
  const path = `/product/${p.slug}`
  const images = (p.images || [])
    .slice()
    .sort((a, b) => a.sort_order - b.sort_order)
    .map(img => resolveMediaUrl(MEDIA_BASE, img.file_key))
    .filter(Boolean)
  const productLd: Record<string, unknown> = {
    '@type': 'Product',
    name: p.title,
    description,
    sku: p.slug,
    brand: { '@type': 'Brand', name: brand || 'ZOLIDO' },
    url: origin + path,
  }
  if (images.length) productLd.image = images
  if (price > 0) {
    productLd.offers = {
      '@type': 'Offer',
      url: origin + path,
      priceCurrency: 'INR',
      price: price.toFixed(2),
      availability: qty > 0 ? 'https://schema.org/InStock' : 'https://schema.org/OutOfStock',
      seller: { '@type': 'Organization', name: seller.value?.name || 'ZOLIDO' },
    }
  }
  if (p.rating_count > 0 && p.rating_avg > 0) {
    productLd.aggregateRating = {
      '@type': 'AggregateRating',
      ratingValue: Number(p.rating_avg).toFixed(1),
      reviewCount: p.rating_count,
    }
  }
  setSeo({
    title: `${name} — Buy Online`,
    description,
    keywords: [name, brand, 'buy online', 'ZOLIDO', 'ZOLIDO fashion'].filter(Boolean).join(', '),
    canonicalPath: path,
    ogType: 'product',
    ogImage: images[0],
    jsonLd: {
      '@context': 'https://schema.org',
      '@graph': [
        productLd,
        {
          '@type': 'BreadcrumbList',
          itemListElement: [
            { '@type': 'ListItem', position: 1, name: 'ZOLIDO', item: `${origin}/` },
            { '@type': 'ListItem', position: 2, name: p.title, item: origin + path },
          ],
        },
      ],
    },
  })
}

async function loadProduct(slug: string) {
  loading.value = true
  seller.value = null
  reviews.value = []
  related.value = []
  activeImg.value = 0
  deliveryMsg.value = ''
  deliveryOk.value = false
  sizeChartOpen.value = false
  try {
    const p = await pub.product(slug)
    product.value = p
    if (p.variants?.length) {
      // Default to the first in-stock size, else the first size.
      selectedVariant.value = p.variants.find(v => (v.available_quantity ?? 0) > 0) || p.variants[0]
    } else {
      selectedVariant.value = null
    }
    applyProductSeo(p)

    await Promise.all([
      // Reviews for this product.
      p.id
        ? pub.productReviews(p.id).then(r => { reviews.value = (r as ReviewRow[]) || [] }).catch(() => {})
        : Promise.resolve(),
      // Resolve the real seller by matching this product in the listing feed
      // (the product-detail payload carries only created_by_seller UUID).
      pub.products({ q: p.title, page_size: 10 })
        .then(res => {
          const card = (res.data as ListingCard[] | undefined)?.find(c => c.product_id === p.id)
          if (card) {
            seller.value = { name: card.seller_name, slug: card.seller_slug, logo_key: card.seller_logo_key || '' }
            applyProductSeo(p)
          }
        })
        .catch(() => {}),
      // Related / "You might also like": popular products, current one removed.
      pub.products({ sort: 'popularity', page_size: 12 })
        .then(res => {
          related.value = ((res.data as ListingCard[]) || []).filter(c => c.product_id !== p.id).slice(0, 8)
        })
        .catch(() => {}),
    ])
  } catch {
    product.value = null
  } finally {
    loading.value = false
  }
}

onMounted(() => loadProduct(route.params.slug as string))
watch(() => route.params.slug, (slug) => { if (slug) loadProduct(slug as string) })

const wishlisted  = computed(() => (product.value ? wishlist.has(product.value.id) : false))
const wishlisting = computed(() => (product.value ? !!wishlist.busy[product.value.id] : false))

/* ── Images ─────────────────────────────────────────────── */
const images = computed(() => product.value?.images?.sort((a, b) => a.sort_order - b.sort_order) || [])
const primaryImage = computed(() => {
  const img = images.value[activeImg.value]
  return img ? resolveMediaUrl(MEDIA_BASE, img.file_key) : ''
})
function nextImg() { if (images.value.length) activeImg.value = (activeImg.value + 1) % images.value.length }
function prevImg() { if (images.value.length) activeImg.value = (activeImg.value - 1 + images.value.length) % images.value.length }
function selectImg(i: number) { activeImg.value = i }

// Seller store logo (empty when the seller hasn't uploaded one).
const sellerLogoUrl = computed(() =>
  seller.value?.logo_key ? resolveMediaUrl(MEDIA_BASE, seller.value.logo_key) : ''
)

// Swipe support for the main image on touch devices.
let touchStartX = 0
function onImgTouchStart(e: TouchEvent) { touchStartX = e.changedTouches[0].screenX }
function onImgTouchEnd(e: TouchEvent) {
  const dx = e.changedTouches[0].screenX - touchStartX
  if (Math.abs(dx) > 40) (dx < 0 ? nextImg() : prevImg())
}

/* ── Price ──────────────────────────────────────────────── */
const displayPrice = computed(() => selectedVariant.value?.selling_price ?? product.value?.variants?.[0]?.selling_price ?? 0)
const displayMRP   = computed(() => selectedVariant.value?.mrp ?? product.value?.variants?.[0]?.mrp ?? 0)
const off          = computed(() => discountPercent(displayMRP.value, displayPrice.value))

/* ── Stock ──────────────────────────────────────────────── */
// Below this (inclusive) a size is "low stock" and shows a small red count.
const LOW_STOCK_THRESHOLD = 3
// Product-level out of stock = every variant has zero stock.
const outOfStock = computed(() => (product.value?.available_quantity ?? 1) <= 0)
// Selected size's own stock.
const selectedStock = computed(() => selectedVariant.value?.available_quantity ?? 0)
const selectedOutOfStock = computed(() => selectedStock.value <= 0)
function sizeLabel(v: Variant): string {
  return v.size || v.variant_code
}
// A size shows a red low-stock number when it has 1..3 units left.
function lowStockCount(v: Variant): number {
  const q = v.available_quantity ?? 0
  return q > 0 && q <= LOW_STOCK_THRESHOLD ? q : 0
}

/* ── Size chart (Myntra-style, per product type) ─────────── */
function detectSizeChartKind(p: Product): SizeChartKind {
  const title = `${p.title} ${p.brand_name || ''}`.toLowerCase()
  const sizes = (p.variants || []).map(v => (v.size || v.variant_code || '').trim().toUpperCase()).filter(Boolean)

  if (/shoe|sneaker|boot|sandal|slipper|footwear|loafer|heel|flip.?flop/.test(title)) return 'shoes'
  if (/kid|infant|toddler|boy|girl|children/.test(title) && /y\b|yrs|year|age/.test(sizes.join(' ').toLowerCase() + ' ' + title)) return 'kids'
  if (/jean|trouser|pant|chino|short|cargo|jogger|legging|bottom/.test(title)) return 'pants'

  const letterLike = sizes.filter(s => /^(XXS|XS|S|M|L|XL|XXL|XXXL|2XL|3XL|4XL)$/i.test(s)).length
  const waistLike = sizes.filter(s => /^(2[6-9]|3[0-9]|4[0-4])$/.test(s)).length
  const shoeLike = sizes.filter(s => /^(3|4|5|6|7|8|9|10|11|12|13)(\.5)?$/.test(s)).length

  if (letterLike >= Math.max(1, sizes.length / 2)) return 'apparel'
  if (waistLike >= Math.max(1, sizes.length / 2)) return 'pants'
  if (shoeLike >= Math.max(1, sizes.length / 2)) return 'shoes'
  if (/y\b|yrs|year/.test(sizes.join(' ').toLowerCase())) return 'kids'
  return 'apparel'
}

const sizeChartKind = computed<SizeChartKind>(() =>
  product.value ? detectSizeChartKind(product.value) : 'apparel'
)
const sizeChart = computed(() => SIZE_CHARTS[sizeChartKind.value])
function openSizeChart() { sizeChartOpen.value = true }
function closeSizeChart() { sizeChartOpen.value = false }

/* ── Actions ────────────────────────────────────────────── */
async function addToCart(buyNow = false) {
  const variant = selectedVariant.value
  if (!variant) { toast.error('Please select a size.'); return }
  if (selectedOutOfStock.value) { toast.error('This size is out of stock.'); return }
  if (!variant.seller_listing_id) { toast.error('This item is unavailable.'); return }
  addingCart.value = true
  try {
    await cart.add({
      seller_listing_id: variant.seller_listing_id,
      quantity: 1,
      product_title: product.value!.title,
      slug: product.value!.slug,
      image: images.value[0] ? images.value[0].file_key : '',
      seller_name: product.value!.brand_name || 'ZOLIDO',
      sku: variant.variant_code,
      unit_price: displayPrice.value,
      available_quantity: variant.available_quantity ?? 99,
    })
    if (buyNow) {
      router.push('/checkout')
      return
    }
    toast.success('Added to bag')
  } catch (e) {
    toast.error(extractApiError(e))
  } finally {
    addingCart.value = false
  }
}

async function addToWishlist() {
  if (!product.value) return
  try {
    const now = await wishlist.toggle({
      product_id: product.value.id,
      title: product.value.title,
      slug: product.value.slug,
      image: images.value[0]?.file_key || '',
      min_price: displayPrice.value,
      rating_avg: product.value.rating_avg || 0,
    })
    toast.success(now ? 'Added to wishlist' : 'Removed from wishlist')
  } catch (e) {
    toast.error(extractApiError(e))
  }
}

function formatDeliveryBy(daysFromNow: number): string {
  const d = new Date()
  d.setDate(d.getDate() + daysFromNow)
  return d.toLocaleDateString('en-IN', { weekday: 'short', day: 'numeric', month: 'short' })
}

/** ETA days from a North-India hub, based on that pincode's zone + city. */
function etaDaysForPin(pin: string, placeText: string): number {
  const zone = Number(pin[0] || '5')
  const byZone: Record<number, number> = {
    1: 3, 2: 4, 3: 5, 4: 5, 5: 6, 6: 6, 7: 6, 8: 7, 9: 5,
  }
  let days = byZone[zone] ?? 5
  const metro = /delhi|new delhi|mumbai|bangalore|bengaluru|hyderabad|chennai|kolkata|pune|gurgaon|gurugram|noida|ghaziabad|chandigarh|ahmedabad|jaipur|lucknow/.test(
    placeText.toLowerCase()
  )
  if (metro) days = Math.max(2, days - 1)
  return days
}

function uniquePlaceParts(...parts: string[]): string {
  const out: string[] = []
  for (const raw of parts) {
    const p = raw.trim()
    if (!p) continue
    if (out.some(x => x.toLowerCase() === p.toLowerCase())) continue
    out.push(p)
  }
  return out.join(', ')
}

function onPincodeInput(e: Event) {
  const el = e.target as HTMLInputElement
  pincode.value = el.value.replace(/\D/g, '').slice(0, 6)
  // Clear previous result while typing; API only runs on Check click.
  deliveryOk.value = false
  deliveryMsg.value = ''
  deliveryChecking.value = false
  pincodeLookupSeq++
}

async function lookupPincode(pin: string) {
  const seq = ++pincodeLookupSeq
  deliveryChecking.value = true
  deliveryOk.value = false
  deliveryMsg.value = 'Fetching location…'
  try {
    const res = await fetch(`https://api.postalpincode.in/pincode/${pin}`)
    if (seq !== pincodeLookupSeq) return
    const data = await res.json() as Array<{
      Status?: string
      PostOffice?: Array<{
        Name?: string
        District?: string
        State?: string
        Block?: string
        Division?: string
        DeliveryStatus?: string
        Country?: string
      }> | null
    }>
    const entry = data?.[0]
    const offices = entry?.PostOffice ?? []
    if (entry?.Status !== 'Success' || !offices.length) {
      deliveryMsg.value = 'Pincode not found. Try another one.'
      deliveryOk.value = false
      return
    }
    const office = offices.find(o => /^delivery$/i.test((o.DeliveryStatus || '').trim())) || offices[0]
    const area = (office.Name || '').trim()
    const city = (office.Block || office.Division || '').trim()
    const district = (office.District || '').trim()
    const state = (office.State || '').trim()
    const place = uniquePlaceParts(area || city, district, state)
    if (!place) {
      deliveryMsg.value = 'Pincode not found. Try another one.'
      deliveryOk.value = false
      return
    }
    const eta = etaDaysForPin(pin, `${city} ${district} ${state}`)
    deliveryOk.value = true
    deliveryMsg.value = `${place} IN · Delivers by ${formatDeliveryBy(eta)}`
  } catch {
    if (seq !== pincodeLookupSeq) return
    deliveryOk.value = false
    deliveryMsg.value = 'Could not fetch location. Try again.'
  } finally {
    if (seq === pincodeLookupSeq) deliveryChecking.value = false
  }
}

async function checkDelivery() {
  const pin = pincode.value.trim()
  if (!/^\d{6}$/.test(pin)) {
    deliveryOk.value = false
    deliveryMsg.value = 'Enter a valid 6-digit pincode.'
    return
  }
  await lookupPincode(pin)
}

/* ── Rating helpers ─────────────────────────────────────── */
const ratingStars = (r: number) => Math.round(r)
const avgRating   = computed(() => product.value?.rating_avg || 0)

/* ── Reviews preview + "view all" modal ─────────────────── */
// Show at least 5 reviews inline (6 when available); the rest open in a modal.
const PREVIEW_REVIEWS = 5
const previewReviews = computed(() => reviews.value.slice(0, PREVIEW_REVIEWS))
const hasMoreReviews = computed(() => reviews.value.length > PREVIEW_REVIEWS)
const allReviewsOpen = ref(false)
function openAllReviews() { allReviewsOpen.value = true }
function closeAllReviews() { allReviewsOpen.value = false }
</script>

<template>
  <!-- Loading skeleton -->
  <div v-if="loading" class="grid gap-10 md:grid-cols-2">
    <div class="skeleton aspect-[3/4] w-full rounded-xl" />
    <div class="space-y-4 pt-2">
      <div class="skeleton h-4 w-1/3 rounded" />
      <div class="skeleton h-7 w-2/3 rounded" />
      <div class="skeleton h-5 w-1/4 rounded" />
      <div class="skeleton h-10 w-full rounded-md" />
      <div class="skeleton h-10 w-full rounded-md" />
    </div>
  </div>

  <!-- Not found -->
  <div v-else-if="!product" class="py-20 text-center">
    <p class="text-base font-medium text-stone-700">Product not found.</p>
    <RouterLink to="/" class="btn-ghost btn-sm mt-4 inline-flex">Back to Home</RouterLink>
  </div>

  <!-- Product page -->
  <div v-else>
    <PageBack />

    <div class="grid gap-6 lg:grid-cols-2 lg:gap-8">

      <!-- ── LEFT: Image Gallery (Myntra-style) ─────────── -->
      <div class="flex flex-col-reverse gap-3 sm:flex-row">
        <!-- Thumbnail rail: horizontal on mobile, vertical on desktop -->
        <div
          v-if="images.length > 1"
          class="flex gap-2 overflow-x-auto pb-1 sm:flex-col sm:overflow-y-auto sm:pb-0"
        >
          <button
            v-for="(img, i) in images"
            :key="img.id"
            :class="['h-16 w-12 shrink-0 overflow-hidden rounded-md border-2 transition-all', i === activeImg ? 'border-ink opacity-100' : 'border-transparent opacity-70 hover:opacity-100']"
            :aria-label="`View image ${i + 1}`"
            @mouseenter="selectImg(i)"
            @click="selectImg(i)"
          >
            <img
              :src="resolveMediaUrl(MEDIA_BASE, img.file_key)"
              :alt="img.alt_text || product.title"
              class="h-full w-full object-cover"
              loading="lazy"
            />
          </button>
        </div>

        <!-- Main image -->
        <div
          class="relative aspect-[3/4] flex-1 overflow-hidden rounded-xl bg-stone-100"
          @touchstart.passive="onImgTouchStart"
          @touchend.passive="onImgTouchEnd"
        >
          <transition name="img-fade" mode="out-in">
            <img
              v-if="primaryImage"
              :key="activeImg"
              :src="primaryImage"
              :alt="images[activeImg]?.alt_text || product.title"
              class="h-full w-full object-cover"
              loading="eager"
            />
            <div v-else class="flex h-full w-full items-center justify-center text-sm text-stone-400">No image</div>
          </transition>

          <!-- Nav arrows (desktop) -->
          <template v-if="images.length > 1">
            <button
              class="absolute left-2 top-1/2 hidden h-9 w-9 -translate-y-1/2 items-center justify-center rounded-full bg-white/90 text-ink shadow hover:bg-white sm:flex"
              aria-label="Previous image"
              @click="prevImg"
            ><ChevronLeft :size="18" /></button>
            <button
              class="absolute right-2 top-1/2 hidden h-9 w-9 -translate-y-1/2 items-center justify-center rounded-full bg-white/90 text-ink shadow hover:bg-white sm:flex"
              aria-label="Next image"
              @click="nextImg"
            ><ChevronRight :size="18" /></button>

            <!-- Position dots (mobile) + counter -->
            <div class="absolute bottom-3 left-1/2 flex -translate-x-1/2 gap-1.5 sm:hidden">
              <span
                v-for="(_, i) in images"
                :key="i"
                :class="['h-1.5 rounded-full transition-all', i === activeImg ? 'w-4 bg-ink' : 'w-1.5 bg-stone-300']"
              />
            </div>
            <span class="absolute right-2 top-2 rounded-full bg-black/50 px-2 py-0.5 text-xs font-medium text-white">
              {{ activeImg + 1 }}/{{ images.length }}
            </span>
          </template>
        </div>
      </div>

      <!-- ── RIGHT: Product Info ──────────────────────── -->
      <div class="flex flex-col gap-3">
        <!-- Brand + title + seller -->
        <div>
          <div class="flex items-center gap-2">
            <p class="text-xs font-medium uppercase tracking-widest text-stone-400">{{ product.brand_name || 'ZOLIDO' }}</p>
            <RouterLink v-if="seller" :to="`/seller/${seller.slug}`" class="text-xs text-accent hover:underline">· {{ seller.name }}</RouterLink>
          </div>
          <h1 class="mt-1 text-lg font-semibold leading-snug text-ink lg:text-2xl">{{ product.title }}</h1>
        </div>

        <!-- Rating -->
        <div v-if="product.rating_count > 0" class="flex items-center gap-2">
          <div class="flex items-center gap-0.5">
            <svg
              v-for="i in 5"
              :key="i"
              :class="['h-4 w-4', i <= ratingStars(avgRating) ? 'fill-amber-400 text-amber-400' : 'fill-stone-200 text-stone-200']"
              viewBox="0 0 20 20"
              aria-hidden="true"
            >
              <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/>
            </svg>
          </div>
          <span class="text-sm font-medium">{{ avgRating.toFixed(1) }}</span>
          <span class="text-sm text-stone-500">({{ product.rating_count }} reviews)</span>
        </div>

        <!-- Price -->
        <div class="flex items-baseline gap-3">
          <span class="text-2xl font-semibold text-ink">{{ formatINR(displayPrice) }}</span>
          <span v-if="off > 0" class="text-base text-stone-400 line-through">{{ formatINR(displayMRP) }}</span>
          <span v-if="off > 0" class="text-sm font-semibold text-emerald-600">{{ off }}% off</span>
        </div>

        <!-- Stock status (reflects the selected size) -->
        <div v-if="outOfStock" class="inline-flex w-fit items-center gap-1.5 rounded-md bg-red-50 px-2.5 py-1 text-sm font-medium text-red-600">
          Out of Stock
        </div>
        <template v-else>
          <div v-if="selectedOutOfStock" class="inline-flex w-fit items-center gap-1.5 rounded-md bg-red-50 px-2.5 py-1 text-sm font-medium text-red-600">
            Selected size out of stock
          </div>
          <div v-else-if="selectedStock > 0 && selectedStock <= LOW_STOCK_THRESHOLD" class="inline-flex w-fit items-center gap-1.5 rounded-md bg-red-50 px-2.5 py-1 text-sm font-medium text-red-600">
            Only {{ selectedStock }} left
          </div>
        </template>

        <!-- Size selector + size chart -->
        <div v-if="product.variants && product.variants.length">
          <div class="mb-1.5 flex items-center justify-between gap-2">
            <p class="label !mb-0">Select Size</p>
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-md px-1.5 py-1 text-xs font-medium text-accent hover:bg-accent/5"
              aria-label="Open size chart"
              @click="openSizeChart"
            >
              <Ruler :size="14" class="shrink-0" />
              <span>Size Chart</span>
            </button>
          </div>
          <div class="flex flex-wrap gap-2 pt-0.5">
            <button
              v-for="v in product.variants"
              :key="v.id"
              type="button"
              :disabled="(v.available_quantity ?? 0) <= 0"
              :class="[
                'relative min-w-[2.5rem] rounded-md border px-2.5 py-1.5 text-xs sm:text-sm transition-colors',
                selectedVariant?.id === v.id ? 'border-ink bg-ink text-white' : 'border-stone-300 hover:border-stone-500',
                (v.available_quantity ?? 0) <= 0 ? 'cursor-not-allowed text-stone-300 line-through opacity-60' : ''
              ]"
              @click="selectedVariant = v"
            >
              {{ sizeLabel(v) }}
              <span
                v-if="lowStockCount(v)"
                class="absolute -right-1.5 -top-1.5 flex h-4 min-w-[1rem] items-center justify-center rounded-full bg-red-500 px-1 text-[10px] font-semibold leading-none text-white shadow-sm"
                :title="`${lowStockCount(v)} left`"
                aria-hidden="true"
              >{{ lowStockCount(v) }}</span>
            </button>
          </div>
        </div>

        <!-- Delivery checker -->
        <div class="rounded-lg border border-stone-200 px-3 py-2">
          <div class="flex items-center gap-2">
            <Truck :size="15" class="shrink-0 text-stone-400" />
            <input
              :value="pincode"
              type="text"
              inputmode="numeric"
              placeholder="Enter 6-digit pincode"
              maxlength="6"
              autocomplete="postal-code"
              class="input h-8 min-w-0 flex-1 py-1 text-sm"
              aria-label="Pincode"
              @input="onPincodeInput"
              @keyup.enter="checkDelivery"
            />
            <button
              type="button"
              class="btn-ghost btn-sm h-8 shrink-0 !px-3 py-1"
              :disabled="deliveryChecking || pincode.length !== 6"
              @click="checkDelivery"
            >{{ deliveryChecking ? '…' : 'Check' }}</button>
          </div>
          <p
            v-if="deliveryMsg"
            class="mt-1.5 text-xs leading-snug"
            :class="{
              'text-emerald-700': deliveryOk,
              'text-stone-500': deliveryChecking,
              'text-red-600': !deliveryOk && !deliveryChecking,
            }"
          >{{ deliveryMsg }}</p>
        </div>

        <!-- Actions — one row, no overflow -->
        <div class="flex items-stretch gap-1.5 sm:gap-2.5">
          <button
            type="button"
            class="btn-ghost min-w-0 flex-1 !gap-1.5 !px-2 !py-2.5 text-xs sm:!px-3 sm:text-sm"
            :disabled="addingCart || outOfStock || selectedOutOfStock"
            @click="addToCart(false)"
          >
            <ShoppingBag :size="15" class="shrink-0" />
            <span class="truncate">{{ outOfStock || selectedOutOfStock ? 'Sold Out' : (addingCart ? 'Adding…' : 'Add to Bag') }}</span>
          </button>
          <button
            type="button"
            class="btn-primary min-w-0 flex-1 !px-2 !py-2.5 text-xs sm:!px-3 sm:text-sm"
            :disabled="addingCart || outOfStock || selectedOutOfStock"
            @click="addToCart(true)"
          >
            <span class="truncate">Buy Now</span>
          </button>
          <button
            type="button"
            class="btn-ghost !h-auto !w-10 shrink-0 !px-0 sm:!w-11"
            :class="wishlisted ? '!text-red-500 !border-red-200' : ''"
            :disabled="wishlisting"
            :aria-label="wishlisted ? 'Remove from wishlist' : 'Add to wishlist'"
            :aria-pressed="wishlisted"
            @click="addToWishlist"
          >
            <Heart :size="16" :class="[wishlisting ? 'animate-pulse' : '', wishlisted ? 'fill-current' : '']" />
          </button>
        </div>

        <!-- Trusted badges -->
        <div class="mt-1 grid grid-cols-2 gap-2 sm:grid-cols-4">
          <div class="flex items-center gap-2 rounded-lg border border-stone-200 px-3 py-2">
            <ShieldCheck :size="18" class="shrink-0 text-emerald-600" />
            <span class="text-[11px] font-medium leading-tight text-stone-600">100% Secure Payments</span>
          </div>
          <div class="flex items-center gap-2 rounded-lg border border-stone-200 px-3 py-2">
            <RotateCcw :size="18" class="shrink-0 text-stone-500" />
            <span class="text-[11px] font-medium leading-tight text-stone-600">7-Day Easy Returns</span>
          </div>
          <div class="flex items-center gap-2 rounded-lg border border-stone-200 px-3 py-2">
            <BadgeCheck :size="18" class="shrink-0 text-stone-500" />
            <span class="text-[11px] font-medium leading-tight text-stone-600">100% Genuine Product</span>
          </div>
          <div class="flex items-center gap-2 rounded-lg border border-stone-200 px-3 py-2">
            <Truck :size="18" class="shrink-0 text-stone-500" />
            <span class="text-[11px] font-medium leading-tight text-stone-600">Free Delivery ₹499+</span>
          </div>
        </div>
      </div>
    </div>

    <!-- ── PRODUCT DETAILS SECTION ──────────────────────── -->
    <div class="mt-10 grid gap-8 lg:grid-cols-3">

      <div class="lg:col-span-3 space-y-6">

        <!-- Description -->
        <section>
          <h2 class="text-h4 mb-2">Product Description</h2>
          <div class="whitespace-pre-line text-sm leading-relaxed text-stone-600">
            {{ product.description || 'No description available.' }}
          </div>
        </section>

        <!-- Seller card (ABOVE reviews) — compact -->
        <section>
          <h2 class="text-h4 mb-2">Sold By</h2>
          <div class="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-lg border border-stone-200 px-3 py-2.5">
            <component
              :is="seller ? RouterLink : 'div'"
              :to="seller ? `/seller/${seller.slug}` : undefined"
              class="group flex min-w-0 items-center gap-2"
            >
              <div class="flex h-8 w-8 shrink-0 items-center justify-center overflow-hidden rounded-full bg-stone-100">
                <img v-if="sellerLogoUrl" :src="sellerLogoUrl" :alt="seller?.name || 'Store logo'" class="h-full w-full object-cover" />
                <Store v-else :size="16" class="text-stone-500" />
              </div>
              <div class="min-w-0">
                <p class="truncate text-sm font-medium text-ink group-hover:underline">
                  {{ seller ? seller.name : 'A ZOLIDO seller' }}
                </p>
                <span class="text-xs text-stone-500">{{ seller ? 'Visit store →' : 'Verified Seller' }}</span>
              </div>
            </component>
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-stone-500 sm:ml-auto">
              <span class="flex items-center gap-1"><Truck :size="13" class="text-stone-400" /> Free ₹499+</span>
              <span class="flex items-center gap-1"><RotateCcw :size="13" class="text-stone-400" /> 7-day returns</span>
              <span class="flex items-center gap-1"><ShieldCheck :size="13" class="text-stone-400" /> Protected</span>
            </div>
          </div>
        </section>

        <!-- Reviews (BELOW seller) — compact -->
        <section>
          <div class="mb-2 flex items-center justify-between">
            <h2 class="text-h4">Reviews &amp; Ratings</h2>
            <button
              v-if="reviews.length"
              class="text-xs font-medium text-accent hover:underline"
              @click="openAllReviews"
            >View all ({{ reviews.length }})</button>
          </div>

          <div v-if="!reviews.length" class="rounded-lg border border-stone-200 bg-stone-50 p-4 text-center">
            <Star :size="22" class="mx-auto mb-1.5 text-stone-300" />
            <p class="text-sm text-stone-500">No reviews yet. Buy this product to leave the first review.</p>
          </div>

          <div v-else class="space-y-2.5">
            <!-- Summary bar (compact, horizontal) -->
            <div class="flex items-center gap-3 rounded-lg border border-stone-200 bg-stone-50 px-3 py-2">
              <span class="text-xl font-semibold text-ink">{{ avgRating.toFixed(1) }}</span>
              <div class="flex gap-0.5">
                <svg v-for="i in 5" :key="i" :class="['h-3.5 w-3.5', i <= ratingStars(avgRating) ? 'fill-amber-400 text-amber-400' : 'fill-stone-200 text-stone-200']" viewBox="0 0 20 20"><path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/></svg>
              </div>
              <span class="text-xs text-stone-500">{{ product.rating_count }} reviews</span>
            </div>

            <!-- Review preview list (at least 5) -->
            <div class="space-y-2.5">
              <div v-for="(rv, i) in previewReviews" :key="i" class="rounded-lg border border-stone-200 p-3">
                <div class="mb-1 flex items-center gap-2">
                  <div class="flex gap-0.5">
                    <svg v-for="s in 5" :key="s" :class="['h-3 w-3', s <= (rv.rating || 0) ? 'fill-amber-400 text-amber-400' : 'fill-stone-200 text-stone-200']" viewBox="0 0 20 20"><path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/></svg>
                  </div>
                  <span v-if="rv.is_verified_purchase" class="badge-green text-xs">Verified Purchase</span>
                </div>
                <p v-if="rv.title" class="text-sm font-medium text-ink">{{ rv.title }}</p>
                <p class="mt-0.5 text-sm text-stone-600">{{ rv.body || rv.review_text || '' }}</p>
                <div v-if="rv.photos && rv.photos.length" class="mt-2 flex flex-wrap gap-2">
                  <a
                    v-for="(ph, pi) in rv.photos"
                    :key="pi"
                    :href="resolveMediaUrl(MEDIA_BASE, ph)"
                    target="_blank"
                    rel="noopener"
                    class="block h-14 w-14 overflow-hidden rounded-md border border-stone-200"
                  >
                    <img :src="resolveMediaUrl(MEDIA_BASE, ph)" alt="Review photo" class="h-full w-full object-cover" loading="lazy" />
                  </a>
                </div>
                <p v-if="rv.customer_name || rv.author_name" class="mt-1.5 text-xs text-stone-400">— {{ rv.customer_name || rv.author_name }}</p>
              </div>
            </div>

            <!-- View all reviews button (opens modal with the full list) -->
            <button
              v-if="hasMoreReviews"
              class="btn-ghost btn-sm w-full"
              @click="openAllReviews"
            >View all {{ reviews.length }} reviews</button>
          </div>
        </section>
      </div>
    </div>

    <!-- Related products -->
    <section v-if="related.length" class="mt-12">
      <h2 class="text-h3 mb-4">You Might Also Like</h2>
      <ProductCarousel :products="related" />
    </section>

    <!-- ── Size chart modal ─────────────────────────────── -->
    <transition name="fade">
      <div
        v-if="sizeChartOpen"
        class="fixed inset-0 z-50 flex items-end justify-center bg-black/40 p-0 sm:items-center sm:p-4"
        role="dialog"
        aria-modal="true"
        aria-labelledby="size-chart-title"
        @click.self="closeSizeChart"
      >
        <div class="flex max-h-[88vh] w-full max-w-lg flex-col rounded-t-2xl bg-white shadow-lg sm:max-h-[85vh] sm:rounded-2xl">
          <div class="flex items-center justify-between gap-3 border-b border-stone-100 px-4 py-3.5 sm:px-5">
            <div class="min-w-0">
              <h3 id="size-chart-title" class="truncate text-base font-semibold text-ink">{{ sizeChart.title }}</h3>
              <p class="mt-0.5 truncate text-xs text-stone-500">{{ product.title }}</p>
            </div>
            <button
              type="button"
              class="shrink-0 rounded-md p-1.5 text-stone-400 hover:bg-stone-50 hover:text-ink"
              aria-label="Close size chart"
              @click="closeSizeChart"
            >
              <X :size="18" />
            </button>
          </div>

          <div class="flex-1 overflow-y-auto px-4 py-4 sm:px-5">
            <p class="mb-3 text-xs leading-relaxed text-stone-500">{{ sizeChart.tip }}</p>
            <div class="overflow-x-auto rounded-lg border border-stone-200">
              <table class="w-full min-w-[18rem] border-collapse text-left text-xs sm:text-sm">
                <thead>
                  <tr class="bg-stone-50">
                    <th
                      v-for="(h, hi) in sizeChart.headers"
                      :key="hi"
                      class="whitespace-nowrap border-b border-stone-200 px-3 py-2.5 font-semibold text-ink"
                    >{{ h }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="(row, ri) in sizeChart.rows"
                    :key="ri"
                    class="odd:bg-white even:bg-stone-50/60"
                  >
                    <td class="whitespace-nowrap border-b border-stone-100 px-3 py-2 font-medium text-ink">{{ row.label }}</td>
                    <td
                      v-for="(c, ci) in row.cols"
                      :key="ci"
                      class="whitespace-nowrap border-b border-stone-100 px-3 py-2 text-stone-600"
                    >{{ c }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p class="mt-3 text-[11px] leading-relaxed text-stone-400">
              Sizes are indicative. Fit may vary by brand and fabric. Prefer the size that matches your usual fit.
            </p>
          </div>
        </div>
      </div>
    </transition>

    <!-- ── All reviews modal ────────────────────────────── -->
    <transition name="fade">
      <div
        v-if="allReviewsOpen"
        class="fixed inset-0 z-50 flex items-end justify-center bg-black/40 p-0 sm:items-center sm:p-4"
        @click.self="closeAllReviews"
      >
        <div class="flex max-h-[90vh] w-full max-w-lg flex-col rounded-t-2xl bg-white shadow-lg sm:rounded-2xl">
          <!-- Header -->
          <div class="flex items-center justify-between border-b border-stone-100 px-5 py-4">
            <div class="flex items-center gap-2">
              <h3 class="text-base font-semibold text-ink">Reviews &amp; Ratings</h3>
              <span class="flex items-center gap-1 text-sm text-stone-500">
                <svg class="h-3.5 w-3.5 fill-amber-400 text-amber-400" viewBox="0 0 20 20"><path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/></svg>
                {{ avgRating.toFixed(1) }} · {{ product.rating_count }}
              </span>
            </div>
            <button class="rounded px-2 py-1 text-xl leading-none text-stone-400 hover:bg-stone-50 hover:text-ink" aria-label="Close" @click="closeAllReviews">&times;</button>
          </div>

          <!-- Scrollable full list -->
          <div class="flex-1 space-y-2.5 overflow-y-auto px-5 py-4">
            <div v-for="(rv, i) in reviews" :key="i" class="rounded-lg border border-stone-200 p-3">
              <div class="mb-1 flex items-center gap-2">
                <div class="flex gap-0.5">
                  <svg v-for="s in 5" :key="s" :class="['h-3 w-3', s <= (rv.rating || 0) ? 'fill-amber-400 text-amber-400' : 'fill-stone-200 text-stone-200']" viewBox="0 0 20 20"><path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/></svg>
                </div>
                <span v-if="rv.is_verified_purchase" class="badge-green text-xs">Verified Purchase</span>
              </div>
              <p v-if="rv.title" class="text-sm font-medium text-ink">{{ rv.title }}</p>
              <p class="mt-0.5 text-sm text-stone-600">{{ rv.body || rv.review_text || '' }}</p>
              <div v-if="rv.photos && rv.photos.length" class="mt-2 flex flex-wrap gap-2">
                <a
                  v-for="(ph, pi) in rv.photos"
                  :key="pi"
                  :href="resolveMediaUrl(MEDIA_BASE, ph)"
                  target="_blank"
                  rel="noopener"
                  class="block h-14 w-14 overflow-hidden rounded-md border border-stone-200"
                >
                  <img :src="resolveMediaUrl(MEDIA_BASE, ph)" alt="Review photo" class="h-full w-full object-cover" loading="lazy" />
                </a>
              </div>
              <p v-if="rv.customer_name || rv.author_name" class="mt-1.5 text-xs text-stone-400">— {{ rv.customer_name || rv.author_name }}</p>
            </div>
          </div>
        </div>
      </div>
    </transition>
  </div>
</template>

<style scoped>
.fade-enter-active, .fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
.img-fade-enter-active, .img-fade-leave-active { transition: opacity 0.2s ease; }
.img-fade-enter-from, .img-fade-leave-to { opacity: 0; }
</style>
