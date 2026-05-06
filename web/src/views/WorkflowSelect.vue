<template>
    <div class="max-w-2xl mx-auto px-6 py-10">
        <h2 class="text-2xl font-mono font-semibold mb-1">Select workflow</h2>
        <p class="text-gray-400 text-sm mb-8">Choose how you want to audit this project</p>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <button v-for="w in workflows" :key="w.id" @click="select(w.id)"
                class="flex flex-col gap-2 text-left px-5 py-5 rounded-xl bg-gray-900 border border-gray-800 hover:border-indigo-500 hover:bg-gray-800 transition-colors">
                <span class="text-2xl">{{ w.icon }}</span>
                <span class="font-mono font-semibold text-sm text-gray-100">{{ w.label }}</span>
                <span class="text-xs text-gray-500 leading-relaxed">{{ w.description }}</span>
            </button>
        </div>
    </div>
</template>

<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()
const name = route.params.name as string

type WorkflowId = 'single' | 'pattern' | 'compare'

const workflows: { id: WorkflowId; icon: string; label: string; description: string }[] = [
    {
        id: 'single',
        icon: '🏷️',
        label: 'Single tag',
        description: 'Audit commits between two consecutive tags',
    },
    {
        id: 'pattern',
        icon: '🔍',
        label: 'Pattern',
        description: 'Audit all tags matching a semver pattern (e.g. 2.10.x)',
    },
    {
        id: 'compare',
        icon: '⚖️',
        label: 'Compare refs',
        description: 'Audit commits between any two refs (branch, tag, SHA…)',
    },
]

function select(id: WorkflowId) {
    if (id === 'single') router.push(`/${encodeURIComponent(name)}/tag`)
    else if (id === 'pattern') router.push(`/${encodeURIComponent(name)}/pattern`)
    else router.push(`/${encodeURIComponent(name)}/compare`)
}
</script>
