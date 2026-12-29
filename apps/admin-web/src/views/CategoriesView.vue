<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { FolderTree, ChevronRight, Plus, RefreshCw, UploadCloud, X, Pencil, Check, XCircle } from 'lucide-vue-next'
import type { Category, Gender, Brand } from '@zolido/types'
import { api, admin, MEDIA_BASE } from '@/api'
import { publicApi } from '@zolido/api-client'
import { extractApiError, resolveMediaUrl } from '@zolido/shared'

const pub = publicApi(api)
const tree = ref<Category[]>([])
const genders = ref<Gender[]>([])
const brands = ref<Brand[]>([])
type HeaderItem = { id: string; label: string; type: string; target: string; visible: boolean; sort_order: number }
const headerItems = ref<HeaderItem[]>([])
const headerSaving = ref(false)
const headerSuccess = ref('')
const headerError = ref('')
const loading = ref(true)
const loadError = ref('')
const tab = ref<'categories'|'genders'|'brands'>('categories')
const showDepartmentForm = ref(false)
const departmentName = ref('')
const departmentSaving = ref(false)
const departmentError = ref('')

const showForm = ref(false)
const saving = ref(false)
const uploadingCategoryId = ref('')
const imageError = ref('')
const imageSuccess = ref('')
const cardSavingId = ref('')
const cardSavedIds = ref<string[]>(JSON.parse(localStorage.getItem('zolido_category_cards_saved') || '[]'))
function markCardDirty(id: string) {
  cardSavedIds.value = cardSavedIds.value.filter(savedId => savedId !== id)
  localStorage.setItem('zolido_category_cards_saved', JSON.stringify(cardSavedIds.value))
}
const renamingCategoryId = ref('')
const categoryNameDraft = ref('')
const renameSaving = ref(false)
type CardDraft = {
  offer_text: string; cta_text: string; destination_url: string; show_on_home: boolean
  heading_font_size: number; offer_font_size: number; button_font_size: number
  heading_font_family: string; offer_font_family: string; button_font_family: string
  heading_color: string; offer_color: string; button_text_color: string; button_bg_color: string
  card_bg_color: string; card_border_color: string
  text_size: 'small' | 'medium' | 'large'; colour_theme: 'premium' | 'dark' | 'light'
}
const cardDrafts = ref<Record<string, CardDraft>>({})
const error = ref('')
const form = ref({ name: '', parent_id: '', gender_id: '' })
const genderNames = computed(() => new Map(genders.value.map(g => [g.id, g.name])))
const categoryCount = computed(() => {
  const count = (items: Category[]): number =>
    items.reduce((total, item) => total + 1 + count(item.children ?? []), 0)
  return count(tree.value)
})
const nestedProductTypeCount = computed(() => Math.max(0, categoryCount.value - tree.value.length))
const genderLabel = (id: string | null | undefined) =>
  id ? genderNames.value.get(id) ?? 'Unknown department' : 'All departments'
const selectedParent = computed(() => tree.value.find(c => c.id === form.value.parent_id) ?? null)
const categoryGroups = computed(() => [
  ...genders.value.map(g => ({
    id: g.id,
    name: g.name,
    categories: tree.value.filter(c => c.gender_id === g.id),
  })),
])
function openCategoryForm(genderId: string, parentId = '') {
  form.value = { name: '', parent_id: parentId, gender_id: genderId }
  error.value = ''
  showForm.value = true
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [categories, genderItems, brandItems, nav] = await Promise.all([
      admin.categories() as Promise<Category[]>,
      pub.genders(),
      pub.brands(),
      admin.headerNavigation(),
    ])
    tree.value = categories
    genders.value = genderItems
    brands.value = brandItems
    const saved = nav.items || []
    const byTarget = new Map(saved.filter(x => x.type === 'department').map(x => [x.target, x]))
    const deptItems: HeaderItem[] = genderItems.map((d, i) => byTarget.get(d.code) || ({ id: 'department:' + d.code, label: d.name, type: 'department', target: d.code, visible: d.is_active !== false, sort_order: i + 1 }))
    const fixed = saved.filter(x => x.type !== 'department')
    headerItems.value = [...fixed.filter(x => x.type === 'home'), ...deptItems, ...fixed.filter(x => x.type !== 'home')].sort((a, b) => a.sort_order - b.sort_order)
  } catch (e) {
    loadError.value = extractApiError(e)
  } finally {
    loading.value = false
  }
}

