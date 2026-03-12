<script lang="ts" setup>
import { ref } from 'vue'
import { OpenInExplorer } from '../../wailsjs/go/main/App'
import type { FolderNode } from '../App.vue'

const props = defineProps<{
  selectedNode: FolderNode | null
  skippedPaths: string[]
}>()

const skippedOpen = ref(false)

function formatSize(bytes: number): string {
  if (bytes >= 1e9) return (bytes / 1e9).toFixed(2) + ' GB'
  if (bytes >= 1e6) return (bytes / 1e6).toFixed(2) + ' MB'
  if (bytes >= 1e3) return (bytes / 1e3).toFixed(2) + ' KB'
  return bytes + ' B'
}

async function openFolder() {
  if (props.selectedNode) {
    await OpenInExplorer(props.selectedNode.path)
  }
}
</script>

<template>
  <aside class="sidebar">
    <!-- 選択フォルダの詳細 -->
    <section class="section">
      <h3 class="section-title">詳細</h3>

      <template v-if="selectedNode">
        <div class="detail-item">
          <span class="detail-label">名前</span>
          <span class="detail-value name">{{ selectedNode.name }}</span>
        </div>
        <div class="detail-item">
          <span class="detail-label">パス</span>
          <span class="detail-value path">{{ selectedNode.path }}</span>
        </div>
        <div class="detail-item">
          <span class="detail-label">サイズ</span>
          <span class="detail-value size">{{ formatSize(selectedNode.value) }}</span>
        </div>
        <div class="detail-item" v-if="selectedNode.children">
          <span class="detail-label">サブディレクトリ数</span>
          <span class="detail-value">{{ selectedNode.children.filter(c => c.name !== '(ファイル)').length }}</span>
        </div>

        <button class="btn-explorer" @click="openFolder">
          エクスプローラで開く
        </button>
      </template>

      <p v-else class="empty-text">フォルダをクリックして選択</p>
    </section>

    <!-- アクセス拒否ログ（アコーディオン） -->
    <section class="section accordion" :class="{ open: skippedOpen }" v-if="skippedPaths.length > 0">
      <button class="accordion-header" @click="skippedOpen = !skippedOpen" :aria-expanded="skippedOpen">
        <span class="accordion-label">
          アクセス拒否
          <span class="badge">{{ skippedPaths.length }}</span>
        </span>
        <span class="chevron" :class="{ open: skippedOpen }">›</span>
      </button>

      <ul v-if="skippedOpen" class="skipped-list">
        <li v-for="p in skippedPaths" :key="p" class="skipped-item">{{ p }}</li>
      </ul>
    </section>
  </aside>
</template>

<style scoped>
.sidebar {
  width: 280px;
  flex-shrink: 0;
  background: var(--bg-surface);
  border-left: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.section {
  padding: 14px;
  border-bottom: 1px solid var(--border);
}

.section.accordion {
  padding: 0;
  flex-shrink: 0;
}

/* 展開時はサイドバーの残り高さをすべて使う */
.section.accordion.open {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.section-title {
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.8px;
  color: var(--text-secondary);
  margin-bottom: 12px;
  display: flex;
  align-items: center;
  gap: 6px;
}

/* アコーディオン */
.accordion-header {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  background: transparent;
  border-radius: 0;
  color: var(--text-secondary);
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.8px;
  cursor: pointer;
}

.accordion-header:hover {
  background: var(--bg-elevated);
  color: var(--text-primary);
}

.accordion-label {
  display: flex;
  align-items: center;
  gap: 6px;
}

.chevron {
  font-size: 16px;
  line-height: 1;
  transition: transform 0.2s ease;
  transform: rotate(0deg);
}

.chevron.open {
  transform: rotate(90deg);
}

.badge {
  background: transparent;
  color: var(--danger);
  border: 1px solid var(--danger);
  border-radius: 4px;
  padding: 0 5px;
  font-size: 10px;
  font-weight: 600;
  line-height: 16px;
  letter-spacing: 0.3px;
  opacity: 0.85;
}

/* 詳細セクション */
.detail-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-bottom: 10px;
}

.detail-label {
  font-size: 11px;
  color: var(--text-secondary);
}

.detail-value {
  font-size: 13px;
  color: var(--text-primary);
  word-break: break-all;
}

.detail-value.size {
  font-size: 18px;
  font-weight: 700;
  color: var(--accent-hover);
}

.detail-value.name {
  font-weight: 600;
}

.btn-explorer {
  margin-top: 8px;
  width: 100%;
  background: var(--accent);
  color: #fff;
  padding: 8px;
}

.btn-explorer:hover {
  background: var(--accent-hover);
}

.empty-text {
  color: var(--text-secondary);
  font-size: 13px;
}

.skipped-list {
  list-style: none;
  flex: 1;
  overflow-y: auto;
  padding: 4px 14px 10px;
}

.skipped-item {
  font-size: 11px;
  color: var(--danger);
  padding: 4px 0;
  border-bottom: 1px solid var(--border);
  word-break: break-all;
}

.skipped-item:last-child {
  border-bottom: none;
}
</style>
