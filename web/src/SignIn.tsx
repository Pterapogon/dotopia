import { useEffect, useState, type FormEvent } from 'react'
import i18next from 'i18next'

export type User = { id: number, email: string }

export function SignIn({ login }: { login: (u: User) => void }) {
  const t = i18next.t.bind(i18next)
  const [register, setRegister] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [google, setGoogle] = useState(false)
  useEffect(() => {
    const reason = new URLSearchParams(location.search).get('login')
    if (reason === 'conflict' || reason === 'failed') {
      setError(reason === 'conflict' ? 'googleConflict' : 'googleFailed')
      history.replaceState(null, '', location.pathname)
    }
    fetch('/api/auth/providers')
      .then(async response => response.ok && (await response.json()).google === true)
      .then(setGoogle)
      .catch(() => setGoogle(false))
  }, [])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    setError('')
    setBusy(true)
    try {
      const response = await fetch('/api/auth/' + (register ? 'register' : 'login'), {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(Object.fromEntries(data)),
      })
      if (response.ok) login(await response.json())
      else if (response.status === 429) setError('slowDown')
      else if (response.status >= 500) setError('unavailable')
      else setError(register ? 'registrationFailed' : 'loginFailed')
    } catch {
      setError('unavailable')
    } finally {
      setBusy(false)
    }
  }

  return <section className="entry">
    <form onSubmit={submit}>
      <div className="window" aria-hidden="true"><div className="moon" /></div>
      <h2>{t(register ? 'newAccount' : 'welcome')}</h2>
      <label>{t('email')}
        <input name="email" type="email" required autoComplete="username" maxLength={254} />
      </label>
      <label>{t('password')}
        <input name="password" type="password" required autoComplete={register ? 'new-password' : 'current-password'} />
      </label>
      {register && <small>{t('passRule')}</small>}
      {error && <p role="alert">{t(error)}</p>}
      <button className="primary" disabled={busy}>{t(register ? 'create' : 'login')}</button>
      <button type="button" className="switch" disabled={busy} onClick={() => {
        setError('')
        setRegister(!register)
      }}>{t(register ? 'back' : 'newAccount')}</button>
      {google && !register &&
        <a className="google" href="/api/auth/google/start">{t('google')}</a>}
    </form>
  </section>
}
