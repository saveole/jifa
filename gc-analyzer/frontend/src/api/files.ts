import { api } from './client'
import type { File as GCFile, FileStatus } from '@/types'

export interface CreateFileRequest {
  name: string
  path: string
}

export interface UploadFileResponse extends GCFile {
  parseProgress?: {
    totalBytes: number
    parsedBytes: number
    percentage: number
    eventsParsed: number
  }
}

export const filesApi = {
  list: (status?: FileStatus) =>
    api.get<GCFile[]>('/files', { params: { status } }),

  get: (id: string) =>
    api.get<GCFile>(`/files/${id}`),

  create: (data: CreateFileRequest) =>
    api.post<GCFile>('/files', data),

  upload: async (file: globalThis.File, name?: string): Promise<UploadFileResponse> => {
    const formData = new FormData()
    formData.append('file', file)
    if (name) {
      formData.append('name', name)
    }

    const response = await fetch('/api/v1/files/upload', {
      method: 'POST',
      body: formData,
    })

    if (!response.ok) {
      const error = await response.json()
      throw new Error(error.error || 'Upload failed')
    }

    return response.json()
  },

  delete: (id: string) =>
    api.delete<void>(`/files/${id}`),

  pause: (id: string) =>
    api.post<GCFile>(`/files/${id}/pause`),

  resume: (id: string) =>
    api.post<GCFile>(`/files/${id}/resume`),

  parse: (id: string) =>
    api.post<void>(`/files/${id}/parse`),

  getProgress: (id: string) =>
    api.get<{
      status: string
      progress?: {
        totalBytes: number
        parsedBytes: number
        percentage: number
        eventsParsed: number
        elapsedSeconds: number
        estimatedRemainingSeconds: number
      }
    }>(`/files/${id}/progress`),

  cancelParse: (id: string) =>
    api.post<void>(`/files/${id}/cancel`),
}
