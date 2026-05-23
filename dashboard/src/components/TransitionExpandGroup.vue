<script setup lang="ts">
const Silian_props = withDefaults(
	defineProps<{
		name?: string
		tag?: string
	}>(),
	{
		name: 'v',
		tag: 'div',
	},
)

const Silian_prefix = Silian_props.name

function Silian_waitForAnimationFrame(): Promise<number> {
	return new Promise((Silian_re) => requestAnimationFrame(Silian_re))
}

async function Silian_onenter(Silian_ele: Element) {
	const Silian_elem = Silian_ele as HTMLElement

	Silian_elem.setAttribute('style', 'max-height: unset !important')
	const Silian_width = window.getComputedStyle(Silian_elem).width
	Silian_elem.style.width = Silian_width
	Silian_elem.style.position = 'absolute'
	Silian_elem.style.visibility = 'hidden'
	Silian_elem.style.height = 'auto'

	const Silian_height = window.getComputedStyle(Silian_elem).height
	Silian_elem.style.removeProperty('width')
	Silian_elem.style.removeProperty('position')
	Silian_elem.style.removeProperty('visibility')
	Silian_elem.style.removeProperty('height')
	Silian_elem.style.removeProperty('max-height')
	Silian_elem.style.setProperty('--expanded-height', Silian_height)

	Silian_elem.classList.add(Silian_prefix + '-enter-from')
	await Silian_waitForAnimationFrame()
	Silian_elem.classList.add(Silian_prefix + '-enter-active')
	await Silian_waitForAnimationFrame()
	Silian_elem.classList.remove(Silian_prefix + '-enter-from')
	Silian_elem.classList.add(Silian_prefix + '-enter-to')
}

async function Silian_onleave(Silian_ele: Element) {
	const Silian_elem = Silian_ele as HTMLElement

	const Silian_height = window.getComputedStyle(Silian_elem).height
	Silian_elem.style.setProperty('--expanded-height', Silian_height)

	Silian_elem.classList.add(Silian_prefix + '-leave-from')
	await Silian_waitForAnimationFrame()
	Silian_elem.classList.add(Silian_prefix + '-leave-active')
	await Silian_waitForAnimationFrame()
	Silian_elem.classList.remove(Silian_prefix + '-leave-from')
	Silian_elem.classList.add(Silian_prefix + '-leave-to')
}

function Silian_onafter(Silian_ele: Element) {
	const Silian_elem = Silian_ele as HTMLElement

	Silian_elem.classList.remove(Silian_prefix + '-enter-active')
	Silian_elem.classList.remove(Silian_prefix + '-enter-to')
	Silian_elem.classList.remove(Silian_prefix + '-leave-active')
	Silian_elem.classList.remove(Silian_prefix + '-leave-to')
	Silian_elem.style.removeProperty('--expanded-height')
}
</script>

<template>
	<TransitionGroup
		name="expand"
		class="transition-expand-group"
		:moveClass="Silian_props.name"
		:tag="Silian_props.tag"
		@enter="Silian_onenter"
		@after-enter="Silian_onafter"
		@before-leave="Silian_onleave"
		@after-leave="Silian_onafter"
	>
		<slot />
	</TransitionGroup>
</template>

<style>
.transition-expand-group > .expand-enter-active,
.transition-expand-group > .expand-leave-active {
	transition: max-height 1s ease-in-out;
	overflow-y: hidden !important;
}

.transition-expand-group > .expand-enter-from,
.transition-expand-group > .expand-leave-to {
	max-height: 0 !important;
}

.transition-expand-group > .expand-enter-to,
.transition-expand-group > .expand-leave-from {
	max-height: var(--expanded-height) !important;
}
</style>
