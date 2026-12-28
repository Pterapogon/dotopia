import { useEffect, useState } from 'react'
import i18next from 'i18next'
import type { Place } from './Spaces'

export function Admins({ office, back }: { office: Place, back: () => void }) {
  const t = i18next.t.bind(i18next)
  const [admins, setAdmins] = useState<number[]>()
  const [target, setTarget] = useState('')
  const [busy, setBusy] = useState(false)
  const [failed, setFailed] = useState(false)
  const path = '/api/offices/' + office.id + '/admins'

  async function refresh(method?: 'PUT' | 'DELETE', id?: number) {
    setBusy(true)
    setFailed(false)
    try {
      if (method && id) {
        const key = method === 'PUT' ? 'confirmAdd' : 'confirmRemove'
        if (!window.confirm(t(key, { id, office: office.name }))) return
        const response = await fetch(path + '/' + id, { method })
        if (!response.ok) throw new Error()
        setTarget('')
      }
      const response = await fetch(path)
      if (!response.ok) throw new Error()
      setAdmins(await response.json())
    } catch {
      setFailed(true)
    } finally {
      setBusy(false)
    }
  }

  useEffect(() => { void refresh() }, [])
  return <>
    <div className="row"><strong>{office.name}</strong><button onClick={back}>{t('backToSpaces')}</button></div>
    <p>{t('adminScope')}</p>
    {failed && <p role="alert">{t('adminFailed')}</p>}
    {admins && <>
      <form onSubmit={event => {
        event.preventDefault()
        if (!busy && Number.isSafeInteger(Number(target))) void refresh('PUT', Number(target))
      }}>
        <label>{t('adminId')}
          <input required inputMode="numeric" pattern="[1-9][0-9]*" value={target}
            onChange={event => setTarget(event.target.value)} />
        </label>
        <div className="row"><button disabled={busy || !target || !Number.isSafeInteger(Number(target))}>{t('addAdmin')}</button></div>
      </form>
      {admins.map(id => <div key={id} className="row">
        <span>{t('memberId', { id })}</span>
        <button disabled={busy} onClick={() => void refresh('DELETE', id)}>{t('removeAdmin')}</button>
      </div>)}
    </>}
  </>
}
