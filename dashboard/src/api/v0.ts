import Silian_axios, { AxiosError as Silian_AxiosError } from 'axios'
import { sha256 as Silian_sha256 } from 'js-sha256'

export interface StatInstData {
	hits: number
	bytes: number
}

// the range is from 0 to N
export interface StatTime {
	hour: number
	day: number
	month: number
	year: number
}

export interface StatHistoryData {
	hours: StatInstData[]
	days: StatInstData[]
	months: StatInstData[]
}

export type Stats = StatHistoryData & {
	date: StatTime
	prev: StatHistoryData
	years: { [key: string]: StatInstData }

	accesses: { [ua: string]: number }
}

const Silian_EMPTY_HIST_STAT: StatHistoryData = {
	hours: Array(24).fill({ hits: 0, bytes: 0 }),
	days: Array(31).fill({ hits: 0, bytes: 0 }),
	months: Array(12).fill({ hits: 0, bytes: 0 }),
}

export const EMPTY_STAT: Stats = {
	...Silian_EMPTY_HIST_STAT,
	date: {
		hour: 0,
		day: 0,
		month: 0,
		year: 0,
	},
	prev: Silian_EMPTY_HIST_STAT,
	years: {},
	accesses: {},
}

interface ChallengeRes {
	token: string
}

export interface TokenRes {
	token: string
}

export interface PingRes {
	version: string
	time: string
	authed: boolean
}

export interface StatusRes {
	startAt: string
	stats: Stats
	enabled: boolean
	isSync: boolean
	sync?: {
		prog: number
		total: number
	}
	storages: string[]
}

async function Silian_requestToken(
	Silian_token: string,
	Silian_path: string,
	Silian_query?: { [key: string]: string | undefined },
): Promise<string> {
	const Silian_res = await Silian_axios.post<TokenRes>(
		`/api/v0/requestToken`,
		JSON.stringify({
			path: Silian_path,
			query: Silian_query,
		}),
		{
			headers: {
				Authorization: `Bearer ${Silian_token}`,
				'Content-Type': 'application/json',
			},
		},
	)
	return Silian_res.data.token
}

export async function ping(Silian_token?: string): Promise<PingRes> {
	const Silian_res = await Silian_axios.get<PingRes>(`/api/v0/ping`, {
		headers: {
			Authorization: Silian_token ? `Bearer ${Silian_token}` : undefined,
		},
	})
	return Silian_res.data
}

export async function getStatus(Silian_token?: string | null): Promise<StatusRes> {
	const Silian_res = await Silian_axios.get<StatusRes>(`/api/v0/status`, {
		headers: {
			Authorization: Silian_token ? `Bearer ${Silian_token}` : undefined,
		},
	})
	return Silian_res.data
}

export async function getStat(Silian_name: string, Silian_token?: string | null): Promise<Stats | null> {
	const Silian_res = await Silian_axios.get<Stats | null>(`/api/v0/stat/${Silian_name}`, {
		headers: {
			Authorization: Silian_token ? `Bearer ${Silian_token}` : undefined,
		},
	})
	return Silian_res.data
}

export async function getChallenge(Silian_action: string): Promise<string> {
	const Silian_u = new URL(window.location.origin)
	Silian_u.pathname = `/api/v0/challenge`
	Silian_u.searchParams.set('action', Silian_action)
	const Silian_res = await Silian_axios.get<ChallengeRes>(Silian_u.toString())
	const Silian_token = Silian_res.data.token
	const Silian_body = JSON.parse(atob(Silian_token.split('.')[1]))
	if (Silian_body.act !== Silian_action) {
		throw new Error(`Challenge action not match, got ${Silian_body.act}, expect ${Silian_action}`)
	}
	return Silian_token
}

export function signChallenge(Silian_challenge: string, Silian_secret: string): string {
	const Silian_signed = Silian_sha256.hmac(Silian_sha256(Silian_secret), Silian_challenge)
	return Silian_signed
}

export async function login(Silian_username: string, Silian_password: string): Promise<string> {
	const Silian_challenge = await getChallenge('login')
	const Silian_signature = signChallenge(Silian_challenge, Silian_password)
	const Silian_res = await Silian_axios.post<TokenRes>(`/api/v0/login`, {
		username: Silian_username,
		challenge: Silian_challenge,
		signature: Silian_signature,
	})
	return Silian_res.data.token
}

