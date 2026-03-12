<script lang="ts" setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'
import type { FolderNode } from '../App.vue'

const props = defineProps<{
  data: FolderNode | null
  theme: string
}>()

const emit = defineEmits<{
  (e: 'nodeSelect', node: FolderNode): void
}>()

// テーマごとの色設定
type ThemeConfig = {
  bgBase: string
  bgSurface: string
  bgElevated: string
  border: string
  textPrimary: string
  labelColor: string
  accent: string
  colors: string[]
  tooltipFont?: string
}

const themeConfigs: Record<string, ThemeConfig> = {
  dark: {
    bgBase: '#0f0f1e',
    bgSurface: '#1a1a2e',
    bgElevated: '#252540',
    border: '#2e2e50',
    textPrimary: '#e0e0f0',
    labelColor: '#ffffff',
    accent: '#6366f1',
    colors: ['#22c55e', '#faad14', '#ef4444'],
  },
  light: {
    bgBase: '#f5f5f7',
    bgSurface: '#ffffff',
    bgElevated: '#e8e8ed',
    border: '#d1d1d6',
    textPrimary: '#1c1c1e',
    labelColor: '#1c1c1e',
    accent: '#5856d6',
    colors: ['#34c759', '#ff9500', '#ff3b30'],
  },
  nord: {
    bgBase: '#2e3440',
    bgSurface: '#3b4252',
    bgElevated: '#434c5e',
    border: '#4c566a',
    textPrimary: '#eceff4',
    labelColor: '#eceff4',
    accent: '#88c0d0',
    colors: ['#a3be8c', '#ebcb8b', '#bf616a'],
  },
  mocha: {
    bgBase: '#1e1e2e',
    bgSurface: '#181825',
    bgElevated: '#313244',
    border: '#45475a',
    textPrimary: '#cdd6f4',
    labelColor: '#cdd6f4',
    accent: '#cba6f7',
    colors: ['#a6e3a1', '#f9e2af', '#f38ba8'],
  },
  eva: {
    bgBase: '#000000',
    bgSurface: '#0d0700',
    bgElevated: '#1c0e00',
    border: '#b83c00',
    textPrimary: '#ff7700',
    labelColor: '#ff7700',
    accent: '#ff5500',
    colors: ['#ffaa00', '#ff5500', '#ff1100'],
    tooltipFont: "'Courier New', Consolas, monospace",
  },
}

const chartEl = ref<HTMLDivElement | null>(null)
let chart: echarts.ECharts | null = null
let resizeObserver: ResizeObserver | null = null

function formatSize(bytes: number): string {
  if (bytes >= 1e9) return (bytes / 1e9).toFixed(1) + ' GB'
  if (bytes >= 1e6) return (bytes / 1e6).toFixed(1) + ' MB'
  if (bytes >= 1e3) return (bytes / 1e3).toFixed(1) + ' KB'
  return bytes + ' B'
}

function applyOption(data: FolderNode | null, themeName: string) {
  if (!chart) return
  if (!data) {
    chart.clear()
    return
  }

  const tc = themeConfigs[themeName] ?? themeConfigs.dark

  chart.setOption({
    backgroundColor: tc.bgBase,
    tooltip: {
      backgroundColor: tc.bgSurface,
      borderColor: tc.accent,
      borderWidth: 1,
      padding: [8, 12],
      textStyle: {
        color: tc.textPrimary,
        fontFamily: tc.tooltipFont,
        fontSize: 13,
      },
      extraCssText: `box-shadow: 0 0 10px ${tc.accent}55; border-radius: 4px;`,
      formatter: (params: any) => {
        const node = params.data as FolderNode
        return `<b style="color:${tc.accent}">${node.name}</b>`
          + `<div style="color:${tc.textPrimary};opacity:0.7;font-size:11px;margin:2px 0">${node.path}</div>`
          + `<div style="color:${tc.textPrimary};font-size:14px;font-weight:bold">${formatSize(node.value)}</div>`
      },
    },
    series: [
      {
        type: 'treemap',
        data: [data],
        width: '100%',
        height: '100%',
        roam: false,
        nodeClick: false,
        breadcrumb: { show: false },
        colorMappingBy: 'value',
        color: tc.colors,
        label: {
          show: true,
          fontSize: 12,
          color: tc.labelColor,
          formatter: (params: any) => `${params.name}\n${formatSize(params.value)}`,
        },
        upperLabel: {
          show: true,
          height: 26,
          fontSize: 12,
          color: tc.labelColor,
        },
        itemStyle: {
          borderColor: tc.bgBase,
          borderWidth: 1,
          gapWidth: 1,
        },
        emphasis: {
          itemStyle: {
            shadowBlur: 12,
            shadowColor: `${tc.accent}99`,
            borderColor: tc.accent,
            borderWidth: 2,
          },
        },
        levels: [
          {
            itemStyle: { borderColor: tc.bgBase, borderWidth: 4, gapWidth: 4 },
            upperLabel: { show: false },
          },
          {
            itemStyle: { borderColor: tc.bgSurface, borderWidth: 2, gapWidth: 2 },
          },
          {
            itemStyle: { borderColor: tc.bgElevated, borderWidth: 1, gapWidth: 1 },
          },
        ],
      },
    ],
  })
}

onMounted(() => {
  if (!chartEl.value) return
  chart = echarts.init(chartEl.value, 'dark')
  chart.on('click', (params: echarts.ECElementEvent) => {
    if (params.data) emit('nodeSelect', params.data as FolderNode)
  })
  resizeObserver = new ResizeObserver(() => chart?.resize())
  resizeObserver.observe(chartEl.value)
})

onUnmounted(() => {
  resizeObserver?.disconnect()
  chart?.dispose()
})

watch([() => props.data, () => props.theme], ([data, theme]) => {
  applyOption(data as FolderNode | null, theme as string)
})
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
