import { test, expect } from '@playwright/test'
import { signIn, staff, testPassword } from './session'

test.use({ trace: 'off' })

test('redirects signed-out visitors and restores a secure session after reload', async ({ page }) => {
  await page.goto('/users')
  await expect(page).toHaveURL(/\/login\?next=/)
  await expect(page.getByLabel('Email address')).toBeVisible()
  if (process.env.E2E_PRODUCTION === '1') {
    console.log('Preview login visible (ms)', await page.evaluate(() => Math.round(performance.now())))
  }
  await page.getByLabel('Email address').fill('browser-owner@example.com')
  await page.getByRole('button', { name: 'Send sign-in code' }).click()
  const field = page.getByLabel('6-digit verification code')
  await expect(field).toBeVisible()
  await field.fill('123')
  await page.reload()
  await expect(field).toBeFocused()
  await expect(field).toHaveValue('')
  await expect(page.getByRole('button', { name: /Resend in/ })).toBeDisabled()
  const mail = await page.request.get(process.env.E2E_MAILBOX!, { headers: { 'X-Test-Mailbox': testPassword } })
  expect(mail.ok()).toBeTruthy()
  await field.fill(await mail.text())
  await page.getByRole('button', { name: 'Verify and sign in' }).click()
  await expect(page).toHaveURL(/\/users$/)
  await expect(page.getByRole('heading', { name: 'Users & access' })).toBeVisible()
  await page.screenshot({ path: '/tmp/pwint-auth-users.png', fullPage: true })
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Users & access' })).toBeVisible()
  expect(await page.evaluate(() => localStorage.length)).toBe(0)
  expect(await page.evaluate(() => document.cookie)).not.toContain('pwint_session')
  await page.getByRole('button', { name: 'Sign out' }).click()
  await expect(page.getByRole('heading', { name: 'Sign in to your workspace' })).toBeVisible()
  expect((await page.request.get('/api/v1/auth/me')).status()).toBe(401)
  await page.goto('/users')
  await expect(page).toHaveURL(/\/login/)
})

test('rejects incorrect credentials', async ({ page }) => {
  await page.goto('/login')
  const response = await page.request.post('/api/v1/auth/login', {
    headers: { Origin: process.env.E2E_BASE_URL!, 'X-Pwint-Thit-Request': '1' },
    data: { username: 'browser-owner', password: 'wrong password' },
  })
  expect(response.status()).toBe(401)
  expect((await page.request.get('/api/v1/auth/me')).status()).toBe(401)
})

test('staff cannot access restricted pages or APIs', async ({ page }) => {
  await signIn(page, staff)
  await expect(page.getByRole('link', { name: 'Users & access' })).not.toBeVisible()
  await page.goto('/users')
  await expect(page.getByRole('heading', { name: 'Access restricted' })).toBeVisible()
  expect((await page.request.get('/api/v1/users')).status()).toBe(403)
  expect((await page.request.get('/api/v1/permissions')).status()).toBe(403)
})

test('owner creates staff and grants then revokes access', async ({ page, browser }) => {
  await signIn(page)
  await page.goto('/users')
  await page.getByRole('button', { name: 'New staff account' }).click()
  const name = `staff-${Date.now()}`
  const display = `O'Neil <em>Operator</em> ${name}`
  await page.getByLabel('Display name', { exact: true }).fill(display)
  await page.getByLabel('Username', { exact: true }).fill(name)
  await page.getByLabel('Email address').fill(name + '@example.com')
  await page.getByLabel('Initial password', { exact: true }).fill(testPassword)
  await page.getByRole('button', { name: 'Create Staff Admin' }).click()
  await expect(page.getByText('Staff account created.')).toBeVisible()
  // The seeded staff list spans multiple pages. Find the exact new account.
  await page.getByRole('searchbox', { name: 'Search users' }).fill(name)
  await expect(page.getByText(display, { exact: true }).first()).toBeVisible()
  await page.getByRole('button', { name: `Manage permissions for ${name}` }).click()
  const editor = page.getByRole('dialog', { name: `Permissions for ${name}` })
  await editor.getByRole('checkbox', { name: /^users.manage/ }).check()
  await editor.getByRole('button', { name: 'Save permissions' }).click()
  await page.getByRole('button', { name: 'Apply permissions' }).click()
  await expect(page.getByRole('dialog', { name: 'Update staff access?' })).not.toBeVisible()
  await expect(editor).not.toBeVisible()
  const context = await browser.newContext({ baseURL: process.env.E2E_BASE_URL })
  try {
    const other = await context.newPage()
    await signIn(other, name)
    await expect(other.getByRole('region', { name: 'Administration', exact: true }).getByRole('link', { name: 'Users & access', exact: true })).toBeVisible()
    expect((await other.request.get('/api/v1/users')).status()).toBe(200)
    await page.getByRole('button', { name: `Manage permissions for ${name}` }).click()
    await editor.getByRole('checkbox', { name: /^users.manage/ }).uncheck()
    await editor.getByRole('button', { name: 'Save permissions' }).click()
    await page.getByRole('button', { name: 'Apply permissions' }).click()
    // The drawer is aria-hidden while confirmation is open; wait for the saving dialog to close.
    await expect(page.getByRole('dialog', { name: 'Update staff access?' })).not.toBeVisible()
    await expect(editor).not.toBeVisible()
    expect((await other.request.get('/api/v1/users')).status()).toBe(403)
    await other.goto('/users')
    await expect(other.getByRole('heading', { name: 'Access restricted' })).toBeVisible()
  } finally { await context.close() }
})

test('login fits a mobile screen', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 812 })
  await page.goto('/login')
  await expect(page.getByRole('button', { name: 'Send sign-in code', exact: true })).toBeVisible()
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
  await page.screenshot({ path: '/tmp/pwint-auth-login.png', fullPage: true })
})
