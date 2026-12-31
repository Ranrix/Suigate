<template>
  <div class="playground-page" :class="{ 'is-dark': themeStore.isDark }">
    <!-- 顶部 -->
    <div class="page-header">
      <!-- <div>
        <div class="title">
          模型调试
        </div>
        <div class="desc">
          选择模型并通过 Gateway 发送对话请求
        </div>
      </div> -->
      <el-button :icon="Delete" @click="clearConversation">
        {{ t('playground.clear') }}
      </el-button>
    </div>

    <!-- 配置区 -->
    <div class="config-bar">
      <div class="field gateway-field">
        <label for="playground-gateway">{{ t('playground.fields.gateway') }}</label>
        <el-input id="playground-gateway" v-model="gatewayBase" :placeholder="t('playground.fields.gatewayPlaceholder')" />
      </div>
      <div class="field model-field">
        <label for="playground-model">{{ t('playground.fields.model') }}</label>
        <el-select id="playground-model" v-model="selectedModel" filterable style="width: 100%" :placeholder="t('playground.fields.modelPlaceholder')">
          <el-option v-for="model in availableModels" :key="model.id" :label="t('playground.fields.modelOption', { displayName: model.displayName || model.modelId, modelId: model.modelId })"
            :value="model.modelId" />
        </el-select>
      </div>
      <div class="field key-field">
        <label for="playground-api-key">{{ t('playground.fields.apiKey') }}</label>
        <el-input id="playground-api-key" v-model="apiKey" type="password" show-password autocomplete="off" :placeholder="t('playground.fields.apiKeyPlaceholder')" />
      </div>
      <div class="field stream-field">
        <label for="playground-streaming">{{ t('playground.fields.streaming') }}</label>
        <el-switch id="playground-streaming" v-model="streaming" />
      </div>
    </div>

    <!-- 对话区 -->
    <div class="chat-panel">
      <div ref="messagesEl" class="messages">
        <el-empty v-if="messages.length === 0" :description="t('playground.chat.empty')" />
        <div v-for="(message, index) in messages" :key="index" class="message-row" :class="message.role">
          <div class="message-bubble">
            <div class="role-tag">
              {{ message.role === 'user' ? t('playground.chat.user') : t('playground.chat.assistant') }}
            </div>
            <pre v-if="message.content || message.pending">{{ message.content }}</pre>
            <pre v-else class="empty-response">{{ t('playground.chat.emptyResponse') }}</pre>
            <span v-if="message.pending" class="typing-cursor" :class="{ waiting: !message.content }">
              {{ message.content ? '▍' : t('playground.chat.generating') }}
            </span>
            <div v-if="message.usage" class="usage">
              {{ t('playground.chat.usage', { input: formatInteger(message.usage.prompt_tokens), output: formatInteger(message.usage.completion_tokens) }) }}
            </div>
          </div>
        </div>
      </div>
      <div class="composer">
        <el-input v-model="draft" type="textarea" :autosize="{ minRows: 1, maxRows: 6 }" resize="none"
          :placeholder="t('playground.chat.inputPlaceholder')" @keydown.enter.exact.prevent="send" />
        <el-button type="primary" :loading="sending" :disabled="!canSend" @click="send">
          {{ t('playground.chat.send') }}
        </el-button>
      </div>
      <div class="privacy-note">
        {{ t('playground.chat.privacy') }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatInteger } from '@/composables/utils/format'
import { ElMessage } from 'element-plus'
import { Delete } from '@element-plus/icons-vue'
import { getModels } from '@/composables/api/model'
import type { AIModel } from '@/composables/types/model'
import { useThemeStore } from '@/stores/theme'
const { t } = useI18n({ useScope: 'global' })

