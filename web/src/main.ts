import { createApp } from 'vue'
import './style.css'
import App from './App.vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import './style/design-tokens.css'
import './style/list-page.css'
import './style/dashboard-tokens.css'
import i18n from './i18n'
import router from './router/index'
import { setupPermissionDirective } from '@/composables/directives/permission'

const pinia = createPinia()
// createApp(App).use(ElementPlus).use(pinia).use(router).mount('#app')
const app = createApp(App)
app.use(pinia)
app.use(router)
app.use(i18n)
app.use(ElementPlus)
setupPermissionDirective(app)  // ← 单独传 app 进去

// 临时调试用，调完记得删掉
if (import.meta.env.DEV) {
  ;(window as any).__router__ = router
  ;(window as any).__pinia__ = pinia
}
app.config.errorHandler = (err, instance, info) => {
  console.error('全局错误捕获:', err, info)
  // 可选：上报到日志服务
  router.push('/500')
}

app.mount('#app')
