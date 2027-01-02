import { wearsOutfits, outfits, type Outfit, avatarFrame, hats, type Hat, expression, styles, hairColors, type HairColor, type HairStyle, inks, kinds, type AvatarKind } from './avatars'
import { memo, useRef, useState } from 'react'
import i18next from 'i18next'
import { pets, colors, palette, orderedPlayers, statuses, type AvatarColor, type Pet, type Pose, type Player, type SendVoice, type Snapshot } from './presence'

const Portrait = memo(function Portrait({ kind = 'slime', color = 'mint', hat = 'bare', outfit, hairStyle, hairColor, pose, reaction, size }: {
  reaction?: Player['reaction'], pose?: Pose, outfit?: Outfit, kind?: AvatarKind, color?: AvatarColor, hat?: Hat, hairStyle?: HairStyle, hairColor?: HairColor, size: number
}) {
  const paint = inks(palette[color], hairColor)
  return <svg viewBox="0 0 16 16" width={size} height={size} shapeRendering="crispEdges" aria-hidden="true">
    {avatarFrame(kind, pose ?? 'stand', hat, hairStyle, outfit, expression(reaction)).map((row, y) => [...row].map((pixel, x) =>
      pixel === '.' ? null : <rect key={x} x={x} y={y} width="1" height="1" fill={paint[pixel]} />))}
  </svg>
})

export function PlayerName({ player }: { player: Player }) {
  const { avatarKind: kind = 'slime', avatarColor: color = 'mint', hat, outfit, hairStyle, hairColor, pose } = player
  const details: string[] = [kind, color]
  if (wearsOutfits(kind)) details.push(hairStyle ?? 'short', hairColor ?? 'dark', outfit ?? 'shirt')
  if (hat && hat !== 'bare') details.push(hat)
  if (pose) details.push(pose)
  if (player.reaction) details.push(player.reaction)
  return <span className="player-name">
    <span className="portrait" role="img" aria-label={details.map(key => i18next.t(key)).join('、')}>
      <Portrait reaction={player.reaction} pose={pose} outfit={outfit} size={32} kind={kind} color={color} hat={hat} hairStyle={hairStyle} hairColor={hairColor} />
    </span>
    <bdi>{player.displayName || i18next.t('unnamed')}</bdi> <small>#{player.id}</small>
    {player.pet && <small>・{i18next.t(player.pet)}</small>}
    {player.guest && <em>{i18next.t('guestBadge')}</em>}
  </span>
}

