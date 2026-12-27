<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import {
  ChevronRight, ChevronLeft, Save, Info, UploadCloud, X, Star, Loader2,
  Plus, FileSpreadsheet, ArrowLeft, Check, Trash2,
} from 'lucide-vue-next'
import type { Gender, Category } from '@zolido/types'
import { seller, api, MEDIA_BASE } from '@/api'
import { publicApi } from '@zolido/api-client'
import { extractApiError, resolveMediaUrl } from '@zolido/shared'

const route   = useRoute()
const router  = useRouter()
const editing = computed(() => !!route.params.id)
const pub     = publicApi(api)

// New product: pick single vs CSV first (no separate nav item for CSV).
// ?mode=single skips the chooser (e.g. from Products "Add single product").
const addMode = ref<'choose' | 'single'>(
  editing.value || route.query.mode === 'single' ? 'single' : 'choose',
)

const step   = ref(1)
const STEPS  = [
  { key: 'basics',  label: 'Basics',          hint: 'Name, brand & photos' },
  { key: 'type',    label: 'Type',            hint: 'Category, season, gender' },
  { key: 'pricing', label: 'Pricing & Stock', hint: 'Price and sizes' },
  { key: 'review',  label: 'Review',          hint: 'Check & submit' },
] as const

const productStatus = ref('')
const deleting = ref(false)

// Product "type" categories the seller picks from. Slugs match the backend
// gender-neutral categories (resolved/created server-side by slug).
const TYPE_CATEGORIES = [
  { slug: 'upperwear',  label: 'Upperwear',  desc: 'Shirts, tees, jackets' },
  { slug: 'bottomwear', label: 'Bottomwear', desc: 'Jeans, trousers, shorts' },
  { slug: 'innerwear',  label: 'Innerwear',  desc: 'Vests, thermals' },
  { slug: 'underwear',  label: 'Underwear',  desc: 'Briefs, boxers' },
  { slug: 'shoes',      label: 'Shoes',      desc: 'Footwear' },
]
const SEASONS = [
  { value: 'all',    label: 'All season' },
  { value: 'summer', label: 'Summer' },
  { value: 'winter', label: 'Winter' },
]

const MAX_IMAGE_MB = 5           // per-image size limit (client-side guard)
const MIN_LIVE_IMAGES = 3       // photos needed before customers can see the product
const MAX_IMAGES   = 8           // how many images a seller may attach

const genders    = ref<Gender[]>([])
const categories = ref<Category[]>([])
const error      = ref('')
const saving     = ref(false)
const uploadErr  = ref('')
const uploading  = ref(false)

interface UploadedImage { key: string; url: string; alt: string }

const form = ref({
  title: '', description: '', brand: '',
  gender_id: '', season: 'all',
  mrp: 0, selling_price: 0,
})
const images = ref<UploadedImage[]>([])
// The selected product-type slug is the source of truth we send to the API.
const selectedTypeSlug = ref('')

// ── Size-based stock ──────────────────────────────────────────
// The size set is auto-decided from the product type:
//   • shoes           → shoe numbers (UK/IN)
//   • bottomwear      → waist sizes (jeans/trousers)
//   • upperwear/inner → apparel letter sizes (S/M/L/XL…)
//   • underwear       → letter sizes
const APPAREL_SIZES = ['XS', 'S', 'M', 'L', 'XL', 'XXL', '3XL']
const WAIST_SIZES   = ['28', '30', '32', '34', '36', '38', '40', '42']
const SHOE_SIZES    = ['5', '6', '7', '8', '9', '10', '11', '12']
const sizeSetLabel = computed(() => {
  if (selectedTypeSlug.value === 'shoes') return 'Shoe sizes'
  if (selectedTypeSlug.value === 'bottomwear') return 'Waist sizes'
  return 'Sizes'
})
const sizeOptions = computed(() => {
  switch (selectedTypeSlug.value) {
    case 'shoes':      return SHOE_SIZES
    case 'bottomwear': return WAIST_SIZES
    default:           return APPAREL_SIZES  // upperwear, innerwear, underwear
  }
})

