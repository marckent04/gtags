import { ref } from "vue";
import { getProjects } from "../api.ts";
import type { ProjectDTO } from "../api.ts";

// Module-level cache shared across all component instances.
const projects = ref<ProjectDTO[]>([]);
const loaded = ref(false);
const loading = ref(false);

export function useProjects() {
  async function ensureLoaded(): Promise<void> {
    if (loaded.value || loading.value) return;
    loading.value = true;
    try {
      projects.value = await getProjects();
      loaded.value = true;
    } finally {
      loading.value = false;
    }
  }

  function getByIndex(index: number): ProjectDTO | undefined {
    return projects.value[index];
  }

  return { projects, ensureLoaded, getByIndex };
}
