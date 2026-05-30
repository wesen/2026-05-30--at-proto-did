interface ATURIViewProps {
  uri: string
}

interface ParsedATURI {
  authority: string
  collection: string
  rkey: string
  valid: boolean
  errors: string[]
}

function parseATURI(uri: string): ParsedATURI {
  const errors: string[] = []

  if (!uri.startsWith('at://')) {
    errors.push('Must start with at://')
    return { authority: '', collection: '', rkey: '', valid: false, errors }
  }

  const rest = uri.slice(5) // Remove at://
  const parts = rest.split('/')

  const authority = parts[0] || ''
  const collection = parts[1] || ''
  const rkey = parts[2] || ''

  if (!authority) errors.push('Missing authority (DID or handle)')
  if (!collection) errors.push('Missing collection (NSID)')
  if (!rkey) errors.push('Missing record key (rkey)')

  // Validate authority type
  if (authority && !authority.startsWith('did:') && !authority.includes('.')) {
    errors.push('Authority must be a DID (did:...) or a handle (contains ".")')
  }

  // Validate collection looks like NSID
  if (collection && !collection.match(/^[a-zA-Z0-9-]+\.[a-zA-Z0-9-]+\.[a-zA-Z0-9-]+$/)) {
    errors.push('Collection should be a valid NSID (e.g., app.bsky.feed.post)')
  }

  return {
    authority,
    collection,
    rkey,
    valid: errors.length === 0,
    errors,
  }
}

export function ATURIView({ uri }: ATURIViewProps) {
  const parsed = parseATURI(uri)

  return (
    <div className="command-output">
      <div className="command-line">at-uri {uri}</div>

      <div className="did-doc-section">
        <div className="did-doc-field">
          <span className="did-doc-field-name">Full URI:</span>
          <span className="did-doc-field-value at-uri">{uri}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Valid:</span>
          <span className={`verification-badge ${parsed.valid ? 'verified' : 'unverified'}`}>
            {parsed.valid ? '✓ VALID' : '✗ INVALID'}
          </span>
        </div>
      </div>

      <div className="did-doc-section">
        <div className="secondary" style={{ marginBottom: '8px' }}>Parsed Components:</div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">Scheme:</span>
          <span className="did-doc-field-value">at://</span>
        </div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">Authority:</span>
          <span className={`did-doc-field-value ${parsed.authority.startsWith('did:') ? 'did' : 'handle'}`}>
            {parsed.authority || <span className="dim">—</span>}
          </span>
        </div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">Collection:</span>
          <span className="did-doc-field-value scope">
            {parsed.collection || <span className="dim">—</span>}
          </span>
        </div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">Record Key:</span>
          <span className="did-doc-field-value">
            {parsed.rkey || <span className="dim">—</span>}
          </span>
        </div>
      </div>

      {parsed.errors.length > 0 && (
        <div className="did-doc-section">
          <div className="error">Validation Errors:</div>
          {parsed.errors.map((err, i) => (
            <div key={i} className="error">  {err}</div>
          ))}
        </div>
      )}

      <div className="did-doc-section">
        <div className="secondary" style={{ marginBottom: '8px' }}>AT-URI Structure:</div>
        <div className="dim" style={{ lineHeight: 1.6 }}>
          <div>at://{'<authority>'}/{'<collection>'}/{'<rkey>'}</div>
          <div style={{ marginTop: '4px' }}>
            <span className="dim">authority  </span>— DID or handle (e.g., did:plc:... or alice.bsky.social)
          </div>
          <div>
            <span className="dim">collection </span>— NSID of the record type (e.g., app.bsky.feed.post)
          </div>
          <div>
            <span className="dim">rkey       </span>— Record key, typically a TID (e.g., 3k5qb3hcr3f2c)
          </div>
        </div>
      </div>
    </div>
  )
}
