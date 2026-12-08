import { z } from 'zod'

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
