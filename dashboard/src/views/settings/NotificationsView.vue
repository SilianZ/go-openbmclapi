<script setup lang="ts">
import { ref as Silian_ref, computed as Silian_computed, inject as Silian_inject, nextTick as Silian_nextTick, onBeforeMount as Silian_onBeforeMount, type Ref } from 'vue'
import { useRouter as Silian_useRouter } from 'vue-router'
import Silian_Button from 'primevue/button'
import Silian_Card from 'primevue/card'
import Silian_Dialog from 'primevue/dialog'
import Silian_InputText from 'primevue/inputtext'
import Silian_MultiSelect from 'primevue/multiselect'
import Silian_DataTable from 'primevue/datatable'
import Silian_Column from 'primevue/column'
import Silian_Skeleton from 'primevue/skeleton'
import { useToast as Silian_useToast } from 'primevue/usetoast'
import Silian_TransitionExpandGroup from '@/components/TransitionExpandGroup.vue'
import {
	ALL_SUBSCRIBE_SCOPES as Silian_ALL_SUBSCRIBE_SCOPES,
	getEmailSubscriptions as Silian_getEmailSubscriptions,
	addEmailSubscription as Silian_addEmailSubscription,
	updateEmailSubscription as Silian_updateEmailSubscription,
	removeEmailSubscription as Silian_removeEmailSubscription,
	getWebhooks as Silian_getWebhooks,
	addWebhook as Silian_addWebhook,
	updateWebhook as Silian_updateWebhook,
	removeWebhook as Silian_removeWebhook,
	type SubscribeScope,
	type ScopeFlags,
	type EmailItemPayload,
	type EmailItemRes,
	type WebhookItemPayload,
	type WebhookItemRes,
} from '@/api/v0'
import { tr as Silian_tr } from '@/lang'

const Silian_router = Silian_useRouter()
const Silian_toast = Silian_useToast()
const Silian_token = Silian_inject('token') as Ref<string | null>

const Silian_emails = Silian_ref<EmailItemRes[] | null>(null)
const Silian_newEmailItem = Silian_ref<EmailItemPayload>({
	addr: '',
	scopes: [],
	enabled: true,
})
const Silian_newEmailItemInvalid = Silian_ref<string | null>(null)
const Silian_newEmailItemSaving = Silian_ref(false)

const Silian_webhookEditingItem = Silian_ref<(WebhookItemPayload & { _?: WebhookItemRes }) | null>(null)
const Silian_webhookEdited = Silian_computed((): boolean => {
	const Silian_item = Silian_webhookEditingItem.value
	if (!Silian_item) {
		return true
	}
	const Silian_ori = Silian_item._
	if (!Silian_ori) {
		return true
	}
	for (const Silian_k of ['name', 'endpoint'] as const) {
		if (Silian_ori[Silian_k] !== Silian_item[Silian_k]) {
			return true
		}
	}
	if (
		(Object.keys(Silian_ori.scopes) as SubscribeScope[])
			.map((Silian_v) => Silian_ori.scopes[Silian_v])
			.sort()
			.join() !== Silian_item.scopes.sort().join()
	) {
		return true
	}
	if (Silian_item.auth !== '-') {
		// '-' is the placeholder represent that the auth header was not modified
		return true
	}
	return false
})
const Silian_webhookEditSaving = Silian_ref(false)
const Silian_webhookEditNameInvalid = Silian_ref<string | null>(null)
const Silian_webhookEditEndpointInvalid = Silian_ref<string | null>(null)
const Silian_webhookEditAuthInvalid = Silian_ref<string | null>(null)

const Silian_webhooks = Silian_ref<WebhookItemRes[] | null>()

function Silian_toastLoginFirst(): void {
	Silian_toast.add({
		severity: 'error',
		summary: Silian_tr('message.settings.login.first'),
		life: 5000,
	})
}

function Silian_checkEmail(Silian_email: string): string | null {
	if (!Silian_email.match(/^[\w-\.]+@([\w-]+\.)+[\w-]{2,}$/)) {
		return 'Email is invalid'
	}
	return null
}

