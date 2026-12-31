import {
  House,
  User,
  Avatar,
  Tickets,
  Setting, Files, FolderChecked, Finished,Key,Money,
  Odometer,
  Connection,
  Box
} from '@element-plus/icons-vue'

export interface MenuItem {
  title?: string
  titleKey: string
  name: string
  path?: string
  icon?: any
  activeMenu?: string
  children?: MenuItem[]
}

export const menus: MenuItem[] = [
  {
    titleKey: 'nav.dashboard',
    name: 'Dashboard',
    path: '/dashboard',
    icon: Odometer
  },
  {
    titleKey: 'nav.system',
    name: 'System',
    icon: Setting,
    children: [
      {
        titleKey: 'nav.user',
        name: 'User',
        path: '/user',
        icon: User
      },
      {
        titleKey: 'nav.role',
        name: 'Role',
        path: '/role',
        icon: Avatar
      },
      {
        titleKey: 'nav.menu',
        name: 'Menu',
        path: '/menu',
        icon: Avatar
      },
      {
        titleKey: 'nav.tenant',
        name: 'Tenant',
        path: '/tenant',
        icon: Files
      },
      {
        titleKey: 'nav.apiKey',
        name: 'ApiKey',
        path: '/api-key',
        icon: Key
      },
      {
        titleKey: 'nav.usage',
        name: 'Usage',
        path: '/usage',
        icon: Money
      },
      {
        titleKey: 'nav.providers',
        name: 'Providers',
        path: '/providers',
        icon: Connection
      },
      {
        titleKey: 'nav.models',
        name: 'Models',
        path: '/models',
        icon: Box
      },
      {
        titleKey: 'nav.modelPrices',
        name: 'ModelPrices',
        path: '/model-prices',
        icon: Money
      },
      {
        titleKey: 'nav.playground',
        name: 'ModelPlayground',
        path: '/playground',
        icon: FolderChecked
      }
    ]
  }, 
]
