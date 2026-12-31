import { useState } from 'react'
import i18next from 'i18next'
import { request, validPeer, type Group, type Member } from './dm'
import type { Place } from './Spaces'

type ListProps = {
  self: number, groups: Group[], offices: Place[], choose: (id: number) => void, refresh: () => void
}

export function GroupList({ self, groups, offices, choose, refresh }: ListProps) {
  const t = i18next.t.bind(i18next)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(false)
  const [name, setName] = useState('')
  async function create(office: number) {
    if (busy || !office || !name.trim()) return
    setBusy(true)
    setError(false)
    try {
      const created = await (await request(self, 'groups', { office, name })).json()
      choose(created.id)
      setName('')
      refresh()
    } catch { setError(true) }
    finally { setBusy(false) }
  }
  return <>
    <p>{t('yourId', { id: self })}</p>
    {offices.length ? <form onSubmit={e => {
      e.preventDefault()
      void create(Number(new FormData(e.currentTarget).get('office')))
    }}>
      <label>{t('dmOffice')}<select name="office" required>
        {offices.map(o => <option key={o.id} value={o.id}>{o.name} (#{o.id})</option>)}
      </select></label>
      <label>{t('groupName')}<input maxLength={60} value={name} onChange={e => setName(e.target.value)} /></label>
      <button disabled={busy || !name.trim()}>{t('groupCreate')}</button>
    </form> : <p>{t('dmNoOffice')}</p>}
    {error && <p role="alert">{t('groupError')}</p>}
    <h3>{t('groupsBack')}</h3>
    {!groups.length && <p>{t('groupEmpty')}</p>}
    {groups.map(g => <button className="dm-thread" key={g.id} onClick={() => choose(g.id)}>
      <span><bdi>{g.name}</bdi> #{g.id}
        <small>{offices.find(o => o.id === g.office)?.name} (#{g.office})</small>
      </span>
      {g.unread > 0 && <strong>{t('dmUnread', { count: g.unread })}</strong>}
    </button>)}
  </>
}

type ParticipantsProps = {
  self: number, group: Group, members: Member[], refresh: () => void, back: () => void
}

export function Participants({ self, group, members, refresh, back }: ParticipantsProps) {
  const t = i18next.t.bind(i18next)
  const [id, setId] = useState('')
  const [busy, setBusy] = useState(false)
  const [failed, setFailed] = useState(false)
  const manager = members[0]?.id === self
  async function change(target: number, add: boolean) {
    if (busy) return
    const prompt = add ? 'groupAddPrompt' : target === self ? 'groupExitPrompt' : 'groupRemovePrompt'
    if (!window.confirm(t(prompt, { id: target, name: group.name }))) return
    setBusy(true)
    setFailed(false)
    try {
      await request(self, 'groups/' + group.id + '/members', { target, add })
      setId('')
      if (target === self) back()
      refresh()
    } catch { setFailed(true) }
    finally { setBusy(false) }
  }
  return <details className="group-people">
    <summary>{t('groupPeople', { count: members.length })}</summary>
    {members.map((p, index) => <div key={p.id} className="dm-row">
      <span><bdi>{p.name || t('unnamed')}</bdi> #{p.id}
        {index === 0 && <small>{t('groupManager')}</small>}
      </span>
      {(manager || p.id === self) && <button disabled={busy} onClick={() => void change(p.id, false)}>
        {t(p.id === self ? 'groupExit' : 'groupRemove')}
      </button>}
    </div>)}
    {manager && <form onSubmit={e => { e.preventDefault(); void change(Number(id), true) }}>
      <label>{t('groupTarget')}<input value={id} required inputMode="numeric" onChange={e => setId(e.target.value)} /></label>
      <button disabled={busy || !validPeer(id, self) || members.some(p => p.id === Number(id))}>{t('groupAdd')}</button>
    </form>}
    {failed && <p role="alert">{t('groupError')}</p>}
  </details>
}
