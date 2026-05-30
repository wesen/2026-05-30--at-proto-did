interface FirehoseEvent {
  type: string
  seq: number
  did: string
  time: string
  detail: string
}

interface FirehoseViewProps {
  events: FirehoseEvent[]
  connected: boolean
  onStop: () => void
}

function EventTypeIcon({ type }: { type: string }) {
  switch (type) {
    case 'identity':
      return <span className="handle">◈</span>
    case 'account':
      return <span className="valid">●</span>
    case 'commit':
      return <span className="at-uri">◆</span>
    default:
      return <span className="dim">○</span>
  }
}

export function FirehoseView({ events, connected, onStop }: FirehoseViewProps) {
  return (
    <div className="command-output">
      <div className="command-line">firehose</div>

      <div className="did-doc-section">
        <div className="did-doc-field">
          <span className="did-doc-field-name">Status:</span>
          <span className={`did-doc-field-value ${connected ? 'valid' : 'error'}`}>
            {connected ? '● Connected' : '○ Disconnected'}
          </span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Events:</span>
          <span className="did-doc-field-value">{events.length}</span>
        </div>
        {connected && (
          <div style={{ marginTop: '8px' }}>
            <button
              onClick={onStop}
              style={{
                background: 'transparent',
                border: '1px solid var(--accent-error)',
                color: 'var(--accent-error)',
                padding: '2px 8px',
                fontFamily: 'var(--font-mono)',
                fontSize: 'var(--font-size-sm)',
                cursor: 'pointer',
              }}
            >
              stop
            </button>
          </div>
        )}
      </div>

      <div className="did-doc-section">
        <div className="secondary" style={{ marginBottom: '8px' }}>
          Identity Events (most recent first):
        </div>
        {events.length === 0 && connected && (
          <div className="dim">Waiting for identity events…</div>
        )}
        {events.slice(0, 50).map((evt, i) => (
          <div key={i} className="did-doc-field" style={{ fontSize: 'var(--font-size-sm)' }}>
            <span className="did-doc-field-name" style={{ minWidth: '50px' }}>
              <EventTypeIcon type={evt.type} /> {evt.type}
            </span>
            <span className="did-doc-field-value">
              <span className="did">{evt.did?.slice(0, 30)}…</span>
              {evt.detail && <span className="dim"> {evt.detail}</span>}
              <span className="dim"> seq:{evt.seq}</span>
            </span>
          </div>
        ))}
      </div>
    </div>
  )
}
