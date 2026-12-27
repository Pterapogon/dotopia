import type { Cell, directions } from './movement'

export type Player = Cell & { id: number }
export type Grant = { room: string, token: string }
export type Snapshot = {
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
      ids.add(p.id)
    }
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
    socket.onmessage = ({ data }) => {
      if (stopped) return
      const state = parseSnapshot(data)
      if (!state) return socket.close()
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
    listen(listening: boolean) {
      if (socket.readyState === WebSocket.OPEN) socket.send(JSON.stringify({ listening }))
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
