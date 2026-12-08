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
import { useState, useEffect, useCallback } from 'react'

import type { TwoFAStatus } from '@/features/profile/types'
import { AuthOperationError } from '@/lib/secure-verification'

import { get2FAStatus } from '../api'

// ============================================================================
// Two-FA Hook
// ============================================================================

const DEFAULT_STATUS: TwoFAStatus = {
  enabled: false,
  locked: false,
  backup_codes_remaining: 0,
}

export function useTwoFA(enabled = true) {
  const [loading, setLoading] = useState(true)
  const [status, setStatus] = useState<TwoFAStatus>(DEFAULT_STATUS)
  const [error, setError] = useState<string>()

  const requestStatus = useCallback(async () => {
    try {
      return { status: await get2FAStatus() }
    } catch (error) {
      return { error: AuthOperationError.from(error).message }
    }
  }, [])

  const applyOutcome = useCallback(
    (outcome: Awaited<ReturnType<typeof requestStatus>>) => {
      if (outcome.status) {
        setStatus(outcome.status)
        setError(undefined)
      } else {
        setError(outcome.error)
      }
      setLoading(false)
    },
    []
  )

  const fetchStatus = useCallback(async () => {
    setLoading(true)
    setError(undefined)
    applyOutcome(await requestStatus())
  }, [applyOutcome, requestStatus])

  useEffect(() => {
    if (!enabled) return
    let cancelled = false
    void requestStatus().then((outcome) => {
      if (!cancelled) applyOutcome(outcome)
    })
    return () => {
      cancelled = true
    }
  }, [applyOutcome, enabled, requestStatus])

  return {
    status,
    loading,
    error,
    refetch: fetchStatus,
  }
}
