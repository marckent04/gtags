<template>
    <div class="max-w-4xl mx-auto px-6 py-10">
        <h2 class="text-2xl font-mono font-semibold mb-1">Projects</h2>
        <p class="text-gray-400 text-sm mb-6">Select a project to audit</p>

        <!-- Search -->
        <input v-model="search" type="text" placeholder="Filter projects…"
            class="w-full max-w-sm mb-6 px-4 py-2 rounded-lg bg-gray-900 border border-gray-700 text-sm text-gray-100 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-indigo-500" />

        <!-- Error -->
        <p v-if="error" class="text-red-400 text-sm font-mono">{{ error }}</p>

        <!-- Loading skeleton -->
        <div v-else-if="loading" class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
            <div v-for="i in 6" :key="i" class="h-20 rounded-xl bg-gray-900 animate-pulse" />
        </div>

        <!-- Project grid -->
        <div v-else class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
            <button v-for="p in filtered" :key="p.index" @click="select(p)"
                class="text-left px-5 py-4 rounded-xl bg-gray-900 border border-gray-800 hover:border-indigo-500 hover:bg-gray-800 transition-colors">
                <p class="font-mono font-medium text-sm text-gray-100 truncate">{{ p.name }}</p>
                <p class="text-xs text-gray-500 mt-1">index {{ p.index }}</p>
            </button>
        </div>

        <p v-if="!loading && !error && filtered.length === 0" class="text-gray-500 text-sm mt-4">
            No projects match your filter.
        </p>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getProjects } from '../api.ts'
import type { ProjectDTO } from '../api.ts'

const router = useRouter()
const projects = ref<ProjectDTO[]>([])
const loading = ref(true)
const error = ref('')
const search = ref('')

const filtered = computed(() =>
    search.value
        ? projects.value.filter(p =>
            p.name.toLowerCase().includes(search.value.toLowerCase())
        )
        : projects.value
)

onMounted(async () => {
    try {
        projects.value = await getProjects()
    } catch (err) {
        error.value = (err as Error).message
    } finally {
        loading.value = false
    }
})

function select(p: ProjectDTO) {
    router.push(`/${p.index}/workflow`)
}
</script>

const filtered = computed(() =>
search.value
? projects.value.filter(p =>
p.name.toLowerCase().includes(search.value.toLowerCase())
)
: projects.value
)
