import { defineConfig } from '@playwright/test'
import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const address = '127.0.0.1:19464'
const baseURL = 'http://' + address
const data = mkdtempSync(join(tmpdir(), 'waystone-e2e-'))
process.on('exit', () => rmSync(data, { recursive: true, force: true }))

export default defineConfig({
  workers: 1,
  use: { baseURL, screenshot: 'only-on-failure' },
  webServer: {
    command: '../waystone',
    url: baseURL + '/readyz',
    env: {
      WAYSTONE_ADDR: address,
      WAYSTONE_DATA: data,
      WAYSTONE_BASE_URL: baseURL,
      WAYSTONE_SETUP_KEY: '',
      WAYSTONE_DATABASE_URL: '',
      WAYSTONE_KUBERNETES_NAMESPACES: '',
      WAYSTONE_KUBERNETES_RESOURCES: '',
      WAYSTONE_DOCKER_URL: '',
      WAYSTONE_OIDC_ISSUER: '',
      WAYSTONE_OIDC_CLIENT_ID: '',
      WAYSTONE_OIDC_CLIENT_SECRET: '',
      WAYSTONE_MCP: 'true',
    },
    gracefulShutdown: { signal: 'SIGTERM', timeout: 3000 },
  },
})
