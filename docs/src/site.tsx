import { useEffect, useRef, useState, type FormEvent } from "react"
import { ChevronDown, Copy, Moon, Search, Sun } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible"
import { Input } from "@/components/ui/input"
import { Separator } from "@/components/ui/separator"
import { cn } from "@/lib/utils"

type Summary = {
  Slug: string
  Title: string
  Description: string
  Components: string
}

export type DocPage = Summary & {
  Root: string
  Category: string
  Source: string
  Repository: string
  Module: string
  Home: boolean
  Index: boolean
  Demo: string
  DemoHeight: string
  Example: string
  Packages: string[] | null
  Sections: { Title: string; Text: string; Code: string }[] | null
  Guides: Summary[]
  Catalog: Summary[]
}

const themeKey = "shadcn-mygo-theme"
const normalize = (text: string) => text.toLowerCase().replace(/[\s·_-]/g, "")

function ThemeToggle() {
  const [dark, setDark] = useState<boolean | null>(null)
  useEffect(() => {
    const root = document.documentElement
    const sync = () => setDark(root.dataset.mygoTheme === "dark")
    const observer = new MutationObserver(sync)
    observer.observe(root, { attributeFilter: ["data-mygo-theme"] })
    sync()
    return () => observer.disconnect()
  }, [])

  function toggle() {
    const theme = dark ? "light" : "dark"
    const root = document.documentElement
    root.dataset.mygoTheme = theme
    try {
      localStorage.setItem(themeKey, theme)
    } catch {
      // Reflect the choice in the embedded demo even if persistence is unavailable.
      for (const frame of document.querySelectorAll<HTMLIFrameElement>("[data-preview]")) {
        if (frame.contentDocument) frame.contentDocument.documentElement.dataset.mygoTheme = theme
      }
    }
  }

  return (
    <Button variant="outline" size="icon" aria-label="深色模式" aria-pressed={dark ?? false} onClick={toggle} disabled={dark === null}>
      <Moon className="dark:hidden" aria-hidden="true" />
      <Sun className="hidden dark:inline" aria-hidden="true" />
    </Button>
  )
}

function CopyButton({ id, label }: { id: string; label: string }) {
  const [feedback, setFeedback] = useState("")
  const reset = useRef<ReturnType<typeof setTimeout> | null>(null)
  useEffect(() => () => {
    if (reset.current !== null) clearTimeout(reset.current)
  }, [])

  async function copy() {
    const target = document.getElementById(id)
    if (!target) return
    try {
      await navigator.clipboard.writeText(target.textContent ?? "")
      setFeedback("已复制")
    } catch {
      const selection = getSelection()
      const range = document.createRange()
      range.selectNodeContents(target)
      selection?.removeAllRanges()
      selection?.addRange(range)
      setFeedback("已选中文本")
    }
    if (reset.current !== null) clearTimeout(reset.current)
    reset.current = setTimeout(() => setFeedback(""), 1600)
  }

  return (
    <Button variant="outline" size="sm" onClick={copy} aria-label={label}>
      <Copy aria-hidden="true" data-icon="inline-start" />
      <span aria-live="polite">{feedback || "复制"}</span>
    </Button>
  )
}

function Header({ page }: { page: DocPage }) {
  return (
    <header className="sticky top-0 z-10 border-b bg-background/95 backdrop-blur">
      <div className="wrap flex min-h-14 items-center gap-3 sm:gap-6">
        <a className="inline-flex shrink-0 items-center gap-2 font-semibold tracking-tight" href={page.Root} aria-label="shadcn/ui for MyGo 首页">
          <img className="size-7 shrink-0 rounded-md ring-1 ring-border" src={page.Root + "assets/mark.svg"} width={28} height={28} alt="" />
          <span className="hidden min-[375px]:inline">shadcn/ui <span className="hidden text-sm font-normal text-muted-foreground sm:inline">for MyGo</span></span>
        </a>
        <nav className="flex items-center gap-3 text-sm sm:gap-5" aria-label="主导航">
          <a className="nav-link" href={page.Root + "quickstart/"}>指南</a>
          <a className="nav-link" href={page.Root + "components/"}>组件</a>
        </nav>
        <div className="ml-auto flex shrink-0 items-center gap-2">
          <a className={cn(buttonVariants({ variant: "secondary", size: "sm" }), "hidden w-44 justify-start text-muted-foreground sm:inline-flex")} href={page.Root + "components/#component-search"}>
            <Search aria-hidden="true" data-icon="inline-start" /> 搜索组件
          </a>
          <a className={buttonVariants({ variant: "ghost", size: "sm" })} href={page.Repository}>GitHub</a>
          <ThemeToggle />
        </div>
      </div>
    </header>
  )
}

