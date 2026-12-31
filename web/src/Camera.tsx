import { useEffect, useRef, useState } from 'react'
import { createLocalVideoTrack, RoomEvent, Track, type Room, type LocalVideoTrack } from 'livekit-client'
import i18next from 'i18next'

function Tile({ track, label }: { track: Track, label: string }) {
  const video = useRef<HTMLVideoElement>(null)
  useEffect(() => {
    const element = video.current!
    track.attach(element)
    return () => { track.detach(element) }
  }, [track])
  return <figure>
    <video autoPlay playsInline muted ref={video} aria-label={label} />
    <figcaption>{label}</figcaption>
  </figure>
}

export function Camera({ room }: { room: Room }) {
  const active = useRef<Room | null>(null)
  const local = useRef<LocalVideoTrack | undefined>(undefined)
  const [preview, setPreview] = useState<LocalVideoTrack>()
  const [peers, setPeers] = useState<{ id: string, track: Track }[]>([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(false)

  useEffect(() => {
    active.current = room
    function update() {
      setPeers([...room.remoteParticipants.values()].flatMap(peer => {
        const publication = peer.getTrackPublication(Track.Source.Camera)
        return publication?.track && !publication.isMuted ? [{ id: peer.identity, track: publication.track }] : []
      }))
    }
    const remove = (track: Track) => setPeers(old => old.filter(peer => peer.track !== track))
    room.on(RoomEvent.TrackUnsubscribed, remove)
    const events = [RoomEvent.TrackSubscribed, RoomEvent.TrackUnpublished, RoomEvent.TrackMuted,
      RoomEvent.TrackUnmuted, RoomEvent.ParticipantDisconnected]
    for (const event of events) room.on(event, update)
    update()
    return () => {
      active.current = null
      room.off(RoomEvent.TrackUnsubscribed, remove)
      local.current?.stop()
      for (const event of events) room.off(event, update)
    }
  }, [room])

  async function stop(track: LocalVideoTrack) {
    if (local.current !== track) return
    local.current = undefined
    setPreview(undefined)
    track.stop()
    try { await room.localParticipant.unpublishTrack(track) }
    catch { await room.disconnect() }
  }

  async function toggle() {
    if (busy) return
    setBusy(true)
    setError(false)
    try {
      if (local.current) return await stop(local.current)
      const track = await createLocalVideoTrack({ resolution: { width: 640, height: 360 } })
      // The permission prompt can outlive the call.
      if (active.current !== room) return track.stop()
      local.current = track
      track.once('ended', () => void stop(track))
      await room.localParticipant.publishTrack(track, { source: Track.Source.Camera })
      if (active.current === room && local.current === track) setPreview(track)
    } catch {
      if (local.current) await stop(local.current)
      setError(true)
    } finally { setBusy(false) }
  }

  return <>
    <button disabled={busy} onClick={toggle} aria-pressed={!!preview}>
      {i18next.t(preview ? 'cameraOff' : 'cameraOn')}
    </button>
    {error && <span role="alert">{i18next.t('cameraError')}</span>}
    {(preview || peers.length > 0) && <div className="camera-strip">
      {preview && <Tile track={preview} label={i18next.t('yourself')} />}
      {peers.map(peer => <Tile key={peer.id} track={peer.track} label={'#' + peer.id} />)}
    </div>}
  </>
}
