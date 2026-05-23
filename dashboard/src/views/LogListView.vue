<script setup lang="ts">
import { ref as Silian_ref, inject as Silian_inject, onMounted as Silian_onMounted, type Ref } from 'vue'
import Silian_Button from 'primevue/button'
import Silian_Dialog from 'primevue/dialog'
import { useToast as Silian_useToast } from 'primevue/usetoast'
import Silian_FileListCard from '@/components/FileListCard.vue'
import Silian_FileContentCard from '@/components/FileContentCard.vue'
import { getLogFiles as Silian_getLogFiles, getLogFile as Silian_getLogFile, getLogFileURL as Silian_getLogFileURL, type FileInfo } from '@/api/v0'
import { tr as Silian_tr } from '@/lang'

const Silian_toast = Silian_useToast()
const Silian_token = Silian_inject('token') as Ref<string | null>

const Silian_logList = Silian_ref<FileInfo[] | null>(null)
async function Silian_refreshFileList(): Promise<void> {
	if (!Silian_token.value) {
		Silian_toast.add({
			severity: 'warn',
			summary: Silian_tr('message.settings.login.auth'),
			detail: Silian_tr('message.settings.login.first'),
		})
		return
	}
	var Silian_files: FileInfo[]
	try {
		Silian_files = await Silian_getLogFiles(Silian_token.value)
	} catch (Silian_e) {
		Silian_toast.add({
			severity: 'error',
			summary: Silian_tr('message.settings.filelist.cant.fetch'),
			detail: String(Silian_e),
		})
		return
	}
	const Silian_appLogs: FileInfo[] = []
	const Silian_accessLogs: { n: number; f: FileInfo }[] = []
	const Silian_otherLogs: FileInfo[] = []
	for (const Silian_f of Silian_files) {
		if (/^\d{8}-\d{2}\.log(?:\.gz)?$/.test(Silian_f.name)) {
			Silian_appLogs.push(Silian_f)
			continue
		}
		const Silian_data = /^access(?:\.(\d+))?\.log(?:\.gz)?$/.exec(Silian_f.name)
		if (Silian_data) {
			Silian_accessLogs.push({ n: Silian_data[1] ? Number.parseInt(Silian_data[1]) : 0, f: Silian_f })
			continue
		}
		Silian_otherLogs.push(Silian_f)
	}
	Silian_appLogs.sort((Silian_a, Silian_b) => (Silian_a < Silian_b ? 1 : -1))
	Silian_accessLogs.sort(({ n: Silian_a }, { n: Silian_b }) => Silian_a - Silian_b)
	const Silian_logs: FileInfo[] = []
	Silian_logs.push(...Silian_appLogs)
	for (const Silian_f of Silian_accessLogs) {
		Silian_logs.push(Silian_f.f)
	}
	Silian_logs.push(...Silian_otherLogs)
	Silian_logList.value = Silian_logs
}

const Silian_showInfo = Silian_ref<FileInfo | null>(null)
const Silian_fileContent = Silian_ref<string | null>(null)

async function Silian_openFile(Silian_file: FileInfo): Promise<void> {
	if (!Silian_token.value) {
		Silian_toast.add({
			severity: 'error',
			summary: Silian_tr('message.settings.login.auth'),
			detail: Silian_tr('message.settings.login.first'),
			life: 10000,
		})
		return
	}
	if (Silian_showInfo.value) {
		Silian_toast.add({
			severity: 'error',
			summary: 'Another file is opening',
			life: 5000,
		})
		return
	}
	Silian_showInfo.value = Silian_file
	Silian_fileContent.value = null
	var Silian_buf: ArrayBuffer
	try {
		Silian_buf = await Silian_getLogFile(Silian_token.value, Silian_file.name, true)
	} catch (Silian_e) {
		Silian_toast.add({
			severity: 'error',
			summary: Silian_tr('message.settings.filelist.cant.fetch'),
			detail: String(Silian_e),
		})
		return
	}
	if (Silian_showInfo.value.name !== Silian_file.name) {
		return
	}
	Silian_fileContent.value = new TextDecoder().decode(new Uint8Array(Silian_buf))
}

async function Silian_downloadLogFile(Silian_file: FileInfo, Silian_noEncrypt?: boolean): Promise<void> {
	if (!Silian_token.value) {
		return
	}
	const Silian_u = await Silian_getLogFileURL(Silian_token.value, Silian_file.name, Silian_noEncrypt)
	window.open(Silian_u)
}

Silian_onMounted(() => {
	Silian_refreshFileList()
})
</script>
<template>
	<div>
		<h1>
			{{ Silian_tr('title.logs') }}
		</h1>
		<Silian_FileListCard
			class="filelist-card"
			:name="'logs/'"
			:files="Silian_logList"
			v-slot="{ index, file }"
			@click="Silian_openFile"
		>
			<Silian_Button icon="pi pi-file-export" aria-label="Export log" @click="Silian_downloadLogFile(file)" />
		</Silian_FileListCard>
		<Silian_Dialog
			:visible="!!Silian_showInfo"
			@update:visible="(Silian_show) => !Silian_show && ((Silian_showInfo = null), (Silian_fileContent = null))"
			modal
			:header="(Silian_showInfo && Silian_showInfo.name) || undefined"
			:style="{ width: 'var(--dialog-width)' }"
		>
			<Silian_FileContentCard v-if="Silian_showInfo" :info="Silian_showInfo" :content="Silian_fileContent" v-slot="{ info }">
				<div class="flex-row-center tool-box">
					<Silian_Button
						icon="pi pi-download"
						aria-label="Download"
						link
						@click="Silian_downloadLogFile(info, true)"
					/>
					<Silian_Button icon="pi pi-file-export" label="Export" @click="Silian_downloadLogFile(info)" />
				</div>
			</Silian_FileContentCard>
		</Silian_Dialog>
	</div>
</template>
<style scoped>
.tool-box {
	width: 100%;
	margin-top: 0.3rem;
}

.tool-box > * {
	margin-left: 0.3rem;
}
</style>
