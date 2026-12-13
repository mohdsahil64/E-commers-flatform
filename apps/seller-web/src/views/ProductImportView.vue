<script setup lang="ts">
import { ref, computed } from 'vue'
import { RouterLink } from 'vue-router'
import {
  UploadCloud, Download, FileSpreadsheet, CheckCircle2, XCircle, ArrowLeft,
  Loader2, Plus, Trash2, Table2,
} from 'lucide-vue-next'
import { seller } from '@/api'
import { extractApiError } from '@zolido/shared'

interface RowResult {
  row: number
  title?: string
  ok: boolean
  product_id?: string
  error?: string
  warning?: string
}

interface EasyRow {
  id: number
  title: string
  description: string
  brand: string
  gender: string
  category: string
  season: string
  mrp: string
  price: string
  /** Friendly sizes text, e.g. "S 10, M 8, L 5" — converted before upload */
  sizesText: string
  imageUrl: string
}

const CATEGORIES = [
  { value: 'upperwear', label: 'Upperwear (shirts, tees…)' },
  { value: 'bottomwear', label: 'Bottomwear (jeans, pants…)' },
  { value: 'shoes', label: 'Shoes' },
  { value: 'innerwear', label: 'Innerwear' },
  { value: 'underwear', label: 'Underwear' },
]

const GENDERS = [
  { value: '', label: 'Any / Unisex' },
  { value: 'men', label: 'Men' },
  { value: 'women', label: 'Women' },
  { value: 'boys', label: 'Boys' },
  { value: 'girls', label: 'Girls' },
]

const SEASONS = [
  { value: 'all', label: 'All season' },
  { value: 'summer', label: 'Summer' },
  { value: 'winter', label: 'Winter' },
]

const TEMPLATE_HREF = `${import.meta.env.BASE_URL}seller-product-import-template.csv`
const CSV_HEADER = 'title,description,brand,gender,category_slug,season,mrp,selling_price,sizes,image_url'

let nextId = 1
function blankRow(): EasyRow {
  return {
    id: nextId++,
    title: '',
    description: '',
    brand: '',
    gender: '',
    category: 'upperwear',
    season: 'all',
    mrp: '',
    price: '',
    sizesText: 'S 5, M 5, L 5',
    imageUrl: '',
  }
}

const mode = ref<'easy' | 'file'>('easy')
const rows = ref<EasyRow[]>([blankRow(), blankRow()])
const file = ref<File | null>(null)
const dragging = ref(false)
const uploading = ref(false)
const error = ref('')
const result = ref<{
  total: number
  created: number
  failed: number
  results: RowResult[]
} | null>(null)

const fileLabel = computed(() => file.value?.name || 'No file chosen')
const filledCount = computed(() => rows.value.filter((r) => r.title.trim()).length)

function addRow() {
  rows.value.push(blankRow())
}

function removeRow(id: number) {
  if (rows.value.length <= 1) {
    rows.value = [blankRow()]
    return
  }
  rows.value = rows.value.filter((r) => r.id !== id)
}

/** Convert "S 10, M 8" or "S:10 M:8" → "S:10|M:8" for the API. */
function normalizeSizes(raw: string): string {
  const t = raw.trim()
  if (!t) return ''
  if (t.includes('|') && t.includes(':')) return t.replace(/\s+/g, '')
  const parts = t.split(/[,|]+/).map((p) => p.trim()).filter(Boolean)
  const out: string[] = []
  for (const p of parts) {
    const m = p.match(/^([A-Za-z0-9.\/\-]+)\s*[:xX=\s]\s*(\d+)$/)
      || p.match(/^([A-Za-z0-9.\/\-]+)\s+(\d+)$/)
    if (m) {
      out.push(`${m[1]}:${m[2]}`)
      continue
    }
    // Already Size:Qty
    if (p.includes(':')) out.push(p)
  }
  return out.join('|')
}

