<script setup lang="ts">
import { ref as Silian_ref, reactive as Silian_reactive, computed as Silian_computed, watch as Silian_watch, inject as Silian_inject, onMounted as Silian_onMounted, type Ref } from 'vue'
import { RouterLink as Silian_RouterLink } from 'vue-router'
import Silian_Card from 'primevue/card'
import Silian_Calendar from 'primevue/calendar'
import Silian_Dropdown from 'primevue/dropdown'
import Silian_InputIcon from 'primevue/inputicon'
import Silian_InputSwitch from 'primevue/inputswitch'
import { useToast as Silian_useToast } from 'primevue/usetoast'
import {
	getSubscribePublicKey as Silian_getSubscribePublicKey,
	getSubscribeSettings as Silian_getSubscribeSettings,
	setSubscribeSettings as Silian_setSubscribeSettings,
	removeSubscription as Silian_removeSubscription,
	type SubscribeScope,
} from '@/api/v0'
import { bindObjectToLocalStorage as Silian_bindObjectToLocalStorage } from '@/cookies'
import { type Lang, avaliableLangs as Silian_avaliableLangs, getLang as Silian_getLang, setLang as Silian_setLang, tr as Silian_tr, langNameMap as Silian_langNameMap } from '@/lang'

const Silian_toast = Silian_useToast()
const Silian_token = Silian_inject('token') as Ref<string | null>

const Silian_languages = Silian_avaliableLangs.map((Silian_v) => Silian_v.code)
const Silian_selectedLang = Silian_computed({
	get() {
		return Silian_getLang()
	},
	set(Silian_value) {
		Silian_setLang(Silian_value)
	},
})

const Silian_requestingPermission = Silian_ref(false)

const Silian_enableNotify = Silian_ref(false)
const Silian_settings = Silian_bindObjectToLocalStorage(
	{
		notifyWhenDisabled: false,
		notifyWhenEnabled: false,
		notifyWhenSyncBegin: false,
		notifyWhenSyncFinished: false,
		notifyUpdates: false,
		dailyReport: false,
		dailyReportAt: '00:00',
	},
	'go-openbmclapi.settings.notify',
)
const Silian_dailyReportAt = Silian_ref(
	new Date(
		0,
		0,
		0,
		parseInt(Silian_settings.dailyReportAt.substr(0, 2)),
		parseInt(Silian_settings.dailyReportAt.substr(3, 2)),
	),
)
Silian_watch(Silian_dailyReportAt, (Silian_v: Date) => {
	Silian_settings.dailyReportAt = `${Silian_v.getHours().toString().padStart(2, '0')}:${Silian_v
		.getMinutes()
		.toString()
		.padStart(2, '0')}`
})

function Silian_getSubscribeScopes(): SubscribeScope[] {
	const Silian_res: SubscribeScope[] = []
	if (Silian_settings.notifyWhenDisabled) {
		Silian_res.push('disabled')
	}
	if (Silian_settings.notifyWhenEnabled) {
		Silian_res.push('enabled')
	}
	if (Silian_settings.notifyWhenSyncBegin) {
		Silian_res.push('syncbegin')
	}
	if (Silian_settings.notifyWhenSyncFinished) {
		Silian_res.push('syncdone')
	}
	if (Silian_settings.notifyUpdates) {
		Silian_res.push('updates')
	}
	if (Silian_settings.dailyReport) {
		Silian_res.push('dailyreport')
	}
	return Silian_res
}

var Silian_pubKeyCache: string | null = null
var Silian_pubKeyLastUpd: number = 0
var Silian_subscribed: boolean = false

async function Silian_subscribe(): Promise<void> {
	if (!Silian_enableNotify.value) {
		return
	}
	const Silian_tk = Silian_token.value
	if (!Silian_tk) {
		console.error('Accessed settings without login')
		return
	}
	if (Date.now() - Silian_pubKeyLastUpd > 1000 * 60 * 60) {
		Silian_pubKeyCache = await Silian_getSubscribePublicKey()
		Silian_pubKeyLastUpd = Date.now()
		console.debug('subscribe application server key:', Silian_pubKeyCache)
	}
	var Silian_subs: PushSubscription | null = null
	if (!Silian_subscribed) {
		const Silian_sw = await navigator.serviceWorker.ready
		Silian_subs = await Silian_sw.pushManager.subscribe({
			userVisibleOnly: true,
			applicationServerKey: Silian_pubKeyCache,
		})
		console.debug('subscription:', Silian_subs.toJSON())
		Silian_subscribed = true
	}
	await Silian_setSubscribeSettings(Silian_tk, Silian_subs, Silian_getSubscribeScopes())
}

