import { spawn, spawnSync } from "node:child_process"
import { existsSync } from "node:fs"
import { dirname, join } from "node:path"
import { fileURLToPath } from "node:url"

const rootDir = dirname(dirname(fileURLToPath(import.meta.url)))
const backendDir = join(rootDir, "backend")
const frontendDir = join(rootDir, "frontend")
const isWindows = process.platform === "win32"
const children = []
let stopping = false

function platformCommand(command, args) {
  if (!isWindows) {
    return { command, args }
  }
  return {
    command: "cmd.exe",
    args: ["/d", "/s", "/c", [command, ...args].join(" ")],
  }
}

function runSync(command, args, cwd) {
  const resolved = platformCommand(command, args)
  return spawnSync(resolved.command, resolved.args, {
    cwd,
    stdio: "inherit",
  })
}

if (!existsSync(join(frontendDir, "node_modules"))) {
  process.stderr.write("dev: нет frontend/node_modules. Сначала выполните: pnpm run install:ui\n")
  process.exit(1)
}

if (!existsSync(join(frontendDir, "src", "shared", "generated", "dto.ts"))) {
  process.stdout.write("dev: нет сгенерированных DTO — запускаю generate\n")
  const generated = runSync("pnpm", ["run", "generate"], rootDir)
  if (generated.status !== 0) {
    process.exit(generated.status ?? 1)
  }
}

function terminate(child) {
  if (child.exitCode !== null || child.signalCode !== null) {
    return
  }
  if (isWindows && child.pid !== undefined) {
    spawnSync("taskkill", ["/pid", String(child.pid), "/T", "/F"], { stdio: "ignore" })
    return
  }
  child.kill("SIGTERM")
}

function shutdown(code) {
  if (stopping) {
    return
  }
  stopping = true
  process.exitCode = code
  for (const child of children) {
    terminate(child)
  }
  if (!isWindows) {
    const forceTimer = setTimeout(() => {
      for (const child of children) {
        if (child.exitCode === null && child.signalCode === null) {
          child.kill("SIGKILL")
        }
      }
    }, 3000)
    forceTimer.unref()
  }
}

function start(name, command, args, cwd) {
  const resolved = platformCommand(command, args)
  const child = spawn(resolved.command, resolved.args, {
    cwd,
    stdio: "inherit",
  })
  child.on("error", (error) => {
    process.stderr.write(`dev: не удалось запустить ${name}: ${error.message}\n`)
    shutdown(1)
  })
  child.on("exit", (code, signal) => {
    if (stopping) {
      return
    }
    const detail = signal ? `сигнал ${signal}` : `код ${code}`
    process.stderr.write(`dev: ${name} завершился (${detail})\n`)
    shutdown(code ?? 0)
  })
  children.push(child)
  return child
}

process.on("SIGINT", () => shutdown(0))
process.on("SIGTERM", () => shutdown(0))
if (isWindows) {
  process.on("SIGBREAK", () => shutdown(0))
}

start("backend", "go", ["run", "."], backendDir)
start("frontend", "pnpm", ["run", "dev"], frontendDir)
