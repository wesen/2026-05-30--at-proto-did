import type { PermissionExplanation } from '../store/api'

interface PermissionViewProps {
  result: PermissionExplanation
}

function RiskBadge({ level }: { level: string }) {
  const colors: Record<string, string> = {
    low: 'valid',
    medium: 'label-val',
    high: 'error',
    critical: 'error',
    varies: 'secondary',
  }
  return <span className={colors[level] || 'secondary'}>[{level}]</span>
}

export function PermissionView({ result }: PermissionViewProps) {
  return (
    <div className="command-output">
      <div className="command-line">permissions {result.scope}</div>

      <div className="did-doc-section">
        <div className="did-doc-field">
          <span className="did-doc-field-name">Resource:</span>
          <span className="did-doc-field-value scope">{result.resource}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Description:</span>
          <span className="did-doc-field-value">{result.resourceDescription}</span>
        </div>
        {Object.entries(result.parameters).map(([key, param]) => (
          <div className="did-doc-field" key={key}>
            <span className="did-doc-field-name">{key}:</span>
            <span className="did-doc-field-value">
              {param.isWildcard ? (
                <span className="error">* (wildcard)</span>
              ) : param.values ? (
                param.values.join(', ')
              ) : (
                param.value
              )}
              <span className="dim"> — {param.description}</span>
            </span>
          </div>
        ))}
        <div className="did-doc-field">
          <span className="did-doc-field-name">Summary:</span>
          <span className="did-doc-field-value">{result.summary}</span>
        </div>
        <div className="did-doc-field">
          <span className="did-doc-field-name">Risk:</span>
          <span className="did-doc-field-value">
            <RiskBadge level={result.riskLevel} /> {result.riskExplanation}
          </span>
        </div>
      </div>
    </div>
  )
}