function Preview({ page, snippet }: { page: DocPage; snippet?: string }) {
  const frame = (
    <iframe
      title={page.Title + "的 MyGo 实时预览"}
      src={page.Root + "assets/preview.html?demo=" + page.Demo}
      height={Number(page.DemoHeight)}
      className={cn("block w-full border-0 bg-background", page.Home && "home-gallery-frame")}
      loading={page.Home ? "eager" : "lazy"}
      data-preview
    />
  )
  if (page.Home) {
    return (
      <section id="preview" className="home-gallery pb-8 sm:pb-12" aria-label="MyGo 实时预览">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-2 text-sm">
          <h2 className="font-medium">MyGo 实时预览</h2>
          <a className="text-muted-foreground underline-offset-4 hover:text-foreground hover:underline" href={page.Source}>查看 Go 源码</a>
        </div>
        {frame}
        <noscript><p>启用 JavaScript 后即可运行 WebAssembly 预览。</p></noscript>
      </section>
    )
  }

  return (
    <section id="preview" className="scroll-mt-20" aria-label={page.Title + "的组件预览"}>
      <Card size="sm" className="gap-0 overflow-hidden bg-background py-0">
        <CardHeader className="flex min-h-10 flex-row items-center justify-between gap-3 border-b px-3 py-2 sm:px-4">
          <Badge variant="secondary" className="text-xs sm:text-sm">MyGo 实时预览</Badge>
          <a className="text-sm text-muted-foreground underline-offset-4 hover:text-foreground hover:underline" href={page.Source}>预览源码</a>
        </CardHeader>
        {frame}
        <noscript><p className="px-4 py-2">启用 JavaScript 后即可运行 WebAssembly 预览。</p></noscript>
        {snippet && (
          <Collapsible className="border-t bg-muted/50">
            <CollapsibleTrigger render={<Button variant="ghost" className="mx-2 my-1.5" />}>
              查看 Go 代码 <ChevronDown aria-hidden="true" data-icon="inline-end" />
            </CollapsibleTrigger>
            <CollapsibleContent className="px-3 pb-3">
              <CodeSample id="preview-code" code={snippet} label="复制预览代码" />
            </CollapsibleContent>
          </Collapsible>
        )}
      </Card>
    </section>
  )
}

function CodeSample({ id, code, label }: { id: string; code: string; label: string }) {
  return (
    <Card size="sm" className="relative bg-muted py-0">
      <div className="absolute right-2 top-2"><CopyButton id={id} label={label} /></div>
      <CardContent className="min-w-0 px-0">
        <pre tabIndex={0} className="overflow-x-auto rounded-lg p-4 pt-12 text-sm"><code id={id}>{code}</code></pre>
      </CardContent>
    </Card>
  )
}

