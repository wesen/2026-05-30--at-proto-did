const COMMANDS: Record<string, { name: string; desc: string; usage: string }> = {
  resolve: {
    name: 'resolve',
    desc: 'Resolve a handle or DID, showing all resolution steps',
    usage: 'resolve <handle-or-did>',
  },
  did: {
    name: 'did',
    desc: 'Fetch and parse a DID document',
    usage: 'did <did>',
  },
  handle: {
    name: 'handle',
    desc: 'Show handle resolution steps (DNS + HTTPS)',
    usage: 'handle <handle>',
  },
  verify: {
    name: 'verify',
    desc: 'Bidirectional handle verification only',
    usage: 'verify <handle>',
  },
  repo: {
    name: 'repo',
    desc: 'Describe a repository (collections, handle verification)',
    usage: 'repo <did>',
  },
  records: {
    name: 'records',
    desc: 'List records in a collection',
    usage: 'records <did> <collection>',
  },
  permissions: {
    name: 'permissions',
    desc: 'Parse and explain a permission scope string',
    usage: 'permissions <scope-string>',
  },
  help: {
    name: 'help',
    desc: 'Show available commands',
    usage: 'help',
  },
  clear: {
    name: 'clear',
    desc: 'Clear the terminal output',
    usage: 'clear',
  },
}

export interface ParsedCommand {
  command: string
  args: string
}

export function parseCommand(input: string): ParsedCommand | null {
  const trimmed = input.trim()
  if (!trimmed) return null

  const parts = trimmed.split(/\s+/, 2)
  const command = parts[0].toLowerCase()
  const args = parts[1] || ''

  if (command in COMMANDS) {
    return { command, args }
  }

  // Treat unknown single tokens as resolve (convenience)
  if (!args && command !== 'help' && command !== 'clear') {
    return { command: 'resolve', args: command }
  }

  return { command: 'unknown', args: trimmed }
}

export { COMMANDS }
