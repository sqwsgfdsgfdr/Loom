<script setup lang="ts">
import { ref } from 'vue'
import { ApiClientError } from '../api/client'
import { useWorkspaceStore } from '../stores/workspace'
import type { Project, Workspace } from '../types/api'

const emit = defineEmits<{
  openImport: []
  openCreateWorkspace: [project: Project]
  requestForceDelete: [workspace: Workspace]
}>()

const store = useWorkspaceStore()
const busyId = ref<string | null>(null)
const actionError = ref<string | null>(null)

async function handleRemoveProject(project: Project): Promise<void> {
  const confirmed = window.confirm(
    `确定从 Loom 移除项目「${project.name}」吗？\n（仅清除 Loom 记录，不会删除磁盘上的原始代码仓库）`,
  )
  if (!confirmed) {
    return
  }

  busyId.value = project.id
  actionError.value = null
  try {
    await store.removeProject(project.id)
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : '移除项目失败'
  } finally {
    busyId.value = null
  }
}

async function handleDeleteWorkspace(workspace: Workspace): Promise<void> {
  busyId.value = workspace.id
  actionError.value = null
  try {
    // 默认使用安全模式 force=false；若存在未提交改动，后端返回 409 WORKTREE_DIRTY
    await store.removeWorkspace(workspace.id, false)
  } catch (err) {
    if (err instanceof ApiClientError && err.code === 'WORKTREE_DIRTY') {
      emit('requestForceDelete', workspace)
      return
    }
    actionError.value = err instanceof Error ? err.message : '删除任务失败'
  } finally {
    busyId.value = null
  }
}
</script>

<template>
  <aside class="w-72 shrink-0 border-r border-zinc-800/90 bg-zinc-900/50 flex flex-col min-h-0">
    <!-- 顶部标题与导入按钮 -->
    <div class="flex items-center justify-between px-3.5 py-3 border-b border-zinc-800/80">
      <span class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
        项目与任务
      </span>
      <button
        type="button"
        class="rounded-md bg-indigo-500/15 border border-indigo-500/30 px-2.5 py-1 text-xs font-medium text-indigo-300 hover:bg-indigo-500/25 transition cursor-pointer"
        @click="emit('openImport')"
      >
        + 导入仓库
      </button>
    </div>

    <!-- 全局操作错误提示 -->
    <div
      v-if="actionError || store.errorMessage"
      class="mx-3 mt-2.5 rounded-lg border border-rose-500/30 bg-rose-500/10 px-2.5 py-2 text-xs text-rose-300 flex items-start justify-between gap-2"
    >
      <span class="break-all">{{ actionError ?? store.errorMessage }}</span>
      <button
        type="button"
        class="shrink-0 text-rose-400 hover:text-rose-200 cursor-pointer"
        @click="actionError = null"
      >
        ✕
      </button>
    </div>

    <!-- 项目树主体 -->
    <div class="flex-1 overflow-y-auto px-2 py-2.5 space-y-2">
      <div v-if="store.loading" class="px-2 py-6 text-center text-xs text-zinc-500">
        正在加载项目列表...
      </div>

      <div
        v-else-if="store.projects.length === 0"
        class="rounded-lg border border-dashed border-zinc-800 px-3 py-6 text-center"
      >
        <p class="text-xs text-zinc-400">尚未导入本地 Git 仓库</p>
        <button
          type="button"
          class="mt-3 rounded-md bg-zinc-800 px-3 py-1.5 text-xs font-medium text-zinc-200 hover:bg-zinc-700 cursor-pointer"
          @click="emit('openImport')"
        >
          导入第一个项目
        </button>
      </div>

      <section
        v-for="project in store.projects"
        :key="project.id"
        class="rounded-lg"
      >
        <!-- 项目行 -->
        <div
          class="group flex items-center justify-between rounded-md px-2 py-1.5 hover:bg-zinc-800/70 transition"
        >
          <button
            type="button"
            class="flex min-w-0 flex-1 items-center gap-1.5 text-left cursor-pointer"
            @click="store.toggleProjectExpanded(project.id)"
          >
            <span class="text-[10px] text-zinc-500 w-3">
              {{ store.expandedProjectIds[project.id] ? '▼' : '▶' }}
            </span>
            <span class="truncate text-sm font-medium text-zinc-200" :title="project.repoPath">
              {{ project.name }}
            </span>
            <span class="shrink-0 rounded bg-zinc-800 px-1.5 py-0.5 text-[10px] font-mono text-zinc-400">
              {{ project.defaultBranch }}
            </span>
          </button>

          <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition">
            <button
              type="button"
              title="新建并行任务"
              class="rounded px-1.5 py-0.5 text-xs text-zinc-400 hover:bg-zinc-700 hover:text-zinc-100 cursor-pointer"
              @click="emit('openCreateWorkspace', project)"
            >
              +
            </button>
            <button
              type="button"
              title="从 Loom 移除项目"
              :disabled="busyId === project.id"
              class="rounded px-1.5 py-0.5 text-xs text-zinc-500 hover:bg-rose-500/20 hover:text-rose-300 cursor-pointer disabled:opacity-40"
              @click="handleRemoveProject(project)"
            >
              ✕
            </button>
          </div>
        </div>

        <!-- 项目下的 Worktree 任务列表 -->
        <div
          v-if="store.expandedProjectIds[project.id]"
          class="mt-1 ml-3 pl-2.5 border-l border-zinc-800 space-y-1"
        >
          <div
            v-for="ws in store.workspacesByProject[project.id] ?? []"
            :key="ws.id"
            class="group flex items-center justify-between rounded-md px-2 py-1.5 transition cursor-pointer"
            :class="
              store.activeWorkspaceId === ws.id
                ? 'bg-indigo-500/15 border border-indigo-500/30 text-zinc-100'
                : 'border border-transparent text-zinc-400 hover:bg-zinc-800/60 hover:text-zinc-200'
            "
            @click="store.selectWorkspace(ws.id)"
          >
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-1.5">
                <span
                  class="h-1.5 w-1.5 shrink-0 rounded-full"
                  :class="store.activeWorkspaceId === ws.id ? 'bg-indigo-400' : 'bg-zinc-600'"
                />
                <span class="truncate text-xs font-medium">{{ ws.name }}</span>
              </div>
              <p class="mt-0.5 pl-3 truncate text-[11px] font-mono text-zinc-500">
                {{ ws.branch }}
              </p>
            </div>

            <button
              type="button"
              title="删除任务与 Worktree"
              :disabled="busyId === ws.id"
              class="ml-1 shrink-0 rounded px-1.5 py-0.5 text-[11px] text-zinc-500 opacity-0 group-hover:opacity-100 hover:bg-rose-500/20 hover:text-rose-300 transition cursor-pointer disabled:opacity-40"
              @click.stop="handleDeleteWorkspace(ws)"
            >
              删
            </button>
          </div>

          <button
            type="button"
            class="w-full rounded-md px-2 py-1 text-left text-[11px] text-zinc-500 hover:bg-zinc-800/50 hover:text-indigo-300 transition cursor-pointer"
            @click="emit('openCreateWorkspace', project)"
          >
            + 新建 Worktree 任务
          </button>
        </div>
      </section>
    </div>
  </aside>
</template>
