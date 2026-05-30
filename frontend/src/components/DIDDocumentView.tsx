import type { DIDDocumentResult } from '../store/api'

interface DIDDocumentViewProps {
  result: DIDDocumentResult
}

export function DIDDocumentView({ result }: DIDDocumentViewProps) {
  // Parse the raw document for display
  const doc = result.document as Record<string, unknown> | undefined
  const alsoKnownAs = (doc?.alsoKnownAs as string[]) || []
  const verificationMethods = (doc?.verificationMethod as Array<Record<string, string>>) || []
  const services = (doc?.service as Array<Record<string, string>>) || []

  return (
    <div className="command-output">
      <div className="command-line">did {result.did}</div>

      <div className="did-doc-section">
        <div className="secondary" style={{ marginBottom: '8px' }}>DID Document</div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">id:</span>
          <span className="did-doc-field-value did">{result.did}</span>
        </div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">alsoKnownAs:</span>
          <span className="did-doc-field-value">
            {alsoKnownAs.length > 0 ? alsoKnownAs.map((uri, i) => (
              <span key={i}>
                {i > 0 && ', '}
                {uri.startsWith('at://') ? (
                  <span className="handle">{uri.replace('at://', '')}</span>
                ) : uri}
              </span>
            )) : <span className="dim">none declared</span>}
          </span>
        </div>

        {verificationMethods.length > 0 && (
          <div style={{ marginTop: '8px' }}>
            <div className="secondary" style={{ marginBottom: '4px' }}>verificationMethod:</div>
            {verificationMethods.map((vm, i) => {
              const fragment = vm.id?.split('#')[1] || ''
              const isAtproto = fragment === 'atproto'
              const isLabel = fragment === 'atproto_label'
              return (
                <div key={i} className="did-doc-field" style={{ marginLeft: '16px' }}>
                  <span className="did-doc-field-name" style={{ minWidth: '120px' }}>
                    {isAtproto ? <span className="valid">#{fragment}</span> : 
                     isLabel ? <span className="label-val">#{fragment}</span> :
                     <span className="secondary">#{fragment}</span>}
                  </span>
                  <span className="did-doc-field-value">
                    <span className="dim">{vm.type} </span>
                    <span className="key">{vm.publicKeyMultibase?.slice(0, 16)}…{vm.publicKeyMultibase?.slice(-6)}</span>
                  </span>
                </div>
              )
            })}
          </div>
        )}

        {services.length > 0 && (
          <div style={{ marginTop: '8px' }}>
            <div className="secondary" style={{ marginBottom: '4px' }}>service:</div>
            {services.map((svc, i) => {
              const fragment = svc.id?.replace('#', '') || ''
              const isPDS = fragment === 'atproto_pds'
              return (
                <div key={i} className="did-doc-field" style={{ marginLeft: '16px' }}>
                  <span className="did-doc-field-name" style={{ minWidth: '120px' }}>
                    {isPDS ? <span className="valid">#{fragment}</span> : <span className="secondary">#{fragment}</span>}
                  </span>
                  <span className="did-doc-field-value">
                    <span className="dim">{svc.type} → </span>
                    <span>{svc.serviceEndpoint}</span>
                  </span>
                </div>
              )
            })}
          </div>
        )}
      </div>

      {/* Extracted atproto fields */}
      <div className="did-doc-section">
        <div className="secondary" style={{ marginBottom: '8px' }}>Extracted AT Protocol Fields</div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">Handle:</span>
          <span className={`did-doc-field-value handle ${result.handleVerified ? 'valid' : 'error'}`}>
            {result.handle || 'handle.invalid'}
            <span className={`verification-badge ${result.handleVerified ? 'verified' : 'unverified'}`}>
              {result.handleVerified ? ' ✓' : ' ✗'}
            </span>
          </span>
        </div>

        {result.signingKey && (
          <div className="did-doc-field">
            <span className="did-doc-field-name">Signing Key:</span>
            <span className="did-doc-field-value">
              <span className="key">{result.signingKey.publicKeyMultibase?.slice(0, 20)}…</span>
              <span className="dim"> ({result.signingKey.type})</span>
            </span>
          </div>
        )}

        {result.pds && (
          <div className="did-doc-field">
            <span className="did-doc-field-name">PDS:</span>
            <span className="did-doc-field-value">
              {result.pds.serviceEndpoint}
              <span className="dim"> ({result.pds.type})</span>
            </span>
          </div>
        )}
      </div>

      {/* Annotations */}
      <div className="did-doc-section">
        <div className="secondary" style={{ marginBottom: '8px' }}>Field Annotations</div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">alsoKnownAs:</span>
          <span className="did-doc-field-value dim">
            Contains URIs for other names. The at:// entry is the claimed handle.
            This is the DID→Handle direction of bidirectional verification.
          </span>
        </div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">#atproto key:</span>
          <span className="did-doc-field-value dim">
            The signing key that authenticates repository commits.
            A valid key is required for most atproto functionality.
          </span>
        </div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">#atproto_pds:</span>
          <span className="did-doc-field-value dim">
            The Personal Data Server hosting this account's repository.
            This is how you discover where a user's data lives.
          </span>
        </div>

        <div className="did-doc-field">
          <span className="did-doc-field-name">#atproto_label:</span>
          <span className="did-doc-field-value dim">
            An optional key used by labeler services to sign moderation labels.
            Only present for accounts that operate as labelers.
          </span>
        </div>
      </div>
    </div>
  )
}
