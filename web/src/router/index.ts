import { createRouter, createWebHistory, type RouterHistory } from 'vue-router'
import HomeView from '@/views/HomeView.vue'
import type { Session } from '@/session'

export type LoginMode = 'login' | 'signup'

export function loginRoute(mode: LoginMode) {
  return { name: 'login', query: { mode } } as const
}

declare module 'vue-router' {
  interface RouteMeta {
    requiresSignIn?: boolean
    guestOnly?: boolean
  }
}

export function createAppRouter(
  session: Pick<Session, 'isSignedIn'>,
  history: RouterHistory = createWebHistory(import.meta.env.BASE_URL),
) {
  const router = createRouter({
    history,
    routes: [
      { path: '/', name: 'home', component: HomeView },
      {
        path: '/login',
        name: 'login',
        component: () => import('@/views/LoginView.vue'),
        meta: { guestOnly: true },
      },
      {
        path: '/profile',
        name: 'profile',
        component: () => import('@/views/ProfileView.vue'),
        meta: { requiresSignIn: true },
      },
      {
        path: '/workflows/new',
        name: 'builder',
        component: () => import('@/views/BuilderView.vue'),
        meta: { requiresSignIn: true },
      },
      {
        path: '/workflows/:id/edit',
        name: 'workflow-edit',
        component: () => import('@/views/BuilderView.vue'),
        meta: { requiresSignIn: true },
      },
      {
        path: '/workflows/:id',
        name: 'workflow-history',
        component: () => import('@/views/WorkflowHistoryView.vue'),
        meta: { requiresSignIn: true },
      },
      { path: '/options', name: 'options', component: () => import('@/views/OptionsView.vue') },
      {
        path: '/:pathMatch(.*)*',
        name: 'not-found',
        component: () => import('@/views/NotFoundView.vue'),
      },
    ],
  })

  router.beforeEach((to) => {
    if (to.meta.requiresSignIn && !session.isSignedIn.value) {
      return loginRoute('login')
    }
    if (to.meta.guestOnly && session.isSignedIn.value) return { name: 'home' }
  })

  return router
}
