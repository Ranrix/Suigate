<template>
  <div class="login-page">
    <!-- 左侧品牌与标语区 -->
    <div class="login-left">
      <div class="brand">
        <div class="logo">
          <img src="/icons.png" :alt="t('layout.logoAlt', { appName: appLongName })" />
        </div>
        <div class="brand-text">
          <div class="brand-name">{{ appLongName }}</div>
          <div class="brand-sub">{{ t('auth.brandSubtitle') }}</div>
        </div>
      </div>

      <div class="slogan">
        <div class="slogan-badge">
          <span class="pulse-dot"></span>
          <span>{{ t('auth.badge') }}</span>
        </div>
        <h2>
          {{ t('auth.welcome') }}
          <el-tag type="info" size="small" effect="plain" class="ver-tag">
            v{{ appVersion }}
          </el-tag>
        </h2>
        <p>{{ t('auth.intro') }}</p>
        <div class="platform-flow" :aria-label="t('auth.platformLabel')">
          <div class="flow-step">
            <span class="flow-index">{{ t('auth.flow.ingress.step') }}</span>
            <strong>{{ t('auth.flow.ingress.title') }}</strong>
            <small>{{ t('auth.flow.ingress.description') }}</small>
          </div>
          <div class="flow-step">
            <span class="flow-index">{{ t('auth.flow.routing.step') }}</span>
            <strong>{{ t('auth.flow.routing.title') }}</strong>
            <small>{{ t('auth.flow.routing.description') }}</small>
          </div>
          <div class="flow-step">
            <span class="flow-index">{{ t('auth.flow.governance.step') }}</span>
            <strong>{{ t('auth.flow.governance.title') }}</strong>
            <small>{{ t('auth.flow.governance.description') }}</small>
          </div>
        </div>
      </div>

      <div class="left-footer">
        <span>© {{ new Date().getFullYear() }} {{ appLongName }}</span>
      </div>
    </div>

    <!-- 右侧登录区 -->
    <div class="login-right">
      <div class="form-card">
        <div class="card-header">
          <div class="form-title">{{ t('auth.form.title') }}</div>
          <div class="form-sub">{{ t('auth.form.subtitle') }}</div>
        </div>

        <el-form label-position="top" @submit.prevent>
          <el-form-item>
            <el-input
              v-model="form.username"
              :placeholder="t('auth.form.usernamePlaceholder')"
              size="large"
              :prefix-icon="User"
            />
          </el-form-item>
          <el-form-item>
            <el-input
              v-model="form.password"
              :placeholder="t('auth.form.passwordPlaceholder')"
              show-password
              size="large"
              :prefix-icon="Lock"
            />
          </el-form-item>
          <el-form-item>
            <div class="captcha-row">
              <el-input
                v-model="form.captchaCode"
                :placeholder="t('auth.form.captchaPlaceholder')"
                maxlength="10"
                autocomplete="off"
                @keyup.enter="handleLogin"
              />
              <button
                class="captcha-image"
                type="button"
                :aria-label="t('auth.form.captchaRefresh')"
                :title="t('auth.form.captchaRefresh')"
                :disabled="captchaLoading"
                @click="fetchCaptcha"
              >
                <img v-if="captchaImg" :src="captchaImg" alt="" />
                <span v-else>{{ captchaLoading ? t('auth.form.captchaLoading') : t('auth.form.captchaRefresh') }}</span>
              </button>
            </div>
          </el-form-item>

          <div class="options">
            <el-checkbox v-model="rememberMe">{{ t('auth.form.remember') }}</el-checkbox>
            <span class="forget" @click="ForgotPassword">{{ t('auth.form.forgot') }}</span>
          </div>

          <el-button
            class="login-btn"
            type="primary"
            size="large"
            :loading="loading"
            native-type="submit"
            @click="handleLogin"
          >
            {{ loading ? t('auth.form.submitting') : t('auth.form.submit') }}
            <el-icon class="el-icon--right"><ArrowRight /></el-icon>
          </el-button>
        </el-form>

        <div class="card-footer">
          <span class="security-tip">
            <span class="dot"></span> {{ t('auth.form.encrypted') }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { User, Lock, ArrowRight } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'
import { getCaptcha, login, setMenus, setPermissions } from '../../composables/api/auth'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n({ useScope: 'global' })
const appVersion = __APP_VERSION__
const appLongName = __APP_LONGNAME__
const auth = useAuthStore()
const router = useRouter()
const rememberMe = ref(false)
const form = reactive({
  username: '',
  password: '',
  captchaCode: '',
})
const loading = ref(false)
const captchaId = ref('')
const captchaImg = ref('')
const captchaLoading = ref(false)

const fetchCaptcha = async () => {
  captchaLoading.value = true
  form.captchaCode = ''
  try {
    const { data } = await getCaptcha()
    captchaId.value = data.captchaId
    captchaImg.value = data.captchaImg
  } catch {
    captchaId.value = ''
    captchaImg.value = ''
  } finally {
    captchaLoading.value = false
  }
}

const handleLogin = async () => {
  if (!form.username || !form.password || !form.captchaCode.trim()) {
    ElMessage.warning(t('auth.form.validationRequired'))
    return
  }

  if (rememberMe.value) {
    localStorage.setItem(
      'rememberedUser',
      JSON.stringify({
        username: form.username,
      })
    )
  } else {
    localStorage.removeItem('rememberedUser')
  }

  loading.value = true
  try {
    const { code, msg, data } = await login({
      username: form.username,
      password: form.password,
      captchaId: captchaId.value,
      captchaCode: form.captchaCode.trim(),
    })

    if (code === 200) {
      localStorage.setItem('token', data.token)
      localStorage.setItem(
        'userInfo',
        JSON.stringify({
          id: data.id,
          name: data.name,
          avatar: data.avatar,
          nickname: data.nickname,
          rolecode: data.rolecode,
        })
      )
      setMenus(data.menus)
      setPermissions(data.permissions)

      auth.setLoginData(data.token, data.menus, data.permissions, {
        id: data.id,
        name: data.name,
        nickname: data.nickname,
        avatar: data.avatar,
        rolecode: data.rolecode,
      }, data.must_change_password)

      ElMessage.success(t('auth.form.success'))
      await router.push('/dashboard')
    } else {
      ElMessage.error(msg || t('auth.form.failed'))
    }
  } catch (err) {
    // 错误已由全局拦截器处理
    await fetchCaptcha()
  } finally {
    loading.value = false
  }
}

const ForgotPassword = () => {
  ElMessage.info(t('auth.form.forgotMessage'))
}

onMounted(() => {
  const saved = localStorage.getItem('rememberedUser')
  if (saved) {
    try {
      const { username } = JSON.parse(saved) as { username?: unknown }
      if (typeof username === 'string' && username.trim()) {
        form.username = username
        rememberMe.value = true
        localStorage.setItem('rememberedUser', JSON.stringify({ username }))
      } else {
        localStorage.removeItem('rememberedUser')
      }
    } catch {
      localStorage.removeItem('rememberedUser')
    }
  }
  fetchCaptcha()
})

</script>

<style scoped>
/* 登录页直接使用全局 Light/Dark semantic tokens。 */
.login-page {
  --lp-bg: var(--sui-bg-canvas);
  --lp-card-bg: var(--sui-bg-surface);
  --lp-card-border: var(--sui-border);
  --lp-card-shadow: var(--sui-shadow-dialog);
  --lp-card-title: var(--sui-text-primary);
  --lp-card-sub: var(--sui-text-muted);
  --lp-input-bg: var(--sui-bg-surface);
  --lp-input-border: var(--sui-border-strong);
  --lp-input-border-hover: var(--sui-primary);
  --lp-input-focus: var(--sui-primary);
  --lp-input-icon: var(--sui-text-muted);
  --lp-forget: var(--sui-primary);
  --lp-forget-hover: var(--sui-primary-hover);
  --lp-btn-bg: var(--sui-primary);
  --lp-btn-bg-hover: var(--sui-primary-hover);
  --lp-checkbox-label: var(--sui-text-secondary);
  --lp-footer-border: var(--sui-border);
  --lp-footer-text: var(--sui-text-muted);
}

/* 登录布局延续控制台的克制表面和清晰分区。 */
.login-page {
  position: relative;
  display: flex;
  width: 100%;
  height: 100vh;
  overflow: hidden;
  background: var(--lp-bg);
  color: var(--sui-text-primary);
}

/* ── 左侧品牌区（透明背景，直接悬浮在气泡之上） ── */
.login-left {
  flex: 1;
  position: relative;
  z-index: 0;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  min-width: 0;
  overflow: hidden;
  padding: clamp(28px, 4vw, 56px) clamp(28px, 4.5vw, 76px);
  border-right: 1px solid var(--sui-border);
  background: var(--sui-bg-subtle);
}

.login-left::before {
  position: absolute;
  z-index: -1;
  inset: 0;
  background-image:
    radial-gradient(ellipse at 72% 48%, color-mix(in srgb, var(--sui-primary) 9%, transparent), transparent 48%),
    linear-gradient(color-mix(in srgb, var(--sui-border-strong) 20%, transparent) 1px, transparent 1px),
    linear-gradient(90deg, color-mix(in srgb, var(--sui-border-strong) 20%, transparent) 1px, transparent 1px);
  background-size: auto, 48px 48px, 48px 48px;
  content: '';
  mask-image: linear-gradient(110deg, #000 12%, rgb(0 0 0 / 24%) 85%, transparent);
  pointer-events: none;
}

.brand,
.slogan,
.left-footer {
  position: relative;
  z-index: 1;
}

.brand {
  display: flex;
  align-items: center;
  gap: 14px;
}
.logo {
  width: 46px;
  height: 46px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  /* background: rgba(255, 255, 255, 0.04); */
  /* border: 1px solid rgba(255, 255, 255, 0.08); */
}
.logo img {
  width: 42px;
  border-radius: 8px;
}
.brand-name {
  font-size: 18px;
  font-weight: 600;
  color: var(--lp-card-title);
  letter-spacing: 0.3px;
}
.brand-sub {
  margin-top: 2px;
  font-size: 12px;
  color: var(--lp-card-sub);
}

.slogan {
  max-width: 650px;
}
.slogan-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 5px 12px;
  border-radius: 20px;
  background: rgba(99, 102, 241, 0.12);
  border: 1px solid rgba(129, 140, 248, 0.24);
  color: #a5b4fc;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 1px;
  margin-bottom: 18px;
}
.pulse-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #38bdf8;
  box-shadow: 0 0 8px #38bdf8;
}
.slogan h2 {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 32px;
  font-weight: 600;
  color: var(--lp-card-title);
  margin-bottom: 14px;
}
.ver-tag {
  background: rgba(255, 255, 255, 0.06);
  border-color: rgba(255, 255, 255, 0.14);
  color: #a5b4fc;
}
.slogan p {
  font-size: 15px;
  color: var(--lp-card-sub);
  line-height: 1.8;
}

