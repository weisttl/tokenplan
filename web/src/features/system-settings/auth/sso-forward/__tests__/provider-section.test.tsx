import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { SSOForwardSection } from '../sso-forward-section'

function renderSection() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={client}>
      <SSOForwardSection />
    </QueryClientProvider>
  )
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

test('while providers load, shows loading state before configured provider', async () => {
  let resolve!: (value: {
    data: {
      success: boolean
      data: { id: number; name: string; slug: string; enabled: boolean }[]
    }
  }) => void
  vi.spyOn(api, 'get').mockImplementation(
    () =>
      new Promise((finish) => {
        resolve = finish
      })
  )
  renderSection()
  expect(screen.getByText('Loading...')).toBeVisible()
  resolve({
    data: {
      success: true,
      data: [{ id: 1, name: 'Company SSO', slug: 'company', enabled: true }],
    },
  })
  expect(await screen.findByText('Company SSO')).toBeVisible()
})

test('when provider listing fails, shows error without an empty providers table', async () => {
  vi.spyOn(api, 'get').mockRejectedValue(new Error('Unavailable'))
  renderSection()
  expect(await screen.findByRole('alert')).toHaveTextContent(
    'Failed to fetch SSO Forward providers'
  )
  expect(
    screen.queryByText('No SSO Forward providers configured yet.')
  ).not.toBeInTheDocument()
})
