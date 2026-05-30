import type { RecordList, RecordResult } from '../store/api'

interface RecordListViewProps {
  result: RecordList
}

export function RecordListView({ result }: RecordListViewProps) {
  return (
    <div className="command-output">
      <div className="command-line">
        records {result.did} {result.collection}
      </div>

      <div className="did-doc-section">
        <div className="did-doc-field">
          <span className="did-doc-field-name">DID:</span>
          <span className="did-doc-field-value did">{result.did}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Collection:</span>
          <span className="did-doc-field-value scope">{result.collection}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Records:</span>
          <span className="did-doc-field-value">{result.records.length}</span>
        </div>
      </div>

      {result.records.length > 0 && (
        <div className="did-doc-section">
          <div className="secondary" style={{ marginBottom: '8px' }}>Records:</div>
          {result.records.map((rec, i) => (
            <div key={i} className="did-doc-field" style={{ fontSize: 'var(--font-size-sm)' }}>
              <span className="did-doc-field-name" style={{ minWidth: '40px' }}>{i + 1}.</span>
              <span className="did-doc-field-value">
                <span className="at-uri">{rec.uri}</span>
                <span className="dim"> ({rec.cid?.slice(0, 12)}…)</span>
              </span>
            </div>
          ))}
          {result.cursor && (
            <div className="dim" style={{ marginTop: '4px' }}>
              More records available (cursor: {result.cursor.slice(0, 16)}…)
            </div>
          )}
        </div>
      )}
    </div>
  )
}

interface RecordViewProps {
  result: RecordResult
}

export function RecordView({ result }: RecordViewProps) {
  return (
    <div className="command-output">
      <div className="command-line">record {result.uri}</div>

      <div className="did-doc-section">
        <div className="did-doc-field">
          <span className="did-doc-field-name">AT-URI:</span>
          <span className="did-doc-field-value at-uri">{result.uri}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">CID:</span>
          <span className="did-doc-field-value key">{result.cid}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">AT-URI:</span>
          <span className="did-doc-field-value at-uri">{result.uri}</span>
        </div>
      </div>

      <div className="did-doc-section">
        <div className="secondary" style={{ marginBottom: '8px' }}>Record Content:</div>
        <pre style={{
          fontSize: 'var(--font-size-sm)',
          color: 'var(--fg-secondary)',
          whiteSpace: 'pre-wrap',
          wordBreak: 'break-word',
          margin: 0,
        }}>
          {JSON.stringify(result.val, null, 2)}
        </pre>
      </div>
    </div>
  )
}
