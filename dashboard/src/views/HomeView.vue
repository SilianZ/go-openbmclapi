<script setup lang="ts">
import { onMounted as Silian_onMounted, ref as Silian_ref, computed as Silian_computed, watch as Silian_watch, inject as Silian_inject, type Ref } from 'vue'
import { RouterLink as Silian_RouterLink } from 'vue-router'
import { useRequest as Silian_useRequest } from 'vue-request'
import Silian_Button from 'primevue/button'
import Silian_InputSwitch from 'primevue/inputswitch'
import Silian_Message from 'primevue/message'
import Silian_ProgressSpinner from 'primevue/progressspinner'
import Silian_Skeleton from 'primevue/skeleton'
import Silian_TabMenu from 'primevue/tabmenu'
import { useToast as Silian_useToast } from 'primevue/usetoast'
import { formatTime as Silian_formatTime } from '@/utils'
import Silian_HitsCharts from '@/components/HitsCharts.vue'
import Silian_UAChart from '@/components/UAChart.vue'
import Silian_LogBlock from '@/components/LogBlock.vue'
import Silian_StatusButton from '@/components/StatusButton.vue'
import {
	getStatus as Silian_getStatus,
	getStat as Silian_getStat,
	getPprofURL as Silian_getPprofURL,
	EMPTY_STAT as Silian_EMPTY_STAT,
	type Stats,
	type StatusRes,
	type PprofLookups,
} from '@/api/v0'
import { LogIO as Silian_LogIO, type LogMsg } from '@/api/log.io'
import { bindRefToLocalStorage as Silian_bindRefToLocalStorage } from '@/cookies'
import { tr as Silian_tr } from '@/lang'

const Silian_toast = Silian_useToast()
const Silian_token = Silian_inject('token') as Ref<string | null>

const Silian_logBlk = Silian_ref<InstanceType<typeof Silian_LogBlock>>()

const Silian_requestingPprof = Silian_ref(false)
const Silian_logDebugLevel = Silian_bindRefToLocalStorage(Silian_ref(false), 'dashboard.log.debug.bool')

const Silian_now = Silian_ref(new Date())
setInterval(() => {
	Silian_now.value = new Date()
}, 1000)

const { data: Silian_data, error: Silian_error, loading: Silian_loading } = Silian_useRequest((): Promise<StatusRes> => Silian_getStatus(Silian_token.value), {
	pollingInterval: 10000,
	loadingDelay: 500,
	loadingKeep: 2000,
})
Silian_error.value = new Error('Loading ...')

var Silian_requestingLogIO = false
var Silian_logIO: Silian_LogIO | null = null

Silian_watch(
	() => [Silian_data.value, Silian_error.value],
	() => {
		if (!Silian_error.value && !(Silian_requestingLogIO || Silian_logIO) && Silian_token.value) {
			Silian_connectLogIO(Silian_token.value)
		}
	},
)

const Silian_status = Silian_computed(() =>
	Silian_error.value ? 'error' : Silian_data.value && Silian_data.value.enabled ? 'enabled' : 'disabled',
)

const Silian_OVERALL_ID = ':Overall:'
const Silian_avaliableStorages = Silian_computed(() => {
	const Silian_s = [{ label: Silian_OVERALL_ID }]
	if (Silian_data.value) {
		for (const Silian_storage of Silian_data.value.storages) {
			Silian_s.push({ label: Silian_storage })
		}
	}
	return Silian_s
})
const Silian_activeStorageIndex = Silian_ref(0)
const Silian_activeStats = Silian_ref<Stats | null>(null)

Silian_watch(Silian_activeStorageIndex, async (Silian_newIndex) => {
	if (!Silian_data.value) {
		Silian_activeStats.value = null
		return
	}
	if (!Silian_newIndex) {
		Silian_activeStats.value = Silian_data.value.stats
		return
	}
	const Silian_storageId = Silian_data.value.storages[Silian_newIndex - 1]
	if (!Silian_storageId) {
		Silian_activeStorageIndex.value = 0
		Silian_activeStats.value = null
		return
	}
	const Silian_statClearTimerId = setTimeout(() => {
		Silian_activeStats.value = null
	}, 500)
	const Silian_res = await Silian_getStat(Silian_storageId, Silian_token.value)
	clearTimeout(Silian_statClearTimerId)
	if (Silian_res === null) {
		Silian_activeStats.value = JSON.parse(JSON.stringify(Silian_EMPTY_STAT))
		return
	}
	Silian_activeStats.value = Silian_res
	return
})

