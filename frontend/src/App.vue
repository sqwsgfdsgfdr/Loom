<script setup lang="ts">
import { onMounted, ref } from 'vue'
import CreateWorkspaceModal from './components/CreateWorkspaceModal.vue'
import ForceDeleteModal from './components/ForceDeleteModal.vue'
import ImportProjectModal from './components/ImportProjectModal.vue'
import Sidebar from './components/Sidebar.vue'
import { useWorkspaceStore } from './stores/workspace'
import type { Project, Workspace } from './types/api'

const store = useWorkspaceStore()

const importModalOpen = ref(false)
const createTargetProject = ref<Project | null>(null)
const forceDeleteTarget = ref<Workspace | null>(null)
const forceDeleteError = ref<string | null>(null)
const copiedPath = ref(false)

onMounted(() => {
  void store.initialize()
})

function handleRequestForceDelete(workspace: Workspace): void {
  forceDeleteError.value = null
  forceDeleteTarget.value = workspace
}

async function handleConfirmForceDelete(workspace: Workspace): Promise<void> {
  forceDeleteError.value = null
  try {
    await store.removeWorkspace(workspace.id, true)
    forceDeleteTarget.value = null
  } catch (err) {
    forceDeleteError.value = err instanceof Error ? err.message : '强制删除失败'
  }
}

async function copyWorktreePath(path: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(path)
    copiedPath.value = true
    window.setTimeout(() => {
      copiedPath.value = false
    }, 1500)
  } catch {
    // 忽略无剪贴板权限的环境
  }
}
</script>

