import { Whiteboard } from './Whiteboard'
import { PlayerName } from './Roster'
import { lazy, Suspense, useEffect, useRef, useState } from 'react'
import type { Room } from 'livekit-client'
import i18next from 'i18next'
import type { SendVoice, Snapshot } from './presence'

const Camera = lazy(() => import('./Camera').then(module => ({ default: module.Camera })))

const numbers = (ids: number[]) => ids.map(id => '#' + id).join(' · ')

export function Voice({ state, listen }: { state: Snapshot, listen: SendVoice }) {
  const t = i18next.t.bind(i18next)
  const { self, grant, listening, private: call } = state
  const incoming = call?.pending.includes(self)
  const audio = grant && <Call camera={!!call} key={grant.room} token={grant.token} roomId={grant.room} listen={listen} />
  if (call) return <div className="voice private">
    <div role="status">
      <strong>{incoming ? t('privateIncoming', { host: call.host }) : t('privateTitle')}</strong>
      {incoming && <PlayerName player={state.players.find(p => p.id === call.host)!} />}
      <div>{t('privateJoined', { ids: numbers(call.joined) })}</div>
      {call.pending.length > 0 && <div>{t('privateWaiting', { ids: numbers(call.pending) })}</div>}
    </div>
    {grant && state.board && <Whiteboard key={"board-" + grant.room} room={grant.room} board={state.board} self={self} send={listen} />}
    {incoming ? <button onClick={() => listen({ action: 'accept', id: call.id })}>{t('privateAccept')}</button> : audio}
    <button onClick={() => listen({ action: 'leave', id: call.id })}>
      {t(incoming ? 'privateDecline' : call.host === self ? 'privateEnd' : 'privateLeave')}
    </button>
  </div>
  return <div className="voice">
    {listening && (audio || <span role="status">{t('waiting')}</span>)}
    <button onClick={() => listen(!listening)}>{t(listening ? 'leaveVoice' : 'enableVoice')}</button>
    {!listening && <Invite state={state} listen={listen} />}
  </div>
}

function Invite({ state, listen }: { state: Snapshot, listen: SendVoice }) {
  const t = i18next.t.bind(i18next)
  const dialog = useRef<HTMLDialogElement>(null)
  const peers = state.players.filter(p => p.id !== state.self).sort((a, b) => a.id - b.id)
  const [selected, setSelected] = useState<number[]>([])
  const targets = peers.filter(p => selected.includes(p.id)).map(p => p.id)
  return <>
    <button onClick={() => { setSelected([]); dialog.current?.showModal() }}>{t('privateTitle')}</button>
    {state.privateFailed && <span role="alert">{t('privateFailed')}</span>}
    <dialog className="spaces private-picker" ref={dialog} aria-label={t('privateTitle')}>
      <div className="row"><strong>{t('privateTitle')}</strong>
        <button onClick={() => dialog.current?.close()}>{t('close')}</button>
      </div>
      <p>{t('privateHint', { self: state.self })}</p>
      {!peers.length && <p>{t('privateEmpty')}</p>}
      <div className="rooms">
        {peers.map(player => <label key={player.id}>
          <input type="checkbox" checked={selected.includes(player.id)}
            onChange={e => setSelected(e.target.checked ? [...selected, player.id] : selected.filter(n => n !== player.id))} />
          <PlayerName player={player} />
        </label>)}
      </div>
      <button disabled={!targets.length} onClick={() => {
        dialog.current?.close()
        listen({ action: 'invite', targets })
      }}>{t('privateSend')}</button>
    </dialog>
  </>
}

function Call({ token, roomId, listen, camera }: { camera: boolean, token: string, roomId: string, listen: SendVoice }) {
  const current = useRef<Room | null>(null)
  const [status, setStatus] = useState<'joining' | 'joined' | 'failed'>('joining')
  const [muted, setMuted] = useState(true)
  const [busy, setBusy] = useState(false)
  const [blocked, setBlocked] = useState(false)
  const [micError, setMicError] = useState(false)
  useEffect(() => {
    let disposed = false
    const audio = new Set<HTMLMediaElement>()
    async function join() {
      const { Room, RoomEvent, Track, setLogLevel, LogLevel } = await import('livekit-client')
      if (disposed) return
      setLogLevel(LogLevel.silent)
      const room = new Room({ singlePeerConnection: false })
      current.current = room
      room.on(RoomEvent.TrackSubscribed, track => {
        if (disposed || track.kind !== Track.Kind.Audio) return
        const element = track.attach()
        audio.add(element)
        document.body.append(element)
      })
      room.on(RoomEvent.TrackUnsubscribed, track => {
        if (track.kind !== Track.Kind.Audio) return
        for (const element of track.detach()) {
          audio.delete(element)
          element.remove()
        }
      })
      room.on(RoomEvent.AudioPlaybackStatusChanged, () => setBlocked(!room.canPlaybackAudio))
      const report = (connected: boolean) => {
        if (!disposed) listen({ presence: { connectedRoom: connected ? roomId : '' } })
      }
      room.on(RoomEvent.Reconnecting, () => report(false))
      room.on(RoomEvent.Reconnected, () => report(true))
      room.on(RoomEvent.Disconnected, () => {
        report(false)
        if (!disposed) setStatus('failed')
      })
      await room.connect(`wss://${location.host}`, token)
      if (disposed) return void room.disconnect()
      report(true)
      setStatus('joined')
    }
    join().catch(() => {
      if (!disposed) setStatus('failed')
      void current.current?.disconnect()
    })
    return () => {
      disposed = true
      void current.current?.disconnect()
      current.current = null
      for (const element of audio) element.remove()
    }
  }, [token, roomId, listen])

  async function toggleMic() {
    const room = current.current
    if (!room) return
    setBusy(true)
    try {
      await room.localParticipant.setMicrophoneEnabled(muted)
      if (room !== current.current) {
        await room.disconnect()
        return
      }
      setMuted(!room.localParticipant.isMicrophoneEnabled)
      setMicError(false)
    } catch {
      if (muted) {
        setMicError(true)
      } else {
        // Never leave a failed mute attempt transmitting in the room.
        await room.disconnect()
        setStatus('failed')
      }
    } finally {
      setBusy(false)
    }
  }

  return <>
    <span role="status">{i18next.t(micError && status === 'joined' ? 'micError' : status)}</span>
    {camera && status === 'joined' && current.current &&
      <Suspense fallback={null}><Camera room={current.current} /></Suspense>}
    {blocked && status === 'joined' && <button onClick={() => void current.current?.startAudio().catch(() => setBlocked(true))}>{i18next.t('play')}</button>}
    {status === 'joined' && <button disabled={busy} onClick={toggleMic}>
      {i18next.t(muted ? 'unmute' : 'mute')}
    </button>}
  </>
}
