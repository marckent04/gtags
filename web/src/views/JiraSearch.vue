<template>
    <div class="max-w-6xl mx-auto px-6 py-10">
        <h2 class="text-2xl font-mono font-semibold mb-1">Search Ticket</h2>
        <p class="text-gray-400 text-sm mb-6">Enter a Jira ticket key to find commits and versions</p>

        <!-- Search Form -->
        <div class="flex gap-2 mb-8">
            <input v-model="ticketKey" type="text" placeholder="Enter ticket key (e.g. CUS-57)…" 
                @keyup.enter="search()"
                class="flex-1 max-w-xs px-4 py-2 rounded-lg bg-gray-900 border border-gray-700 text-sm text-gray-100 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-indigo-500 uppercase" />
            <button @click="search()" :disabled="loading || !ticketKey.trim()"
                class="px-4 py-2 bg-indigo-600 hover:bg-indigo-700 disabled:bg-gray-700 disabled:cursor-not-allowed text-white rounded-lg transition-colors font-mono text-sm font-semibold">
                {{ loading ? 'Searching…' : 'Search' }}
            </button>
        </div>

        <!-- Error -->
        <p v-if="error" class="text-red-400 text-sm font-mono mb-6">{{ error }}</p>

        <!-- Results -->
        <div v-if="result && !loading" class="space-y-6">
            <!-- Ticket Info -->
            <div class="bg-gray-900 border border-gray-800 rounded-lg p-6">
                <div class="flex items-start justify-between mb-4">
                    <div>
                        <p class="text-xs text-gray-500 font-mono mb-1">TICKET</p>
                        <h3 class="text-xl font-mono font-semibold text-indigo-400">{{ result.ticket.key }}</h3>
                    </div>
                    <span :class="`inline-block px-3 py-1 rounded text-xs font-mono font-semibold ${statusClass(result.ticket.status)}`">
                        {{ result.ticket.status }}
                    </span>
                </div>
                <p class="text-gray-200">{{ result.ticket.title }}</p>
                <div v-if="result.ticket.jiraUrl" class="mt-4">
                    <a :href="result.ticket.jiraUrl" target="_blank" rel="noopener"
                        class="text-indigo-400 hover:text-indigo-300 text-sm font-mono">
                        → Open in Jira
                    </a>
                </div>
            </div>

            <!-- Commits and Versions -->
            <div v-if="result.commits.length > 0">
                <p class="text-gray-400 text-sm mb-4">
                    Found {{ result.commits.length }} commit<span v-if="result.commits.length !== 1">s</span>
                </p>
                <div class="space-y-4">
                    <div v-for="commit in result.commits" :key="commit.shortId"
                        class="bg-gray-900 border border-gray-800 rounded-lg p-4 hover:border-gray-700 transition-colors">
                        <div class="flex items-start justify-between gap-4 mb-2">
                            <div class="flex-1">
                                <a v-if="commit.gitLabUrl" :href="commit.gitLabUrl" target="_blank" rel="noopener"
                                    class="text-indigo-400 hover:text-indigo-300 font-mono font-semibold text-sm inline-flex items-center gap-1">
                                    {{ commit.shortId }}
                                    <span class="text-xs text-gray-500">↗</span>
                                </a>
                                <p v-else class="text-indigo-400 font-mono font-semibold text-sm">{{ commit.shortId }}</p>
                                <p class="text-gray-200 text-sm mt-1 break-words">{{ commit.title }}</p>
                            </div>
                        </div>
                        <div v-if="commit.tags.length > 0" class="mt-3 pt-3 border-t border-gray-800">
                            <p class="text-xs text-gray-500 font-mono mb-2">VERSIONS</p>
                            <div class="flex flex-wrap gap-2">
                                <a v-for="tag in commit.tags" :key="tag" :href="tagUrl(commit.gitLabUrl, tag)" target="_blank"
                                    rel="noopener"
                                    class="inline-block px-3 py-1 bg-indigo-900 text-indigo-100 rounded text-xs font-mono font-semibold hover:bg-indigo-800 transition-colors">
                                    {{ tag }}
                                </a>
                            </div>
                        </div>
                        <p v-else class="text-xs text-gray-500 mt-3 pt-3 border-t border-gray-800">
                            Not released in any version yet
                        </p>
                    </div>
                </div>
            </div>
            <p v-else class="text-gray-500 text-sm">No commits found for this ticket.</p>
        </div>

        <!-- Loading skeleton -->
        <div v-else-if="loading" class="space-y-4">
            <div class="h-32 rounded-lg bg-gray-900 animate-pulse" />
            <div class="h-24 rounded-lg bg-gray-900 animate-pulse" />
            <div class="h-24 rounded-lg bg-gray-900 animate-pulse" />
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { searchTicketByKey } from '../api.ts'
import type { TicketSearchResultDTO } from '../api.ts'

const route = useRoute()
const router = useRouter()
const projectName = route.params.name as string

const ticketKey = ref('')
const loading = ref(false)
const error = ref('')
const result = ref<TicketSearchResultDTO | null>(null)

onMounted(() => {
    const key = (route.query.key as string ?? '').trim().toUpperCase()
    if (key) {
        ticketKey.value = key
        doSearch(key)
    }
})

async function search() {
    const key = ticketKey.value.trim().toUpperCase()
    if (!key) {
        error.value = 'Please enter a ticket key'
        return
    }
    router.replace({ path: `/${encodeURIComponent(projectName)}/jira/search`, query: { key } })
    doSearch(key)
}

async function doSearch(key: string) {
    error.value = ''
    result.value = null
    loading.value = true
    try {
        result.value = await searchTicketByKey(projectName, key)
    } catch (e) {
        error.value = e instanceof Error ? e.message : 'An error occurred during search'
        result.value = null
    } finally {
        loading.value = false
    }
}

function statusClass(status: string): string {
    const statusLower = status.toLowerCase()
    if (statusLower === 'done' || statusLower === 'closed' || statusLower === 'resolved') {
        return 'bg-green-900 text-green-100'
    }
    if (statusLower === 'in progress' || statusLower === 'inprogress') {
        return 'bg-blue-900 text-blue-100'
    }
    if (statusLower === 'todo' || statusLower === 'open') {
        return 'bg-yellow-900 text-yellow-100'
    }
    return 'bg-gray-700 text-gray-100'
}

function tagUrl(gitLabCommitUrl: string | undefined, tag: string): string {
    if (!gitLabCommitUrl) {
        return '#'
    }
    const commitsSegment = '/-/commits/'
    const idx = gitLabCommitUrl.indexOf(commitsSegment)
    if (idx === -1) {
        return '#'
    }
    const projectBase = gitLabCommitUrl.slice(0, idx)
    return `${projectBase}/-/commits/${encodeURIComponent(tag)}`
}
</script>
