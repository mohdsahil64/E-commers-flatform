<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Image, Plus, Pencil, X, UploadCloud, ArrowRight } from 'lucide-vue-next'
import type { Banner } from '@zolido/types'
import { admin, MEDIA_BASE } from '@/api'
import { resolveMediaUrl, extractApiError } from '@zolido/shared'

/* ── Website banner image handling ─────────────────────────────────
   Preserve each uploaded image's native dimensions and aspect ratio. The
   storefront scales the original asset responsively without cropping. */
const MAX_FILE_MB = 10
const ACCEPTED = ['image/jpeg', 'image/png', 'image/webp']

const banners  = ref<Banner[]>([])
const loading  = ref(true)
const showForm = ref(false)
const saving   = ref(false)
const error    = ref('')
const success  = ref('')
const desktopInput = ref<HTMLInputElement | null>(null)
const mobileInput = ref<HTMLInputElement | null>(null)
const uploading = ref({ desktop: false, mobile: false })
const previewDimensions = ref<{ width: number; height: number } | null>(null)
const previewRatio = ref('')
const imageSelectionError = ref({ desktop: false, mobile: false })
const brokenImageIds = ref(new Set<string>())

// null id = creating a new banner; otherwise editing that banner.
const editingId = ref<string | null>(null)

const form = ref({
  title: '',               // banner text (headline)
  subtitle: '',
  cta_label: '',           // button text
  image_key: '',           // desktop website banner storage key
  mobile_image_key: '',    // mobile website banner storage key
  desktop_preview: '',
  mobile_preview: '',
  destination_type: '',
  destination_value: '',
  title_font_size: 36, subtitle_font_size: 14, cta_font_size: 14,
  title_font_family: 'Outfit', subtitle_font_family: 'Outfit', cta_font_family: 'Outfit',
  title_color: '#FFFFFF', subtitle_color: '#FFFFFF', cta_text_color: '#FFFFFF', cta_bg_color: '#641E2B',
  title_font_weight: '700', subtitle_font_weight: '400', cta_font_weight: '600',
  overlay_x: 8, overlay_y: 65,
})

function resetForm() {
  if (form.value.desktop_preview.startsWith('blob:')) URL.revokeObjectURL(form.value.desktop_preview)
  if (form.value.mobile_preview.startsWith('blob:')) URL.revokeObjectURL(form.value.mobile_preview)
  form.value = { title: '', subtitle: '', cta_label: '', image_key: '', mobile_image_key: '', desktop_preview: '', mobile_preview: '', destination_type: '', destination_value: '', title_font_size: 36, subtitle_font_size: 14, cta_font_size: 14, title_font_family: 'Outfit', subtitle_font_family: 'Outfit', cta_font_family: 'Outfit', title_color: '#FFFFFF', subtitle_color: '#FFFFFF', cta_text_color: '#FFFFFF', cta_bg_color: '#641E2B', title_font_weight: '700', subtitle_font_weight: '400', cta_font_weight: '600', overlay_x: 8, overlay_y: 65 }
  editingId.value = null
  previewDimensions.value = null
  previewRatio.value = ''
  imageSelectionError.value = { desktop: false, mobile: false }
  error.value = ''
  if (desktopInput.value) desktopInput.value.value = ''
  if (mobileInput.value) mobileInput.value.value = ''
}

async function load() {
  banners.value = await admin.banners().catch(() => [])
}

function openCreate() {
  resetForm()
  showForm.value = true
  success.value = ''
}

