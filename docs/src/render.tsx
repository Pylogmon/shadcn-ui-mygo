import { mkdir, readFile, writeFile } from "node:fs/promises"
import { join } from "node:path"
import { renderToStaticMarkup, renderToString } from "react-dom/server"
import { Site, type DocPage } from "@/site"

const pages: DocPage[] = JSON.parse(await readFile("../build/docs-pages.json", "utf8"))
for (const page of pages) {
  const head = renderToStaticMarkup(
    <head>
      <meta charSet="utf-8" />
      <meta name="viewport" content="width=device-width, initial-scale=1" />
      <meta name="description" content={page.Description} />
      <title>{page.Home ? "shadcn/ui for MyGo" : page.Title + " · shadcn/ui for MyGo"}</title>
      <link rel="icon" type="image/svg+xml" href={page.Root + "assets/mark.svg"} />
      <link rel="stylesheet" href={page.Root + "assets/site.css"} />
    </head>
  )
  const theme = `<script src="${page.Root}assets/theme.js"></script>`
  const data = JSON.stringify(page).replaceAll("<", "\\u003c")
  const client = `<script type="module" src="${page.Root}assets/site.js"></script>`
  const markup = renderToString(<Site page={page} />)
  const directory = join("../build/docs", page.Slug)
  await mkdir(directory, { recursive: true })
  await writeFile(join(directory, "index.html"), `<!doctype html><html lang="zh-Hans">${head.replace("</head>", theme + "</head>")}<body><div id="root">${markup}</div><script id="page-data" type="application/json">${data}</script>${client}</body></html>\n`)
}
