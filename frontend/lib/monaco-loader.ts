import { loader } from "@monaco-editor/react"

// Serve Monaco from this app so the editor also works on networks that block
// third-party CDNs.
loader.config({ paths: { vs: "/monaco/vs" } })

export { loader }
