<script lang="ts" setup>
import { ref, onMounted } from 'vue'
import { EventsOn } from '../wailsjs/runtime/runtime'
import { GetSettings } from '../wailsjs/go/main/App'
import DriveSelector from './components/DriveSelector.vue'
import TreeMap from './components/TreeMap.vue'
import Sidebar from './components/Sidebar.vue'

export interface FolderNode {
  name: string
  path: string
  value: number // bytes
  children?: FolderNode[]
}

const treeData = ref<FolderNode | null>(null)
const selectedNode = ref<FolderNode | null>(null)
const skippedPaths = ref<string[]>([])
const scanning = ref(false)
const progress = ref('')
const theme = ref('dark')

// キャッシュ関連
const isCached = ref(false)
const cachedAt = ref('')

onMounted(async () => {
  // 設定読み込み & テーマ適用
  const settings = await GetSettings()
  theme.value = settings.theme || 'dark'
  document.documentElement.setAttribute('data-theme', theme.value)

  EventsOn('scan:progress', (path: string) => {
    progress.value = path
  })

  EventsOn('scan:skip', (path: string) => {
    skippedPaths.value.push(path)
  })

  // キャッシュヒット: 即座に表示しつつバックグラウンド更新が続く
  EventsOn('scan:cached', (data: { tree: FolderNode; scannedAt: string }) => {
    treeData.value = data.tree
    isCached.value = true
    cachedAt.value = data.scannedAt
    progress.value = 'バックグラウンドで更新中...'
  })

  // スキャン完了: キャッシュ表示を新鮮なデータで置き換える
  EventsOn('scan:complete', (data: { tree: FolderNode; skipped: string[] }) => {
    treeData.value = data.tree
    skippedPaths.value = data.skipped ?? []
    scanning.value = false
    isCached.value = false
    cachedAt.value = ''
    progress.value = ''
  })

  EventsOn('scan:cancelled', () => {
    scanning.value = false
    isCached.value = false
    progress.value = 'キャンセルしました'
  })

  EventsOn('scan:error', (err: string) => {
    scanning.value = false
    isCached.value = false
    progress.value = `エラー: ${err}`
  })
})

function handleScan(path: string) {
  treeData.value = null
  selectedNode.value = null
  skippedPaths.value = []
  scanning.value = true
  isCached.value = false
  cachedAt.value = ''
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
      <span class="logo">FATFINDER</span>
      <DriveSelector :scanning="scanning" @scan="handleScan" @cancel="handleCancel" />
    </header>

    <!-- キャッシュ表示バナー -->
    <div class="cache-banner" :class="{ active: isCached }">
      <span class="cache-icon">⚡</span>
      キャッシュ表示中（最終スキャン: {{ cachedAt }}）— バックグラウンドで更新中...
    </div>

    <main class="main">
      <div class="treemap-area">
        <TreeMap :data="treeData" :theme="theme" @node-select="handleNodeSelect" />

        <!-- キャッシュなし かつ スキャン中 → オーバーレイ表示 -->
        <div v-if="scanning && !treeData" class="scanning-overlay">
          <div class="spinner" />
          <div class="scanning-path">{{ progress }}</div>
        </div>

        <!-- 未スキャン -->
        <div v-if="!treeData && !scanning" class="placeholder">
          ドライブを選択してスキャンを開始してください
        </div>
      </div>

      <Sidebar
        :selected-node="selectedNode"
        :skipped-paths="skippedPaths"
      />
    </main>

    <footer class="footer">
      <span v-if="progress && (!scanning || isCached)">{{ progress }}</span>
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
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 3px;
  text-transform: uppercase;
  color: var(--accent-hover);
  text-shadow:
    0 0 6px var(--accent),
    0 0 14px color-mix(in srgb, var(--accent) 50%, transparent);
  user-select: none;
}

.cache-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 28px;
  padding: 0 16px;
  font-size: 12px;
  flex-shrink: 0;
  border-bottom: 1px solid var(--border);
  color: transparent;
  background: transparent;
  transition: none;
  overflow: hidden;
}

.cache-banner.active {
  background: color-mix(in srgb, var(--success) 12%, var(--bg-base));
  border-bottom-color: color-mix(in srgb, var(--success) 35%, transparent);
  color: var(--success);
}

.cache-icon {
  font-size: 14px;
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
  background: color-mix(in srgb, var(--bg-base) 85%, transparent);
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
  height: 28px;
  padding: 0 16px;
  font-size: 12px;
  line-height: 28px;
  color: var(--text-secondary);
  background: var(--bg-surface);
  border-top: 1px solid var(--border);
  flex-shrink: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