export function Roster({ state, listen, userId }: { state: Snapshot, listen: SendVoice, userId?: number }) {
  const t = i18next.t.bind(i18next)
  const dialog = useRef<HTMLDialogElement>(null)
  const [open, setOpen] = useState(false)
  const me = state.players.find(p => p.id === state.self)!
  const players = orderedPlayers(state)
  const [saving, setSaving] = useState(false)
  const [failed, setFailed] = useState(false)
  async function choose(change: { outfit: Outfit } | { hairStyle: HairStyle } | { hairColor: HairColor } | { hat: Exclude<Hat, 'bare'> | 'none' } | { avatarKind: AvatarKind } | { avatarColor: AvatarColor } | { pet: Pet | 'none' }) {
    if (me.guest) return listen({ presence: change })
    if (saving || !userId) return
    setSaving(true)
    setFailed(false)
    try {
      const response = await fetch('/api/profile/avatar', {
        method: 'POST', body: JSON.stringify(change),
        headers: { 'Content-Type': 'application/json', 'X-Dotopia-User': String(userId) },
      })
      if (!response.ok) throw new Error()
      listen({ presence: change })
    } catch { setFailed(true) }
    finally { setSaving(false) }
  }
  return <>
    <button className="roster-toggle" aria-haspopup="dialog" onClick={() => {
      setOpen(true)
      dialog.current?.showModal()
    }}>
      <span aria-live="polite">{t('present', { count: state.players.length })}</span>
      <span aria-hidden="true">▾</span>
    </button>
    {!open && <Notices state={state} listen={listen} />}
    <dialog ref={dialog} className="spaces roster" aria-label={t('roomPeople')} onClose={() => setOpen(false)}>
      {open && <>
        <div className="row"><strong>{t('roomPeople')}</strong>
          <button onClick={() => dialog.current?.close()}>{t('close')}</button>
        </div>
        <Notices state={state} listen={listen} />
        {!me.guest && <Profile initial={me.displayName ?? ''} />}
        {failed && <p role="alert">{t('avatarFailed')}</p>}
        <details className="wardrobe">
          <summary>
            <Portrait size={32} kind={me.avatarKind} outfit={me.outfit} hat={me.hat} color={me.avatarColor}
              hairStyle={me.hairStyle} hairColor={me.hairColor} />
            {t('customizeAvatar')}
          </summary>
          <small role="status">{t(me.guest ? 'avatarGuest' : saving ? 'avatarSaving' : 'avatarScope')}</small>
          <div className="avatar-kinds" role="group" aria-label={t('avatarKind')}>
            {kinds.map(kind => <button key={kind} disabled={saving}
              aria-pressed={(me.avatarKind ?? 'slime') === kind} onClick={() => choose({ avatarKind: kind })}>
              <Portrait outfit={me.outfit} size={48} kind={kind} hat={me.hat} color={me.avatarColor} hairStyle={me.hairStyle} hairColor={me.hairColor} />{t(kind)}
            </button>)}
          </div>
          {wearsOutfits(me.avatarKind) && <>
            <div className="rooms" role="group" aria-label={t('hairStyle')}>
              <span>{t('hairStyle')}</span>
              {styles.map(style => <button key={style} disabled={saving} aria-pressed={(me.hairStyle ?? 'short') === style}
                onClick={() => choose({ hairStyle: style })}>{t(style)}</button>)}
            </div>
            <div className="rooms" role="group" aria-label={t('hairColor')}>
              <span>{t('hairColor')}</span>
              {hairColors.map(color => <button key={color} disabled={saving} aria-pressed={(me.hairColor ?? 'dark') === color}
                onClick={() => choose({ hairColor: color })}>{t(color)}</button>)}
            </div>
            <div className="rooms" role="group" aria-label={t('outfit')}>
              <span>{t('outfit')}</span>
              {outfits.map(outfit => <button key={outfit} disabled={saving} aria-pressed={(me.outfit ?? 'shirt') === outfit}
                onClick={() => choose({ outfit })}>{t(outfit)}</button>)}
            </div>
          </>}
          <div className="avatar-colors" role="group" aria-label={t(wearsOutfits(me.avatarKind) ? 'shirtColor' : 'avatarColor')}>
            <span>{t(wearsOutfits(me.avatarKind) ? 'shirtColor' : 'avatarColor')}</span>
            {colors.map(color => <button key={color} aria-pressed={(me.avatarColor ?? 'mint') === color}
              aria-label={t(color)} title={t(color)} style={{ background: palette[color][1] }}
              disabled={saving} onClick={() => choose({ avatarColor: color })}>
              {(me.avatarColor ?? 'mint') === color && '✓'}
            </button>)}
          </div>
          <div className="rooms" role="group" aria-label={t('headwear')}>
            <span>{t('headwear')}</span>
            {hats.map(hat => <button key={hat} aria-pressed={(me.hat ?? 'bare') === hat}
              disabled={saving} onClick={() => choose({ hat: hat === 'bare' ? 'none' : hat })}>{t(hat)}</button>)}
          </div>
          <div className="rooms" role="group" aria-label={t('pet')}>
            <span>{t('pet')}</span>
            {(['none', ...pets] as const).map(pet => <button key={pet} aria-pressed={(me.pet ?? 'none') === pet}
              disabled={saving} onClick={() => choose({ pet })}>{t(pet)}</button>)}
          </div>
        </details>
        <div className="rooms" role="group" aria-label={t('myStatus')}>
          {statuses.map(status => <button key={status}
            aria-pressed={(me.availability ?? 'available') === status}
            onClick={() => listen({ presence: { availability: status } })}>
            {t(status)}
          </button>)}
        </div>
        {state.receipt && <p role="status">{t(state.receipt.status === 'sent' ? 'knockSent' : 'knockUnavailable', { id: state.receipt.target })}</p>}
        <ul>{players.map(p => <li key={p.id}>
          <div>{p.hand && <strong className="raised">{t('handRaised')}</strong>}<PlayerName player={p} /> {p.id === state.self && <small>{t('yourself')}</small>}
            {p.talkingWith?.length ? <div className="talking">
              {t('talkingWith')} {p.talkingWith.map(id => '#' + id).join(' · ')}
            </div> : null}
          </div>
          <div className="peer-controls">
          <span className={'activity ' + (p.availability ?? 'available')}>{t(p.availability ?? 'available')}</span>
          {p.id !== state.self && <button disabled={!!state.receipt} aria-label={t('knockTarget', { id: p.id })}
            onClick={() => listen({ knock: { action: 'send', target: p.id } })}>{t('knock')}</button>}
          </div>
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

function Notices({ state, listen }: { state: Snapshot, listen: SendVoice }) {
  const t = i18next.t.bind(i18next)
  return <div className="notices" aria-live="polite">
    {state.knocks?.map(k => {
      const sender = state.players.find(p => p.id === k.from)!
      return <div key={k.id} className="notice-card">
        <strong>{t(k.confirmed ? 'knockReply' : 'knockIncoming')}</strong>
        <PlayerName player={sender} />
        <div className="peer-controls">
          {!k.confirmed && <button onClick={() => listen({ knock: { action: 'confirm', id: k.id } })}>
            {t('knockConfirm')}
          </button>}
          <button onClick={() => listen({ knock: { action: 'dismiss', id: k.id } })}>
            {t(k.confirmed ? 'dismissReply' : 'dismissKnock')}
          </button>
        </div>
      </div>
    })}
  </div>
}
