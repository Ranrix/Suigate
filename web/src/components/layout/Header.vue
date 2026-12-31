<template>
  <header class="header">
    <div class="header-context">
      <el-tooltip :content="navigationLabel" placement="bottom">
        <el-button
          class="navigation-toggle"
          text
          circle
          :aria-label="navigationLabel"
          @click="emit('toggle-collapse')"
        >
          <el-icon><component :is="mobile ? Fold : collapse ? Expand : Fold" /></el-icon>
        </el-button>
      </el-tooltip>
      <nav class="breadcrumbs" :aria-label="t('layout.currentLocation')">
        <span v-if="currentMenu?.parent" class="breadcrumb-parent">{{ parentTitle }}</span>
        <span v-if="currentMenu?.parent" class="breadcrumb-separator" aria-hidden="true">/</span>
        <span class="breadcrumb-current" aria-current="page">{{ pageTitle }}</span>
      </nav>
    </div>

    <div class="header-actions">
      <el-tooltip :content="themeToggleLabel" placement="bottom">
        <el-button
          class="header-icon-button"
          text
          circle
          :aria-label="themeToggleLabel"
          @click="themeStore.toggleDark()"
        >
          <el-icon><Moon v-if="!themeStore.isDark" /><Sunny v-else /></el-icon>
        </el-button>
      </el-tooltip>

      <el-dropdown trigger="click" @command="handleLocaleCommand">
        <button class="language-trigger" type="button" :title="languageTooltip" :aria-label="languageTooltip">
          <svg class="language-icon" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="1.7" />
            <path d="M3.5 12h17M12 3c2.2 2.45 3.3 5.45 3.3 9S14.2 18.55 12 21M12 3C9.8 5.45 8.7 8.45 8.7 12s1.1 6.55 3.3 9" stroke="currentColor" stroke-width="1.4" />
          </svg>
          <span class="language-code">{{ shortLanguageLabel }}</span>
        </button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item command="zh-CN" :disabled="locale === 'zh-CN'">
              {{ t('layout.language.zhCN') }}
            </el-dropdown-item>
            <el-dropdown-item command="en-US" :disabled="locale === 'en-US'">
              {{ t('layout.language.enUS') }}
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>

      <el-dropdown trigger="click">
        <button class="user-info" type="button" :aria-label="t('layout.account.openMenu')">
          <el-avatar
            size="small"
            :src="auth.userInfo?.avatar || defaultAvatar"
            class="user-avatar"
          />
          <span class="username">{{ auth.userInfo?.nickname || t('layout.account.defaultUser') }}</span>
          <el-icon class="user-chevron"><ArrowDown /></el-icon>
        </button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item disabled>{{ t('layout.account.userId', { id: auth.userInfo?.id ?? '—' }) }}</el-dropdown-item>
            <el-dropdown-item divided @click="openAvatarDialog">{{ t('layout.account.profile') }}</el-dropdown-item>
            <el-dropdown-item @click="openChangePassword">{{ t('layout.account.changePassword') }}</el-dropdown-item>
            <el-dropdown-item divided @click="handleLogout">{{ t('layout.account.logout') }}</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </header>

  <el-dialog
    v-model="pwdDialogVisible"
    :title="t('layout.password.title')"
    width="520px"
    :close-on-click-modal="!forcePasswordChange"
    :close-on-press-escape="!forcePasswordChange"
    :show-close="!forcePasswordChange"
    @closed="resetPwdForm"
  >
    <el-form ref="pwdFormRef" :model="pwdForm" :rules="pwdRules" label-width="130px" status-icon>
      <el-form-item :label="t('layout.password.current')" prop="old_password">
        <el-input v-model="pwdForm.old_password" type="password" :placeholder="t('layout.password.currentPlaceholder')" show-password
          autocomplete="current-password" />
      </el-form-item>
      <el-form-item :label="t('layout.password.new')" prop="new_password">
        <el-input v-model="pwdForm.new_password" type="password" :placeholder="t('layout.password.newPlaceholder')" show-password
          autocomplete="new-password" />
      </el-form-item>
      <el-form-item :label="t('layout.password.confirm')" prop="confirm_password">
        <el-input v-model="pwdForm.confirm_password" type="password" :placeholder="t('layout.password.confirmPlaceholder')" show-password
          autocomplete="new-password" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button v-if="!forcePasswordChange" :icon="Close" @click="pwdDialogVisible = false">{{ t('actions.cancel') }}</el-button>
      <el-button type="primary" :icon="Check" :loading="pwdSubmitting" @click="submitChangePassword">
        {{ t('layout.password.submit') }}
      </el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="avatarDialogVisible" :title="t('layout.avatar.title')" width="480px" :close-on-click-modal="false">
    <div class="avatar-grid">
      <div v-for="(url, index) in avatarOptions" :key="index" class="avatar-option"
        :class="{ active: selectedAvatar === url }" @click="selectedAvatar = url">
        <el-avatar :size="48" :src="url" style="border-radius: 8px;" />
        <el-icon v-if="selectedAvatar === url" class="check-icon">
          <Check />
        </el-icon>
      </div>
    </div>
    <template #footer>
      <el-button :icon="Close" @click="avatarDialogVisible = false">{{ t('actions.cancel') }}</el-button>
      <el-button type="primary" :icon="Check" :loading="avatarSubmitting" @click="submitAvatar">
        {{ t('actions.save') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { ArrowDown, Check, Close, Expand, Fold, Moon, Sunny } from '@element-plus/icons-vue'
import { changePassword, logout } from '../../composables/api/auth'
import { useAuthStore } from '@/stores/auth'
import { updateAvatar } from '@/composables/api/user'
import { useThemeStore } from '@/stores/theme'
import { useRoute } from 'vue-router'
import { SUPPORTED_LOCALES, setLocale, type AppLocale } from '@/i18n'
import { translateMenuTitle } from '@/composables/utils/menuI18n'

const { t, locale } = useI18n({ useScope: 'global' })
const themeStore = useThemeStore()
const auth = useAuthStore()
const forcePasswordChange = computed(() => auth.mustChangePassword)
const route = useRoute()
const props = defineProps<{ collapse: boolean; mobile?: boolean }>()
const defaultAvatar = '/avatars/personas-Felix.svg'

const routeTitleKeys: Record<string, string> = {
  Dashboard: 'nav.dashboard',
  Usage: 'nav.usage',
  Providers: 'nav.providers',
  Models: 'nav.models',
  ModelPrices: 'nav.modelPrices',
  ModelPlayground: 'nav.playground',
  User: 'nav.user',
  Role: 'nav.role',
  Menu: 'nav.menu',
  Tenant: 'nav.tenant',
  ApiKey: 'nav.apiKey',
}
const pathTitleKeys: Record<string, string> = {
  '/dashboard': 'nav.dashboard',
  '/usage': 'nav.usage',
  '/providers': 'nav.providers',
  '/models': 'nav.models',
  '/model-prices': 'nav.modelPrices',
  '/playground': 'nav.playground',
  '/user': 'nav.user',
  '/role': 'nav.role',
  '/menu': 'nav.menu',
  '/tenant': 'nav.tenant',
  '/api-key': 'nav.apiKey',
}

function findCurrentMenu(path: string) {
  for (const menu of auth.menus) {
    const child = menu.children?.find(item => item.path === path)
    if (child) return { item: child, parent: menu }
  }
  for (const menu of auth.menus) {
    if (menu.path === path) return { item: menu, parent: null }
  }
  return null
}

const currentMenu = computed(() => findCurrentMenu(route.path))
const parentTitle = computed(() => translateMenuTitle(t, currentMenu.value?.parent))
const pageTitle = computed(() => {
  const name = String(route.name ?? '')
  const knownKey = routeTitleKeys[name] ?? pathTitleKeys[route.path]
  if (knownKey) return t(knownKey)
  if (currentMenu.value?.item) {
    return translateMenuTitle(t, currentMenu.value.item)
  }
  const routeTitle = route.meta.title
  if (typeof routeTitle === 'string' && routeTitle) {
    return translateMenuTitle(t, { title: routeTitle, name, path: route.path })
  }
  return name
})
watch(pageTitle, (title) => {
  document.title = title ? `${title} · ${__APP_NAME__}` : __APP_NAME__
}, { immediate: true })

const navigationLabel = computed(() => props.mobile
  ? t('layout.openNavigation')
  : props.collapse ? t('layout.expandNavigation') : t('layout.collapseNavigation'))

const themeToggleLabel = computed(() => themeStore.isDark
  ? t('layout.theme.light')
  : t('layout.theme.dark'))

const currentLanguageName = computed(() => locale.value === 'en-US'
  ? t('layout.language.enUS')
  : t('layout.language.zhCN'))
const shortLanguageLabel = computed(() => locale.value === 'en-US'
  ? t('layout.language.shortEnUS')
  : t('layout.language.shortZhCN'))
const languageTooltip = computed(() => `${t('layout.language.switchTo')} · ${t('layout.language.current', { language: currentLanguageName.value })}`)

function handleLocaleCommand(command: string) {
  if ((SUPPORTED_LOCALES as readonly string[]).includes(command)) {
    setLocale(command as AppLocale)
  }
}

const handleLogout = () => {
  logout()
}

const pwdDialogVisible = ref(false)
const pwdSubmitting = ref(false)
const pwdFormRef = ref<FormInstance>()
watch(forcePasswordChange, (required) => {
  if (required) pwdDialogVisible.value = true
}, { immediate: true })

const pwdForm = reactive({
  old_password: '',
  new_password: '',
  confirm_password: '',
})
const validateConfirmPwd = (_rule: unknown, value: string, callback: (e?: Error) => void) => {
  if (value === '') {
    callback(new Error(t('layout.password.validation.confirmRequired')))
  } else if (value !== pwdForm.new_password) {
    callback(new Error(t('layout.password.validation.mismatch')))
  } else {
    callback()
  }
}

const pwdRules = computed<FormRules>(() => ({
  old_password: [{ required: true, message: t('layout.password.validation.currentRequired'), trigger: 'blur' }],
  new_password: [
    { required: true, message: t('layout.password.validation.newRequired'), trigger: 'blur' },
    { min: 6, message: t('layout.password.validation.newMin'), trigger: 'blur' },
  ],
  confirm_password: [{ required: true, validator: validateConfirmPwd, trigger: 'blur' }],
}))

const openChangePassword = () => {
  pwdDialogVisible.value = true
}

const resetPwdForm = () => {
  pwdForm.old_password = ''
  pwdForm.new_password = ''
  pwdForm.confirm_password = ''
  pwdFormRef.value?.clearValidate()
}

const submitChangePassword = async () => {
  const valid = await pwdFormRef.value?.validate().catch(() => false)
  if (!valid) return

  pwdSubmitting.value = true
  try {
    await changePassword({
      old_password: pwdForm.old_password,
      new_password: pwdForm.new_password,
    })
    auth.clearPasswordChangeRequired()
    ElMessage.success(t('layout.password.success'))
    pwdDialogVisible.value = false
    setTimeout(() => logout(), 1000)
  } catch {
    // Errors are reported by the shared request interceptor.
  } finally {
    pwdSubmitting.value = false
  }
}

const avatarDialogVisible = ref(false)
const avatarSubmitting = ref(false)
const selectedAvatar = ref('')

const avatarOptions = [
  '/avatars/adventurer-Felix.svg',
  '/avatars/adventurer-Aneka.svg',
  '/avatars/adventurer-Luna.svg',
  '/avatars/adventurer-Oscar.svg',
  '/avatars/adventurer-Nova.svg',
  '/avatars/adventurer-Kai.svg',
  '/avatars/adventurer-Rin.svg',
  '/avatars/avataaars-Coco.svg',
  '/avatars/avataaars-Ivy.svg',
  '/avatars/avataaars-Wren.svg',
  '/avatars/notionists-Felix.svg',
  '/avatars/notionists-Aneka.svg',
  '/avatars/notionists-Nova.svg',
  '/avatars/notionists-Rin.svg',
  '/avatars/notionists-Theo.svg',
  '/avatars/notionists-Maple.svg',
  '/avatars/big-smile-Aneka.svg',
  '/avatars/open-peeps-Aneka.svg',
  '/avatars/personas-Felix.svg',
  'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png',
]

function openAvatarDialog() {
  selectedAvatar.value = useAuthStore().userInfo?.avatar || ''
  avatarDialogVisible.value = true
}

async function submitAvatar() {
  if (!selectedAvatar.value) {
    ElMessage.warning(t('layout.avatar.selectFirst'))
    return
  }
  const userId = useAuthStore().userInfo?.id
  if (!userId) {
    ElMessage.error(t('layout.avatar.invalidUser'))
    return
  }
  avatarSubmitting.value = true
  try {
    await updateAvatar(userId, selectedAvatar.value)
    useAuthStore().userInfo!.avatar = selectedAvatar.value
    ElMessage.success(t('layout.avatar.success'))
    avatarDialogVisible.value = false
  } catch {
    ElMessage.error(t('layout.avatar.failed'))
  } finally {
    avatarSubmitting.value = false
  }
}

const emit = defineEmits<{ 'toggle-collapse': [] }>()
</script>

<style scoped>
.header {
  display: flex;
  flex: 0 0 56px;
  align-items: center;
  justify-content: space-between;
  min-width: 0;
  /* padding: 0 24px 0 16px; */
  padding: 0 10px 0 16px;
  border-bottom: 1px solid var(--sui-border);
  background: var(--sui-bg-surface);
}

.header-context,
.header-actions {
  display: flex;
  min-width: 0;
  align-items: center;
}

.header-context {
  gap: 14px;
}

.header-actions {
  flex: 0 0 auto;
  gap: 12px;
}

.navigation-toggle,
.header-icon-button {
  width: 36px;
  height: 36px;
  color: var(--sui-text-secondary);
}

.navigation-toggle:hover,
.header-icon-button:hover {
  color: var(--sui-primary);
  background: var(--sui-bg-subtle);
}

.navigation-toggle .el-icon,
.header-icon-button .el-icon {
  font-size: 17px;
}

.breadcrumbs {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 10px;
  font-size: 13px;
}

.breadcrumb-parent,
.breadcrumb-separator {
  color: var(--sui-text-muted);
}

.breadcrumb-current {
  overflow: hidden;
  color: var(--sui-text-primary);
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.language-trigger {
  display: inline-flex;
  min-width: 52px;
  height: 36px;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 0 8px;
  border: 1px solid transparent;
  border-radius: var(--sui-radius-control);
  color: var(--sui-text-secondary);
  background: transparent;
  cursor: pointer;
  transition: color var(--sui-motion-fast) var(--sui-ease-standard),
    background-color var(--sui-motion-fast) var(--sui-ease-standard),
    border-color var(--sui-motion-fast) var(--sui-ease-standard);
}

.language-trigger:hover {
  border-color: var(--sui-border);
  color: var(--sui-primary);
  background: var(--sui-bg-subtle);
}

.language-trigger:focus-visible {
  outline: 2px solid var(--sui-primary);
  outline-offset: 2px;
}

.language-icon {
  width: 16px;
  height: 16px;
  flex: 0 0 16px;
}

.language-code {
  font-size: 12px;
  font-weight: 600;
  line-height: 1;
  white-space: nowrap;
}

.user-info {
  display: inline-flex;
  min-height: 36px;
  align-items: center;
  gap: 8px;
  padding: 0 4px 0 8px;
  border: 1px solid transparent;
  border-radius: var(--sui-radius-control);
  color: var(--sui-text-primary);
  background: transparent;
  cursor: pointer;
  transition: background-color var(--sui-motion-fast) var(--sui-ease-standard),
    border-color var(--sui-motion-fast) var(--sui-ease-standard);
}

.user-info:hover {
  border-color: var(--sui-border);
  background: var(--sui-bg-subtle);
}

.user-info:focus-visible {
  outline: 2px solid var(--sui-primary);
  outline-offset: 2px;
}

.user-avatar {
  flex: 0 0 auto;
}

.username {
  max-width: 140px;
  overflow: hidden;
  font-size: 13px;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.user-chevron {
  color: var(--sui-text-muted);
  font-size: 13px;
}

.avatar-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 8px;
}

.avatar-option {
  position: relative;
  display: flex;
  justify-content: center;
  padding: 6px;
  border: 2px solid transparent;
  border-radius: var(--sui-radius-control);
  cursor: pointer;
  transition: background-color var(--sui-motion-fast) var(--sui-ease-standard),
    border-color var(--sui-motion-fast) var(--sui-ease-standard);
}

.avatar-option:hover {
  background-color: var(--sui-bg-subtle);
}

.avatar-option.active {
  border-color: var(--sui-primary);
}

.check-icon {
  position: absolute;
  top: 0;
  right: 0;
  color: var(--sui-primary);
  background: var(--sui-bg-surface);
  border-radius: 50%;
}

.oval-avatar {
  border-radius: 7px;
}

.oval-avatar :deep(img) {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

@media (max-width: 767px) {
  .header {
    padding-right: 12px;
    padding-left: 10px;
  }

  .header-context {
    gap: 8px;
  }

  .breadcrumbs {
    gap: 6px;
  }

  .header-actions {
    gap: 6px;
  }
}

@media (max-width: 420px) {
  .breadcrumb-parent,
  .breadcrumb-separator {
    display: none;
  }

  .username {
    display: none;
  }

  .language-trigger {
    min-width: 44px;
    padding: 0 6px;
  }

  .language-icon {
    display: none;
  }
}
</style>
