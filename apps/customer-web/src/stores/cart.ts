import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { CartItem } from '@zolido/types'
import { customer } from '@/api'
import { useAuthStore } from '@/stores/auth'

// A guest cart line stored locally before the user signs in. We keep the
// minimum needed to render the cart and to replay adds onto the server cart
// after login. seller_listing_id is the stable server identifier.
export interface GuestLine {
  seller_listing_id: string
  quantity: number
  product_title: string
  slug: string
  image: string
  seller_name: string
  sku: string
  unit_price: number
  available_quantity: number
}

const GUEST_KEY = 'zolido_guest_cart'

function readGuest(): GuestLine[] {
  try {
    return JSON.parse(localStorage.getItem(GUEST_KEY) || '[]')
  } catch {
    return []
  }
}
function writeGuest(lines: GuestLine[]) {
  localStorage.setItem(GUEST_KEY, JSON.stringify(lines))
}

// The cart store presents one unified interface. When authenticated it proxies
// the server cart; as a guest it keeps items in localStorage.
export const useCartStore = defineStore('cart', () => {
  const items = ref<CartItem[]>([])
  const guest = ref<GuestLine[]>(readGuest())
  const loading = ref(false)
  const serverSummary = ref({ subtotal: 0, mrpSubtotal: 0, productDiscountTotal: 0, deliveryTotal: 0, platformFee: 0, grandTotal: 0 })
  const storePolicy = ref<Record<string, string | number>>({})

  const auth = () => useAuthStore()

  const count = computed(() =>
    auth().isAuthenticated
      ? items.value.reduce((s, i) => s + i.quantity, 0)
      : guest.value.reduce((s, i) => s + i.quantity, 0)
  )

  const lines = computed<CartItem[]>(() =>
    auth().isAuthenticated
      ? items.value
      : guest.value.map((g, i) => ({
          id: `guest-${i}`,
          seller_listing_id: g.seller_listing_id,
          product_id: '',
          product_title: g.product_title,
          slug: g.slug,
          sku: g.sku,
          image: g.image,
          seller_name: g.seller_name,
          quantity: g.quantity,
          unit_price: g.unit_price,
          mrp: g.unit_price,
          unit_discount: 0,
          line_discount: 0,
          available_quantity: g.available_quantity,
          line_total: g.unit_price * g.quantity,
        }))
  )

  const subtotal = computed(() => auth().isAuthenticated
    ? serverSummary.value.subtotal
    : lines.value.reduce((s, i) => s + i.line_total, 0))
  const mrpSubtotal = computed(() => auth().isAuthenticated
    ? serverSummary.value.mrpSubtotal
    : lines.value.reduce((s, i) => s + i.mrp * i.quantity, 0))
  const productDiscountTotal = computed(() => auth().isAuthenticated
    ? serverSummary.value.productDiscountTotal
    : lines.value.reduce((s, i) => s + i.line_discount, 0))
  const platformFee = computed(() => auth().isAuthenticated ? serverSummary.value.platformFee : 0)

  async function refresh() {
    if (!auth().isAuthenticated) return
    loading.value = true
    try {
      const res = await customer.cart()
      items.value = res.items || []
      serverSummary.value = {
        subtotal: res.subtotal || 0,
        mrpSubtotal: res.mrp_subtotal || 0,
        productDiscountTotal: res.product_discount_total || 0,
        deliveryTotal: res.delivery_total || 0,
        platformFee: res.platform_fee || 0,
        grandTotal: res.grand_total || 0,
      }
      storePolicy.value = res.store_policy && typeof res.store_policy === "object" ? res.store_policy : {}
    } finally {
      loading.value = false
    }
  }

  async function add(line: GuestLine) {
    if (auth().isAuthenticated) {
      await customer.addToCart(line.seller_listing_id, line.quantity)
      await refresh()
      return
    }
    const existing = guest.value.find(g => g.seller_listing_id === line.seller_listing_id)
    if (existing) {
      existing.quantity = Math.min(existing.quantity + line.quantity, line.available_quantity || 99)
    } else {
      guest.value.push({ ...line })
    }
    writeGuest(guest.value)
  }

  async function updateQty(sellerListingId: string, quantity: number) {
    if (quantity < 1) return
    if (auth().isAuthenticated) {
      // Optimistic: show the new quantity at once, restore it if the update fails.
      const before = items.value
      items.value = before.map((i) => i.seller_listing_id === sellerListingId
        ? { ...i, quantity, line_total: i.unit_price * quantity }
        : i)
      try {
        await customer.updateCartItem(sellerListingId, quantity)
      } catch (e) {
        items.value = before
        throw e
      }
      await refresh() // totals, discounts and stock limits come from the server
      return
    }
    const g = guest.value.find(x => x.seller_listing_id === sellerListingId)
    if (g) { g.quantity = quantity; writeGuest(guest.value) }
  }

  async function remove(sellerListingId: string) {
    if (auth().isAuthenticated) {
      const before = items.value
      items.value = before.filter((i) => i.seller_listing_id !== sellerListingId) // optimistic
      try {
        await customer.removeCartItem(sellerListingId)
      } catch (e) {
        items.value = before
        throw e
      }
      await refresh()
      return
    }
    guest.value = guest.value.filter(x => x.seller_listing_id !== sellerListingId)
    writeGuest(guest.value)
  }

  // mergeGuestIntoServer replays the guest cart onto the server cart after a
  // successful login, then clears the local cart. Best-effort per line.
  async function mergeGuestIntoServer() {
    const local = readGuest()
    if (!local.length) { await refresh(); return }
    for (const g of local) {
      try {
        await customer.addToCart(g.seller_listing_id, g.quantity)
      } catch { /* skip lines that can't be added (e.g. out of stock) */ }
    }
    localStorage.removeItem(GUEST_KEY)
    guest.value = []
    await refresh()
  }

  function clearGuest() {
    localStorage.removeItem(GUEST_KEY)
    guest.value = []
  }

  // moveToWishlist removes a cart line and adds its product to the wishlist.
  // Returns true on success. The wishlist add is done by the caller (which has
  // the wishlist store + product_id); here we only drop the cart line so the
  // store stays free of cross-store imports.
  async function removeByListing(sellerListingId: string) {
    await remove(sellerListingId)
  }

  return {
    items, guest, loading, count, lines, subtotal, mrpSubtotal, productDiscountTotal, platformFee, storePolicy,
    refresh, add, updateQty, remove, removeByListing, mergeGuestIntoServer, clearGuest,
  }
})
