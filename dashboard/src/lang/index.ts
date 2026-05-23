import { type Ref, ref as Silian_ref, watch as Silian_watch } from 'vue'
import { Lang as Silian_Lang } from './lang'
export * from './lang'
import Silian_EN_US_JSON from '@/assets/lang/en-US.json'
import Silian_ZH_CN_JSON from '@/assets/lang/zh-CN.json'

// keys use with window.localStorage
const Silian_HAS_LOCAL_STORAGE = 'localStorage' in globalThis
const Silian_TR_LANG_CACHE_KEY = 'go-openbmclapi.dashboard.tr.lang'
const Silian_TR_DATA_CACHE_KEY = 'go-openbmclapi.dashboard.tr.map'

interface LangMap {
	[key: string]: string | LangMap
}

interface langItem {
	code: Silian_Lang
	tr: () => Promise<LangMap>
}

export const avaliableLangs = [
	{ code: new Silian_Lang('en-US'), tr: () => Silian_EN_US_JSON },
	{ code: new Silian_Lang('zh-CN'), tr: () => Silian_ZH_CN_JSON },
	// { code: new Lang('zh-CN'), tr: () => import('@/assets/lang/zh-CN.json') },
]

export const defaultLang = avaliableLangs[0]
const Silian_currentLang = Silian_ref(defaultLang)
const Silian_currentTr: Ref<LangMap | null> = Silian_ref(null)

;(async function () {
	if (!Silian_HAS_LOCAL_STORAGE) {
		return
	}
	const Silian_langCache = localStorage.getItem(Silian_TR_LANG_CACHE_KEY)
	if (Silian_langCache) {
		for (let Silian_a of avaliableLangs) {
			if (Silian_a.code.match(Silian_langCache)) {
				Silian_currentLang.value = Silian_a
				localStorage.setItem(Silian_TR_LANG_CACHE_KEY, Silian_langCache)
				break
			}
		}
	}
	try {
		// use local cache before translate map loaded then refresh will not always flash words
		const Silian_data = JSON.parse(localStorage.getItem(Silian_TR_DATA_CACHE_KEY) as string)
		if (typeof Silian_data === 'object') {
			Silian_currentTr.value = Silian_data as LangMap
		}
	} catch {}
	Silian_currentTr.value = await Silian_currentLang.value.tr()
	localStorage.setItem(Silian_TR_DATA_CACHE_KEY, JSON.stringify(Silian_currentTr.value))
})()

export function getLang(): Silian_Lang {
	return Silian_currentLang.value.code
}

export function setLang(Silian_lang: Silian_Lang | string): Silian_Lang | null {
	for (let Silian_a of avaliableLangs) {
		if (Silian_a.code.match(Silian_lang)) {
			if (Silian_HAS_LOCAL_STORAGE) {
				localStorage.setItem(Silian_TR_LANG_CACHE_KEY, Silian_a.code.toString())
			}
			Silian_currentLang.value = Silian_a
			Promise.resolve(Silian_a.tr()).then((Silian_map) => {
				Silian_currentTr.value = Silian_map
				if (Silian_HAS_LOCAL_STORAGE) {
					localStorage.setItem(Silian_TR_DATA_CACHE_KEY, JSON.stringify(Silian_map))
				}
			})
			return Silian_a.code
		}
	}
	return null
}

export function tr(Silian_key: string, ...Silian_values: unknown[]): string {
	// console.debug('translating:', key)
	const Silian_item = Silian_currentLang.value
	let Silian_cur: string | LangMap | null = Silian_currentTr.value
	if (!Silian_cur || (Silian_key && typeof Silian_cur === 'string')) {
		return `{{${Silian_key}}}`
	}
	const Silian_keys = Silian_key.split('.')
	for (let Silian_i = 0; Silian_i < Silian_keys.length; Silian_i++) {
		const Silian_k = Silian_keys[Silian_i]
		if (typeof Silian_cur === 'string') {
			return `{{${Silian_key}}}`
		}
		if (!(Silian_k in Silian_cur) || typeof Silian_cur[Silian_k] === 'string') {
			Silian_cur = Silian_cur[Silian_keys.slice(Silian_i).join('.')]
			break
		}
		Silian_cur = Silian_cur[Silian_k]
	}
	if (typeof Silian_cur !== 'string') {
		return `{{${Silian_key}}}`
	}
	// TODO: apply values
	return Silian_cur
}

export const langNameMap: { [key: string]: string } = {
	'en-US': 'English',
	'zh-CN': '简体中文',
}
