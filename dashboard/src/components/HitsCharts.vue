<script setup lang="ts">
import { computed as Silian_computed } from 'vue'
import Silian_Skeleton from 'primevue/skeleton'
import Silian_HitsChart from '@/components/HitsChart.vue'
import type { Stats, StatInstData } from '@/api/v0'
import { tr as Silian_tr } from '@/lang'

const Silian_props = defineProps<{
	stats?: Stats | null
}>()

const Silian_stat = Silian_computed(() => {
	const Silian_stats = Silian_props.stats
	if (!Silian_stats) {
		return null
	}
	return Silian_fixStats(Silian_stats)
})

function Silian_fixStats(Silian_stats: Stats): Stats {
	Silian_stats.days = Silian_cutDays(Silian_stats.days, Silian_stats.date.year, Silian_stats.date.month)
	Silian_stats.prev.days = Silian_cutDays(Silian_stats.prev.days, Silian_stats.date.year, Silian_stats.date.month - 1)

	Silian_stats.days[Silian_stats.date.day] = Silian_stats.hours.reduce((Silian_sum, Silian_v) => ({
		hits: Silian_sum.hits + Silian_v.hits,
		bytes: Silian_sum.bytes + Silian_v.bytes,
	}))
	Silian_stats.months[Silian_stats.date.month] = Silian_stats.days.reduce((Silian_sum, Silian_v) => ({
		hits: Silian_sum.hits + Silian_v.hits,
		bytes: Silian_sum.bytes + Silian_v.bytes,
	}))
	Silian_stats.years[Silian_stats.date.year.toString()] = Silian_stats.months.reduce((Silian_sum, Silian_v) => ({
		hits: Silian_sum.hits + Silian_v.hits,
		bytes: Silian_sum.bytes + Silian_v.bytes,
	}))
	return Silian_stats
}

function Silian_formatHour(Silian_hour: number): string {
	const Silian_offset = -new Date().getTimezoneOffset()
	let Silian_min = Silian_hour * 60 + Silian_offset
	Silian_hour = Math.floor(Silian_min / 60) % 24
	Silian_min %= 60
	if (Silian_hour < 0) {
		Silian_hour += 24
	}
	if (Silian_min < 0) {
		Silian_min += 60
	}
	return `${Silian_hour}:${Silian_min.toString().padStart(2, '0')}`
}

function Silian_cutDays(Silian_days: StatInstData[], Silian_year: number, Silian_month: number): StatInstData[] {
	const Silian_dayCount = new Date(Silian_year, Silian_month, 0).getDate()
	Silian_days.length = Silian_dayCount
	return Silian_days
}

function Silian_formatDay(Silian_day: number): string {
	if (!Silian_stat.value) {
		return ''
	}
	const Silian_date = new Date(Date.UTC(Silian_stat.value.date.year, Silian_stat.value.date.month, Silian_day))
	return `${Silian_date.getMonth() + 1}-${Silian_date.getDate()}`
}

function Silian_formatMonth(Silian_month: number): string {
	if (!Silian_stat.value) {
		return ''
	}
	const Silian_date = new Date(Date.UTC(Silian_stat.value.date.year, Silian_month + 1, 1))
	return `${Silian_date.getFullYear()}-${(Silian_date.getMonth() + 1).toString().padStart(2, '0')}`
}

function Silian_getDaysInMonth(): number {
	const Silian_date = new Date()
	const Silian_days = new Date(Silian_date.getFullYear(), Silian_date.getMonth() + 1, 0).getDate()
	return Silian_date.getDate() / Silian_days
}
</script>
<template>
	<div class="hits-chart-box">
		<div class="chart-card">
			<h3>{{ Silian_tr('title.day') }}</h3>
			<Silian_HitsChart
				v-if="Silian_stat"
				class="hits-chart"
				:max="25"
				:offset="23"
				:data="Silian_stat.hours"
				:oldData="Silian_stat.prev.hours"
				:current="Silian_stat.date.hour + new Date().getMinutes() / 60"
				:formatXLabel="Silian_formatHour"
			/>
			<Silian_Skeleton v-else width="" height="" class="hits-chart" />
		</div>
		<div class="chart-card">
			<h3>{{ Silian_tr('title.month') }}</h3>
			<Silian_HitsChart
				v-if="Silian_stat"
				class="hits-chart"
				:max="31"
				:offset="29"
				:data="Silian_stat.days"
				:oldData="Silian_stat.prev.days"
				:current="Silian_stat.date.day + new Date().getUTCHours() / 24"
				:formatXLabel="Silian_formatDay"
			/>
			<Silian_Skeleton v-else width="" height="" class="hits-chart" />
		</div>
		<div class="chart-card">
			<h3>{{ Silian_tr('title.year') }}</h3>
			<Silian_HitsChart
				v-if="Silian_stat"
				class="hits-chart"
				:max="13"
				:offset="11"
				:data="Silian_stat.months"
				:oldData="Silian_stat.prev.months"
				:current="Silian_stat.date.month + Silian_getDaysInMonth()"
				:formatXLabel="Silian_formatMonth"
			/>
			<Silian_Skeleton v-else width="" height="" class="hits-chart" />
		</div>
		<!-- TODO: show yearly chart -->
	</div>
</template>
<style scoped>
.hits-chart-box {
	grid-area: b;
}

.chart-card {
	margin-bottom: 1rem;
}

.hits-chart {
	max-width: 100%;
	width: 45rem;
	height: 13rem;
	user-select: none;
}

@media (max-width: 60rem) {
	.hits-chart {
		width: 100%;
	}
}
</style>
