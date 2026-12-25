export type Cell = { x: number, y: number }
export const spawn = { x: 10, y: 7 }

export const directions = {
  ArrowUp: [0, -1], ArrowDown: [0, 1], ArrowLeft: [-1, 0], ArrowRight: [1, 0],
} as const

export function step(from: Cell, key: keyof typeof directions, room: {
  width: number, height: number, hasTileAt(x: number, y: number): boolean
}): Cell {
  const [dx, dy] = directions[key]
  const x = from.x + dx
  const y = from.y + dy
  // The back wall occupies three rows, the other walls one tile each.
  if (x < 1 || x >= room.width - 1 || y < 3 || y >= room.height - 1) return from
  return room.hasTileAt(x, y) ? from : { x, y }
}