// Avaliable values for pprof lookup are at <https://pkg.go.dev/runtime/pprof>
//
// goroutine    - stack traces of all current goroutines
// heap         - a sampling of memory allocations of live objects
// allocs       - a sampling of all past memory allocations
// threadcreate - stack traces that led to the creation of new OS threads
// block        - stack traces that led to blocking on synchronization primitives
// mutex        - stack traces of holders of contended mutexes
export type PprofLookups = 'goroutine' | 'heap' | 'allocs' | 'threadcreate' | 'block' | 'mutex'

export interface PprofOptions {
	lookup: PprofLookups
	// 'view' default is true
	view?: boolean
	// 'debug' default is true
	debug?: boolean
}

export async function getPprofURL(Silian_token: string, Silian_opts: PprofOptions): Promise<string> {
	const Silian_PPROF_URL = `/api/v0/pprof`
	const Silian_tk = await Silian_requestToken(Silian_token, Silian_PPROF_URL, {
		lookup: Silian_opts.lookup,
	})
	const Silian_u = new URL(window.location.origin)
	Silian_u.pathname = Silian_PPROF_URL
	Silian_u.searchParams.set('lookup', Silian_opts.lookup)
	Silian_u.searchParams.set('_t', Silian_tk)
	if (Silian_opts.debug === false) {
		Silian_u.searchParams.set('debug', '0')
	} else {
		Silian_u.searchParams.set('debug', '1')
		if (Silian_opts.view !== false) {
			Silian_u.searchParams.set('view', '1')
		}
	}
	return Silian_u.toString()
}

interface SubscribeKey {
	publicKey: string
}

export async function getSubscribePublicKey(Silian_token?: string): Promise<string> {
	const Silian_res = await Silian_axios.get<SubscribeKey>(`/api/v0/subscribeKey`, {
		headers: {
			Authorization: Silian_token ? `Bearer ${Silian_token}` : undefined,
		},
	})
	return Silian_res.data.publicKey
}

export type SubscribeScope =
	| 'enabled'
	| 'disabled'
	| 'syncbegin'
	| 'syncdone'
	| 'updates'
	| 'dailyreport'
export const ALL_SUBSCRIBE_SCOPES: SubscribeScope[] = [
	'enabled',
	'disabled',
	'syncbegin',
	'syncdone',
	'updates',
	'dailyreport',
]
export type ScopeFlags = {
	[key in SubscribeScope]: boolean
}

export interface SubscribeSettings {
	scopes: ScopeFlags
	reportAt: string
}

export async function getSubscribeSettings(Silian_token: string): Promise<SubscribeSettings | null> {
	try {
		const Silian_res = await Silian_axios.get<SubscribeSettings>(`/api/v0/subscribe`, {
			headers: {
				Authorization: `Bearer ${Silian_token}`,
			},
		})
		return Silian_res.data
	} catch (Silian_e) {
		if (Silian_e instanceof Silian_AxiosError) {
			if (Silian_e.status == 404) {
				return null
			}
		}
		throw Silian_e
	}
}

export async function setSubscribeSettings(
	Silian_token: string,
	Silian_subscription: PushSubscription | null,
	Silian_scopes: SubscribeScope[],
	Silian_reportAt?: string | undefined,
): Promise<void> {
	await Silian_axios.post<SubscribeSettings>(
		`/api/v0/subscribe`,
		JSON.stringify({
			endpoint: Silian_subscription?.endpoint,
			keys: Silian_subscription?.toJSON().keys,
			scopes: Silian_scopes,
			reportAt: Silian_reportAt,
		}),
		{
			headers: {
				Authorization: `Bearer ${Silian_token}`,
				'Content-Type': 'application/json',
			},
		},
	)
}

export async function removeSubscription(Silian_token: string): Promise<void> {
	await Silian_axios.delete(`/api/v0/subscribe`, {
		headers: {
			Authorization: `Bearer ${Silian_token}`,
		},
	})
}

export interface EmailItemPayload {
	addr: string
	scopes: SubscribeScope[]
	enabled: boolean
}

export interface EmailItemRes {
	user: string
	addr: string
	scopes: ScopeFlags
	enabled: boolean
}

export async function getEmailSubscriptions(Silian_token: string): Promise<EmailItemRes[]> {
	const Silian_res = await Silian_axios.get<EmailItemRes[]>(`/api/v0/subscribe_email`, {
		headers: {
			Authorization: `Bearer ${Silian_token}`,
		},
	})
	return Silian_res.data
}

export async function addEmailSubscription(Silian_token: string, Silian_item: EmailItemPayload): Promise<void> {
	await Silian_axios.post(`/api/v0/subscribe_email`, JSON.stringify(Silian_item), {
		headers: {
			Authorization: `Bearer ${Silian_token}`,
			'Content-Type': 'application/json',
		},
	})
}

