import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'

import { STATUS_QUERY_KEY } from '@/lib/status-query'

import { UserAuthForm } from '../components/user-auth-form'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

test('when password and SSO Forward login are enabled, shows the separator and SSO button after password sign-in', async () => {
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  client.setQueryData(STATUS_QUERY_KEY, {
    password_login_enabled: true,
    sso_forward_providers: [{ name: 'Company SSO', slug: 'company' }],
  })
  const root = createRootRoute()
  const router = createRouter({
    routeTree: root.addChildren([
      createRoute({
        getParentRoute: () => root,
        path: '/sign-in',
        component: UserAuthForm,
      }),
    ]),
    history: createMemoryHistory({ initialEntries: ['/sign-in'] }),
  })
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )

  const button = await screen.findByRole('button', {
    name: 'Continue with Company SSO',
  })
  const separator = screen.getByText('Or continue with')
  const username = screen.getByRole('textbox', { name: 'Username or Email' })
  const submit = screen.getByRole('button', { name: 'Sign in' })
  expect(button).toBeVisible()
  expect(separator).toBeVisible()
  expect(
    username.compareDocumentPosition(submit) & Node.DOCUMENT_POSITION_FOLLOWING
  ).toBeTruthy()
  expect(
    submit.compareDocumentPosition(separator) & Node.DOCUMENT_POSITION_FOLLOWING
  ).toBeTruthy()
  expect(
    separator.compareDocumentPosition(button) & Node.DOCUMENT_POSITION_FOLLOWING
  ).toBeTruthy()
})