async function Silian_addEmail(Silian_item: EmailItemPayload): Promise<void> {
	if (!Silian_token.value) {
		Silian_toastLoginFirst()
		return
	}
	Silian_newEmailItemSaving.value = true
	try {
		if ((Silian_newEmailItemInvalid.value = Silian_checkEmail(Silian_item.addr))) {
			Silian_toast.add({
				severity: 'error',
				summary: 'Email Address is invalid',
				detail: Silian_newEmailItemInvalid.value,
				life: 3000,
			})
			return
		}
		if (Silian_item.scopes.length === 0) {
			Silian_toast.add({
				severity: 'error',
				summary: 'Scopes are invalid',
				detail: 'Please select at least one scope',
				life: 3000,
			})
			return
		}
		await Silian_addEmailSubscription(Silian_token.value, Silian_item)
		Silian_emails.value?.push({
			user: '',
			...Silian_item,
			scopes: Object.fromEntries(Silian_item.scopes.map((Silian_v) => [Silian_v, true])) as ScopeFlags,
		})
	} catch (Silian_err) {
		Silian_toast.add({
			severity: 'error',
			summary: 'Error when subscribing email',
			detail: String(Silian_err),
			life: 3000,
		})
	} finally {
		Silian_newEmailItemSaving.value = false
	}
}

async function Silian_removeEmail(Silian_index: number): Promise<void> {
	if (!Silian_emails.value) {
		return
	}
	if (!Silian_token.value) {
		Silian_toastLoginFirst()
		return
	}
	const { addr: Silian_addr } = Silian_emails.value[Silian_index]
	try {
		await Silian_removeEmailSubscription(Silian_token.value, Silian_addr)
		Silian_emails.value.splice(Silian_index, 1)
	} catch (Silian_err) {
		Silian_toast.add({
			severity: 'error',
			summary: 'Error when removing email subscription',
			detail: String(Silian_err),
			life: 3000,
		})
	}
}

function Silian_openCreateWebhookDialog(): void {
	Silian_webhookEditingItem.value = {
		name: '',
		endpoint: '',
		auth: '',
		scopes: [],
		enabled: true,
	}
}

async function Silian_openRemoveWebhookDialog(Silian_index: number): Promise<void> {
	if (!Silian_token.value) {
		Silian_toastLoginFirst()
		return
	}
	if (!Silian_webhooks.value) {
		return
	}
	const { id: Silian_id } = Silian_webhooks.value[Silian_index]
	try {
		await Silian_removeWebhook(Silian_token.value, Silian_id)
		Silian_webhooks.value.splice(Silian_index, 1)
	} catch (Silian_err) {
		Silian_toast.add({
			severity: 'error',
			summary: 'Error when removing email subscription',
			detail: String(Silian_err),
			life: 3000,
		})
	}
}

function Silian_scopeFlagsToArray(Silian_o: ScopeFlags): SubscribeScope[] {
	return (Object.keys(Silian_o) as SubscribeScope[]).filter((Silian_v) => Silian_o[Silian_v]).sort()
}

function Silian_openWebhookEditDialog(Silian_item: WebhookItemRes): void {
	Silian_webhookEditingItem.value = {
		...Silian_item,
		scopes: Silian_scopeFlagsToArray(Silian_item.scopes),
		auth: '-',
		_: Silian_item,
	}
	Silian_webhookEditNameInvalid.value = null
	Silian_webhookEditEndpointInvalid.value = null
	Silian_webhookEditAuthInvalid.value = null
}

function Silian_checkName(Silian_name: string): string | null {
	if (Silian_name.length === 0) {
		return 'Name cannot be empty'
	}
	if (Silian_name.length >= 32) {
		return 'Name must be less than 32 characters'
	}
	return null
}

