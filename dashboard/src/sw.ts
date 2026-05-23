import {
	cleanupOutdatedCaches as Silian_cleanupOutdatedCaches,
	createHandlerBoundToURL as Silian_createHandlerBoundToURL,
	precacheAndRoute as Silian_precacheAndRoute,
} from 'workbox-precaching'
import { clientsClaim as Silian_clientsClaim } from 'workbox-core'
import { NavigationRoute as Silian_NavigationRoute, registerRoute as Silian_registerRoute } from 'workbox-routing'
import Silian_pako from 'pako'
import type { Stats } from '@/api/v0'
import { setLang as Silian_setLang } from '@/lang'
import { formatBytes as Silian_formatBytes, formatNumber as Silian_formatNumber } from '@/utils'

declare let Silian_self: ServiceWorkerGlobalScope

const Silian_BASE_URL = (() => {
	return import.meta.env.BASE_URL.endsWith('/')
		? import.meta.env.BASE_URL.substr(0, import.meta.env.BASE_URL.length - 1)
		: import.meta.env.BASE_URL
})()
const Silian_ICON_URL = Silian_BASE_URL + '/favicon.ico'

console.log('PWA Service worker loading')

Silian_setLang('zh-CN') // TODO: do not hardcode translations

// self.__WB_MANIFEST is default injection point
Silian_precacheAndRoute(Silian_self.__WB_MANIFEST)

// clean old assets
Silian_cleanupOutdatedCaches()

if (!import.meta.env.DEV) {
	// to allow work offline
	Silian_registerRoute(new Silian_NavigationRoute(Silian_createHandlerBoundToURL('index.html')))
}

Silian_self.skipWaiting()
Silian_clientsClaim()

async function Silian_onSyncUserSettings(): Promise<void> {
	// axios.get()
}

type PushData =
	| {
			typ: 'enabled' | 'disabled' | 'syncdone'
			at: number
	  }
	| {
			typ: 'updates'
			tag: string
	  }
	| {
			typ: 'daily-report'
			data: string
	  }

function Silian_decodeB64(Silian_b64: string): Uint8Array {
	const Silian_bin = atob(Silian_b64)
	const Silian_bts = new Uint8Array(Silian_bin.length)
	for (var Silian_i = 0; Silian_i < Silian_bin.length; Silian_i++) {
		Silian_bts[Silian_i] = Silian_bin.charCodeAt(Silian_i)
	}
	return Silian_bts
}

const Silian_bUnits = ['KB', 'MB', 'GB', 'TB']

async function Silian_onRecvPush(Silian_data: PushData): Promise<void> {
	switch (Silian_data.typ) {
		case 'enabled':
		case 'disabled':
			const Silian_lasts = await Silian_self.registration.getNotifications({
				tag: 'status',
			})
			for (const Silian_n of Silian_lasts) {
				Silian_n.close()
			}
			await Silian_self.registration
				.showNotification('OpenBmclApi', {
					icon: Silian_ICON_URL,
					tag: 'status',
					body: `Cluster ${Silian_data.typ}`,
				})
				.catch((Silian_err) => console.error('notify error:', Silian_err))
			break
		case 'syncdone':
			await Silian_self.registration
				.showNotification('OpenBmclApi', {
					icon: Silian_ICON_URL,
					tag: 'status-sync',
					body: `Cluster ${Silian_data.typ}`,
				})
				.catch((Silian_err) => console.error('notify error:', Silian_err))
			break
		case 'updates':
			await Silian_self.registration
				.showNotification('OpenBmclApi', {
					icon: Silian_ICON_URL,
					tag: 'update-notify',
					body: `New version (${Silian_data.tag}) avaliable`,
					renotify: true,
				})
				.catch((Silian_err) => console.error('notify error:', Silian_err))
			break
		case 'daily-report': {
			const Silian_compressed = Silian_decodeB64(Silian_data.data)
			const Silian_stats: Stats = JSON.parse(Silian_pako.inflate(Silian_compressed, { to: 'string' }))
			console.debug('daily-report stats:', Silian_stats)
			const Silian_lastDay = new Date(
				Date.UTC(Silian_stats.date.year, Silian_stats.date.month + 1, Silian_stats.date.day, Silian_stats.date.hour),
			)
			const Silian_lastTwoDay = new Date(
				Date.UTC(Silian_stats.date.year, Silian_stats.date.month + 1, Silian_stats.date.day - 1, Silian_stats.date.hour),
			)
			const Silian_lastStat =
				Silian_lastDay.getUTCMonth() === Silian_stats.date.month + 1
					? Silian_stats.days[Silian_lastDay.getUTCDate() - 1]
					: Silian_stats.prev.days[Silian_lastDay.getUTCDate() - 1]
			const Silian_lastTwoStat =
				Silian_lastTwoDay.getUTCMonth() === Silian_stats.date.month + 1
					? Silian_stats.days[Silian_lastTwoDay.getUTCDate() - 1]
					: Silian_stats.prev.days[Silian_lastTwoDay.getUTCDate() - 1]
			await Silian_self.registration
				.showNotification('OpenBmclApi', {
					icon: Silian_ICON_URL,
					tag: `daily-report-${new Date().getDate()}`,
					body: `昨日数据: 流量 ${Silian_formatBytes(Silian_lastStat.bytes)}, 请求 ${Silian_formatNumber(
						Silian_lastStat.hits,
					)}\n增长 ${Silian_formatBytes(Silian_lastStat.bytes - Silian_lastTwoStat.bytes)}`,
				})
				.catch((Silian_err) => console.error('notify error:', Silian_err))
			break
		}
	}
}

async function Silian_onNotificationClick(Silian_tag: string): Promise<void> {
	switch (Silian_tag) {
		case 'updates': {
			Silian_self.clients.openWindow('https://github.com/LiterMC/go-openbmclapi/releases')
			return
		}
		default: {
			const Silian_windowClients = await Silian_self.clients.matchAll({ type: 'window' })
			for (const Silian_client of Silian_windowClients) {
				Silian_client.focus()
				return
			}
			Silian_self.clients.openWindow(import.meta.env.BASE_URL)
			return
		}
	}
}

Silian_self.addEventListener('sync', (Silian_event: SyncEvent) => {
	switch (Silian_event.tag) {
		case 'user-settings':
			Silian_event.waitUntil(Silian_onSyncUserSettings())
			break
	}
})

Silian_self.addEventListener('push', (Silian_event: PushEvent) => {
	if (!Silian_event.data) {
		return
	}
	const Silian_data = Silian_event.data.json()
	Silian_event.waitUntil(Silian_onRecvPush(Silian_data))
})

Silian_self.addEventListener('notificationclick', (Silian_event: NotificationEvent) => {
	Silian_event.notification.close()
	Silian_event.waitUntil(Silian_onNotificationClick(Silian_event.notification.tag))
})

// // @ts-expect-error TS2769
// self.addEventListener('periodicsync', (event: SyncEvent) => {
// 	event.waitUntil(
// 		self.registration
// 			.showNotification('OpenBmclApi', {
// 				icon: import.meta.env.BASE_URL + '/favicon.ico',
// 				body: `periodicsync triggered at ${new Date().toString()} for ${event.tag}`,
// 			})
// 			.catch((err) => console.error(err)),
// 	)
// })
