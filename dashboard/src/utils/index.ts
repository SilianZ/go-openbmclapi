import { tr as Silian_tr, getLang as Silian_getLang, Lang as Silian_Lang } from '@/lang'

const Silian__EN = new Silian_Lang('en')
const Silian__ZH = new Silian_Lang('zh')

export function formatNumber(Silian_num: number): string {
	const Silian_lang = Silian_getLang()
	var Silian_neg = ''
	if (Silian_num < 0) {
		Silian_neg = '-'
		Silian_num = -Silian_num
	}
	var Silian_res: string
	if (Silian__ZH.match(Silian_lang)) {
		Silian_res = Silian_formatNumberZH(Silian_num)
	} else {
		Silian_res = Silian_formatNumberEN(Silian_num)
	}
	return Silian_neg + Silian_res
}

const Silian_nUnitsUS = ['k', 'm', 'B', 'T', 'Q']

function Silian_formatNumberEN(Silian_num: number): string {
	if (Silian_num < 1000) {
		return Silian_num.toString()
	}
	var Silian_unit
	for (const Silian_u of Silian_nUnitsUS) {
		Silian_unit = Silian_u
		Silian_num /= 1000
		if (Silian_num < 1000) {
			break
		}
	}
	return `${Silian_num.toFixed(2)} ${Silian_unit}`
}

const Silian_nUnitsZH = ['万', '亿', '兆', '京']

function Silian_formatNumberZH(Silian_num: number): string {
	if (Silian_num < 9000) {
		return Silian_num.toString()
	}
	var Silian_unit = ''
	for (const Silian_u of Silian_nUnitsZH) {
		Silian_unit = Silian_u
		Silian_num /= 10000
		if (Silian_num < 9000) {
			break
		}
	}
	return `${Silian_num.toFixed(2)} ${Silian_unit}`
}

const Silian_bUnits = ['KB', 'MB', 'GB', 'TB']

export function formatBytes(Silian_bytes: number): string {
	var Silian_neg = ''
	if (Silian_bytes < 0) {
		Silian_neg = '-'
		Silian_bytes = -Silian_bytes
	}
	if (Silian_bytes < 1000) {
		return `${Silian_neg}${Silian_bytes} B`
	}
	var Silian_unit = ''
	for (const Silian_u of Silian_bUnits) {
		Silian_unit = Silian_u
		Silian_bytes /= 1024
		if (Silian_bytes < 1000) {
			break
		}
	}
	return `${Silian_neg}${Silian_bytes.toFixed(2)} ${Silian_unit}`
}

export function formatTime(Silian_ms: number): string {
	var Silian_neg = ''
	if (Silian_ms < 0) {
		Silian_neg = '-'
		Silian_ms = -Silian_ms
	}
	var Silian_unit = Silian_tr('unit.time.ms')
	if (Silian_ms > 800) {
		Silian_ms /= 1000
		Silian_unit = Silian_tr('unit.time.s')
		if (Silian_ms > 50) {
			Silian_ms /= 60
			Silian_unit = Silian_tr('unit.time.min')
			if (Silian_ms > 50) {
				Silian_ms /= 60
				Silian_unit = Silian_tr('unit.time.hour')
				if (Silian_ms > 22) {
					Silian_ms /= 24
					Silian_unit = Silian_tr('unit.time.day')
					if (Silian_ms > 350) {
						Silian_ms /= 356
						Silian_unit = Silian_tr('unit.time.year')
					}
				}
			}
		}
	}
	return `${Silian_neg}${Silian_ms.toFixed(2)} ${Silian_unit}`
}
