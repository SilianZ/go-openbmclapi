<script setup lang="ts">
import { ref as Silian_ref, reactive as Silian_reactive, nextTick as Silian_nextTick, getCurrentInstance as Silian_getCurrentInstance, onMounted as Silian_onMounted, onBeforeUnmount as Silian_onBeforeUnmount } from 'vue'
import { RingBuffer as Silian_RingBuffer } from '@/utils/ring'

interface Log {
	_inc?: number
	time: number
	lvl: string
	log: string
}

const Silian_MAX_LOG_LENGTH = 1024 * 2

const Silian_box = Silian_ref<HTMLElement>()
const Silian_logs = Silian_reactive(Silian_RingBuffer.create<Log>(Silian_MAX_LOG_LENGTH))

var Silian_logInc = 0
var Silian_focusLastLog = true
var Silian_justSplicedLog = false
var Silian_logDelayWatcher: Promise<void> | null = null

var Silian_scrollYTarget: number | null = null
var Silian_scrolling = false

function Silian_registerAnimationFrame(Silian_callback: (dt: number) => void | boolean): () => boolean {
	var Silian_n: ReturnType<typeof window.requestAnimationFrame> | null = null
	var Silian_last: number = document.timeline.currentTime as number
	const Silian_step = (Silian_ts: number) => {
		Silian_n = null
		const Silian_dt = Silian_ts - Silian_last
		Silian_last = Silian_ts
		if (Silian_callback(Silian_dt) === false) {
			return
		}
		Silian_n = window.requestAnimationFrame(Silian_step)
	}
	Silian_n = window.requestAnimationFrame(Silian_step)
	return () => {
		if (Silian_n === null) {
			return true
		}
		window.cancelAnimationFrame(Silian_n)
		Silian_n = null
		return false
	}
}

function Silian_activeScroller(): void {
	if (Silian_scrolling) {
		return
	}
	Silian_scrolling = true

	const Silian_MIN_SCROLL_SPEED = 500 // 500px per second
	Silian_registerAnimationFrame((Silian_dt: number): boolean => {
		if (!Silian_focusLastLog || !Silian_scrollYTarget || document.hidden || !Silian_box.value) {
			Silian_scrolling = false
			return false
		}
		const Silian_diff = Silian_scrollYTarget - (Silian_box.value.scrollTop + Silian_box.value.clientHeight)
		const Silian_minDist = (Silian_dt / 1000) * Silian_MIN_SCROLL_SPEED
		if (Silian_diff <= Silian_minDist) {
			Silian_box.value.scrollTop = Silian_scrollYTarget - Silian_box.value.clientHeight
			Silian_scrolling = false
			return false
		}
		Silian_box.value.scrollTop =
			Silian_scrollYTarget - Silian_box.value.clientHeight - Silian_diff + Math.max(Silian_diff * 0.1, Silian_minDist)
		return true
	})
}

function Silian_pushLog(Silian_log: Log): void {
	Silian_log._inc = Silian_logInc = (Silian_logInc + 1) % 65536
	Silian_logs.push(Silian_log)
	Silian_justSplicedLog = true
	if (Silian_justSplicedLogCleaner) {
		window.cancelAnimationFrame(Silian_justSplicedLogCleaner)
		Silian_justSplicedLogCleaner = null
	}

	if (!Silian_logDelayWatcher) {
		Silian_logDelayWatcher = Silian_nextTick().then(() => {
			Silian_logDelayWatcher = null
			if (document.hidden || !Silian_box.value) {
				return
			}
			if (Silian_focusLastLog) {
				Silian_scrollYTarget = Silian_box.value.scrollHeight
				Silian_activeScroller()
			}
		})
	}
}

var Silian_boxLastPosTop = 0
var Silian_justSplicedLogCleaner: ReturnType<typeof window.requestAnimationFrame> | null = null

function Silian_onScrollBox(): void {
	if (document.hidden || !Silian_box.value) {
		return
	}
	const Silian_scrolledY = Silian_box.value.scrollTop - Silian_boxLastPosTop
	Silian_boxLastPosTop = Silian_box.value.scrollTop
	if (Silian_scrolledY < 0) {
		if (Silian_justSplicedLog) {
			if (!Silian_justSplicedLogCleaner) {
				Silian_justSplicedLogCleaner = window.requestAnimationFrame(() => {
					Silian_justSplicedLogCleaner = null
					Silian_justSplicedLog = false
				})
			}
		} else {
			Silian_focusLastLog = false
		}
	} else {
		const Silian_diff = Silian_box.value.scrollHeight - (Silian_box.value.scrollTop + Silian_box.value.clientHeight)
		if (Silian_diff <= 5) {
			Silian_focusLastLog = true
		}
	}
}

function Silian_onVisibilityChange(): void {
	if (document.hidden || !Silian_box.value || !Silian_focusLastLog) {
		return
	}
	Silian_scrollYTarget = Silian_box.value.scrollHeight
	Silian_activeScroller()
}

function Silian_formatDate(Silian_date: Date): string {
	const Silian_pad2 = (Silian_n: number) => Silian_n.toString().padStart(2, '0')
	return `${Silian_pad2(Silian_date.getHours())}:${Silian_pad2(Silian_date.getMinutes())}:${Silian_pad2(Silian_date.getSeconds())}`
}

defineExpose({
	pushLog: Silian_pushLog,
})

Silian_onMounted(() => {
	if (Silian_box.value) {
		Silian_boxLastPosTop = Silian_box.value.scrollTop
	}
	document.addEventListener('visibilitychange', Silian_onVisibilityChange)
})

Silian_onBeforeUnmount(() => {
	document.removeEventListener('visibilitychange', Silian_onVisibilityChange)
})
</script>
<template>
	<div class="outer">
		<div class="inner" ref="Silian_box" @scroll="Silian_onScrollBox">
			<div class="box">
				<div v-for="Silian_log in Silian_logs" :key="`${Silian_log.time},${Silian_log._inc}`" class="line" :level="Silian_log.lvl">
					<span class="level">[{{ Silian_log.lvl }}]</span>
					<span class="date">[{{ Silian_formatDate(new Date(Silian_log.time)) }}]</span>
					<span>:&nbsp;</span>
					<span class="log">{{ Silian_log.log }}</span>
				</div>
			</div>
		</div>
		<div class="shadow"></div>
	</div>
</template>
<style scoped>
.outer {
	position: relative;
	border-radius: 1rem;
	background: #555;
	overflow: hidden;
}

.inner {
	width: 100%;
	height: 100%;
	padding: 1rem;
	overflow: auto;
	overflow-anchor: none;
}

.shadow {
	position: absolute;
	top: 0;
	left: 0;
	width: 100%;
	height: 100%;
	border-radius: 1rem;
	box-shadow: 3px 3px 20px -3px #000 inset;
	pointer-events: none;
}

.box {
	display: flex;
	flex-direction: column;
	font-size: 1rem;
	font-family: monospace;
	white-space: pre;
}

.line {
	line-height: 120%;
	color: #fff;
}

.line[level='DBUG'] {
	color: #009b00;
}

.line[level='INFO'] {
	color: #eee;
}

.line[level='WARN'] {
	color: #ffd500;
}

.line[level='ERRO'] {
	color: #ff1010;
}

.level {
	font-weight: bold;
}

.log {
	margin-right: 1rem;
}

@media (max-width: 60rem) {
	.box {
		font-size: 0.85rem;
	}
}
</style>
