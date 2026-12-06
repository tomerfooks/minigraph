// Sitemap from the page files themselves: a new page is listed without editing this.
import type { APIRoute } from 'astro'

const pages = Object.keys(import.meta.glob('./**/*.astro'))
  .filter((f) => !f.includes('404'))
  .map((f) => f.slice(1, -'.astro'.length).replace(/\/index$/, '') || '/')

export const GET: APIRoute = ({ site }) =>
  new Response(
    `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n` +
      pages.map((p) => `  <url><loc>${new URL(p, site).href}</loc></url>`).join('\n') +
      `\n</urlset>\n`,
    { headers: { 'Content-Type': 'application/xml' } },
  )
