<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ArrowDown, ArrowUp, Plus, RefreshCw, Menu } from 'lucide-vue-next'
import type { Gender } from '@zolido/types'
import { api, admin } from '@/api'
import { publicApi } from '@zolido/api-client'
import { extractApiError } from '@zolido/shared'

type HeaderItem = { id: string; label: string; type: string; target: string; visible: boolean; sort_order: number }
const pub = publicApi(api)
const items = ref<HeaderItem[]>([])
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const success = ref('')
const showDepartmentForm = ref(false)
const departmentName = ref('')
const departmentSaving = ref(false)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [nav, departments] = await Promise.all([admin.headerNavigation(), pub.genders()])
    const saved = nav.items || []
    const byTarget = new Map(saved.filter(x => x.type === 'department').map(x => [x.target, x]))
    const departmentItems: HeaderItem[] = (departments as Gender[]).map((d, i) =>
      byTarget.get(d.code) || ({
        id: 'department:' + d.code,
        label: d.name,
        type: 'department',
        target: d.code,
        visible: d.is_active !== false,
        sort_order: i + 1,
      }),
    )
    const fixed = saved.filter(x => x.type !== 'department')
    items.value = [...fixed.filter(x => x.type === 'home'), ...departmentItems, ...fixed.filter(x => x.type !== 'home')]
      .sort((a, b) => a.sort_order - b.sort_order)
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    loading.value = false
  }
}

function move(index: number, direction: number) {
  const next = index + direction
  if (next < 0 || next >= items.value.length) return
  const copy = [...items.value]
  ;[copy[index], copy[next]] = [copy[next], copy[index]]
  items.value = copy
}

async function save() {
  saving.value = true
  error.value = ''
  success.value = ''
  try {
    await admin.updateHeaderNavigation(items.value.map((item, index) => ({ ...item, sort_order: index })))
    success.value = 'Website header settings saved successfully.'
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    saving.value = false
  }
}

async function createDepartment() {
  const name = departmentName.value.trim()
  if (!name) return
  departmentSaving.value = true
  error.value = ''
  try {
    await admin.createDepartment({ name })
    departmentName.value = ''
    showDepartmentForm.value = false
    await load()
    success.value = 'Department added. It is now available in Header Management.'
  } catch (e) {
    error.value = extractApiError(e)
  } finally {
    departmentSaving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="mx-auto max-w-5xl space-y-6">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <p class="text-xs font-semibold uppercase tracking-[0.16em] text-amber-700">Website Management</p>
        <h1 class="mt-1 text-2xl font-bold text-stone-900">Header Management</h1>
        <p class="mt-1 max-w-2xl text-sm text-stone-500">Manage the customer website's top navigation from one place. Edit labels, control visibility and arrange the display order.</p>
      </div>
      <div class="flex gap-2">
        <button class="btn-ghost" type="button" :disabled="loading" @click="load"><RefreshCw :size="14" /> Refresh</button>
        <button class="btn-primary" type="button" @click="showDepartmentForm = !showDepartmentForm"><Plus :size="15" /> Add Department</button>
      </div>
    </div>

    <div v-if="showDepartmentForm" class="rounded-xl border border-stone-200 bg-white p-4">
      <label class="label" for="header-new-department">New department name</label>
      <div class="mt-2 flex flex-wrap gap-2">
        <input id="header-new-department" v-model="departmentName" class="input min-w-[220px] flex-1" placeholder="e.g. Beauty, Accessories" @keyup.enter="createDepartment" />
        <button class="btn-primary" :disabled="departmentSaving || !departmentName.trim()" @click="createDepartment">{{ departmentSaving ? 'Saving…' : 'Save Department' }}</button>
        <button class="btn-ghost" @click="showDepartmentForm = false; departmentName = ''">Cancel</button>
      </div>
    </div>

    <div class="rounded-xl border border-stone-200 bg-white p-4 sm:p-5">
      <div class="mb-4 flex items-center gap-2">
        <Menu :size="18" class="text-amber-700" />
        <div>
          <h2 class="font-semibold text-stone-900">Customer Website Navigation</h2>
          <p class="text-xs text-stone-500">Home, departments and existing collection destinations.</p>
        </div>
      </div>
      <div v-if="loading" class="py-8 text-center text-sm text-stone-500">Loading header settings…</div>
      <div v-else-if="!items.length" class="rounded-lg border border-dashed border-stone-300 p-8 text-center text-sm text-stone-500">No navigation items are configured.</div>
      <div v-else class="space-y-2">
        <div v-for="(item, index) in items" :key="item.id" class="flex flex-wrap items-center gap-3 rounded-lg border border-stone-200 p-3">
          <div class="flex flex-col gap-1">
            <button class="btn-ghost btn-sm" :disabled="index === 0" aria-label="Move up" @click="move(index, -1)"><ArrowUp :size="14" /></button>
            <button class="btn-ghost btn-sm" :disabled="index === items.length - 1" aria-label="Move down" @click="move(index, 1)"><ArrowDown :size="14" /></button>
          </div>
          <div class="min-w-0 flex-1">
            <label class="label">Navigation label</label>
            <input v-model="item.label" class="input" :aria-label="'Label for ' + item.target" />
            <p class="mt-1 text-xs text-stone-500">{{ item.type === 'department' ? 'Department · ' + item.target : item.type === 'collection' ? 'Collection · ' + item.target : item.type === 'collections' ? 'Collections page' : item.type === 'home' ? 'Customer homepage' : 'Existing destination · ' + item.target }}</p>
          </div>
          <label class="flex min-w-24 items-center gap-2 text-sm text-stone-700">
            <input v-model="item.visible" type="checkbox" class="h-4 w-4 accent-stone-900" />
            Visible
          </label>
        </div>
      </div>
      <p v-if="error" class="mt-4 rounded-lg bg-red-50 p-3 text-sm text-red-700">{{ error }}</p>
      <p v-if="success" class="mt-4 rounded-lg bg-emerald-50 p-3 text-sm text-emerald-700">{{ success }}</p>
      <div class="mt-5 flex justify-end">
        <button class="btn-primary" :disabled="loading || saving || !items.length" @click="save">{{ saving ? 'Saving…' : 'Save Header Settings' }}</button>
      </div>
    </div>
  </div>
</template>
