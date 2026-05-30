import { useState, useRef, useEffect, useCallback } from 'react'
import { useLazyResolveIdentityQuery, useLazyDescribeRepoQuery, useLazyExplainPermissionQuery } from './store/api'
import { IdentityView } from './components/IdentityView'
import { PermissionView } from './components/PermissionView'
import { RepoView } from './components/RepoView'
import { parseCommand, COMMANDS } from './commands'
import type { IdentityResult, PermissionExplanation, RepoDescription } from './store/api'

interface CommandOutput {
  id: number
  command: string
  type: 'identity' | 'help' | 'error' | 'welcome' | 'permission' | 'repo'
  data?: IdentityResult
  permData?: PermissionExplanation
  repoData?: RepoDescription
  message?: string
}

let nextId = 0

function WelcomeView() {
  return (
    <div className="welcome">
      <span className="highlight">AT Protocol DID Explorer</span>
      {' '}v0.1.0
      <br /><br />
      Explore the identity layer of the AT Protocol in real time.
      Type a handle or DID to resolve, or use <span className="handle">help</span> for commands.
      <br /><br />
      Examples:
      <br />
      <span className="dim">  </span><span className="handle">alice.bsky.social</span>
      <br />
      <span className="dim">  </span><span className="did">did:plc:ewvi7nxzyoun6zhxrhs64oiz</span>
      <br />
      <span className="dim">  </span>repo <span className="did">did:plc:ewvi7nxzyoun6zhxrhs64oiz</span>
      <br />
      <span className="dim">  </span>permissions <span className="scope">identity:handle</span>
    </div>
  )
}

function HelpView() {
  return (
    <div className="help-section">
      <div className="secondary" style={{ marginBottom: '8px' }}>Available commands:</div>
      {Object.values(COMMANDS).map(cmd => (
        <div key={cmd.name} className="help-command">
          <span className="help-command-name">{cmd.usage}</span>
          <span className="help-command-desc">{cmd.desc}</span>
        </div>
      ))}
      <div className="secondary" style={{ marginTop: '8px' }}>
        You can also type any handle or DID directly as a shortcut for resolve.
      </div>
    </div>
  )
}

function ErrorView({ message }: { message: string }) {
  return <div className="error">{message}</div>
}

