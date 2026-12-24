<script setup lang="ts">
import { ref, watch } from 'vue'
import { useWorkspaceStore } from '../stores/workspace'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const store = useWorkspaceStore()
const repoPath = ref('')
const submitting = ref(false)
const errorText = ref<string | null>(null)

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      repoPath.value = ''
      errorText.value = null
    }
  },
)

async function handleSubmit(): Promise<void> {
  const trimmed = repoPath.value.trim()
  if (!trimmed) {
    errorText.value = '请输入本地 Git 仓库的绝对路径'
    return
  }

  submitting.value = true
  errorText.value = null
  try {
    await store.importProject(trimmed)
    emit('close')
  } catch (err) {
    errorText.value = err instanceof Error ? err.message : '导入项目失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-xs p-4"
    @click.self="emit('close')"
  >
    <div class="w-full max-w-md rounded-xl border border-zinc-800 bg-zinc-900 p-5 shadow-2xl">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-base font-semibold text-zinc-100">导入本地 Git 仓库</h2>
        <button
          type="button"
          class="text-zinc-400 hover:text-zinc-200 text-sm cursor-pointer"
          @click="emit('close')"
        >
          ✕
        </button>
      </div>

      <form class="space-y-4" @submit.prevent="handleSubmit">
        <div>
          <label class="block text-xs font-medium text-zinc-400 mb-1.5">
            仓库绝对路径
          </label>
          <input
            v-model="repoPath"
            type="text"
            placeholder="例如：D:\MyProject\Loom"
            class="w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-sm font-mono text-zinc-100 placeholder-zinc-600 focus:border-indigo-500 focus:outline-none"
            autofocus
          />
          <p class="mt-1.5 text-xs text-zinc-500">
            Loom 仅读取仓库信息并在 <code class="text-zinc-400">.loom-worktrees/</code> 中隔离任务，移除项目时绝不删除原仓库。
          </p>
        </div>

        <div
          v-if="errorText"
          class="rounded-lg border border-rose-500/30 bg-rose-500/10 px-3 py-2 text-xs text-rose-300"
        >
          {{ errorText }}
        </div>

        <div class="flex justify-end gap-2 pt-1">
          <button
            type="button"
            class="rounded-lg border border-zinc-700 px-3.5 py-1.5 text-xs font-medium text-zinc-300 hover:bg-zinc-800 cursor-pointer"
            @click="emit('close')"
          >
            取消
          </button>
          <button
            type="submit"
            :disabled="submitting"
            class="rounded-lg bg-indigo-500 px-4 py-1.5 text-xs font-medium text-white hover:bg-indigo-400 disabled:opacity-50 cursor-pointer"
          >
            {{ submitting ? '校验导入中...' : '确认导入' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
