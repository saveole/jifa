<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  House as ElIconHouse,
  Folder as ElIconFolder,
  Plus as ElIconPlus,
} from '@element-plus/icons-vue'
import { useFilesStore } from '@/stores/files'
import { formatBytes } from '@/api/client'

defineProps<{
  collapsed: boolean
}>()

const route = useRoute()
const router = useRouter()
const filesStore = useFilesStore()

const navItems = [
  { path: '/', icon: ElIconHouse, label: 'Dashboard' },
  { path: '/files', icon: ElIconFolder, label: 'Files' },
]

const files = computed(() => filesStore.files)

const isActive = (path: string) => {
  return route.path === path
}

const isFileActive = (fileId: string) => {
  return route.params.id === fileId
}

const navigate = (path: string) => {
  router.push(path)
}

const navigateToFile = (fileId: string) => {
  router.push(`/files/${fileId}`)
}

const addFile = () => {
  router.push('/files')
}
</script>

<template>
  <aside class="app-sidebar" :class="{ collapsed }">
    <nav class="sidebar-nav">
      <ul class="nav-list">
        <li v-for="item in navItems" :key="item.path">
          <button
            class="nav-item"
            :class="{ active: isActive(item.path) }"
            @click="navigate(item.path)"
          >
            <el-icon class="nav-icon"><component :is="item.icon" /></el-icon>
            <span v-if="!collapsed" class="nav-label">{{ item.label }}</span>
          </button>
        </li>
      </ul>
    </nav>

    <div v-if="!collapsed" class="sidebar-section">
      <div class="section-header">
        <span class="section-title">Monitored Files</span>
        <button class="add-button" @click="addFile">
          <el-icon><el-icon-plus /></el-icon>
        </button>
      </div>

      <div v-if="filesStore.loading" class="loading-indicator">
        Loading...
      </div>

      <ul v-else-if="files.length > 0" class="file-list">
        <li v-for="file in files" :key="file.id">
          <button
            class="file-item"
            :class="{ active: isFileActive(file.id) }"
            @click="navigateToFile(file.id)"
          >
            <div class="file-info">
              <span class="file-name">{{ file.name }}</span>
              <span class="file-meta">
                {{ formatBytes(file.size) }} · {{ file.status }}
              </span>
            </div>
            <div
              v-if="file.status === 'active'"
              class="status-dot active"
            ></div>
            <div
              v-else-if="file.status === 'parsing'"
              class="status-dot parsing"
            ></div>
          </button>
        </li>
      </ul>

      <div v-else class="empty-state">
        <p>No files yet</p>
        <button class="link-button" @click="addFile">
          Add your first file
        </button>
      </div>
    </div>
  </aside>
</template>

<style lang="scss" scoped>
.app-sidebar {
  width: var(--sidebar-width);
  min-width: var(--sidebar-width);
  background: var(--bg-secondary);
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  transition: width 0.3s ease, min-width 0.3s ease;
  overflow: hidden;

  &.collapsed {
    width: var(--sidebar-collapsed-width);
    min-width: var(--sidebar-collapsed-width);
  }
}

.sidebar-nav {
  padding: var(--spacing-sm);
  border-bottom: 1px solid var(--border-color);
}

.nav-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  width: 100%;
  padding: var(--spacing-sm) var(--spacing-md);
  background: transparent;
  border: none;
  border-radius: var(--radius-md);
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.2s ease;
  text-align: left;

  &:hover {
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }

  &.active {
    background: var(--accent-light);
    color: var(--accent-primary);
    font-weight: 500;
  }
}

.nav-icon {
  flex-shrink: 0;
}

.nav-label {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sidebar-section {
  flex: 1;
  overflow-y: auto;
  padding: var(--spacing-sm);
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--spacing-sm) var(--spacing-md);
  margin-bottom: var(--spacing-sm);
}

.section-title {
  font-size: var(--text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-muted);
}

.add-button {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  background: transparent;
  border: none;
  border-radius: var(--radius-sm);
  color: var(--text-muted);
  cursor: pointer;
  transition: all 0.2s ease;

  &:hover {
    background: var(--bg-tertiary);
    color: var(--accent-primary);
  }
}

.loading-indicator {
  padding: var(--spacing-lg);
  text-align: center;
  color: var(--text-muted);
  font-size: var(--text-sm);
}

.file-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.file-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: var(--spacing-sm) var(--spacing-md);
  background: transparent;
  border: none;
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: all 0.2s ease;
  text-align: left;

  &:hover {
    background: var(--bg-tertiary);
  }

  &.active {
    background: var(--accent-light);
  }
}

.file-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  flex: 1;
}

.file-name {
  font-size: var(--text-sm);
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.file-meta {
  font-size: var(--text-xs);
  color: var(--text-muted);
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;

  &.active {
    background: var(--success);
    box-shadow: 0 0 6px var(--success);
  }

  &.parsing {
    background: var(--warning);
    animation: pulse 1.5s infinite;
  }
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

.empty-state {
  padding: var(--spacing-lg);
  text-align: center;
  color: var(--text-muted);

  p {
    margin: 0 0 var(--spacing-sm);
    font-size: var(--text-sm);
  }
}

.link-button {
  background: none;
  border: none;
  color: var(--accent-primary);
  cursor: pointer;
  font-size: var(--text-sm);
  padding: 0;

  &:hover {
    text-decoration: underline;
  }
}
</style>
