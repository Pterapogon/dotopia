import { useRef, useState, type PointerEvent } from 'react'
import i18next from 'i18next'
import type { Board, Drawing, SendVoice } from './presence'

const inks = ['#282440', '#006cbd', '#b62759', '#007660']

function Line({ points, color }: Drawing) {
  return points.length === 2
    ? <circle cx={points[0]} cy={points[1]} r="2.5" fill={inks[color]} />
    : <polyline points={points.join(' ')} fill="none" stroke={inks[color]} strokeWidth="5" strokeLinecap="round" strokeLinejoin="round" />
}

function point(e: PointerEvent<SVGSVGElement>) {
  const rect = e.currentTarget.getBoundingClientRect()
  const scale = (x: number, size: number) => Math.round(Math.min(1, Math.max(0, x)) * size)
  return [scale((e.clientX - rect.left) / rect.width, 960), scale((e.clientY - rect.top) / rect.height, 540)]
}

type Props = { room: string, self: number, board: Board, send: SendVoice }

export function Whiteboard({ room, self, board, send }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [ink, setInk] = useState(0)
  const [draft, setDraft] = useState<Drawing>()
  const t = i18next.t.bind(i18next)
  const full = board.strokes.length >= 80
  return <>
    <button onClick={() => dialog.current?.showModal()}>{t('board')}</button>
    <dialog className="whiteboard" ref={dialog} aria-label={t('board')} onClose={() => setDraft(undefined)}>
      <div className="tools">
        <strong>{t('board')}</strong>
        {inks.map((color, i) => <button key={color} style={{ background: color }}
          aria-label={t('ink' + i)} aria-pressed={ink === i} onClick={() => setInk(i)} />)}
        <button disabled={!board.strokes.some(s => s.author === self)}
          onClick={() => send({ board: { room, action: 'undo' } })}>{t('boardUndo')}</button>
        <button onClick={() => dialog.current?.close()}>{t('close')}</button>
      </div>
      <svg viewBox="0 0 960 540" aria-label={t('boardArea')}
        onPointerDown={e => {
          if (full || !e.isPrimary || e.button !== 0 || draft) return
          e.currentTarget.setPointerCapture(e.pointerId)
          setDraft({ color: ink, points: point(e) })
        }}
        onPointerMove={e => {
          if (!draft || !e.currentTarget.hasPointerCapture(e.pointerId)) return
          const points = draft.points.length >= 320
            ? draft.points.filter((_, i) => i % 4 < 2) : draft.points
          setDraft({ ...draft, points: [...points, ...point(e)] })
        }}
        onPointerUp={e => {
          if (!draft || !e.currentTarget.hasPointerCapture(e.pointerId)) return
          if (!full) send({ board: { room, action: 'draw', ...draft } })
          setDraft(undefined)
        }}
        onLostPointerCapture={() => setDraft(undefined)}>
        {board.strokes.map((stroke, i) => <Line key={i} {...stroke} />)}
        {draft && <Line {...draft} />}
      </svg>
      <p role="status">{t(full ? 'boardFull' : 'boardHint')}　{board.strokes.length} / 80</p>
    </dialog>
  </>
}
