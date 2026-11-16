import { spawn } from 'node:child_process'
import { randomBytes } from 'node:crypto'
import { cp, mkdir, mkdtemp, rm } from 'node:fs/promises'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { dirname, join, relative, resolve, sep } from 'node:path'
import { fileURLToPath } from 'node:url'

const webDirectory = resolve(dirname(fileURLToPath(import.meta.url)), '../..')
const repositoryDirectory = resolve(webDirectory, '..')
const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  ?? join(repositoryDirectory, 'docs/evidence/minecraft-panel-production-readiness/playwright')
const sourceEntries = ['Makefile', '.go-version', '.node-version', 'go.mod', 'go.sum', 'cmd', 'internal', 'web']
const excludedDirectories = new Set([
  'web/node_modules',
  'web/dist',
  'web/coverage',
  'web/.playwright',
  'web/.stryker-tmp',
  'web/test-results',
  'web/playwright-report',
])

let activeProcess
let interruptedWith = 0
function interrupt(signal) {
  interruptedWith ||= signal === 'SIGINT' ? 130 : 143
  activeProcess?.kill(signal)
}

async function availablePort() {
  const server = createServer()
  await new Promise((resolveListen, rejectListen) => {
    server.once('error', rejectListen)
    server.listen(0, '127.0.0.1', resolveListen)
  })
  const address = server.address()
  if (!address || typeof address === 'string') throw new Error('Could not reserve a local E2E port.')
  const port = address.port
  await new Promise((resolveClose, rejectClose) => {
    server.close(error => error ? rejectClose(error) : resolveClose())
  })
  return port
}

function run(command, args, options) {
  const child = spawn(command, args, { ...options, stdio: 'inherit' })
  activeProcess = child
  return new Promise((resolveExit, rejectExit) => {
    child.once('error', rejectExit)
    child.once('exit', code => {
      if (activeProcess === child) activeProcess = undefined
      resolveExit(code ?? 1)
    })
  })
}

async function copyApplication(destination) {
  const excluded = (sourcePath) => {
    const path = relative(repositoryDirectory, sourcePath).split(sep).join('/')
    if (!path) return true
    if (path.split('/').some(part => part === '.env' || part.startsWith('.env.'))) return false
    return ![...excludedDirectories].some(directory => path === directory || path.startsWith(`${directory}/`))
  }
  await mkdir(destination, { recursive: true })
  for (const entry of sourceEntries) {
    await cp(join(repositoryDirectory, entry), join(destination, entry), { recursive: true, filter: excluded })
  }
  await mkdir(join(destination, 'bin'), { recursive: true })
}

if (process.platform !== 'win32' && process.getuid() === 0) {
  throw new Error('Run the panel E2E workflow as a non-root user.')
}

const runDirectory = await mkdtemp(join(tmpdir(), 'new-empire-e2e-'))
const appDirectory = join(runDirectory, 'app')
const dataDirectory = join(runDirectory, 'data')
process.once('SIGINT', () => interrupt('SIGINT'))
process.once('SIGTERM', () => interrupt('SIGTERM'))

try {
  await mkdir(evidenceDirectory, { recursive: true })
  await copyApplication(appDirectory)
  const buildStatus = await run('make', ['build'], {
    cwd: appDirectory,
    env: { ...process.env, CI: '1', GOTOOLCHAIN: 'go1.27.4' },
  })
  if (buildStatus !== 0) {
    process.exitCode = interruptedWith || buildStatus
  } else {
    const port = await availablePort()
    const baseURL = `http://127.0.0.1:${port}`
    process.exitCode = await run('playwright', ['test', ...process.argv.slice(2)], {
      cwd: webDirectory,
      env: {
        ...process.env,
        NEC_E2E_APP_DIR: appDirectory,
        NEC_E2E_BASE_URL: baseURL,
        NEC_E2E_DATA_DIR: dataDirectory,
        NEC_E2E_EVIDENCE_DIR: evidenceDirectory,
        NEC_E2E_USERNAME: `e2e-${randomBytes(6).toString('hex')}`,
        NEC_E2E_PASSWORD: randomBytes(24).toString('base64url'),
      },
    })
  }
} finally {
  await rm(runDirectory, { recursive: true, force: true })
}

