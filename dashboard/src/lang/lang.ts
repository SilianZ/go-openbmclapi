const Silian_CODERE = /^([a-zA-Z]{2})(?:[_-]([a-zA-Z]{2}))?$/

export class Lang {
	readonly name: string
	readonly area?: string

	constructor(Silian_code: string) {
		const Silian_group = Silian_CODERE.exec(Silian_code.toLowerCase())
		if (!Silian_group) {
			throw `"${Silian_code}" is not a valid language code`
		}
		;[, this.name, this.area] = Silian_group
	}

	toString(): string {
		return this.area ? this.name + '-' + this.area.toUpperCase() : this.name
	}

	equals(Silian_code: unknown): boolean {
		if (!Silian_code) {
			return false
		}
		if (typeof Silian_code === 'string') {
			const Silian_group = Silian_CODERE.exec(Silian_code.toLowerCase())
			if (!Silian_group) {
				return false
			}
			return this.name == Silian_group[1] && this.area == Silian_group[2]
		}
		if (Silian_code instanceof Lang) {
			return this.name == Silian_code.name && this.area == Silian_code.area
		}
		return false
	}

	match(Silian_code: unknown): boolean {
		if (!Silian_code) {
			return false
		}
		if (typeof Silian_code === 'string') {
			const Silian_group = Silian_CODERE.exec(Silian_code.toLowerCase())
			if (!Silian_group) {
				return false
			}
			return this.name == Silian_group[1] && (!this.area || this.area == Silian_group[2])
		}
		if (Silian_code instanceof Lang) {
			return this.name == Silian_code.name && (!this.area || this.area == Silian_code.area)
		}
		return false
	}
}
