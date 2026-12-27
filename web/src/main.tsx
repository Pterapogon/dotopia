import { useEffect, useState, useRef } from 'react'
import { createRoot } from 'react-dom/client'
import i18next from 'i18next'
import translation from './ja.json'
import { checkHealth } from './health'
import './style.css'
import { Voice } from './Voice'
import type { Snapshot } from './presence'

const t = await i18next.init({ lng: 'ja', resources: { ja: { translation } } })

function App() {
  const [status, setStatus] = useState<'pending' | 'online' | 'offline'>('pending')
  async function refresh() {
    setStatus('pending')
    setStatus(await checkHealth() ? 'online' : 'offline')
  }
  useEffect(() => { void refresh() }, [])

  const [count, setCount] = useState<number | null>(null)
  const [voice, setVoice] = useState<{ state: Snapshot, listen: (on: boolean) => void }>()
  const room = useRef<HTMLDivElement>(null)
  useEffect(() => {
    let game: import('phaser').Game | undefined
    let active = true
    import('./office').then(({ mountOffice }) => {
      if (active && room.current) game = mountOffice(room.current, (state, listen) => {
        if (!active) return
        setCount(state?.players.length ?? 0)
        setVoice(state?.voiceAvailable ? { state, listen } : undefined)
      })
    })
    return () => {
      active = false
      game?.destroy(true)
    }
  }, [])

  return <main>
    <header>
      <svg width="40" height="30" viewBox="0 0 16 12" aria-hidden="true">
        <path fill="#292445" d="M5 0h6v1h2v2h1v2h1v2h1v4h-2v1H2v-1H0V7h1V5h1V3h1V1h2z"/>
        <path fill="#71efd1" d="M5 1h6v1h1v2h1v2h1v2h1v2h-2v1H3v-1H1V8h1V6h1V4h1V2h1z"/>
        <path fill="#292445" d="M5 5h1v3H5zM10 5h1v3h-1zM7 8h2v1H7z"/>
        <path fill="white" d="M5 2h3v1H5z"/>
      </svg>
      <h1>dotopia</h1>
      <h2>{t('room')}</h2>
      <span aria-live="polite" className="presence">
        {count === null ? t('connecting') : count ? t('present', { count }) : t('reconnecting')}
      </span>
      <button disabled={status === 'pending'} onClick={refresh} title={t('retry')}>
        <span role="status" className={status}>{t(status)}</span>
        <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.6" aria-hidden="true">
          <path d="M14 2v5H9M14 7a6 6 0 1 0-1 5"/>
        </svg>
      </button>
    </header>
    <section>
      <div ref={room} className="office" role="img" aria-label={t('room')} />
    </section>
    <footer><kbd>←</kbd><kbd>↑</kbd><kbd>↓</kbd><kbd>→</kbd>{t('move')}
      {voice && <Voice key={voice.state.self} grant={voice.state.grant} listen={voice.listen} />}
    </footer>
  </main>
}

createRoot(document.getElementById('root')!).render(<App />)
