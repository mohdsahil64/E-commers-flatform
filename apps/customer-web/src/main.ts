import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { initSentry } from '@zolido/shared'
import App from './App.vue'
import { router } from './router'
import './style.css'

const app = createApp(App)
app.use(createPinia())
app.use(router)

initSentry({
  app,
  router,
  portal: 'customer',
  dsn: import.meta.env.VITE_SENTRY_DSN,
  environment: import.meta.env.VITE_APP_ENV || import.meta.env.MODE,
})

app.mount('#app')
