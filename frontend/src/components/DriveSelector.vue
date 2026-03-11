<script lang="ts" setup>
import { ref, onMounted } from 'vue'
import { GetDriveInfos, StartScan, CancelScan } from '../../wailsjs/go/main/App'

interface DriveInfo {
  path: string
  label: string
}

const props = defineProps<{
  scanning: boolean
}>()

const emit = defineEmits<{
  (e: 'scan', path: string): void
  (e: 'cancel'): void
}>()

const drives = ref<DriveInfo[]>([])
const selectedDrive = ref('')

function driveDisplay(d: DriveInfo): string {
  return d.label ? `${d.path}  ${d.label}` : d.path
}

onMounted(async () => {
  drives.value = await GetDriveInfos()
  if (drives.value.length > 0) {
    selectedDrive.value = drives.value[0].path
  }
})

async function onScan() {
  if (!selectedDrive.value) return
  emit('scan', selectedDrive.value)
  await StartScan(selectedDrive.value)
}

async function onCancel() {
  emit('cancel')
  await CancelScan()
}
</script>

<template>
  <div class="drive-selector">
    <label class="label">ドライブ:</label>
    <select v-model="selectedDrive" :disabled="scanning">
      <option v-for="d in drives" :key="d.path" :value="d.path">
        {{ driveDisplay(d) }}
      </option>
    </select>

    <button class="btn-scan" @click="onScan" :disabled="scanning || !selectedDrive">
      スキャン
    </button>

    <button class="btn-cancel" @click="onCancel" :disabled="!scanning">
      キャンセル
    </button>
  </div>
</template>

<style scoped>
.drive-selector {
  display: flex;
  align-items: center;
  gap: 8px;
}

.label {
  color: var(--text-secondary);
  font-size: 13px;
}

.btn-scan {
  background: var(--accent);
  color: #fff;
}

.btn-scan:hover:not(:disabled) {
  background: var(--accent-hover);
}

.btn-cancel {
  background: var(--bg-elevated);
  color: var(--text-secondary);
  border: 1px solid var(--border);
}

.btn-cancel:hover:not(:disabled) {
  background: var(--danger);
  color: #fff;
}
</style>
