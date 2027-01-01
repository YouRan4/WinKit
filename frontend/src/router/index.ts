import { createRouter, createWebHashHistory } from 'vue-router'
import HomePage from '../views/HomePage.vue'
import SecurityPage from '../views/SecurityPage.vue'
import PerformancePage from '../views/PerformancePage.vue'
import PersonalizationPage from '../views/PersonalizationPage.vue'
import UtilitiesPage from '../views/UtilitiesPage.vue'
import UpdatesPage from '../views/UpdatesPage.vue'
import AppxPage from '../views/AppxPage.vue'
import StartupPage from '../views/StartupPage.vue'
import ContextMenuPage from '../views/ContextMenuPage.vue'
import WorkflowPage from '../views/WorkflowPage.vue'

const routes = [
  { path: '/', name: 'home', component: HomePage },
  { path: '/security', name: 'security', component: SecurityPage },
  { path: '/performance', name: 'performance', component: PerformancePage },
  { path: '/personalization', name: 'personalization', component: PersonalizationPage },
  { path: '/utilities', name: 'utilities', component: UtilitiesPage },
  { path: '/updates', name: 'updates', component: UpdatesPage },
  { path: '/appx', name: 'appx', component: AppxPage },
  { path: '/startup', name: 'startup', component: StartupPage },
  { path: '/context-menu', name: 'contextMenu', component: ContextMenuPage },
  { path: '/workflow', name: 'workflow', component: WorkflowPage },
]

export default createRouter({
  history: createWebHashHistory(),
  routes,
})