.platform-flow {
  display: grid;
  max-width: 650px;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: clamp(12px, 2vw, 28px);
  margin-top: clamp(30px, 5vh, 56px);
}

.flow-step {
  display: flex;
  min-width: 0;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  padding-left: 13px;
  border-left: 2px solid var(--sui-primary);
}

.flow-index {
  color: var(--sui-text-muted);
  font-size: 9px;
  font-weight: 650;
  letter-spacing: .08em;
}

.flow-step strong {
  color: var(--sui-text-primary);
  font-size: 14px;
  font-weight: 600;
}

.flow-step small {
  color: var(--sui-text-muted);
  font-size: 11px;
  line-height: 1.5;
}

.left-footer {
  font-size: 12px;
  color: var(--lp-footer-text);
}

/* ── 右侧悬浮玻璃卡片登录区（往左侧内收一些） ── */
.login-right {
  flex: 0 0 540px; /* 稍微加宽右侧容器占位，或者直接让表单居中靠左 */
  position: relative;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: flex-start; /* 改为靠左，让卡片整体向左偏移 */
  padding: 40px 80px 40px 40px; /* 增大左侧内距（原本是 24px），让表单往左移 */
}

.form-card {
  width: 100%;
  max-width: 390px;
  padding: 38px 34px 30px;
  border-radius: var(--sui-radius-dialog);
  background: var(--lp-card-bg);
  border: 1px solid var(--lp-card-border);
  box-shadow: var(--lp-card-shadow);
}

