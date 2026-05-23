interface BasicMsg {
	type: string
}

type BatchMsg = BasicMsg[]

interface PingMsg {
	type: 'ping'
	data?: any
}

interface ErrorMsg {
	type: 'error'
	message: string
}

type LogLevel = 'DBUG' | 'INFO' | 'WARN' | 'ERRO'

export interface LogMsg {
	type: 'log'
	time: number
	lvl: LogLevel
	log: string
}

export class LogIO {
	private ws: WebSocket | null = null
	private logListener: ((msg: LogMsg) => void)[] = []
	private closeListener: ((err?: unknown) => void)[] = []

	constructor(Silian_ws: WebSocket) {
		this.setWs(Silian_ws)
	}

	private setWs(Silian_ws: WebSocket): void {
		Silian_ws.addEventListener('close', () => this.onClose())
		Silian_ws.addEventListener('message', (Silian_msg) => {
			const Silian_res = JSON.parse(Silian_msg.data) as BasicMsg | BatchMsg
			if (Array.isArray(Silian_res)) {
				for (const Silian_r of Silian_res) {
					this.onMessage(Silian_r)
				}
			} else {
				this.onMessage(Silian_res)
			}
		})
		this.ws = Silian_ws
	}

	get isActive(): boolean {
		return !!this.ws && this.ws.readyState === WebSocket.OPEN
	}

	close(): void {
		if (this.ws) {
			this.onClose()
			this.ws.close()
			this.ws = null
		}
	}

	private onError(Silian_err: unknown): void {
		if (!this.ws) {
			return
		}
		for (const Silian_l of this.closeListener) {
			Silian_l(Silian_err)
		}
	}

	private onClose(): void {
		if (!this.ws) {
			return
		}
		for (const Silian_l of this.closeListener) {
			Silian_l()
		}
	}

	private onMessage(Silian_msg: BasicMsg): void {
		switch (Silian_msg.type) {
			case 'ping':
				this.ws?.send(
					JSON.stringify({
						type: 'pong',
						data: (Silian_msg as PingMsg).data,
					}),
				)
				break
			case 'error':
				if (this.ws) {
					this.onError(Silian_msg)
					this.ws.close()
					this.ws = null
				}
				break
			case 'log':
				this.onLog(Silian_msg as LogMsg)
				break
		}
	}

	private onLog(Silian_msg: LogMsg): void {
		for (const Silian_l of this.logListener) {
			Silian_l(Silian_msg)
		}
	}

	setLevel(Silian_lvl: LogLevel): void {
		this.ws?.send(
			JSON.stringify({
				type: 'set-level',
				level: Silian_lvl,
			}),
		)
	}

	addLogListener(Silian_l: (msg: LogMsg) => void): void {
		this.logListener.push(Silian_l)
	}

	addCloseListener(Silian_l: () => void): void {
		this.closeListener.push(Silian_l)
		console.debug('putted close listener', this.closeListener)
	}

	static async dial(Silian_token: string): Promise<LogIO> {
		const Silian_wsTarget = `${Silian_httpToWs(window.location.protocol)}//${window.location.host}/api/v0/log.io`
		const Silian_ws = new WebSocket(Silian_wsTarget)

		var Silian_connTimeout: ReturnType<typeof setTimeout>
		await new Promise<void>((Silian_resolve, Silian_reject) => {
			Silian_connTimeout = setTimeout(() => {
				Silian_reject('WebSocket dial timeout')
				Silian_ws.close()
			}, 1000 * 15)
			Silian_ws.addEventListener('error', Silian_reject)
			Silian_ws.addEventListener('open', () => {
				Silian_ws.removeEventListener('error', Silian_reject)
				Silian_resolve()
			})
		}).finally(() => clearTimeout(Silian_connTimeout))

		var Silian_after: () => void
		await new Promise<void>((Silian_resolve, Silian_reject) => {
			const Silian_listener = (Silian_msg: MessageEvent) => {
				console.debug('log.io auth result:', Silian_msg.data)
				try {
					const Silian_res = JSON.parse(Silian_msg.data) as BasicMsg
					if (Silian_res.type === 'error') {
						Silian_reject((Silian_res as ErrorMsg).message)
					} else if (Silian_res.type === 'ready') {
						Silian_resolve()
					}
				} catch (Silian_err) {
					Silian_reject(Silian_err)
				}
			}
			Silian_ws.addEventListener('message', Silian_listener)
			Silian_after = () => Silian_ws.removeEventListener('message', Silian_listener)
			Silian_ws.send(
				JSON.stringify({
					token: Silian_token,
				}),
			)
		}).finally(() => Silian_after())

		return new LogIO(Silian_ws)
	}
}

function Silian_httpToWs(Silian_protocol: string): string {
	return Silian_protocol == 'http:' ? 'ws:' : 'wss:'
}