<template>
  <div class="h-screen flex flex-col bg-zinc-950 text-zinc-100 overflow-hidden">
    <!-- 顶部全局状态栏 -->
    <header class="h-11 shrink-0 border-b border-zinc-800/90 bg-zinc-950 px-4 flex items-center justify-between">
      <div class="flex items-center gap-3 min-w-0">
        <div class="flex items-center gap-2">
          <span class="flex h-6 w-6 items-center justify-center rounded-md bg-indigo-500/20 border border-indigo-500/40 text-xs font-bold text-indigo-300">
            L
          </span>
          <span class="text-sm font-semibold tracking-tight">Loom ADE</span>
        </div>

        <template v-if="store.activeProject && store.activeWorkspace">
          <span class="text-zinc-700">/</span>
          <span class="text-xs text-zinc-400 truncate">{{ store.activeProject.name }}</span>
          <span class="text-zinc-700">/</span>
          <span class="text-xs font-medium text-zinc-100 truncate">
            {{ store.activeWorkspace.name }}
          </span>
          <span class="rounded bg-indigo-500/15 border border-indigo-500/30 px-1.5 py-0.5 text-[11px] font-mono text-indigo-300">
            {{ store.activeWorkspace.branch }}
          </span>
        </template>
      </div>

      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-[11px] font-medium border transition cursor-pointer"
        :class="
          store.health
            ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/30 hover:bg-emerald-500/20'
            : 'bg-rose-500/10 text-rose-400 border-rose-500/30 hover:bg-rose-500/20'
        "
        :title="store.health ? `${store.health.goVersion} (${store.health.os}/${store.health.arch})` : store.healthError ?? ''"
        @click="store.refreshHealth()"
      >
        <span
          class="h-1.5 w-1.5 rounded-full"
          :class="store.health ? 'bg-emerald-400' : 'bg-rose-400'"
        />
        {{
          store.healthLoading
            ? '检测中...'
            : store.health
              ? `已连接 ${store.health.version}`
              : '后端未连接'
        }}
      </button>
    </header>

    <!-- 三栏 ADE 主体 -->
    <div class="flex-1 flex min-h-0">
      <!-- 左栏：项目与 Worktree 任务树 -->
      <Sidebar
        @open-import="importModalOpen = true"
        @open-create-workspace="(proj) => (createTargetProject = proj)"
        @request-force-delete="handleRequestForceDelete"
      />

      <!-- 中栏：工作区信息 + Phase 2 终端占位区 -->
      <main class="flex-1 min-w-0 flex flex-col bg-zinc-950">
        <template v-if="store.activeWorkspace && store.activeProject">
          <!-- 当前任务元信息条 -->
          <div class="border-b border-zinc-800/80 bg-zinc-900/30 px-5 py-3 flex flex-wrap items-center justify-between gap-3">
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <h1 class="text-sm font-semibold text-zinc-100">
                  {{ store.activeWorkspace.name }}
                </h1>
                <span class="rounded bg-emerald-500/15 px-1.5 py-0.5 text-[10px] font-medium text-emerald-400">
                  {{ store.activeWorkspace.status }}
                </span>
              </div>
              <p v-if="store.activeWorkspace.goal" class="mt-1 text-xs text-zinc-400">
                目标：{{ store.activeWorkspace.goal }}
              </p>
            </div>

            <button
              type="button"
              class="rounded-md border border-zinc-800 bg-zinc-900 px-2.5 py-1 text-[11px] font-mono text-zinc-400 hover:border-zinc-700 hover:text-zinc-200 transition cursor-pointer max-w-md truncate"
              :title="store.activeWorkspace.worktreePath"
              @click="copyWorktreePath(store.activeWorkspace.worktreePath)"
            >
              {{ copiedPath ? '✓ 已复制 Worktree 路径' : store.activeWorkspace.worktreePath }}
            </button>
          </div>

          <!-- 中间核心终端区占位（将在 Phase 2 T2.3 替换为真实 xterm.js 多标签终端） -->
          <div class="flex-1 flex items-center justify-center p-8">
            <div class="max-w-md text-center rounded-xl border border-dashed border-zinc-800 bg-zinc-900/30 p-7">
              <div class="mx-auto mb-3 flex h-10 w-10 items-center justify-center rounded-lg bg-zinc-800 font-mono text-sm text-indigo-300">
                &gt;_
              </div>
              <h2 class="text-sm font-semibold text-zinc-200">
                独立 Worktree 工作区已就绪
              </h2>
              <p class="mt-2 text-xs leading-relaxed text-zinc-400">
                磁盘目录与分支 <code class="text-indigo-400">{{ store.activeWorkspace.branch }}</code> 已隔离创建完成。
                下一阶段（<strong>Phase 2</strong>）将在此处接入 Go PTY 伪终端引擎与 <code class="text-zinc-300">xterm.js</code>，支持同时运行多个 CLI Agent！
              </p>
            </div>
          </div>
        </template>

        <!-- 空态引导页 -->
        <div v-else class="flex-1 flex items-center justify-center p-8">
          <div class="max-w-md text-center">
            <h1 class="text-lg font-semibold text-zinc-100">欢迎使用 Loom ADE</h1>
            <p class="mt-2 text-xs leading-relaxed text-zinc-400">
              导入一个本地 Git 仓库，为每个开发任务分配独立的 <code class="text-zinc-300">git worktree</code>，让多个 AI Agent 并行协作而不冲突。
            </p>
            <button
              type="button"
              class="mt-5 rounded-lg bg-indigo-500 px-4 py-2 text-xs font-medium text-white hover:bg-indigo-400 transition cursor-pointer"
              @click="importModalOpen = true"
            >
              + 导入本地 Git 仓库
            </button>
          </div>
        </div>
      </main>

      <!-- 右栏：Phase 3 变更审查 & Phase 4 Handoff 占位区 -->
      <aside class="hidden lg:flex w-80 shrink-0 border-l border-zinc-800/90 bg-zinc-900/30 flex-col">
        <div class="px-3.5 py-3 border-b border-zinc-800/80 flex items-center justify-between">
          <span class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
            变更审查 &amp; Handoff
          </span>
          <span class="rounded bg-zinc-800 px-1.5 py-0.5 text-[10px] text-zinc-500">
            Phase 3-4
          </span>
        </div>
        <div class="flex-1 flex items-center justify-center p-6 text-center">
          <div class="space-y-2">
            <p class="text-xs font-medium text-zinc-400">Diff 审查与跨 AI 交接面板</p>
            <p class="text-[11px] leading-relaxed text-zinc-500">
              完成 Phase 2 终端引擎后，这里将实时展示当前 Worktree 的变更文件树、红绿 Diff 对比、一键 Commit/Merge 以及跨 AI 一键 Handoff 按钮。
            </p>
          </div>
        </div>
      </aside>
    </div>

    <!-- 弹窗层 -->
    <ImportProjectModal :open="importModalOpen" @close="importModalOpen = false" />
    <CreateWorkspaceModal
      :project="createTargetProject"
      @close="createTargetProject = null"
    />
    <ForceDeleteModal
      :workspace="forceDeleteTarget"
      :error-message="forceDeleteError"
      @cancel="forceDeleteTarget = null"
      @confirm="handleConfirmForceDelete"
    />
  </div>
</template>
