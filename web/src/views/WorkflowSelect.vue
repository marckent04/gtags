<template>
    <div class="max-w-2xl mx-auto px-6 py-10">
        <!-- GitLab Project Link -->
        <div class="mb-4">
            <a :href="gitlabUrl"
                class="inline-flex items-center gap-2 text-indigo-400 hover:text-indigo-200 font-mono text-sm underline"
                target="_blank" rel="noopener noreferrer" v-if="gitlabUrl">
                <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" class="w-4 h-4">
                    <path
                        d="M12 2c.41 0 .77.25.93.63l2.1 5.09 5.52.4c.41.03.75.32.85.72.1.4-.06.82-.41 1.04l-4.36 3.06 1.64 5.36c.12.39-.04.81-.39 1.03-.35.22-.8.17-1.09-.13L12 16.27l-4.19 3.54c-.29.3-.74.35-1.09.13-.35-.22-.51-.64-.39-1.03l1.64-5.36-4.36-3.06c-.35-.22-.51-.64-.41-1.04.1-.4.44-.69.85-.72l5.52-.4 2.1-5.09C11.23 2.25 11.59 2 12 2z" />
                </svg>
                View on GitLab
            </a>
        </div>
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
import { ref, onMounted } from 'vue'
import { getProjectInfo, type ProjectInfoDTO } from '../api'

const route = useRoute()
const router = useRouter()
const name = route.params.name as string

const gitlabUrl = ref<string>("");
const loading = ref(false);
const error = ref("");

onMounted(async () => {
    if (!name) return;
    loading.value = true;
    try {
        const info: ProjectInfoDTO = await getProjectInfo(name);
        gitlabUrl.value = info.gitlabUrl;
    } catch (err) {
        error.value = (err as Error).message;
        gitlabUrl.value = "";
    } finally {
        loading.value = false;
    }
});

type WorkflowId = 'single' | 'pattern' | 'compare' | 'ticket'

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
    {
        id: 'ticket',
        icon: '🎟️',
        label: 'Ticket',
        description: 'Find commits and versions by Jira ticket key',
    },
]

function select(id: WorkflowId) {
    if (id === 'single') router.push(`/${encodeURIComponent(name)}/tag`)
    else if (id === 'pattern') router.push(`/${encodeURIComponent(name)}/pattern`)
    else if (id === 'compare') router.push(`/${encodeURIComponent(name)}/compare`)
    else if (id === 'ticket') router.push(`/${encodeURIComponent(name)}/jira/search`)
}
</script>
