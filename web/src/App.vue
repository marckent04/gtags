<template>
    <div class="min-h-screen bg-gray-950 text-gray-100 flex flex-col">
        <!-- Header -->
        <header class="border-b border-gray-800 px-6 py-4 flex items-center gap-3 shrink-0">
            <RouterLink to="/" class="text-indigo-400 font-mono font-semibold text-lg hover:text-indigo-300 transition-colors shrink-0">
                gtags
            </RouterLink>
            <template v-if="breadcrumbs.length > 0">
                <span v-for="(crumb, i) in breadcrumbs" :key="i" class="flex items-center gap-3">
                    <span class="text-gray-600">/</span>
                    <RouterLink
                        v-if="crumb.to"
                        :to="crumb.to"
                        class="text-sm text-gray-400 hover:text-white transition-colors"
                    >{{ crumb.label }}</RouterLink>
                    <span v-else class="text-sm text-gray-200">{{ crumb.label }}</span>
                </span>
            </template>
        </header>

        <!-- Routed views -->
        <main class="flex-1 overflow-auto">
            <RouterView />
        </main>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, RouterLink } from 'vue-router'

const route = useRoute()

interface Crumb { label: string; to?: string }

const resultTypeLabel: Record<string, string> = {
    single: 'Single Audit',
    compare: 'Compare Audit',
    pattern: 'Pattern Audit',
}

const breadcrumbs = computed<Crumb[]>(() => {
    const { name: projectName, type } = route.params as Record<string, string>
    const path = route.path

    if (path === '/') return []

    if (path.endsWith('/jira/search')) {
        const key = route.query.key as string | undefined
        if (key) {
            return [
                { label: projectName, to: `/${projectName}/workflow` },
                { label: 'Jira Search', to: `/${projectName}/jira/search` },
                { label: key },
            ]
        }
        return [
            { label: projectName, to: `/${projectName}/workflow` },
            { label: 'Jira Search' },
        ]
    }

    if (path.endsWith('/workflow')) {
        return [{ label: projectName }]
    }

    if (path.endsWith('/tag')) {
        return [
            { label: projectName, to: `/${projectName}/workflow` },
            { label: 'Tag' },
        ]
    }

    if (path.endsWith('/pattern')) {
        return [
            { label: projectName, to: `/${projectName}/workflow` },
            { label: 'Pattern' },
        ]
    }

    if (path.endsWith('/compare')) {
        return [
            { label: projectName, to: `/${projectName}/workflow` },
            { label: 'Compare' },
        ]
    }

    if (path.includes('/results/')) {
        return [
            { label: projectName, to: `/${projectName}/workflow` },
            { label: resultTypeLabel[type] ?? 'Results' },
        ]
    }

    return []
})
</script>
