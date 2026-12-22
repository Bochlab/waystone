import { useRef, useState, type ReactNode } from 'react'
import { Check, Copy, FileCode2, Plug } from 'lucide-react'
import { Button, CopyField, useCopy } from './ui'

type Example = { title: string, text: string, hint?: ReactNode }

function Snippet({ title, text, copyLabel }: Example & { copyLabel: string }) {
  const code = useRef<HTMLElement>(null)
  const { copy, copied, message } = useCopy()
  function select() {
    if (code.current) window.getSelection()?.selectAllChildren(code.current)
  }
  // Highlight only the keys, flags and string literals in these fixed examples.
  const parts = text.split(/("[^"]*"|\[mcp_servers\.waystone\]|^(?:[ \t]*- )?[ \t]*[\w./-]+(?= *[:=])|(?<=\s)--?[\w-]+)/gm)
  return <div className="config-snippet">
    <div className="config-toolbar">
      <FileCode2 aria-hidden="true" /><code>{title}</code>
      <Button variant="ghost" onClick={() => copy(text, select)} aria-label={'Copy ' + copyLabel}>
        {copied ? <Check /> : <Copy />}{copied ? 'Copied' : 'Copy'}
      </Button>
    </div>
    <pre><code ref={code}>{parts.map((part, i) => {
      if (i % 2 === 0) return part
      const key = !part.startsWith('"') || parts[i + 1].startsWith(':')
      return <span key={i} className={key ? 'config-key' : 'gold'}>{part}</span>
    })}</code></pre>
    {message}
  </div>
}

function Examples({ label, items, copyLabel, children }: {
  label: string, items: Record<string, Example>, copyLabel?: string, children?: ReactNode
}) {
  const names = Object.keys(items)
  const [choice, setChoice] = useState(names[0])
  const { title, hint, text } = items[choice]
  return <div className="example-layout">
    <div className="stack">
      <div className="example-switch" role="group" aria-label={label}>
        {names.map(name =>
          <Button key={name} variant="ghost" aria-pressed={choice === name} onClick={() => setChoice(name)}>{name}</Button>)}
      </div>
      {hint && <p>{hint}</p>}
      {children}
    </div>
    <Snippet key={choice} title={title} text={text} copyLabel={copyLabel ?? title} />
  </div>
}

export function MCPSetup({ enabled }: { enabled: boolean }) {
  const url = location.origin + '/mcp'
  const json = (tools?: string[]) => JSON.stringify({ mcpServers: { waystone: {
    type: 'http', url, headers: { Authorization: 'Bearer ${WAYSTONE_TOKEN}' }, tools,
  } } }, null, 2)
  return <section className="panel stack mcp">
    <div className="flex flex-wrap items-center justify-between gap-3">
      <h2><Plug />MCP setup</h2>
      <span className="mcp-state" data-enabled={enabled}>{enabled ? 'Enabled' : 'Disabled'}</span>
    </div>
    {!enabled && <p>Set <code>WAYSTONE_MCP=true</code> on the server and restart Waystone to connect.</p>}
    <CopyField label="MCP server" value={url} />
    <p>Set <code>WAYSTONE_TOKEN</code> to your API token in the environment that starts your client.</p>
    <Examples label="MCP client" copyLabel="configuration" items={{
      Codex: {
        title: '~/.codex/config.toml',
        hint: 'Add this server to your Codex configuration.',
        text: `[mcp_servers.waystone]
url = "${url}"
bearer_token_env_var = "WAYSTONE_TOKEN"`,
      },
      'Claude Code': {
        title: '.mcp.json', text: json(),
        hint: 'Save this file at the root of a trusted project.',
      },
      Copilot: { title: '~/.copilot/mcp-config.json', text: json(['*']), hint: 'Use your Copilot user settings. Merge the entry if other servers exist.' },
    }} />
    <div className="flex flex-wrap gap-3">
      <a href="https://waystone.bochlab.dev/docs/api/#optional-mcp-server" target="_blank" rel="noreferrer">MCP setup guide ↗</a>
      <a href="https://waystone.bochlab.dev/api/mcp/" target="_blank" rel="noreferrer">Tool reference ↗</a>
    </div>
  </section>
}

export function RestExamples() {
  const command = `curl -sS --fail-with-body \\
  "${location.origin}/api/shortcuts" \\
  -H "Authorization: Bearer $WAYSTONE_TOKEN"`
  return <details>
    <summary>Try the API with curl</summary>
    <div className="stack mt-4">
      <p>Set <code>WAYSTONE_TOKEN</code> in your shell. Use HTTPS outside localhost.</p>
      <Examples label="REST example" items={{
        Search: {
          title: 'Search shortcuts',
          text: `${command} \\
  -G --data-urlencode "q=photos"`,
        },
        'Create link': {
          title: 'Create personal shortcut',
          hint: <>Use a read/write token. Replace the URL before running. This creates a personal <kbd>go photos</kbd> shortcut.</>,
          text: `${command} \\
  --json '{
    "provider": "go",
    "keyword": "photos",
    "name": "Photos",
    "url": "https://photos.example.com/",
    "personal": true
  }'`,
        },
      }} />
      <a href="https://waystone.bochlab.dev/api/" target="_blank" rel="noreferrer">All endpoints ↗</a>
    </div>
  </details>
}

export function DiscoveryExamples() {
  return <details>
    <summary>Docker labels and Kubernetes annotations</summary>
    <Examples label="Discovery source" items={{
      'Docker Compose': {
        title: 'compose.yaml',
        hint: <>Connect a <a href="https://waystone.bochlab.dev/docs/discovery/#docker-compose" target="_blank" rel="noreferrer">restricted Docker proxy ↗</a>.
          {' '}Merge these labels into the service you want to open, then redeploy it. You can reuse a simple Traefik Host rule.</>,
        text: `labels:
  waystone.keyword: photos
  waystone.name: Immich
  waystone.category: Media
  waystone.url: https://photos.example.com/`,
      },
      Kubernetes: {
        title: 'Route metadata',
        hint: <>Choose the <a href="https://waystone.bochlab.dev/docs/discovery/#kubernetes" target="_blank" rel="noreferrer">namespaces and route types in Helm ↗</a>.
          {' '}Merge these annotations into an Ingress, an HTTPRoute served by Cilium or another gateway, or a Traefik IngressRoute.</>,
        text: `metadata:
  annotations:
    waystone.bochlab.dev/keyword: photos
    waystone.bochlab.dev/name: Immich
    waystone.bochlab.dev/category: Media
    waystone.bochlab.dev/url: https://photos.example.com/`,
      },
    }}>
      <p>Only watch services you trust. Anyone who can edit this metadata can publish shared links.</p>
      <p>Replace the URL or omit it for a single HTTPS host at the root path. Waystone checks once a minute. Try <kbd>go photos</kbd> after the next sync.</p>
    </Examples>
  </details>
}

export function OIDCExample({ callback }: { callback: string }) {
  return <details>
    <summary>Server configuration</summary>
    <div className="example-layout">
      <div className="stack">
        <p>Register a confidential web client with the exact redirect URI above. Restrict access to the people you want to allow.</p>
        <dl>
          <dt>Grant</dt><dd>Authorization code with PKCE (S256)</dd>
          <dt>Scopes</dt><dd><code>openid profile email</code></dd>
        </dl>
        <p>Use your public HTTPS origin, exact issuer and assigned client ID. Store the secret privately on the server. Enable sign-in, restart Waystone and test in a private window.</p>
      </div>
      <Snippet title="Waystone environment" copyLabel="OIDC configuration" text={`WAYSTONE_BASE_URL=${callback.replace(/\/auth\/callback$/, '')}
WAYSTONE_OIDC_ISSUER=https://id.example.com
WAYSTONE_OIDC_CLIENT_ID=waystone
WAYSTONE_OIDC_CLIENT_SECRET=replace-with-client-secret`} />
    </div>
  </details>
}

export function ImportExamples() {
  const link = { provider: 'go', keyword: 'bookmark', name: 'Waystone guide', url: 'https://waystone.bochlab.dev/docs/', personal: true }
  return <details>
    <summary>Example import files</summary>
    <Examples label="File format" items={{
      YAML: {
        title: 'shortcuts.yaml',
        text: `version: 1
shortcuts:
  - provider: go
    keyword: bookmark
    name: Waystone guide
    url: https://waystone.bochlab.dev/docs/
    personal: true`,
      },
      JSON: { title: 'shortcuts.json', text: JSON.stringify({ version: 1, shortcuts: [link] }, null, 2) },
    }}>
      <p>Save one example as a file, edit the fields and choose it below. It adds one personal shortcut under <kbd>go</kbd>.</p>
      <p>Use an existing provider. Each account can have up to 1,000 personal shortcuts.</p>
    </Examples>
  </details>
}
