import i18next from 'i18next'
import { poses, reactions, type Reaction, type SendVoice, type Snapshot } from './presence'

const emoji: Record<Reaction, string> = {
  wave: '👋', clap: '👏', like: '👍', heart: '💜', laugh: '😄', surprise: '😮',
}

export function Signals({ state, listen }: { state: Snapshot, listen: SendVoice }) {
  const t = i18next.t.bind(i18next)
  const me = state.players.find(p => p.id === state.self)
  const raised = !!me?.hand
  return <div className="signals" role="group" aria-label={t('reactions')}>
    <button aria-pressed={raised} onClick={() => listen({ presence: { raise: !raised } })}>
      <span aria-hidden="true">✋</span>{t(raised ? 'lowerHand' : 'raiseHand')}
    </button>
    {reactions.map(reaction => <button key={reaction} title={t(reaction)} aria-label={t(reaction)}
      onClick={() => listen({ presence: { reaction } })}>{emoji[reaction]}</button>)}
    {poses.map(pose => <button key={pose} aria-pressed={me?.pose === pose}
      onClick={() => listen({ presence: { pose: me?.pose === pose ? 'stand' : pose } })}>
      {t(pose)}
    </button>)}
  </div>
}

export function Badges({ state }: { state: Snapshot }) {
  return <div className="badges" aria-live="polite">
    {state.players.filter(p => p.reaction || p.hand || p.pose).map(p =>
      <div key={p.id} className="badge" style={{
        left: (p.x + 0.5) / 22 * 100 + '%', top: (p.y - 0.85) / 12 * 100 + '%',
      }}>
        {p.pose && <span role="img" aria-label={'#' + p.id + ' ' + i18next.t(p.pose)}>
          {{ sit: '🪑', sleep: '💤', dance: '🎵' }[p.pose]}
        </span>}
        {p.hand && <span role="img" aria-label={'#' + p.id + ' ' + i18next.t('handRaised')}>✋</span>}
        {p.reaction && <span role="img" aria-label={'#' + p.id + ' ' + i18next.t(p.reaction)}>{emoji[p.reaction]}</span>}
      </div>)}
  </div>
}
