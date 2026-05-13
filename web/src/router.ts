import { createRouter, createWebHistory } from "vue-router";
import ProjectSelect from "./views/ProjectSelect.vue";
import WorkflowSelect from "./views/WorkflowSelect.vue";
import TagSelect from "./views/TagSelect.vue";
import CompareInput from "./views/CompareInput.vue";
import ResultsView from "./views/ResultsView.vue";
import JiraSearch from "./views/JiraSearch.vue";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", component: ProjectSelect },
    { path: "/:name/jira/search", component: JiraSearch },
    { path: "/:name/workflow", component: WorkflowSelect },
    {
      path: "/:name/tag",
      component: TagSelect,
      props: (route) => ({
        mode: "tag",
        projectName: route.params.name as string,
      }),
    },
    {
      path: "/:name/pattern",
      component: TagSelect,
      props: (route) => ({
        mode: "pattern",
        projectName: route.params.name as string,
      }),
    },
    { path: "/:name/compare", component: CompareInput },
    { path: "/:name/results/:type", component: ResultsView },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});
