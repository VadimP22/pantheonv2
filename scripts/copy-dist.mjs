import { cpSync, existsSync, mkdirSync, readdirSync } from "node:fs"
import { join } from "node:path"

const src = join("frontend", "dist")
if (!existsSync(join(src, "index.html"))) {
  process.stderr.write("Сначала собери UI: pnpm run build:ui (нет frontend/dist/index.html)\n")
  process.exit(1)
}
const dst = join("backend", "internal", "webui", "dist")
mkdirSync(dst, { recursive: true })
let count = 0
for (const name of readdirSync(src)) {
  cpSync(join(src, name), join(dst, name), { recursive: true })
  count++
}
process.stdout.write("webui dist: " + count + " файлов в backend/internal/webui/dist\n")