function moveHeaderItem(index: number, direction: number) {
  const next = index + direction
  if (next < 0 || next >= headerItems.value.length) return
  const copy = [...headerItems.value]
  ;[copy[index], copy[next]] = [copy[next], copy[index]]
  headerItems.value = copy
}

async function saveHeaderItems() {
  headerSaving.value = true
  headerError.value = ''
  headerSuccess.value = ''
  try {
    await admin.updateHeaderNavigation(headerItems.value.map((item, index) => ({ ...item, sort_order: index })))
    headerSuccess.value = 'Website header navigation saved successfully.'
  } catch (e) {
    headerError.value = extractApiError(e)
  } finally {
    headerSaving.value = false
  }
}

async function createDepartment() {
  const name = departmentName.value.trim()
  if (!name) return
  departmentSaving.value = true
  departmentError.value = ''
  try {
    await admin.createDepartment({ name })
    departmentName.value = ''
    showDepartmentForm.value = false
    await load()
  } catch (e) {
    departmentError.value = extractApiError(e)
  } finally {
    departmentSaving.value = false
  }
}

async function uploadMainCategoryImage(category: Category, event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  imageError.value = ''
  imageSuccess.value = ''
  if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type)) {
    imageError.value = 'Choose a JPG, PNG or WebP image.'
    input.value = ''
    return
  }
  uploadingCategoryId.value = category.id
  try {
    const uploaded = await admin.uploadImage(file)
    await admin.updateCategory(category.id, { image_key: uploaded.key })
    await load()
    imageSuccess.value = `Image saved successfully for ${category.name}.`
  } catch (e) {
    imageError.value = 'Image upload could not be saved for ' + category.name + ': ' + extractApiError(e) + '.'
  } finally {
    uploadingCategoryId.value = ''
    input.value = ''
  }
}

function startCategoryRename(category: Category) {
  renamingCategoryId.value = category.id
  categoryNameDraft.value = category.name
  error.value = ''
}

function cancelCategoryRename() {
  renamingCategoryId.value = ''
  categoryNameDraft.value = ''
}

async function saveCategoryRename(category: Category) {
  const name = categoryNameDraft.value.trim()
  if (!name || name === category.name) { cancelCategoryRename(); return }
  renameSaving.value = true
  error.value = ''
  imageSuccess.value = ''
  try {
    await admin.updateCategory(category.id, { name })
    cancelCategoryRename()
    await load()
    imageSuccess.value = `Category renamed to ${name}.`
  } catch (e) {
    error.value = `Category name could not be updated: ${extractApiError(e)}`
  } finally {
    renameSaving.value = false
  }
}

