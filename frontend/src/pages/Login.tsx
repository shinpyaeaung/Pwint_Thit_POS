import { versionLabel } from '@/lib/app-version'
import { useEffect, useRef, useState, type FormEvent } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ArrowRight, Mail, RotateCw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { pagePermission } from '@/permissions'
import { requestJSON } from '@/services/api'

type OTPResponse = { message: string; challenge_id?: string; expires_at?: string; resend_after_seconds?: number }
function secondsUntil(now: number, value?: string) { return value ? Math.max(0, Math.ceil((Date.parse(value) - now) / 1000)) : 0 }
const otpStorageKey = 'pwint-thit-otp-login'
type Challenge = OTPResponse & { resendAt: string }
type PendingLogin = { email: string; challenge: Challenge }

function storedLogin(): PendingLogin | null {
  try {
    const saved = JSON.parse(sessionStorage.getItem(otpStorageKey) || 'null')
    if (typeof saved?.email !== 'string' || !saved.challenge?.challenge_id ||
        !Number.isFinite(Date.parse(saved.challenge.expires_at)) ||
        !Number.isFinite(Date.parse(saved.challenge.resendAt))) return null
    return saved
  } catch { return null }
}

function saveLogin(pending: PendingLogin | null) {
  try {
    if (pending) sessionStorage.setItem(otpStorageKey, JSON.stringify(pending))
    else sessionStorage.removeItem(otpStorageKey)
  } catch { /* Storage may be disabled. Keep the current form usable. */ }
}

async function sendCode(path: '/auth/request-otp' | '/auth/resend-otp', body: { email: string; challenge_id?: string }) {
  const data = await requestJSON<OTPResponse>(path, { method: 'POST', body: JSON.stringify(body) })
  return { data, receivedAt: Date.now() }
}

