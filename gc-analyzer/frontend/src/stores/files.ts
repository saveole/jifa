import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { filesApi, type CreateFileRequest } from '@/api/files'
import type { File, FileStatus } from '@/types'

export const useFilesStore = defineStore('files', () => {
  // State
  const files = ref<File[]>([])
  const selectedFileId = ref<string | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Getters
  const selectedFile = computed(() =>
    files.value.find(f => f.id === selectedFileId.value)
  )

  const activeFiles = computed(() =>
    files.value.filter(f => f.status === 'active')
  )

  const filesByStatus = computed(() => {
    const result: Record<FileStatus, File[]> = {
      active: [],
      paused: [],
      stopped: [],
      parsing: [],
      completed: [],
      failed: [],
    }
    for (const file of files.value) {
      result[file.status].push(file)
    }
    return result
  })

  const totalFiles = computed(() => files.value.length)

  const totalSize = computed(() =>
    files.value.reduce((sum, f) => sum + f.size, 0)
  )

  // Actions
  const fetchFiles = async (status?: FileStatus) => {
    loading.value = true
    error.value = null

    try {
      files.value = await filesApi.list(status)
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch files'
      throw e
    } finally {
      loading.value = false
    }
  }

  const fetchFile = async (id: string) => {
    loading.value = true
    error.value = null

    try {
      const file = await filesApi.get(id)
      const index = files.value.findIndex(f => f.id === id)
      if (index >= 0) {
        files.value[index] = file
      } else {
        files.value.push(file)
      }
      return file
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch file'
      throw e
    } finally {
      loading.value = false
    }
  }

  const createFile = async (data: CreateFileRequest) => {
    loading.value = true
    error.value = null

    try {
      const file = await filesApi.create(data)
      files.value.push(file)
      return file
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to create file'
      throw e
    } finally {
      loading.value = false
    }
  }

  const uploadFile = async (file: globalThis.File, name?: string) => {
    loading.value = true
    error.value = null

    try {
      const result = await filesApi.upload(file, name)
      files.value.push(result)
      return result
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to upload file'
      throw e
    } finally {
      loading.value = false
    }
  }

  const deleteFile = async (id: string) => {
    loading.value = true
    error.value = null

    try {
      await filesApi.delete(id)
      files.value = files.value.filter(f => f.id !== id)
      if (selectedFileId.value === id) {
        selectedFileId.value = null
      }
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to delete file'
      throw e
    } finally {
      loading.value = false
    }
  }

  const pauseFile = async (id: string) => {
    try {
      const file = await filesApi.pause(id)
      updateFileInList(file)
      return file
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to pause file'
      throw e
    }
  }

  const resumeFile = async (id: string) => {
    try {
      const file = await filesApi.resume(id)
      updateFileInList(file)
      return file
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to resume file'
      throw e
    }
  }

  const parseFile = async (id: string) => {
    try {
      await filesApi.parse(id)
      // Update status to parsing
      const file = files.value.find(f => f.id === id)
      if (file) {
        file.status = 'parsing'
      }
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to parse file'
      throw e
    }
  }

  const updateFileInList = (file: File) => {
    const index = files.value.findIndex(f => f.id === file.id)
    if (index >= 0) {
      files.value[index] = file
    }
  }

  const selectFile = (id: string | null) => {
    selectedFileId.value = id
  }

  const reset = () => {
    files.value = []
    selectedFileId.value = null
    loading.value = false
    error.value = null
  }

  return {
    // State
    files,
    selectedFileId,
    loading,
    error,

    // Getters
    selectedFile,
    activeFiles,
    filesByStatus,
    totalFiles,
    totalSize,

    // Actions
    fetchFiles,
    fetchFile,
    createFile,
    uploadFile,
    deleteFile,
    pauseFile,
    resumeFile,
    parseFile,
    updateFileInList,
    selectFile,
    reset,
  }
})
