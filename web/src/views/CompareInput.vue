<template>
    <div class="max-w-md mx-auto px-6 py-10">
        <h2 class="text-2xl font-mono font-semibold mb-1">Compare refs</h2>
        <p class="text-gray-400 text-sm mb-8">Audit commits between two refs (branch, tag, or SHA)</p>

        <form @submit.prevent="submit" class="space-y-4">
            <div>
                <label class="block text-xs font-mono text-gray-400 mb-1.5">From (base)</label>
                <input v-model="from" type="text" placeholder="e.g. main or v2.9.0" required
                    class="w-full px-4 py-2.5 rounded-lg bg-gray-900 border border-gray-700 text-sm text-gray-100 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-indigo-500" />
            </div>
            <div>
                <label class="block text-xs font-mono text-gray-400 mb-1.5">To (head)</label>
                <input v-model="to" type="text" placeholder="e.g. HEAD or v2.10.0" required
                    class="w-full px-4 py-2.5 rounded-lg bg-gray-900 border border-gray-700 text-sm text-gray-100 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-indigo-500" />
            </div>
            <button type="submit"
                class="w-full py-2.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 font-mono font-semibold text-sm transition-colors">
                Audit
            </button>
        </form>
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()
const name = route.params.name as string

const from = ref('')
const to = ref('')

function submit() {
    if (from.value && to.value) {
        router.push({ path: `/${encodeURIComponent(name)}/results/compare`, query: { from: from.value, to: to.value } })
    }
}
</script>