export default function App() {
  const [outputs, setOutputs] = useState<CommandOutput[]>([
    { id: nextId++, command: '', type: 'welcome' }
  ])
  const [input, setInput] = useState('')
  const [history, setHistory] = useState<string[]>([])
  const [historyIndex, setHistoryIndex] = useState(-1)
  const [loading, setLoading] = useState(false)
  const contentRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)
  const [resolveIdentity] = useLazyResolveIdentityQuery()
  const [describeRepo] = useLazyDescribeRepoQuery()
  const [explainPermission] = useLazyExplainPermissionQuery()

  const scrollToBottom = useCallback(() => {
    requestAnimationFrame(() => {
      if (contentRef.current) {
        contentRef.current.scrollTop = contentRef.current.scrollHeight
      }
    })
  }, [])

  useEffect(() => {
    scrollToBottom()
  }, [outputs, scrollToBottom])

  const handleSubmit = useCallback(async (e: React.FormEvent) => {
    e.preventDefault()
    const trimmed = input.trim()
    if (!trimmed) return

    setHistory(prev => [trimmed, ...prev].slice(0, 100))
    setHistoryIndex(-1)
    setInput('')

    const parsed = parseCommand(trimmed)
    if (!parsed) return

    if (parsed.command === 'clear') {
      setOutputs([{ id: nextId++, command: '', type: 'welcome' }])
      return
    }

    if (parsed.command === 'help') {
      setOutputs(prev => [...prev, { id: nextId++, command: trimmed, type: 'help' }])
      return
    }

    if (parsed.command === 'unknown') {
      setOutputs(prev => [...prev, {
        id: nextId++, command: trimmed, type: 'error',
        message: `Unknown command: ${trimmed}. Type "help" for available commands.`,
      }])
      return
    }

    if (!parsed.args) {
      setOutputs(prev => [...prev, {
        id: nextId++, command: trimmed, type: 'error',
        message: `Missing argument. Usage: ${COMMANDS[parsed.command]?.usage || parsed.command + ' <identifier>'}`,
      }])
      return
    }

    setLoading(true)
    try {
      switch (parsed.command) {
        case 'resolve':
        case 'did':
        case 'handle':
        case 'verify': {
          const result = await resolveIdentity(parsed.args).unwrap()
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'identity', data: result,
          }])
          break
        }
        case 'repo': {
          const result = await describeRepo(parsed.args).unwrap()
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'repo', repoData: result,
          }])
          break
        }
        case 'records': {
          // Parse "did collection" from args
          const parts = parsed.args.split(/\s+/, 2)
          if (parts.length < 2) {
            setOutputs(prev => [...prev, {
              id: nextId++, command: trimmed, type: 'error',
              message: 'Usage: records <did> <collection>',
            }])
          } else {
            const identResult = await resolveIdentity(parts[0]).unwrap()
            if (identResult.did) {
              setOutputs(prev => [...prev, {
                id: nextId++, command: trimmed, type: 'identity', data: identResult,
              }])
            }
          }
          break
        }
        case 'permissions': {
          const result = await explainPermission(parsed.args).unwrap()
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'permission', permData: result,
          }])
          break
        }
        default:
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'error',
            message: `Not implemented yet: ${parsed.command}`,
          }])
      }
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : String(err)
      setOutputs(prev => [...prev, {
        id: nextId++, command: trimmed, type: 'error',
        message: `Failed: ${message}`,
      }])
    } finally {
      setLoading(false)
    }
  }, [input, resolveIdentity, describeRepo, explainPermission])

  const handleKeyDown = useCallback((e: React.KeyboardEvent) => {
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      if (historyIndex < history.length - 1) {
        const newIndex = historyIndex + 1
        setHistoryIndex(newIndex)
        setInput(history[newIndex])
      }
    } else if (e.key === 'ArrowDown') {
      e.preventDefault()
      if (historyIndex > 0) {
        const newIndex = historyIndex - 1
        setHistoryIndex(newIndex)
        setInput(history[newIndex])
      } else if (historyIndex === 0) {
        setHistoryIndex(-1)
        setInput('')
      }
    }
  }, [history, historyIndex])

  useEffect(() => {
    inputRef.current?.focus()
  }, [])

  const handleContainerClick = () => {
    inputRef.current?.focus()
  }

  return (
    <div className="terminal" onClick={handleContainerClick}>
      <div className="terminal-header">
        {'╔══════════════════════════════════════════════╗\n'}
        {'║  AT PROTOCOL DID EXPLORER                   ║\n'}
        {'║  Identity · Repos · Permissions             ║\n'}
        {'╚══════════════════════════════════════════════╝'}
      </div>

      <div className="terminal-content" ref={contentRef}>
        {outputs.map(output => (
          <div key={output.id}>
            {output.command && (
              <div className="command-line">{output.command}</div>
            )}
            {output.type === 'welcome' && <WelcomeView />}
            {output.type === 'help' && <HelpView />}
            {output.type === 'error' && <ErrorView message={output.message || 'Unknown error'} />}
            {output.type === 'identity' && output.data && (
              <IdentityView result={output.data} />
            )}
            {output.type === 'permission' && output.permData && (
              <PermissionView result={output.permData} />
            )}
            {output.type === 'repo' && output.repoData && (
              <RepoView result={output.repoData} />
            )}
          </div>
        ))}
        {loading && <div className="dim">Resolving…</div>}
      </div>

      <form className="terminal-prompt" onSubmit={handleSubmit}>
        <span className="prompt-symbol">▸</span>
        <input
          ref={inputRef}
          type="text"
          className="prompt-input"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder="enter handle, DID, or command…"
          disabled={loading}
          autoFocus
          spellCheck={false}
          autoComplete="off"
        />
      </form>

      <div className="status-bar">
        <span>atproto-did-explorer v0.1.0</span>
        <span>{loading ? 'resolving…' : 'ready'}</span>
      </div>
    </div>
  )
}