// sizeStock: which sizes are selected and how many pieces each has.
const sizeStock = ref<Record<string, number>>({})
function toggleSize(sz: string) {
  if (sz in sizeStock.value) {
    const next = { ...sizeStock.value }
    delete next[sz]
    sizeStock.value = next
  } else {
    sizeStock.value = { ...sizeStock.value, [sz]: 0 }
  }
}
const selectedSizes = computed(() => Object.keys(sizeStock.value))
const totalStock = computed(() => Object.values(sizeStock.value).reduce((a, b) => a + (Number(b) || 0), 0))
const sizesPayload = computed(() =>
  Object.entries(sizeStock.value).map(([size, quantity]) => ({ size, quantity: Number(quantity) || 0 })),
)

function flatten(cats: Category[]): Category[] {
  const out: Category[] = []
  const walk = (list: Category[]) => list.forEach(c => { out.push(c); if (c.children) walk(c.children) })
  walk(cats)
  return out
}

onMounted(async () => {
  const [g, c] = await Promise.all([
    pub.genders().catch(() => []),
    pub.categories().then(cs => flatten(cs as Category[])).catch(() => []),
  ])
  genders.value    = g as Gender[]
  categories.value = c

  if (editing.value) {
    const p = await seller.product(route.params.id as string).catch(() => null)
    if (p) {
      productStatus.value    = p.status || ''
      form.value.title       = p.title
      form.value.description = p.description
      form.value.brand       = p.brand_name || ''
      form.value.gender_id   = p.gender_id || ''
      form.value.season      = p.season || 'all'
      if (p.variants?.[0]) {
        form.value.mrp           = p.variants[0].mrp
        form.value.selling_price = p.variants[0].selling_price
      }
      const match = categories.value.find(cat => cat.id === p.category_id)
      if (match && TYPE_CATEGORIES.some(t => t.slug === match.slug)) {
        selectedTypeSlug.value = match.slug
      }
      // Prefill per-size stock from the product's variants.
      const sizes: Record<string, number> = {}
      for (const v of (p.variants || [])) {
        const label = v.size || v.variant_code
        if (label && label.toUpperCase() !== 'DEFAULT') sizes[label] = v.available_quantity ?? 0
      }
      if (Object.keys(sizes).length) sizeStock.value = sizes
      images.value = (p.images || []).map(img => ({
        key: img.file_key,
        url: resolveMediaUrl(MEDIA_BASE, img.file_key),
        alt: img.alt_text || '',
      }))
    }
  }
})

function pickType(slug: string) {
  const prev = selectedTypeSlug.value
  selectedTypeSlug.value = slug
  error.value = ''
  // Changing the type changes the valid size set, so reset any picked sizes
  // (only on create; edit doesn't collect sizes here).
  if (prev !== slug && !editing.value) sizeStock.value = {}
}

// ── Image upload ──────────────────────────────────────────────
async function onFiles(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = ''
  uploadErr.value = ''

  for (const file of files) {
    if (images.value.length >= MAX_IMAGES) { uploadErr.value = `You can upload up to ${MAX_IMAGES} images.`; break }
    if (!file.type.startsWith('image/'))   { uploadErr.value = 'Only image files are allowed.'; continue }
    if (file.size > MAX_IMAGE_MB * 1024 * 1024) { uploadErr.value = `Each image must be under ${MAX_IMAGE_MB}MB.`; continue }
    uploading.value = true
    try {
      const res = await seller.uploadImage(file)
      images.value.push({ key: res.key, url: res.url || resolveMediaUrl(MEDIA_BASE, res.key), alt: '' })
    } catch (err) {
      uploadErr.value = extractApiError(err)
    } finally {
      uploading.value = false
    }
  }
}

function removeImage(i: number) { images.value.splice(i, 1) }
function makePrimary(i: number) {
  if (i === 0) return
  const [img] = images.value.splice(i, 1)
  images.value.unshift(img)
}

// ── Derived ───────────────────────────────────────────────────
const off = computed(() => {
  if (!form.value.mrp || !form.value.selling_price) return 0
  return Math.round((1 - form.value.selling_price / form.value.mrp) * 100)
})
const imagePayload = computed(() => images.value.map(i => ({ key: i.key, alt: i.alt })))

