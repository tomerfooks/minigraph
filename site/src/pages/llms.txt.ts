// llms.txt (https://llmstxt.org): a plain-text map of the site for AI assistants.
// Built from the tutorial index, so a new tutorial is listed without editing this.
import type { APIRoute } from 'astro'
import { tutorials } from '../data/tutorials'

export const intro = (site: URL) => `# MiniGraph

> A LangGraph-shaped graph engine for building AI agents in Go. 420 lines, zero dependencies, MIT. Nodes are \`func(ctx, S) (S, error)\` over one typed state; routers pick the next node at run time; cycles, checkpoints, interrupts (human-in-the-loop) and parallel fan-out are built in. Token streaming, model bindings, per-key reducers and retry policies are out of scope on purpose.

Install: \`go get github.com/tomerfooks/minigraph\` (Go 1.24+). Source: https://github.com/tomerfooks/minigraph

## Docs

- [API reference](${new URL('/api', site)}): the whole API with the guarantee behind each piece
- [FAQ](${new URL('/faq', site)}): models, human-in-the-loop, persistence, errors, parallelism, production use
- [MiniGraph vs LangGraph](${new URL('/vs-langgraph', site)}): every LangGraph concept mapped to Go
- [Go AI agent frameworks compared](${new URL('/go-agent-frameworks', site)}): Eino, ADK Go, Genkit Go, langchaingo, Temporal, MiniGraph
- [Why MiniGraph](${new URL('/why', site)}): design rationale and what is out of scope
- [Full library source as text](${new URL('/llms-full.txt', site)})

## Tutorials

Each is a runnable examples/<name>/main.go that needs no API key.

${tutorials.map((t) => `- [${t.title}](${new URL(`/tutorials/${t.slug}`, site)}): ${t.pattern}. ${t.promise}`).join('\n')}
`

export const GET: APIRoute = ({ site }) =>
  new Response(intro(site!), { headers: { 'Content-Type': 'text/plain; charset=utf-8' } })
