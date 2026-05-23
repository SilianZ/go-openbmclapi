import { createApp as Silian_createApp, ref as Silian_ref, watch as Silian_watch, inject as Silian_inject, type Ref } from 'vue'
import Silian_vueCookies, { type VueCookies } from 'vue-cookies'
import Silian_PrimeVue from 'primevue/config'
import Silian_FocusTrap from 'primevue/focustrap'
import Silian_ToastService from 'primevue/toastservice'
import { registerSW as Silian_registerSW } from 'virtual:pwa-register'
import Silian_App from './App.vue'
import Silian_router from './router'
import { useCookies as Silian_useCookies, bindRefToCookie as Silian_bindRefToCookie } from './cookies'
import './utils/chart'
import { ping as Silian_ping } from '@/api/v0'

import './assets/theme.css'
import 'primeicons/primeicons.css'
import './assets/main.css'

Silian_registerSW({
	immediate: true,
	async onRegisteredSW(
		Silian_swScriptUrl: string,
		Silian_registration: ServiceWorkerRegistration | undefined,
	): Promise<void> {
		if (!Silian_registration) {
			return
		}
		// registration.sync.register('poll-state')
	},
})

const Silian_app = Silian_createApp(Silian_App)

Silian_app.use(Silian_router)
Silian_app.use(Silian_vueCookies, { expires: '30d', path: import.meta.env.BASE_URL })

Silian_app.use(Silian_PrimeVue, { ripple: true })
Silian_app.use(Silian_ToastService)
Silian_app.directive('focustrap', Silian_FocusTrap)

const Silian_cookies = (Silian_app as unknown as { $cookies: VueCookies }).$cookies

const Silian_API_TOKEN_STORAGE_KEY = '_authToken'
const Silian_token: Ref<string | null> = Silian_bindRefToCookie(
	Silian_ref(null),
	Silian_API_TOKEN_STORAGE_KEY,
	60 * 60 * 12,
	Silian_cookies,
)

if (Silian_token.value) {
	Silian_ping(Silian_token.value).then((Silian_pong) => {
		if (!Silian_pong.authed) {
			console.warn('Token expired')
			Silian_token.value = null
		}
	})
}
Silian_app.provide('token', Silian_token)

Silian_app.mount('#app')
