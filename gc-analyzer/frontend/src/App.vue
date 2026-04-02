<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AppHeader from '@/components/layout/AppHeader.vue'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import { useFilesStore } from '@/stores/files'

const filesStore = useFilesStore()
const sidebarCollapsed = ref(false)
const isDark = ref(false)

const toggleSidebar = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value
}

const toggleTheme = () => {
  isDark.value = !isDark.value
  document.documentElement.setAttribute('data-theme', isDark.value ? 'dark' : 'light')
}

onMounted(async () => {
  await filesStore.fetchFiles()
})
</script>

<template>
  <div class="app-container" :class="{ 'sidebar-collapsed': sidebarCollapsed, 'dark-theme': isDark }">
    <AppHeader
      :is-dark="isDark"
      @toggle-theme="toggleTheme"
      @toggle-sidebar="toggleSidebar"
    />
    <div class="app-body">
      <AppSidebar :collapsed="sidebarCollapsed" />
      <main class="app-main">
        <router-view />
      </main>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.app-container {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  background: var(--bg-primary);
  color: var(--text-primary);
  transition: background 0.3s ease, color 0.3s ease;
}

.app-body {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.app-main {
  flex: 1;
  overflow: auto;
  padding: var(--spacing-lg);
  background: var(--bg-secondary);
}
</style>