function openEdit(b: Banner) {
  resetForm()
  editingId.value = b.id
  form.value.title = b.title
  form.value.subtitle = b.subtitle || ''
  form.value.cta_label = (b.targets || {}).cta_label || ''
  form.value.image_key = b.image_key || ''
  form.value.mobile_image_key = b.mobile_image_key || ''
  const targets = b.targets || {}
  form.value.destination_value = targets.url || targets.slug || targets.code || targets.q || targets.category || ''
  form.value.destination_type = form.value.destination_value ? (b.destination_type || 'category') : ''
  form.value.title_font_size = Number(targets.title_font_size) || 36
  form.value.subtitle_font_size = Number(targets.subtitle_font_size) || 14
  form.value.cta_font_size = Number(targets.cta_font_size) || 14
  form.value.title_font_family = targets.title_font_family || 'Outfit'
  form.value.subtitle_font_family = targets.subtitle_font_family || 'Outfit'
  form.value.cta_font_family = targets.cta_font_family || 'Outfit'
  form.value.title_color = targets.title_color || '#FFFFFF'
  form.value.subtitle_color = targets.subtitle_color || '#FFFFFF'
  form.value.cta_text_color = targets.cta_text_color || '#FFFFFF'
  form.value.cta_bg_color = targets.cta_bg_color || '#641E2B'
  form.value.title_font_weight = targets.title_font_weight || '700'
  form.value.subtitle_font_weight = targets.subtitle_font_weight || '400'
  form.value.cta_font_weight = targets.cta_font_weight || '600'
  const savedX = Number(targets.overlay_x)
  const savedY = Number(targets.overlay_y)
  form.value.overlay_x = Number.isFinite(savedX) && targets.overlay_x !== undefined ? Math.min(85, Math.max(0, savedX)) : 8
  form.value.overlay_y = Number.isFinite(savedY) && targets.overlay_y !== undefined ? Math.min(85, Math.max(0, savedY)) : 65
  form.value.desktop_preview = b.image_key ? resolveMediaUrl(MEDIA_BASE, b.image_key) : ''
  form.value.mobile_preview = b.mobile_image_key ? resolveMediaUrl(MEDIA_BASE, b.mobile_image_key) : ''
  previewDimensions.value = null
  previewRatio.value = ''
  showForm.value = true
  success.value = ''
}

function closeForm() {
  showForm.value = false
  resetForm()
}

// Website hero artwork follows the existing storefront's 16:9 desktop canvas.
// Preserve the original artwork; do not crop, stretch or add blank margins.
const REQUIRED_WIDTH = 2400
const REQUIRED_HEIGHT = 1350
const REQUIRED_RATIO = REQUIRED_WIDTH / REQUIRED_HEIGHT
async function validateBannerFile(file: File): Promise<File> {
  if (!ACCEPTED.includes(file.type)) throw new Error('Please choose a JPG, PNG or WebP image.')
  if (file.size > MAX_FILE_MB * 1024 * 1024) throw new Error(`Image is too large. Keep it under ${MAX_FILE_MB} MB.`)
  const bitmap = await createImageBitmap(file)
  const { width, height } = bitmap
  bitmap.close()
  const ratio = width / height
  if (width < 1200 || height < 675 || Math.abs(ratio - REQUIRED_RATIO) > 0.01) {
    throw new Error(`Incorrect banner dimensions: ${width} × ${height} px. Upload a 16:9 image (recommended ${REQUIRED_WIDTH} × ${REQUIRED_HEIGHT} px; minimum 1200 × 675 px). The image will not be cropped or stretched.`)
  }
  return file
}

function setPreviewDimensions(width: number, height: number) {
  if (!width || !height) return
  previewDimensions.value = { width, height }
  let a = width, b = height
  while (b) [a, b] = [b, a % b]
  previewRatio.value = `${width / a}:${height / a}`
}

function nudgeTextPosition(axis: 'x' | 'y', amount: number) {
  const key = axis === 'x' ? 'overlay_x' : 'overlay_y'
  form.value[key] = Math.min(85, Math.max(0, form.value[key] + amount))
}

function onPreviewLoad(e: Event) {
  const image = e.target as HTMLImageElement
  setPreviewDimensions(image.naturalWidth, image.naturalHeight)
}

