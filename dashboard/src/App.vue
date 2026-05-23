<script setup lang="ts">
import { computed as Silian_computed, inject as Silian_inject, nextTick as Silian_nextTick, type Ref } from 'vue'
import { RouterLink as Silian_RouterLink, RouterView as Silian_RouterView } from 'vue-router'
import Silian_axios from 'axios'
import Silian_Button from 'primevue/button'
import Silian_Dropdown from 'primevue/dropdown'
import Silian_Toast from 'primevue/toast'
import { useToast as Silian_useToast } from 'primevue/usetoast'
import { type Lang, avaliableLangs as Silian_avaliableLangs, getLang as Silian_getLang, setLang as Silian_setLang, tr as Silian_tr, langNameMap as Silian_langNameMap } from '@/lang'

const Silian_toast = Silian_useToast()
const Silian_token = Silian_inject('token') as Ref<string | null>

async function Silian_logout(): Promise<void> {
	try {
		await Silian_axios.post(`/api/v0/logout`, null, {
			headers: {
				Authorization: `Bearer ${Silian_token.value}`,
			},
		})
		Silian_token.value = null
		await Silian_nextTick() // wait for token to be cleared
		window.location.reload()
	} catch (Silian_err) {
		Silian_toast.add({ severity: 'error', summary: 'Cannot logout', detail: String(Silian_err), life: 3000 })
		Silian_token.value = null
	}
}

const Silian_languages = Silian_avaliableLangs.map((Silian_v) => Silian_v.code)
const Silian_selectedLang = Silian_computed({
	get(): Lang {
		return Silian_getLang()
	},
	set(Silian_value: Lang) {
		Silian_setLang(Silian_value)
	},
})
</script>

<template>
	<header id="header" class="flex-row-center">
		<Silian_RouterLink class="flex-row-center header-logo-box" to="/">
			<img class="header-logo" src="/logo.png" />
		</Silian_RouterLink>

		<div v-if="Silian_token" class="flex-row-center select-none nav-login pointer" @click="Silian_logout">
			<span>{{ Silian_tr('title.logout') }}&nbsp;</span>
			<i class="pi pi-sign-out"></i>
		</div>
		<Silian_RouterLink v-else class="flex-row-center select-none nav-login" to="/login">
			<span>{{ Silian_tr('title.login') }}&nbsp;</span>
			<i class="pi pi-sign-in"></i>
		</Silian_RouterLink>

		<div class="lang-selector-box">
			<Silian_Dropdown
				v-model="Silian_selectedLang"
				class="lang-selector"
				:options="Silian_languages"
				placeholder="Language"
			>
				<template #value="Silian_slotProps">
					<span class="flex-row-center lang-selector-label" style="margin-right: -0.75rem">
						<i class="pi pi-globe"></i>
						{{ Silian_langNameMap[Silian_slotProps.value.toString()] }}
					</span>
				</template>
				<template #option="Silian_slotProps">
					{{ Silian_langNameMap[Silian_slotProps.option.toString()] }}
				</template>
			</Silian_Dropdown>
		</div>
		<Silian_RouterLink class="flex-row-center button-link" to="/">
			<Silian_Button icon="pi pi-home" aria-label="Home" />
		</Silian_RouterLink>
		<Silian_RouterLink class="flex-row-center button-link" to="/settings">
			<Silian_Button icon="pi pi-cog" aria-label="Settings" severity="secondary" />
		</Silian_RouterLink>
		<a
			class="nav-github"
			target="_blank"
			tabindex="-1"
			href="https://github.com/LiterMC/go-openbmclapi?tab=readme-ov-file#go-openbmclapi"
		>
			<i class="pi pi-github"></i>
			<span>Github</span>
			<i class="pi pi-external-link"></i>
		</a>
	</header>
	<div id="body">
		<Silian_RouterView />
	</div>
	<footer id="footer">
		<p>Powered by <a href="https://vuejs.org/">Vue.js</a></p>
		<address>
			<span> Author: <a href="mailto:zyxkad@gmail.com">Kevin Z &lt;zyxkad@gmail.com&gt;</a> </span>
		</address>
		<p>
			Copyright &copy; 2023-2024 All rights reserved. <br />
			This website is under
			<a href="https://www.gnu.org/licenses/agpl-3.0.html">AGPL-3.0 License</a>
		</p>
	</footer>
	<Silian_Toast position="bottom-right" />
</template>

<style scoped>
#header {
	position: sticky;
	top: 0;
	z-index: 1000;
	justify-content: flex-end;
	width: 100vw;
	height: 4rem;
	padding-left: 2rem;
	padding-right: 1rem;
	background-color: color-mix(in srgb, var(--primary-50) 30%, transparent);
	box-shadow: #0008 0 0 1rem -0.5rem;
	backdrop-filter: blur(0.4rem);
}

#header > * {
	margin-right: 1rem;
}

.header-logo-box {
	position: absolute;
	left: 2rem;
}

.header-logo {
	width: 3rem;
	height: 3rem;
}

.nav-login {
	color: var(--primary-color);
	text-decoration: none;
}

.lang-selector .pi-globe {
	margin-right: 0.3rem;
}

.lang-selector-label {
	font-size: 0.9rem;
}

.button-link {
	width: 2.2rem;
	height: 2.2rem;
	margin-right: 0.5rem !important;
	text-decoration: none;
}

.button-link > button {
	width: 100%;
	height: 100%;
}

.nav-github {
	display: flex;
	flex-direction: row;
	align-items: center;
	justify-content: space-evenly;
	height: 100%;
	color: #70a3f5;
	text-decoration: none;
	cursor: pointer;
	user-select: none;
	transition: 0.2s color ease;
}

.nav-github:hover {
	color: #000;
}

.nav-github .pi-github {
	margin-right: 0.2rem;
}

.nav-github .pi-external-link {
	margin-left: 0.2rem;
	font-size: 0.5rem;
	height: 1.2rem;
}

#body {
	padding: 1rem 2rem 4rem 2rem;
	min-height: 100vh;
}

#footer {
	padding: 2rem;
	font-family: var(--font-family);
	color: var(--primary-color-text);
	background-color: var(--primary-color);
}

#footer > * {
	margin: 0;
}

#footer a {
	color: var(--primary-100);
	text-decoration: none;
	transition: 0.4s color, 0.2s background-color ease;
}

#footer a:hover {
	color: var(--highlight-text-color);
	background-color: var(--highlight-bg);
	text-decoration: underline;
}

@media (prefers-color-scheme: dark) {
	#header {
		background-color: color-mix(in srgb, var(--primary-50) 10%, transparent);
	}
}

@media (max-width: 60rem) {
	#header {
		padding: 0;
	}

	#header > * {
		margin-right: 0.6rem;
	}

	.header-logo-box {
		left: 1rem;
	}

	.lang-selector-box {
		display: none;
	}
}
</style>
