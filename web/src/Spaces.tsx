import { Invitations } from './Invitations'
import { Admins } from './Admins'
import { useRef, useState } from 'react'
import i18next from 'i18next'

export type Place = { id: number, name: string }
type Floor = Place & { rooms: Place[] }
export type Office = Place & { role: string, floors: Floor[] }

export function Spaces({ userId, current, enter }: { userId: number, current: number, enter: (place: Place) => void }) {
  const t = i18next.t.bind(i18next)
  const dialog = useRef<HTMLDialogElement>(null)
  const [list, setList] = useState<Office[]>([])
  const [inviting, setInviting] = useState(false)
  const [adminOffice, setAdminOffice] = useState<Office>()
  const [form, setForm] = useState<{ label: string, path: string }>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function refresh(name?: string) {
    setBusy(true)
    setError('')
    try {
      if (form && name) {
        const response = await fetch(form.path, {
          method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ name }),
        })
        if (!response.ok) throw new Error()
        setForm(undefined)
      }
      const response = await fetch('/api/offices')
      if (!response.ok) throw new Error()
      setList(await response.json())
    } catch {
      setError('spacesFailed')
    } finally {
      setBusy(false)
    }
  }

  function add(label: string, path: string) {
    return <button disabled={busy} onClick={() => setForm({ label, path })}>{t(label)}</button>
  }
  function room(place: Place, path = '') {
    return <button key={place.id} aria-current={place.id === current} onClick={() => {
      dialog.current?.close()
      if (current !== place.id) enter({ ...place, name: path + place.name })
    }}>{place.name}</button>
  }

  return <>
    <button className="picker" onClick={() => {
      setForm(undefined)
      setAdminOffice(undefined)
      dialog.current?.showModal()
      void refresh()
    }}>{t('spaces')}</button>
    <dialog className="spaces" onClose={() => setInviting(false)} ref={dialog} aria-label={t('spaces')}>
      <div className="row"><strong>{t('spaces')}</strong>
        <button onClick={() => dialog.current?.close()}>{t('close')}</button>
      </div>
      {error && <p role="alert">{t(error)}</p>}
      <p>{t('yourId', { id: userId })}</p>
      {inviting ? <Invitations offices={list} back={() => setInviting(false)} /> : adminOffice ? <Admins office={adminOffice} back={() => setAdminOffice(undefined)} /> : form ? <form onSubmit={event => {
        event.preventDefault()
        const name = String(new FormData(event.currentTarget).get('name')).trim()
        if (name && !busy) void refresh(name)
      }}>
        <label>{t(form.label)}<input name="name" required autoFocus maxLength={60} pattern=".*\S.*" /></label>
        <div className="row">
          <button type="button" disabled={busy} onClick={() => setForm(undefined)}>{t('cancel')}</button>
          <button disabled={busy}>{t('saveSpace')}</button>
        </div>
      </form> : <>
        <div className="row">{room({ id: 0, name: t('room') })}{add('addOffice', '/api/offices')}</div>
        <button disabled={busy} onClick={() => setInviting(true)}>{t('invitations')}</button>
        {list.map(o => {
          const floors = '/api/offices/' + o.id + '/floors'
          const edit = o.role === 'owner' || o.role === 'admin'
          return <article key={o.id}>
            <div className="row"><strong>{o.name}</strong>
              {o.role === 'owner' && <button onClick={() => setAdminOffice(o)}>{t('manageAdmins')}</button>}
              {edit && add('addFloor', floors)}</div>
            {o.floors.map(f => <div className="floor" key={f.id}>
              <div className="row"><b>{f.name}</b>{edit && add('addRoom', floors + '/' + f.id + '/rooms')}</div>
              <div className="rooms">{f.rooms.map(r => room(r, o.name + ' / ' + f.name + ' / '))}</div>
            </div>)}
          </article>
        })}
      </>}
    </dialog>
  </>
}
