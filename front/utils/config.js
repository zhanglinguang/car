// utils/config.js

// 从环境变量获取 baseURL
export const baseURL = import.meta.env.VITE_API_BASE

export const config = {
  baseURL,
  appName: '顺风小程序',
  version: '1.0.0',
  debug: import.meta.env.MODE === 'development'
}