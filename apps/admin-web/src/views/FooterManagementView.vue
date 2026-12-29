<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { admin } from '@/api'
import { extractApiError } from '@zolido/shared'

type FooterLink = { label: string; url: string }
type FooterGroup = { id: string; title: string; links: FooterLink[] }
const tagline = ref('')
const groups = ref<FooterGroup[]>([])
const bottomLinks = ref<FooterLink[]>([])
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const success = ref('')

async function load() {
  const data = await admin.storefrontContent()
  tagline.value = data.footer?.tagline || ''
  groups.value = (data.footer?.groups || []).map((g: FooterGroup) => ({...g, links: (g.links || []).map(x => ({...x}))}))
  bottomLinks.value = (data.footer?.bottom_links || []).map((x: FooterLink) => ({...x}))
}
function addFooterLink(group: FooterGroup) { group.links.push({label:'',url:''}) }
function removeFooterLink(group: FooterGroup, index: number) { group.links.splice(index,1) }
function addBottomLink() { bottomLinks.value.push({label:'',url:''}) }
function removeBottomLink(index: number) { bottomLinks.value.splice(index,1) }
async function save() {
  saving.value = true; error.value = ''; success.value = ''
  try {
    const data = await admin.storefrontContent()
    await admin.updateStorefrontContent(data.home || {sections:[]}, {tagline:tagline.value,groups:groups.value,bottom_links:bottomLinks.value})
    success.value = 'Footer settings saved successfully.'
    await load()
  } catch (e) { error.value = extractApiError(e) }
  finally { saving.value = false }
}
onMounted(async () => { try { await load() } catch(e) { error.value = extractApiError(e) } finally { loading.value = false } })
</script>

<template>
  <div>
    <div class="page-header"><div><h1 class="page-title">Footer Management</h1><p class="mt-1 text-sm text-stone-500">Manage the customer website footer tagline, columns and links.</p></div></div>
    <div v-if="loading" class="skeleton h-48 rounded-xl" />
    <template v-else>
      <label class="mb-5 block text-xs font-medium text-stone-600">Footer brand tagline<textarea v-model="tagline" class="textarea mt-1" rows="2" maxlength="240"/></label>
      <div v-for="group in groups" :key="group.id" class="card mb-4 space-y-3 p-4">
        <label class="block text-xs font-medium text-stone-600">Column heading<input v-model="group.title" class="input mt-1"></label>
        <div v-for="(link,index) in group.links" :key="index" class="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
          <input v-model="link.label" class="input" aria-label="Link label" placeholder="Link label">
          <input v-model="link.url" class="input" aria-label="Link URL" placeholder="/page or https://...">
          <button class="btn-ghost btn-sm text-red-600" @click="removeFooterLink(group,index)">Remove</button>
        </div>
        <button class="btn-ghost btn-sm" @click="addFooterLink(group)">Add link</button>
      </div>
      <div class="card space-y-3 p-4"><h3 class="font-semibold">Bottom footer links</h3>
        <div v-for="(link,index) in bottomLinks" :key="index" class="grid gap-2 sm:grid-cols-[1fr_1fr_auto]">
          <input v-model="link.label" class="input" placeholder="Link label">
          <input v-model="link.url" class="input" placeholder="/page or https://...">
          <button class="btn-ghost btn-sm text-red-600" @click="removeBottomLink(index)">Remove</button>
        </div>
        <button class="btn-ghost btn-sm" @click="addBottomLink">Add bottom link</button>
      </div>
      <p v-if="error" class="mt-4 text-sm text-red-600">{{ error }}</p><p v-if="success" class="mt-4 text-sm text-emerald-700">{{ success }}</p>
      <div class="mt-5"><button class="btn-primary" :disabled="saving" @click="save">{{ saving?'Saving…':'Save Footer Settings' }}</button></div>
    </template>
  </div>
</template>
