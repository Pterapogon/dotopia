export type Message = { fileRemoved?: boolean, fileBytes?: number, id: number, sender: number, body: string, sent: number }
export type Member = { id: number, name: string }
export type Group = { id: number, office: number, name: string, unread: number, joined: number }
export type Page = { joined?: number, members?: Member[], name: string, messages: Message[], more: boolean }
export type Pair = { office: number, peer: number }
export type Thread = Pair & { name: string, unread: number }

export function combine(existing: Message[], incoming: Message[]) {
  const index = new Map(existing.map(m => [m.id, m]))
  for (const m of incoming) index.set(m.id, m)
  return [...index.values()].sort((a, b) => a.id - b.id)
}

export function validPeer(raw: string, self: number) {
  return /^[1-9][0-9]*$/.test(raw) && Number.isSafeInteger(Number(raw)) && Number(raw) !== self
}

export async function request(self: number, path: string, data?: object) {
  const response = await fetch('/api/' + path, {
    method: data ? 'POST' : 'GET',
    headers: { 'Content-Type': 'application/json', 'X-Dotopia-User': String(self) },
    body: data && JSON.stringify(data),
    cache: 'no-store',
  })
  if (!response.ok) throw new Error(response.status === 404 ? 'dmDenied' : 'dmFailed')
  return response
}

export function mergePage(old: Page | undefined, next: Page): Page {
  if (!old || old.joined !== next.joined || !next.messages.some(m => old.messages.at(-1)?.id === m.id)) return next
  return { ...next, more: old.more, messages: combine(old.messages, next.messages) }
}

export function senderNames(page: Page, peer?: number): Map<number, string> {
  if (peer !== undefined) return new Map([[peer, page.name]])
  return new Map(page.members?.map(member => [member.id, member.name]))
}
