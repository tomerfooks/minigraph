// llms-full.txt: the site map plus the entire library source, so an assistant
// can answer from the code itself. 420 lines makes this practical.
import type { APIRoute } from 'astro'
import { intro } from './llms.txt'
import graph from '../../../graph.go?raw'
import checkpoint from '../../../checkpoint.go?raw'
import interrupt from '../../../interrupt.go?raw'
import parallel from '../../../parallel.go?raw'

const files = { 'graph.go': graph, 'checkpoint.go': checkpoint, 'interrupt.go': interrupt, 'parallel.go': parallel }

export const GET: APIRoute = ({ site }) =>
  new Response(
    intro(site!) +
      '\n## Library source\n\nThe complete package `github.com/tomerfooks/minigraph`, four files.\n' +
      Object.entries(files).map(([name, src]) => `\n### ${name}\n\n\`\`\`go\n${src}\`\`\`\n`).join(''),
    { headers: { 'Content-Type': 'text/plain; charset=utf-8' } },
  )
