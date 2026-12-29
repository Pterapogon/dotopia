import { useRef, useState } from 'react'
import i18next from 'i18next'
import { orderedPlayers, statuses, type Player, type SendVoice, type Snapshot } from './presence'

export function PlayerName({ player }: { player: Player }) {
  return <span className="player-name">
    <bdi>{player.displayName || i18next.t('unnamed')}</bdi> <small>#{player.id}</small>
    {player.guest && <em>{i18next.t('guestBadge')}</em>}
  </span>
}

export function Roster({ state, listen }: { state: Snapshot, listen: SendVoice }) {
  const t = i18next.t.bind(i18next)
  const dialog = useRef<HTMLDialogElement>(null)
  const [open, setOpen] = useState(false)
  const me = state.players.find(p => p.id === state.self)!
  const players = orderedPlayers(state)
  return <>
    <button className="roster-toggle" aria-haspopup="dialog" onClick={() => {
      setOpen(true)
      dialog.current?.showModal()
    }}>
      <span aria-live="polite">{t('present', { count: state.players.length })}</span>
      <span aria-hidden="true">▾</span>
    </button>
    <dialog ref={dialog} className="spaces roster" aria-label={t('roomPeople')} onClose={() => setOpen(false)}>
      {open && <>
        <div className="row"><strong>{t('roomPeople')}</strong>
          <button onClick={() => dialog.current?.close()}>{t('close')}</button>
        </div>
        {!me.guest && <Profile initial={me.displayName ?? ''} />}
        <div className="rooms" role="group" aria-label={t('myStatus')}>
          {statuses.map(status => <button key={status}
            aria-pressed={(me.availability ?? 'available') === status}
            onClick={() => listen({ presence: { availability: status } })}>
            {t(status)}
          </button>)}
        </div>
        <ul>{players.map(p => <li key={p.id}>
          <div>{p.hand && <strong className="raised">{t('handRaised')}</strong>}<PlayerName player={p} /> {p.id === state.self && <small>{t('yourself')}</small>}
            {p.talkingWith?.length ? <div className="talking">
              {t('talkingWith')} {p.talkingWith.map(id => '#' + id).join(' · ')}
            </div> : null}
          </div>
          <span className={'activity ' + (p.availability ?? 'available')}>{t(p.availability ?? 'available')}</span>
        </li>)}</ul>
      </>}
    </dialog>
  </>
}

function Profile({ initial }: { initial: string }) {
  const t = i18next.t.bind(i18next)
  const [name, setName] = useState(initial)
  const [result, setResult] = useState('')
  async function save() {
    setResult('savingName')
    try {
      const response = await fetch('/api/profile', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ displayName: name.trim() }),
      })
      if (!response.ok) throw new Error()
      setName((await response.json()).displayName)
      setResult('savedName')
    } catch { setResult('saveNameFailed') }
  }
  return <form onSubmit={e => { e.preventDefault(); void save() }}>
    <label htmlFor="profile-name">{t('displayName')}</label>
    <div className="row">
      <input id="profile-name" autoComplete="off" maxLength={60} value={name} disabled={result === 'savingName'}
        onChange={e => { setName(e.target.value); setResult('') }} />
      <button disabled={result === 'savingName'}>{t('saveName')}</button>
    </div>
    <p role="status">{t(result || 'nameScope')}</p>
  </form>
}
