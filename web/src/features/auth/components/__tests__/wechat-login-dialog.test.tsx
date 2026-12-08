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
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { afterEach, expect, test, vi } from 'vitest'

import { WeChatLoginDialog } from '../wechat-login-dialog'

afterEach(() => {
  cleanup()
})

function renderDialog(
  overrides: Partial<React.ComponentProps<typeof WeChatLoginDialog>> = {}
) {
  const onConfirm = vi.fn()
  const onChange = vi.fn()

  function Harness() {
    const [code, setCode] = useState('')
    return (
      <WeChatLoginDialog
        open
        onOpenChange={onChange}
        qrCodeUrl='https://example.com/qr.png'
        code={code}
        onCodeChange={setCode}
        submitting={false}
        confirmBlocked={false}
        onConfirm={onConfirm}
        {...overrides}
      />
    )
  }

  render(<Harness />)
  return { onConfirm, onChange }
}

test('when the verification code is empty, the confirm action stays disabled', () => {
  renderDialog()

  expect(
    screen.getByRole('img', { name: 'WeChat login QR code' })
  ).toBeVisible()
  expect(screen.getByRole('button', { name: 'Confirm' })).toBeDisabled()
})

test('when consent is missing, the confirm action stays disabled with a code', () => {
  renderDialog({ code: '123456', confirmBlocked: true })

  expect(screen.getByRole('button', { name: 'Confirm' })).toBeDisabled()
})

test('when a code is entered, the confirm action becomes available and confirms once', async () => {
  const user = userEvent.setup()
  const { onConfirm } = renderDialog()

  const confirm = screen.getByRole('button', { name: 'Confirm' })
  await user.type(screen.getByLabelText('Verification code'), '123456')

  expect(confirm).toBeEnabled()
  await user.click(confirm)
  expect(onConfirm).toHaveBeenCalledTimes(1)
})

test('when the dialog is dismissed, the parent is told to close it', async () => {
  const user = userEvent.setup()
  const { onChange } = renderDialog()

  await user.click(screen.getByRole('button', { name: 'Cancel' }))

  expect(onChange).toHaveBeenCalledWith(false)
})

test('when no QR code is configured, points the user at support instead', () => {
  renderDialog({ qrCodeUrl: '' })

  expect(
    screen.getByText('QR code is not configured. Please contact support.')
  ).toBeVisible()
})