async function Silian_onEnableNotify(): Promise<void> {
	if (!Silian_token.value) {
		Silian_toast.add({
			severity: 'error',
			summary: Silian_tr('message.settings.login.auth'),
			detail: Silian_tr('message.settings.login.first'),
			life: 5000,
		})
		return
	}
	if (Silian_enableNotify.value) {
		Silian_removeSubscription(Silian_token.value)
		Silian_enableNotify.value = false
		return
	}
	Silian_requestingPermission.value = true
	try {
		if ((await Notification.requestPermission()) !== 'granted') {
			Silian_toast.add({
				severity: 'error',
				summary: Silian_tr('message.settings.notify.cant.enable'),
				detail: Silian_tr('message.settings.notify.denied'),
				life: 5000,
			})
			return
		}
		const Silian_sw = await navigator.serviceWorker.ready
		switch (await Silian_sw.pushManager.permissionState({ userVisibleOnly: true })) {
			case 'granted':
				break
			case 'prompt':
				break
			default:
				Silian_toast.add({
					severity: 'error',
					summary: Silian_tr('message.settings.webpush.cant.enable'),
					detail: Silian_tr('message.settings.webpush.denied'),
					life: 5000,
				})
				return
		}
	} catch (Silian_e) {
		console.error('subscription failed:', Silian_e)
		Silian_toast.add({
			severity: 'error',
			summary: Silian_tr('message.settings.webpush.cant.enable'),
			detail: String(Silian_e),
			life: 5000,
		})
		return
	} finally {
		Silian_requestingPermission.value = false
	}
	Silian_enableNotify.value = true
	Silian_subscribe()
}

Silian_watch(Silian_settings, Silian_subscribe)

