import { expect, test } from '@playwright/test'
import { testPassword } from './session'

test.use({ trace: 'off', viewport: { width: 375, height: 812 }, hasTouch: true, isMobile: true })

test('mobile staff can reload, paste an OTP and retain only their assigned access', async ({ page, browserName }) => {
  const address = `mobile-${browserName}@example.com`
  await page.goto('/login')
  await page.getByLabel('Email address').fill(address)
  await page.getByRole('button', { name: 'Send sign-in code' }).click()
  const field = page.getByLabel('6-digit verification code')
  await expect(field).toBeVisible()
  await field.fill('12')
  await page.reload()
  await expect(field).toBeVisible()
  await expect(field).toHaveValue('')
  await expect(page.getByRole('button', { name: /Resend in/ })).toBeDisabled()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  const mail = await page.request.get(process.env.E2E_MAILBOX!, {
    params: { address }, headers: { 'X-Test-Mailbox': testPassword },
  })
  expect(mail.ok()).toBeTruthy()
  await field.evaluate((input, code) => {
    const data = new DataTransfer()
    data.setData('text/plain', code.slice(0, 3) + ' ' + code.slice(3))
    const event = new Event('paste', { bubbles: true, cancelable: true })
    Object.defineProperty(event, 'clipboardData', { value: data })
    input.dispatchEvent(event)
  }, await mail.text())
  await page.getByRole('button', { name: 'Verify and sign in' }).click()
  await expect(page).not.toHaveURL(/\/login/)
  expect(await page.evaluate(() => sessionStorage.getItem('pwint-thit-otp-login') === null)).toBe(true)
  expect((await page.request.get('/api/v1/auth/me')).status()).toBe(200)
  expect((await page.request.get('/api/v1/users')).status()).toBe(403)
})
