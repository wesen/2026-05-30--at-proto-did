const COMMANDS: Record<string, { name: string; desc: string; usage: string }> = {
  resolve: {
    name: 'resolve',
    desc: 'Resolve a handle or DID, showing all resolution steps',
    usage: 'resolve <handle-or-did>',
  },
  did: {
    name: 'did',
    desc: 'Fetch and parse a DID document with field annotations',
    usage: 'did <did-or-handle>',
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
  record: {
    name: 'record',
    desc: 'Fetch a single record by AT-URI or components',
    usage: 'record <at-uri> | record <did> <collection> <rkey>',
  },
  permissions: {
    name: 'permissions',
    desc: 'Parse and explain a permission scope string',
    usage: 'permissions <scope-string>',
  },
  labels: {
    name: 'labels',
    desc: 'Show moderation labels for an account',
    usage: 'labels <did>',
  },
  'at-uri': {
    name: 'at-uri',
    desc: 'Parse and explain an AT-URI',
    usage: 'at-uri <at-uri>',
  },
  firehose: {
    name: 'firehose',
    desc: 'Start monitoring the firehose for identity events',
    usage: 'firehose',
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
  if (!args && command !== 'help' && command !== 'clear' && command !== 'firehose') {
    return { command: 'resolve', args: command }
  }

  return { command: 'unknown', args: trimmed }
}

export { COMMANDS }
