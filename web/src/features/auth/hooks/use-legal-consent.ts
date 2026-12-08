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
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import type { SystemStatus } from '@/features/auth/types'

/**
 * Legal consent state shared by the sign-in and sign-up forms.
 *
 * `ensureConsent` combines the check and the rejection toast so every caller
 * that starts a login or registration path fails the same way.
 */
export function useLegalConsent(status: SystemStatus | null | undefined) {
  const { t } = useTranslation()
  const [consentOverride, setConsentOverride] = useState<boolean | null>(null)
  const requiresLegalConsent =
    Boolean(status?.user_agreement_enabled) ||
    Boolean(status?.privacy_policy_enabled)
  const agreedToLegal = consentOverride ?? !requiresLegalConsent
  const missingConsent = requiresLegalConsent && !agreedToLegal

  const ensureConsent = (): boolean => {
    if (!missingConsent) {
      return true
    }
    toast.error(t('Please agree to the legal terms first'))
    return false
  }

  return {
    agreedToLegal,
    setAgreedToLegal: setConsentOverride,
    requiresLegalConsent,
    missingConsent,
    ensureConsent,
  }
}
