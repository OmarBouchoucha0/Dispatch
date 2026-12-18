import { cpSync, existsSync, mkdirSync, rmSync } from "node:fs"
import { dirname, resolve } from "node:path"
import { fileURLToPath } from "node:url"

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..")
const monacoSource = resolve(frontendRoot, "node_modules/monaco-editor/min/vs")
const monacoPublic = resolve(frontendRoot, "public/monaco/vs")

if (!existsSync(monacoSource)) {
  throw new Error("Monaco Editor files are missing. Install frontend dependencies first.")
}

rmSync(resolve(frontendRoot, "public/monaco"), { recursive: true, force: true })
mkdirSync(dirname(monacoPublic), { recursive: true })
cpSync(monacoSource, monacoPublic, { recursive: true })
