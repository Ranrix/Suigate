type TranslateFn = (key: string, named?: Record<string, unknown>) => string

type MenuLike = {
  title?: string
  titleKey?: string
  name?: string
  path?: string
  permission?: string
  children?: MenuLike[]
}

const pathKeyMap: Record<string, string> = {
  '/dashboard': 'nav.dashboard',
  '/user': 'nav.user',
  '/role': 'nav.role',
  '/menu': 'nav.menu',
  '/tenant': 'nav.tenant',
  '/api-key': 'nav.apiKey',
  '/usage': 'nav.usage',
  '/providers': 'nav.providers',
  '/models': 'nav.models',
  '/model-prices': 'nav.modelPrices',
  '/playground': 'nav.playground',
  '/system': 'nav.system',
}

const nameKeyMap: Record<string, string> = {
  Dashboard: 'nav.dashboard',
  System: 'nav.system',
  User: 'nav.user',
  Role: 'nav.role',
  Menu: 'nav.menu',
  Tenant: 'nav.tenant',
  ApiKey: 'nav.apiKey',
  Usage: 'nav.usage',
  Providers: 'nav.providers',
  Models: 'nav.models',
  ModelPrices: 'nav.modelPrices',
  ModelPlayground: 'nav.playground',
}

const titleKeyMap: Record<string, string> = {
  '仪表盘': 'nav.dashboard',
  '系统管理': 'nav.system',
  '用户管理': 'nav.user',
  '角色管理': 'nav.role',
  '菜单管理': 'nav.menu',
  '租户管理': 'nav.tenant',
  'API Key': 'nav.apiKey',
  'API Key 管理': 'nav.apiKey',
  '账单明细': 'nav.usage',
  '用量统计': 'nav.usage',
  'Providers 管理': 'nav.providers',
  'Provider 管理': 'nav.providers',
  '模型管理': 'nav.models',
  '模型价格': 'nav.modelPrices',
  '模型调试': 'nav.playground',
}

const permissionKeyMap: Record<string, string> = {
  'system:user:add': 'menu.permissionLabels.addUser',
  'system:user:edit': 'menu.permissionLabels.editUser',
  'system:user:delete': 'menu.permissionLabels.deleteUser',
  'system:user:resetpwd': 'menu.permissionLabels.resetUserPassword',
  'system:role:add': 'menu.permissionLabels.addRole',
  'system:role:edit': 'menu.permissionLabels.editRole',
  'system:role:delete': 'menu.permissionLabels.deleteRole',
  'system:role:assign': 'menu.permissionLabels.assignPermissions',
  'system:menu:add': 'menu.permissionLabels.addMenu',
  'system:menu:edit': 'menu.permissionLabels.editMenu',
  'system:menu:delete': 'menu.permissionLabels.deleteMenu',
  'system:tenant:add': 'menu.permissionLabels.addTenant',
  'system:tenant:edit': 'menu.permissionLabels.editTenant',
  'system:tenant:suspend': 'menu.permissionLabels.suspendTenant',
  'system:tenant:activate': 'menu.permissionLabels.activateTenant',
  'system:tenant:delete': 'menu.permissionLabels.deleteTenant',
  'system:api-key:add': 'menu.permissionLabels.addApiKey',
  'system:api-key:revoke': 'menu.permissionLabels.revokeApiKey',
  'system:api-key:delete': 'menu.permissionLabels.deleteApiKey',
  'system:provider:add': 'menu.permissionLabels.addProvider',
  'system:provider:edit': 'menu.permissionLabels.editProvider',
  'system:provider:delete': 'menu.permissionLabels.deleteProvider',
  'system:provider:test': 'menu.permissionLabels.testProvider',
  'system:model:add': 'menu.permissionLabels.addModel',
  'system:model:edit': 'menu.permissionLabels.editModel',
  'system:model:delete': 'menu.permissionLabels.deleteModel',
  'system:model-price:add': 'menu.permissionLabels.addModelPrice',
  'system:model-price:delete': 'menu.permissionLabels.deleteModelPrice',
  'tenant:menu:list': 'nav.tenant',
  'apikey:menu:list': 'nav.apiKey',
}

const listPermissionKeyMap: Record<string, string> = {
  'system:user:list': 'nav.user',
  'system:role:list': 'nav.role',
  'system:menu:list': 'nav.menu',
  'system:tenant:list': 'nav.tenant',
  'tenant:menu:list': 'nav.tenant',
  'system:api-key:list': 'nav.apiKey',
  'apikey:menu:list': 'nav.apiKey',
  'system:usage:list': 'nav.usage',
  'system:provider:list': 'nav.providers',
  'system:model:list': 'nav.models',
  'system:model-price:list': 'nav.modelPrices',
}

function resolveMenuKey(menu: MenuLike): string | undefined {
  if (menu.titleKey) return menu.titleKey
  if (menu.path && pathKeyMap[menu.path]) return pathKeyMap[menu.path]
  if (menu.name && nameKeyMap[menu.name]) return nameKeyMap[menu.name]
  if (menu.permission) {
    const permissionKey = permissionKeyMap[menu.permission] || listPermissionKeyMap[menu.permission]
    if (permissionKey) return permissionKey
  }
  if (menu.title && titleKeyMap[menu.title]) return titleKeyMap[menu.title]
  if (menu.children?.some(child => resolveMenuKey(child))) {
    return 'nav.system'
  }
  return undefined
}

export function translateMenuTitle(t: TranslateFn, menu: MenuLike | null | undefined): string {
  if (!menu) return ''
  const key = resolveMenuKey(menu)
  if (key) return t(key)
  return menu.title || menu.name || ''
}

export function translateTabTitle(t: TranslateFn, tab: MenuLike): string {
  const key = resolveMenuKey(tab)
  if (key) return t(key)
  const titleKey = tab.title ? titleKeyMap[tab.title] : undefined
  if (titleKey) return t(titleKey)
  return tab.title || ''
}
