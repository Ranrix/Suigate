export default {
  modelPrice: {
    add: 'New Price Version',
    search: {
      modelId: 'Model ID',
      modelIdPlaceholder: 'Filter by public model ID',
    },
    table: {
      modelId: 'Public Model ID',
      inputPrice: 'Input Price / 1M Tokens',
      outputPrice: 'Output Price / 1M Tokens',
      effectiveFrom: 'Effective From',
      status: 'Status',
      actions: 'Actions',
      cancelSchedule: 'Cancel Schedule',
    },
    empty: 'No pricing configured',
    hint: 'Configure input and output prices per million tokens. Values use micro-USD, and versions are retained by effective time.',
    dialog: {
      title: 'Add Model Price Version',
      modelId: 'Public Model ID',
      modelPlaceholder: 'Must match the request model value exactly',
      inputPrice: 'Input Price / 1M Tokens',
      outputPrice: 'Output Price / 1M Tokens',
      effectiveFrom: 'Effective From',
      effectivePlaceholder: 'Select when the price takes effect',
      note: '1 USD = 1,000,000 micro-USD. Once a new version becomes effective, Gateway applies it to subsequent requests automatically; recorded historical costs are not recalculated.',
      save: 'Save Price',
    },
    status: {
      pending: 'Scheduled',
      current: 'Current',
      historical: 'Historical',
    },
    validation: {
      modelRequired: 'Enter a public model ID',
      effectiveRequired: 'Select an effective time',
    },
    messages: {
      added: 'Price version added',
      cancelConfirm: 'Cancel the {model} price version effective at {time}?',
      cancelTitle: 'Cancel Price Schedule',
      cancelled: 'Price schedule cancelled',
    },
  },
}
