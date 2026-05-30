export interface CollectionInfo {
  name: string
  count: number
  rev: string
}

export interface RecordEntry {
  uri: string
  cid: string
  val: Record<string, unknown>
}

export interface RepoDescription {
  did: string
  handle: string
  collections: CollectionInfo[]
  handleVerified: boolean
}

export interface RecordList {
  did: string
  collection: string
  records: RecordEntry[]
  cursor: string
}

export interface RecordResult {
  uri: string
  cid: string
  val: Record<string, unknown>
  path: string
}

interface RepoViewProps {
  result: RepoDescription
}

export function RepoView({ result }: RepoViewProps) {
  return (
    <div className="command-output">
      <div className="command-line">repo {result.did}</div>

      <div className="did-doc-section">
        <div className="did-doc-field">
          <span className="did-doc-field-name">DID:</span>
          <span className="did-doc-field-value did">{result.did}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Handle:</span>
          <span className={`did-doc-field-value handle ${result.handleVerified ? 'valid' : 'error'}`}>
            {result.handle}
          </span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Collections:</span>
          <span className="did-doc-field-value">{result.collections.length}</span>
        </div>
      </div>

      <div className="did-doc-section">
        <div className="secondary" style={{ marginBottom: '8px' }}>Collections:</div>
        {result.collections.map((col, i) => (
          <div key={i} className="did-doc-field">
            <span className="did-doc-field-name" />
            <span className="did-doc-field-value">
              <span className="scope">{col.name}</span>
            </span>
          </div>
        ))}
      </div>
    </div>
  )
}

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
          <span className="did-doc-field-name">Collection:</span>
          <span className="did-doc-field-value scope">{result.collection}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Records:</span>
          <span className="did-doc-field-value">{result.records.length}</span>
        </div>
      </div>

      <div className="did-doc-section">
        {result.records.map((rec, i) => (
          <div key={i} className="did-doc-field">
            <span className="did-doc-field-name" style={{ minWidth: '40px' }}>{i + 1}.</span>
            <span className="did-doc-field-value">
              <span className="at-uri">{rec.uri}</span>
              <span className="dim"> ({rec.cid.slice(0, 12)}…)</span>
            </span>
          </div>
        ))}
      </div>
    </div>
  )
}
