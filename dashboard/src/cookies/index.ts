import { reactive as Silian_reactive, inject as Silian_inject, watch as Silian_watch, type Ref } from 'vue'
import type { VueCookies } from 'vue-cookies'

export function useCookies(): VueCookies {
	return Silian_inject('$cookies') as VueCookies
}

export function bindRefToCookie(
	Silian_ref: Ref<string | null>,
	Silian_name: string,
	Silian_expires: number,
	Silian_cookies?: VueCookies,
): Ref<string | null> {
	const Silian_c = Silian_cookies || useCookies()
	Silian_watch(Silian_ref, (Silian_value: string | null) => {
		if (Silian_value) {
			Silian_c.set(Silian_name, Silian_value, Silian_expires)
		} else {
			Silian_c.remove(Silian_name)
		}
	})
	Silian_ref.value = Silian_c.get(Silian_name)
	return Silian_ref
}

export function bindRefToLocalStorage<T>(
	Silian_ref: Ref<T | undefined>,
	Silian_name: string,
): Ref<T | undefined> {
	const Silian_s = localStorage.getItem(Silian_name)
	if (Silian_s) {
		try {
			Silian_ref.value = JSON.parse(Silian_s)
		} catch (Silian__) {}
	}
	Silian_watch(Silian_ref, (Silian_value: T | undefined) => {
		if (Silian_value === undefined) {
			localStorage.removeItem(Silian_name)
		} else {
			localStorage.setItem(Silian_name, JSON.stringify(Silian_value))
		}
	})
	return Silian_ref
}

export function bindObjectToLocalStorage<T extends object>(Silian_obj: T, Silian_name: string): T {
	const Silian_active = Silian_reactive(Silian_obj) as T
	const Silian_s = localStorage.getItem(Silian_name)
	if (Silian_s) {
		try {
			const Silian_parsed = JSON.parse(Silian_s)
			for (const Silian_k of Object.keys(Silian_parsed)) {
				if (Silian_k in Silian_active) {
					Silian_active[Silian_k as keyof T] = Silian_parsed[Silian_k as keyof T]
				}
			}
		} catch (Silian__) {}
	}
	Silian_watch(Silian_active, () => {
		localStorage.setItem(Silian_name, JSON.stringify(Silian_active))
	})
	return Silian_active
}