// ── Validation per step ───────────────────────────────────────
const step1Valid = computed(() =>
  form.value.title.trim().length > 1 && form.value.brand.trim().length > 0
)
const step2Valid = computed(() => !!selectedTypeSlug.value)
const priceValid = computed(() => form.value.mrp > 0 && form.value.selling_price > 0 && form.value.selling_price <= form.value.mrp)
// On create at least one size with stock is required; on edit, sizes/stock are
// managed from the Inventory page so only price matters here.
const step3Valid = computed(() => priceValid.value && (editing.value || selectedSizes.value.length > 0))

function step1Error(): string {
  if (form.value.title.trim().length <= 1) return 'Enter a product title.'
  if (form.value.brand.trim().length === 0) return 'Enter a brand name.'
  return ''
}
function step3Error(): string {
  if (!priceValid.value) return 'Enter a valid MRP and selling price (selling ≤ MRP).'
  if (!editing.value && selectedSizes.value.length === 0) return 'Add at least one size with stock.'
  return ''
}

function next() {
  error.value = ''
  if (step.value === 1 && !step1Valid.value) { error.value = step1Error(); return }
  if (step.value === 2 && !step2Valid.value) { error.value = 'Pick a product type.'; return }
  if (step.value === 3 && !step3Valid.value) { error.value = step3Error(); return }
  if (step.value < STEPS.length) step.value++
}

async function save() {
  error.value = ''
  if (!step1Valid.value) { error.value = step1Error(); step.value = 1; return }
  if (!step2Valid.value) { error.value = 'Pick a product type.'; step.value = 2; return }
  if (!step3Valid.value) { error.value = step3Error(); step.value = 3; return }
  saving.value = true
  try {
    const common = {
      title: form.value.title,
      description: form.value.description,
      brand_name: form.value.brand.trim(),
      gender_id: form.value.gender_id || null,
      category_slug: selectedTypeSlug.value,
      season: form.value.season,
      mrp: form.value.mrp,
      selling_price: form.value.selling_price,
      discount_percent: off.value,
      images: imagePayload.value,
    }
    if (editing.value) {
      // Sizes/stock are edited from Inventory; here we update core fields only.
      await seller.updateProduct(route.params.id as string, common)
    } else {
      await seller.createProduct({ ...common, sizes: sizesPayload.value })
    }
    router.push('/products')
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    saving.value = false
  }
}

const canDeleteProduct = computed(() =>
  editing.value,
)

const progressPct = computed(() => Math.round((step.value / STEPS.length) * 100))

async function deleteProduct() {
  if (!canDeleteProduct.value || deleting.value) return
  const ok = window.confirm('Delete this product? This cannot be undone.')
  if (!ok) return
  deleting.value = true
  error.value = ''
  try {
    await seller.deleteProduct(route.params.id as string)
    router.push('/products')
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    deleting.value = false
  }
}

function goToStep(n: number) {
  if (n < step.value) step.value = n
}
</script>