function Catalog({ page }: { page: DocPage }) {
  const [search, setSearch] = useState("")
  const query = normalize(search)
  const items = page.Catalog.filter(item => normalize(item.Title + " " + item.Components).includes(query))
  return (
    <>
      <form className="mb-5 max-w-md" role="search" onSubmit={(event: FormEvent) => event.preventDefault()}>
        <label className="mb-1.5 block text-sm font-medium" htmlFor="component-search">查找组件</label>
        <div className="relative">
          <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          <Input id="component-search" className="h-10 scroll-mt-20 pl-9" type="search" value={search} onChange={event => setSearch(event.target.value)} placeholder="搜索 Button、图表、Tooltip…" />
        </div>
      </form>
      <div className="grid gap-3 sm:grid-cols-2">
        {items.map(item => (
          <a className="group rounded-xl" href={page.Root + "components/" + item.Slug + "/"} key={item.Slug}>
            <Card size="sm" className="h-full transition-shadow group-hover:ring-primary/55">
              <CardHeader>
                <CardTitle className="text-base group-hover:text-primary"><h3>{item.Title}</h3></CardTitle>
                <CardDescription className="break-words">{item.Components}</CardDescription>
              </CardHeader>
            </Card>
          </a>
        ))}
      </div>
      {items.length === 0 && <p role="status" className="text-muted-foreground">没有找到匹配的组件。</p>}
    </>
  )
}

function SidebarLinks({ page }: { page: DocPage }) {
  return (
    <nav className="grid gap-0.5" aria-label="页面索引">
      <span className="px-2.5 py-1.5 text-sm font-semibold">指南</span>
      {page.Guides.map(item => (
        <a className="side-link" href={page.Root + item.Slug + "/"} aria-current={page.Slug === item.Slug ? "page" : undefined} key={item.Slug}>{item.Title}</a>
      ))}
      <Separator className="my-2.5" />
      <a className="side-link font-semibold text-foreground" href={page.Root + "components/"} aria-current={page.Index ? "page" : undefined}>组件</a>
      {page.Catalog.map(({ Slug, Title }) => (
        <a className="side-link" href={page.Root + "components/" + Slug + "/"} aria-current={page.Slug === "components/" + Slug ? "page" : undefined} key={Slug}>{Title}</a>
      ))}
    </nav>
  )
}

function Home({ page }: { page: DocPage }) {
  return (
    <main id="main" className="wrap">
      <section className="mx-auto flex max-w-4xl flex-col items-center px-2 pb-9 pt-12 text-center sm:pb-11 sm:pt-16 lg:pt-20">
        <h1 className="text-balance text-[clamp(2.4rem,5.5vw,3.65rem)] leading-[1.15] font-semibold tracking-[-.05em]">{page.Title}</h1>
        <p className="mt-4 max-w-2xl text-balance text-lg text-muted-foreground">{page.Description}</p>
        <div className="mt-6 flex flex-wrap justify-center gap-2.5">
          <a className={cn(buttonVariants({ size: "lg" }), "rounded-full px-4")} href={page.Root + "quickstart/"}>快速开始</a>
          <a className={cn(buttonVariants({ variant: "secondary", size: "lg" }), "rounded-full px-4")} href={page.Root + "components/"}>浏览组件</a>
        </div>
        <div className="mt-4 inline-flex max-w-full items-center gap-2 rounded-lg border bg-muted/50 py-1 pl-3 pr-1 text-left">
          <code id="install-command" className="min-w-0 break-all font-mono text-sm text-muted-foreground">go get {page.Module}@latest</code>
          <CopyButton id="install-command" label="复制安装命令" />
        </div>
      </section>
      <Preview page={page} />
    </main>
  )
}

