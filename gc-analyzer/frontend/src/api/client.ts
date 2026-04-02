import axios, { type AxiosInstance, type AxiosError, type AxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'

// API response types
export interface ApiError {
  error: string
}

export interface ApiResponse<T> {
  data: T
  status: number
}

// Create axios instance
const createApiClient = (): AxiosInstance => {
  const client = axios.create({
    baseURL: import.meta.env.VITE_API_BASE_URL || '/api/v1',
    timeout: 30000,
    headers: {
      'Content-Type': 'application/json',
    },
  })

  // Request interceptor
  client.interceptors.request.use(
    (config) => {
      // Add auth token if available
      const token = localStorage.getItem('token')
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
      }
      return config
    },
    (error) => Promise.reject(error)
  )

  // Response interceptor
  client.interceptors.response.use(
    (response) => response,
    (error: AxiosError<ApiError>) => {
      const { response } = error

      if (response) {
        const { status, data } = response

        switch (status) {
          case 400:
            ElMessage.error(data?.error || 'Invalid request')
            break
          case 401:
            ElMessage.error('Authentication required')
            // Could redirect to login
            break
          case 403:
            ElMessage.error('Access denied')
            break
          case 404:
            ElMessage.error(data?.error || 'Resource not found')
            break
          case 409:
            ElMessage.warning(data?.error || 'Resource conflict')
            break
          case 500:
            ElMessage.error(data?.error || 'Server error')
            break
          default:
            ElMessage.error(data?.error || 'An error occurred')
        }
      } else if (error.code === 'ECONNABORTED') {
        ElMessage.error('Request timeout')
      } else if (!navigator.onLine) {
        ElMessage.error('Network connection lost')
      } else {
        ElMessage.error('Network error')
      }

      return Promise.reject(error)
    }
  )

  return client
}

export const apiClient = createApiClient()

// Generic API methods
export const api = {
  get: <T>(url: string, config?: AxiosRequestConfig) =>
    apiClient.get<T>(url, config).then((res) => res.data),

  post: <T>(url: string, data?: unknown, config?: AxiosRequestConfig) =>
    apiClient.post<T>(url, data, config).then((res) => res.data),

  put: <T>(url: string, data?: unknown, config?: AxiosRequestConfig) =>
    apiClient.put<T>(url, data, config).then((res) => res.data),

  delete: <T>(url: string, config?: AxiosRequestConfig) =>
    apiClient.delete<T>(url, config).then((res) => res.data),
}

// Helper to format bytes
export const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(2))} ${sizes[i]}`
}

// Helper to format duration
export const formatDuration = (ms: number): string => {
  if (ms < 1000) return `${ms.toFixed(1)}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(2)}s`
  return `${(ms / 60000).toFixed(2)}m`
}

// Helper to format timestamp
export const formatTimestamp = (timestamp: number): string => {
  return new Date(timestamp).toLocaleString()
}
