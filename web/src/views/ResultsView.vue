<template>
    <div class="max-w-4xl mx-auto px-6 py-10">
        <!-- Loading -->
        <div v-if="loading" class="flex items-center justify-center h-64">
            <div class="text-gray-400 font-mono animate-pulse">Auditing…</div>
        </div>

        <!-- Error -->
        <div v-else-if="error"
            class="max-w-xl mx-auto mt-10 px-6 py-8 bg-red-950/50 border border-red-700 rounded-xl text-red-300 font-mono">
            <p class="font-semibold mb-2">Error</p>
            <p class="text-sm">{{ error }}</p>
        </div>

        <!-- Results -->
        <div v-else-if="result" class="space-y-8">
            <!-- Summary banner -->
            <div class="rounded-xl bg-gray-900 border border-gray-800 px-6 py-5 space-y-1">
                <div class="flex flex-wrap gap-x-6 gap-y-1 text-sm font-mono text-gray-300">
                    <span v-if="result.summary.tagName">
                        <span class="text-gray-500">Tag:</span> {{ result.summary.tagName }}
                    </span>
                    <span v-if="result.summary.prevTagName">
                        <span class="text-gray-500">Previous:</span> {{ result.summary.prevTagName }}
                    </span>
                    <span v-if="result.summary.pattern">
                        <span class="text-gray-500">Pattern:</span> {{ result.summary.pattern }}
                    </span>
                    <span v-if="result.summary.fromRef && !result.summary.tagName">
                        <span class="text-gray-500">From:</span> {{ result.summary.fromRef }}
                    </span>
                    <span v-if="result.summary.toRef && !result.summary.tagName">
                        <span class="text-gray-500">To:</span> {{ result.summary.toRef }}
                    </span>
                </div>
                <div class="text-xs text-gray-500 mt-1 font-mono">
                    {{ result.tickets.length }} ticket(s) · {{ result.warnings.length }} warning(s)
                </div>
            </div>

            <!-- Tickets -->
            <section>
                <div class="flex items-center gap-3 mb-3">
                    <h3 class="text-lg font-mono font-semibold">Tickets</h3>
                    <button v-if="(result.summary.pattern || result.summary.tagName) && result.tickets.length > 0"
                        @click="copyTickets"
                        class="px-2 py-1 rounded bg-gray-800 hover:bg-indigo-700 text-indigo-200 text-xs font-mono border border-gray-700 hover:border-indigo-400 transition-colors"
                        title="Copy all ticket keys to clipboard">
                        Copy all
                    </button>
                </div>
                <div v-if="result.tickets.length === 0" class="text-gray-500 text-sm">No tickets found.</div>
                <div v-else class="rounded-xl overflow-hidden border border-gray-800">
                    <table class="w-full text-sm font-mono">
                        <thead>
                            <tr class="bg-gray-900 text-left text-gray-400 text-xs uppercase tracking-wider">
                                <th class="px-4 py-3 w-40">Key</th>
                                <th class="px-4 py-3">Status</th>
                                <th class="px-4 py-3 hidden md:table-cell">Title</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-gray-800">
                            <tr v-for="t in result.tickets" :key="t.key"
                                class="bg-gray-950 hover:bg-gray-900 transition-colors">
                                <td class="px-4 py-3 font-semibold">
                                    <a v-if="t.jiraUrl" :href="t.jiraUrl" target="_blank" rel="noopener noreferrer"
                                        class="text-indigo-300 hover:text-indigo-200 underline underline-offset-2">
                                        {{ t.key }}
                                    </a>
                                    <span v-else class="text-indigo-300">{{ t.key }}</span>
                                </td>
                                <td class="px-4 py-3">
                                    <span :class="statusClass(t.status)"
                                        class="inline-block px-2 py-0.5 rounded-md text-xs font-semibold">
                                        {{ t.status }}
                                    </span>
                                </td>
                                <td class="px-4 py-3 text-gray-300 hidden md:table-cell max-w-md truncate"
                                    :title="t.title || 'No title'">
                                    {{ t.title || '—' }}
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </section>

            <!-- Warnings -->
            <section v-if="result.warnings.length > 0">
                <h3 class="text-lg font-mono font-semibold mb-3 text-yellow-400">Warnings</h3>
                <ul class="space-y-2">
                    <li v-for="w in result.warnings" :key="w.shortId"
                        class="flex gap-3 rounded-lg bg-yellow-950/30 border border-yellow-800/40 px-4 py-3 text-sm font-mono">
                        <span class="text-yellow-500 shrink-0">{{ w.shortId }}</span>
                        <span class="text-gray-300">{{ w.title }}</span>
                    </li>
                </ul>
            </section>
        </div>
    </div>
</template>

<script setup lang="ts">
// Copy all ticket keys (one per line) to clipboard
function copyTickets() {
    if (!result.value) return;
    const keys = result.value.tickets.map(t => t.key).join('\n');
    if (keys) {
        navigator.clipboard.writeText(keys);
    }
}
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import * as api from '../api.ts'
import type { AuditResultDTO } from '../api.ts'

const route = useRoute()
const result = ref<AuditResultDTO | null>(null)
const loading = ref(true)
const error = ref('')

const STATUS_CLASSES: Record<string, string> = {
    done: 'bg-green-900 text-green-300',
    'in progress': 'bg-blue-900 text-blue-300',
    'in review': 'bg-purple-900 text-purple-300',
    todo: 'bg-gray-800 text-gray-300',
    unknown: 'bg-gray-800 text-gray-500',
}

function statusClass(status: string): string {
    const key = status.toLowerCase()
    for (const [pattern, cls] of Object.entries(STATUS_CLASSES)) {
        if (key.includes(pattern)) return cls
    }
    return 'bg-gray-800 text-gray-400'
}

onMounted(async () => {
    const name = route.params.name as string
    const type = route.params.type as string
    try {
        if (type === 'single') {
            result.value = await api.auditSingle(name, route.query.tag as string)
        } else if (type === 'compare') {
            result.value = await api.auditCompare(
                name,
                route.query.from as string,
                route.query.to as string,
            )
        } else if (type === 'pattern') {
            result.value = await api.auditPattern(name, route.query.pattern as string)
        }
    } catch (err) {
        error.value = (err as Error).message
    } finally {
        loading.value = false
    }
})
</script>
