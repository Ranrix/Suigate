<template>
  <div class="error-page">
    <div class="error-content">
      <img src="@/assets/error/servererror.svg" alt="" class="error-img" />
      <h1 class="error-code">500</h1>
      <p class="error-msg">{{ t('error.server') }}</p>
      <el-button type="primary" @click="reload">{{ t('actions.reload') }}</el-button>
      <el-button @click="goHome">{{ t('actions.backHome') }}</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
const { t } = useI18n({ useScope: 'global' })
const router = useRouter()
const reload = () => window.location.reload()
const goHome = () => router.push('/')
</script>

<style scoped>
.error-page { display: flex; align-items: center; justify-content: center; min-height: 100vh; padding: 32px 20px; color: var(--sui-text-primary); background: var(--sui-bg-canvas); }
.error-content { width: min(100%, 480px); text-align: center; }
.error-img {
  width: 200px;
  max-width: 65vw;
  margin-bottom: 12px;
}
.error-code { font-size: 56px; font-weight: 650; letter-spacing: -.04em; color: var(--sui-danger); margin: 0; }
.error-msg { font-size: 15px; color: var(--sui-text-muted); margin: 12px 0 24px; }
</style>