function cardDraft(category: Category) {
  if (!cardDrafts.value[category.id]) cardDrafts.value[category.id] = {
    offer_text: category.offer_text || '',
    cta_text: category.cta_text || 'SHOP NOW',
    destination_url: category.destination_url || '',
    show_on_home: category.show_on_home !== false,
    heading_font_size: category.heading_font_size || 14,
    offer_font_size: category.offer_font_size || 20,
    button_font_size: category.button_font_size || 12,
    heading_font_family: category.heading_font_family || 'Outfit',
    offer_font_family: category.offer_font_family || 'Cormorant Garamond',
    button_font_family: category.button_font_family || 'Outfit',
    heading_color: category.heading_color || '#241D1B',
    offer_color: category.offer_color || '#641E2B',
    button_text_color: category.button_text_color || '#FFFDF8',
    button_bg_color: category.button_bg_color || '#641E2B',
    card_bg_color: category.card_bg_color || '#FFFDF8',
    card_border_color: category.card_border_color || '#C6A15B',
    text_size: category.offer_font_size > 23 ? 'large' : category.offer_font_size < 17 ? 'small' : 'medium',
    colour_theme: category.card_bg_color === '#241D1B' ? 'dark' : category.card_bg_color === '#FFFFFF' ? 'light' : 'premium',
  }
  return cardDrafts.value[category.id]
}
function applyCardPreset(category: Category) {
  const draft = cardDraft(category)
  const sizes = { small: [12, 16, 10], medium: [14, 20, 12], large: [16, 24, 14] } as const
  const [heading, offer, button] = sizes[draft.text_size]
  draft.heading_font_size = heading
  draft.offer_font_size = offer
  draft.button_font_size = button
  draft.heading_font_family = 'Outfit'
  draft.offer_font_family = 'Outfit'
  draft.button_font_family = 'Outfit'
  const themes = {
    premium: { heading: '#241D1B', offer: '#641E2B', buttonText: '#FFFDF8', button: '#641E2B', bg: '#FFFDF8', border: '#C6A15B' },
    dark: { heading: '#FFFDF8', offer: '#E4C47C', buttonText: '#241D1B', button: '#E4C47C', bg: '#241D1B', border: '#C6A15B' },
    light: { heading: '#241D1B', offer: '#641E2B', buttonText: '#FFFDF8', button: '#241D1B', bg: '#FFFFFF', border: '#D6D3D1' },
  } as const
  const theme = themes[draft.colour_theme]
  draft.heading_color = theme.heading
  draft.offer_color = theme.offer
  draft.button_text_color = theme.buttonText
  draft.button_bg_color = theme.button
  draft.card_bg_color = theme.bg
  draft.card_border_color = theme.border
}
async function saveCategoryCard(category: Category) {
  const draft = cardDraft(category)
  cardSavingId.value = category.id
  imageError.value = ''
  imageSuccess.value = ''
  try {
    await admin.updateCategoryCard(category.id, draft)
    // Keep the current category list mounted after saving. Calling load() here
    // replaces the whole list with loading skeletons and resets the page scroll.
    Object.assign(category, draft)
    delete cardDrafts.value[category.id]
    if (!cardSavedIds.value.includes(category.id)) cardSavedIds.value.push(category.id)
    localStorage.setItem('zolido_category_cards_saved', JSON.stringify(cardSavedIds.value))
    imageSuccess.value = `Homepage card settings saved for ${category.name}.`
  } catch (e) {
    imageError.value = `Card settings could not be saved for ${category.name}: ${extractApiError(e)}`
  } finally { cardSavingId.value = '' }
}

async function removeMainCategoryImage(category: Category) {
  imageError.value = ''
  imageSuccess.value = ''
  uploadingCategoryId.value = category.id
  try {
    await admin.updateCategory(category.id, { image_key: null })
    await load()
    imageSuccess.value = `Image removed successfully from ${category.name}.`
  } catch (e) {
    imageError.value = 'Image could not be removed from ' + category.name + ': ' + extractApiError(e) + '.'
  } finally {
    uploadingCategoryId.value = ''
  }
}

async function toggleCategoryVisibility(category: Category) {
  const next = !category.is_active
  const confirmed = window.confirm(`Change visibility for ${category.name} to ${next ? 'VISIBLE' : 'HIDDEN'}?\n\nChoose OK for Yes or Cancel for No.`)
  if (!confirmed) return
  if (category.id.startsWith('local-category-')) {
    category.is_active = next
    return
  }
  saving.value = true; error.value = ''
  try { await admin.setCategoryVisibility(category.id, next); await load() }
  catch (e) { error.value = extractApiError(e) }
  finally { saving.value = false }
}