<template>
  <div class="mx-auto max-w-xl pb-8">
    <RouterLink to="/products" class="mb-3 inline-flex items-center gap-1 text-sm text-stone-500 hover:text-ink">
      <ArrowLeft :size="15" /> Back to products
    </RouterLink>

    <!-- Header -->
    <div class="mb-5 flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="text-lg font-semibold text-ink sm:text-xl">{{ editing ? 'Edit Product' : 'Add Product' }}</h1>
        <p class="mt-0.5 text-xs text-stone-500">
          {{ !editing && addMode === 'choose'
            ? 'Don’t know CSV? Use “Add many products” → Easy fill (Simple).'
            : 'No approval needed. Products go live once they have 3 or more photos.' }}
        </p>
      </div>
      <button
        v-if="canDeleteProduct"
        type="button"
        class="inline-flex items-center gap-1.5 rounded-lg border border-red-200 bg-red-50 px-3 py-1.5 text-xs font-medium text-red-700 hover:bg-red-100 disabled:opacity-50"
        :disabled="deleting || saving"
        @click="deleteProduct"
      >
        <Trash2 :size="13" /> {{ deleting ? 'Deleting…' : 'Delete product' }}
      </button>
    </div>

    <!-- Choose: single product vs many (new products only) -->
    <div v-if="!editing && addMode === 'choose'" class="space-y-3">
      <div class="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2.5 text-xs text-amber-950">
        <strong>Tip:</strong> If you don’t know CSV / Excel, choose <strong>Add many products</strong> —
        you can fill a simple form there. CSV is optional.
      </div>
      <div class="grid gap-3 sm:grid-cols-2">
        <button
          type="button"
          class="card flex flex-col items-start gap-2 p-4 text-left transition-colors hover:border-ink/30 hover:bg-stone-50"
          @click="addMode = 'single'"
        >
          <span class="flex h-9 w-9 items-center justify-center rounded-lg bg-ink text-white">
            <Plus :size="18" />
          </span>
          <span class="text-sm font-semibold text-ink">Add single product</span>
          <span class="text-xs text-stone-500">One product — step-by-step form.</span>
        </button>
        <RouterLink
          to="/products/import"
          class="card flex flex-col items-start gap-2 p-4 text-left transition-colors hover:border-ink/30 hover:bg-stone-50"
        >
          <span class="flex h-9 w-9 items-center justify-center rounded-lg bg-stone-100 text-ink">
            <FileSpreadsheet :size="18" />
          </span>
          <span class="text-sm font-semibold text-ink">Add many products</span>
          <span class="text-xs text-stone-500">Don’t know CSV? Use Easy fill (Simple). CSV is optional.</span>
        </RouterLink>
      </div>
    </div>

    <template v-else>
      <!-- Progress -->
      <div class="mb-5 rounded-xl border border-stone-200 bg-white p-4 shadow-sm">
        <div class="mb-3 flex items-center justify-between gap-2">
          <p class="text-sm font-semibold text-ink">{{ STEPS[step - 1].label }}</p>
          <p class="text-xs text-stone-500">Step {{ step }} of {{ STEPS.length }}</p>
        </div>
        <div class="mb-4 h-1.5 overflow-hidden rounded-full bg-stone-100">
          <div
            class="h-full rounded-full bg-ink transition-all duration-300 ease-out"
            :style="{ width: `${progressPct}%` }"
          />
        </div>
        <div class="grid grid-cols-4 gap-1.5">
          <button
            v-for="(s, i) in STEPS"
            :key="s.key"
            type="button"
            class="rounded-lg px-1 py-2 text-center transition-colors"
            :class="step === i + 1
              ? 'bg-ink text-white'
              : step > i + 1
                ? 'bg-emerald-50 text-emerald-800 hover:bg-emerald-100'
                : 'bg-stone-50 text-stone-400'"
            :disabled="i + 1 > step"
            @click="goToStep(i + 1)"
          >
            <span
              class="mx-auto mb-1 flex h-6 w-6 items-center justify-center rounded-full text-[11px] font-semibold"
              :class="step === i + 1
                ? 'bg-white/20 text-white'
                : step > i + 1
                  ? 'bg-emerald-100 text-emerald-700'
                  : 'bg-stone-200/80 text-stone-500'"
            >
              <Check v-if="step > i + 1" :size="12" />
              <template v-else>{{ i + 1 }}</template>
            </span>
            <span class="block text-[10px] font-medium leading-tight sm:text-[11px]">{{ s.label }}</span>
          </button>
        </div>
        <p class="mt-3 text-xs text-stone-500">{{ STEPS[step - 1].hint }}</p>
      </div>

      <div class="rounded-xl border border-stone-200 bg-white p-4 shadow-sm sm:p-5">
        <!-- STEP 1: Basics -->
        <div v-show="step === 1" class="space-y-4">
          <div>
            <label class="label" for="title">Product title <span class="text-red-500">*</span></label>
            <input id="title" v-model="form.title" class="input" placeholder="e.g. Classic Oxford Shirt" required />
          </div>
          <div>
            <label class="label" for="brand">Brand <span class="text-red-500">*</span></label>
            <input id="brand" v-model="form.brand" class="input" placeholder="Your brand name" required />
          </div>
          <div>
            <label class="label" for="description">Description <span class="font-normal text-stone-400">optional</span></label>
            <textarea id="description" v-model="form.description" class="textarea" rows="3" placeholder="Fabric, fit, care…" />
          </div>

          <div>
            <label class="label">Photos</label>
            <p class="field-hint mb-2">Add {{ MIN_LIVE_IMAGES }} or more photos to make the product visible to customers. First image is the main photo. Max {{ MAX_IMAGES }}, {{ MAX_IMAGE_MB }}MB each.</p>
            <p
              :class="['mb-2 flex items-center gap-1.5 rounded-lg px-3 py-2 text-xs font-medium', images.length >= MIN_LIVE_IMAGES ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-600']"
            >
              <Info :size="13" class="shrink-0" />
              <template v-if="images.length >= MIN_LIVE_IMAGES">{{ images.length }} photos. This product will be live for customers.</template>
              <template v-else>{{ images.length }} of {{ MIN_LIVE_IMAGES }} photos. Add {{ MIN_LIVE_IMAGES - images.length }} more to make it live. Until then it is not listed.</template>
            </p>

            <div v-if="images.length" class="mb-3 grid grid-cols-3 gap-2 sm:grid-cols-4">
              <div
                v-for="(img, i) in images" :key="img.key"
                class="group relative aspect-square overflow-hidden rounded-lg border border-stone-200 bg-stone-50"
              >
                <img :src="img.url" :alt="img.alt || 'Product image'" class="h-full w-full object-cover" />
                <span v-if="i === 0" class="absolute left-1.5 top-1.5 rounded-md bg-ink px-1.5 py-0.5 text-[9px] font-semibold text-white">Main</span>
                <div class="absolute inset-x-0 bottom-0 flex items-center justify-between gap-1 bg-gradient-to-t from-black/60 to-transparent px-1.5 pb-1.5 pt-4 opacity-100 sm:opacity-0 sm:transition-opacity sm:group-hover:opacity-100">
                  <button v-if="i !== 0" type="button" class="text-[10px] font-medium text-white" @click="makePrimary(i)">
                    <Star :size="10" class="mr-0.5 inline" />Main
                  </button>
                  <span v-else />
                  <button type="button" class="rounded bg-white/15 p-0.5 text-white hover:bg-white/25" aria-label="Remove image" @click="removeImage(i)">
                    <X :size="13" />
                  </button>
                </div>
              </div>
            </div>

            <label
              v-if="images.length < MAX_IMAGES"
              class="flex cursor-pointer flex-col items-center justify-center gap-1.5 rounded-xl border-2 border-dashed border-stone-300 bg-stone-50/80 px-4 py-6 text-center transition-colors hover:border-stone-400 hover:bg-stone-50"
            >
              <Loader2 v-if="uploading" :size="22" class="animate-spin text-stone-400" />
              <UploadCloud v-else :size="22" class="text-stone-400" />
              <span class="text-sm font-medium text-stone-700">{{ uploading ? 'Uploading…' : 'Tap to upload photos' }}</span>
              <span class="text-[11px] text-stone-400">PNG, JPG, WEBP</span>
              <input type="file" accept="image/*" multiple class="hidden" :disabled="uploading" @change="onFiles" />
            </label>
            <p v-if="uploadErr" class="field-hint text-red-500">{{ uploadErr }}</p>
          </div>
        </div>

        <!-- STEP 2: Type -->
        <div v-show="step === 2" class="space-y-5">
          <div>
            <label class="label">Product type <span class="text-red-500">*</span></label>
            <p class="field-hint mb-2">Customers filter by this on the store.</p>
            <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <button
                v-for="t in TYPE_CATEGORIES" :key="t.slug"
                type="button"
                class="rounded-xl border px-3.5 py-3 text-left transition-all"
                :class="selectedTypeSlug === t.slug
                  ? 'border-ink bg-ink text-white shadow-sm'
                  : 'border-stone-200 bg-stone-50/50 text-ink hover:border-stone-300 hover:bg-white'"
                @click="pickType(t.slug)"
              >
                <span class="block text-sm font-semibold">{{ t.label }}</span>
                <span class="mt-0.5 block text-[11px]" :class="selectedTypeSlug === t.slug ? 'text-white/75' : 'text-stone-500'">{{ t.desc }}</span>
              </button>
            </div>
          </div>

          <div>
            <label class="label">Season</label>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="s in SEASONS" :key="s.value"
                type="button"
                class="rounded-full border px-3.5 py-1.5 text-xs font-medium transition-colors"
                :class="form.season === s.value ? 'border-ink bg-ink text-white' : 'border-stone-300 text-stone-700 hover:border-stone-500'"
                @click="form.season = s.value"
              >{{ s.label }}</button>
            </div>
          </div>

          <div>
            <label class="label">Gender <span class="font-normal text-stone-400">optional</span></label>
            <div class="flex flex-wrap gap-2">
              <button
                type="button"
                class="rounded-full border px-3.5 py-1.5 text-xs font-medium transition-colors"
                :class="!form.gender_id ? 'border-ink bg-ink text-white' : 'border-stone-300 text-stone-700 hover:border-stone-500'"
                @click="form.gender_id = ''"
              >Unisex</button>
              <button
                v-for="g in genders" :key="g.id"
                type="button"
                class="rounded-full border px-3.5 py-1.5 text-xs font-medium transition-colors"
                :class="form.gender_id === g.id ? 'border-ink bg-ink text-white' : 'border-stone-300 text-stone-700 hover:border-stone-500'"
                @click="form.gender_id = g.id"
              >{{ g.name }}</button>
            </div>
          </div>
        </div>

        <!-- STEP 3: Pricing & Stock -->
        <div v-show="step === 3" class="space-y-4">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="label">MRP (₹) <span class="text-red-500">*</span></label>
              <input v-model.number="form.mrp" type="number" min="0" inputmode="numeric" class="input" required />
            </div>
            <div>
              <label class="label">Selling price (₹) <span class="text-red-500">*</span></label>
              <input v-model.number="form.selling_price" type="number" min="0" inputmode="numeric" class="input" required />
            </div>
          </div>
          <div v-if="off > 0" class="flex items-center gap-2 rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-2.5">
            <Info :size="14" class="shrink-0 text-emerald-600" />
            <p class="text-xs text-emerald-800">Customers see <strong>{{ off }}% off</strong> from MRP</p>
          </div>
          <div v-else-if="form.selling_price > form.mrp && form.mrp > 0" class="flex items-center gap-2 rounded-xl border border-red-200 bg-red-50 px-3 py-2.5">
            <Info :size="14" class="shrink-0 text-red-600" />
            <p class="text-xs text-red-700">Selling price can’t be higher than MRP.</p>
          </div>

          <div v-if="!editing">
            <label class="label">Stock by size <span class="text-red-500">*</span></label>
            <p class="field-hint mb-2">
              {{ sizeSetLabel }} for <span class="capitalize">{{ selectedTypeSlug || 'this product' }}</span>.
              Tap sizes you sell, then enter quantity.
            </p>
            <div class="mb-3 flex flex-wrap gap-2">
              <button
                v-for="sz in sizeOptions" :key="sz"
                type="button"
                class="min-w-[2.5rem] rounded-lg border px-3 py-2 text-xs font-semibold transition-colors"
                :class="sz in sizeStock ? 'border-ink bg-ink text-white' : 'border-stone-300 text-stone-700 hover:border-stone-500'"
                @click="toggleSize(sz)"
              >{{ sz }}</button>
            </div>

            <div v-if="selectedSizes.length" class="space-y-2 rounded-xl border border-stone-100 bg-stone-50/80 p-3">
              <div v-for="sz in selectedSizes" :key="sz" class="flex items-center gap-3">
                <span class="w-10 shrink-0 text-sm font-semibold text-ink">{{ sz }}</span>
                <input
                  v-model.number="sizeStock[sz]"
                  type="number" min="0" inputmode="numeric"
                  class="input flex-1 bg-white"
                  :placeholder="`Qty for ${sz}`"
                />
                <button type="button" class="shrink-0 rounded-md p-1.5 text-stone-400 hover:bg-white hover:text-red-500" :aria-label="`Remove ${sz}`" @click="toggleSize(sz)">
                  <X :size="15" />
                </button>
              </div>
              <p class="pt-1 text-xs text-stone-500">
                Total <strong class="text-ink">{{ totalStock }}</strong> pcs · {{ selectedSizes.length }} size(s)
              </p>
            </div>
            <p v-else class="rounded-xl border border-dashed border-stone-200 px-3 py-4 text-center text-xs text-stone-400">
              Select at least one size above
            </p>
          </div>

          <div v-else class="rounded-xl border border-stone-200 bg-stone-50 p-3.5 text-xs text-stone-600">
            Per-size stock is managed on the <strong>Inventory</strong> page. This form updates product details &amp; price only.
          </div>
        </div>

        <!-- STEP 4: Review -->
        <div v-show="step === 4" class="space-y-4">
          <div v-if="images.length" class="flex gap-2 overflow-x-auto pb-1">
            <img
              v-for="img in images" :key="img.key"
              :src="img.url" alt="" class="h-20 w-14 shrink-0 rounded-lg border border-stone-200 object-cover"
            />
          </div>

          <div class="divide-y divide-stone-100 rounded-xl border border-stone-200 text-sm">
            <div class="flex justify-between gap-3 px-3.5 py-2.5"><span class="text-stone-500">Title</span><span class="text-right font-medium text-ink">{{ form.title || '—' }}</span></div>
            <div class="flex justify-between gap-3 px-3.5 py-2.5"><span class="text-stone-500">Brand</span><span class="font-medium">{{ form.brand || '—' }}</span></div>
            <div class="flex justify-between gap-3 px-3.5 py-2.5"><span class="text-stone-500">Type</span><span class="capitalize">{{ selectedTypeSlug || '—' }}</span></div>
            <div class="flex justify-between gap-3 px-3.5 py-2.5"><span class="text-stone-500">Season</span><span class="capitalize">{{ form.season }}</span></div>
            <div class="flex justify-between gap-3 px-3.5 py-2.5"><span class="text-stone-500">Gender</span><span>{{ genders.find(g => g.id === form.gender_id)?.name || 'Unisex' }}</span></div>
            <div class="flex justify-between gap-3 px-3.5 py-2.5">
              <span class="text-stone-500">Price</span>
              <span>₹{{ form.selling_price }} <span v-if="off > 0" class="text-emerald-600">({{ off }}% off)</span></span>
            </div>
            <div v-if="!editing" class="flex justify-between gap-3 px-3.5 py-2.5">
              <span class="text-stone-500">Stock</span>
              <span class="text-right text-xs">
                <template v-if="selectedSizes.length">
                  <span v-for="sz in selectedSizes" :key="sz" class="ml-1 inline-block">{{ sz }}: {{ sizeStock[sz] || 0 }}</span>
                  <span class="mt-0.5 block text-stone-400">Total {{ totalStock }} pcs</span>
                </template>
                <template v-else>—</template>
              </span>
            </div>
            <div class="flex justify-between gap-3 px-3.5 py-2.5"><span class="text-stone-500">Photos</span><span>{{ images.length }}</span></div>
          </div>

          <div
            :class="['flex items-start gap-2 rounded-xl border px-3.5 py-2.5 text-xs', images.length >= MIN_LIVE_IMAGES ? 'border-emerald-200 bg-emerald-50 text-emerald-800' : 'border-red-200 bg-red-50 text-red-700']"
          >
            <Info :size="14" class="mt-0.5 shrink-0" />
            <template v-if="images.length >= MIN_LIVE_IMAGES">This product goes live on ZOLIDO as soon as you save. No approval needed.</template>
            <template v-else>This product will NOT be listed yet. Add {{ MIN_LIVE_IMAGES - images.length }} more photo{{ MIN_LIVE_IMAGES - images.length === 1 ? '' : 's' }} (minimum {{ MIN_LIVE_IMAGES }}) and it will go live automatically. You can edit it later to add photos.</template>
          </div>
        </div>

        <p v-if="error" class="mt-4 rounded-xl border border-red-200 bg-red-50 px-3 py-2.5 text-xs text-red-600">{{ error }}</p>

        <!-- Navigation -->
        <div class="mt-5 flex flex-wrap items-center gap-2 border-t border-stone-100 pt-4">
          <button v-if="step > 1" type="button" class="btn-ghost" :disabled="saving" @click="step--">
            <ChevronLeft :size="15" /> Back
          </button>
          <div class="flex-1" />
          <button v-if="step < STEPS.length" type="button" class="btn-primary" @click="next">
            Continue <ChevronRight :size="15" />
          </button>
          <template v-else>
            <button type="button" class="btn-primary" :disabled="saving" @click="save()">
              <Save :size="15" /> {{ saving ? 'Saving…' : (editing ? 'Save changes' : 'Save product') }}
            </button>
          </template>
        </div>
      </div>
    </template>
  </div>
</template>