async function onFileChange(e: Event, variant: 'desktop' | 'mobile' = 'desktop') {
  error.value = ''
  imageSelectionError.value[variant] = false
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  // Show the selected artwork immediately, even when its dimensions are wrong.
  // This keeps the preview visible so the admin can see why it was rejected.
  const previewField = variant === 'desktop' ? 'desktop_preview' : 'mobile_preview'
  const keyField = variant === 'desktop' ? 'image_key' : 'mobile_image_key'
  if (form.value[previewField].startsWith('blob:')) URL.revokeObjectURL(form.value[previewField])
  form.value[previewField] = URL.createObjectURL(file)
  if (variant === 'desktop') { previewDimensions.value = null; previewRatio.value = '' }

  uploading.value[variant] = true
  try {
    if (variant === 'desktop') await validateBannerFile(file)
    else {
      if (!ACCEPTED.includes(file.type)) throw new Error('Please choose a JPG, PNG or WebP image.')
      if (file.size > MAX_FILE_MB * 1024 * 1024) throw new Error(`Image is too large. Keep it under ${MAX_FILE_MB} MB.`)
      const bitmap = await createImageBitmap(file)
      const { width, height } = bitmap; bitmap.close()
      if (width < 600 || height < 750 || Math.abs(width / height - 0.8) > 0.05) throw new Error(`Incorrect mobile banner dimensions: ${width} × ${height} px. Upload a 4:5 portrait image (recommended 1080 × 1350 px; minimum 600 × 750 px).`)
    }
    const res = await admin.uploadImage(file)
    form.value[keyField] = res.key
  } catch (err) {
    imageSelectionError.value[variant] = true
    error.value = err instanceof Error ? err.message : extractApiError(err)
    input.value = ''
  } finally {
    uploading.value[variant] = false
  }
}

