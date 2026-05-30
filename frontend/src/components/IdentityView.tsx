import type { IdentityResult, ResolutionStep } from '../store/api'

interface IdentityViewProps {
  result: IdentityResult
}

function StepStatus({ status }: { status: string }) {
  switch (status) {
    case 'success':
      return <span className="valid">✓</span>
    case 'failed':
      return <span className="error">✗</span>
    case 'skipped':
      return <span className="dim">—</span>
    default:
      return <span className="dim">?</span>
  }
}

function ResolutionStepView({ step }: { step: ResolutionStep }) {
  return (
    <div className="step-box">
      <div className="step-header">
        <span className="step-label">
          <StepStatus status={step.status} /> {step.label}
        </span>
        <span className="step-duration">{step.durationMs}ms</span>
      </div>
      <div className="step-query">{step.query}</div>
      {step.result && (
        <div className="step-result">
          →{' '}
          {step.step === 'dns_resolution' || step.step === 'https_resolution' ? (
            <span className="did">{step.result}</span>
          ) : (
            step.result
          )}
        </div>
      )}
      {step.detail && (
        <div className={`step-detail ${step.status === 'failed' ? 'error' : ''}`}>
          {step.detail}
        </div>
      )}
    </div>
  )
}

export function IdentityView({ result }: IdentityViewProps) {
  return (
    <div className="command-output">
      <div className="command-line">
        resolve {result.input}
      </div>

      <div className="resolution-steps">
        {result.steps.map((step, i) => (
          <ResolutionStepView key={i} step={step} />
        ))}
      </div>

      <div className="did-doc-section">
        <div className="did-doc-field">
          <span className="did-doc-field-name">DID:</span>
          <span className="did-doc-field-value did">{result.did}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Handle:</span>
          <span className={`did-doc-field-value handle ${result.verified ? 'valid' : 'error'}`}>
            {result.handle}
          </span>
        </div>
        {result.signingKey && (
          <div className="did-doc-field">
            <span className="did-doc-field-name">Signing Key:</span>
            <span className="did-doc-field-value key">
              {result.signingKey.slice(0, 20)}…{result.signingKey.slice(-8)}
            </span>
          </div>
        )}
        {result.pdsEndpoint && (
          <div className="did-doc-field">
            <span className="did-doc-field-name">PDS Endpoint:</span>
            <span className="did-doc-field-value">{result.pdsEndpoint}</span>
          </div>
        )}
        <div className="did-doc-field">
          <span className="did-doc-field-name">Verification:</span>
          <span className={`verification-badge ${result.verified ? 'verified' : 'unverified'}`}>
            {result.verified ? '✓ VERIFIED' : '✗ UNVERIFIED'}
          </span>
        </div>
      </div>

      {(result.errors?.length ?? 0) > 0 && (
        <div className="did-doc-section">
          <div className="error">Errors:</div>
          {result.errors!.map((err, i) => (
            <div key={i} className="error">  {err}</div>
          ))}
        </div>
      )}
    </div>
  )
}
