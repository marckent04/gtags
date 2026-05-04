import { createRouter, createWebHistory } from "vue-router";
import ProjectSelect from "./views/ProjectSelect.vue";
import WorkflowSelect from "./views/WorkflowSelect.vue";
import TagSelect from "./views/TagSelect.vue";
import CompareInput from "./views/CompareInput.vue";
import ResultsView from "./views/ResultsView.vue";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", component: ProjectSelect },
    { path: "/:index/workflow", component: WorkflowSelect },
    {
      path: "/:index/tag",
      component: TagSelect,
      props: (route) => ({
        mode: "tag",
        projectIndex: Number(route.params.index),
      }),
    },
    {
      path: "/:index/pattern",
      component: TagSelect,
      props: (route) => ({
        mode: "pattern",
        projectIndex: Number(route.params.index),
      }),
    },
    { path: "/:index/compare", component: CompareInput },
    { path: "/:index/results/:type", component: ResultsView },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});
