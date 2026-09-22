import { z } from 'zod'

export interface SSOForwardProvider {
  id: number
  name: string
  slug: string
  icon: string
  enabled: boolean
  sso_forward_url: string
  server: string
  check_token_url: string
  user_id_field: string
  username_field: string
  display_name_field: string
  email_field: string
  access_policy: string
  access_denied_message: string
}

export const providerSchema = z.object({
  name: z.string().trim().min(1),
  slug: z.string().regex(/^[a-z0-9-]{1,64}$/),
  icon: z.string(),
  enabled: z.boolean(),
  sso_forward_url: z.url(),
  server: z.string().trim().min(1),
  check_token_url: z.url(),
  user_id_field: z.string().trim().min(1),
  username_field: z.string(),
  display_name_field: z.string(),
  email_field: z.string(),
  access_policy: z.string(),
  access_denied_message: z.string(),
})

export type ProviderValues = z.infer<typeof providerSchema>
