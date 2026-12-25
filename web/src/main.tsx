import { useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import i18next from 'i18next'
import translation from './ja.json'
import { checkHealth } from './health'
import './style.css'

const t = await i18next.init({ lng: 'ja', resources: { ja: { translation } } })

function App() {
  const [status, setStatus] = useState<'pending' | 'online' | 'offline'>('pending')
  async function refresh() {
    setStatus('pending')
    setStatus(await checkHealth() ? 'online' : 'offline')
  }
  useEffect(() => { void refresh() }, [])

  return <main>
    <svg width="96" height="72" viewBox="0 0 16 12" aria-hidden="true">
      <path fill="#292445" d="M5 0h6v1h2v2h1v2h1v2h1v4h-2v1H2v-1H0V7h1V5h1V3h1V1h2z"/>
      <path fill="#71efd1" d="M5 1h6v1h1v2h1v2h1v2h1v2h-2v1H3v-1H1V8h1V6h1V4h1V2h1z"/>
      <path fill="#292445" d="M5 5h1v3H5zM10 5h1v3h-1zM7 8h2v1H7z"/>
      <path fill="white" d="M5 2h3v1H5z"/>
    </svg>
    <h1>dotopia</h1>
    <h2>{t('title')}</h2>
    <code>GET /api/health</code>
    <p role="status" className={status}>{t(status)}</p>
    <button disabled={status === 'pending'} onClick={refresh}>{t('retry')}</button>
  </main>
}

createRoot(document.getElementById('root')!).render(<App />)
