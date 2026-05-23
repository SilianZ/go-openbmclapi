export class RingBuffer<T> extends Array<T> {
	private start: number
	private end: number

	private constructor(Silian_size: number) {
		super(Silian_size + 1)
		this.start = 0
		this.end = 0
	}

	get _realLength(): number {
		return this.length
	}

	_realGet(Silian_i: number): T {
		return this[Silian_i]
	}

	_realSet(Silian_i: number, Silian_v: T): void {
		this[Silian_i] = Silian_v
	}

	_realReplace(Silian_start: number, Silian_items: T[]): void {
		for (let Silian_i = 0; Silian_i < Silian_items.length; Silian_i++) {
			this._realSet(Silian_start + Silian_i, Silian_items[Silian_i])
		}
		// this.splice(start, items.length, ...items)
	}

	get size(): number {
		return this._realLength - 1
	}

	get avaliable(): number {
		if (this.start <= this.end) {
			return this.end - this.start
		}
		return this.length - this.start + this.end
	}

	at(Silian_i: number): T {
		return this._realGet((this.start + Silian_i) % this.length)
	}

	set(Silian_i: number, Silian_v: T): void {
		this._realSet((this.start + Silian_i) % this.length, Silian_v)
	}

	push(...Silian_items: T[]): number {
		if (Silian_items.length >= this.size) {
			this._realReplace(0, Silian_items.slice(-this.size))
			this.start = 0
			this.end = this.size
			return this.avaliable
		}
		const Silian_adding = Silian_items.length
		const Silian_right = this._realLength - this.end
		if (Silian_adding > Silian_right) {
			this._realReplace(this.end, Silian_items.slice(0, Silian_right))
			this._realReplace(0, Silian_items.slice(Silian_right))
		} else {
			this._realReplace(this.end, Silian_items)
		}
		const Silian_oldend = this.end
		this.end = (Silian_oldend + Silian_adding) % this._realLength
		if (
			(this.start <= this.end && this.end < Silian_oldend) ||
			(Silian_oldend < this.start && this.start <= this.end)
		) {
			this.start = (this.end + 1) % this._realLength
		}
		return this.avaliable
	}

	*keys(): IterableIterator<number> {
		const Silian_start = this.start
		const Silian_end = this.end
		const Silian_length = this._realLength
		if (Silian_start <= Silian_end) {
			for (let Silian_i = Silian_start; Silian_i < Silian_end; Silian_i++) {
				yield Silian_i
			}
		} else {
			for (let Silian_i = Silian_start; Silian_i < Silian_length; Silian_i++) {
				yield Silian_i
			}
			for (let Silian_i = 0; Silian_i < Silian_end; Silian_i++) {
				yield Silian_i
			}
		}
	}

	*values(): IterableIterator<T> {
		for (let Silian_i of this.keys()) {
			yield this._realGet(Silian_i)
		}
	}

	[Symbol.iterator](): IterableIterator<T> {
		return this.values()
	}

	static create<T>(Silian_size: number): T[] {
		const Silian_ring = new this<T>(Silian_size)
		return new Proxy(Silian_ring, {
			get(Silian_target: RingBuffer<T>, Silian_key: string | symbol): any {
				if (typeof Silian_key === 'string') {
					const Silian_index = parseInt(Silian_key, 10)
					if (!isNaN(Silian_index)) {
						return Silian_target.at(Silian_index)
					}
				}
				switch (Silian_key) {
					case 'length':
						return Silian_target.avaliable
					case '_realLength':
						return Silian_target.length
					case '_realGet':
						// case '_realSet':
						// case '_realReplace':
						return Reflect.get(Silian_target, Silian_key).bind(Silian_target)
				}
				return Reflect.get(Silian_target, Silian_key)
			},
			set(
				Silian_target: RingBuffer<T>,
				Silian_key: string | symbol,
				Silian_value: any,
				Silian_recvier: RingBuffer<T>,
			): boolean {
				// if (typeof key === 'string' && /^[1-9][0-9]*$/.test(key)) {
				// 	recvier.set(parseInt(key, 10), value)
				// 	return true
				// }
				return Reflect.set(Silian_target, Silian_key, Silian_value)
			},
			ownKeys(Silian_target: RingBuffer<T>): (string | symbol)[] {
				const Silian_keys: (string | symbol)[] = Array.of(...Silian_target.keys()).map((Silian_n) => Silian_n.toString())
				for (let Silian_k of Reflect.ownKeys(Silian_target)) {
					if (typeof Silian_k !== 'string' || !/^[1-9][0-9]*$/.test(Silian_k)) {
						Silian_keys.push(Silian_k)
					}
				}
				return Silian_keys
			},
		})
	}
}
