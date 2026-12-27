<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/AppLayout.vue'
import RouteLoader from '@/components/RouteLoader.vue'
import OfflineOverlay from '@/components/OfflineOverlay.vue'
import { setThemeColor } from '@/composables/useThemeColor'

const route = useRoute()
// These routes render without AppLayout (full-page standalone screens)
const bareRoutes = ['login', 'not-found']
const isBare = computed(() => bareRoutes.includes(route.name as string))

onMounted(() => setThemeColor('#ffffff'))
</script>

<template>
  <RouteLoader />
  <OfflineOverlay />

  <template v-if="isBare">
    <RouterView />
  </template>
  <AppLayout v-else>
    <RouterView v-slot="{ Component, route: r }">
      <Transition name="page" mode="out-in">
        <component :is="Component" :key="r.path" />
      </Transition>
    </RouterView>
  </AppLayout>
</template>