async function save() {
  error.value = ''
  success.value = ''
  if (!form.value.title.trim()) { error.value = 'Banner text is required.'; return }
  if (imageSelectionError.value.desktop || imageSelectionError.value.mobile) { error.value = 'Please choose a valid banner image and wait for its upload to finish.'; return }
  if (form.value.destination_type && !form.value.destination_value.trim()) { error.value = 'Please enter the URL or destination for this banner, or choose No Link.'; return }
  if (form.value.destination_type === 'filter' && !/^https?:\/\//i.test(form.value.destination_value.trim()) && !form.value.destination_value.trim().startsWith('/')) { error.value = 'Enter a full https:// URL or a website path starting with /. '; return }
  if (!form.value.image_key && !form.value.mobile_image_key) { error.value = 'Upload at least one Website Banner image: Desktop or Mobile Website.'; return }

  saving.value = true
  try {
    const targets: Record<string, string> = {}
    if (form.value.cta_label.trim()) targets.cta_label = form.value.cta_label.trim()
    targets.title_font_size = String(form.value.title_font_size)
    targets.subtitle_font_size = String(form.value.subtitle_font_size)
    targets.cta_font_size = String(form.value.cta_font_size)
    targets.title_font_family = form.value.title_font_family
    targets.subtitle_font_family = form.value.subtitle_font_family
    targets.cta_font_family = form.value.cta_font_family
    targets.title_color = form.value.title_color
    targets.subtitle_color = form.value.subtitle_color
    targets.cta_text_color = form.value.cta_text_color
    targets.cta_bg_color = form.value.cta_bg_color
    targets.title_font_weight = form.value.title_font_weight
    targets.subtitle_font_weight = form.value.subtitle_font_weight
    targets.cta_font_weight = form.value.cta_font_weight
    targets.overlay_x = String(form.value.overlay_x)
    targets.overlay_y = String(form.value.overlay_y)
    const dest = form.value.destination_value.trim()
    if (form.value.destination_type && dest) {
      if (form.value.destination_type === 'gender') targets.code = dest
      else if (form.value.destination_type === 'search') targets.q = dest
      else if (form.value.destination_type === 'filter') targets.url = dest
      else targets.slug = dest
    }

    const body = {
      title: form.value.title.trim(),
      subtitle: form.value.subtitle.trim(),
      image_key: form.value.image_key,               // empty on edit = keep existing
      mobile_image_key: form.value.mobile_image_key, // empty on edit = keep existing
      destination_type: form.value.destination_type || '',
      targets,
    }

    if (editingId.value) {
      await admin.updateBanner(editingId.value, body)
      success.value = 'Banner updated.'
    } else {
      await admin.createBanner(body)
      success.value = 'Banner created.'
    }
    closeForm()
    await load()
  } catch (err) {
    error.value = extractApiError(err)
  } finally {
    saving.value = false
  }
}

onMounted(async () => { await load(); loading.value = false })
</script>

<template>
  <div>
    <div class="page-header">
      <h1 class="page-title">Banners</h1>
      <button class="btn-primary" @click="openCreate"><Plus :size="15" /> Add Banner</button>
    </div>

    <p v-if="success" class="mb-4 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-700">{{ success }}</p>

    <!-- Create / edit form -->
    <div v-if="showForm" class="card p-5 mb-6 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-h4">{{ editingId ? 'Edit Banner' : 'New Banner' }}</h2>
        <button class="rounded p-1 text-stone-400 hover:bg-stone-50 hover:text-ink" aria-label="Close" @click="closeForm">
          <X :size="18" />
        </button>
      </div>

      <!-- Website-only banner image upload -->
      <div class="grid gap-4">
        <!-- Desktop / laptop image -->
        <div>
          <label class="label">Desktop Website Banner Image (Optional)</label>
          <div class="mb-2 rounded-md border border-[#D8C18A] bg-[#FDFBF7] px-3 py-2 text-sm text-stone-700"><strong>Recommended design size: 2400 × 1350 px · Aspect ratio: 16:9</strong><p class="mt-0.5 text-xs text-stone-500">Upload a 16:9 JPG, PNG or WebP (maximum 10 MB). Minimum 1200 × 675 px. The original artwork is preserved and displayed proportionally—no crop, stretch or blank margins.</p></div>
          <input ref="desktopInput" type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="onFileChange($event)" />
          <div class="relative overflow-hidden rounded-lg border-2 border-dashed border-stone-300 bg-stone-50 transition-colors hover:border-stone-400">
            <div v-if="form.desktop_preview" class="relative w-full overflow-hidden bg-[#FDFBF7]">
              <p class="border-b border-stone-200 bg-white px-3 py-2 text-xs font-semibold text-stone-600">Live website banner preview</p>
              <div class="relative">
                <img :src="form.desktop_preview" alt="Live website banner preview" class="block h-auto w-full object-contain" @load="onPreviewLoad" />
                <div class="absolute inset-0 bg-gradient-to-t from-black/35 via-transparent to-transparent">
                  <div class="absolute flex max-w-[75%] flex-col" :style="{ left: form.overlay_x + '%', top: form.overlay_y + '%', transform: 'translateY(0)' }">
                    <p v-if="form.subtitle" class="mb-1 sm:mb-2" :style="{ fontFamily: form.subtitle_font_family, fontSize: form.subtitle_font_size + 'px', fontWeight: form.subtitle_font_weight, color: form.subtitle_color }">{{ form.subtitle }}</p>
                    <h2 v-if="form.title" class="max-w-xl leading-tight" :style="{ fontFamily: form.title_font_family, fontSize: 'clamp(16px, 3vw, ' + form.title_font_size + 'px)', fontWeight: form.title_font_weight, color: form.title_color }">{{ form.title }}</h2>
                    <span v-if="form.destination_type && form.destination_value" class="mt-3 inline-flex w-fit items-center gap-2 rounded-md px-4 py-2 sm:mt-4 sm:px-5 sm:py-2.5" :style="{ fontFamily: form.cta_font_family, fontSize: form.cta_font_size + 'px', fontWeight: form.cta_font_weight, color: form.cta_text_color, backgroundColor: form.cta_bg_color }">{{ form.cta_label.trim() || 'Shop now' }} <ArrowRight :size="15" /></span>
                  </div>
                </div>
                <button type="button" class="absolute right-2 top-2 rounded-md bg-white/90 px-2.5 py-1 text-xs font-medium text-ink shadow hover:bg-white" :disabled="uploading.desktop" @click="desktopInput?.click()">Change image</button>
              </div>
              <p v-if="previewDimensions" class="border-t border-stone-200 bg-white px-3 py-2 text-center text-xs font-medium text-stone-600">Original image: {{ previewDimensions.width }} × {{ previewDimensions.height }} px · {{ previewRatio }} · displayed without crop or stretch</p>
            </div>
            <button v-else type="button" class="flex min-h-40 w-full flex-col items-center justify-center gap-2 px-3 text-stone-400" :disabled="uploading.desktop" @click="desktopInput?.click()">
              <UploadCloud :size="26" />
              <span class="text-sm font-medium text-stone-600">{{ uploading.desktop ? 'Uploading…' : 'Upload website banner image' }}</span>
              <span class="text-center text-xs font-semibold text-stone-500">2400 × 1350 px · 16:9 ratio · JPG / PNG / WebP · max {{ MAX_FILE_MB }} MB</span>
            </button>
          </div>
        </div>

        <!-- Mobile website image: responsive browser layout, not app artwork. -->
        <div>
          <label class="label">Mobile Website Banner Image (Optional)</label>
          <div class="mb-2 rounded-md border border-[#D8C18A] bg-[#FDFBF7] px-3 py-2 text-sm text-stone-700">
            <strong>Recommended design size: 1080 × 1350 px · Portrait 4:5</strong>
            <p class="mt-0.5 text-xs text-stone-500">Shown on narrow mobile website screens only. JPG, PNG or WebP · maximum 10 MB · minimum 600 × 750 px. If omitted, the desktop website image is used.</p>
          </div>
          <input ref="mobileInput" type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="onFileChange($event, 'mobile')" />
          <div class="max-w-sm overflow-hidden rounded-lg border-2 border-dashed border-stone-300 bg-stone-50">
            <div v-if="form.mobile_preview" class="bg-[#FDFBF7]">
              <p class="border-b border-stone-200 bg-white px-3 py-2 text-xs font-semibold text-stone-600">Mobile website preview</p>
              <img :src="form.mobile_preview" alt="Mobile website banner preview" class="block max-h-[420px] w-full object-contain" />
              <button type="button" class="m-2 rounded-md border border-stone-200 bg-white px-3 py-1.5 text-xs font-medium text-ink" :disabled="uploading.mobile" @click="mobileInput?.click()">Change mobile image</button>
            </div>
            <button v-else type="button" class="flex min-h-40 w-full flex-col items-center justify-center gap-2 px-3 text-stone-400" :disabled="uploading.mobile" @click="mobileInput?.click()">
              <UploadCloud :size="24" />
              <span class="text-sm font-medium text-stone-600">{{ uploading.mobile ? 'Uploading…' : 'Upload mobile website image' }}</span>
              <span class="text-center text-xs text-stone-500">Portrait 4:5 · 1080 × 1350 px recommended</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Banner text -->
      <div>
        <label class="label">Banner Text</label>
        <input v-model="form.title" class="input" placeholder="e.g. Big Fashion Sale" required />
      </div>

      <div>
        <label class="label">Banner Subheading (Optional)</label>
        <input v-model="form.subtitle" class="input" placeholder="e.g. Discover the new collection" />
      </div>

      <!-- Button text -->
      <div>
        <label class="label">Shop Now Button Text</label>
        <input v-model="form.cta_label" class="input" placeholder="Shop now" />
        <p class="field-hint">Shown only when Add URL / Link is configured.</p>
      </div>

      <!-- Click destination (saved in existing banner destination + targets fields) -->
      <div class="grid gap-3 sm:grid-cols-2">
        <div>
          <label class="label">Add URL / Link</label>
          <select v-model="form.destination_type" class="input">
            <option value="">No Link — slide only</option>
            <option value="product">Product URL</option>
            <option value="category">Category URL</option>
            <option value="collection">Collection URL</option>
            <option value="seller">Seller Store URL</option>
            <option value="gender">Department URL</option>
            <option value="search">Search Results URL</option>
            <option value="filter">Custom URL / Link</option>
          </select>
        </div>
        <div>
          <label class="label">{{ form.destination_type === 'filter' ? 'Website URL / Path' : form.destination_type === 'gender' ? 'Department Code' : form.destination_type === 'search' ? 'Search Keywords' : form.destination_type === 'product' ? 'Product Slug' : form.destination_type === 'category' ? 'Category Slug' : form.destination_type === 'collection' ? 'Collection Slug' : 'Seller Slug' }}</label>
          <input v-if="form.destination_type" v-model="form.destination_value" class="input" :placeholder="form.destination_type === 'filter' ? 'https://… or /category/…' : form.destination_type === 'product' ? 'product-slug' : form.destination_type === 'gender' ? 'men / women / boys / girls' : form.destination_type === 'search' ? 'summer shirts' : 'enter destination slug'" />
          <p class="field-hint">{{ form.destination_type ? 'When a link is added, the full slide and Shop Now open the same destination.' : 'No link selected. The banner will only slide; no Shop Now button or navigation will be shown.' }}</p>
        </div>
      </div>

      <details class="rounded-lg border border-stone-200 bg-white px-3 py-3">
        <summary class="cursor-pointer select-none text-sm font-semibold text-stone-700">Advanced Typography & Colours</summary>
        <p class="mt-1 text-xs text-stone-500">Customize headline, subheading and Shop Now typography like the Category Card editor. Changes are saved with this banner.</p>
        <div class="mt-3 grid gap-3 sm:grid-cols-3">
          <div class="space-y-2 rounded-md border border-stone-100 p-2">
            <p class="text-xs font-semibold">Headline</p>
            <label class="label">Font size (px)</label><input v-model.number="form.title_font_size" type="number" min="16" max="72" class="input h-9" />
            <label class="label">Font family</label><select v-model="form.title_font_family" class="input h-9"><option>Outfit</option><option>Georgia</option><option>Cormorant Garamond</option></select>
            <label class="label">Font weight</label><select v-model="form.title_font_weight" class="input h-9"><option value="400">Regular</option><option value="500">Medium</option><option value="600">Semibold</option><option value="700">Bold</option></select>
            <label class="label">Text colour</label><input v-model="form.title_color" type="color" class="input h-9 p-1" />
          </div>
          <div class="space-y-2 rounded-md border border-stone-100 p-2">
            <p class="text-xs font-semibold">Subheading</p>
            <label class="label">Font size (px)</label><input v-model.number="form.subtitle_font_size" type="number" min="10" max="40" class="input h-9" />
            <label class="label">Font family</label><select v-model="form.subtitle_font_family" class="input h-9"><option>Outfit</option><option>Georgia</option><option>Cormorant Garamond</option></select>
            <label class="label">Font weight</label><select v-model="form.subtitle_font_weight" class="input h-9"><option value="400">Regular</option><option value="500">Medium</option><option value="600">Semibold</option><option value="700">Bold</option></select>
            <label class="label">Text colour</label><input v-model="form.subtitle_color" type="color" class="input h-9 p-1" />
          </div>
          <div class="space-y-2 rounded-md border border-stone-100 p-2">
            <p class="text-xs font-semibold">Shop Now Button</p>
            <label class="label">Font size (px)</label><input v-model.number="form.cta_font_size" type="number" min="10" max="28" class="input h-9" />
            <label class="label">Font family</label><select v-model="form.cta_font_family" class="input h-9"><option>Outfit</option><option>Georgia</option><option>Cormorant Garamond</option></select>
            <label class="label">Font weight</label><select v-model="form.cta_font_weight" class="input h-9"><option value="400">Regular</option><option value="500">Medium</option><option value="600">Semibold</option><option value="700">Bold</option></select>
            <label class="label">Label colour</label><input v-model="form.cta_text_color" type="color" class="input h-9 p-1" />
            <label class="label">Button background</label><input v-model="form.cta_bg_color" type="color" class="input h-9 p-1" />
          </div>
        </div>
      </details>

      <div class="rounded-lg border border-stone-200 bg-[#FDFBF7] p-3">
        <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
          <div><p class="text-sm font-semibold text-stone-800">Text Position Joystick</p><p class="text-xs text-stone-500">Move the headline, subheading and button together to a clear area of the image.</p></div>
          <span class="text-xs tabular-nums text-stone-500">X: {{ form.overlay_x }}% · Y: {{ form.overlay_y }}%</span>
        </div>
        <div class="grid w-fit grid-cols-3 gap-1" aria-label="Text position controls">
          <span></span>
          <button type="button" class="btn-ghost h-9 w-10 justify-center" aria-label="Move text up" @click="nudgeTextPosition('y', -3)">↑</button>
          <span></span>
          <button type="button" class="btn-ghost h-9 w-10 justify-center" aria-label="Move text left" @click="nudgeTextPosition('x', -3)">←</button>
          <button type="button" class="btn-ghost h-9 w-10 justify-center text-xs" aria-label="Reset text position" @click="form.overlay_x = 8; form.overlay_y = 65">↺</button>
          <button type="button" class="btn-ghost h-9 w-10 justify-center" aria-label="Move text right" @click="nudgeTextPosition('x', 3)">→</button>
          <span></span>
          <button type="button" class="btn-ghost h-9 w-10 justify-center" aria-label="Move text down" @click="nudgeTextPosition('y', 3)">↓</button>
          <span></span>
        </div>
        <p class="mt-2 text-[11px] text-stone-500">Each press moves the text by 3% of the banner. Position updates instantly in the live preview.</p>
      </div>

      <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

      <div class="flex gap-3">
        <button class="btn-ghost" @click="closeForm">Cancel</button>
        <button class="btn-primary"  :disabled="saving || uploading.desktop || uploading.mobile || !form.title" @click="save">
          {{ saving ? 'Saving…' : editingId ? 'Save Changes' : 'Create Banner' }}
        </button>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <div v-for="i in 3" :key="i" class="skeleton h-48 w-full rounded-xl" />
    </div>

    <!-- Empty -->
    <div v-else-if="!banners.length" class="flex flex-col items-center justify-center rounded-xl border border-stone-200 bg-stone-50 py-12">
      <Image :size="40" class="text-stone-300 mb-3" />
      <p class="text-sm font-medium text-stone-700">No banners yet</p>
      <p class="mt-1 text-xs text-stone-500">Create a hero banner to feature on the storefront.</p>
    </div>

    <!-- Grid -->
    <div v-else class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <div v-for="b in banners" :key="b.id" class="card overflow-hidden">
        <div class="w-full overflow-hidden bg-[#FDFBF7]">
          <img v-if="(b.image_key || b.mobile_image_key) && !brokenImageIds.has(b.id)" :src="resolveMediaUrl(MEDIA_BASE, b.image_key || b.mobile_image_key)" :alt="b.title" class="block h-auto w-full object-contain" loading="lazy" @error="brokenImageIds.add(b.id)" />
          <div v-else class="flex min-h-40 w-full items-center justify-center gap-2 text-xs text-stone-400"><Image :size="18" /> Image unavailable</div>
        </div>
        <div class="p-4">
          <div class="flex items-center justify-between gap-2">
            <p class="min-w-0 flex-1 truncate font-medium text-sm">{{ b.title }}</p>
            <button
              class="flex shrink-0 items-center gap-1 rounded-md border border-stone-200 px-2 py-1 text-xs text-stone-600 hover:border-stone-400 hover:text-ink"
              @click="openEdit(b)"
            ><Pencil :size="13" /> Edit</button>
          </div>
          <p v-if="(b.targets || {}).cta_label" class="mt-1 text-xs text-stone-500">Button: {{ (b.targets || {}).cta_label }}</p>
        </div>
      </div>
    </div>
  </div>
</template>
