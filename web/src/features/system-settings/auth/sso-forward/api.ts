import { api } from '@/lib/api'
import { requireServerSuccess } from '@/lib/server-error-message'

import type { ProviderValues } from './lib/provider-schema'
import type { SSOForwardProvider } from './types'

export async function getProviders(): Promise<SSOForwardProvider[]> {
  const response = await api.get<{
    success: boolean
    data?: SSOForwardProvider[]
    message?: string
  }>('/api/sso-forward-provider/')
  return requireServerSuccess(response.data).data ?? []
}

export async function saveProvider(
  values: ProviderValues,
  id?: number
): Promise<void> {
  const response =
    id === undefined
      ? await api.post('/api/sso-forward-provider/', values)
      : await api.put(`/api/sso-forward-provider/${id}`, values)
  requireServerSuccess(response.data)
}

export async function deleteProvider(id: number): Promise<void> {
  const response = await api.delete(`/api/sso-forward-provider/${id}`)
  requireServerSuccess(response.data)
}
