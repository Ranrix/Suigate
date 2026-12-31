export default {
  playground: {
    clear: 'Clear Conversation',
    fields: {
      gateway: 'Gateway URL',
      gatewayPlaceholder: '/gateway or http://localhost:8080',
      model: 'Model',
      modelPlaceholder: 'Select an enabled model',
      modelOption: '{displayName} · {modelId}',
      apiKey: 'Tenant API Key',
      apiKeyPlaceholder: 'Paste an API key starting with sui_',
      streaming: 'Stream Response',
    },
    chat: {
      empty: 'Send a message to start testing',
      user: 'You',
      assistant: 'AI',
      generating: 'Generating…',
      usage: 'Input {input} · Output {output} tokens',
      inputPlaceholder: 'Type a message. Enter to send, Shift+Enter for a new line',
      send: 'Send',
      privacy: 'The API key stays in this page’s memory only and is cleared when you close or refresh the page. Requests are sent directly to Gateway.',
      emptyResponse: '(The model returned no content)',
      streamMissing: 'Gateway did not return a streaming response',
    },
  },
}
