<template>
    <div class="min-h-screen bg-gray-950 text-gray-100 flex flex-col">
        <!-- Header -->
        <header class="border-b border-gray-800 px-6 py-4 flex items-center gap-4 shrink-0">
            <button v-if="route.path !== '/'" @click="router.back()"
                class="text-gray-400 hover:text-white transition-colors flex items-center gap-1.5 text-sm">
                ← Back
            </button>
            <h1 class="text-lg font-mono font-semibold tracking-tight">
                <span class="text-indigo-400">gtags</span>
                <span v-if="currentProject" class="text-gray-400 ml-2">/ {{ currentProject.name }}</span>
            </h1>
        </header>

        <!-- Routed views -->
        <main class="flex-1 overflow-auto">
            <RouterView />
        </main>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useProjects } from './composables/useProjects.ts'

const route = useRoute()
const router = useRouter()
const { ensureLoaded, getByIndex } = useProjects()

// Pre-load project list so the header can show the project name.
ensureLoaded()

const currentProject = computed(() => {
    const idx = route.params.index
    if (!idx) return null
    return getByIndex(Number(idx)) ?? null
})
</script>