.card-header {
  margin-bottom: 28px;
}
.form-title {
  font-size: 24px;
  font-weight: 600;
  color: var(--lp-card-title);
  margin-bottom: 8px;
}
.form-sub {
  font-size: 13px;
  color: var(--lp-card-sub);
}

/* Element Plus 输入框样式优化 */
:deep(.el-form-item) {
  margin-bottom: 20px;
}
:deep(.el-input__wrapper) {
  height: 44px;
  border-radius: var(--sui-radius-control);
  background: var(--lp-input-bg);
  box-shadow: none !important;
  border: 1px solid var(--lp-input-border);
  transition: border-color 0.2s, box-shadow 0.2s, background-color 0.2s;
}
:deep(.el-input__wrapper:hover) {
  border-color: var(--lp-input-border-hover);
}
:deep(.el-input__wrapper.is-focus) {
  border-color: var(--lp-input-focus);
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.18) !important;
}
:deep(.el-input__prefix-icon) {
  color: var(--lp-input-icon);
}
:deep(.el-input__inner) {
  color: var(--lp-card-title);
  background: transparent;
}

.captcha-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
}

.captcha-row :deep(.el-input) {
  min-width: 0;
  flex: 1;
}

.captcha-image {
  display: inline-flex;
  width: 124px;
  height: 44px;
  flex: 0 0 124px;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  padding: 0;
  border: 1px solid var(--lp-input-border);
  border-radius: var(--sui-radius-control);
  color: var(--lp-card-sub);
  background: var(--lp-card-bg);
  font-size: 12px;
  cursor: pointer;
}

