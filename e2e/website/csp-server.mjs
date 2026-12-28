// Serves `website/dist` with the production CSP of the jotti.rocks site, parsed from
// `reverse-proxy/Caddyfile.rocks` at runtime so it cannot drift.

import { createServer } from 'node:http'
import { readFile, stat } from 'node:fs/promises'
import { extname, join, normalize, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const repoRoot = resolve(fileURLToPath(new URL('../..', import.meta.url)))
const rocksCaddyfile = join(repoRoot, 'reverse-proxy', 'Caddyfile.rocks')

const CONTENT_TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.xml': 'application/xml; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.webp': 'image/webp',
  '.woff2': 'font/woff2',
  '.ico': 'image/x-icon',
  '.txt': 'text/plain; charset=utf-8',
  '.wasm': 'application/wasm',
  '.map': 'application/json; charset=utf-8',
}

// Only the jotti.rocks site carries `'wasm-unsafe-eval'` (for Pagefind), so it identifies the header.
async function readProductionCsp() {
  const conf = await readFile(rocksCaddyfile, 'utf8')
  const matches = [
    ...conf.matchAll(/header\s+Content-Security-Policy\s+"([^"]+)"/g),
  ]
  const csp = matches
    .map((m) => m[1])
    .find((value) => value.includes("'wasm-unsafe-eval'"))
  if (!csp) {
    throw new Error(`jotti.rocks CSP not found in ${rocksCaddyfile}`)
  }
  return csp
}

export async function startStaticServer(distDir) {
  const root = resolve(distDir)
  const cspHeader = await readProductionCsp()

  const server = createServer(async (req, res) => {
    try {
      const urlPath = decodeURIComponent(
        new URL(req.url, 'http://localhost').pathname,
      )
      let filePath = normalize(join(root, urlPath))
      if (!filePath.startsWith(root)) {
        res.writeHead(403).end('Forbidden')
        return
      }
      let info = await stat(filePath).catch(() => null)
      if (info?.isDirectory()) {
        filePath = join(filePath, 'index.html')
        info = await stat(filePath).catch(() => null)
      }
      if (!info) {
        res
          .writeHead(404, { 'Content-Security-Policy': cspHeader })
          .end('Not found')
        return
      }
      const body = await readFile(filePath)
      res.writeHead(200, {
        'Content-Type':
          CONTENT_TYPES[extname(filePath)] ?? 'application/octet-stream',
        'Content-Security-Policy': cspHeader,
      })
      res.end(body)
    } catch (err) {
      res.writeHead(500).end(String(err))
    }
  })

  await new Promise((res) => server.listen(0, '127.0.0.1', res))
  const { port } = server.address()
  return {
    url: `http://127.0.0.1:${port}`,
    close: () => new Promise((res) => server.close(res)),
  }
}