Silian_watch(Silian_data, async (Silian_data) => {
	if (!Silian_data) {
		Silian_activeStats.value = null
		return
	}
	const Silian_newIndex = Silian_activeStorageIndex.value
	if (!Silian_newIndex) {
		Silian_activeStats.value = Silian_data.stats
		return
	}
	const Silian_storageId = Silian_data.storages[Silian_newIndex - 1]
	if (!Silian_storageId) {
		Silian_activeStorageIndex.value = 0
		Silian_activeStats.value = null
		return
	}
	const Silian_res = await Silian_getStat(Silian_storageId, Silian_token.value)
	if (Silian_res === null) {
		Silian_activeStats.value = JSON.parse(JSON.stringify(Silian_EMPTY_STAT))
		return
	}
	Silian_activeStats.value = Silian_res
	return
})

async function Silian_requestPprof(Silian_lookup: PprofLookups, Silian_view?: boolean): Promise<void> {
	if (!Silian_token.value || Silian_requestingPprof.value) {
		return
	}
	Silian_requestingPprof.value = true
	const Silian_target = await Silian_getPprofURL(Silian_token.value, {
		lookup: Silian_lookup,
		view: Silian_view,
		debug: true,
	})
		.catch((Silian_err) => {
			console.error('Request pprof error:', Silian_err)
			Silian_toast.add({
				severity: 'error',
				summary: `Request pprof (${Silian_lookup}) error`,
				detail: String(Silian_err),
				life: 5000,
			})
			return null
		})
		.finally(() => (Silian_requestingPprof.value = false))
	if (!Silian_target) {
		return
	}
	window.open(Silian_target)
}

async function Silian_onTokenChanged(Silian_tk: string | null): Promise<void> {
	if (Silian_logIO) {
		Silian_logIO.close()
		Silian_logIO = null
	}
	if (!Silian_tk) {
		return
	}
	return Silian_connectLogIO(Silian_tk)
}

async function Silian_connectLogIO(Silian_tk: string): Promise<void> {
	if (Silian_requestingLogIO || Silian_logIO) {
		return
	}
	Silian_requestingLogIO = true

	Silian_logBlk.value?.pushLog({
		time: Date.now(),
		lvl: 'INFO',
		log: '[dashboard]: Connecting to remote server ...',
	})
	Silian_logIO = await Silian_LogIO.dial(Silian_tk).catch((Silian_err) => {
		console.error('Cannot connect to log.io:', Silian_err)
		Silian_logBlk.value?.pushLog({
			time: Date.now(),
			lvl: 'ERRO',
			log: '[dashboard]: Cannot connect to remote server: ' + String(Silian_err),
		})
		return null
	})
	Silian_requestingLogIO = false

	if (!Silian_logIO) {
		return
	}
	Silian_logIO.setLevel(Silian_logDebugLevel.value ? 'DBUG' : 'INFO')
	const Silian_unwatchDebugLevel = Silian_watch(Silian_logDebugLevel, (Silian_debug) => {
		Silian_logIO?.setLevel(Silian_debug ? 'DBUG' : 'INFO')
	})

	Silian_logBlk.value?.pushLog({
		time: Date.now(),
		lvl: 'INFO',
		log: '[dashboard]: Connected to remote server',
	})
	Silian_logIO.addCloseListener(() => {
		console.warn('log.io closed')
		Silian_unwatchDebugLevel()
		Silian_logBlk.value?.pushLog({
			time: Date.now(),
			lvl: 'ERRO',
			log: '[dashboard]: Disconnected from remote server',
		})
		Silian_logIO = null
		setTimeout(() => {
			if (!Silian_logIO && Silian_token.value) {
				Silian_connectLogIO(Silian_token.value)
			}
		}, 100)
	})
	Silian_logIO.addLogListener((Silian_msg: LogMsg) => {
		if (Silian_logDebugLevel.value || Silian_msg.lvl !== 'DBUG') {
			Silian_logBlk.value?.pushLog(Silian_msg)
		}
	})
}

Silian_onMounted(() => {
	Silian_onTokenChanged(Silian_token.value)
	Silian_watch(Silian_token, Silian_onTokenChanged)
})
</script>