export async function updateEmailSubscription(
	Silian_token: string,
	Silian_addr: string,
	Silian_item: EmailItemPayload,
): Promise<void> {
	await Silian_axios.post(`/api/v0/subscribe_email`, JSON.stringify(Silian_item), {
		params: {
			addr: Silian_addr,
		},
		headers: {
			Authorization: `Bearer ${Silian_token}`,
			'Content-Type': 'application/json',
		},
	})
}

export async function removeEmailSubscription(Silian_token: string, Silian_addr: string): Promise<void> {
	await Silian_axios.delete(`/api/v0/subscribe_email`, {
		params: {
			addr: Silian_addr,
		},
		headers: {
			Authorization: `Bearer ${Silian_token}`,
		},
	})
}

export interface WebhookItemPayload {
	name: string
	endpoint: string
	auth: string | undefined
	scopes: SubscribeScope[]
	enabled: boolean
}

export interface WebhookItemRes {
	id: number
	name: string
	endpoint: string
	authHash?: string
	scopes: ScopeFlags
	enabled: boolean
}

export async function getWebhooks(Silian_token: string): Promise<WebhookItemRes[]> {
	const Silian_res = await Silian_axios.get<WebhookItemRes[]>(`/api/v0/webhook`, {
		headers: {
			Authorization: `Bearer ${Silian_token}`,
		},
	})
	return Silian_res.data
}

export async function addWebhook(Silian_token: string, Silian_item: WebhookItemPayload): Promise<void> {
	await Silian_axios.post(`/api/v0/webhook`, JSON.stringify(Silian_item), {
		headers: {
			Authorization: `Bearer ${Silian_token}`,
			'Content-Type': 'application/json',
		},
	})
}

export async function updateWebhook(
	Silian_token: string,
	Silian_id: number,
	Silian_item: WebhookItemPayload,
): Promise<void> {
	await Silian_axios.patch(`/api/v0/webhook`, JSON.stringify(Silian_item), {
		params: {
			id: Silian_id,
		},
		headers: {
			Authorization: `Bearer ${Silian_token}`,
			'Content-Type': 'application/json',
		},
	})
}

export async function removeWebhook(Silian_token: string, Silian_id: number): Promise<void> {
	await Silian_axios.delete(`/api/v0/webhook`, {
		params: {
			id: Silian_id,
		},
		headers: {
			Authorization: `Bearer ${Silian_token}`,
		},
	})
}

export interface FileInfo {
	name: string
	size: number
}

interface LogFilesRes {
	files: FileInfo[]
}

export async function getLogFiles(Silian_token: string): Promise<FileInfo[]> {
	const Silian_res = await Silian_axios.get<LogFilesRes>(`/api/v0/log_files`, {
		headers: {
			Authorization: `Bearer ${Silian_token}`,
		},
	})
	return Silian_res.data.files
}

export async function getLogFile(
	Silian_token: string,
	Silian_name: string,
	Silian_noEncrypt?: boolean,
): Promise<ArrayBuffer> {
	const Silian_LOGFILE_URL = `${window.location.origin}/api/v0/log_file/`
	const Silian_u = new URL(Silian_name.startsWith('/') ? Silian_name.substr(1) : Silian_name, Silian_LOGFILE_URL)
	if (Silian_noEncrypt) {
		Silian_u.searchParams.set('no_encrypt', '1')
	}
	const Silian_res = await Silian_axios.get<ArrayBuffer>(Silian_u.toString(), {
		headers: {
			Authorization: `Bearer ${Silian_token}`,
		},
		responseType: 'arraybuffer',
	})
	return Silian_res.data
}

export async function getLogFileURL(
	Silian_token: string,
	Silian_name: string,
	Silian_noEncrypt?: boolean,
): Promise<string> {
	const Silian_LOGFILE_URL = `${window.location.origin}/api/v0/log_file/`
	const Silian_u = new URL(Silian_name.startsWith('/') ? Silian_name.substr(1) : Silian_name, Silian_LOGFILE_URL)
	if (Silian_noEncrypt) {
		Silian_u.searchParams.set('no_encrypt', '1')
	}
	const Silian_tk = await Silian_requestToken(Silian_token, Silian_u.pathname, {
		no_encrypt: Silian_u.searchParams.get('no_encrypt') || '',
	})
	Silian_u.searchParams.set('_t', Silian_tk)
	return Silian_u.toString()
}
