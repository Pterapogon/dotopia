import { outfits, type Outfit, styles, hairColors, type HairStyle, type HairColor, hats, type Hat, kinds, type AvatarKind } from './avatars.ts'
import type { Cell, directions } from './movement'

export const pets = ['cat', 'bunny'] as const
export type Pet = typeof pets[number]
export const poses = ['sit', 'sleep', 'dance'] as const
export type Pose = typeof poses[number]
export const colors = ['mint', 'sky', 'peach', 'grape', 'lemon'] as const
export type AvatarColor = typeof colors[number]
export const palette: Record<AvatarColor, [string, string]> = {
  mint: ['#47c5ac', '#74ffcd'], sky: ['#4596d2', '#7ce4ff'], peach: ['#dc6875', '#ffae9f'],
  grape: ['#935fdc', '#d8acff'], lemon: ['#e39735', '#ffe971'],
}
export const reactions = ['wave', 'clap', 'like', 'heart', 'laugh', 'surprise'] as const
export type Reaction = typeof reactions[number]
export const statuses = ['available', 'away', 'focus'] as const
export type Availability = typeof statuses[number]
export type Player = Cell & {
  outfit?: Outfit, hairStyle?: HairStyle, hairColor?: HairColor, hat?: Hat, avatarKind?: AvatarKind, pet?: Pet, pose?: Pose, avatarColor?: AvatarColor, hand?: number, reaction?: Reaction, id: number, displayName?: string, guest?: boolean, availability?: Availability, talkingWith?: number[]
}
export type Grant = { room: string, token: string }
export type PrivateCall = { id: number, host: number, joined: number[], pending: number[] }
type Knock = { action: 'send', target: number } | { action: 'confirm' | 'dismiss', id: number }
export type Drawing = { color: number, points: number[] }
export type Board = { revision: number, strokes: (Drawing & { author: number })[] }
type BoardEdit = { room: string } & ({ action: 'undo' } | ({ action: 'draw' } & Drawing))
export type VoiceAction = { board: BoardEdit } | boolean | { knock: Knock } | { presence: { outfit: Outfit } | { hairStyle: HairStyle } | { hairColor: HairColor } | { hat: Exclude<Hat, 'bare'> | 'none' } | { avatarKind: AvatarKind } | { pet: Pet | 'none' } | { pose: Pose | 'stand' } | { avatarColor: AvatarColor } | { raise: boolean } | { reaction: Reaction } | { availability: Availability } | { connectedRoom: string } } | { action: 'invite', targets: number[] } | { action: 'accept' | 'leave', id: number }
export type SendVoice = (action: VoiceAction) => void
export type Snapshot = {
  board?: Board
  knocks?: { id: number, from: number, confirmed?: boolean }[]
  receipt?: { id: number, target: number, status: 'sent' | 'unavailable' }
  listening?: boolean, private?: PrivateCall, privateFailed?: boolean
  self: number, players: Player[], voiceAvailable?: boolean, grant?: Grant
}

