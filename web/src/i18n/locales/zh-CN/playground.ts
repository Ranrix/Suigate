export default {
  playground: {
    clear: '清空对话',
    fields: {
      gateway: 'Gateway 地址',
      gatewayPlaceholder: '/gateway 或 http://localhost:8080',
      model: '模型',
      modelPlaceholder: '选择已启用的模型',
      modelOption: '{displayName} · {modelId}',
      apiKey: '租户 API Key',
      apiKeyPlaceholder: '粘贴 sui_ 开头的 API Key',
      streaming: '流式响应',
    },
    chat: {
      empty: '发送一条消息开始调试',
      user: '你',
      assistant: 'AI',
      generating: '正在生成…',
      usage: '输入 {input} · 输出 {output} tokens',
      inputPlaceholder: '输入消息，Enter 发送，Shift+Enter 换行',
      send: '发送',
      privacy: 'API Key 仅保留在当前页面内存中，关闭或刷新页面后清除。请求会直接发往 Gateway。',
      emptyResponse: '(模型返回空内容)',
      streamMissing: 'Gateway 未返回流式响应',
    },
  },
}
