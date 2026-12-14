import { rmSync } from "node:fs"

rmSync("frontend/dist", { recursive: true, force: true })
rmSync("backend/internal/webui/dist", { recursive: true, force: true })
process.stdout.write("clean: frontend/dist и backend/internal/webui/dist удалены\n")