.captcha-image:disabled {
  cursor: wait;
  opacity: 0.7;
}

.captcha-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

:deep(.el-checkbox__label) {
  color: var(--lp-checkbox-label);
}

.options {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 4px 0 24px;
  font-size: 14px;
}
.forget {
  color: var(--lp-forget);
  cursor: pointer;
  font-size: 13px;
  transition: color 0.15s;
}
.forget:hover {
  color: var(--lp-forget-hover);
}

.login-btn {
  width: 100%;
  height: 44px;
  border-radius: var(--sui-radius-control);
  border: none;
  font-size: 15px;
  font-weight: 500;
  background: var(--lp-btn-bg);
  box-shadow: 0 8px 20px rgba(79, 82, 212, 0.32);
  transition: all 0.2s ease;
}
.login-btn:hover {
  background: var(--lp-btn-bg-hover) !important;
  transform: translateY(-1px);
  box-shadow: 0 10px 24px rgba(79, 82, 212, 0.42);
}

.card-footer {
  margin-top: 24px;
  padding-top: 16px;
  border-top: 1px solid var(--lp-footer-border);
  text-align: center;
}
.security-tip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--lp-footer-text);
}
.security-tip .dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #34d399;
  box-shadow: 0 0 6px rgba(52, 211, 153, 0.6);
}

/* ── 响应式适配 ── */
@media (max-width: 900px) {
  .login-left {
    display: none;
  }
  .login-right {
    flex: 1;
    padding: 24px 20px;
  }
}
</style>
