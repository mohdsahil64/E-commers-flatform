<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { admin } from '@/api'
import { extractApiError } from '@zolido/shared'

type HomeSection = { id: string; title: string; visible: boolean; sort_order: number; feed: string; view_all_label: string; view_all_url: string }
const sectionDefaults: HomeSection[] = [
  { id: 'trending-now', title: 'Trending Now', visible: true, sort_order: 1, feed: 'popularity', view_all_label: 'View all', view_all_url: '/search?sort=popularity' },
  { id: 'trending-sellers', title: 'Trending Sellers', visible: true, sort_order: 2, feed: 'seller-popularity', view_all_label: 'View all', view_all_url: '/search?sort=popularity' },
  { id: 'summer-collection', title: 'Summer Collection', visible: true, sort_order: 3, feed: 'summer', view_all_label: 'View all', view_all_url: '/search?season=summer&sort=popularity' },
  { id: 'winter-collection', title: 'Winter Collection', visible: true, sort_order: 4, feed: 'winter', view_all_label: 'View all', view_all_url: '/search?season=winter&sort=popularity' },
]
const sections = ref<HomeSection[]>([])
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const success = ref('')

async function load() {
  const data = await admin.storefrontContent()
  const configured = (data.home?.sections || []) as HomeSection[]
  // New Arrivals remains automatic and is deliberately not editable here.
  const editable = configured.filter(x => x.id !== 'new-arrivals')
  sections.value = sectionDefaults.map((fallback, i) => {
    const found = editable.find(x => x.id === fallback.id)
    return { ...fallback, ...(found || {}), sort_order: found?.sort_order ?? fallback.sort_order }
  }).sort((a,b) => a.sort_order-b.sort_order)
}
function move(index: number, delta: number) {
  const target = index + delta
  if (target < 0 || target >= sections.value.length) return
  const next = [...sections.value]
  ;[next[index], next[target]] = [next[target], next[index]]
  sections.value = next.map((item, i) => ({ ...item, sort_order: i + 1 }))
}
async function save() {
  saving.value = true; error.value = ''; success.value = ''
  try {
    const data = await admin.storefrontContent()
    const automatic = ((data.home?.sections || []) as HomeSection[]).filter(x => x.id === 'new-arrivals')
    const ordered = [...automatic, ...sections.value.map((s, i) => ({ ...s, sort_order: i + 2 }))]
    await admin.updateStorefrontContent({ sections: ordered }, data.footer || {})
    success.value = 'Homepage section settings saved.'
    await load()
  } catch (e) { error.value = extractApiError(e) }
  finally { saving.value = false }
}
onMounted(async () => { try { await load() } catch(e) { error.value = extractApiError(e) } finally { loading.value = false } })
</script>

<template>
  <div>
    <div class="page-header"><div><h1 class="page-title">Homepage Sections Management</h1><p class="mt-1 text-sm text-stone-500">Control the visibility, headings and order of automatic homepage feeds. Products are populated from the catalogue; no manual product upload is needed.</p></div></div>
    <div v-if="loading" class="skeleton h-48 rounded-xl" />
    <template v-else>
      <div class="card mb-4 border-stone-200 bg-stone-50 p-3 text-sm text-stone-600">
        <strong>New Arrivals</strong> is automatic and always uses the newest approved catalogue products. It does not need manual management here.
      </div>
      <div v-for="(section,index) in sections" :key="section.id" class="card mb-3 space-y-3 p-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex min-w-0 items-center gap-2">
            <div class="flex flex-col gap-1">
              <button class="btn-ghost h-7 px-2" :disabled="index===0" aria-label="Move section up" @click="move(index,-1)">↑</button>
              <button class="btn-ghost h-7 px-2" :disabled="index===sections.length-1" aria-label="Move section down" @click="move(index,1)">↓</button>
            </div>
            <div><p class="font-semibold">{{ section.title }}</p><p class="text-xs text-stone-400">{{ section.id==='trending-sellers' ? 'Seller cards derived from the popular products feed' : section.id.includes('collection') ? 'Automatic seasonal catalogue feed' : 'Automatic popular products feed' }}</p></div>
          </div>
          <label class="flex items-center gap-2 text-sm"><input v-model="section.visible" type="checkbox" class="accent-[#7a2945]"> Visible</label>
        </div>
        <div class="grid gap-3 sm:grid-cols-2">
          <label class="text-xs font-medium text-stone-600">Section heading<input v-model="section.title" class="input mt-1" maxlength="60"></label>
          <label v-if="section.id==='trending-now'" class="text-xs font-medium text-stone-600">Product feed<select v-model="section.feed" class="select mt-1"><option value="popularity">Popular products</option><option value="newest">Newest products</option></select></label>
          <label v-else class="text-xs font-medium text-stone-600">Feed source<input :value="section.id==='trending-sellers' ? 'Popular catalogue products grouped by seller' : section.id==='summer-collection' ? 'Products tagged Summer or All seasons' : 'Products tagged Winter or All seasons'" class="input mt-1" disabled></label>
          <label v-if="section.id!=='trending-sellers'" class="text-xs font-medium text-stone-600">View-all label<input v-model="section.view_all_label" class="input mt-1" maxlength="30"></label>
          <label v-if="section.id!=='trending-sellers'" class="text-xs font-medium text-stone-600">View-all destination<input v-model="section.view_all_url" class="input mt-1"></label>
        </div>
      </div>
      <p v-if="error" class="mt-4 text-sm text-red-600">{{ error }}</p><p v-if="success" class="mt-4 text-sm text-emerald-700">{{ success }}</p>
      <div class="mt-5"><button class="btn-primary" :disabled="saving" @click="save">{{ saving?'Saving…':'Save Homepage Sections' }}</button></div>
    </template>
  </div>
</template>
