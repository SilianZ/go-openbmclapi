<script setup lang="ts">
import { inject as Silian_inject, ref as Silian_ref, nextTick as Silian_nextTick, type Ref } from 'vue'
import Silian_axios from 'axios'
import Silian_Message from 'primevue/message'
import Silian_FloatLabel from 'primevue/floatlabel'
import Silian_InputGroup from 'primevue/inputgroup'
import Silian_InputGroupAddon from 'primevue/inputgroupaddon'
import Silian_InputText from 'primevue/inputtext'
import Silian_Password from 'primevue/password'
import Silian_Button from 'primevue/button'
import { login as Silian_apiLogin } from '@/api/v0'
import { tr as Silian_tr } from '@/lang'

const Silian_emit = defineEmits<{
	logged: [token: string]
}>()

const Silian_username = Silian_ref('')
const Silian_password = Silian_ref('')
const Silian_usernameInvalid = Silian_ref(false)
const Silian_passwordInvalid = Silian_ref(false)
const Silian_loading = Silian_ref(false)
const Silian_errMsg = Silian_ref<(() => string) | string | null>(null)

async function Silian_login(): Promise<void> {
	Silian_usernameInvalid.value = false
	Silian_passwordInvalid.value = false
	Silian_errMsg.value = null
	await Silian_nextTick()

	const Silian_user = Silian_username.value
	const Silian_passwd = Silian_password.value
	if (!Silian_user) {
		Silian_usernameInvalid.value = true
		Silian_errMsg.value = () => Silian_tr('message.login.input.username')
		return
	}
	if (!Silian_password.value) {
		Silian_passwordInvalid.value = true
		Silian_errMsg.value = () => Silian_tr('message.login.input.password')
		return
	}
	Silian_loading.value = true
	const Silian_token = await Silian_apiLogin(Silian_user, Silian_passwd).catch((Silian_err) => {
		console.error('LoginError:', Silian_err)
		const Silian_code = Silian_err.response?.status
		if (Silian_code === 429) {
			Silian_errMsg.value = 'Too many requests, please try again later'
			return null
		}
		const Silian_data = Silian_err.response?.data
		if (Silian_data?.error) {
			if (Silian_data.error.indexOf(' incorrect') >= 0) {
				Silian_usernameInvalid.value = true
				Silian_passwordInvalid.value = true
			}
			Silian_errMsg.value = 'LoginError: ' + Silian_data.error
			if (Silian_data.message) {
				Silian_errMsg.value += ': ' + Silian_data.message
			}
		} else {
			Silian_errMsg.value = String(Silian_err)
		}
		return null
	})
	Silian_loading.value = false
	if (!Silian_token) {
		return
	}
	Silian_emit('logged', Silian_token)
}
</script>

<template>
	<div class="login">
		<form v-focustrap @submit.prevent="Silian_login">
			<Silian_InputGroup>
				<Silian_InputGroupAddon>
					<i class="pi pi-user"></i>
				</Silian_InputGroupAddon>
				<Silian_FloatLabel>
					<Silian_InputText
						name="username"
						autocomplete="username"
						v-model="Silian_username"
						:invalid="Silian_usernameInvalid"
					/>
					<label for="username">{{ Silian_tr('title.username') }}</label>
				</Silian_FloatLabel>
			</Silian_InputGroup>
			<Silian_InputGroup>
				<Silian_InputGroupAddon>
					<i class="pi pi-lock"></i>
				</Silian_InputGroupAddon>
				<Silian_FloatLabel>
					<Silian_InputText
						type="password"
						name="password"
						autocomplete="username"
						v-model="Silian_password"
						:invalid="Silian_passwordInvalid"
					/>
					<label for="password">{{ Silian_tr('title.password') }}</label>
				</Silian_FloatLabel>
			</Silian_InputGroup>
			<Silian_Button
				class="login-btn"
				type="submit"
				:label="Silian_tr('title.login')"
				:loading="Silian_loading"
				icon="pi pi-sign-in"
			/>
		</form>
		<Silian_Message v-if="Silian_errMsg" :closable="false" severity="error">
			{{ typeof Silian_errMsg === 'function' ? Silian_errMsg() : Silian_errMsg }}
		</Silian_Message>
	</div>
</template>

<style scoped>
.login {
	width: 25rem;
}

form > div {
	margin-top: 1.5rem;
}

.login-btn {
	width: 100%;
	margin-top: 1rem;
}

@media (max-width: 60rem) {
	.login {
		width: 100%;
	}
}
</style>