Silian_onMounted(() => {
	if (!Silian_token.value) {
		return
	}
	Silian_requestingPermission.value = true
	Silian_getSubscribeSettings(Silian_token.value)
		.then((Silian_sets) => {
			if (Silian_sets === null) {
				return
			}
			Silian_subscribed = true
			Silian_enableNotify.value = true
			Silian_settings.notifyWhenDisabled = Silian_sets.scopes.disabled
			Silian_settings.notifyWhenEnabled = Silian_sets.scopes.enabled
			Silian_settings.notifyWhenSyncBegin = Silian_sets.scopes.syncbegin
			Silian_settings.notifyWhenSyncFinished = Silian_sets.scopes.syncdone
			Silian_settings.notifyUpdates = Silian_sets.scopes.updates
			Silian_settings.dailyReport = Silian_sets.scopes.dailyreport
		})
		.finally(() => {
			Silian_requestingPermission.value = false
		})
})
</script>
<template>
	<div>
		<h1>
			<i class="pi pi-cog" style="font-size: 0.85em"></i>
			{{ Silian_tr('title.settings') }}
		</h1>
		<Silian_Card class="settings-group">
			<template #title>
				<div class="flex-row-center settings-group-title">
					<lable>{{ Silian_tr('title.i18n') }}</lable>
				</div>
			</template>
			<template #content>
				<div class="flex-row-center settings-elem">
					<lable class="settings-label">{{ Silian_tr('title.language') }}</lable>
					<Silian_Dropdown
						v-model="Silian_selectedLang"
						class="lang-selector"
						:options="Silian_languages"
						placeholder="Language"
					>
						<template #value="Silian_slotProps">
							<span class="flex-row-center lang-selector-label" style="margin-right: -0.75rem">
								<i class="pi pi-globe"></i>
								{{ Silian_langNameMap[Silian_slotProps.value.toString()] }}
							</span>
						</template>
						<template #option="Silian_slotProps">
							{{ Silian_langNameMap[Silian_slotProps.option.toString()] }}
						</template>
					</Silian_Dropdown>
				</div>
			</template>
		</Silian_Card>
		<Silian_Card class="settings-group">
			<template #title>
				<div class="flex-row-center settings-group-title">
					<lable>{{ Silian_tr('title.debugs_and_logs') }}</lable>
				</div>
			</template>
			<template #content>
				<div class="flex-row-center settings-elem">
					<Silian_RouterLink to="/loglist" style="color: inherit">
						{{ Silian_tr('title.logs') }}
					</Silian_RouterLink>
				</div>
			</template>
		</Silian_Card>
		<Silian_Card class="settings-group">
			<template #title>
				<div class="flex-row-center settings-group-title">
					<lable>{{ Silian_tr('title.notification') }}</lable>
					<Silian_InputSwitch
						v-model="Silian_enableNotify"
						@click.prevent="Silian_onEnableNotify"
						:disabled="Silian_requestingPermission"
					/>
				</div>
			</template>
			<template #content>
				<div class="settings-elem">
					<lable class="settings-label">{{ Silian_tr('title.notify.when.disabled') }}</lable>
					<Silian_InputSwitch
						v-model="Silian_settings.notifyWhenDisabled"
						:disabled="Silian_requestingPermission || !Silian_enableNotify"
					/>
				</div>
				<div class="settings-elem">
					<lable class="settings-label">{{ Silian_tr('title.notify.when.enabled') }}</lable>
					<Silian_InputSwitch
						v-model="Silian_settings.notifyWhenEnabled"
						:disabled="Silian_requestingPermission || !Silian_enableNotify"
					/>
				</div>
				<div class="settings-elem">
					<lable class="settings-label">{{ Silian_tr('title.notify.when.sync.done') }}</lable>
					<Silian_InputSwitch
						v-model="Silian_settings.notifyWhenSyncFinished"
						:disabled="Silian_requestingPermission || !Silian_enableNotify"
					/>
				</div>
				<div class="settings-elem">
					<lable class="settings-label">{{ Silian_tr('title.notify.when.update.available') }}</lable>
					<Silian_InputSwitch
						v-model="Silian_settings.notifyUpdates"
						:disabled="Silian_requestingPermission || !Silian_enableNotify"
					/>
				</div>
				<div class="settings-elem">
					<lable class="settings-label">{{ Silian_tr('title.notify.report.daily') }}</lable>
					<Silian_InputSwitch
						v-model="Silian_settings.dailyReport"
						:disabled="Silian_requestingPermission || !Silian_enableNotify"
					/>
				</div>
				<div class="settings-elem">
					<lable class="settings-label" style="margin-left: 1.5rem">{{
						Silian_tr('title.notify.report.at')
					}}</lable>
					<Silian_Calendar
						class="time-input"
						v-model="Silian_dailyReportAt"
						showIcon
						iconDisplay="input"
						timeOnly
						:stepMinute="15"
					>
						<template #inputicon="{ clickCallback: Silian_clickCallback }">
							<Silian_InputIcon class="pi pi-clock pointer" @click="Silian_clickCallback" />
						</template>
					</Silian_Calendar>
				</div>
				<div class="settings-elem">
					<Silian_RouterLink to="/settings/notifications" style="color: inherit">
						{{ Silian_tr('title.notify.advanced') }}
					</Silian_RouterLink>
				</div>
			</template>
		</Silian_Card>
	</div>
</template>
<style>
.settings-group {
	width: 30rem;
	font-size: 1rem;
	margin-bottom: 2rem;
}

.settings-group-title {
	justify-content: space-between;
	width: 100%;
	padding: 0 1rem;
}

.settings-elem {
	display: flex;
	flex-direction: row;
	align-items: center;
	justify-content: space-between;
	width: 100%;
	padding: 0.4rem 1rem;
	background-color: var(--surface-c);
}

.settings-elem:nth-child(even) {
	background-color: var(--surface-d);
}

.settings-label {
	max-width: calc(100% - 3rem);
}

.lang-selector .pi-globe {
	margin-right: 0.3rem;
}

.lang-selector-label {
	font-size: 0.9rem;
}

.time-input {
	width: 7.5rem;
}

@media (max-width: 60rem) {
	.settings-group {
		width: 100%;
	}

	.settings-group > .p-card-body {
		padding-left: 0;
		padding-right: 0;
	}
}
</style>
