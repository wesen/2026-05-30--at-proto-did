import { useState, useRef, useEffect, useCallback } from 'react'
import {
  useLazyResolveIdentityQuery,
  useLazyGetDIDDocumentQuery,
  useLazyDescribeRepoQuery,
  useLazyListRecordsQuery,
  useLazyExplainPermissionQuery,
  useLazyGetLabelsQuery,
  useLazyGetRecordQuery,
} from './store/api'
import { IdentityView } from './components/IdentityView'
import { DIDDocumentView } from './components/DIDDocumentView'
import { PermissionView } from './components/PermissionView'
import { RepoView } from './components/RepoView'
import { RecordListView, RecordView } from './components/RecordView'
import { LabelView } from './components/LabelView'
import { FirehoseView } from './components/FirehoseView'
import { ATURIView } from './components/ATURIView'
import { parseCommand, COMMANDS } from './commands'
import type { IdentityResult, DIDDocumentResult, PermissionExplanation, RepoDescription, RecordList, RecordResult, LabelResult } from './store/api'

interface FirehoseEvent {
  type: string
  seq: number
  did: string
  time: string
  detail: string
}

type OutputType = 'identity' | 'did-doc' | 'help' | 'error' | 'welcome' | 'permission' |
  'repo' | 'records' | 'record' | 'labels' | 'firehose' | 'at-uri'

interface CommandOutput {
  id: number
  command: string
  type: OutputType
  identityData?: IdentityResult
  didDocData?: DIDDocumentResult
  permData?: PermissionExplanation
  repoData?: RepoDescription
  recordListData?: RecordList
  recordData?: RecordResult
  labelData?: LabelResult
  atUriData?: string
  message?: string
}

let nextId = 0