function Doc({ page }: { page: DocPage }) {
  const sections = page.Sections ?? []
  const previewCode = page.Category === "组件" ? sections.findIndex(item => item.Code !== "") : -1
  return (
    <div className="docs-layout wrap min-h-[72vh]">
      <aside className="border-b py-2 md:border-r md:border-b-0 md:pr-3 md:pt-7" aria-label="文档导航">
        <Collapsible className="md:hidden">
          <CollapsibleTrigger render={<Button variant="ghost" className="w-full justify-between" />}>文档导航 <ChevronDown aria-hidden="true" /></CollapsibleTrigger>
          <CollapsibleContent className="pb-2 pt-1"><SidebarLinks page={page} /></CollapsibleContent>
        </Collapsible>
        <div className="sticky top-20 hidden md:block"><SidebarLinks page={page} /></div>
      </aside>
      <main id="main" className="mx-auto w-full min-w-0 max-w-[46rem] pb-14 pt-7 md:px-6 md:pt-10 lg:px-7">
        <nav className="mb-2 flex flex-wrap items-center gap-2 text-sm text-muted-foreground" aria-label="当前位置">
          <a href={page.Root} className="hover:text-foreground">文档</a><span aria-hidden="true">/</span>
          {page.Category === "组件" && <><a href={page.Root + "components/"} className="hover:text-foreground">组件</a><span aria-hidden="true">/</span></>}
          <span aria-current="page">{page.Title}</span>
        </nav>
        <h1 className="text-[clamp(2rem,4vw,2.65rem)] leading-tight font-semibold tracking-tight">{page.Title}</h1>
        <p className="mb-6 mt-2 text-lg text-muted-foreground">{page.Description}</p>
        {page.Index ? <Catalog page={page} /> : (
          <>
            {page.Demo && <Preview page={page} snippet={sections[previewCode]?.Code} />}
            {page.Components && <p className="mt-3 break-words text-sm text-muted-foreground">{page.Components}</p>}
            {sections.map((item, index) => (
              <section id={`section-${index}`} className="mt-8 scroll-mt-20" key={item.Title}>
                <h2 className="mb-2 text-xl font-semibold tracking-tight">{item.Title}</h2>
                <p className="text-muted-foreground">{item.Text}</p>
                {item.Code && index !== previewCode && (
                  <div className="mt-3"><CodeSample id={`code-${index}`} code={item.Code} label={"复制" + item.Title + "代码"} /></div>
                )}
              </section>
            ))}
            <section id="api" className="mt-8 scroll-mt-20">
              <h2 className="mb-2 text-xl font-semibold tracking-tight">API 与示例</h2>
              <ul className="flex flex-wrap gap-2">
                {page.Packages?.map(pkg => <li key={pkg}><a className={buttonVariants({ variant: "outline", size: "sm" })} href={`https://pkg.go.dev/${page.Module}/pkg/${pkg}`}><code>pkg/{pkg}</code></a></li>)}
                {page.Example && <li><a className={buttonVariants({ variant: "outline", size: "sm" })} href={page.Repository + "/tree/main/examples/" + page.Example}>可运行的 Go 示例</a></li>}
                {page.Slug === "components/overlays" && <li><a className={buttonVariants({ variant: "outline", size: "sm" })} href={page.Root + "desktop/"}>桌面浮层指南</a></li>}
              </ul>
            </section>
          </>
        )}
      </main>
      {!page.Index && (
        <aside className="hidden pt-10 xl:block" aria-label="本页目录">
          <nav className="sticky top-20 grid gap-2 text-sm text-muted-foreground">
            <p className="font-medium text-foreground">本页目录</p>
            {page.Demo && <a className="nav-link" href="#preview">组件预览</a>}
            {sections.map((item, index) => <a className="nav-link" href={`#section-${index}`} key={item.Title}>{item.Title}</a>)}
            <a className="nav-link" href="#api">API 与示例</a>
          </nav>
        </aside>
      )}
    </div>
  )
}

export function Site({ page }: { page: DocPage }) {
  return (
    <>
      <a className="skip-link" href="#main">跳到正文</a>
      <Header page={page} />
      {page.Home ? <Home page={page} /> : <Doc page={page} />}
      <footer className="border-t">
        <div className="wrap flex flex-wrap justify-between gap-3 py-5 text-sm text-muted-foreground">
          <span>shadcn/ui for MyGo</span>
          <div className="flex gap-4">
            <a className="nav-link" href={page.Repository}>源码</a>
            <a className="nav-link" href={page.Repository + "/issues"}>反馈</a>
            <a className="nav-link" href={page.Repository + "/blob/main/THIRD_PARTY_NOTICES.md"}>第三方声明</a>
          </div>
        </div>
      </footer>
    </>
  )
}
