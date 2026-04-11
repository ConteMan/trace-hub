import axios from 'axios'

const http = axios.create({
  baseURL: '/',
  timeout: 30_000,
  headers: { 'Content-Type': 'application/json' },
})

http.interceptors.response.use(
  (res) => res,
  (err) => {
    console.error(
      '[api]',
      err.response?.status,
      err.config?.url,
      err.response?.headers?.['x-request-id'],
      err.message
    )
    return Promise.reject(err)
  }
)

export default http
