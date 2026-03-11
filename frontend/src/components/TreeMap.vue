<script lang="ts" setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'
import type { FolderNode } from '../App.vue'

const props = defineProps<{
  data: FolderNode | null
}>()

const emit = defineEmits<{
  (e: 'nodeSelect', node: FolderNode): void
}>()

const chartEl = ref<HTMLDivElement | null>(null)
let chart: echarts.ECharts | null = null

function formatSize(bytes: number): string {
  if (bytes >= 1e9) return (bytes / 1e9).toFixed(1) + ' GB'
  if (bytes >= 1e6) return (bytes / 1e6).toFixed(1) + ' MB'
  if (bytes >= 1e3) return (bytes / 1e3).toFixed(1) + ' KB'
  return bytes + ' B'
}

onMounted(() => {
  if (!chartEl.value) return

  chart = echarts.init(chartEl.value, 'dark')

  chart.on('click', (params: echarts.ECElementEvent) => {
    if (params.data) {
      emit('nodeSelect', params.data as FolderNode)
    }
  })

  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  chart?.dispose()
  window.removeEventListener('resize', handleResize)
})

function handleResize() {
  chart?.resize()
}

watch(
  () => props.data,
  (data) => {
    if (!chart) return
    if (!data) {
      chart.clear()
      return
    }

    chart.setOption({
      backgroundColor: '#0f0f1e',
      tooltip: {
        formatter: (params: any) => {
          const node = params.data as FolderNode
          return `<b>${node.name}</b><br/>${node.path}<br/>${formatSize(node.value)}`
        },
      },
      series: [
        {
          type: 'treemap',
          data: [data],
          width: '100%',
          height: '100%',
          roam: false,
          // ドリルダウンはクリックで発火させず、選択のみ
          nodeClick: false,
          breadcrumb: { show: false },
          colorMappingBy: 'value',
          // 小さい値=緑、大きい値=赤
          color: ['#22c55e', '#faad14', '#ef4444'],
          label: {
            show: true,
            fontSize: 12,
            color: '#fff',
            formatter: (params: any) => {
              return `${params.name}\n${formatSize(params.value)}`
            },
          },
          upperLabel: {
            show: true,
            height: 26,
            fontSize: 12,
            color: '#fff',
          },
          itemStyle: {
            borderColor: '#0f0f1e',
            borderWidth: 1,
            gapWidth: 1,
          },
          emphasis: {
            itemStyle: {
              shadowBlur: 12,
              shadowColor: 'rgba(99,102,241,0.6)',
              borderColor: '#6366f1',
              borderWidth: 2,
            },
          },
          levels: [
            {
              // L0: ルート（ドライブ）
              itemStyle: {
                borderColor: '#0f0f1e',
                borderWidth: 4,
                gapWidth: 4,
              },
              upperLabel: { show: false },
            },
            {
              // L1: トップレベルディレクトリ
              itemStyle: {
                borderColor: '#1a1a2e',
                borderWidth: 2,
                gapWidth: 2,
              },
            },
            {
              // L2: サブディレクトリ
              itemStyle: {
                borderColor: '#252540',
                borderWidth: 1,
                gapWidth: 1,
              },
            },
          ],
        },
      ],
    })
  },
)
</script>

<template>
  <div ref="chartEl" class="chart" />
</template>

<style scoped>
.chart {
  width: 100%;
  height: 100%;
}
</style>
