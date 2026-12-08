/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { wechatLoginByCode } from '@/features/auth/api'
import { useAuthRedirect } from '@/features/auth/hooks/use-auth-redirect'
import type { SystemStatus } from '@/features/auth/types'
import { handleServerError } from '@/lib/handle-server-error'
import { AuthOperationError } from '@/lib/secure-verification'
import { createServerError } from '@/lib/server-error-message'

type UseWeChatLoginOptions = {
  status: SystemStatus | null | undefined
  redirectTo?: string
  ensureConsent: () => boolean
}

/**
 * WeChat QR-code sign-in, shared by the sign-in and sign-up forms.
 *
 * The dialog itself is `WeChatLoginDialog`; this hook owns the state and the
 * verification-code exchange so both entry points stay identical.
 */
export function useWeChatLogin(options: UseWeChatLoginOptions) {
  const { t } = useTranslation()
  const { handleLoginResult } = useAuthRedirect()
  const [code, setCode] = useState('')
  const [open, setOpen] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const qrCodeUrl = useMemo(
    () =>
      options.status?.wechat_qrcode ||
      options.status?.wechat_qr_code ||
      options.status?.wechat_qrcode_image_url ||
      options.status?.wechat_qr_code_image_url ||
      options.status?.wechat_account_qrcode_image_url ||
      options.status?.WeChatAccountQRCodeImageURL ||
      options.status?.data?.wechat_qrcode ||
      options.status?.data?.WeChatAccountQRCodeImageURL ||
      '',
    [options.status]
  )

  const changeOpen = (next: boolean) => {
    setOpen(next)
    if (!next) {
      setCode('')
      setSubmitting(false)
    }
  }

  const openDialog = () => {
    if (!options.ensureConsent()) {
      return
    }
    setOpen(true)
  }

  async function confirm() {
    if (!code.trim()) {
      toast.error(t('Please enter the verification code'))
      return
    }

    setSubmitting(true)
    try {
      const res = await wechatLoginByCode(code)
      if (res?.success) {
        changeOpen(false)
        if (await handleLoginResult(res.data, options.redirectTo)) {
          toast.success(t('Signed in via WeChat'))
        }
      } else {
        handleServerError(createServerError(res, t('Login failed')))
      }
    } catch (error: unknown) {
      handleServerError(
        new AuthOperationError(t('Login failed'), undefined, { cause: error })
      )
    } finally {
      setSubmitting(false)
    }
  }

  return {
    open,
    openDialog,
    changeOpen,
    code,
    setCode,
    submitting,
    confirm,
    qrCodeUrl,
  }
}
