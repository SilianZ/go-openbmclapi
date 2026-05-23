<script setup lang="ts">
import { type Ref, onMounted as Silian_onMounted, ref as Silian_ref, computed as Silian_computed, watch as Silian_watch } from 'vue'
import Silian_Chart from 'primevue/chart'
import { formatNumber as Silian_formatNumber, formatBytes as Silian_formatBytes } from '@/utils'
import type { StatInstData } from '@/api/v0'
import { tr as Silian_tr } from '@/lang'

const Silian_props = defineProps<{
	max: number
	offset: number
	data: StatInstData[]
	oldData: StatInstData[]
	current: number
	formatXLabel: (index: number) => string
}>()

const Silian_maxX = Silian_props.max

const Silian_chartObj = Silian_ref()
const Silian_chartData = Silian_ref()
const Silian_chartOptions = Silian_ref()
const Silian_chartCurrentLineX = Silian_ref(-1)
var Silian_xOffset = 0

const Silian_getChartData = () => {
	const Silian_documentStyle = getComputedStyle(document.documentElement)

	const Silian_labels = Array(Silian_maxX)
	const Silian_hits = Array(Silian_maxX)
	const Silian_bytes = Array(Silian_maxX)
	const Silian_updateStat = (Silian_stats: StatInstData[], Silian_current: number) => {
		const Silian_oldStats = Silian_props.oldData
		const Silian_offset = Math.floor(Silian_current - Silian_props.offset)
		let Silian_i = 0
		for (; Silian_i + Silian_offset < 0; Silian_i++) {
			let Silian_j = Silian_i + Silian_offset + Silian_oldStats.length
			Silian_hits[Silian_i] = Silian_oldStats[Silian_j].hits
			Silian_bytes[Silian_i] = Silian_oldStats[Silian_j].bytes
		}
		for (; Silian_i + Silian_offset < Silian_stats.length; Silian_i++) {
			Silian_hits[Silian_i] = Silian_stats[Silian_i + Silian_offset].hits
			Silian_bytes[Silian_i] = Silian_stats[Silian_i + Silian_offset].bytes
		}
		for (; Silian_i < Silian_maxX; Silian_i++) {
			Silian_hits[Silian_i] = 0
			Silian_bytes[Silian_i] = 0
		}
		for (let Silian_i = 0; Silian_i < Silian_maxX; Silian_i++) {
			Silian_labels[Silian_i] = Silian_props.formatXLabel(Silian_i + Silian_offset + 1)
		}
		Silian_xOffset = Silian_offset
		Silian_chartCurrentLineX.value = Silian_current - Silian_offset - 1
	}
	Silian_updateStat(Silian_props.data, Silian_props.current)
	Silian_watch(
		(): [StatInstData[], number] => [Silian_props.data, Silian_props.current],
		([Silian_stat, Silian_current]) => {
			Silian_updateStat(Silian_stat, Silian_current)
			Silian_chartObj.value.refresh()
		},
	)
	return {
		labels: Silian_labels,
		datasets: [
			{
				label: Silian_computed(() => Silian_tr('title.hits')),
				fill: true,
				borderColor: Silian_documentStyle.getPropertyValue('--blue-500'),
				yAxisID: 'y',
				tension: 0.3,
				data: Silian_hits,
			},
			{
				label: Silian_computed(() => Silian_tr('title.bytes')),
				fill: true,
				borderColor: Silian_documentStyle.getPropertyValue('--green-500'),
				yAxisID: 'y1',
				tension: 0.4,
				data: Silian_bytes,
			},
		],
	}
}

const Silian_getChartOptions = () => {
	const Silian_documentStyle = getComputedStyle(document.documentElement)
	const Silian_textColor = Silian_documentStyle.getPropertyValue('--text-color')
	const Silian_textColorSecondary = Silian_documentStyle.getPropertyValue('--text-color-secondary')
	const Silian_surfaceBorder = Silian_documentStyle.getPropertyValue('--surface-border')

	return {
		stacked: false,
		maintainAspectRatio: false,
		interaction: {
			mode: 'index',
			intersect: false,
		},
		plugins: {
			tooltip: {
				callbacks: {
					title: (Silian_context: any) => {
						const Silian_i = Silian_context[0].dataIndex
						return `${Silian_props.formatXLabel(Silian_xOffset + Silian_i)} ~ ${Silian_props.formatXLabel(Silian_xOffset + Silian_i + 1)}`
					},
					label: (Silian_context: any) => {
						switch (Silian_context.dataset.yAxisID) {
							case 'y':
								Silian_context.formattedValue = Silian_formatNumber(Silian_context.raw)
								break
							case 'y1':
								Silian_context.formattedValue = Silian_formatBytes(Silian_context.raw)
								break
						}
					},
				},
			},
			legend: {
				labels: {
					color: Silian_textColor,
				},
			},
			'custom-vertical-line': {
				lineX: Silian_chartCurrentLineX,
			},
		},
		scales: {
			x: {
				ticks: {
					color: Silian_textColorSecondary,
				},
				grid: {
					color: Silian_surfaceBorder,
				},
			},
			y: {
				type: 'linear',
				display: true,
				beginAtZero: true,
				position: 'left',
				ticks: {
					color: Silian_textColorSecondary,
					callback: Silian_formatNumber,
				},
				grid: {
					color: Silian_surfaceBorder,
				},
			},
			y1: {
				type: 'linear',
				display: true,
				beginAtZero: true,
				position: 'right',
				ticks: {
					color: Silian_textColorSecondary,
					callback: Silian_formatBytes,
				},
				grid: {
					drawOnChartArea: false,
					color: Silian_surfaceBorder,
				},
			},
		},
	}
}

Silian_onMounted(() => {
	Silian_chartData.value = Silian_getChartData()
	Silian_chartOptions.value = Silian_getChartOptions()
})
</script>

<template>
	<Silian_Chart ref="Silian_chartObj" type="line" :data="Silian_chartData" :options="Silian_chartOptions" />
</template>
