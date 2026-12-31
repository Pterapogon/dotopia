import { FileSender, FileDownload } from './Attachment'
import { GroupList, Participants } from './GroupList'
import { useEffect, useRef, useState } from 'react'
import i18next from 'i18next'
import { combine, mergePage, senderNames, type Group, request, validPeer, type Page, type Pair, type Thread } from './dm'
import type { Place } from './Spaces'
import './dm.css'

export function DirectMessages({ self }: { self: number }) {
  const t = i18next.t.bind(i18next)
  const dialog = useRef<HTMLDialogElement>(null)
  const [open, setOpen] = useState(false)
  const [groups, setGroups] = useState<Group[]>([])
  const [groupMode, setGroupMode] = useState(false)
  const [selection, setSelection] = useState<{ id: number, joined?: number }>()
  const [threads, setThreads] = useState<Thread[]>([])
  const [offices, setOffices] = useState<Place[]>([])
  const [pair, setPair] = useState<Pair>()
  const [peer, setPeer] = useState('')
  const [revision, setRevision] = useState(0)
  const [failed, setFailed] = useState(false)
  const refresh = () => setRevision(n => n + 1)

  useEffect(() => {
    let stopped = false
    let timer: number
    let socket: WebSocket
    let delay = 1000
    function connect() {
      socket = new WebSocket(`wss://${location.host}/api/dm/socket`)
      socket.onmessage = () => { delay = 1000; refresh() }
      socket.onclose = () => {
        if (!stopped) timer = window.setTimeout(connect, delay)
        delay = Math.min(delay * 2, 15000)
      }
    }
    connect()
    document.addEventListener('visibilitychange', refresh)
    return () => {
      stopped = true
      clearTimeout(timer)
      socket.close()
      document.removeEventListener('visibilitychange', refresh)
    }
  }, [])

  useEffect(() => {
    if (!open) return
    const timer = window.setInterval(refresh, 15000)
    return () => clearInterval(timer)
  }, [open])

  useEffect(() => {
    let active = true
    async function load() {
      try {
        const [inbox, memberships] = await Promise.all(['dm', 'groups'].map(async path =>
          (await request(self, path)).json()))
        if (!active) return
        setThreads(inbox)
        setGroups(memberships)
        setSelection(old => {
          if (!old) return
          const current = memberships.find((g: Group) => g.id === old.id)
          if (!current || (old.joined && current.joined !== old.joined)) return
          return { id: current.id, joined: current.joined }
        })
        if (open) {
          const response = await fetch('/api/offices')
          if (!response.ok) throw new Error()
          const locations = await response.json()
          if (active) setOffices(locations)
        }
        if (active) setFailed(false)
      } catch {
        if (active) { setFailed(true); setThreads([]); setGroups([]); setOffices([]) }
      }
    }
    void load()
    return () => { active = false }
  }, [self, revision, open])

  const unread = threads.reduce((sum, row) => sum + row.unread, 0)
  const officeName = (id: number) => (offices.find(o => o.id === id)?.name ?? '') + ' (#' + id + ')'
  const selected = groups.find(g => g.id === selection?.id && g.joined === selection.joined)
  function choose(id: number) {
    setSelection({ id, joined: groups.find(g => g.id === id)?.joined })
  }
  const unreadGroups = groups.reduce((sum, row) => sum + row.unread, 0)
  const title = t(groupMode ? 'groupChat' : 'dm')
  function launch(group: boolean, count: number) {
    return <button className="dm-open" onClick={() => {
      setGroupMode(group)
      setOpen(true)
      dialog.current?.showModal()
    }}>{t(group ? 'groupChat' : 'dm')} {count > 0 && <span aria-live="polite">{t('dmUnread', { count })}</span>}</button>
  }
  return <>
    {launch(false, unread)}
    {launch(true, unreadGroups)}
    <dialog className="dm" ref={dialog} aria-label={title} onClose={() => {
      setOpen(false); setPair(undefined); setPeer(''); setSelection(undefined)
    }}>
      <div className="dm-row"><strong>{title}</strong>
        <button onClick={() => dialog.current?.close()}>{t('close')}</button>
      </div>
      {open && !failed && groupMode && (selected ?
        <Conversation key={selected.joined} self={self} path={'groups/' + selected.id} group={selected}
          office={officeName(selected.office)} revision={revision} refresh={refresh} back={() => setSelection(undefined)} />
        : <GroupList self={self} groups={groups} offices={offices} choose={choose} refresh={refresh} />)}
      {failed ? <p role="alert">{t('dmFailed')}</p> : open && !groupMode && (pair ?
        <Conversation key={pair.office + '/' + pair.peer} self={self} path={'dm/' + pair.office + '/' + pair.peer} peer={pair.peer}
          office={officeName(pair.office)} revision={revision} refresh={refresh} back={() => setPair(undefined)} />
        : <>
          <p>{t('yourId', { id: self })}</p>
          {offices.length ? <form onSubmit={e => {
            e.preventDefault()
            const office = Number(new FormData(e.currentTarget).get('office'))
            if (validPeer(peer, self) && office) setPair({ office, peer: Number(peer) })
          }}>
            <label>{t('dmOffice')}<select name="office" required>
              {offices.map(o => <option key={o.id} value={o.id}>{o.name} (#{o.id})</option>)}
            </select></label>
            <label>{t('dmPeer')}<input value={peer} inputMode="numeric" required
              onChange={e => setPeer(e.target.value)} /></label>
            <button disabled={!validPeer(peer, self)}>{t('dmCheck')}</button>
          </form> : <p>{t('dmNoOffice')}</p>}
          <h3>{t('dmHistory')}</h3>
          {!threads.length && <p>{t('dmEmpty')}</p>}
          {threads.map(row => <button className="dm-thread" key={row.office + '/' + row.peer}
            onClick={() => setPair(row)}>
            <span><bdi>{row.name || t('unnamed')}</bdi> #{row.peer}
              <small>{officeName(row.office)}</small>
            </span>
            {row.unread > 0 && <strong>{t('dmUnread', { count: row.unread })}</strong>}
          </button>)}
        </>)}
    </dialog>
  </>
}

type ConversationProps = {
  self: number, path: string, peer?: number, group?: Group, office?: string, revision: number, refresh: () => void, back: () => void
}

function Conversation({ self, path, peer, group, office, revision, refresh, back }: ConversationProps) {
  const t = i18next.t.bind(i18next)
  const [page, setPage] = useState<Page>()
  const [body, setBody] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const list = useRef<HTMLDivElement>(null)
  const readThrough = useRef(0)
  const names = page && senderNames(page, peer)
  const latest = page?.messages.at(-1)?.id

  useEffect(() => {
    let active = true
    async function load() {
      try {
        const next: Page = await (await request(self, path)).json()
        if (!active) return
        if (next.joined !== group?.joined) { setPage(undefined); return }
        setPage(old => mergePage(old, next))
        setError('')
      } catch (err) {
        if (active) { setPage(undefined); setError((err as Error).message === 'dmDenied' ? 'dmDenied' : 'dmFailed') }
      }
    }
    void load()
    return () => { active = false }
  }, [self, path, revision])

  useEffect(() => {
    if (!latest || latest <= readThrough.current || document.hidden) return
    if (list.current) list.current.scrollTop = list.current.scrollHeight
    readThrough.current = latest
    void request(self, path + '/read', { through: latest }).catch(() => {
      if (readThrough.current === latest) readThrough.current = 0
      setError('dmFailed')
    })
  }, [latest, self, path, revision])

  function removed(id: number) {
    setPage(current => current && ({ ...current, messages: current.messages.map(m =>
      m.id === id ? { ...m, body: '', fileBytes: undefined, fileRemoved: true } : m) }))
    refresh()
  }

  async function older() {
    if (!page?.messages.length) return
    setBusy(true)
    try {
      const old: Page = await (await request(self, path + '?before=' + page.messages[0].id)).json()
      setPage(current => current && old.joined === current.joined ? { ...current, more: old.more, messages: combine(old.messages, current.messages) } : current)
    } catch { setError('dmFailed') }
    finally { setBusy(false) }
  }

  async function send() {
    if (!body.trim() || busy) return
    setBusy(true)
    try {
      await request(self, path, { body })
      setBody('')
      refresh()
    } catch { setError('dmFailed') }
    finally { setBusy(false) }
  }

  return <>
    <div className="dm-row">
      <button onClick={back}>{t(group ? 'groupsBack' : 'dmBack')}</button>
      <small>{office}</small>
    </div>
    {error && <p role="alert">{t(error)}</p>}
    {page && <>
      <h3><bdi>{page.name || t('unnamed')}</bdi> #{group?.id ?? peer}</h3>
      {group && page.members && <Participants self={self} group={group} members={page.members}
        refresh={refresh} back={back} />}
      <div ref={list} className="dm-log" role="log" aria-label={t('dmHistory')}>
        {page.more && <button disabled={busy} onClick={older}>{t('dmOlder')}</button>}
        {!page.messages.length && <p>{t(group ? 'groupFirst' : 'dmFirst')}</p>}
        {page.messages.map(m => <article key={m.id} className={m.sender === self ? 'mine' : ''}>
          <small>{m.sender === self ? t('yourself') : <>
            {names?.get(m.sender) && <><bdi>{names.get(m.sender)}</bdi>{' '}</>}#{m.sender}
          </>}　{new Date(m.sent).toLocaleString('ja-JP')}</small>
          {m.fileRemoved ? <small>{t('removedFile')}</small> : group && m.fileBytes
            ? <FileDownload self={self} path={path} message={m} removed={() => removed(m.id)} />
            : <div dir="auto">{m.body}</div>}
        </article>)}
      </div>
      {group && <FileSender self={self} path={path} refresh={refresh} />}
      <form onSubmit={e => { e.preventDefault(); void send() }}>
        <textarea aria-label={t('dmBody')} placeholder={t('dmBody')} value={body} readOnly={busy}
          onChange={e => setBody(e.target.value)} rows={3} />
        <div className="dm-row">
          <small>{[...body.trim()].length} / 500</small>
          <button disabled={!body.trim() || [...body.trim()].length > 500 || busy}>{t('dmSend')}</button>
        </div>
      </form>
    </>}
  </>
}
