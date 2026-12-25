import { defineConfig } from '@playwright/test'
import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const data = mkdtempSync(join(tmpdir(), 'waystone-e2e-'))
process.on('exit', () => rmSync(data, { recursive: true, force: true }))

// Each setup flow owns an empty database. Run the longer management suite once.
// The reference project only sends requests and opens no browser.
const projects = ['management', 'chromium', 'firefox', 'webkit', 'reference'] as const
export default defineConfig({
  workers: 3,
  use: { screenshot: 'only-on-failure' },
  projects: projects.map((name, i) => {
    const address = '127.0.0.1:' + (19464 + i)
    const baseURL = 'http://' + address
    return {
      name,
      ...(name === 'management' ? { testIgnore: /(core|reference)\.spec/ } : { testMatch: name === 'reference' ? 'reference.spec.ts' : 'core.spec.ts' }),
      use: { baseURL, browserName: name === 'management' || name === 'reference' ? 'chromium' : name },
      webServer: {
        command: '../waystone',
        url: baseURL + '/readyz',
        env: {
          WAYSTONE_ADDR: address, WAYSTONE_DATA: join(data, name), WAYSTONE_BASE_URL: baseURL,
          WAYSTONE_SETUP_KEY: '', WAYSTONE_DATABASE_URL: '', WAYSTONE_KUBERNETES_NAMESPACES: '',
          WAYSTONE_KUBERNETES_RESOURCES: '', WAYSTONE_DOCKER_URL: '', WAYSTONE_TRUSTED_PROXIES: '',
          WAYSTONE_ALLOWED_HOSTS: '', WAYSTONE_OIDC_ISSUER: '', WAYSTONE_OIDC_CLIENT_ID: '',
          WAYSTONE_OIDC_CLIENT_SECRET: '', WAYSTONE_MCP: 'true', WAYSTONE_METRICS: name === 'reference' ? 'true' : '',
        },
        gracefulShutdown: { signal: 'SIGTERM', timeout: 3000 },
      },
    }
  }),
})
