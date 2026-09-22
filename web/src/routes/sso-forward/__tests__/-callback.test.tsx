import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from '@tanstack/react-router'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { rememberOAuthLoginRedirect } from '@/features/auth/lib/oauth-callback-mode'
import { api } from '@/lib/api'
import { useAuthStore, type AuthBundle } from '@/stores/auth-store'

import { SSOForwardCallback } from '../$slug.callback'

const bundle: AuthBundle = {
  access_token: 'session-access',
  token_type: 'Bearer',
  access_expires_at: 9999999999,
  user: { id: 42, username: 'sso-user', role: 1 },
  session: {
    sid: 'sso-session',
    current: true,
    login_method: 'sso-forward',
    ip: '',
    user_agent: '',
    created_at: 1,
    last_active_at: 1,
    expires_at: 9999999999,
  },
}

function renderCallback(
  state = 'server-state',
  accessToken = 'temporary-token'
) {
  const root = createRootRoute({ component: Outlet })
  const router = createRouter({
    routeTree: root.addChildren([
      createRoute({
        getParentRoute: () => root,
        path: '/callback',
        component: () => (
          <SSOForwardCallback
            slug='company'
            state={state}
            accessToken={accessToken}
          />
        ),
      }),
      createRoute({
        getParentRoute: () => root,
        path: '/dashboard',
        component: () => <p>Dashboard destination</p>,
      }),
      createRoute({
        getParentRoute: () => root,
        path: '/pricing',
        component: () => <p>Pricing destination</p>,
      }),
      createRoute({
        getParentRoute: () => root,
        path: '/otp',
        component: () => <p>Verification required</p>,
      }),
      createRoute({
        getParentRoute: () => root,
        path: '/sign-in',
        component: () => <p>Sign-in page</p>,
      }),
    ]),
    history: createMemoryHistory({ initialEntries: ['/callback'] }),
  })
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
  return router
}

beforeEach(() => {
  useAuthStore.getState().auth.reset('complete')
  window.history.replaceState(
    {},
    '',
    '/sso-forward/company/callback?state=server-state&access_token=temporary-token'
  )
  sessionStorage.clear()
  localStorage.removeItem('uid')
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  useAuthStore.getState().auth.reset('idle')
  sessionStorage.clear()
})

test('when callback returns an auth bundle, removes token URL before exchange and follows saved redirect', async () => {
  rememberOAuthLoginRedirect('sso-forward:company', '/pricing?view=grid')
  const post = vi.spyOn(api, 'post').mockImplementation(async () => {
    expect(window.location.search).toBe('')
    return { data: { success: true, data: bundle } }
  })
  const router = renderCallback()
  expect(await screen.findByText('Pricing destination')).toBeVisible()
  expect(router.state.location.search).toEqual({ view: 'grid' })
  expect(post).toHaveBeenCalledWith(
    '/api/sso-forward/company/callback',
    { state: 'server-state', access_token: 'temporary-token' },
    expect.objectContaining({ skipAuthRefresh: true })
  )
  expect(useAuthStore.getState().auth.user?.id).toBe(42)
  expect(localStorage.getItem('uid')).toBeNull()
})

test('when callback returns verification challenge, routes to OTP without authenticating', async () => {
  vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        require_verification: true,
        flow_token: 'verify-flow',
        expires_at: Math.floor(Date.now() / 1000) + 300,
        methods: [{ method: '2fa', available: true }],
      },
    },
  })
  renderCallback()
  expect(await screen.findByText('Verification required')).toBeVisible()
  expect(useAuthStore.getState().auth.user).toBeNull()
  expect(localStorage.getItem('uid')).toBeNull()
})

test('when callback exchange is rejected, leaves user unauthenticated and returns to sign-in', async () => {
  vi.spyOn(api, 'post').mockResolvedValue({
    data: { success: false, message: 'Invalid state' },
  })
  renderCallback()
  expect(await screen.findByText('Sign-in page')).toBeVisible()
  expect(useAuthStore.getState().auth.user).toBeNull()
  expect(window.location.search).toBe('')
})

test('when callback is missing a token, clears URL and returns to sign-in without an exchange', async () => {
  const post = vi.spyOn(api, 'post')
  renderCallback('server-state', '')
  await waitFor(() => expect(screen.getByText('Sign-in page')).toBeVisible())
  expect(window.location.search).toBe('')
  expect(post).not.toHaveBeenCalled()
})
