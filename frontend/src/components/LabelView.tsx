export interface Label {
  src: string
  uri: string
  val: string
  neg: boolean
  sig: string
  cts: string
}

export interface LabelResult {
  did: string
  labels: Label[]
}

interface LabelViewProps {
  result: LabelResult
}

export function LabelView({ result }: LabelViewProps) {
  return (
    <div className="command-output">
      <div className="command-line">labels {result.did}</div>

      <div className="did-doc-section">
        <div className="did-doc-field">
          <span className="did-doc-field-name">DID:</span>
          <span className="did-doc-field-value did">{result.did}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Labels:</span>
          <span className="did-doc-field-value">{result.labels.length}</span>
        </div>
      </div>

      {result.labels.length > 0 ? (
        <div className="did-doc-section">
          <div className="secondary" style={{ marginBottom: '8px' }}>Labels:</div>
          {result.labels.map((label, i) => (
            <div key={i} className="step-box" style={{ padding: '6px 12px' }}>
              <div className="step-header">
                <span>
                  <span className="label-val">{label.val}</span>
                  {label.neg && <span className="error"> (negated)</span>}
                </span>
              </div>
              <div className="step-query">
                <span className="dim">src: </span>
                <span className="did">{label.src.slice(0, 30)}…</span>
              </div>
              <div className="step-query">
                <span className="dim">uri: </span>
                <span className="at-uri">{label.uri.length > 60 ? label.uri.slice(0, 57) + '…' : label.uri}</span>
              </div>
              {label.cts && (
                <div className="step-duration">{label.cts}</div>
              )}
            </div>
          ))}
        </div>
      ) : (
        <div className="did-doc-section">
          <div className="dim">No labels found for this DID.</div>
          <div className="dim" style={{ marginTop: '4px' }}>
            Labels are published by labeler services, not stored in the DID document.
            They may not be available for all accounts.
          </div>
        </div>
      )}
    </div>
  )
}
