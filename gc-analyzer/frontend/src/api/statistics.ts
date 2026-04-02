import { api } from './client'
import type { GCModel, GCDiagnosis } from '@/types'

export const statisticsApi = {
  get: (fileId: string) =>
    api.get<GCModel>(`/statistics/${fileId}`),

  calculate: (fileId: string) =>
    api.post<GCModel>(`/statistics/${fileId}/calculate`),
}

export const diagnosisApi = {
  get: (fileId: string) =>
    api.get<GCDiagnosis>(`/diagnoses/${fileId}`),

  refresh: (fileId: string) =>
    api.post<GCDiagnosis>(`/diagnoses/${fileId}/refresh`),
}

export const healthApi = {
  check: () =>
    api.get<{ status: string }>('/health'),

  ready: () =>
    api.get<{ status: string }>('/health/ready'),

  live: () =>
    api.get<{ status: string }>('/health/live'),
}
