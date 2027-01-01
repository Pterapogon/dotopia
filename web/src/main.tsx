import { DirectMessages } from "./DirectMessages"
import { Badges, Signals } from './Signals'
import { Roster } from './Roster'
import { Guest } from "./Guest"
import { useEffect, useState, useRef } from 'react'
import { createRoot } from 'react-dom/client'
import i18next from 'i18next'
import translation from './ja.json'
import { checkHealth } from './health'
import './style.css'
import { SignIn, type User } from './SignIn'
import { Spaces, type Place } from './Spaces'
import { Voice } from './Voice'
import type { Snapshot, SendVoice } from './presence'

const t = await i18next.init({ lng: 'ja', resources: { ja: { translation } } })

async function hasRoom(id: number) {
  try {
    const response = await fetch('/api/offices')
    if (response.ok) {
      const offices: { floors: { rooms: Place[] }[] }[] = await response.json()
      return offices.some(o => o.floors.some(f => f.rooms.some(r => r.id === id)))
    }
  } catch { /* Network interruptions use the normal reconnect path. */ }
  return true
}

function App() {
  const [status, setStatus] = useState<'pending' | 'online' | 'offline'>('pending')
  async function refresh() {
    setStatus('pending')
    setStatus(await checkHealth() ? 'online' : 'offline')
  }
  useEffect(() => { void refresh() }, [])

  const [user, setUser] = useState<User | null>()
  const [error, setError] = useState('')
  async function identify() {
    try {
      const response = await fetch('/api/auth/me')
      if (response.status === 401) setUser(null)
      else if (response.ok) setUser(await response.json())
      else throw new Error()
      setError('')
    } catch {
      setError('unavailable')
    }
  }
  useEffect(() => { void identify() }, [])
  async function logout() {
    try {
      const response = await fetch('/api/auth/logout', { method: 'POST' })
      if (!response.ok) throw new Error()
      setUser(null)
      setSession(undefined)
      setCount(null)
      setError('')
    } catch {
      setError('logoutFailed')
    }
  }

  const [revoked, setRevoked] = useState(false)
  const [place, setPlace] = useState<Place>()
  const [count, setCount] = useState<number | null>(null)
  const [session, setSession] = useState<{ state: Snapshot, listen: SendVoice }>()
  const room = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!user) { setPlace(undefined); setRevoked(false); return }
    if (revoked) return
    let game: import('phaser').Game | undefined
    let active = true
    import('./office').then(({ mountOffice }) => {
      if (active && room.current) game = mountOffice(room.current, (state, listen) => {
        if (!active) return
        if (!state) {
          void identify()
          if (place?.id) void hasRoom(place.id).then(allowed => {
            if (active && !allowed) setRevoked(true)
          })
        }
        setCount(state?.players.length ?? 0)
        setSession(state ? { state, listen } : undefined)
      }, place?.id)
    })
    return () => {
      active = false
      game?.destroy(true)
    }
  }, [user?.id, place?.id, revoked])

  return <main>
    <header>
      <svg width="40" height="30" viewBox="0 0 16 12" aria-hidden="true">
        <path fill="#292445" d="M5 0h6v1h2v2h1v2h1v2h1v4h-2v1H2v-1H0V7h1V5h1V3h1V1h2z"/>
        <path fill="#71efd1" d="M5 1h6v1h1v2h1v2h1v2h1v2h-2v1H3v-1H1V8h1V6h1V4h1V2h1z"/>
        <path fill="#292445" d="M5 5h1v3H5zM10 5h1v3h-1zM7 8h2v1H7z"/>
        <path fill="white" d="M5 2h3v1H5z"/>
      </svg>
      <h1>dotopia</h1>
      {user && <>
      <Spaces userId={user.id} key={user.id} current={revoked ? -1 : place?.id ?? 0} enter={next => {
        setSession(undefined)
        setCount(null)
        setRevoked(false)
        setPlace(next)
      }} />
      <DirectMessages key={'dm-' + user.id} self={user.id} />
      <h2 title={place?.name}>{place?.name ?? t('room')}</h2>
      {session && !revoked ? <Roster {...session} userId={user.id} /> : <span aria-live="polite" className="presence">
        {revoked ? t('accessLost') : count === null ? t('connecting') : count ? t('present', { count }) : t('reconnecting')}
      </span>}
      </>}
      <button disabled={status === 'pending'} onClick={() => { void refresh(); void identify() }} title={t('retry')}>
        <span role="status" className={status}>{t(status)}</span>
        <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.6" aria-hidden="true">
          <path d="M14 2v5H9M14 7a6 6 0 1 0-1 5"/>
        </svg>
      </button>
      {user && <button className="logout" onClick={logout}>{t('logout')}</button>}
    </header>
    {error && <p className="notice" role="alert">{t(error)}</p>}
    {user === undefined ? <section>{!error && t('checking')}</section> :
      !user ? <SignIn login={setUser} /> : <>
    <section>
      <div className="map-frame">
        <div key={place?.id} ref={room} className="office" role="img" aria-label={place?.name ?? t('room')} />
        {session && <Badges state={session.state} />}
      </div>
    </section>
    <footer><kbd>←</kbd><kbd>↑</kbd><kbd>↓</kbd><kbd>→</kbd>{t('move')}
      {session && <Signals {...session} />}
      {session?.state.voiceAvailable && <Voice key={session.state.self} state={session.state} listen={session.listen} />}
    </footer>
    </>}
  </main>
}

const invited = location.hash.startsWith('#invite=')
const link = invited ? location.hash.slice('#invite='.length) : ''
window.addEventListener('hashchange', () => location.reload())
const root = createRoot(document.getElementById('root')!)
root.render(invited || location.hash === '#guest' ? <Guest link={link} /> : <App />)
