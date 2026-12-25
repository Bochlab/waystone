import { expect, test } from '@playwright/test'
import { execFile } from 'node:child_process'
import { promisify } from 'node:util'
import { curl, idVariable, mcp, rest, toolCall } from '../site/reference.mjs'

type Operation = { title: string, method?: string, path?: string, tool?: string, response?: unknown,
  fields?: Record<string, [string, string]>, required?: string[], args?: Record<string, unknown> }
const run = promisify(execFile)
const credentials = { username: 'owner', password: 'test-only-passphrase' }

// Every documented field must come back with the documented type. Values and extra fields can differ.
function checkShape(documented: any, actual: any, path: string) {
  const kind = (value: unknown) => value === null ? 'null' : Array.isArray(value) ? 'array' : typeof value
  expect(kind(actual), path).toBe(kind(documented))
  if (Array.isArray(documented)) {
    // Sources and suggestions depend on the installation, so an empty list is fine.
    if (documented.length && actual.length) checkShape(documented[0], actual[0], path + '[0]')
  } else if (path.startsWith('Get usage.')) {
    // These objects are keyed by ID.
    expect(Object.values(actual).every(count => typeof count === 'number'), path).toBe(true)
  } else if (kind(documented) === 'object') {
    for (const key of Object.keys(documented)) {
      expect(actual, path).toHaveProperty([key])
      checkShape(documented[key], actual[key], path + '.' + key)
    }
  }
}

// Create first and delete last so that the examples in between have something to work on.
// An import would conflict with the created shortcut.
function rank({ title, method, path = '' }: Operation) {
  if (/^Create /.test(title)) return 0
  if (method === 'DELETE') return 2
  return path.startsWith('/api/import') ? 3 : 1
}

test('the published REST and MCP examples work', async ({ request, baseURL }) => {
  expect((await request.post('/api/setup', { data: credentials })).status()).toBe(204)
  const { token } = await (await request.post('/api/tokens', { data: { name: 'Examples' } })).json()
  const env: Record<string, string> = { PATH: process.env.PATH!, WAYSTONE_URL: baseURL!, WAYSTONE_TOKEN: token }

  await test.step('REST', async () => {
    const operations = Object.entries(rest).flatMap(([group, list]) =>
      (list as Operation[]).map(op => ({ op, variable: idVariable(group) })))
    operations.sort((a, b) => rank(a.op) - rank(b.op))
    for (const { op, variable } of operations) {
      await test.step(op.title, async () => {
        const { stdout } = await run('sh', ['-c', curl(op, variable)], { env })
        if (op.response === undefined) return expect(stdout).toBe('')
        if (typeof op.response === 'string') return expect(stdout).toBe(op.response)
        const result = JSON.parse(stdout)
        checkShape(op.response, result, op.title)
        if (/^Create /.test(op.title)) env[variable] = result.id
      })
    }
  })

  await test.step('MCP', async () => {
    const send = async (data: object) => {
      const response = await request.post('/mcp', { data, headers: {
        Authorization: 'Bearer ' + token, Accept: 'application/json, text/event-stream', 'MCP-Protocol-Version': '2025-11-25',
      } })
      expect(response.status()).toBe(200)
      return (await response.json()).result
    }
    const documented = Object.values(mcp).flat() as Operation[]
    const { tools } = await send({ jsonrpc: '2.0', id: 1, method: 'tools/list' })
    expect(tools.map((tool: any) => tool.name).sort()).toEqual(documented.map(op => op.tool).sort())
    for (const op of documented) {
      const { properties = {}, required = [] } = tools.find((tool: any) => tool.name === op.tool).inputSchema
      const types = Object.fromEntries(Object.entries<any>(properties).map(([name, { type, items }]) => {
        // Go pointers and slices can also be null. That is not worth a word in the reference.
        const [base] = [type].flat().filter((value: string) => value !== 'null')
        return [name, base === 'array' ? items.type + '[]' : base]
      }))
      // Both shortcut tools share one schema, so the server itself checks that only an update has an ID.
      if (op.tool === 'create_shortcut') { delete types.id; delete types.editVersion }
      const needed = (op.required ?? []).filter(name => op.tool !== 'update_shortcut' || name !== 'id')
      expect.soft(types, op.tool).toEqual(Object.fromEntries(Object.entries(op.fields ?? {}).map(([name, [type]]) => [name, type])))
      expect.soft([...required].sort(), op.tool).toEqual(needed.sort())
    }

    // The import example saved the same shortcut.
    for (const { id } of await (await request.get('/api/shortcuts')).json()) await request.delete('/api/shortcuts/' + id)
    const ids: Record<string, string> = {}
    const steps = [...documented].sort((a, b) => Number(!/^(create|save)_/.test(a.tool!)) - Number(!/^(create|save)_/.test(b.tool!)))
    for (const op of steps) {
      await test.step(op.tool!, async () => {
        const call = toolCall(op)
        const group = op.tool!.endsWith('provider') ? 'provider' : 'shortcut'
        if (call.params.arguments.id) call.params.arguments = { ...call.params.arguments, id: ids[group] }
        const { isError, content } = await send(call)
        expect(isError, content[0].text).toBeFalsy()
        const result = JSON.parse(content[0].text)
        checkShape(op.response, result, op.tool!)
        if (/^(create|save)_/.test(op.tool!)) ids[group] = result.id
      })
    }
  })
})
