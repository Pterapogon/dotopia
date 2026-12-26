import { useEffect, useRef, useState } from 'react'
import type { Room } from 'livekit-client'
import i18next from 'i18next'
import type { Grant } from './presence'

export function Voice({ grant, listen }: { grant?: Grant, listen: (on: boolean) => void }) {
  const [enabled, setEnabled] = useState(false)
  function toggle() {
    listen(!enabled)
    setEnabled(!enabled)
  }
  return <div className="voice">
    {enabled && (grant ? <Call key={grant.room} token={grant.token} /> :
      <span role="status">{i18next.t('waiting')}</span>)}
    <button onClick={toggle}>{i18next.t(enabled ? 'leaveVoice' : 'enableVoice')}</button>
  </div>
}

function Call({ token }: { token: string }) {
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
        for (const element of track.detach()) {
          audio.delete(element)
          element.remove()
        }
      })
      room.on(RoomEvent.AudioPlaybackStatusChanged, () => setBlocked(!room.canPlaybackAudio))
      room.on(RoomEvent.Disconnected, () => {
        if (!disposed) setStatus('failed')
      })
      await room.connect(`wss://${location.host}`, token)
      if (disposed) return void room.disconnect()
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
  }, [token])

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
    {blocked && status === 'joined' && <button onClick={() => void current.current?.startAudio().catch(() => setBlocked(true))}>{i18next.t('play')}</button>}
    {status === 'joined' && <button disabled={busy} onClick={toggleMic}>
      {i18next.t(muted ? 'unmute' : 'mute')}
    </button>}
  </>
}
