<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Layers, Plus, Pencil, UploadCloud, X } from 'lucide-vue-next'
import type { Collection } from '@zolido/types'
import { admin, MEDIA_BASE } from '@/api'
import { extractApiError, resolveMediaUrl } from '@zolido/shared'

const collections = ref<Collection[]>([])
const loading  = ref(true)
const showForm = ref(false)
const saving   = ref(false)
const uploading = ref(false)
const error    = ref('')
const success  = ref('')
const editingId = ref<string | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)

const KINDS = [
  { value: 'new_arrivals', label: 'New Arrivals' },
  { value: 'best_sellers', label: 'Best Sellers' },
  { value: 'trending',     label: 'Trending' },
  { value: 'sale',         label: 'Sale' },
  { value: 'featured',     label: 'Featured' },
  { value: 'recommended',  label: 'Recommended' },
  { value: 'festival',     label: 'Festival' },
  { value: 'seasonal',     label: 'Seasonal' },
]

const form = ref({
  name: '',
  kind: 'featured',
  type: 'manual',
  description: '',
  image_key: '',
  preview: '',
  is_active: true,
})

function resetForm() {
  form.value = {
    name: '', kind: 'featured', type: 'manual', description: '',
    image_key: '', preview: '', is_active: true,
  }
  editingId.value = null
  error.value = ''
  if (fileInput.value) fileInput.value.value = ''
}

async function load() {
  collections.value = await admin.collections().catch(() => [])
}

function openCreate() {
  resetForm()
  showForm.value = true
  success.value = ''
}

function openEdit(c: Collection) {
  resetForm()
  editingId.value = c.id
  form.value.name = c.name
  form.value.kind = c.kind || 'featured'
  form.value.type = c.type || 'manual'
  form.value.description = c.description || ''
  form.value.image_key = c.image_key || ''
  form.value.preview = c.image_key ? resolveMediaUrl(MEDIA_BASE, c.image_key) : ''
  form.value.is_active = c.is_active !== false
  showForm.value = true
  success.value = ''
}

function closeForm() {
  showForm.value = false
  resetForm()
}

async function onFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploading.value = true
  error.value = ''
  try {
    const res = await admin.uploadImage(file)
    form.value.image_key = res.key
    form.value.preview = res.url || resolveMediaUrl(MEDIA_BASE, res.key)
  } catch (err) {
    error.value = extractApiError(err)
  } finally {
    uploading.value = false
  }
}

function clearImage() {
  form.value.image_key = ''
  form.value.preview = ''
  if (fileInput.value) fileInput.value.value = ''
}

async function save() {
  if (!form.value.name.trim()) {
    error.value = 'Name is required.'
    return
  }
  if (!editingId.value && !form.value.image_key) {
    error.value = 'Please upload a collection cover image.'
    return
  }
  saving.value = true
  error.value = ''
  success.value = ''
  try {
    const body = {
      name: form.value.name.trim(),
      kind: form.value.kind,
      type: form.value.type,
      description: form.value.description,
      image_key: form.value.image_key,
      is_active: form.value.is_active,
    }
    if (editingId.value) {
      await admin.updateCollection(editingId.value, body)
      success.value = 'Collection updated.'
    } else {
      await admin.createCollection(body)
      success.value = 'Collection created.'
    }
    closeForm()
    await load()
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
  loading.value = false
})
</script>