export default function Login() {
  const [initial] = useState(storedLogin)
  const [email, setEmail] = useState(initial?.email || '')
  const [challenge, setChallenge] = useState<Challenge | null>(initial?.challenge || null)
  const [otp, setOtp] = useState('')
  const [now, setNow] = useState(Date.now)
  const remaining = secondsUntil(now, challenge?.expires_at)
  const resendRemaining = secondsUntil(now, challenge?.resendAt)
  const client = useQueryClient()
  const otpRef = useRef<HTMLInputElement>(null)
  function received({ data, receivedAt }: Awaited<ReturnType<typeof sendCode>>) {
    setNow(receivedAt)
    const next = {
      ...challenge, ...data,
      resendAt: new Date(receivedAt + (data.resend_after_seconds ?? 60) * 1000).toISOString(),
    }
    saveLogin({ email, challenge: next })
    setChallenge(next)
    setOtp('')
    verify.reset()
  }
  const request = useMutation({
    mutationFn: () => sendCode('/auth/request-otp', { email }),
    onSuccess: received,
  })
  const verify = useMutation({
    mutationFn: () => requestJSON('/auth/verify-otp', { method: 'POST', body: JSON.stringify({ email, challenge_id: challenge?.challenge_id, otp }) }),
    onSuccess: async () => {
      saveLogin(null)
      await client.cancelQueries()
      client.clear()
      const next = new URLSearchParams(window.location.search).get('next')
      window.location.replace(next && pagePermission(next) !== undefined ? next : '/')
    },
  })
  const resend = useMutation({
    mutationFn: () => sendCode('/auth/resend-otp', { email, challenge_id: challenge?.challenge_id }),
    onSuccess: received,
  })
  useEffect(() => {
    if (!challenge) return
    otpRef.current?.focus()
    const timer = window.setInterval(() => setNow(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [challenge])
  function submitEmail(event: FormEvent) { event.preventDefault(); if (!request.isPending) request.mutate() }
  function submitOTP(event: FormEvent) { event.preventDefault(); if (otp.length === 6 && remaining > 0 && !verify.isPending && !resend.isPending) verify.mutate() }
  const error = request.error || verify.error || resend.error
  return <div className="grid min-h-dvh bg-surface lg:grid-cols-[1fr_1fr]">
    <aside className="hidden flex-col justify-between border-r bg-background p-12 lg:flex xl:p-16"><div className="flex items-center gap-3"><span aria-hidden="true" className="flex size-10 items-center justify-center border-b-4 border-brand-yellow bg-primary font-semibold text-white">PT</span><div><p className="text-sm font-semibold tracking-wide">PWINT THIT</p><p className="text-xs text-muted-foreground">Distribution management</p></div></div><div className="py-16"><p className="mb-5 text-xs font-semibold uppercase tracking-wide text-primary">Operations workspace</p><h1 className="max-w-md text-4xl font-semibold leading-tight tracking-tight">From supplier<br />to your customer.</h1><p className="mt-5 max-w-sm text-sm leading-6 text-muted-foreground">Purchasing, stock and sales in one connected workspace.</p><ol className="mt-10 max-w-sm divide-y border-y text-sm">{['Purchase & receive', 'Track stock & costs', 'Sell & reconcile'].map((label, i) => <li key={label} className="flex gap-5 py-4"><span className="text-xs tabular-nums text-muted-foreground">0{i + 1}</span>{label}</li>)}</ol></div><p className="text-xs text-muted-foreground">Pwint Thit Distribution · {versionLabel}</p></aside>
    <main className="flex items-center justify-center px-6 py-12 sm:px-12"><div className="w-full max-w-sm"><div className="mb-10 flex items-center gap-3 lg:hidden"><span aria-hidden="true" className="flex size-9 items-center justify-center border-b-4 border-brand-yellow bg-primary font-semibold text-white">PT</span><span className="text-sm font-semibold tracking-wide">PWINT THIT</span></div><p className="mb-3 text-xs font-medium text-muted-foreground">Your account</p><h2 className="text-2xl font-semibold tracking-tight">Sign in to your workspace</h2><p className="mt-2 text-sm leading-6 text-muted-foreground">We’ll send a one-time code to your registered email address.</p>
      {!challenge ? <form onSubmit={submitEmail} className="mt-7 space-y-5"><label className="block text-xs font-semibold">Email address<input className="field mt-2" autoComplete="email" name="email" type="email" required maxLength={254} value={email} onChange={e => setEmail(e.target.value)} autoFocus /></label>{error && <p role="alert" className="border-l-2 border-destructive bg-red-50 p-3 text-sm text-red-800">{error.message}</p>}<Button type="submit" disabled={request.isPending} className="h-10 w-full">{request.isPending ? 'Sending code…' : 'Send sign-in code'}<Mail size={16} /></Button></form> : <form onSubmit={submitOTP} className="mt-7 space-y-5"><p className="text-sm text-muted-foreground">Use the newest code sent to <strong className="font-medium text-foreground">{email}</strong>.</p><label className="block text-xs font-semibold">6-digit verification code<input ref={otpRef} className="field mt-2 text-center text-2xl tracking-[0.45em]" autoComplete="one-time-code" inputMode="numeric" pattern="[0-9]{6}" maxLength={6} value={otp} onChange={e => setOtp(e.target.value.replace(/\D/g, '').slice(0, 6))} onPaste={e => { e.preventDefault(); setOtp(e.clipboardData.getData('text').replace(/\D/g, '').slice(0, 6)) }} /></label><p className="text-xs text-muted-foreground">{remaining > 0 ? `Code expires in ${Math.floor(remaining / 60)}:${String(remaining % 60).padStart(2, '0')}` : 'This code has expired.'}</p>{error && <p role="alert" className="border-l-2 border-destructive bg-red-50 p-3 text-sm text-red-800">{error.message}</p>}<Button type="submit" disabled={otp.length !== 6 || verify.isPending || resend.isPending || remaining === 0} className="h-10 w-full">{verify.isPending ? 'Verifying…' : 'Verify and sign in'}<ArrowRight size={16} /></Button><div className="flex items-center justify-between text-xs"><button type="button" className="font-medium text-primary underline-offset-4 hover:underline" disabled={verify.isPending || resend.isPending || resendRemaining > 0} onClick={() => resend.mutate()}>{resend.isPending ? 'Sending…' : resendRemaining > 0 ? `Resend in ${resendRemaining}s` : 'Resend code'}<RotateCw size={13} className="ml-1 inline" /></button><button type="button" className="text-muted-foreground underline-offset-4 hover:underline" disabled={verify.isPending || resend.isPending} onClick={() => { saveLogin(null); setChallenge(null); setOtp(''); request.reset(); verify.reset(); resend.reset() }}>Use another email</button></div></form>}
      <p className="mt-8 border-t pt-5 text-xs leading-5 text-muted-foreground">Only active, registered users can sign in. Need access? Contact your Super Admin. · {versionLabel}</p></div></main>
  </div>
}
