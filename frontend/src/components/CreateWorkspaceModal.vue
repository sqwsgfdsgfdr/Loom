<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useWorkspaceStore } from '../stores/workspace'
import type { Project } from '../types/api'

const props = defineProps<{
  project: Project | null
}>()

const emit = defineEmits<{
  close: []
}>()

const store = useWorkspaceStore()
const name = ref('')
const baseBranch = ref('')
const goal = ref('')
const submitting = ref(false)
const errorText = ref<string | null>(null)

watch(
  () => props.project,
  (proj) => {
    if (proj) {
      name.value = ''
      baseBranch.value = proj.defaultBranch
      goal.value = ''
      errorText.value = null
    }
  },
)

const previewBranch = computed(() => {
  const clean = name.value.trim()
  return clean ? `loom/${clean}` : 'loom/<任务名>'
})

async function handleSubmit(): Promise<void> {
  if (!props.project) {
    return
  }
  const cleanName = name.value.trim()
  if (!cleanName) {
    errorText.value = '请输入任务名称（例如 feat-auth）'
    return
  }

  submitting.value = true
  errorText.value = null
  try {
    await store.createWorkspace(props.project.id, {
      name: cleanName,
      baseBranch: baseBranch.value.trim() || undefined,
      goal: goal.value.trim(),
    })
    emit('close')
  } catch (err) {
    errorText.value = err instanceof Error ? err.message : '创建任务失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div
    v-if="project"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-xs p-4"
    @click.self="emit('close')"
  >
    <div class="w-full max-w-md rounded-xl border border-zinc-800 bg-zinc-900 p-5 shadow-2xl">
      <div class="flex items-center justify-between mb-4">
        <div>
          <h2 class="text-base font-semibold text-zinc-100">新建并行任务（Worktree）</h2>
          <p class="text-xs text-zinc-400 mt-0.5">所属项目：{{ project.name }}</p>
        </div>
        <button
          type="button"
          class="text-zinc-400 hover:text-zinc-200 text-sm cursor-pointer"
          @click="emit('close')"
        >
          ✕
        </button>
      </div>

      <form class="space-y-3.5" @submit.prevent="handleSubmit">
        <div>
          <label class="block text-xs font-medium text-zinc-400 mb-1">任务名称</label>
          <input
            v-model="name"
            type="text"
            placeholder="例如：feat-pty 或 fix-login"
            class="w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-sm font-mono text-zinc-100 placeholder-zinc-600 focus:border-indigo-500 focus:outline-none"
            autofocus
          />
          <p class="mt-1 text-xs text-zinc-500">
            将自动创建分支 <code class="text-indigo-400">{{ previewBranch }}</code>
          </p>
        </div>

        <div>
          <label class="block text-xs font-medium text-zinc-400 mb-1">基于分支（Base Branch）</label>
          <input
            v-model="baseBranch"
            type="text"
            :placeholder="project.defaultBranch"
            class="w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-sm font-mono text-zinc-100 placeholder-zinc-600 focus:border-indigo-500 focus:outline-none"
          />
        </div>

        <div>
          <label class="block text-xs font-medium text-zinc-400 mb-1">任务目标（可选，用于 Handoff 交接）</label>
          <textarea
            v-model="goal"
            rows="2"
            placeholder="简要描述这个任务要完成的功能或修复的 Bug..."
            class="w-full rounded-lg border border-zinc-700 bg-zinc-950 px-3 py-2 text-sm text-zinc-100 placeholder-zinc-600 focus:border-indigo-500 focus:outline-none resize-none"
          />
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
            {{ submitting ? '正在创建 Worktree...' : '创建任务' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