defineOptions({
  name: 'ModelPlayground',
})
interface ChatMessage { role: 'user' | 'assistant'; content: string; pending?: boolean; usage?: { prompt_tokens: number; completion_tokens: number } }
const gatewayBase = ref(import.meta.env.VITE_GATEWAY_BASE_URL || '/gateway')
const themeStore = useThemeStore()
const apiKey = ref('')
const models = ref<AIModel[]>([])
const selectedModel = ref('')
const streaming = ref(true)
const messages = ref<ChatMessage[]>([])
const draft = ref('')
const sending = ref(false)
const messagesEl = ref<HTMLElement>()
const availableModels = computed(() => models.value.filter((model) => model.enabled && model.mappings.some((mapping) => mapping.enabled)))
const canSend = computed(() => Boolean(apiKey.value.trim() && selectedModel.value && draft.value.trim() && !sending.value))

onMounted(async () => {
  try {
    const res = await getModels()
    models.value = res.data.list || []
    if (!selectedModel.value) selectedModel.value = availableModels.value[0]?.modelId || ''
  } catch { /* request interceptor reports the Admin API error */ }
})

async function send() {
  const content = draft.value.trim()
  if (!content || !apiKey.value.trim() || !selectedModel.value || sending.value) return
  messages.value.push({ role: 'user', content })
  const assistant = reactive<ChatMessage>({ role: 'assistant', content: '', pending: true })
  messages.value.push(assistant)
  draft.value = ''
  sending.value = true
  scrollToBottom()
  try {
    const base = gatewayBase.value.trim().replace(/\/$/, '')
    const response = await fetch(`${base}/v1/chat/completions`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${apiKey.value.trim()}`, 'Content-Type': 'application/json' },
      body: JSON.stringify({
        model: selectedModel.value,
        messages: messages.value.filter((m) => !m.pending).map(({ role, content: text }) => ({ role, content: text })),
        stream: streaming.value,
        ...(streaming.value ? { stream_options: { include_usage: true } } : {}),
      }),
    })
    if (!response.ok) {
      const detail = await response.text()
      throw new Error(`HTTP ${response.status}: ${detail.slice(0, 700)}`)
    }
    if (streaming.value) await readStream(response, assistant)
    else {
      const data = await response.json()
      assistant.content = data.choices?.[0]?.message?.content || ''
      assistant.usage = data.usage
    }
    assistant.pending = false
  } catch (error) {
    messages.value.pop()
    messages.value.pop()
    ElMessage.error(error instanceof Error ? error.message : t('actions.requestFailed'))
  } finally {
    sending.value = false
    scrollToBottom()
  }
}

async function readStream(response: Response, assistant: ChatMessage) {
  if (!response.body) throw new Error(t('playground.chat.streamMissing'))
  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  const consumeEvent = (event: string) => {
    for (const line of event.split('\n')) {
      if (!line.startsWith('data:')) continue
      const payload = line.slice(5).trim()
      if (!payload || payload === '[DONE]') continue
      try {
        const data = JSON.parse(payload)
        assistant.content += data.choices?.[0]?.delta?.content || ''
        if (data.usage) assistant.usage = data.usage
      } catch { /* ignore non-JSON SSE lines */ }
    }
  }
  while (true) {
    const { value, done } = await reader.read()
    buffer = (buffer + decoder.decode(value || new Uint8Array(), { stream: !done })).replace(/\r\n/g, '\n')
    const events = buffer.split('\n\n')
    buffer = events.pop() || ''
    for (const event of events) consumeEvent(event)
    scrollToBottom()
    if (done) break
  }
  if (buffer.trim()) consumeEvent(buffer)
}

function clearConversation() { if (!sending.value) messages.value = [] }
function scrollToBottom() { void nextTick(() => { if (messagesEl.value) messagesEl.value.scrollTop = messagesEl.value.scrollHeight }) }
</script>

<style scoped>
.playground-page {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 8px;
  box-sizing: border-box;
  color: var(--sui-text-primary);
}

/* 顶部 */
/* .page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 0 4px;
} */
.page-header {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 2px 14px 0;
  min-height: 32px;
}

.title {
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -.025em;
  color: var(--sui-text-primary);
}

.desc {
  margin-top: 4px;
  font-size: 13px;
  color: var(--sui-text-muted);
}

/* 配置区：单行紧凑布局 */
.config-bar {
  display: flex;
  align-items: center;
  gap: 14px 18px;
  flex-wrap: wrap;
  padding: 14px 16px;
  border-radius: var(--sui-radius-card);
  background: var(--sui-bg-surface);
  border: 1px solid var(--sui-border);
  box-sizing: border-box;
}

.field {
  display: flex;
  align-items: center;
  gap: 8px;
}

.field label {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--sui-text-secondary);
  white-space: nowrap;
}

.gateway-field { flex: 1 1 220px; }
.gateway-field :deep(.el-input) { width: 100%; }
.model-field { flex: 1 1 220px; }
.model-field :deep(.el-select) { width: 100%; }
.key-field { flex: 1 1 240px; }
.key-field :deep(.el-input) { width: 100%; }
.stream-field { flex: 0 0 auto; }

:deep(.config-bar .el-input__wrapper),
:deep(.config-bar .el-select__wrapper) {
  border-radius: var(--sui-radius-control);
}

/* 对话区 */
.chat-panel {
  flex: 1;
  min-height: 280px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-radius: var(--sui-radius-card);
  border: 1px solid var(--sui-border);
  background: var(--sui-bg-surface);
}

.messages {
  flex: 1;
  overflow: auto;
  padding: 20px clamp(12px, 3vw, 40px);
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.message-row {
  display: flex;
  max-width: min(760px, 88%);
}

.message-row.user {
  align-self: flex-end;
}

.message-row.assistant {
  align-self: flex-start;
}

.message-bubble {
  position: relative;
  padding: 10px 14px;
  border-radius: 10px;
  border: 1px solid var(--sui-border);
  background: var(--sui-bg-subtle);
  min-width: 80px;
  box-sizing: border-box;
}

.user .message-bubble {
  background: var(--sui-primary-soft);
  border-color: var(--sui-primary);
}

.role-tag {
  margin-bottom: 4px;
  font-size: 11px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
}

.user .role-tag {
  text-align: right;
  color: var(--el-color-primary);
}

.message-bubble pre {
  margin: 0;
  font: inherit;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.65;
  font-size: 14px;
  color: var(--sui-text-primary);
}

.typing-cursor {
  color: var(--el-color-primary);
  font-weight: 700;
  animation: blink 1s steps(2, start) infinite;
}

.typing-cursor.waiting {
  color: var(--el-text-color-secondary);
  font-size: 12px;
  font-weight: 400;
  animation: none;
}

@keyframes blink {
  to { visibility: hidden; }
}

.usage {
  margin-top: 8px;
  padding-top: 6px;
  border-top: 1px solid var(--sui-border);
  color: var(--el-text-color-secondary);
  font-size: 11px;
}

/* 输入区 */
.composer {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  padding: 14px 16px;
  border-top: 1px solid var(--sui-border);
}

.composer .el-button {
  flex-shrink: 0;
  min-height: 40px;
  border-radius: var(--sui-radius-control);
}

:deep(.composer .el-textarea__inner) {
  border-radius: var(--sui-radius-control);
}

.privacy-note {
  padding: 0 14px 12px;
  color: var(--el-text-color-secondary);
  font-size: 11px;
}

@media (max-width: 700px) {
  .playground-page {
    padding: 10px;
  }
  .message-row {
    max-width: 100%;
  }
  .messages {
    padding: 14px 10px;
  }
  .config-bar {
    flex-direction: column;
    align-items: stretch;
  }
  .page-header {
    align-items: flex-start;
    flex-wrap: wrap;
  }
  .field {
    width: 100%;
  }
}
</style>
