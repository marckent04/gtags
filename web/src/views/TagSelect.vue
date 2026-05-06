<template>
    <div class="max-w-2xl mx-auto px-6 py-10">
        <h2 class="text-2xl font-mono font-semibold mb-1" v-text="pageTitle">
        </h2>
        <p class="text-gray-400 text-sm mb-6" v-text="pageDescription">
        </p>

        <!-- Search -->
        <input v-model="search" type="text" :placeholder="mode === 'tag' ? 'Filter tags…' : 'Filter patterns…'"
            class="w-full max-w-sm mb-6 px-4 py-2 rounded-lg bg-gray-900 border border-gray-700 text-sm text-gray-100 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-indigo-500" />

        <p v-if="error" class="text-red-400 text-sm font-mono">{{ error }}</p>

        <div v-else-if="loading" class="space-y-2">
            <div v-for="i in 8" :key="i" class="h-10 rounded-lg bg-gray-900 animate-pulse" />
        </div>

        <ul v-else class="space-y-1">
            <li v-for="item in filtered" :key="item" @click="select(item)"
                class="px-4 py-2.5 rounded-lg bg-gray-900 border border-gray-800 hover:border-indigo-500 hover:bg-gray-800 cursor-pointer font-mono text-sm transition-colors">
                {{ item }}
            </li>
        </ul>

        <p v-if="!loading && !error && filtered.length === 0" class="text-gray-500 text-sm mt-4">
            Nothing found.
        </p>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getTags, getPatterns } from '../api.ts'

const props = defineProps<{
    projectName: string
    mode?: 'tag' | 'pattern'
}>()

const router = useRouter()

const items = ref<string[]>([])
const loading = ref(true)
const error = ref('')
const search = ref('')

const filtered = computed(() =>
    search.value
        ? items.value.filter(i => i.toLowerCase().includes(search.value.toLowerCase()))
        : items.value
)

onMounted(async () => {
    try {
        if (props.mode === 'tag') {
            const raw = await getTags(props.projectName)
            items.value = raw.map(t => t.name)
        } else {
            const raw = await getPatterns(props.projectName)
            items.value = raw.map(p => p.pattern)
        }
    } catch (err) {
        error.value = (err as Error).message
    } finally {
        loading.value = false
    }
})

const pageTitle = computed(() => {
    if (props.mode === 'tag') return `Select a tag - ${props.projectName}`
    else return `Select a pattern - ${props.projectName}`
})

const pageDescription = computed(() => {
    if (props.mode === 'tag') return `Select a tag to audit commits up to it in the ${props.projectName} project.`
    else return `Select a pattern to audit all matching tags in the ${props.projectName} project.`
})

function select(value: string) {
    if (props.mode === 'tag') {
        router.push({ path: `/${encodeURIComponent(props.projectName)}/results/single`, query: { tag: value } })
    } else {
        router.push({ path: `/${encodeURIComponent(props.projectName)}/results/pattern`, query: { pattern: value } })
    }
}
</script>