function csvEscape(v: string): string {
  if (/[",\n\r]/.test(v)) return `"${v.replace(/"/g, '""')}"`
  return v
}

function buildCsvFromRows(): string {
  const lines = [CSV_HEADER]
  for (const r of rows.value) {
    if (!r.title.trim()) continue
    const sizes = normalizeSizes(r.sizesText)
    lines.push([
      csvEscape(r.title.trim()),
      csvEscape(r.description.trim()),
      csvEscape(r.brand.trim()),
      csvEscape(r.gender),
      csvEscape(r.category),
      csvEscape(r.season || 'all'),
      csvEscape(r.mrp.trim()),
      csvEscape(r.price.trim()),
      csvEscape(sizes),
      csvEscape(r.imageUrl.trim()),
    ].join(','))
  }
  return lines.join('\n')
}

function validateEasy(): string | null {
  const filled = rows.value.filter((r) => r.title.trim())
  if (!filled.length) return 'Add at least one product name.'
  for (const r of filled) {
    if (!r.category) return `"${r.title}": pick a product type.`
    const price = Number(String(r.price).replace(/,/g, ''))
    if (!price || price <= 0) return `"${r.title}": enter a selling price.`
    if (!normalizeSizes(r.sizesText)) {
      return `"${r.title}": add sizes like S 10, M 8, L 5.`
    }
  }
  if (filled.length > 200) return 'Max 200 products at a time.'
  return null
}

async function importBlob(blob: Blob, name: string) {
  error.value = ''
  result.value = null
  uploading.value = true
  try {
    const f = new File([blob], name, { type: 'text/csv' })
    result.value = await seller.importProductsCsv(f)
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    uploading.value = false
  }
}

async function submitEasy() {
  if (uploading.value) return
  const err = validateEasy()
  if (err) { error.value = err; return }
  const csv = buildCsvFromRows()
  await importBlob(new Blob([csv], { type: 'text/csv' }), 'easy-import.csv')
}

function onPick(e: Event) {
  const input = e.target as HTMLInputElement
  acceptFile(input.files?.[0] || null)
  input.value = ''
}

function onDrop(e: DragEvent) {
  dragging.value = false
  acceptFile(e.dataTransfer?.files?.[0] || null)
}

function acceptFile(f: File | null) {
  error.value = ''
  result.value = null
  if (!f) { file.value = null; return }
  if (!f.name.toLowerCase().endsWith('.csv')) {
    error.value = 'Only .csv files are supported. Or use Easy fill — no file needed.'
    file.value = null
    return
  }
  if (f.size > 2 * 1024 * 1024) {
    error.value = 'File must be under 2 MB.'
    file.value = null
    return
  }
  file.value = f
}

async function uploadFile() {
  if (!file.value || uploading.value) return
  await importBlob(file.value, file.value.name)
}

function clear() {
  file.value = null
  result.value = null
  error.value = ''
  if (mode.value === 'easy') rows.value = [blankRow(), blankRow()]
}

function switchMode(m: 'easy' | 'file') {
  mode.value = m
  error.value = ''
  result.value = null
}
</script>

<template>
  <div class="mx-auto max-w-4xl">
    <div class="mb-6">
      <RouterLink to="/products" class="inline-flex items-center gap-1 text-sm text-stone-500 hover:text-ink">
        <ArrowLeft :size="15" /> Back to products
      </RouterLink>
      <h1 class="page-title mt-3">Add many products</h1>
      <p class="mt-1 text-sm text-stone-500">
        Add several products at once as drafts — you can edit and submit them later.
      </p>
    </div>

    <!-- Clear instruction for non-CSV users -->
    <div class="mb-5 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3.5 text-sm text-amber-950">
      <p class="font-semibold">Don’t know how to use CSV?</p>
      <p class="mt-1 text-amber-900/90">
        No problem — keep <strong>Easy fill (Simple)</strong> selected below and type product details in the boxes.
        You don’t need Excel or CSV. If you already have a CSV, use <strong>Upload CSV file</strong> instead.
      </p>
    </div>

    <!-- Mode tabs -->
    <div class="mb-5 flex flex-wrap gap-2">
      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-lg px-3.5 py-2 text-sm font-medium transition-colors"
        :class="mode === 'easy' ? 'bg-ink text-white' : 'bg-stone-100 text-stone-600 hover:bg-stone-200'"
        @click="switchMode('easy')"
      >
        <Table2 :size="15" /> Easy fill (Simple)
      </button>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-lg px-3.5 py-2 text-sm font-medium transition-colors"
        :class="mode === 'file' ? 'bg-ink text-white' : 'bg-stone-100 text-stone-600 hover:bg-stone-200'"
        @click="switchMode('file')"
      >
        <FileSpreadsheet :size="15" /> Upload CSV file
      </button>
    </div>

    <!-- ── Easy fill ───────────────────────────────────────── -->
    <div v-if="mode === 'easy'" class="space-y-4">
      <div class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
        <p class="font-semibold">How to fill (simple)</p>
        <ol class="mt-1.5 list-decimal space-y-1 pl-4 text-emerald-900/90">
          <li>Enter product name, type, and selling price (required).</li>
          <li>
            Write sizes like
            <code class="rounded bg-white/80 px-1.5 py-0.5 text-xs">S 10, M 8, L 5</code>
            (size then stock). For shoes:
            <code class="rounded bg-white/80 px-1.5 py-0.5 text-xs">7 4, 8 6, 9 3</code>
          </li>
          <li>Photo link is optional — leave blank and upload photos later when you edit.</li>
          <li>Click <strong>Create drafts</strong>. Products will appear as drafts in your list.</li>
        </ol>
      </div>

      <div
        v-for="(r, idx) in rows"
        :key="r.id"
        class="rounded-xl border border-stone-200 bg-white p-4 shadow-sm"
      >
        <div class="mb-3 flex items-center justify-between gap-2">
          <p class="text-sm font-semibold text-ink">Product {{ idx + 1 }}</p>
          <button
            type="button"
            class="inline-flex items-center gap-1 text-xs text-stone-500 hover:text-red-600"
            :disabled="uploading"
            @click="removeRow(r.id)"
          >
            <Trash2 :size="13" /> Remove
          </button>
        </div>

        <div class="grid gap-3 sm:grid-cols-2">
          <div class="sm:col-span-2">
            <label class="label" :for="`t-${r.id}`">Product name <span class="text-red-500">*</span></label>
            <input :id="`t-${r.id}`" v-model="r.title" class="input" placeholder="e.g. Slim Fit Cotton Shirt" />
          </div>

          <div>
            <label class="label" :for="`c-${r.id}`">Type <span class="text-red-500">*</span></label>
            <select :id="`c-${r.id}`" v-model="r.category" class="input">
              <option v-for="c in CATEGORIES" :key="c.value" :value="c.value">{{ c.label }}</option>
            </select>
          </div>

          <div>
            <label class="label" :for="`g-${r.id}`">For</label>
            <select :id="`g-${r.id}`" v-model="r.gender" class="input">
              <option v-for="g in GENDERS" :key="g.value" :value="g.value">{{ g.label }}</option>
            </select>
          </div>

          <div>
            <label class="label" :for="`p-${r.id}`">Selling price (₹) <span class="text-red-500">*</span></label>
            <input :id="`p-${r.id}`" v-model="r.price" class="input" inputmode="decimal" placeholder="1499" />
          </div>

          <div>
            <label class="label" :for="`m-${r.id}`">MRP (₹) <span class="font-normal text-stone-400">optional</span></label>
            <input :id="`m-${r.id}`" v-model="r.mrp" class="input" inputmode="decimal" placeholder="1999" />
          </div>

          <div class="sm:col-span-2">
            <label class="label" :for="`s-${r.id}`">
              Sizes &amp; stock <span class="text-red-500">*</span>
              <span class="ml-1 font-normal text-stone-400">size then number</span>
            </label>
            <input
              :id="`s-${r.id}`"
              v-model="r.sizesText"
              class="input"
              placeholder="S 10, M 8, L 5, XL 3"
            />
          </div>

          <div>
            <label class="label" :for="`b-${r.id}`">Brand <span class="font-normal text-stone-400">optional</span></label>
            <input :id="`b-${r.id}`" v-model="r.brand" class="input" placeholder="Your brand" />
          </div>

          <div>
            <label class="label" :for="`se-${r.id}`">Season</label>
            <select :id="`se-${r.id}`" v-model="r.season" class="input">
              <option v-for="s in SEASONS" :key="s.value" :value="s.value">{{ s.label }}</option>
            </select>
          </div>

          <div class="sm:col-span-2">
            <label class="label" :for="`d-${r.id}`">Description <span class="font-normal text-stone-400">optional</span></label>
            <textarea :id="`d-${r.id}`" v-model="r.description" class="textarea" rows="2" placeholder="Fabric, fit, care…" />
          </div>

          <div class="sm:col-span-2">
            <label class="label" :for="`i-${r.id}`">
              Photo link <span class="font-normal text-stone-400">optional — public image URL</span>
            </label>
            <input :id="`i-${r.id}`" v-model="r.imageUrl" class="input" placeholder="https://…" />
          </div>
        </div>
      </div>

      <button type="button" class="btn-ghost w-full sm:w-auto" :disabled="uploading" @click="addRow">
        <Plus :size="15" /> Add another product
      </button>

      <div v-if="error" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600" role="alert">
        {{ error }}
      </div>

      <div class="flex flex-wrap items-center gap-2 border-t border-stone-100 pt-4">
        <button
          type="button"
          class="btn-primary"
          :disabled="uploading || !filledCount"
          @click="submitEasy"
        >
          <Loader2 v-if="uploading" :size="15" class="animate-spin" />
          <UploadCloud v-else :size="15" />
          {{ uploading ? 'Saving…' : `Create ${filledCount || ''} draft${filledCount === 1 ? '' : 's'}` }}
        </button>
        <button type="button" class="btn-ghost" :disabled="uploading" @click="clear">Reset</button>
      </div>
    </div>

    <!-- ── File upload ─────────────────────────────────────── -->
    <div v-else class="space-y-4">
      <div class="rounded-xl border border-stone-200 bg-white p-4 sm:p-5">
        <p class="text-sm font-semibold text-ink">Already comfortable with CSV / Excel?</p>
        <ol class="mt-2 list-decimal space-y-1.5 pl-5 text-sm text-stone-600">
          <li>Download the template (opens in Excel / Google Sheets).</li>
          <li>One row = one product. Save / download as a <strong>.csv</strong> file.</li>
          <li>Upload it below.</li>
        </ol>
        <a
          :href="TEMPLATE_HREF"
          download="zolido-product-import-template.csv"
          class="btn-ghost btn-sm mt-4 inline-flex"
        >
          <Download :size="15" /> Download template
        </a>
        <p class="mt-3 text-xs text-stone-500">
          Don’t know CSV?
          Switch to
          <button type="button" class="font-medium text-ink underline" @click="switchMode('easy')">
            Easy fill (Simple)
          </button>
          and fill the boxes — no file needed.
        </p>
      </div>

      <div
        class="rounded-2xl border-2 border-dashed bg-white p-6 transition-colors sm:p-8"
        :class="dragging ? 'border-ink bg-stone-50' : 'border-stone-200'"
        @dragover.prevent="dragging = true"
        @dragleave.prevent="dragging = false"
        @drop.prevent="onDrop"
      >
        <div class="flex flex-col items-center text-center">
          <div class="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-stone-100 text-stone-500">
            <UploadCloud :size="22" />
          </div>
          <p class="text-sm font-medium text-ink">Drop CSV here, or choose a file</p>
          <p class="mt-1 text-xs text-stone-500">.csv only · up to 2 MB · max 200 products</p>
          <label class="btn-primary btn-sm mt-4 cursor-pointer">
            <FileSpreadsheet :size="15" /> Choose CSV
            <input type="file" accept=".csv,text/csv" class="hidden" @change="onPick" />
          </label>
          <p class="mt-3 text-xs text-stone-500">{{ fileLabel }}</p>
        </div>

        <div v-if="error" class="mt-4 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-600" role="alert">
          {{ error }}
        </div>

        <div class="mt-5 flex flex-wrap items-center justify-center gap-2">
          <button
            type="button"
            class="btn-primary"
            :disabled="!file || uploading"
            @click="uploadFile"
          >
            <Loader2 v-if="uploading" :size="15" class="animate-spin" />
            <UploadCloud v-else :size="15" />
            {{ uploading ? 'Importing…' : 'Import products' }}
          </button>
          <button v-if="file || result" type="button" class="btn-ghost" :disabled="uploading" @click="clear">
            Clear
          </button>
        </div>
      </div>
    </div>

    <!-- Results -->
    <div v-if="result" class="mt-8">
      <div class="mb-3 flex flex-wrap items-center gap-3 text-sm">
        <span class="font-semibold text-ink">Done</span>
        <span class="text-stone-500">{{ result.total }} products</span>
        <span class="inline-flex items-center gap-1 text-emerald-700">
          <CheckCircle2 :size="14" /> {{ result.created }} created
        </span>
        <span v-if="result.failed" class="inline-flex items-center gap-1 text-red-600">
          <XCircle :size="14" /> {{ result.failed }} failed
        </span>
      </div>

      <div class="overflow-x-auto rounded-xl border border-stone-200 bg-white">
        <table class="table min-w-full">
          <thead>
            <tr>
              <th>#</th>
              <th>Title</th>
              <th>Status</th>
              <th>Next step</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in result.results" :key="r.row">
              <td class="whitespace-nowrap text-stone-500">{{ r.row }}</td>
              <td class="max-w-[14rem] truncate font-medium text-ink">{{ r.title || '—' }}</td>
              <td>
                <span v-if="r.ok" class="badge-green">Draft saved</span>
                <span v-else class="badge-red">Failed</span>
              </td>
              <td class="text-xs text-stone-600">
                <template v-if="r.ok && r.product_id">
                  <RouterLink
                    :to="`/products/${r.product_id}/edit`"
                    class="font-medium text-ink underline hover:opacity-80"
                  >
                    Open &amp; edit
                  </RouterLink>
                  <p v-if="r.warning" class="mt-1 text-amber-700">{{ r.warning }}</p>
                </template>
                <span v-else>{{ r.error || '—' }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="mt-4 flex flex-wrap gap-2">
        <RouterLink to="/products" class="btn-primary btn-sm">View all products</RouterLink>
      </div>
    </div>
  </div>
</template>
