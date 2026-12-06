import { defineConfig } from 'astro/config'

export default defineConfig({
  // Absolute URLs for canonical links, og:url, og:image and the sitemap.
  site: 'https://minigraph.cite.co.il',
  // nginx serves /why directly; canonical URLs drop the trailing slash to match.
  trailingSlash: 'never',
  // Tutorial pages import ../examples/*/main.go?raw so the code shown is the real code.
  vite: { server: { fs: { allow: ['..'] } } },
})