export function parseSnapshot(raw: string): Snapshot | null {
  try {
    const state = JSON.parse(raw)
    if (!Array.isArray(state?.players)) return null
    if (state.grant && (typeof state.grant.room !== 'string' ||
        typeof state.grant.token !== 'string' || state.voiceAvailable !== true)) return null
    const ids = new Set<number>()
    for (const p of state.players) {
      if (!Number.isSafeInteger(p.id) || p.id < 1 || ids.has(p.id) ||
          !Number.isInteger(p.x) || !Number.isInteger(p.y) ||
          p.x < 1 || p.x > 20 || p.y < 3 || p.y > 10) return null
      if (p.pet !== undefined && !pets.includes(p.pet)) return null
      if (p.pose !== undefined && !poses.includes(p.pose)) return null
      if (p.outfit !== undefined && !outfits.includes(p.outfit)) return null
      if (p.hairStyle !== undefined && !styles.includes(p.hairStyle)) return null
      if (p.hairColor !== undefined && !hairColors.includes(p.hairColor)) return null
      if (p.hat !== undefined && (p.hat === 'bare' || !hats.includes(p.hat))) return null
      if (p.avatarKind !== undefined && !kinds.includes(p.avatarKind)) return null
      if (p.avatarColor !== undefined && !colors.includes(p.avatarColor)) return null
      if (p.availability !== undefined && !statuses.includes(p.availability)) return null
      if (p.displayName !== undefined && (typeof p.displayName !== 'string' || [...p.displayName].length > 60)) return null
      if (p.guest !== undefined && typeof p.guest !== 'boolean') return null
      if (p.reaction !== undefined && !reactions.includes(p.reaction)) return null
      if (p.hand !== undefined && (!Number.isSafeInteger(p.hand) || p.hand < 1)) return null
      ids.add(p.id)
    }
    for (const p of state.players) {
      const peers = p.talkingWith
      if (peers === undefined) continue
      if (!state.voiceAvailable || !Array.isArray(peers) || new Set(peers).size !== peers.length ||
          peers.some(id => !ids.has(id) || id === p.id)) return null
    }
    if (state.knocks !== undefined) {
      if (!Array.isArray(state.knocks)) return null
      const seen = new Set<number>()
      for (const k of state.knocks) {
        if (!Number.isSafeInteger(k.id) || k.id < 1 || seen.has(k.id) ||
            !ids.has(k.from) || k.from === state.self ||
            (k.confirmed !== undefined && typeof k.confirmed !== 'boolean')) return null
        seen.add(k.id)
      }
    }
    if (state.receipt && (!['sent', 'unavailable'].includes(state.receipt.status) ||
        !Number.isSafeInteger(state.receipt.target))) return null
    const call = state.private
    if (call) {
      if (!state.voiceAvailable || state.listening || !Number.isSafeInteger(call.id) || call.id < 1 ||
          !Array.isArray(call.joined) || !Array.isArray(call.pending) || !call.joined.includes(call.host)) return null
      const all = [...call.joined, ...call.pending]
      if (!all.includes(state.self) || new Set(all).size !== all.length || all.some(id => !ids.has(id))) return null
      if (state.grant && (call.pending.includes(state.self) || call.joined.length < 2)) return null
    }
    if (state.board && (!call || !state.grant || !Array.isArray(state.board.strokes) ||
        state.board.strokes.length > 80 || state.board.strokes.some((s: Drawing & { author: number }) =>
          !call.joined.includes(s.author) || !Number.isInteger(s.color) || s.color < 0 || s.color > 3 ||
          !Array.isArray(s.points) || !s.points.length || s.points.length > 320 || s.points.length % 2 ||
          s.points.some((n: number, i: number) => !Number.isInteger(n) || n < 0 || n > (i % 2 ? 540 : 960))))) return null
    return ids.has(state.self) ? state : null
  } catch {
    return null
  }
}

export function connectOffice(update: (state: Snapshot | null) => void, roomId = 0, guest = false) {
  let socket: WebSocket
  let stopped = false
  let retry: number | undefined
  let delay = 500
  function open() {
    const path = roomId ? `/api/${guest ? "guest/" : ""}rooms/${roomId}/socket` : "/api/office"
    socket = new WebSocket(`wss://${location.host}${path}`)
    let previous: Snapshot | undefined
    socket.onmessage = ({ data }) => {
      if (stopped) return
      const state = parseSnapshot(data)
      if (!state) return socket.close()
      if (state.grant && state.private && state.grant.room === previous?.grant?.room) state.board ??= previous.board
      previous = state
      delay = 500
      update(state)
    }
    socket.onclose = () => {
      if (stopped) return
      update(null)
      retry = window.setTimeout(open, delay)
      delay = Math.min(8000, delay * 2)
    }
  }
  open()
  return {
    listen(action: VoiceAction) {
      if (socket.readyState !== WebSocket.OPEN) return
      const message = typeof action === 'boolean' ? { listening: action } :
        'board' in action || 'presence' in action || 'knock' in action ? action : { private: action }
      socket.send(JSON.stringify(message))
    },
    move(direction: keyof typeof directions) {
      if (socket.readyState === WebSocket.OPEN) socket.send(JSON.stringify({ direction }))
    },
    stop() {
      stopped = true
      window.clearTimeout(retry)
      socket.close()
    },
  }
}

export function orderedPlayers(state: Snapshot) {
  return [...state.players].sort((a, b) => {
    if (a.hand || b.hand) return (a.hand ?? Infinity) - (b.hand ?? Infinity)
    if (a.id === state.self) return -1
    if (b.id === state.self) return 1
    return a.id - b.id
  })
}
