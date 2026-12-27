<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { FolderTree, ChevronRight, Plus, RefreshCw } from 'lucide-vue-next'
import type { Category, Gender, Brand } from '@zolido/types'
import { api, admin } from '@/api'
import { publicApi } from '@zolido/api-client'
import { extractApiError } from '@zolido/shared'

const pub = publicApi(api)
const tree = ref<Category[]>([])
const genders = ref<Gender[]>([])
const brands = ref<Brand[]>([])
const loading = ref(true)
const loadError = ref('')
const tab = ref<'categories'|'genders'|'brands'>('categories')

const showForm = ref(false)
const saving = ref(false)
const error = ref('')
const form = ref({ name: '', parent_id: '', gender_id: '' })
// Browser-local catalog previews. These survive refresh on this browser but are not synced to the backend.
type LocalSection = { id: string; name: string; categories: Category[] }
const LOCAL_SECTIONS_STORAGE_KEY = 'zolido-admin-catalog-local-sections-v1'
const LOCAL_GROUP_STATE_KEY = 'zolido-admin-catalog-local-group-state-v1'
type LocalGroupState = Record<string, boolean>
function readLocalGroupState(): LocalGroupState {
  try { return JSON.parse(window.localStorage.getItem(LOCAL_GROUP_STATE_KEY) ?? '{}') as LocalGroupState }
  catch { return {} }
}
const localGroupState = ref<LocalGroupState>(readLocalGroupState())
watch(localGroupState, value => {
  try { window.localStorage.setItem(LOCAL_GROUP_STATE_KEY, JSON.stringify(value)) } catch { /* local preview only */ }
}, { deep: true })
function readLocalSections(): LocalSection[] {
  try {
    const saved = window.localStorage.getItem(LOCAL_SECTIONS_STORAGE_KEY)
    const parsed: unknown = saved ? JSON.parse(saved) : []
    if (Array.isArray(parsed) && parsed.length > 0) return parsed as LocalSection[]
    return [{ id: 'local-beauty', name: 'Beauty', categories: [] }]
  } catch {
    return [{ id: 'local-beauty', name: 'Beauty', categories: [] }]
  }
}
const localSections = ref<LocalSection[]>(readLocalSections())
watch(localSections, sections => {
  try {
    window.localStorage.setItem(LOCAL_SECTIONS_STORAGE_KEY, JSON.stringify(sections))
  } catch {
    // Keep the in-memory preview usable if browser storage is unavailable.
  }
}, { deep: true })
const showSectionForm = ref(false)
const newSectionName = ref('')

const genderNames = computed(() => new Map(genders.value.map(g => [g.id, g.name])))
const categoryCount = computed(() => {
  const count = (items: Category[]): number =>
    items.reduce((total, item) => total + 1 + count(item.children ?? []), 0)
  return count(tree.value)
})
const genderLabel = (id: string | null | undefined) =>
  id ? genderNames.value.get(id) ?? 'Unknown gender' : 'All genders'
