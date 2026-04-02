<script setup lang="ts">
import { useRouter } from 'vue-router'
import {
  Menu as ElIconMenu,
  Sunny as ElIconSunny,
  Moon as ElIconMoon,
  Document as ElIconDocument,
} from '@element-plus/icons-vue'

defineProps<{
  isDark: boolean
}>()

const emit = defineEmits<{
  (e: 'toggle-theme'): void
  (e: 'toggle-sidebar'): void
}>()

const router = useRouter()

const navigateHome = () => {
  router.push('/')
}
</script>

<template>
  <header class="app-header">
    <div class="header-left">
      <button class="menu-toggle" @click="emit('toggle-sidebar')">
        <el-icon><el-icon-menu /></el-icon>
      </button>
      <div class="brand" @click="navigateHome">
        <div class="brand-icon">
          <el-icon :size="24"><el-icon-document /></el-icon>
        </div>
        <span class="brand-text">GC Log Analyzer</span>
      </div>
    </div>

    <div class="header-right">
      <button class="theme-toggle" @click="emit('toggle-theme')">
        <el-icon v-if="isDark"><el-icon-sunny /></el-icon>
        <el-icon v-else><el-icon-moon /></el-icon>
      </button>
    </div>
  </header>
</template>

<style lang="scss" scoped>
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: var(--header-height);
  padding: 0 var(--spacing-md);
  background: var(--bg-secondary);
  border-bottom: 1px solid var(--border-color);
  z-index: 100;
}

.header-left {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
}

.menu-toggle,
.theme-toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  background: transparent;
  border: none;
  border-radius: var(--radius-md);
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.2s ease;

  &:hover {
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }
}

.brand {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  cursor: pointer;
  user-select: none;
}

.brand-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  background: var(--accent-primary);
  border-radius: var(--radius-md);
  color: white;
}

.brand-text {
  font-size: var(--text-lg);
  font-weight: 600;
  color: var(--text-primary);
  letter-spacing: -0.02em;
}

.header-right {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
}
</style>
