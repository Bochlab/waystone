import { useRef, useState } from 'react'
import { Check, Copy, FileCode2, Plug } from 'lucide-react'
import { Button, CopyField, useCopy } from './ui'

const files = {
  Codex: '~/.codex/config.toml',
  'Claude Code': '.mcp.json',
  Copilot: '~/.copilot/mcp-config.json',
}
type Client = keyof typeof files

function configuration(client: Client, url: string) {
  if (client === 'Codex') return `[mcp_servers.waystone]
url = "${url}"
bearer_token_env_var = "WAYSTONE_TOKEN"`
  const server = {
    type: 'http', url,
    headers: { Authorization: 'Bearer ${WAYSTONE_TOKEN}' },
    tools: client === 'Copilot' ? ['*'] : undefined,
  }
  return JSON.stringify({ mcpServers: { waystone: server } }, null, 2)
}

function Snippet({ client, url }: { client: Client, url: string }) {
  const text = configuration(client, url)
  const code = useRef<HTMLElement>(null)
  const { copy, status } = useCopy()
  const copied = status === 'Copied'
  function select() {
    if (code.current) window.getSelection()?.selectAllChildren(code.current)
  }
  // Only the string literals, keys and table heading in the templates above.
  const parts = text.split(/("[^"]*"|\[mcp_servers\.waystone\]|[a-z_]+(?= =))/g)
  return <div className="config-snippet">
    <div className="config-toolbar">
      <FileCode2 aria-hidden="true" /><code>{files[client]}</code>
      <Button variant="ghost" onClick={() => copy(text, select)} aria-label="Copy configuration">
        {copied ? <Check /> : <Copy />}{copied ? 'Copied' : 'Copy'}
      </Button>
    </div>
    <pre><code ref={code}>{parts.map((part, i) => {
      if (i % 2 === 0) return part
      const key = !part.startsWith('"') || parts[i + 1].startsWith(':')
      return <span key={i} className={key ? 'config-key' : 'gold'}>{part}</span>
    })}</code></pre>
    <small role="status" className={copied ? 'sr-only' : ''}>{status}</small>
  </div>
}

export function MCPSetup({ enabled }: { enabled: boolean }) {
  const [client, setClient] = useState<Client>('Codex')
  const url = location.origin + '/mcp'
  return <section className="panel stack mcp">
    <div className="flex flex-wrap items-center justify-between gap-3">
      <h2><Plug />MCP setup</h2>
      <span className="mcp-state" data-enabled={enabled}>{enabled ? 'Enabled' : 'Disabled'}</span>
    </div>
    {!enabled && <p>Set <code>WAYSTONE_MCP=true</code> on the server and restart Waystone to connect.</p>}
    <CopyField label="MCP server" value={url} />
    <div className="client-switch" role="group" aria-label="MCP client">
      {(Object.keys(files) as Client[]).map(name =>
        <Button key={name} variant="ghost" aria-pressed={client === name} onClick={() => setClient(name)}>{name}</Button>)}
    </div>
    <p>Set <code>WAYSTONE_TOKEN</code> in the environment that starts {client}.
      {' '}{client === 'Claude Code' ? 'Add this configuration at the root of a trusted project.' : 'Add this configuration to your user settings.'}</p>
    <Snippet key={client} client={client} url={url} />
    <a href="https://bochlab.github.io/waystone/docs/api/#optional-mcp-server" target="_blank" rel="noreferrer">MCP guide and available tools ↗</a>
  </section>
}
