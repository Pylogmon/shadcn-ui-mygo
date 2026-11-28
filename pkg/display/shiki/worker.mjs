import { readFileSync } from "node:fs"
import { createRequire } from "node:module"
import { dirname, resolve } from "node:path"
import { createInterface } from "node:readline"
import { pathToFileURL } from "node:url"

const grammars = new Map([
  ["bash", "shellscript"], ["css", "css"], ["diff", "diff"], ["html", "html"],
  ["javascript", "javascript"], ["json", "json"], ["jsx", "jsx"], ["markdown", "markdown"],
  ["python", "python"], ["sql", "sql"], ["tsx", "tsx"], ["typescript", "typescript"], ["yaml", "yaml"],
])
const aliases = new Map([
  ["js", "javascript"], ["md", "markdown"], ["py", "python"], ["sh", "bash"],
  ["shell", "bash"], ["shellscript", "bash"], ["ts", "typescript"], ["yml", "yaml"], ["zsh", "bash"],
])
const themes = { light: "github-light", dark: "github-dark" }
const modules = createRequire(resolve("package.json"))
const load = (name) => import(pathToFileURL(modules.resolve(name)).href)
const send = (reply) => process.stdout.write(JSON.stringify(reply) + "\n")
let checkpoint

async function start() {
  const installed = JSON.parse(readFileSync(modules.resolve("shiki/package.json"), "utf8"))
  if (installed.version !== "3.23.0") {
    throw new Error("Install Shiki 3.23.0 in the worker project")
  }
  const coreModules = createRequire(modules.resolve("@shikijs/core"))
  const textmate = resolve(dirname(coreModules.resolve("@shikijs/vscode-textmate")), "../package.json")
  if (JSON.parse(readFileSync(textmate, "utf8")).version !== "10.0.2") {
    throw new Error("Use @shikijs/vscode-textmate 10.0.2 in the worker project")
  }
  const { createHighlighterCore } = await load("shiki/core")
  const { createJavaScriptRegexEngine } = await load("shiki/engine/javascript")
  const highlighter = await createHighlighterCore({
    themes: Object.values(themes).map((theme) => load(`shiki/themes/${theme}.mjs`)),
    langs: [],
    engine: createJavaScriptRegexEngine({ forgiving: true }),
  })
  const input = createInterface({ input: process.stdin })
  send({})
  try {
    for await (const line of input) {
      try {
        send(await highlight(highlighter, JSON.parse(line)))
      } catch (error) {
        send({ error: String(error.message || error) })
      }
    }
  } finally {
    highlighter.dispose()
  }
}

async function highlight(highlighter, request) {
  const name = request.language.trim().toLowerCase()
  const language = aliases.get(name) || name
  const grammar = grammars.get(language)
  if (!grammar) {
    return { unsupported: true }
  }
  if (!highlighter.getLoadedLanguages().includes(grammar)) {
    await highlighter.loadLanguage(load(`shiki/langs/${grammar}.mjs`))
  }
  const source = request.source.replaceAll("\r\n", "\n")
  let prefix = checkpoint
  if (prefix?.grammar !== grammar || !source.startsWith(prefix.source)) {
    prefix = { grammar, source: "", bytes: 0, spans: [], state: undefined }
  }
  // Remember the grammar after the last complete line. A partial line may
  // change its meaning when subsequent chunks arrive.
  const end = source.lastIndexOf("\n") + 1
  if (end > prefix.source.length) {
    const complete = source.slice(prefix.source.length, end - 1)
    const { tokens } = highlighter.codeToTokens(complete, {
      lang: grammar, themes, defaultColor: false, grammarState: prefix.state,
    })
    prefix = {
      grammar,
      source: source.slice(0, end),
      bytes: prefix.bytes + Buffer.byteLength(complete) + 1,
      spans: prefix.spans.concat(toSpans(complete, tokens, prefix.bytes)),
      state: highlighter.getLastGrammarState(tokens),
    }
  }
  const tail = source.slice(end)
  const { tokens } = highlighter.codeToTokens(tail, {
    lang: grammar, themes, defaultColor: false, grammarState: prefix.state,
  })
  const spans = prefix.spans.concat(toSpans(tail, tokens, prefix.bytes))
  checkpoint = prefix
  return { tokens: spans }
}

function toSpans(source, tokens, byteOffset) {
  const result = []
  let previousOffset = 0
  for (const row of tokens) {
    for (const { content, offset, htmlStyle } of row) {
      if (!content.length) {
        continue
      }
      if (offset < previousOffset || source.slice(offset, offset + content.length) !== content) {
        throw new Error(`Token differs from its source at ${offset}`)
      }
      byteOffset += Buffer.byteLength(source.slice(previousOffset, offset))
      const start = byteOffset
      byteOffset += Buffer.byteLength(content)
      previousOffset = offset + content.length
      result.push({ start, end: byteOffset, light: ink(htmlStyle, "light"), dark: ink(htmlStyle, "dark") })
    }
  }
  return result
}

function ink(style, appearance) {
  const prefix = `--shiki-${appearance}`
  return {
    foreground: style[prefix],
    background: style[`${prefix}-bg`],
    bold: (style[`${prefix}-font-weight`] || style["font-weight"]) === "bold",
    italic: (style[`${prefix}-font-style`] || style["font-style"]) === "italic",
  }
}

try {
  await start()
} catch (error) {
  send({ error: String(error.message || error) })
  process.exitCode = 1
}
