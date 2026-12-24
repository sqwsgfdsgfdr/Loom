<script setup lang="ts">
import { ref } from 'vue'
import type { Workspace } from '../types/api'

const props = defineProps<{
  workspace: Workspace | null
  errorMessage: string | null
}>()

const emit = defineEmits<{
  cancel: []
  confirm: [workspace: Workspace]
}>()

const confirming = ref(false)

function handleConfirm(): void {
  if (!props.workspace) {
    return
  }
  confirming.value = true
  emit('confirm', props.workspace)
  confirming.value = false
}
</script>

<template>
  <div
    v-if="workspace"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 backdrop-blur-xs p-4"
    @click.self="emit('cancel')"
  >
    <div class="w-full max-w-md rounded-xl border border-rose-500/40 bg-zinc-900 p-5 shadow-2xl">
      <div class="flex items-start gap-3">
        <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-rose-500/15 text-rose-400 text-base">
          !
        </div>
        <div class="min-w-0 flex-1">
          <h2 class="text-base font-semibold text-zinc-100">工作区存在未提交改动</h2>
          <p class="mt-1.5 text-xs leading-relaxed text-zinc-300">
            任务 <code class="rounded bg-zinc-800 px-1.5 py-0.5 text-rose-300">{{ workspace.name }}</code>
            的目录中检测到未提交或未跟踪的文件。强制删除将<strong>永久丢弃</strong>该 Worktree 里的本地修改并移除分支
            <code class="text-zinc-200">{{ workspace.branch }}</code>。
          </p>
          <p v-if="errorMessage" class="mt-2 text-xs text-rose-400">
            {{ errorMessage }}
          </p>
        </div>
      </div>

      <div class="mt-5 flex justify-end gap-2">
        <button
          type="button"
          class="rounded-lg border border-zinc-700 px-3.5 py-1.5 text-xs font-medium text-zinc-300 hover:bg-zinc-800 cursor-pointer"
          @click="emit('cancel')"
        >
          取消保留
        </button>
        <button
          type="button"
          :disabled="confirming"
          class="rounded-lg bg-rose-600 px-4 py-1.5 text-xs font-medium text-white hover:bg-rose-500 disabled:opacity-50 cursor-pointer"
          @click="handleConfirm"
        >
          确认强制删除
        </button>
      </div>
    </div>
  </div>
</template>
