<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import DeskLayout from '@/components/DeskLayout.vue'
import RouteLoader from '@/components/RouteLoader.vue'
import OfflineOverlay from '@/components/OfflineOverlay.vue'
import { setThemeColor } from '@/composables/useThemeColor'

const route = useRoute()
const AUTH_PAGES = new Set(['login', 'register', 'forgot-password', 'reset-password'])
const bare = computed(() => AUTH_PAGES.has(String(route.name)) || route.name === 'not-found')

onMounted(() => setThemeColor('#fafafa'))
</script>

<template>
  <RouteLoader />
  <OfflineOverlay />

  <RouterView v-if="bare" />
  <DeskLayout v-else>
    <RouterView v-slot="{ Component, route: r }">
      <Transition name="page" mode="out-in">
        <component :is="Component" :key="r.path" />
      </Transition>
    </RouterView>
  </DeskLayout>
</template>
