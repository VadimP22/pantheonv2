import { spawnSync } from "node:child_process"

const result = spawnSync("tygo", ["--version"], { stdio: "ignore" })
if (result.error && result.error.code === "ENOENT") {
  process.stderr.write("tygo не найден в PATH. Установи: <команда установки tygo от пользователя>\n")
  process.exit(1)
}
if (result.status !== 0) {
  process.stderr.write("tygo есть, но завершился с кодом " + result.status + "\n")
  process.exit(result.status || 1)
}