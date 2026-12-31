import axios from 'axios'
import type { AxiosInstance, AxiosResponse, InternalAxiosRequestConfig } from 'axios'

import { ElMessage } from 'element-plus'
import { getToken } from '../api/auth'
import { i18n } from '@/i18n'

// 统一响应结构类型
export interface ApiResponse<T = any> {
  code: number
  msg: string
  data: T
}

const service: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,//VITE_API_BASE_URL,//'http://localhost:2027',
  timeout: 10000,
})

// 请求拦截
service.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = getToken() //localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  error => Promise.reject(error)
)


// 响应拦截
// service.interceptors.response.use(
//   (res: AxiosResponse<ApiResponse>): any => res.data,
//   error => {
//     const status = error.response?.status
//     if (status === 401) {
//       localStorage.removeItem('token')
//       window.location.href = '/account'
//     } else {
//       ElMessage.error(error.response?.data?.msg || '网络错误')
//     }
//     return Promise.reject(error)
//   }
// )
service.interceptors.response.use(
  (res: AxiosResponse<ApiResponse>): any => {
    const restemp = res.data // 这里的 res 是后端返回的 JSON 数据：{ code, msg, data }

    // 【新增的核心逻辑】检查业务状态码
    if (restemp.code && restemp.code !== 200) {
      // 弹出后端返回的错误提示（例如：“旧密码错误”）
      ElMessage.error(restemp.msg || i18n.global.t('error.request.failed'))
      
      // 关键：返回一个拒绝的 Promise，让前端的 try...catch 进入 catch 块，从而阻止后续的成功逻辑
      return Promise.reject(new Error(restemp.msg || i18n.global.t('error.request.failed')))
    }

    // 如果业务 code 是 200，正常返回数据
    return restemp
  },
  error => {
    const status = error.response?.status
    const code = error.response?.data?.code
    const url = error.config?.url

    if (status === 403 && code === 20006) {
      return Promise.reject(error)
    }

    if (status === 401 && url !== '/auth') {
      // 非登录接口的 401 才跳转
       ElMessage.error(
        code === 20002 ? i18n.global.t('error.request.tokenExpired') :
        code === 20001 ? i18n.global.t('error.request.tokenInvalid') :
        i18n.global.t('error.request.loginRequired')
      )
      localStorage.removeItem('token')
      localStorage.removeItem('mustChangePassword')
      window.location.href = '/account'
    } else {
      // 登录接口 401 或其他错误，显示后端返回的 msg
      ElMessage.error(error.response?.data?.msg || i18n.global.t('error.request.failed'))
    }
    return Promise.reject(error)
  }
)

export default service
