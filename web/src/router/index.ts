import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/account',
    component: () => import('../components/layout/EmptyLayout.vue'),
    children: [
      {
        path: '',
        component: () => import('../views/account/Index.vue')
      },
    ]
  },
  {
    path: '/',
    name: 'BaseLayout',
    component: () => import('../components/layout/BaseLayout.vue'),
    meta: { requiresAuth: true },
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('../views/dashboard/Index.vue')
      },
      {
        path: 'usage',
        name: 'Usage',
        component: () => import('../views/usage/Index.vue'),
        meta: { permission: 'system:usage:list' }
      },
      {
        path: 'providers',
        name: 'Providers',
        component: () => import('../views/providers/Index.vue'),
        meta: { permission: 'system:provider:list' }
      },
      {
        path: 'models',
        name: 'Models',
        component: () => import('../views/models/Index.vue'),
        meta: { permission: 'system:model:list' }
      },
      {
        path: 'model-prices',
        name: 'ModelPrices',
        component: () => import('../views/model-prices/Index.vue'),
        meta: { permission: 'system:model-price:list' }
      },
      {
        path: 'playground',
        name: 'ModelPlayground',
        component: () => import('../views/playground/Index.vue'),
        meta: { permission: 'system:model:list' }
      },
      {
        path: '/user',
        name: 'User',
        component: () => import('../views/user/Index.vue'),
        meta: { permission: 'system:user:list' }
      },
      {
        path: '/role',
        name: 'Role',
        component: () => import('../views/role/Index.vue'),
        meta: { permission: 'system:role:list' }
      },
      {
        path: '/menu',
        name: 'Menu',
        component: () => import('../views/menu/Index.vue'),
        meta: { permission: 'system:menu:list' }
      },
      {
        path: '/tenant',
        name: 'Tenant',
        component: () => import('../views/tenants/Index.vue'),
        meta: { permission: 'tenant:menu:list' }
      },
      {
        path: '/api-key',
        name: 'ApiKey',
        component: () => import('../views/api-key/Index.vue'),
        meta: { permission: 'apikey:menu:list' }
      }
    ]
  },
  {
    path: '/403',
    name: 'Forbidden',
    component: () => import('@/views/error/Forbidden.vue'),
    props: { code: 403 },
  },
  {
    path: '/401',
    name: 'Unauthorized',
    component: () => import('@/views/error/Forbidden.vue'),
    props: { code: 401 },
  },
  {
    path: '/500',
    name: 'ServerError',
    component: () => import('@/views/error/ServerError.vue')
  },
  {
    // 必须放在路由表最后
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/NotFound.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// 路由守卫
router.beforeEach((to, _from, next) => {
  const auth = useAuthStore()
  // const token = localStorage.getItem('token')
  // const requiresAuth = to.matched.some(record => record.meta.requiresAuth)  // ← 检查所有匹配的路由，包括父级
  const requiresAuth = to.matched.some((r) => r.meta.requiresAuth)

  if (requiresAuth && !auth.token) {
    return next('/account')  // 没 token 跳登录页
  }
  if (auth.token && !auth.routesLoaded) {
    auth.loadDynamicRoutes()
    return next({ ...to, replace: true })
    //return next({ path: to.fullPath, replace: true })
  }
  // const requiredRoles = to.meta.roles as string[] | undefined 
  // if (requiredRoles && !requiredRoles.includes(auth.userInfo?.rolecode ?? '')) {
  //   return next('/403')
  // }
  // const requiredPerm = to.meta.permission as string | undefined 
  // if (requiredPerm && !auth.permissions.includes(requiredPerm)) {
  //   return next('/403')
  // }

  const matchedWithPerm = to.matched.find((r) => r.meta.permission)
  if (matchedWithPerm) {
    const requiredPerm = matchedWithPerm.meta.permission as string
    if (!auth.permissions.includes(requiredPerm)) {
      return next('/403')
    }
  }

  next()
})

export default router

