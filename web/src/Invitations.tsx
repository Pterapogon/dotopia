import { useEffect, useState } from 'react'
import i18next from 'i18next'
import type { Office } from './Spaces'

type Application = { id: number, name: string, office: string, floor: string, room: string }

export function Invitations({ offices, back }: { offices: Office[], back: () => void }) {
  const t = i18next.t.bind(i18next)
  const [scope, setScope] = useState('')
  const [link, setLink] = useState('')
  const [pending, setPending] = useState<Application[]>([])
  const [failed, setFailed] = useState(false)
  const [busy, setBusy] = useState(false)
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    let active = true
    let timer: number
    async function poll() {
      try {
        const response = await fetch('/api/invitations/pending')
        if (!response.ok) throw new Error()
        const rows = await response.json()
        if (active) setPending(rows)
      } catch {
        if (active) setFailed(true)
      } finally {
        if (active) timer = window.setTimeout(poll, 3000)
      }
    }
    void poll()
    return () => { active = false; clearTimeout(timer) }
  }, [])

  async function post(path: string, body: object, id?: number) {
    setBusy(true)
    setFailed(false)
    try {
      const response = await fetch('/api/invitations' + path, {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
      })
      if (!response.ok) throw new Error()
      if (id) setPending(rows => rows.filter(row => row.id !== id))
      else {
        setLink((await response.json()).url)
        setCopied(false)
      }
    } catch {
      setFailed(true)
    } finally {
      setBusy(false)
    }
  }

  return <>
    <div className="row"><strong>{t('invitations')}</strong><button onClick={back}>{t('backToSpaces')}</button></div>
    <label>{t('inviteScope')}
      <select disabled={busy} value={scope} onChange={e => { setScope(e.target.value); setLink('') }}>
        <option value="">{t('chooseScope')}</option>
        {offices.filter(o => ['owner', 'admin'].includes(o.role)).map(o =>
          <optgroup key={o.id} label={o.name}>
            <option value={JSON.stringify({ office: o.id })}>{o.name} / {t('wholeOffice')}</option>
            {o.floors.flatMap(f => [
              <option key={'f'+f.id} value={JSON.stringify({ office: o.id, floor: f.id })}>
                {o.name} / {f.name} / {t('wholeFloor')}
              </option>,
              ...f.rooms.map(r => <option key={'r'+r.id} value={JSON.stringify({ office: o.id, floor: f.id, room: r.id })}>
                {o.name} / {f.name} / {r.name}
              </option>),
            ])}
          </optgroup>)}
      </select>
    </label>
    <p>{t('inviteNote')}</p>
    {link ? <div className="row">
      <input aria-label={t('inviteLink')} value={link} readOnly onFocus={e => e.target.select()} />
      <button onClick={async () => {
        try { await navigator.clipboard.writeText(link); setCopied(true) }
        catch { setFailed(true) }
      }}>{t(copied ? 'copied' : 'copyLink')}</button>
      <button onClick={() => setLink('')}>{t('hideLink')}</button>
    </div> : <button disabled={busy || !scope} onClick={() => void post('', JSON.parse(scope))}>{t('issueLink')}</button>}
    {failed && <p role="alert">{t('inviteFailed')}</p>}
    <h3>{t('pendingTitle')}</h3>
    <p>{t('checkGuest')}</p>
    {!pending.length && <p>{t('noApplications')}</p>}
    {pending.map(row => <article key={row.id}>
      <p>{[row.office, row.floor, row.room].filter(Boolean).join(' / ')}</p>
      <div className="row"><strong><bdi>{row.name}</bdi></strong>
        { [false, true].map(approve => <button key={String(approve)} disabled={busy}
          onClick={() => void post('/'+row.id+'/decision', { approve }, row.id)}>
          {t(approve ? 'approveGuest' : 'rejectGuest')}
        </button>) }
      </div>
    </article>)}
  </>
}