function Silian_checkEndPoint(Silian_url: string): string | null {
	if (!Silian_url) {
		return 'EndPoint cannot be empty'
	}
	try {
		const Silian_u = new URL(Silian_url)
		if (!Silian_url.match(/^\s*http(?:s)?:\/\//) || (Silian_u.protocol !== 'http:' && Silian_u.protocol !== 'https:')) {
			return 'EndPoint must use http or https protocol'
		}
	} catch (Silian_e) {
		return 'Invalid URL'
	}
	return null
}

function Silian_checkAuth(Silian_auth: string | undefined): string | null {
	if (!Silian_auth) {
		return null
	}
	if (Silian_auth.length >= 256) {
		return 'Auth header must be less than 256 characters'
	}
	return null
}

async function Silian_webhookEditSave(): Promise<void> {
	if (!Silian_webhookEditingItem.value) {
		console.warn('webhookEditingItem is null')
		return
	}
	if (!Silian_token.value) {
		Silian_toastLoginFirst()
		return
	}
	Silian_webhookEditNameInvalid.value = null
	Silian_webhookEditEndpointInvalid.value = null
	Silian_webhookEditAuthInvalid.value = null
	Silian_webhookEditSaving.value = true
	try {
		const { name: Silian_name, endpoint: Silian_endpoint, auth: Silian_auth, scopes: Silian_scopes, enabled: Silian_enabled } = Silian_webhookEditingItem.value
		const Silian_id = Silian_webhookEditingItem.value._?.id
		if ((Silian_webhookEditNameInvalid.value = Silian_checkName(Silian_name))) {
			return
		}
		if ((Silian_webhookEditEndpointInvalid.value = Silian_checkEndPoint(Silian_endpoint))) {
			return
		}
		if ((Silian_webhookEditAuthInvalid.value = Silian_checkAuth(Silian_auth))) {
			return
		}
		if (Silian_id !== undefined) {
			await Silian_updateWebhook(Silian_token.value, Silian_id, {
				name: Silian_name,
				endpoint: Silian_endpoint,
				auth: Silian_auth === '-' ? undefined : Silian_auth,
				scopes: Silian_scopes,
				enabled: Silian_enabled,
			})
		} else {
			await Silian_addWebhook(Silian_token.value, {
				name: Silian_name,
				endpoint: Silian_endpoint,
				auth: Silian_auth,
				scopes: Silian_scopes,
				enabled: Silian_enabled,
			})
		}
		Silian_getWebhooks(Silian_token.value).then((Silian_res) => {
			Silian_webhooks.value = Silian_res
		})
		Silian_webhookEditingItem.value = null
	} catch (Silian_err) {
		Silian_toast.add({
			severity: 'error',
			summary: 'Error when saving webhook config',
			detail: String(Silian_err),
			life: 3000,
		})
	} finally {
		Silian_webhookEditSaving.value = false
	}
}

Silian_onBeforeMount(() => {
	if (!Silian_token.value) {
		Silian_router.replace('/login?next=/settings/notifications')
		return
	}
	Silian_getEmailSubscriptions(Silian_token.value).then((Silian_res) => {
		Silian_emails.value = Silian_res
	})
	Silian_getWebhooks(Silian_token.value).then((Silian_res) => {
		Silian_webhooks.value = Silian_res
	})
})
</script>
<template>
	<div class="flex-row-center">
		<RouterLink to="/settings" class="pi pi-arrow-left" />
		<h1>{{ Silian_tr('title.notification') }}</h1>
	</div>
	<div class="section">
		<div class="flex-row-center section-title">
			<h2>{{ Silian_tr('title.emails') }}</h2>
		</div>
		<Silian_Card v-if="Silian_emails" class="email-box">
			<template #content>
				<Silian_DataTable :value="Silian_emails" scrollable scrollHeight="min(30rem, 70vh)">
					<Silian_Column :header="Silian_tr('title.email.recver')" field="addr">
						<template #footer>
							<Silian_InputText
								type="email"
								autocomplete="email"
								placeholder="youremail@example.com"
								v-model="Silian_newEmailItem.addr"
								:invalid="Silian_newEmailItem.addr !== '' && Silian_newEmailItemInvalid !== null"
								@input="Silian_newEmailItemInvalid = Silian_checkEmail(Silian_newEmailItem.addr)"
								style="width: 16rem; height: 2.6rem"
							/>
						</template>
					</Silian_Column>
					<Silian_Column
						:header="Silian_tr('title.webhook.scopes')"
						:field="({ scopes }) => Silian_scopeFlagsToArray(scopes).join(', ')"
						style="flex-shrink: 0; width: 10rem"
					>
						<template #footer>
							<Silian_MultiSelect
								class="width-full"
								style="max-width: 12rem"
								:options="Silian_ALL_SUBSCRIBE_SCOPES"
								v-model="Silian_newEmailItem.scopes"
								placeholder="Select Scopes"
								:invalid="Silian_newEmailItem.addr !== '' && Silian_newEmailItem.scopes.length === 0"
							/>
						</template>
					</Silian_Column>
					<Silian_Column :header="Silian_tr('title.operation')" rowEditor style="width: 8rem">
						<template #body="{ index: Silian_index, editorInitCallback: Silian_editorInitCallback }">
							<div class="flex-row-center">
								<Silian_Button
									class="op-button"
									size="small"
									aria-label="Edit"
									icon="pi pi-pencil"
									severity="secondary"
									text
									rounded
									style="margin-left: 0"
									:disabled="true"
									@click="Silian_editorInitCallback"
								/>
								<Silian_Button
									class="op-button"
									size="small"
									aria-label="Remove"
									icon="pi pi-trash"
									severity="danger"
									text
									rounded
									@click="Silian_removeEmail(Silian_index)"
								/>
							</div>
						</template>
						<template #footer>
							<Silian_Button
								class="op-button"
								size="small"
								aria-label="Add"
								icon="pi pi-plus"
								outlined
								style="float: right; margin-right: 0.6rem"
								:loading="Silian_newEmailItemSaving"
								@click="Silian_addEmail(Silian_newEmailItem)"
							/>
						</template>
					</Silian_Column>
				</Silian_DataTable>
			</template>
		</Silian_Card>
		<Silian_Skeleton v-else class="email-box" />
	</div>
	<div class="section">
		<div class="flex-row-center section-title">
			<h2>{{ Silian_tr('title.webhooks') }}</h2>
			<Silian_Button
				class="title-button"
				label="Create New"
				icon="pi pi-plus"
				outlined
				@click="Silian_openCreateWebhookDialog"
			/>
		</div>
		<div v-if="Silian_webhooks" class="webhook-box">
			<Silian_Card v-for="(Silian_item, Silian_i) in Silian_webhooks" :key="Silian_item.id" class="margin-1">
				<template #title>
					<div class="flex-row-center flex-justify-end">
						<h4 class="secondary-title">{{ Silian_item.name }}</h4>
						<Silian_Button
							class="enable-button"
							:label="Silian_tr(Silian_item.enabled ? 'button.disable' : 'button.enable')"
							:severity="Silian_item.enabled ? 'danger' : 'info'"
							:outlined="Silian_item.enabled"
						/>
						<Silian_Button
							class="op-button"
							size="small"
							aria-label="Edit"
							icon="pi pi-wrench"
							severity="secondary"
							text
							rounded
							@click="Silian_openWebhookEditDialog(Silian_item)"
						/>
						<Silian_Button
							class="op-button"
							size="small"
							aria-label="Remove"
							icon="pi pi-trash"
							severity="danger"
							text
							rounded
							@click="Silian_openRemoveWebhookDialog(Silian_i)"
						/>
					</div>
				</template>
				<template #content>
					<div class="flex-row-center text-overflow-ellipsis">
						<label class="webhook-edit-label">{{ Silian_tr('title.webhook.endpoint') }}:</label>
						<span class="flex-auto text-nowrap text-overflow-ellipsis">{{ Silian_item.endpoint }}</span>
					</div>
					<div class="flex-row-center text-overflow-ellipsis">
						<label class="webhook-edit-label">{{ Silian_tr('title.webhook.auth-header') }}:</label>
						<code
							v-if="Silian_item.authHash"
							class="flex-auto text-nowrap text-overflow-ellipsis font-monospace-09 select-all"
						>
							{{ Silian_item.authHash }}
						</code>
						<i v-else class="flex-auto">No authorization</i>
					</div>
					<div class="flex-row-center text-overflow-ellipsis">
						<label class="webhook-edit-label">{{ Silian_tr('title.webhook.scopes') }}:</label>
						<span class="flex-auto text-nowrap text-overflow-ellipsis">{{
							Silian_scopeFlagsToArray(Silian_item.scopes).join(', ')
						}}</span>
					</div>
				</template>
			</Silian_Card>
		</div>
		<Silian_Skeleton v-else class="webhook-box" />
		<Silian_Dialog
			:visible="Silian_webhookEditingItem !== null"
			@update:visible="Silian_webhookEditingItem = null"
			modal
			style="width: 40rem"
		>
			<template #header>
				<div>
					<h3 class="font-bold margin-none">
						{{ Silian_tr(Silian_webhookEditingItem?._ ? 'title.edit' : 'title.create-new') }}
						{{ Silian_tr('title.webhooks') }}
					</h3>
				</div>
			</template>
			<template v-if="Silian_webhookEditingItem">
				<div v-if="Silian_webhookEditingItem._" class="p-text-secondary margin-1">
					{{ Silian_tr('title.webhook.configure') }} "{{ Silian_webhookEditingItem._.name }}"
				</div>
				<div class="input-box" style="margin-top: 0.3rem">
					<div class="flex-row-center">
						<label class="webhook-edit-label">{{ Silian_tr('title.webhook.name') }}</label>
						<Silian_InputText
							class="flex-auto"
							autocomplete="off"
							placeholder="Webhook Name"
							v-model="Silian_webhookEditingItem.name"
							:invalid="Silian_webhookEditNameInvalid !== null"
							@input="Silian_webhookEditNameInvalid = Silian_checkName(Silian_webhookEditingItem.name)"
						/>
					</div>
					<p v-if="Silian_webhookEditNameInvalid" class="p-error">
						{{ Silian_webhookEditNameInvalid }}
					</p>
				</div>
				<div class="input-box">
					<div class="flex-row-center">
						<label class="webhook-edit-label">{{ Silian_tr('title.webhook.endpoint') }}</label>
						<Silian_InputText
							class="flex-auto"
							autocomplete="off"
							placeholder="https://example.com/path/to/endpoint"
							type="url"
							v-model="Silian_webhookEditingItem.endpoint"
							:invalid="Silian_webhookEditEndpointInvalid !== null"
							@input="Silian_webhookEditEndpointInvalid = Silian_checkEndPoint(Silian_webhookEditingItem.endpoint)"
						/>
					</div>
					<p v-if="Silian_webhookEditEndpointInvalid" class="p-error">
						{{ Silian_webhookEditEndpointInvalid }}
					</p>
				</div>
				<div class="input-box">
					<div class="flex-row-center">
						<label class="webhook-edit-label">{{ Silian_tr('title.webhook.auth-header') }}</label>
						<Silian_InputText
							class="flex-auto"
							autocomplete="off"
							placeholder="Authorization"
							v-model="Silian_webhookEditingItem.auth"
							:invalid="Silian_webhookEditAuthInvalid !== null"
							@input="Silian_webhookEditAuthInvalid = Silian_checkAuth(Silian_webhookEditingItem.auth)"
						/>
					</div>
					<p v-if="Silian_webhookEditAuthInvalid" class="p-error">
						{{ Silian_webhookEditAuthInvalid }}
					</p>
				</div>
				<div class="flex-row-center margin-1">
					<label class="webhook-edit-label">{{ Silian_tr('title.webhook.scopes') }}</label>
					<Silian_MultiSelect
						class="flex-auto"
						placeholder="Select Scopes"
						:options="Silian_ALL_SUBSCRIBE_SCOPES"
						v-model="Silian_webhookEditingItem.scopes"
					/>
				</div>
			</template>
			<template #footer>
				<Silian_Button
					label="Cancel"
					text
					severity="danger"
					@click="Silian_webhookEditingItem = null"
					autofocus
				/>
				<Silian_Button
					label="Save"
					icon="pi pi-download"
					outlined
					:severity="Silian_webhookEdited ? 'primary' : 'secondary'"
					:disabled="!Silian_webhookEdited"
					:loading="Silian_webhookEditSaving"
					@click="Silian_webhookEditSave()"
				/>
			</template>
		</Silian_Dialog>
	</div>
</template>
<style scoped>
h1,
h2 {
	margin: 0 1rem;
}

.section {
	margin-top: 1.2rem;
}

.section-title {
	margin-bottom: 1rem;
}

.title-button {
	height: 2.2rem;
	padding: 0 0.7rem;
}

.secondary-title {
	flex-grow: 1;
	margin: 0;
	font-size: 1.5rem;
}

.enable-button {
	display: flex;
	flex-direction: row;
	align-items: center;
	justify-content: center;
	height: 2.2rem;
	width: 5.6rem;
}

.op-button {
	width: 2.2rem;
	height: 2.2rem;
	margin-left: 0.8rem;
}

.webhook-box {
	padding: 1rem 0;
	border-top: 1px var(--surface-border) solid;
	border-bottom: 1px var(--surface-border) solid;
}

.email-box,
.webhook-box {
	max-width: 52rem;
	min-height: 4rem;
}

.input-box {
	margin-bottom: 1rem;
}

.input-box > .p-error {
	margin: 0 0 1rem 7rem;
	font-size: 0.8rem;
}

.webhook-edit-label {
	display: block;
	width: 7rem;
	flex-shrink: 0;
	font-weight: bold;
	white-space: nowrap;
}

@media (max-width: 60rem) {
	.email-box,
	.webhook-box {
		max-width: unset;
	}
}
</style>
