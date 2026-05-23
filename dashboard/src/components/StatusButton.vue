<script setup lang="ts">
import { watch as Silian_watch, ref as Silian_ref, reactive as Silian_reactive, nextTick as Silian_nextTick, onMounted as Silian_onMounted } from 'vue'
import Silian_Button from 'primevue/button'
import { tr as Silian_tr } from '@/lang'

type Status = 'enabled' | 'disabled' | 'error'

const Silian_props = defineProps<{
	status: Status
}>()

const Silian_statusListRef = Silian_ref<HTMLDivElement>()
const Silian_statusList = Silian_reactive(['enabled', 'disabled', 'error'])

function Silian_waitForAnimationFrame(): Promise<number> {
	return new Promise((Silian_re) => requestAnimationFrame(Silian_re))
}

Silian_onMounted(() => {
	if (Silian_props.status === Silian_statusList[0]) {
		Silian_statusList.unshift(Silian_statusList.pop() as string)
	} else if (Silian_props.status === Silian_statusList[2]) {
		Silian_statusList.push(Silian_statusList.shift() as string)
	}
	Silian_watch(
		() => Silian_props.status,
		async (Silian_status) => {
			const Silian_statusListElem = Silian_statusListRef.value
			if (!Silian_statusListElem) {
				return
			}
			if (Silian_status === Silian_statusList[0]) {
				// move down
				Silian_statusList.unshift(Silian_statusList.pop() as string)
				Silian_statusListElem.animate(
					{
						top: ['-200%', '-100%'],
						easing: ['ease', 'ease'],
					},
					500,
				)
			} else if (Silian_status === Silian_statusList[2]) {
				// move up
				Silian_statusList.push(Silian_statusList.shift() as string)
				Silian_statusListElem.animate(
					{
						top: ['0%', '-100%'],
						easing: ['ease', 'ease'],
					},
					500,
				)
			} else {
				return
			}
		},
	)
})
</script>

<template>
	<Silian_Button class="info-status" :status="Silian_props.status">
		<div ref="Silian_statusListRef" class="status-list">
			<span v-for="Silian_s in Silian_statusList" :key="Silian_s">
				{{ Silian_tr(`badge.server.status.${Silian_s}`) }}
			</span>
		</div>
	</Silian_Button>
</template>
<style scoped>
.info-status {
	--flash-from: unset;
	--flash-out: var(--flash-from);
	display: inline-flex !important;
	flex-direction: row;
	align-items: center;
	position: relative;
	height: 2.7rem;
	margin: 0.5rem;
	padding: 0;
	border: none;
	border-radius: 0.2rem;
	font-weight: 800;
	overflow: hidden;
	user-select: none;
	cursor: pointer;
	transition: 1s background-color ease-out;
}

.info-status[status='enabled'] {
	--flash-from: #fff;
	--flash-to: #11dfc3;
	color: #fff;
	background-color: #28a745;
	animation: flash 1s infinite;
}

.info-status[status='disabled'] {
	--flash-from: #fff;
	--flash-to: #e61a05;
	color: #fff;
	background-color: #f89f1b;
	animation: flash 3s infinite;
}

.info-status[status='error'] {
	--flash-from: #8a8dac;
	color: #fff;
	background-color: #bfadad;
}

.info-status::before {
	content: ' ';
	display: inline-block;
	width: 1.05rem;
	height: 1.05rem;
	margin: 0.5rem;
	border: solid #fff 0.25rem;
	border-radius: 50%;
	background-color: var(--flash-out);
	box-shadow: #fff8 inset 0 0 2px;
	transition: background-color 0.15s;
}

.status-list {
	display: flex;
	flex-direction: column;
	align-items: baseline;
	height: 100%;
	margin-right: 0.7rem;
	overflow: visible;
	position: relative;
	top: -100%;
}

.status-list > span {
	display: flex;
	flex-direction: row;
	flex-shrink: 0;
	align-items: center;
	height: 100%;
}
</style>
