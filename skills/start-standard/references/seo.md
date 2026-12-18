# SEO and document head (public pages)

Back-office screens behind login need none of this. Use it for public pages. Checked on 1.170.1.

## Head

Per route, `head` returns `meta`, `links`, `scripts`. It can use `loaderData`, so the tags are in the server HTML.

```ts
head: ({ loaderData }) => ({
  meta: [
    { title: loaderData.title },
    { name: 'description', content: loaderData.summary },
    { property: 'og:title', content: loaderData.title },
  ],
  links: [{ rel: 'canonical', href: `${SITE}/posts/${loaderData.slug}` }],
})
```

- `title`, `name`, `content` are HTML-escaped by Start *(checked: `</script>` in a title came out as `&lt;/script&gt;`)*.
- Put title and description in the root route as defaults. Leaf routes override.
- A page that must be indexed keeps SSR on. A page behind login uses `ssr: false` only when it needs browser APIs (see `rendering.md`); add `robots` `noindex` for private pages.
- Translated titles use the request language (cookie), so the server HTML matches the browser.

## JSON-LD is not escaped (checked)

`scripts: [{ type: 'application/ld+json', children: JSON.stringify(data) }]` writes the string **as is** inside `<script>`. A value `</script><script>alert(1)</script>` ended the script early and injected a second one *(checked, dev and production)*.

Always escape `<` when the data comes from a user or the API:

```ts
children: JSON.stringify(data).replace(/</g, '\\u003c')
```

(Result in the HTML: `</script>`, valid JSON, harmless.) Put this in one helper `jsonLd(data)` and use only it.

## Sitemap and robots

- Static: files in `public/` (`robots.txt`, `sitemap.xml`). Simplest, use it when the page list is fixed.
- Dynamic: a server route (`sitemap[.]xml.ts`, `robots[.]txt.ts`), see `start-server-functions` → `references/server-routes.md`. Escape `&`, `<` in every URL. Cache at the CDN.
- Built-in generator: `prerender` with `crawlLinks` plus `sitemap` option. Only for fully static sites. It is a build-time feature; not checked here.
- Absolute URLs (`canonical`, `og:image`, sitemap) come from one `SITE_URL` env value read on the server, never from the request `Host` header.
