import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import {
  createWorkspace as apiCreateWorkspace,
  deleteProject as apiDeleteProject,
  deleteWorkspace as apiDeleteWorkspace,
  fetchHealth,
  importProject as apiImportProject,
  listProjects,
  listWorkspaces,
} from '../api/client'
import type {
  CreateWorkspacePayload,
  HealthStatus,
  Project,
  Workspace,
} from '../types/api'

const ACTIVE_WORKSPACE_KEY = 'loom.activeWorkspaceId'

export const useWorkspaceStore = defineStore('workspace', () => {
  const health = ref<HealthStatus | null>(null)
  const healthLoading = ref(false)
  const healthError = ref<string | null>(null)

  const projects = ref<Project[]>([])
  const workspacesByProject = ref<Record<string, Workspace[]>>({})
  const expandedProjectIds = ref<Record<string, boolean>>({})
  const activeWorkspaceId = ref<string | null>(localStorage.getItem(ACTIVE_WORKSPACE_KEY))

  const loading = ref(false)
  const errorMessage = ref<string | null>(null)

  const allWorkspaces = computed<Workspace[]>(() =>
    Object.values(workspacesByProject.value).flat(),
  )

  const activeWorkspace = computed<Workspace | null>(() => {
    if (!activeWorkspaceId.value) {
      return null
    }
    return allWorkspaces.value.find((ws) => ws.id === activeWorkspaceId.value) ?? null
  })

  const activeProject = computed<Project | null>(() => {
    const ws = activeWorkspace.value
    if (!ws) {
      return null
    }
    return projects.value.find((p) => p.id === ws.projectId) ?? null
  })

  function selectWorkspace(workspaceId: string | null): void {
    activeWorkspaceId.value = workspaceId
    if (workspaceId) {
      localStorage.setItem(ACTIVE_WORKSPACE_KEY, workspaceId)
    } else {
      localStorage.removeItem(ACTIVE_WORKSPACE_KEY)
    }
  }

  function toggleProjectExpanded(projectId: string): void {
    expandedProjectIds.value[projectId] = !expandedProjectIds.value[projectId]
  }

  async function refreshHealth(): Promise<void> {
    healthLoading.value = true
    healthError.value = null
    try {
      health.value = await fetchHealth()
    } catch (err) {
      health.value = null
      healthError.value = err instanceof Error ? err.message : '无法连接后端服务'
    } finally {
      healthLoading.value = false
    }
  }

  async function initialize(): Promise<void> {
    loading.value = true
    errorMessage.value = null
    try {
      await refreshHealth()
      const loadedProjects = await listProjects()
      projects.value = loadedProjects

      // 并行拉取所有项目的 Worktree 任务列表
      const entries = await Promise.all(
        loadedProjects.map(async (proj) => {
          const workspaces = await listWorkspaces(proj.id)
          return [proj.id, workspaces] as const
        }),
      )

      const nextMap: Record<string, Workspace[]> = {}
      const nextExpanded: Record<string, boolean> = {}
      for (const [projId, workspaces] of entries) {
        nextMap[projId] = workspaces
        nextExpanded[projId] = expandedProjectIds.value[projId] ?? true
      }
      workspacesByProject.value = nextMap
      expandedProjectIds.value = nextExpanded

      // 校验 localStorage 中缓存的选中任务是否仍有效；若已不存在则回退到第一个可用任务
      if (activeWorkspaceId.value) {
        const stillExists = Object.values(nextMap)
          .flat()
          .some((ws) => ws.id === activeWorkspaceId.value)
        if (!stillExists) {
          const first = Object.values(nextMap).flat()[0] ?? null
          selectWorkspace(first ? first.id : null)
        }
      } else {
        const first = Object.values(nextMap).flat()[0] ?? null
        if (first) {
          selectWorkspace(first.id)
        }
      }
    } catch (err) {
      errorMessage.value = err instanceof Error ? err.message : '加载项目列表失败'
    } finally {
      loading.value = false
    }
  }

  async function importProject(repoPath: string): Promise<Project> {
    const project = await apiImportProject({ repoPath })
    projects.value = [project, ...projects.value]
    workspacesByProject.value[project.id] = []
    expandedProjectIds.value[project.id] = true
    return project
  }

  async function removeProject(projectId: string): Promise<void> {
    await apiDeleteProject(projectId)
    const removedWorkspaces = workspacesByProject.value[projectId] ?? []
    projects.value = projects.value.filter((p) => p.id !== projectId)

    const { [projectId]: _removed, ...restWorkspaces } = workspacesByProject.value
    workspacesByProject.value = restWorkspaces
    const { [projectId]: _removedExp, ...restExpanded } = expandedProjectIds.value
    expandedProjectIds.value = restExpanded

    if (activeWorkspaceId.value && removedWorkspaces.some((w) => w.id === activeWorkspaceId.value)) {
      const next = allWorkspaces.value[0] ?? null
      selectWorkspace(next ? next.id : null)
    }
  }

  async function createWorkspace(
    projectId: string,
    payload: CreateWorkspacePayload,
  ): Promise<Workspace> {
    const ws = await apiCreateWorkspace(projectId, payload)
    const existing = workspacesByProject.value[projectId] ?? []
    workspacesByProject.value[projectId] = [ws, ...existing]
    expandedProjectIds.value[projectId] = true
    selectWorkspace(ws.id)
    return ws
  }

  async function removeWorkspace(workspaceId: string, force = false): Promise<void> {
    await apiDeleteWorkspace(workspaceId, force)
    for (const [projId, list] of Object.entries(workspacesByProject.value)) {
      if (list.some((w) => w.id === workspaceId)) {
        workspacesByProject.value[projId] = list.filter((w) => w.id !== workspaceId)
        break
      }
    }

    if (activeWorkspaceId.value === workspaceId) {
      const next = allWorkspaces.value[0] ?? null
      selectWorkspace(next ? next.id : null)
    }
  }

  return {
    health,
    healthLoading,
    healthError,
    projects,
    workspacesByProject,
    expandedProjectIds,
    activeWorkspaceId,
    activeWorkspace,
    activeProject,
    loading,
    errorMessage,
    selectWorkspace,
    toggleProjectExpanded,
    refreshHealth,
    initialize,
    importProject,
    removeProject,
    createWorkspace,
    removeWorkspace,
  }
})
