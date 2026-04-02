<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  Upload as ElIconUpload,
  FolderAdd as ElIconFolderAdd,
  Delete as ElIconDelete,
  VideoPause as ElIconVideoPause,
  VideoPlay as ElIconVideoPlay,
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useFilesStore } from '@/stores/files'
import { formatBytes, formatTimestamp } from '@/api/client'
import type { File as GCFile, FileStatus } from '@/types'

const router = useRouter()
const filesStore = useFilesStore()

const showAddDialog = ref(false)
const addMode = ref<'path' | 'upload'>('path')
const newFilePath = ref('')
const newFileName = ref('')
const uploading = ref(false)
const uploadProgress = ref(0)
const statusFilter = ref<FileStatus | ''>('')

const files = computed(() => filesStore.files)
const loading = computed(() => filesStore.loading)

onMounted(async () => {
  await filesStore.fetchFiles()
})

const filteredFiles = computed(() => {
  if (!statusFilter.value) return files.value
  return files.value.filter(f => f.status === statusFilter.value)
})

const openAddDialog = (mode: 'path' | 'upload') => {
  addMode.value = mode
  showAddDialog.value = true
  newFilePath.value = ''
  newFileName.value = ''
  uploadProgress.value = 0
}

const handleFileUpload = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  uploading.value = true
  uploadProgress.value = 0

  try {
    const result = await filesStore.uploadFile(file, newFileName.value || undefined)
    ElMessage.success(`File "${result.name}" uploaded successfully`)
    showAddDialog.value = false
    router.push(`/files/${result.id}`)
  } catch (error) {
    ElMessage.error('Failed to upload file')
  } finally {
    uploading.value = false
  }
}

const addByPath = async () => {
  if (!newFilePath.value.trim()) {
    ElMessage.warning('Please enter a file path')
    return
  }

  try {
    const result = await filesStore.createFile({
      name: newFileName.value || newFilePath.value.split('/').pop() || 'Unnamed',
      path: newFilePath.value,
    })
    ElMessage.success(`File "${result.name}" added successfully`)
    showAddDialog.value = false
    router.push(`/files/${result.id}`)
  } catch (error) {
    // Error handled in store
  }
}

const deleteFile = async (file: GCFile) => {
  try {
    await ElMessageBox.confirm(
      `Are you sure you want to delete "${file.name}"? This will also delete all associated events and statistics.`,
      'Delete File',
      { type: 'warning' }
    )

    await filesStore.deleteFile(file.id)
    ElMessage.success(`File "${file.name}" deleted`)
  } catch (error) {
    // Cancelled or error
  }
}

const pauseFile = async (file: GCFile) => {
  try {
    await filesStore.pauseFile(file.id)
    ElMessage.success(`Monitoring paused for "${file.name}"`)
  } catch (error) {
    // Error handled in store
  }
}

const resumeFile = async (file: GCFile) => {
  try {
    await filesStore.resumeFile(file.id)
    ElMessage.success(`Monitoring resumed for "${file.name}"`)
  } catch (error) {
    // Error handled in store
  }
}

const viewFile = (file: GCFile) => {
  router.push(`/files/${file.id}`)
}

const getStatusType = (status: FileStatus) => {
  switch (status) {
    case 'active': return 'success'
    case 'paused': return 'warning'
    case 'parsing': return 'primary'
    case 'completed': return 'info'
    case 'failed': return 'danger'
    default: return 'info'
  }
}
</script>

