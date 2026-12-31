import { useEffect, useRef, useState } from 'react'
import { createLocalScreenTracks, createLocalVideoTrack, RoomEvent, Track, type Room, type LocalTrack } from 'livekit-client'
import i18next from 'i18next'

function Tile({ track, label, screen }: { track: Track, label: string, screen: boolean }) {
  const video = useRef<HTMLVideoElement>(null)
  useEffect(() => {
    const element = video.current!
    track.attach(element)
    return () => { track.detach(element) }
  }, [track])
  return <figure>
    <video autoPlay playsInline muted ref={video} aria-label={label} />
    <figcaption>{label}</figcaption>
    {screen && <button onClick={() => void video.current?.requestFullscreen().catch(() => {})}>
      {i18next.t('screenExpand')}
    </button>}
  </figure>
}

export function Camera({ room }: { room: Room }) {
  return <>
    <VideoSource room={room} screen={false} />
    <VideoSource room={room} screen />
  </>
}

async function captureScreen() {
  const [video, ...extra] = await createLocalScreenTracks({ audio: false })
  for (const track of extra) track.stop()
  return video
}

function VideoSource({ room, screen }: { room: Room, screen: boolean }) {
  const source = screen ? Track.Source.ScreenShare : Track.Source.Camera
  const active = useRef<Room | null>(null)
  const local = useRef<LocalTrack | undefined>(undefined)
  const [preview, setPreview] = useState<LocalTrack>()
  const [peers, setPeers] = useState<{ id: string, track: Track }[]>([])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(false)

  useEffect(() => {
    active.current = room
    function update() {
      setPeers([...room.remoteParticipants.values()].flatMap(peer => {
        const publication = peer.getTrackPublication(source)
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
  }, [room, source])

  async function stop(track: LocalTrack) {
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
      const track = screen ? await captureScreen() : await createLocalVideoTrack({ resolution: { width: 640, height: 360 } })
      // The permission prompt can outlive the call.
      if (active.current !== room) return track.stop()
      local.current = track
      track.once('ended', () => void stop(track))
      await room.localParticipant.publishTrack(track, { source })
      if (active.current === room && local.current === track) setPreview(track)
    } catch {
      if (local.current) await stop(local.current)
      setError(true)
    } finally { setBusy(false) }
  }

  return <>
    <button disabled={busy} onClick={toggle} aria-pressed={!!preview}>
      {i18next.t(screen ? (preview ? 'screenOff' : 'screenOn') : (preview ? 'cameraOff' : 'cameraOn'))}
    </button>
    {error && <span role="alert">{i18next.t(screen ? 'screenError' : 'cameraError')}</span>}
    {(preview || peers.length > 0) && <div className={screen ? "camera-strip screen-strip" : "camera-strip"}>
      {preview && <Tile screen={screen} track={preview} label={i18next.t(screen ? 'screenMine' : 'yourself')} />}
      {peers.map(peer => <Tile key={peer.id} screen={screen} track={peer.track}
        label={screen ? i18next.t('screenPeer', { id: peer.id }) : '#' + peer.id} />)}
    </div>}
  </>
}