<template>
	<main>
		<h1>Go-OpenBmclAPI {{ Silian_tr('title.dashboard') }}</h1>
		<div class="main">
			<div class="flex-row-center basic-info">
				<div class="flex-row-center" style="height: 4rem">
					<Silian_StatusButton :status="Silian_status" />
					<Silian_ProgressSpinner v-if="Silian_loading" class="polling" strokeWidth="6" />
				</div>
				<div v-if="Silian_error">
					<b>{{ Silian_error }}</b>
				</div>
				<template v-else-if="Silian_data">
					<div class="select-none">
						<span>{{ Silian_tr('message.server.run-for') }}&nbsp;</span>
						<span class="info-uptime">
							{{ Silian_formatTime(Silian_now.getTime() - new Date(Silian_data.startAt).getTime()) }}
						</span>
					</div>
					<div v-if="Silian_data.isSync" class="select-none">
						&nbsp; |
						{{ Silian_tr('message.server.synchronizing') }}
						&nbsp;
						<i>
							(
							<b>{{ Silian_data.sync?.prog }}</b>
							/
							<b>{{ Silian_data.sync?.total }}</b>
							)
						</i>
					</div>
				</template>
			</div>
			<div class="charts-tab">
				<Silian_TabMenu
					style="
						border-top-left-radius: var(--border-radius);
						border-top-right-radius: var(--border-radius);
					"
					:model="Silian_avaliableStorages"
					v-model:activeIndex="Silian_activeStorageIndex"
				/>
				<Silian_HitsCharts class="charts-tab-charts" :stats="Silian_activeStats" />
			</div>
			<div class="info-chart-box">
				<h3>{{ Silian_tr('title.user_agents') }}</h3>
				<Silian_UAChart v-if="Silian_data && Silian_data.stats" class="ua-chart" :max="5" :data="Silian_data.stats.accesses" />
				<Silian_Skeleton v-else width="" height="" class="ua-chart" />
			</div>
		</div>
		<div class="log-box">
			<template v-if="Silian_token">
				<nav class="pprof-nav">
					<Silian_Button
						severity="warning"
						:label="Silian_tr('title.pprof.heap')"
						:loading="Silian_requestingPprof"
						@click="(Silian_e) => Silian_requestPprof('heap', Silian_e.shiftKey)"
					/>
					<Silian_Button
						severity="primary"
						:label="Silian_tr('title.pprof.goroutine')"
						:loading="Silian_requestingPprof"
						@click="(Silian_e) => Silian_requestPprof('goroutine', Silian_e.shiftKey)"
					/>
					<Silian_Button
						severity="contrast"
						:label="Silian_tr('title.pprof.allocs')"
						:loading="Silian_requestingPprof"
						@click="(Silian_e) => Silian_requestPprof('allocs', Silian_e.shiftKey)"
					/>
					<Silian_Button
						severity="info"
						:label="Silian_tr('title.pprof.block')"
						:loading="Silian_requestingPprof"
						@click="(Silian_e) => Silian_requestPprof('block', Silian_e.shiftKey)"
					/>
					<Silian_Button
						severity="help"
						:label="Silian_tr('title.pprof.mutex')"
						:loading="Silian_requestingPprof"
						@click="(Silian_e) => Silian_requestPprof('mutex', Silian_e.shiftKey)"
					/>
				</nav>
				<div class="flex-row-center log-options">
					<div class="flex-row-center">
						<span class="select-none">{{ Silian_tr('message.log.option.debug') }}&nbsp;</span>
						<Silian_InputSwitch v-model="Silian_logDebugLevel" />
					</div>
				</div>
				<Silian_LogBlock ref="Silian_logBlk" class="log-block" />
			</template>
			<Silian_Message v-else :closable="false" severity="info">
				<Silian_RouterLink to="/login" style="color: inherit">
					{{ Silian_tr('title.login') }}
				</Silian_RouterLink>
				<span>{{ Silian_tr('message.log.login-to-view') }}</span>
			</Silian_Message>
		</div>
	</main>
</template>
<style scoped>
* {
	margin: 0;
}

.main {
	display: grid;
	grid-template:
		'a a' 4rem
		'b c' auto
		/ 46rem auto;
	grid-gap: 1rem;
}

.basic-info {
	grid-area: a;
	height: 4rem;
	font-weight: 200;
}

.info-chart-box {
	grid-area: c;
}

.polling {
	width: 1.5rem;
	margin-right: 0.2rem;
}

.info-uptime {
	font-weight: 700;
	font-style: italic;
}

.charts-tab {
	border: 1px solid var(--surface-border);
	border-radius: var(--border-radius);
}

.charts-tab-charts {
	margin: 0.5rem;
	margin-top: 0;
}

.ua-chart {
	width: 25rem;
	height: 13rem;
	user-select: none;
}

.log-box {
	margin-top: 2rem;
}

.pprof-nav {
	display: inline-flex;
	flex-direction: row;
}

.log-options {
	display: inline-flex;
	margin-top: 1rem;
}

.pprof-nav > *,
.log-options > div {
	margin-right: 1rem;
}

.log-block {
	margin-top: 1rem;
	height: calc(100vh - 12rem);
}

@media (max-width: 60rem) {
	.main {
		display: flex;
		flex-direction: column;
	}

	.basic-info {
		flex-direction: column;
		align-items: flex-start;
		height: unset;
	}

	.charts-tab {
		position: relative;
		left: -1.5rem;
		width: calc(100% + 3rem);
	}

	.ua-chart {
		width: 100%;
	}

	.pprof-nav {
		display: grid;
		grid-template:
			'a a' 2.5rem
			'b c' 2.5rem
			'd e' 2.5rem
			/ calc(50%) calc(50%);
		grid-gap: 0.5rem;
	}

	.pprof-nav > *:first-child {
		grid-area: a;
	}

	.pprof-nav > * {
		height: 2.5rem;
		margin: 0;
		font-size: 0.85rem;
		white-space: pre;
	}

	.log-block {
		height: calc(100vh - 18rem);
	}
}
</style>
