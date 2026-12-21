<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { fetchHealth } from './api/client'
import type { HealthStatus } from './types/api'

const loading = ref(true)
const health = ref<HealthStatus | null>(null)
const errorMessage = ref<string | null>(null)

async function checkBackend(): Promise<void> {
  loading.value = true
  errorMessage.value = null
  try {
    health.value = await fetchHealth()
  } catch (err) {
    health.value = null
    errorMessage.value = err instanceof Error ? err.message : '无法连接后端服务'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void checkBackend()
})
</script>

<template>
  <main class="min-h-screen bg-zinc-950 text-zinc-100 flex items-center justify-center p-6">
    <section class="w-full max-w-md rounded-xl border border-zinc-800 bg-zinc-900/80 p-6 shadow-2xl">
      <div class="flex items-center justify-between mb-4">
        <div>
          <h1 class="text-xl font-semibold tracking-tight">Loom ADE</h1>
          <p class="text-xs text-zinc-400 mt-0.5">多 Agent 本地开发控制面</p>
        </div>
        <span
          class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-medium"
          :class="
            health
              ? 'bg-emerald-500/15 text-emerald-400 border border-emerald-500/30'
              : 'bg-rose-500/15 text-rose-400 border border-rose-500/30'
          "
        >
          <span
            class="h-2 w-2 rounded-full"
            :class="health ? 'bg-emerald-400' : 'bg-rose-400'"
          />
          {{ loading ? '检测中...' : health ? '后端已连接' : '连接失败' }}
        </span>
      </div>

      <div v-if="health" class="space-y-2 rounded-lg bg-zinc-950/70 p-4 text-sm font-mono">
        <div class="flex justify-between">
          <span class="text-zinc-500">Version</span>
          <span>{{ health.version }}</span>
        </div>
        <div class="flex justify-between">
          <span class="text-zinc-500">Runtime</span>
          <span>{{ health.goVersion }}</span>
        </div>
        <div class="flex justify-between">
          <span class="text-zinc-500">Platform</span>
          <span>{{ health.os }}/{{ health.arch }}</span>
        </div>
      </div>

      <div
        v-else-if="errorMessage"
        class="rounded-lg border border-rose-500/30 bg-rose-500/10 p-3 text-sm text-rose-300"
      >
        {{ errorMessage }}
      </div>

      <button
        type="button"
        class="mt-5 w-full rounded-lg bg-zinc-100 text-zinc-950 py-2 text-sm font-medium hover:bg-white transition cursor-pointer disabled:opacity-50"
        :disabled="loading"
        @click="checkBackend"
      >
        {{ loading ? '正在检测...' : '重新检测连接' }}
      </button>
    </section>
  </main>
</template>