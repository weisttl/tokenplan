import { beforeEach, describe, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { deleteProvider, getProviders, saveProvider } from '../api'

vi.mock('@/lib/api', () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}))

const values = {
  name: 'Company',
  slug: 'company',
  icon: '',
  enabled: true,
  sso_forward_url: 'https://example.com/login',
  server: 'company',
  check_token_url: 'https://example.com/check',
  user_id_field: 'id',
  username_field: 'username',
  display_name_field: '',
  email_field: '',
  access_policy: '',
  access_denied_message: '',
}

describe('SSO Forward provider API', () => {
  beforeEach(() => vi.clearAllMocks())

  test('when provider list succeeds, returns providers', async () => {
    vi.mocked(api.get).mockResolvedValue({
      data: { success: true, data: [{ id: 1, ...values }] },
    })
    await expect(getProviders()).resolves.toEqual([{ id: 1, ...values }])
  })

  test('when provider update fails, rejects instead of reporting success', async () => {
    vi.mocked(api.put).mockResolvedValue({
      data: { success: false, message: 'Rejected' },
    })
    await expect(saveProvider(values, 1)).rejects.toThrow('Rejected')
  })

  test('when provider deletion fails, rejects instead of removing row', async () => {
    vi.mocked(api.delete).mockResolvedValue({
      data: { success: false, message: 'Rejected' },
    })
    await expect(deleteProvider(1)).rejects.toThrow('Rejected')
  })
})