const selectedParent = computed(() => tree.value.find(c => c.id === form.value.parent_id) ?? null)
const categoryGroups = computed(() => [
  ...genders.value.map(g => ({
    id: g.id,
    name: g.name,
    categories: tree.value.filter(c => c.gender_id === g.id),
    isLocalPreview: false,
  })),
  ...localSections.value.map(section => ({
    id: section.id,
    name: section.name,
    categories: section.categories,
    isLocalPreview: true,
  })),
])
function addLocalSection() {
  const name = newSectionName.value.trim()
  if (!name) return
  localSections.value.push({ id: `local-${Date.now()}`, name, categories: [] })
  newSectionName.value = ''
  showSectionForm.value = false
}
function isGroupVisible(id: string, defaultValue = true) {
  return localGroupState.value[id] ?? defaultValue
}
function toggleGroupVisibility(id: string, groupName: string, defaultValue = true) {
  const next = !isGroupVisible(id, defaultValue)
  const answer = window.confirm(`Are you sure you want to mark ${groupName} as ${next ? 'VISIBLE' : 'HIDDEN'}?\n\nChoose OK for Yes or Cancel for No. This changes only this browser preview.`)
  if (!answer) return
  localGroupState.value[id] = next
}
function deleteGroup(id: string, groupName: string, isLocalPreview: boolean) {
  const answer = window.confirm(`DELETE SECTION: ${groupName}?\n\nThis action cannot be undone in this browser preview. Choose OK for Yes or Cancel for No.`)
  if (!answer) return
  if (isLocalPreview) {
    localSections.value = localSections.value.filter(item => item.id !== id)
    delete localGroupState.value[id]
    return
  }
  window.alert('Deletion was not performed. This is a backend section; a supported delete API is not available, and no backend data was changed.')
}
function deleteCategory(sectionId: string, categoryId: string, parentId: string, category: Category, isLocalPreview: boolean) {
  const answer = window.confirm(`DELETE CATEGORY: ${category.name}?\n\nChoose OK for Yes or Cancel for No.`)
  if (!answer) return
  if (isLocalPreview) {
    const section = localSections.value.find(item => item.id === sectionId)
    if (!section) return
    if (parentId) {
      const parent = section.categories.find(item => item.id === parentId)
      if (parent) parent.children = (parent.children ?? []).filter(item => item.id !== categoryId)
    } else {
      section.categories = section.categories.filter(item => item.id !== categoryId)
    }
    return
  }
  window.alert('Deletion was not performed. This is a backend category; a supported delete API is not available, and no backend data was changed.')
}
function deleteLocalSection(id: string) {
  const section = localSections.value.find(item => item.id === id)
  if (!section) return
  if (!window.confirm(`Delete the local preview section "${section.name}" and all its preview categories?`)) return
  localSections.value = localSections.value.filter(item => item.id !== id)
  delete localGroupState.value[id]
}
function deleteLocalCategory(sectionId: string, categoryId: string, parentId = '') {
  const section = localSections.value.find(item => item.id === sectionId)
  if (!section) return
  const items = parentId ? section.categories.find(item => item.id === parentId)?.children : section.categories
  if (!items) return
  const target = items.find(item => item.id === categoryId)
  if (!target || !window.confirm(`Delete "${target.name}" and its preview subcategories?`)) return
  if (parentId) {
    const parent = section.categories.find(item => item.id === parentId)
    if (parent) parent.children = (parent.children ?? []).filter(item => item.id !== categoryId)
  } else {
    section.categories = section.categories.filter(item => item.id !== categoryId)
  }
}
function openCategoryForm(genderId: string, parentId = '') {
  form.value = { name: '', parent_id: parentId, gender_id: genderId }
  error.value = ''
  showForm.value = true
}

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const [categories, genderItems, brandItems] = await Promise.all([
      admin.categories() as Promise<Category[]>,
      pub.genders(),
      pub.brands(),
    ])
    tree.value = categories
    genders.value = genderItems
    brands.value = brandItems
  } catch (e) {
    loadError.value = extractApiError(e)
  } finally {
    loading.value = false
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
  if (form.value.gender_id.startsWith('local-')) {
    const section = localSections.value.find(item => item.id === form.value.gender_id)
    if (!section || !form.value.name.trim()) return
    const category: Category = {
      id: `local-category-${Date.now()}`,
      parent_id: form.value.parent_id || null,
      gender_id: section.id,
      name: form.value.name.trim(),
      slug: form.value.name.trim().toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, ''),
      level: form.value.parent_id ? 1 : 0,
      description: '',
      image_key: null,
      sort_order: section.categories.length,
      is_active: true,
      children: [],
    }
    if (form.value.parent_id) {
      const parent = section.categories.find(item => item.id === form.value.parent_id)
      if (!parent) {
        error.value = 'Parent category not found.'
        return
      }
      parent.children = [...(parent.children ?? []), category]
    } else {
      section.categories.push(category)
    }
    form.value = { name: '', parent_id: '', gender_id: '' }
    showForm.value = false
    return
  }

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
      >{{ t }}</button>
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
          <span>{{ tree.length }} top-level categories</span>
          <span>·</span>
          <span>{{ categoryCount }} total categories including subcategories</span>
        </div>
        <button class="btn-primary" type="button" @click="showSectionForm = !showSectionForm">
          <Plus :size="15" /> Add Section
        </button>
      </div>
      <div v-if="showSectionForm" class="mb-4 rounded-xl border border-stone-200 bg-white p-4 shadow-sm">
        <label class="label" for="new-catalog-section">New section name</label>
        <div class="mt-2 flex flex-wrap items-center gap-2">
          <input id="new-catalog-section" v-model="newSectionName" class="input min-w-[220px] flex-1" placeholder="e.g. Accessories, Beauty" @keyup.enter="addLocalSection" />
          <button class="btn-primary" type="button" :disabled="!newSectionName.trim()" @click="addLocalSection">Add Section</button>
          <button class="btn-ghost" type="button" @click="showSectionForm = false; newSectionName = ''">Cancel</button>
        </div>
        <p class="mt-2 text-xs text-amber-700">Local preview only — this section is not saved to the database.</p>
      </div>
      <div v-if="!tree.length && !localSections.length && !loadError" class="flex flex-col items-center rounded-xl border border-stone-200 bg-stone-50 py-12">
        <FolderTree :size="40" class="text-stone-300 mb-3" />
        <p class="text-sm font-medium text-stone-700">No categories yet</p>
      </div>
      <div v-else class="space-y-5">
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
              <span v-if="group.isLocalPreview" class="text-xs text-amber-200">Local preview only</span>
              <span class="text-xs font-medium text-white">{{ isGroupVisible(group.id) ? 'Visible' : 'Hidden' }}</span>
              <button type="button" role="switch" :aria-checked="isGroupVisible(group.id)" aria-label="Toggle section visibility"
                :class="['relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors', isGroupVisible(group.id) ? 'bg-emerald-600' : 'bg-stone-500']"
                @click="toggleGroupVisibility(group.id, group.name)">
                <span :class="['inline-block h-3.5 w-3.5 transform rounded-full bg-white transition-transform', isGroupVisible(group.id) ? 'translate-x-4' : 'translate-x-1']" />
              </button>
              <button type="button" class="btn-ghost text-xs" @click="deleteGroup(group.id, group.name, group.isLocalPreview)">Delete</button>
              <button class="btn-primary" @click="openCategoryForm(group.id)">
                <Plus :size="15" /> Add Category
              </button>
            </div>
          </div>

          <div v-if="isGroupVisible(group.id)">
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
                <p class="text-base font-bold text-stone-900">{{ c.name }}</p>
                <span v-if="!c.is_active" class="badge-gray">Inactive</span>
                <span class="hidden text-xs text-stone-400 lg:inline">{{ c.slug }}</span>
              </div>
              <div class="flex shrink-0 flex-wrap items-center gap-2">
                <button class="btn-ghost text-xs" @click="openCategoryForm(group.id, c.id)">
                  <Plus :size="13" /> Add Subcategory
                </button>
                <span class="w-14 text-right text-xs font-medium" :class="c.is_active ? 'text-emerald-700' : 'text-stone-500'">{{ c.is_active ? 'Visible' : 'Hidden' }}</span>
                <button type="button" role="switch" :aria-checked="c.is_active" :disabled="saving"
                  :aria-label="(c.is_active ? 'Hide ' : 'Show ') + c.name"
                  :class="['relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors', c.is_active ? 'bg-emerald-600' : 'bg-stone-300']"
                  @click="toggleCategoryVisibility(c)">
                  <span :class="['inline-block h-3.5 w-3.5 transform rounded-full bg-white transition-transform', c.is_active ? 'translate-x-4' : 'translate-x-1']" />
                </button>
                <button type="button" class="btn-ghost text-xs" @click="deleteCategory(group.id, c.id, '', c, group.isLocalPreview)">Delete</button>
              </div>
            </div>
            <div v-if="showForm && form.gender_id === group.id && form.parent_id === c.id" class="mt-4 rounded-lg border border-stone-200 bg-stone-50 p-4 space-y-3">
              <h3 class="text-sm font-semibold">New subcategory under {{ c.name }}</h3>
              <div>
                <label class="label">Subcategory name</label>
                <input v-model="form.name" class="input" placeholder="e.g. Jeans, Trousers, Shorts" required />
              </div>
              <p class="text-xs text-stone-500">Parent category: <strong>{{ c.name }}</strong> (fixed)</p>
              <p v-if="error" class="text-sm text-red-600">{{ error }}</p>
              <div class="flex gap-3">
                <button class="btn-ghost" @click="showForm = false">Cancel</button>
                <button class="btn-primary" :disabled="saving || !form.name.trim()" @click="createCategory">
                  {{ saving ? 'Creating…' : 'Create Subcategory' }}
                </button>
              </div>
            </div>
            <div v-if="c.children && c.children.length" class="divide-y divide-stone-100 bg-white px-4 py-1">
              <div v-for="(sub, index) in c.children" :key="sub.id" class="flex min-h-11 items-center gap-3 py-2 pl-3">
                <div class="flex w-7 shrink-0 items-center text-stone-400">
                  <span class="h-5 w-4 border-b-2 border-l-2 border-stone-300 rounded-bl-md" />
                  <ChevronRight :size="13" class="-ml-1" />
                </div>
                <span class="min-w-0 flex-1 text-sm font-medium text-stone-700">{{ sub.name }}</span>
                <span class="w-14 shrink-0 text-right text-xs" :class="sub.is_active ? 'text-emerald-700' : 'text-stone-500'">{{ sub.is_active ? 'Visible' : 'Hidden' }}</span>
                <button type="button" role="switch" :aria-checked="sub.is_active" :disabled="saving"
                  :aria-label="(sub.is_active ? 'Hide ' : 'Show ') + sub.name"
                  :class="['relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors', sub.is_active ? 'bg-emerald-600' : 'bg-stone-300']"
                  @click="toggleCategoryVisibility(sub)">
                  <span :class="['inline-block h-3.5 w-3.5 transform rounded-full bg-white transition-transform', sub.is_active ? 'translate-x-4' : 'translate-x-1']" />
                </button>
                <button type="button" class="btn-ghost text-xs" @click="deleteCategory(group.id, sub.id, c.id, sub, group.isLocalPreview)">Delete</button>
              </div>
            </div>
          </div>
          </div>
          </div>
          <p v-else class="rounded-lg border border-dashed border-stone-300 bg-white/70 px-4 py-5 text-center text-sm text-stone-500">{{ group.name }} is hidden in this browser preview. Use the switch above to show it again. This does not change Customer App visibility.</p>
        </section>
      </div>
    </div>

    <div v-else-if="tab === 'genders'" class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <div v-for="g in genders" :key="g.id" class="card p-4">
        <p class="font-medium">{{ g.name }}</p>
        <p class="text-xs text-stone-400 mt-0.5">{{ g.code }}</p>
        <span :class="['mt-2 inline-flex', g.is_active ? 'badge-green' : 'badge-gray']">{{ g.is_active ? 'Active' : 'Inactive' }}</span>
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
