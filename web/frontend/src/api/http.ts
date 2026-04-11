import axios from 'axios'
import i18n from '@/i18n'

const http = axios.create({
  baseURL: '/',
  timeout: 30_000,
  headers: { 'Content-Type': 'application/json' },
})

http.interceptors.request.use((config) => {
  config.headers = config.headers ?? {}
  config.headers['Accept-Language'] = i18n.global.locale.value
  return config
})

http.interceptors.response.use(
  (res) => res,
  (err) => {
    const payload = err.response?.data
    if (payload?.message) {
      err.message = payload.message
    }
    console.error(
      '[api]',
      err.response?.status,
      err.config?.url,
      err.response?.headers?.['x-request-id'],
      payload?.error_code,
      err.message
    )
    return Promise.reject(err)
  }
)

export default http
