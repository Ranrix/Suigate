import { menus } from '../config/menu'
import type { MenuItem } from '../config/menu'
// export const getMenuByPath = (
//   path: string
// ) => {
//   for (const menu of menus) {
//     if (menu.path === path) {
//       return menu
//     }
//     if (menu.children) {
//       const child = menu.children.find(
//         item => item.path === path
//       )
//       if (child) {
//         return child
//       }
//     }
//   }
//   return null
// }

// export const getMenuByPath = (path: string) => {
//   const walk = (list: any[]): any => {
//     for (const item of list) {
//       // 精确匹配优先
//       if (item.path === path) {
//         return item
//       }
//       // 动态路由支持
//       if (
//         item.path &&
//         path.startsWith(item.path + '/')
//       ) {
//         return item
//       }
//       // 递归 children
//       if (item.children?.length) {
//         const res = walk(item.children)
//         if (res) return res
//       }
//     }
//     return null
//   }
//   return walk(menus)
// }

// 精确匹配 + 动态路由参数匹配（:id 这种）
const matchPath = (menuPath: string, currentPath: string): boolean => {
  if (menuPath === currentPath) return true
  // 把 /customer/detail/:id 转成正则
  const pattern = menuPath.replace(/:[^/]+/g, '[^/]+')
  return new RegExp(`^${pattern}$`).test(currentPath)
}

export const getMenuByPath = (path: string): MenuItem | null => {
  const walk = (list: MenuItem[]): MenuItem | null => {
    for (const item of list) {
      if (item.path && matchPath(item.path, path)) {
        return item
      }
      if (item.children?.length) {
        const res = walk(item.children)
        if (res) return res
      }
    }
    return null
  }
  return walk(menus)
}

// 新增：根据路径找到应该高亮的菜单 name
export const getActiveMenuName = (path: string): string | null => {
  const menu = getMenuByPath(path)
  if (!menu) return null
  // 如果有 activeMenu 指向父级，返回父级 name
  return menu.activeMenu ?? menu.name
}


export const getTabStorageKey = () => {
  const userInfo = JSON.parse(
    localStorage.getItem('userInfo') || '{}'
  )
  return `admin-tabs-${userInfo.id || 'guest'}`
}