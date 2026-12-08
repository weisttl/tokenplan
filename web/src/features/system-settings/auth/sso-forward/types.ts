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
