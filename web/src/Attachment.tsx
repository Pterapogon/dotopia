import { useState } from 'react'
import i18next from 'i18next'
import { request } from './dm'
import type { Message } from './dm'

type Props = { self: number, path: string }

export function FileSender({ self, path, refresh }: Props & { refresh: () => void }) {
  const t = i18next.t.bind(i18next)
  const [file, setFile] = useState<File>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(false)
  const invalid = file && (!file.size || file.size > 1048576 || !/\.(txt|png|jpe?g|pdf)$/i.test(file.name))
  async function upload(form: HTMLFormElement) {
    if (!file || invalid || busy) return
    setBusy(true)
    setError(false)
    try {
      const response = await fetch('/api/' + path + '/files', {
        method: 'POST', body: file,
        headers: { 'Content-Type': 'application/octet-stream', 'X-Dotopia-User': String(self),
          'X-Dotopia-Filename': encodeURIComponent(file.name) },
      })
      if (!response.ok) throw new Error()
      form.reset()
      setFile(undefined)
      refresh()
    } catch { setError(true) }
    finally { setBusy(false) }
  }
  return <details className="attachment">
    <summary>{t('fileTitle')}</summary>
    <form onSubmit={e => { e.preventDefault(); void upload(e.currentTarget) }}>
      <small>{t('fileHint')}</small>
      <input disabled={busy} type="file" aria-label={t('fileSelect')} accept=".txt,.png,.jpg,.jpeg,.pdf"
        onChange={e => { setFile(e.target.files?.[0]); setError(false) }} />
      {invalid && <p role="alert">{t('fileInvalid')}</p>}
      {error && <p role="alert">{t('fileFailed')}</p>}
      <button disabled={!file || busy || invalid}>{t('fileSend')}</button>
    </form>
  </details>
}

export function FileDownload({ self, path, message, removed }: Props & { message: Message, removed: () => void }) {
  const [failed, setFailed] = useState(false)
  async function remove() {
    if (!window.confirm(i18next.t('removeConfirm', { name: message.body }))) return
    try {
      const result = await fetch('/api/' + path + '/files/' + message.id, {
        method: 'DELETE', headers: { 'X-Dotopia-User': String(self) },
      })
      if (!result.ok) throw new Error()
      removed()
    } catch { setFailed(true) }
  }
  async function save() {
    setFailed(false)
    try {
      const response = await request(self, path + '/files/' + message.id)
      const blob = await response.blob()
      if (blob.size !== message.fileBytes) throw new Error()
      const link = document.createElement('a')
      link.href = URL.createObjectURL(blob)
      link.download = message.body
      link.click()
      setTimeout(() => URL.revokeObjectURL(link.href), 30000)
    } catch { setFailed(true) }
  }
  return <>
    <button className="file-save" onClick={save}>
      <bdi>{message.body}</bdi>（{message.fileBytes} B）{i18next.t('fileSave')}
    </button>
    {message.sender === self && <button onClick={remove}>{i18next.t('removeFile')}</button>}
    {failed && <p role="alert">{i18next.t('fileFailed')}</p>}
  </>
}
