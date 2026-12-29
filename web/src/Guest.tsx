import { Badges, Signals } from './Signals'
import { Roster } from './Roster'
import { useEffect, useRef, useState } from 'react'
import i18next from 'i18next'
import type { Place } from './Spaces'
import type { Snapshot, SendVoice } from './presence'
import { Voice } from './Voice'

type Visit = { status: 'pending' | 'approved' | 'rejected', rooms: Place[] }

export function Guest({ link }: { link: string }) {
  const t = i18next.t.bind(i18next)
  const [applying, setApplying] = useState(!!link)
  const [status, setStatus] = useState('checking')
  const [rooms, setRooms] = useState<Place[]>([])
  const [selected, select] = useState(0)
  const [busy, setBusy] = useState(false)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    if (applying) return
    let active = true
    let timer: number
    async function poll() {
      try {
        const response = await fetch('/api/guest/visit')
        if (!active) return
        if (response.status === 404) {
          setRooms([])
          setStatus('guestExpired')
          return
        }
        if (!response.ok) throw new Error()
        const visit: Visit = await response.json()
        if (!active) return
        setFailed(false)
        setRooms(visit.rooms)
        if (visit.status === 'rejected') {
          setStatus('guestRejected')
          return
        }
        setStatus(visit.status === 'approved' ? 'guestApproved' : 'guestPending')
      } catch {
        if (active) setFailed(true)
      }
      if (active) timer = window.setTimeout(poll, 3000)
    }
    void poll()
    return () => { active = false; clearTimeout(timer) }
  }, [applying])

  async function apply(name: string) {
    setBusy(true)
    try {
      const response = await fetch('/api/guest/apply', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, link }),
      })
      if (!response.ok) throw new Error()
      setFailed(false)
      history.replaceState(null, '', '/#guest')
      setApplying(false)
    } catch {
      setFailed(true)
    } finally {
      setBusy(false)
    }
  }
  const current = rooms.find(r => r.id === selected)
  if (current) return <GuestRoom key={current.id} place={current} leave={() => select(0)} />
  return <main>
    <header><h1>dotopia</h1><h2>{t('guestTitle')}</h2></header>
    <section className="entry">
      <form onSubmit={event => {
        event.preventDefault()
        const data = new FormData(event.currentTarget)
        if (applying && !busy) void apply(String(data.get('name')).trim())
        else if (!applying) select(Number(data.get('room')))
      }}>
        <div className="window" aria-hidden="true"><div className="moon" /></div>
        <h2 aria-live="polite">{t(applying ? 'guestTitle' : status)}</h2>
        {applying && <>
          <label>{t('displayName')}<input required name="name" maxLength={60} pattern=".*\S.*" /></label>
          <button className="primary" disabled={busy}>{t('applyGuest')}</button>
        </>}
        {rooms.length > 0 && <>
          <label>{t('guestDestination')}<select name="room">
            {rooms.map(room => <option key={room.id} value={room.id}>{room.name}</option>)}
          </select></label>
          <button className="primary">{t('enterGuest')}</button>
        </>}
        {failed && <p role="alert">{t(applying ? 'guestFailed' : 'guestRetry')}</p>}
      </form>
    </section>
  </main>
}

function GuestRoom({ place, leave }: { place: Place, leave: () => void }) {
  const t = i18next.t.bind(i18next)
  const parent = useRef<HTMLDivElement>(null)
  const [session, setSession] = useState<{ state: Snapshot, listen: SendVoice }>()
  useEffect(() => {
    let active = true
    let game: import('phaser').Game | undefined
    import('./office').then(({ mountOffice }) => {
      if (active && parent.current) game = mountOffice(parent.current, (state, listen) => {
        if (active) setSession(state ? { state, listen } : undefined)
      }, place.id, true)
    })
    return () => { active = false; game?.destroy(true) }
  }, [place.id])
  return <main>
    <header><h1>dotopia</h1><h2 title={place.name}>{place.name}</h2>
      {session ? <Roster {...session} /> : <span className="presence">{t('connecting')}</span>}
      <button onClick={leave}>{t('leaveGuest')}</button>
    </header>
    <section>
      <div className="map-frame">
        <div className="office" ref={parent} role="img" aria-label={place.name} />
        {session && <Badges state={session.state} />}
      </div>
    </section>
    <footer><kbd>←</kbd><kbd>↑</kbd><kbd>↓</kbd><kbd>→</kbd>{t('move')}
      {session && <Signals {...session} />}
      {session?.state.voiceAvailable && <Voice state={session.state} listen={session.listen} />}
    </footer>
  </main>
}
