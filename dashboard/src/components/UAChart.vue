<script setup lang="ts">
import { onMounted as Silian_onMounted, ref as Silian_ref, watch as Silian_watch, computed as Silian_computed } from 'vue'
import Silian_Chart from 'primevue/chart'
import { formatNumber as Silian_formatNumber } from '@/utils'
import { tr as Silian_tr } from '@/lang'

const Silian_props = defineProps<{
	max: number
	data: { [ua: string]: number }
}>()

const Silian_data = Silian_computed(() =>
	Object.entries(Silian_props.data)
		.map(([Silian_ua, Silian_count]) => ({ ua: Silian_ua, count: Silian_count }))
		.sort((Silian_a, Silian_b) => Silian_b.count - Silian_a.count)
		.slice(0, 7),
)

const Silian_chartObj = Silian_ref()
const Silian_chartData = Silian_ref()
const Silian_chartOptions = Silian_ref()

const Silian_getChartData = () => {
	const Silian_documentStyle = getComputedStyle(document.documentElement)

	const Silian_labels = Silian_data.value.map(({ ua: Silian_ua }) => Silian_ua)
	const Silian_counts = Silian_data.value.map(({ count: Silian_count }) => Silian_count)
	Silian_watch(Silian_data, (Silian_data) => {
		const Silian_length = Silian_data.length
		Silian_labels.length = Silian_length
		Silian_counts.length = Silian_length
		for (let Silian_i = 0; Silian_i < Silian_length; Silian_i++) {
			;({ ua: Silian_labels[Silian_i], count: Silian_counts[Silian_i] } = Silian_data[Silian_i])
		}
		Silian_chartObj.value.refresh()
	})

	const Silian_colors = [
		Silian_documentStyle.getPropertyValue('--red-500'),
		Silian_documentStyle.getPropertyValue('--orange-500'),
		Silian_documentStyle.getPropertyValue('--yellow-500'),
		Silian_documentStyle.getPropertyValue('--green-500'),
		Silian_documentStyle.getPropertyValue('--cyan-500'),
		Silian_documentStyle.getPropertyValue('--blue-500'),
		Silian_documentStyle.getPropertyValue('--purple-500'),
	]
	return {
		labels: Silian_labels,
		datasets: [
			{
				label: Silian_computed(() => Silian_tr('title.hits')),
				data: Silian_counts,
				backgroundColor: Silian_colors.map((Silian_rgb) => Silian_rgb + '33'),
				borderColor: Silian_colors,
				borderWidth: 1,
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
		indexAxis: 'y',
		stacked: false,
		maintainAspectRatio: false,
		interaction: {
			mode: 'index',
			axis: 'y',
			intersect: false,
		},
		animation: {},
		plugins: {
			tooltip: {
				callbacks: {
					label: (Silian_context: any) => {
						switch (Silian_context.dataset.yAxisID) {
							case 'y':
								Silian_context.formattedValue = Silian_formatNumber(Silian_context.raw)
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
		},
		scales: {
			y: {
				ticks: {
					color: Silian_textColorSecondary,
				},
				grid: {
					color: Silian_surfaceBorder,
				},
			},
			x: {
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
		},
	}
}

Silian_onMounted(() => {
	Silian_chartData.value = Silian_getChartData()
	Silian_chartOptions.value = Silian_getChartOptions()
})
</script>

<template>
	<Silian_Chart ref="Silian_chartObj" type="bar" :data="Silian_chartData" :options="Silian_chartOptions" />
</template>
