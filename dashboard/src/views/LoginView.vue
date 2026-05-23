<script setup lang="ts">
import { inject as Silian_inject, type Ref } from 'vue'
import { useRouter as Silian_useRouter } from 'vue-router'
import Silian_LoginComp from '@/components/LoginComp.vue'
import { tr as Silian_tr } from '@/lang'

const Silian_props = defineProps<{
	next?: string
}>()

const Silian_router = Silian_useRouter()
const Silian_token = Silian_inject('token') as Ref<string | null>

function Silian_logged(Silian_tk: string): void {
	Silian_token.value = Silian_tk
	if (!Silian_props.next) {
		Silian_router.replace('/')
		return
	}
	if (Silian_props.next.startsWith('https://') || Silian_props.next.startsWith('https://')) {
		window.location.replace(Silian_props.next)
		return
	}
	Silian_router.replace(Silian_props.next)
}
</script>
<template>
	<div class="login-box">
		<h1>{{ Silian_tr('title.login') }}</h1>
		<Silian_LoginComp @logged="Silian_logged" />
	</div>
</template>
<style scoped>
.login-box {
	display: flex;
	flex-direction: column;
	align-items: center;
}
</style>
