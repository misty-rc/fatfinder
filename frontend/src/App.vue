<script lang="ts" setup>
import { ref, onMounted } from 'vue'
import { EventsOn } from '../wailsjs/runtime/runtime'
import DriveSelector from './components/DriveSelector.vue'
import TreeMap from './components/TreeMap.vue'
import Sidebar from './components/Sidebar.vue'

export interface FolderNode {
  name: string
  path: string
  value: number // bytes
  children?: FolderNode[]
}

const drives = ref<string[]>([])
const treeData = ref<FolderNode | null>(null)
const selectedNode = ref<FolderNode | null>(null)
const skippedPaths = ref<string[]>([])
const scanning = ref(false)
const progress = ref('')

onMounted(() => {
  EventsOn('scan:progress', (path: string) => {
    progress.value = path
  })

  EventsOn('scan:skip', (path: string) => {
    skippedPaths.value.push(path)
  })

  EventsOn('scan:complete', (data: { tree: FolderNode; skipped: string[] }) => {
    treeData.value = data.tree
    skippedPaths.value = data.skipped ?? []
    scanning.value = false
    progress.value = ''
  })

  EventsOn('scan:cancelled', () => {
    scanning.value = false
    progress.value = 'キャンセルしました'
  })

  EventsOn('scan:error', (err: string) => {
    scanning.value = false
    progress.value = `エラー: ${err}`
  })
})

function handleScan(path: string) {
  treeData.value = null
  selectedNode.value = null
  skippedPaths.value = []
  scanning.value = true
  progress.value = 'スキャン開始中...'
}

function handleCancel() {
  scanning.value = false
}

function handleNodeSelect(node: FolderNode) {
  selectedNode.value = node
}
</script>

<template>
  <div class="layout">
    <header class="header">
      <span class="logo">🔍 fatfinder</span>
      <DriveSelector
        :scanning="scanning"
        @scan="handleScan"
        @cancel="handleCancel"
      />
    </header>

    <main class="main">
      <div class="treemap-area">
        <TreeMap :data="treeData" @node-select="handleNodeSelect" />
        <div v-if="!treeData && !scanning" class="placeholder">
          ドライブを選択してスキャンを開始してください
        </div>
        <div v-if="scanning" class="scanning-overlay">
          <div class="spinner" />
          <div class="scanning-path">{{ progress }}</div>
        </div>
      </div>

      <Sidebar
        :selected-node="selectedNode"
        :skipped-paths="skippedPaths"
        @open-in-explorer="(path: string) => { /* handled in Sidebar */ }"
      />
    </main>

    <footer class="footer" v-if="progress && !scanning">
      {{ progress }}
    </footer>
  </div>
</template>

<style scoped>
.layout {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: var(--bg-base);
}

.header {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 10px 16px;
  background: var(--bg-surface);
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.logo {
  font-size: 16px;
  font-weight: 700;
  color: var(--accent-hover);
  letter-spacing: 0.5px;
  user-select: none;
}

.main {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.treemap-area {
  position: relative;
  flex: 1;
  overflow: hidden;
}

.placeholder {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
  font-size: 15px;
}

.scanning-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 16px;
  background: rgba(15, 15, 30, 0.75);
}

.spinner {
  width: 40px;
  height: 40px;
  border: 3px solid var(--border);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.scanning-path {
  max-width: 600px;
  color: var(--text-secondary);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.footer {
  padding: 6px 16px;
  font-size: 12px;
  color: var(--text-secondary);
  background: var(--bg-surface);
  border-top: 1px solid var(--border);
  flex-shrink: 0;
}
</style>