<template>
  <div>
    <div class="page-header">
      <h1 class="page-title">Collections</h1>
      <button class="btn-primary" type="button" @click="openCreate"><Plus :size="15" /> Add Collection</button>
    </div>

    <p v-if="success" class="mb-4 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-700">{{ success }}</p>

    <div v-if="showForm" class="card mb-6 space-y-4 p-5">
      <div class="flex items-center justify-between gap-3">
        <h2 class="text-h4">{{ editingId ? 'Edit Collection' : 'New Collection' }}</h2>
        <button type="button" class="rounded-md p-1 text-stone-400 hover:bg-stone-50 hover:text-ink" aria-label="Close" @click="closeForm">
          <X :size="18" />
        </button>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="label">Name</label>
          <input v-model="form.name" class="input" placeholder="e.g. Summer Essentials" required />
        </div>
        <div>
          <label class="label">Kind</label>
          <select v-model="form.kind" class="select">
            <option v-for="k in KINDS" :key="k.value" :value="k.value">{{ k.label }}</option>
          </select>
        </div>
        <div>
          <label class="label">Type</label>
          <select v-model="form.type" class="select">
            <option value="manual">Manual (hand-pick products)</option>
            <option value="automatic">Automatic (rule-based)</option>
            <option value="hybrid">Hybrid</option>
          </select>
        </div>
        <div v-if="editingId" class="flex items-end pb-1">
          <label class="flex cursor-pointer items-center gap-2">
            <input v-model="form.is_active" type="checkbox" class="h-4 w-4 rounded border-stone-300 accent-accent" />
            <span class="text-sm text-stone-700">Active on storefront</span>
          </label>
        </div>
        <div class="sm:col-span-2">
          <label class="label">Description</label>
          <textarea v-model="form.description" class="textarea" rows="2" placeholder="Short description" />
        </div>

        <div class="sm:col-span-2">
          <label class="label">Cover image</label>
          <div class="mb-2 rounded-md border border-[#D8C18A] bg-[#FDFBF7] px-3 py-2 text-sm text-stone-700"><strong>Recommended source image: 1600 × 900 px · 16:9</strong><p class="mt-0.5 text-xs text-stone-500">This single cover is reused in several storefront layouts: featured collection (21:9 desktop / 16:10 mobile) and collection tiles (3:4). The site crops the image to fit each layout. Keep the main subject near the centre and leave safe space around it.</p></div>
          <input ref="fileInput" type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="onFile" />
          <div v-if="form.preview" class="relative overflow-hidden rounded-xl border border-stone-200">
            <img :src="form.preview" alt="Cover preview" class="aspect-[16/9] w-full object-cover" />
            <div class="absolute right-2 top-2 flex gap-2">
              <button type="button" class="rounded-md bg-white/90 px-2.5 py-1 text-xs font-medium text-ink shadow hover:bg-white" :disabled="uploading" @click="fileInput?.click()">
                Change
              </button>
              <button type="button" class="rounded-md bg-white/90 px-2.5 py-1 text-xs font-medium text-red-600 shadow hover:bg-white" :disabled="uploading" @click="clearImage">
                Remove
              </button>
            </div>
          </div>
          <button
            v-else
            type="button"
            class="flex aspect-[16/9] w-full flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-stone-300 bg-stone-50 text-stone-400 hover:border-stone-400"
            :disabled="uploading"
            @click="fileInput?.click()"
          >
            <UploadCloud :size="28" />
            <span class="text-sm font-medium text-stone-600">{{ uploading ? 'Uploading…' : 'Upload cover image' }}</span>
            <span class="text-center text-xs text-stone-400">Recommended source: 1600 × 900 px · 16:9 · JPG / PNG / WebP · storefront auto-crops per layout</span>
          </button>
        </div>
      </div>

      <p v-if="error" class="text-sm text-red-600">{{ error }}</p>
      <div class="flex gap-3">
        <button type="button" class="btn-ghost" @click="closeForm">Cancel</button>
        <button type="button" class="btn-primary" :disabled="saving || uploading || !form.name" @click="save">
          {{ saving ? 'Saving…' : (editingId ? 'Save changes' : 'Create Collection') }}
        </button>
      </div>
    </div>

    <div v-if="loading" class="space-y-2">
      <div v-for="i in 5" :key="i" class="skeleton h-14 w-full rounded-lg" />
    </div>

    <div v-else-if="!collections.length" class="flex flex-col items-center justify-center rounded-xl border border-stone-200 bg-stone-50 py-12">
      <Layers :size="40" class="mb-3 text-stone-300" />
      <p class="text-sm font-medium text-stone-700">No collections yet</p>
      <p class="mt-1 text-xs text-stone-500">Create collections with a cover image for the storefront.</p>
    </div>

    <div v-else class="table-wrap rounded-lg border border-stone-200">
      <table class="table">
        <thead>
          <tr>
            <th>Cover</th>
            <th>Name</th>
            <th class="hidden sm:table-cell">Kind</th>
            <th class="hidden md:table-cell">Type</th>
            <th>Status</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in collections" :key="c.id">
            <td class="w-16">
              <div class="h-12 w-12 overflow-hidden rounded-lg bg-stone-100">
                <img
                  v-if="c.image_key"
                  :src="resolveMediaUrl(MEDIA_BASE, c.image_key)"
                  :alt="c.name"
                  class="h-full w-full object-cover"
                />
                <div v-else class="flex h-full w-full items-center justify-center text-stone-300">
                  <Layers :size="16" />
                </div>
              </div>
            </td>
            <td>
              <p class="font-medium">{{ c.name }}</p>
              <p class="text-xs text-stone-400">{{ c.slug }}</p>
            </td>
            <td class="hidden capitalize text-stone-500 sm:table-cell">{{ (c.kind || '').replace('_', ' ') }}</td>
            <td class="hidden capitalize text-stone-500 md:table-cell">{{ c.type }}</td>
            <td>
              <span :class="c.is_active ? 'badge-green' : 'badge-gray'">{{ c.is_active ? 'Active' : 'Inactive' }}</span>
            </td>
            <td class="text-right">
              <button type="button" class="btn-ghost btn-sm inline-flex items-center gap-1" @click="openEdit(c)">
                <Pencil :size="14" /> Edit
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
