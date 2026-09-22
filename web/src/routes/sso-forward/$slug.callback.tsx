import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useLayoutEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { z } from 'zod'

import { OAuthCallbackScreen } from '@/features/auth/components/oauth-callback-screen'
import { useAuthRedirect } from '@/features/auth/hooks/use-auth-redirect'
import { sanitizeAuthRedirect } from '@/features/auth/lib/auth-redirect'
import { consumeOAuthLoginRedirect } from '@/features/auth/lib/oauth-callback-mode'
import type { LoginResponse } from '@/features/auth/types'
import { api } from '@/lib/api'
import { handleServerError } from '@/lib/handle-server-error'
import { AuthOperationError } from '@/lib/secure-verification'
import { createServerError } from '@/lib/server-error-message'

const searchSchema = z
  .object({
    state: z.string().optional(),
    access_token: z.string().optional(),
    redirect: z.string().optional(),
  })
  .passthrough()

type CallbackProps = {
  slug: string
  state?: string
  accessToken?: string
  redirect?: string
}

export function SSOForwardCallback(props: CallbackProps) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { handleLoginResult } = useAuthRedirect()
  const started = useRef(false)

  useLayoutEffect(() => {
    if (started.current) return
    started.current = true
    const token = props.accessToken
    const state = props.state
    const redirect = props.redirect
    window.history.replaceState(
      window.history.state,
      '',
      window.location.pathname
    )
    const savedRedirect = consumeOAuthLoginRedirect(`sso-forward:${props.slug}`)
    const destination =
      sanitizeAuthRedirect(savedRedirect ?? redirect, window.location.origin) ??
      undefined

    if (!token || !state || !/^[a-z0-9-]+$/.test(props.slug)) {
      toast.error(t('SSO login failed'))
      void navigate({ to: '/sign-in', replace: true })
      return
    }

    void (async () => {
      try {
        const response = await api.post<LoginResponse>(
          `/api/sso-forward/${props.slug}/callback`,
          { state, access_token: token },
          { skipBusinessError: true, skipAuthRefresh: true }
        )
        if (!response.data.success) {
          throw createServerError(response.data, t('SSO login failed'))
        }
        const authenticated = await handleLoginResult(
          response.data.data,
          destination
        )
        if (authenticated) toast.success(t('Signed in successfully!'))
      } catch (error: unknown) {
        handleServerError(AuthOperationError.from(error, t('SSO login failed')))
        void navigate({ to: '/sign-in', replace: true })
      }
    })()
  }, [
    handleLoginResult,
    navigate,
    props.accessToken,
    props.redirect,
    props.state,
    props.slug,
    t,
  ])

  return <OAuthCallbackScreen mode='login' provider='sso-forward' />
}

function SSOForwardRoute() {
  const { slug } = Route.useParams()
  const search = Route.useSearch()
  return (
    <SSOForwardCallback
      slug={slug}
      state={search.state}
      accessToken={search.access_token}
      redirect={search.redirect}
    />
  )
}

export const Route = createFileRoute('/sso-forward/$slug/callback')({
  component: SSOForwardRoute,
  validateSearch: (search) => searchSchema.parse(search),
})
