import i18next from 'i18next'
import { reactions, type Reaction, type SendVoice, type Snapshot } from './presence'

const emoji: Record<Reaction, string> = {
  wave: '👋', clap: '👏', like: '👍', heart: '💜', laugh: '😄', surprise: '😮',
}

export function Signals({ listen }: { state: Snapshot, listen: SendVoice }) {
  const t = i18next.t.bind(i18next)
  return <div className="signals" role="group" aria-label={t('reactions')}>
    {reactions.map(reaction => <button key={reaction} title={t(reaction)} aria-label={t(reaction)}
      onClick={() => listen({ presence: { reaction } })}>{emoji[reaction]}</button>)}
  </div>
}

export function Badges({ state }: { state: Snapshot }) {
  return <div className="badges" aria-live="polite">
    {state.players.filter(p => p.reaction).map(p =>
      <div key={p.id} className="badge" style={{
        left: (p.x + 0.5) / 22 * 100 + '%', top: (p.y - 0.85) / 12 * 100 + '%',
      }}>
        {p.reaction && <span role="img" aria-label={'#' + p.id + ' ' + i18next.t(p.reaction)}>{emoji[p.reaction]}</span>}
      </div>)}
  </div>
}