async function createCategory() {
  error.value = ''
  saving.value = true
  try {
    await admin.createCategory({
      name: form.value.name.trim(),
      parent_id: form.value.parent_id || null,
      gender_id: selectedParent.value?.gender_id ?? (form.value.gender_id || null),
      level: selectedParent.value ? selectedParent.value.level + 1 : 0,
    })
    form.value = { name: '', parent_id: '', gender_id: '' }
    showForm.value = false
    await load()
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div class="page-header">
      <h1 class="page-title">Catalog Taxonomy</h1>
      <div class="flex items-center gap-2">
        <button class="btn-ghost" :disabled="loading" @click="load" aria-label="Refresh catalog taxonomy">
          <RefreshCw :size="15" :class="loading ? 'animate-spin' : ''" />
        </button>
      </div>
    </div>

    <div class="mb-5 flex gap-2">
      <button v-for="t in (['categories','genders','brands'] as const)" :key="t"
        :class="['rounded-full border px-3.5 py-1.5 text-sm capitalize transition-colors', tab === t ? 'border-ink bg-ink text-white' : 'border-stone-300 text-stone-600 hover:border-stone-400']"
        @click="tab = t"
      >{{ t === 'genders' ? 'Header Bar' : t }}</button>
    </div>


    <div v-if="loadError" class="mb-4 flex items-center justify-between rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
      <span>Could not load catalog taxonomy: {{ loadError }}</span>
      <button class="font-medium underline" @click="load">Retry</button>
    </div>

    <div v-if="loading" class="space-y-2">
      <div v-for="i in 5" :key="i" class="skeleton h-14 w-full rounded-lg" />
    </div>

    <div v-else-if="tab === 'categories'">
      <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2 text-xs text-stone-500">
          <span>{{ tree.length }} main categories</span>
          <span>·</span>
          <span>{{ nestedProductTypeCount }} nested product-type entries</span>
        </div>
      </div>
      <p class="mb-3 text-xs text-stone-500">Only main categories receive homepage cards. Nested entries such as Jeans, Shirts and Shorts stay inside their parent category for menu/listing navigation.</p>
      <div v-if="!tree.length && !loadError" class="flex flex-col items-center rounded-xl border border-stone-200 bg-stone-50 py-12">
        <FolderTree :size="40" class="text-stone-300 mb-3" />
        <p class="text-sm font-medium text-stone-700">No categories yet</p>
      </div>
      <div v-else class="space-y-5">
        <p v-if="imageError" role="alert" class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{{ imageError }}</p>
        <p v-if="imageSuccess" role="status" class="rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm font-medium text-emerald-800">{{ imageSuccess }}</p>
        <section v-for="group in categoryGroups" :key="group.id" class="space-y-4 rounded-2xl border border-stone-300 bg-[#fbf8f1] p-4 shadow-sm sm:p-5">
          <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-stone-900 bg-stone-900 px-4 py-4 shadow-sm">
            <div class="flex items-center gap-3">
              <div class="flex h-11 w-11 items-center justify-center rounded-lg border border-amber-300/50 bg-stone-800 text-base font-bold text-amber-200">
                {{ group.name.slice(0, 1).toUpperCase() }}
              </div>
              <div>
                <h2 class="text-xl font-bold tracking-wide text-white">{{ group.name }}</h2>
                <p class="mt-0.5 text-xs text-stone-300">{{ group.categories.length }} main categories</p>
              </div>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button class="btn-primary" @click="openCategoryForm(group.id)">
                <Plus :size="15" /> Add Category
              </button>
            </div>
          </div>

          <div>
          <div v-if="showForm && form.gender_id === group.id && !form.parent_id" class="card border-ink/15 p-5 space-y-4">
            <h3 class="text-base font-semibold">New {{ group.name }} Category</h3>
            <div class="grid gap-4 sm:grid-cols-2">
              <div>
                <label class="label">Category name</label>
                <input v-model="form.name" class="input" placeholder="e.g. Shirts, Hoodies, Footwear" required />
              </div>
              <div>
                <label class="label">Parent category</label>
                <select v-model="form.parent_id" class="select">
                  <option value="">— Main category —</option>
                  <option v-for="c in group.categories" :key="c.id" :value="c.id">{{ c.name }}</option>
                </select>
              </div>
            </div>
            <p v-if="error" class="text-sm text-red-600">{{ error }}</p>
            <div class="flex gap-3">
              <button class="btn-ghost" @click="showForm = false">Cancel</button>
              <button class="btn-primary" :disabled="saving || !form.name.trim()" @click="createCategory">
                {{ saving ? 'Creating…' : 'Create Category' }}
              </button>
            </div>
          </div>

          <div v-if="!group.categories.length" class="rounded-lg border border-dashed border-stone-300 px-4 py-6 text-center text-sm text-stone-500">
            No categories yet for {{ group.name }}.
          </div>
          <div class="space-y-3">
          <div v-for="c in group.categories" :key="c.id" class="overflow-hidden rounded-xl border border-stone-300 bg-white shadow-sm">
            <div class="flex flex-col gap-3 border-b border-amber-200 bg-[#f3ead7] px-4 py-3 sm:flex-row sm:items-center">
              <div class="flex min-w-0 flex-1 items-center gap-2">
                <FolderTree :size="17" class="shrink-0 text-stone-500" />
                <template v-if="renamingCategoryId === c.id">
                  <input v-model="categoryNameDraft" class="input h-8 max-w-56" maxlength="80" aria-label="Edit category name" @keyup.enter="saveCategoryRename(c)" @keyup.esc="cancelCategoryRename" />
                  <button type="button" class="btn-primary h-8 px-2 text-xs" :disabled="renameSaving || !categoryNameDraft.trim()" @click="saveCategoryRename(c)"><Check :size="13" /> Save</button>
                  <button type="button" class="btn-ghost h-8 px-2 text-xs" :disabled="renameSaving" @click="cancelCategoryRename"><XCircle :size="13" /> Cancel</button>
                </template>
                <template v-else>
                  <p class="text-base font-bold text-stone-900">{{ c.name }}</p>
                  <button type="button" class="btn-ghost h-7 px-2 text-xs" :aria-label="'Edit ' + c.name" title="Edit category name" @click="startCategoryRename(c)"><Pencil :size="13" /> Edit name</button>
                </template>
                <span v-if="!c.is_active" class="badge-gray">Inactive</span>
                <span class="hidden text-xs text-stone-400 lg:inline">{{ c.slug }}</span>
              </div>
              <div class="flex shrink-0 flex-wrap items-center gap-2">
                <button class="btn-ghost text-xs" @click="openCategoryForm(group.id, c.id)">
                  <Plus :size="13" /> Add Product Type
                </button>
                <span class="w-14 text-right text-xs font-medium" :class="c.is_active ? 'text-emerald-700' : 'text-stone-500'">{{ c.is_active ? 'Visible' : 'Hidden' }}</span>
                <button type="button" role="switch" :aria-checked="c.is_active" :disabled="saving"
                  :aria-label="(c.is_active ? 'Hide ' : 'Show ') + c.name"
                  :class="['relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors', c.is_active ? 'bg-emerald-600' : 'bg-stone-300']"
                  @click="toggleCategoryVisibility(c)">
                  <span :class="['inline-block h-3.5 w-3.5 transform rounded-full bg-white transition-transform', c.is_active ? 'translate-x-4' : 'translate-x-1']" />
                </button>
              </div>
            </div>
            <div v-if="!c.parent_id" class="border-b border-stone-100 bg-[#fffdf8] px-4 py-3">
              <div class="grid grid-cols-1 items-start gap-3 lg:grid-cols-[132px_minmax(0,1fr)]">
              <div class="flex w-32 min-w-0 flex-col items-start gap-1.5">
                <div class="w-full shrink-0 overflow-hidden rounded-md border-2 text-center shadow-sm" :style="{ backgroundColor: cardDraft(c).card_bg_color, borderColor: cardDraft(c).card_border_color }">
                  <div class="aspect-square overflow-hidden bg-stone-100">
                    <img v-if="c.image_key" :src="resolveMediaUrl(MEDIA_BASE, c.image_key)" :alt="c.name" class="h-full w-full object-cover" loading="lazy" />
                    <div v-else class="flex h-full items-center justify-center text-xs text-stone-400"><FolderTree :size="22" /></div>
                  </div>
                  <div class="space-y-0.5 px-1.5 py-1.5">
                    <p class="truncate" :style="{ fontFamily: cardDraft(c).heading_font_family, fontSize: cardDraft(c).heading_font_size + 'px', color: cardDraft(c).heading_color, fontWeight: 600 }">{{ c.name }}</p>
                    <p v-if="cardDraft(c).offer_text" class="truncate" :style="{ fontFamily: cardDraft(c).offer_font_family, fontSize: cardDraft(c).offer_font_size + 'px', color: cardDraft(c).offer_color, fontWeight: 700, lineHeight: 1.05 }">{{ cardDraft(c).offer_text }}</p>
                    <span class="inline-block rounded-sm px-1.5 py-0.5" :style="{ fontFamily: cardDraft(c).button_font_family, fontSize: cardDraft(c).button_font_size + 'px', color: cardDraft(c).button_text_color, backgroundColor: cardDraft(c).button_bg_color, fontWeight: 600 }">{{ cardDraft(c).cta_text || 'SHOP NOW' }}</span>
                  </div>
                </div>
                <label class="relative inline-flex h-8 w-full cursor-pointer items-center justify-center gap-1 rounded-md border border-stone-300 bg-white px-1.5 text-[11px] font-semibold text-stone-700 hover:border-stone-500" :class="uploadingCategoryId === c.id ? 'pointer-events-none opacity-60' : ''">
                  <UploadCloud :size="14" />
                  {{ uploadingCategoryId === c.id ? 'Uploading…' : (c.image_key ? 'Change image' : 'Upload image') }}
                  <span class="text-[10px] font-normal text-stone-500">1:1 · 1000 × 1000 px</span>
                  <input type="file" accept="image/jpeg,image/png,image/webp" class="absolute inset-0 h-full w-full cursor-pointer opacity-0" :disabled="!!uploadingCategoryId" :aria-label="(c.image_key ? 'Change' : 'Upload') + ' main category image for ' + c.name" @change="uploadMainCategoryImage(c, $event)" />
                </label>

              </div>
              <div class="min-w-0">
                <div class="grid grid-cols-1 items-end gap-x-2 gap-y-2 sm:grid-cols-12">
                  <div class="sm:col-span-4"><label class="label">Offer Text</label><input v-model="cardDraft(c).offer_text" @input="markCardDirty(c.id)" class="input h-9" maxlength="32" placeholder="e.g. 50–80% OFF" /></div>
                  <div class="sm:col-span-3"><label class="label">Button Text</label><input v-model="cardDraft(c).cta_text" @input="markCardDirty(c.id)" class="input h-9" maxlength="16" placeholder="SHOP NOW" /></div>
                  <div class="sm:col-span-5"><label class="label">Link / URL</label><input v-model="cardDraft(c).destination_url" @input="markCardDirty(c.id)" class="input h-9" placeholder="Paste URL" /></div>
                  <div class="sm:col-span-4"><label class="label">Text Size</label><select v-model="cardDraft(c).text_size" class="input h-9" @change="markCardDirty(c.id); applyCardPreset(c)"><option value="small">Small</option><option value="medium">Medium</option><option value="large">Large</option></select></div>
                  <div class="sm:col-span-5"><label class="label">Colour Theme</label><select v-model="cardDraft(c).colour_theme" class="input h-9" @change="markCardDirty(c.id); applyCardPreset(c)"><option value="premium">ZOLIDO Premium — Ivory, Maroon & Gold</option><option value="dark">Royal Dark — Black & Gold</option><option value="light">Clean Light — White & Maroon</option></select></div>
                  <div class="flex flex-col items-end justify-end gap-1 sm:col-span-3">
                    <button v-if="c.image_key" type="button" class="inline-flex h-8 w-36 items-center justify-center gap-1 rounded-full border border-red-200 bg-white px-3 text-xs font-semibold text-red-600 hover:border-red-300 hover:bg-red-50" :disabled="!!uploadingCategoryId" @click="removeMainCategoryImage(c)"><X :size="13" /> Remove</button>
                    <button :class="['inline-flex h-8 w-36 items-center justify-center gap-1 whitespace-nowrap rounded-full px-3 text-xs font-semibold transition-colors', cardSavedIds.includes(c.id) ? 'border border-emerald-700 bg-emerald-600 text-white hover:bg-emerald-700' : 'btn-primary']" type="button" :disabled="cardSavingId === c.id" @click="saveCategoryCard(c)">{{ cardSavingId === c.id ? 'Saving…' : cardSavedIds.includes(c.id) ? '✓ Saved' : 'Save Photo Card' }}</button>
                  </div>
                </div>
                <details class="mt-2 rounded-md border border-stone-200 bg-white px-3 py-2">
                  <summary class="cursor-pointer select-none text-xs font-semibold text-stone-600">Advanced typography & colours</summary>
                  <p class="mt-1 text-[11px] leading-4 text-stone-500">These settings control the text and colours inside the small category photo card. Sizes are in pixels (px).</p>
                  <div class="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-3">
                    <div><label class="label">Category name size (px)</label><input v-model.number="cardDraft(c).heading_font_size" @input="markCardDirty(c.id)" type="number" min="10" max="28" class="input h-9" /></div>
                    <div><label class="label">Offer text size (px)</label><input v-model.number="cardDraft(c).offer_font_size" @input="markCardDirty(c.id)" type="number" min="12" max="36" class="input h-9" /></div>
                    <div><label class="label">Button text size (px)</label><input v-model.number="cardDraft(c).button_font_size" @input="markCardDirty(c.id)" type="number" min="10" max="24" class="input h-9" /></div>
                    <div><label class="label">Category name font</label><select v-model="cardDraft(c).heading_font_family" class="input h-9"><option>Outfit</option><option>Georgia</option><option>Cormorant Garamond</option></select></div>
                    <div><label class="label">Offer font</label><select v-model="cardDraft(c).offer_font_family" class="input h-9"><option>Outfit</option><option>Georgia</option><option>Cormorant Garamond</option></select></div>
                    <div><label class="label">Button font</label><select v-model="cardDraft(c).button_font_family" class="input h-9"><option>Outfit</option><option>Georgia</option><option>Cormorant Garamond</option></select></div>
                    <div><label class="label">Category name colour</label><input v-model="cardDraft(c).heading_color" @input="markCardDirty(c.id)" type="color" class="input h-9 p-1" /></div>
                    <div><label class="label">Offer text colour</label><input v-model="cardDraft(c).offer_color" type="color" class="input h-9 p-1" /></div>
                    <div><label class="label">Button label colour</label><input v-model="cardDraft(c).button_text_color" type="color" class="input h-9 p-1" /></div>
                    <div><label class="label">Button fill colour</label><input v-model="cardDraft(c).button_bg_color" type="color" class="input h-9 p-1" /></div>
                    <div><label class="label">Card background colour</label><input v-model="cardDraft(c).card_bg_color" type="color" class="input h-9 p-1" /></div>
                    <div><label class="label">Card border colour</label><input v-model="cardDraft(c).card_border_color" type="color" class="input h-9 p-1" /></div>
                  </div>
                </details>
                <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-2">
                  <details v-if="c.children && c.children.length" class="min-w-0 flex-1 rounded-md border border-stone-200 bg-white px-3 py-2">
                    <summary class="cursor-pointer select-none text-xs font-semibold text-stone-600">Product types ({{ c.children.length }})</summary>
                    <div class="mt-2 divide-y divide-stone-100 border-t border-stone-100">
                      <div v-for="sub in c.children" :key="sub.id" class="flex min-h-10 items-center gap-2 py-2 text-xs text-stone-600">
                        <template v-if="renamingCategoryId === sub.id">
                          <input v-model="categoryNameDraft" class="input h-7 min-w-0 flex-1" maxlength="80" aria-label="Edit product type name" @keyup.enter="saveCategoryRename(sub)" @keyup.esc="cancelCategoryRename" />
                          <button type="button" class="btn-primary h-7 px-2 text-[10px]" :disabled="renameSaving || !categoryNameDraft.trim()" @click="saveCategoryRename(sub)">Save</button>
                          <button type="button" class="btn-ghost h-7 px-2 text-[10px]" :disabled="renameSaving" @click="cancelCategoryRename">Cancel</button>
                        </template>
                        <template v-else>
                          <span class="min-w-0 flex-1 truncate font-medium">{{ sub.name }}</span>
                          <button type="button" class="btn-ghost h-7 shrink-0 px-2 text-[10px]" :aria-label="'Edit ' + sub.name" @click="startCategoryRename(sub)"><Pencil :size="12" /> Edit</button>
                        </template>
                        <span class="w-12 shrink-0 text-right text-[10px]" :class="sub.is_active ? 'text-emerald-700' : 'text-stone-400'">{{ sub.is_active ? 'Visible' : 'Hidden' }}</span>
                        <button type="button" role="switch" :aria-checked="sub.is_active" :disabled="saving" :aria-label="(sub.is_active ? 'Hide ' : 'Show ') + sub.name" :class="['relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors', sub.is_active ? 'bg-emerald-600' : 'bg-stone-300']" @click="toggleCategoryVisibility(sub)"><span :class="['inline-block h-3.5 w-3.5 transform rounded-full bg-white transition-transform', sub.is_active ? 'translate-x-4' : 'translate-x-1']" /></button>
                      </div>
                    </div>
                  </details>
                  <label class="inline-flex h-8 w-36 shrink-0 cursor-pointer items-center justify-center gap-1.5 rounded-full border border-stone-300 bg-white px-2 text-[11px] font-semibold text-stone-700"><input v-model="cardDraft(c).show_on_home" type="checkbox" class="h-3.5 w-3.5 shrink-0" @change="markCardDirty(c.id)" /> <span class="whitespace-nowrap">Show on Homepage</span></label>
                </div>
              </div>
              </div>
            </div>
            <div v-if="showForm && form.gender_id === group.id && form.parent_id === c.id" class="mt-4 rounded-lg border border-stone-200 bg-stone-50 p-4 space-y-3">
              <h3 class="text-sm font-semibold">New product type under {{ c.name }}</h3>
              <div>
                <label class="label">Product type name</label>
                <input v-model="form.name" class="input" placeholder="e.g. Jeans, Trousers, Shorts" required />
              </div>
              <p class="text-xs text-stone-500">Parent category: <strong>{{ c.name }}</strong> (fixed)</p>
              <p v-if="error" class="text-sm text-red-600">{{ error }}</p>
              <div class="flex gap-3">
                <button class="btn-ghost" @click="showForm = false">Cancel</button>
                <button class="btn-primary" :disabled="saving || !form.name.trim()" @click="createCategory">
                  {{ saving ? 'Creating…' : 'Create Product Type' }}
                </button>
              </div>
            </div>
          </div>
          </div>
          </div>
        </section>
      </div>
    </div>

    <div v-else-if="tab === 'genders'">
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 class="text-sm font-semibold text-stone-800">Website Header Management</h2>
          <p class="text-xs text-stone-500">Manage the complete customer website header from this one place. Departments use the existing catalog records; New Arrivals and Collections keep their existing collection destinations.</p>
        </div>
        <div class="flex gap-2">
          <button class="btn-ghost" type="button" :disabled="loading" @click="load"> <RefreshCw :size="14" /> Refresh</button>
          <button class="btn-primary" type="button" @click="showDepartmentForm = !showDepartmentForm"><Plus :size="15" /> Add Department</button>
        </div>
      </div>
      <div v-if="showDepartmentForm" class="mb-4 rounded-xl border border-stone-200 bg-white p-4">
        <label class="label" for="new-department-name">New department name</label>
        <div class="mt-2 flex flex-wrap gap-2">
          <input id="new-department-name" v-model="departmentName" class="input min-w-[220px] flex-1" placeholder="e.g. Beauty, Accessories" @keyup.enter="createDepartment" />
          <button class="btn-primary" :disabled="departmentSaving || !departmentName.trim()" @click="createDepartment">Save Department</button>
          <button class="btn-ghost" @click="showDepartmentForm = false; departmentName = ''; departmentError = ''">Cancel</button>
        </div>
        <p v-if="departmentError" class="mt-2 text-xs text-red-600">{{ departmentError }}</p>
      </div>
      <div class="card p-4">
        <div class="mb-3"><h3 class="font-semibold">Customer Header Items</h3><p class="text-xs text-stone-500">Change labels, visibility and display order here. Existing collection pages and data are reused.</p></div>
        <div v-if="loading" class="py-6 text-sm text-stone-500">Loading header settings…</div>
        <div v-else class="space-y-2">
          <div v-for="(item, index) in headerItems" :key="item.id" class="flex flex-wrap items-center gap-3 rounded-lg border border-stone-200 p-3">
            <div class="flex flex-col gap-1">
              <button class="btn-ghost btn-sm" :disabled="index === 0" aria-label="Move up" @click="moveHeaderItem(index, -1)">↑</button>
              <button class="btn-ghost btn-sm" :disabled="index === headerItems.length - 1" aria-label="Move down" @click="moveHeaderItem(index, 1)">↓</button>
            </div>
            <div class="min-w-0 flex-1">
              <input v-model="item.label" class="input" aria-label="Header item label" />
              <p class="mt-1 text-xs text-stone-500">{{ item.type === 'department' ? 'Existing Department: ' + item.target : item.type === 'collection' ? 'Existing collection: ' + item.target : item.type === 'collections' ? 'Existing Collections page' : item.type === 'home' ? 'Customer homepage' : 'Existing destination' }}</p>
            </div>
            <label class="flex items-center gap-2 text-sm"><input v-model="item.visible" type="checkbox" class="h-4 w-4 accent-stone-900" /> Visible</label>
          </div>
          <p v-if="!headerItems.length" class="py-4 text-sm text-stone-500">No header items found.</p>
        </div>
        <p v-if="headerError" class="mt-4 rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ headerError }}</p>
        <p v-if="headerSuccess" class="mt-4 rounded-lg bg-emerald-50 p-3 text-sm text-emerald-700">{{ headerSuccess }}</p>
        <div class="mt-5 flex justify-end"><button class="btn-primary" :disabled="loading || headerSaving || !headerItems.length" @click="saveHeaderItems">{{ headerSaving ? 'Saving…' : 'Save Header Settings' }}</button></div>
      </div>
    </div>

    <div v-else-if="tab === 'brands'" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      <div v-for="b in brands" :key="b.id" class="card p-4 flex items-center justify-between">
        <div>
          <p class="font-medium">{{ b.name }}</p>
          <p class="text-xs text-stone-400 mt-0.5">{{ b.slug }}</p>
        </div>
        <span :class="[b.is_active ? 'badge-green' : 'badge-gray']">{{ b.is_active ? 'Active' : 'Inactive' }}</span>
      </div>
    </div>
  </div>
</template>
