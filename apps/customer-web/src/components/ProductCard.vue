<script setup lang="ts">
import { ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import { Heart, Plus, Check, Loader2 } from 'lucide-vue-next'
import type { ListingCard } from '@zolido/types'
import { formatINR, discountPercent, resolveMediaUrl, extractApiError } from '@zolido/shared'
import { MEDIA_BASE, pub } from '@/api'
import { useWishlistStore } from '@/stores/wishlist'
import { useToastStore } from '@/stores/toast'
import { useCartStore } from '@/stores/cart'

// `addToCart` opts a card into showing a quick add-to-cart button (used by the
// cart "You may also like" slider). Off everywhere else so existing cards are
// unchanged.
const props = defineProps<{ product: ListingCard; compact?: boolean; addToCart?: boolean }>()
const wishlist = useWishlistStore()
const toast = useToastStore()
const cart = useCartStore()

const off     = () => discountPercent(props.product.mrp, props.product.min_price)
const imgLoaded = ref(false)

const wishlisted = computed(() => wishlist.has(props.product.product_id))
const wishlisting = computed(() => !!wishlist.busy[props.product.product_id])
const hasRating = computed(() => (props.product.rating_count ?? 0) > 0 && (props.product.rating_avg ?? 0) > 0)
const ratingLabel = computed(() => (props.product.rating_avg ?? 0).toFixed(1))

async function toggleWishlist(e: MouseEvent) {
  e.preventDefault()
  e.stopPropagation()
  try {
    const now = await wishlist.toggle(wishlist.cardFromListing(props.product))
    toast.success(now ? 'Added to wishlist' : 'Removed from wishlist')
  } catch (err) {
    toast.error(extractApiError(err))
  }
}

// Quick add-to-cart. The listing card has no seller_listing_id (that lives on a
// variant), so we fetch the product's detail and add its first in-stock size —
// the same default ProductView picks. Multi-size products silently use that
// default; the user can still open the product to change size.
const adding = ref(false)
const added  = ref(false)
async function quickAdd(e: MouseEvent) {
  e.preventDefault()
  e.stopPropagation()
  if (adding.value || added.value) return
  if (props.product.in_stock === false) { toast.error('This item is out of stock.'); return }
  adding.value = true
  try {
    const detail = await pub.product(props.product.slug)
    const variants = detail.variants || []
    const variant = variants.find(v => (v.available_quantity ?? 0) > 0) || variants[0]
    if (!variant?.seller_listing_id) { toast.error('This item is unavailable.'); return }
    await cart.add({
      seller_listing_id: variant.seller_listing_id,
      quantity: 1,
      product_title: detail.title,
      slug: detail.slug,
      image: detail.images?.[0]?.file_key || props.product.primary_image || '',
      seller_name: detail.brand_name || props.product.seller_name || 'ZOLIDO',
      sku: variant.variant_code,
      unit_price: variant.selling_price ?? props.product.min_price,
      available_quantity: variant.available_quantity ?? 99,
    })
    added.value = true
    toast.success('Added to cart')
    setTimeout(() => { added.value = false }, 1500)
  } catch (err) {
    toast.error(extractApiError(err))
  } finally {
    adding.value = false
  }
}
</script>

<template>
  <RouterLink
    :to="`/product/${product.slug}`"
    class="group relative flex h-full flex-col overflow-hidden rounded-lg border border-stone-200 bg-white transition-shadow hover:shadow-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ink"
    :aria-label="product.title"
  >
    <!-- Image — fixed aspect so all cards match -->
    <div class="relative aspect-[3/4] w-full shrink-0 overflow-hidden bg-stone-100">
      <div v-if="!imgLoaded" class="skeleton absolute inset-0" />

      <img
        v-if="product.primary_image"
        :src="resolveMediaUrl(MEDIA_BASE, product.primary_image, 400)"
        :alt="product.title"
        class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
        loading="lazy"
        decoding="async"
        @load="imgLoaded = true"
        :class="imgLoaded ? 'opacity-100' : 'opacity-0'"
      />
      <div v-else class="flex h-full w-full items-center justify-center text-xs text-stone-400">
        No image
      </div>

      <div v-if="product.in_stock === false" class="absolute inset-0 flex items-center justify-center bg-white/60">
        <span class="rounded bg-stone-900/85 px-2.5 py-1 text-xs font-semibold text-white">Out of Stock</span>
      </div>

      <span
        v-if="off() > 0 && product.in_stock !== false"
        class="absolute left-2 top-2 rounded bg-accent px-1.5 py-0.5 text-[10px] font-semibold leading-none text-white sm:text-xs"
      >
        {{ off() }}% off
      </span>

      <button
        type="button"
        class="absolute right-2 top-2 flex h-8 w-8 items-center justify-center rounded-full bg-white/90 shadow-sm transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ink disabled:pointer-events-none"
        :class="wishlisted ? 'text-red-500' : 'text-stone-400 hover:text-red-500'"
        :disabled="wishlisting"
        :aria-label="wishlisted ? 'Remove from wishlist' : 'Add to wishlist'"
        :aria-pressed="wishlisted"
        @click="toggleWishlist"
      >
        <Heart :size="16" :class="[wishlisting ? 'animate-pulse' : '', wishlisted ? 'fill-current' : '']" />
      </button>

      <!-- Rating badge on image — doesn’t change card height -->
      <div
        v-if="hasRating"
        class="absolute bottom-2 left-2 flex items-center gap-1 rounded-md bg-white/95 px-1.5 py-0.5 shadow-sm ring-1 ring-black/5"
        :aria-label="`Rated ${ratingLabel} from ${product.rating_count} reviews`"
      >
        <span class="text-[11px] font-bold tabular-nums text-ink">{{ ratingLabel }}</span>
        <svg class="h-3 w-3 fill-amber-400 text-amber-400" viewBox="0 0 20 20" aria-hidden="true">
          <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/>
        </svg>
        <span class="text-[10px] font-medium text-stone-400">| {{ product.rating_count }}</span>
      </div>

      <button
        v-if="addToCart && product.in_stock !== false"
        type="button"
        class="absolute bottom-2 right-2 flex h-8 w-8 items-center justify-center rounded-full shadow-sm transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent disabled:pointer-events-none"
        :class="added ? 'bg-emerald-500 text-white' : 'bg-accent text-white hover:bg-accent-dark'"
        :disabled="adding"
        :aria-label="added ? 'Added to cart' : 'Add to cart'"
        @click="quickAdd"
      >
        <Loader2 v-if="adding" :size="16" class="animate-spin" />
        <Check v-else-if="added" :size="16" />
        <Plus v-else :size="16" />
      </button>
    </div>

    <!-- Info — fixed structure so all cards stay equal height -->
    <div class="flex min-h-[4.75rem] flex-1 flex-col" :class="compact ? 'p-2' : 'p-3'">
      <p class="truncate text-[10px] uppercase tracking-wide text-stone-400">{{ product.brand_name || '—' }}</p>
      <p class="mt-0.5 line-clamp-2 min-h-[2.25rem] text-sm font-medium leading-snug text-ink">{{ product.title }}</p>

      <div class="mt-auto flex items-baseline gap-1.5 pt-1.5">
        <span class="text-sm font-semibold tabular-nums text-ink">{{ formatINR(product.min_price) }}</span>
        <span v-if="off() > 0" class="text-[11px] tabular-nums text-stone-400 line-through">{{ formatINR(product.mrp) }}</span>
      </div>

      <p v-if="!compact" class="mt-1 truncate text-xs text-stone-400">{{ product.seller_name }}</p>
    </div>
  </RouterLink>
</template>
