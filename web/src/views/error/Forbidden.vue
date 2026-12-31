<template>
  <div class="error-page">
    <div class="error-content">
      <img src="@/assets/error/403.svg" alt="" class="error-img" />
      <h1 class="error-code">{{ code }}</h1>
      <p class="error-msg">{{ message }}</p>
      <el-button type="primary" @click="goHome">{{ t('actions.backHome') }}</el-button>
      <el-button v-if="code === 401" @click="relogin">{{ t('actions.relogin') }}</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'

const props = defineProps<{ code?: number }>()
const router = useRouter()
const authStore = useAuthStore()

const { t } = useI18n({ useScope: 'global' })
const code = props.code ?? 403
const message = computed(() => code === 401 ? t('error.unauthorized') : t('error.forbidden'))

const goHome = () => router.push('/')
const relogin = () => {
  authStore.logout()
  router.push('/account')
}
</script>

<style scoped>
.error-page { display: flex; align-items: center; justify-content: center; min-height: 100vh; padding: 32px 20px; color: var(--sui-text-primary); background: var(--sui-bg-canvas); }
.error-content { width: min(100%, 480px); text-align: center; }
.error-img {
  width: 200px;
  max-width: 65vw;
  margin-bottom: 12px;
}
.error-code { font-size: 56px; font-weight: 650; letter-spacing: -.04em; color: var(--sui-text-primary); margin: 0; }
.error-msg { font-size: 15px; color: var(--sui-text-muted); margin: 12px 0 24px; }
</style>
