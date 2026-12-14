import { createRouter, createWebHistory, type RouterHistory } from 'vue-router'
import HomeView from '@/views/HomeView.vue'
import type { Session } from '@/session'

export type LoginMode = 'login' | 'signup'

export function loginRoute(mode: LoginMode, from?: string, ended = false) {
  return {
    name: 'login',
    query: { mode, ...(from ? { from } : {}), ...(ended ? { ended: '1' } : {}) },
  } as const
}

export function safeReturn(value: unknown): string | null {
  return typeof value === 'string' && /^\/(?![/\\])/.test(value) ? value : null
}

declare module 'vue-router' {
  interface RouteMeta {
    requiresSignIn?: boolean
    requiresConfirmed?: boolean
    guestOnly?: boolean
  }
}

export function createAppRouter(
  session: Pick<Session, 'isSignedIn' | 'account' | 'onEnded'>,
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
        meta: { requiresSignIn: true, requiresConfirmed: true },
      },
      {
        path: '/confirm',
        name: 'confirm',
        component: () => import('@/views/ConfirmView.vue'),
        meta: { requiresSignIn: true },
      },
      {
        path: '/workflows/:id/edit',
        name: 'workflow-edit',
        component: () => import('@/views/BuilderView.vue'),
        meta: { requiresSignIn: true, requiresConfirmed: true },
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
      return loginRoute('login', to.fullPath)
    }
    if (to.meta.guestOnly && session.isSignedIn.value) return { name: 'home' }
    const account = session.account.value
    if (to.meta.requiresConfirmed && account && !account.emailConfirmed) {
      return { name: 'confirm', query: { from: to.fullPath } }
    }
  })

  session.onEnded(() => {
    const current = router.currentRoute.value
    if (current.name === 'login') return
    router.push(loginRoute('login', current.fullPath, true))
  })

  return router
}
