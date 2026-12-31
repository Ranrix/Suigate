export default {
  modelPrice: {
    add: '新增价格版本',
    search: {
      modelId: '模型 ID',
      modelIdPlaceholder: '筛选公开模型 ID',
    },
    table: {
      modelId: '公开模型 ID',
      inputPrice: '输入价格 / 1M Token',
      outputPrice: '输出价格 / 1M Token',
      effectiveFrom: '生效时间',
      status: '状态',
      actions: '操作',
      cancelSchedule: '取消排期',
    },
    empty: '暂无价格配置',
    hint: '按每百万 Token 配置输入与输出价格；单位为 micro-USD，价格版本按生效时间保留',
    dialog: {
      title: '新增模型价格版本',
      modelId: '公开模型 ID',
      modelPlaceholder: '需与调用请求中的 model 完全一致',
      inputPrice: '输入价格 / 1M Token',
      outputPrice: '输出价格 / 1M Token',
      effectiveFrom: '生效时间',
      effectivePlaceholder: '选择价格生效时间',
      note: '1 USD = 1,000,000 micro-USD。新版本到达生效时间后，Gateway 会自动用于后续请求；已记录的历史费用不会重算。',
      save: '保存价格',
    },
    status: {
      pending: '待生效',
      current: '当前生效',
      historical: '历史版本',
    },
    validation: {
      modelRequired: '请输入公开模型 ID',
      effectiveRequired: '请选择生效时间',
    },
    messages: {
      added: '价格版本已添加',
      cancelConfirm: '取消 {model} 在 {time} 生效的价格版本？',
      cancelTitle: '取消价格排期',
      cancelled: '价格排期已取消',
    },
  },
}