<template>
  <div class="files-page">
    <div class="page-header">
      <div class="header-content">
        <h1>Files</h1>
        <p class="subtitle">Manage and monitor your GC log files</p>
      </div>
      <div class="header-actions">
        <el-button @click="openAddDialog('path')">
          <el-icon><el-icon-folder-add /></el-icon>
          Add Path
        </el-button>
        <el-button type="primary" @click="openAddDialog('upload')">
          <el-icon><el-icon-upload /></el-icon>
          Upload File
        </el-button>
      </div>
    </div>

    <div class="filters">
      <el-select
        v-model="statusFilter"
        placeholder="Filter by status"
        clearable
        style="width: 200px"
      >
        <el-option label="All" value="" />
        <el-option label="Active" value="active" />
        <el-option label="Paused" value="paused" />
        <el-option label="Parsing" value="parsing" />
        <el-option label="Completed" value="completed" />
        <el-option label="Failed" value="failed" />
      </el-select>
    </div>

    <div v-if="loading" class="loading-state">
      Loading files...
    </div>

    <div v-else-if="filteredFiles.length === 0" class="empty-state">
      <el-icon :size="64"><el-icon-folder-add /></el-icon>
      <h2>No files found</h2>
      <p v-if="statusFilter">No files match the selected filter</p>
      <p v-else>Add a GC log file to start monitoring</p>
    </div>

    <div v-else class="files-table">
      <el-table :data="filteredFiles" style="width: 100%">
        <el-table-column label="Name" min-width="200">
          <template #default="{ row }">
            <div class="file-name-cell" @click="viewFile(row)">
              <span class="file-name">{{ row.name }}</span>
              <span class="file-path">{{ row.path }}</span>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="Size" width="120" align="right">
          <template #default="{ row }">
            {{ formatBytes(row.size) }}
          </template>
        </el-table-column>

        <el-table-column label="Status" width="120">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ row.status }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="Collector" width="120">
          <template #default="{ row }">
            {{ row.metadata?.collectorType || '-' }}
          </template>
        </el-table-column>

        <el-table-column label="Last Modified" width="180">
          <template #default="{ row }">
            {{ formatTimestamp(new Date(row.updatedAt).getTime()) }}
          </template>
        </el-table-column>

        <el-table-column label="Actions" width="180" fixed="right">
          <template #default="{ row }">
            <el-button-group>
              <el-button
                v-if="row.status === 'active'"
                size="small"
                @click="pauseFile(row)"
              >
                <el-icon><el-icon-video-pause /></el-icon>
              </el-button>
              <el-button
                v-if="row.status === 'paused'"
                size="small"
                @click="resumeFile(row)"
              >
                <el-icon><el-icon-video-play /></el-icon>
              </el-button>
              <el-button size="small" @click="viewFile(row)">
                View
              </el-button>
              <el-button size="small" type="danger" @click="deleteFile(row)">
                <el-icon><el-icon-delete /></el-icon>
              </el-button>
            </el-button-group>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- Add File Dialog -->
    <el-dialog
      v-model="showAddDialog"
      :title="addMode === 'path' ? 'Add File Path' : 'Upload File'"
      width="500px"
    >
      <div v-if="addMode === 'path'" class="add-form">
        <el-form label-width="100px">
          <el-form-item label="File Path">
            <el-input
              v-model="newFilePath"
              placeholder="/var/log/app/gc.log"
            />
          </el-form-item>
          <el-form-item label="Display Name">
            <el-input
              v-model="newFileName"
              placeholder="Optional display name"
            />
          </el-form-item>
        </el-form>
      </div>

      <div v-else class="upload-form">
        <el-form label-width="100px">
          <el-form-item label="Display Name">
            <el-input
              v-model="newFileName"
              placeholder="Optional display name"
            />
          </el-form-item>
          <el-form-item label="File">
            <input
              type="file"
              accept=".log,.txt"
              @change="handleFileUpload"
              style="width: 100%"
            />
          </el-form-item>
        </el-form>
        <el-progress
          v-if="uploading"
          :percentage="uploadProgress"
          :stroke-width="8"
          style="margin-top: 16px"
        />
      </div>

      <template #footer v-if="addMode === 'path'">
        <el-button @click="showAddDialog = false">Cancel</el-button>
        <el-button type="primary" @click="addByPath">Add File</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style lang="scss" scoped>
.files-page {
  max-width: 1400px;
  margin: 0 auto;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: var(--spacing-xl);

  h1 {
    font-size: var(--text-3xl);
    font-weight: 700;
    margin: 0 0 var(--spacing-xs);
    letter-spacing: -0.02em;
  }

  .subtitle {
    color: var(--text-secondary);
    margin: 0;
  }
}

.header-actions {
  display: flex;
  gap: var(--spacing-sm);
}

.filters {
  margin-bottom: var(--spacing-lg);
}

.loading-state,
.empty-state {
  padding: var(--spacing-2xl);
  text-align: center;
  color: var(--text-muted);
  background: var(--bg-secondary);
  border-radius: var(--radius-lg);
  border: 1px solid var(--border-color);

  .el-icon {
    margin-bottom: var(--spacing-md);
  }

  h2 {
    margin: 0 0 var(--spacing-sm);
  }

  p {
    margin: 0;
  }
}

.files-table {
  background: var(--bg-secondary);
  border-radius: var(--radius-lg);
  border: 1px solid var(--border-color);
  overflow: hidden;
}

.file-name-cell {
  cursor: pointer;

  &:hover {
    color: var(--accent-primary);
  }
}

.file-name {
  display: block;
  font-weight: 500;
}

.file-path {
  display: block;
  font-size: var(--text-xs);
  color: var(--text-muted);
}

.add-form,
.upload-form {
  padding: var(--spacing-md) 0;
}
</style>