function WelcomeView() {
  return (
    <div className="welcome">
      <span className="highlight">AT Protocol DID Explorer</span>
      {' '}v0.2.0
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
      <span className="dim">  </span>did <span className="did">did:plc:ewvi7nxzyoun6zhxrhs64oiz</span>
      <br />
      <span className="dim">  </span>permissions <span className="scope">identity:handle</span>
      <br />
      <span className="dim">  </span>at-uri <span className="at-uri">at://did:plc:ewvi7nxzyoun6zhxrhs64oiz/app.bsky.actor.profile/self</span>
      <br />
      <span className="dim">  </span>labels <span className="did">did:plc:ewvi7nxzyoun6zhxrhs64oiz</span>
      <br />
      <span className="dim">  </span>firehose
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

  // Firehose state
  const [firehoseEvents, setFirehoseEvents] = useState<FirehoseEvent[]>([])
  const [firehoseConnected, setFirehoseConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)

  // Lazy API queries
  const [resolveIdentity] = useLazyResolveIdentityQuery()
  const [getDIDDocument] = useLazyGetDIDDocumentQuery()
  const [describeRepo] = useLazyDescribeRepoQuery()
  const [listRecords] = useLazyListRecordsQuery()
  const [explainPermission] = useLazyExplainPermissionQuery()
  const [getLabels] = useLazyGetLabelsQuery()
  const [getRecord] = useLazyGetRecordQuery()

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

  const stopFirehose = useCallback(() => {
    if (wsRef.current) {
      wsRef.current.close()
      wsRef.current = null
    }
    setFirehoseConnected(false)
  }, [])

  const startFirehose = useCallback(() => {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/api/firehose/ws`
    const ws = new WebSocket(wsUrl)
    wsRef.current = ws

    ws.onopen = () => setFirehoseConnected(true)
    ws.onclose = () => setFirehoseConnected(false)
    ws.onerror = () => setFirehoseConnected(false)

    ws.onmessage = (event) => {
      try {
        const evt = JSON.parse(event.data) as FirehoseEvent
        setFirehoseEvents(prev => [evt, ...prev].slice(0, 200))
      } catch {
        // skip malformed
      }
    }
  }, [])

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

    if (parsed.command === 'firehose') {
      setFirehoseEvents([])
      startFirehose()
      setOutputs(prev => [...prev, { id: nextId++, command: trimmed, type: 'firehose' }])
      return
    }

    if (parsed.command === 'unknown') {
      setOutputs(prev => [...prev, {
        id: nextId++, command: trimmed, type: 'error',
        message: `Unknown command: ${trimmed}. Type "help" for available commands.`,
      }])
      return
    }

    if (!parsed.args && parsed.command !== 'firehose') {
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
        case 'handle':
        case 'verify': {
          const result = await resolveIdentity(parsed.args).unwrap()
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'identity', identityData: result,
          }])
          break
        }
        case 'did': {
          // First resolve to get the DID, then fetch full doc
          const identity = await resolveIdentity(parsed.args).unwrap()
          if (!identity.did) {
            setOutputs(prev => [...prev, {
              id: nextId++, command: trimmed, type: 'error',
              message: 'Could not resolve DID from input',
            }])
            break
          }
          const docResult = await getDIDDocument(identity.did).unwrap()
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'did-doc', didDocData: docResult,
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
          const parts = parsed.args.split(/\s+/, 2)
          if (parts.length < 2) {
            setOutputs(prev => [...prev, {
              id: nextId++, command: trimmed, type: 'error',
              message: 'Usage: records <did> <collection>',
            }])
            break
          }
          const result = await listRecords({ did: parts[0], collection: parts[1] }).unwrap()
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'records', recordListData: result,
          }])
          break
        }
        case 'record': {
          // Parse at-uri or "did collection rkey"
          let did: string, collection: string, rkey: string
          if (parsed.args.startsWith('at://')) {
            const rest = parsed.args.slice(5)
            const parts = rest.split('/')
            did = parts[0]
            collection = parts[1]
            rkey = parts[2]
          } else {
            const parts = parsed.args.split(/\s+/, 3)
            did = parts[0]
            collection = parts[1]
            rkey = parts[2]
          }
          if (!did || !collection || !rkey) {
            setOutputs(prev => [...prev, {
              id: nextId++, command: trimmed, type: 'error',
              message: 'Usage: record <at-uri> or record <did> <collection> <rkey>',
            }])
            break
          }
          const result = await getRecord({ did, collection, rkey }).unwrap()
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'record', recordData: result,
          }])
          break
        }
        case 'permissions': {
          const result = await explainPermission(parsed.args).unwrap()
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'permission', permData: result,
          }])
          break
        }
        case 'labels': {
          const result = await getLabels(parsed.args).unwrap()
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'labels', labelData: result,
          }])
          break
        }
        case 'at-uri': {
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'at-uri', atUriData: parsed.args,
          }])
          break
        }
        default:
          setOutputs(prev => [...prev, {
            id: nextId++, command: trimmed, type: 'error',
            message: `Not implemented: ${parsed.command}`,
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
  }, [input, resolveIdentity, getDIDDocument, describeRepo, listRecords, explainPermission, getLabels, getRecord, startFirehose])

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
        {'║  Identity · Repos · Permissions · Labels     ║\n'}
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
            {output.type === 'identity' && output.identityData && (
              <IdentityView result={output.identityData} />
            )}
            {output.type === 'did-doc' && output.didDocData && (
              <DIDDocumentView result={output.didDocData} />
            )}
            {output.type === 'permission' && output.permData && (
              <PermissionView result={output.permData} />
            )}
            {output.type === 'repo' && output.repoData && (
              <RepoView result={output.repoData} />
            )}
            {output.type === 'records' && output.recordListData && (
              <RecordListView result={output.recordListData} />
            )}
            {output.type === 'record' && output.recordData && (
              <RecordView result={output.recordData} />
            )}
            {output.type === 'labels' && output.labelData && (
              <LabelView result={output.labelData} />
            )}
            {output.type === 'firehose' && (
              <FirehoseView
                events={firehoseEvents}
                connected={firehoseConnected}
                onStop={stopFirehose}
              />
            )}
            {output.type === 'at-uri' && output.atUriData && (
              <ATURIView uri={output.atUriData} />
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
        <span>atproto-did-explorer v0.2.0</span>
        <span>
          {firehoseConnected && <span className="valid">◈ firehose </span>}
          {loading ? 'resolving…' : 'ready'}
        </span>
      </div>
    </div>
  )
}
