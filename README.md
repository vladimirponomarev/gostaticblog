# gostaticblog

A minimal static blog generator: Markdown, YAML front matter, Go HTML templates and
an embedded default theme. One binary, no runtime configuration files, no Go code in
your content repository.

- **Markdown in, HTML out.** Posts and pages live in `content/` as `.md` files with a
  YAML front matter block.
- **Tags out of the box.** Add `tags: go, static site` (or a YAML list) to a post and
  the build fills `article:tag` and Atom categories.
- **Built-in theme.** The default templates and `style.css` / `app.js` are compiled
  into the binary, so a blog without template files on disk still builds.
- **Editable theme with per-file fallback.** `init` copies the theme into `templates/`
  and `static/`, so every template, style and icon can be edited in place. A file in
  the project replaces the embedded one; delete it and that single file comes from the
  binary again. `init --no-theme` keeps the repository on the embedded theme.
- **Minified and pre-compressed assets.** HTML, CSS and JavaScript are minified during
  the build, every text file also gets `.gz` and `.br` twins for the web server (only
  when the twin is smaller than the original), and binary assets are copied byte for
  byte.
- **Favicon out of the box.** The default theme ships `favicon.svg`, `favicon.ico` and
  `apple-touch-icon.png` and links them so they resolve on nested pages too.
- **Atom 1.0 feed.** Every build writes `output/feed.xml` and adds a
  `<link rel="alternate">` to every page, so readers discover the feed; drafts and
  posts beyond `feed.limit` stay out.
- **Social cards out of the box.** Every page carries Open Graph and Twitter Card
  tags and a `<meta name="description">`; every indexable page also gets a canonical
  URL. Site-wide defaults live in `config.yaml`, posts override them in front matter.
- **Canonical URLs, sitemap and robots.txt.** Every indexable page points at its own
  absolute canonical URL; the build writes `output/sitemap.xml` with exactly the same
  URLs and a `robots.txt` that advertises it. `urls.extensionless: true` drops the
  `.html` suffix from all of them at once, including the links between the pages.
- **Post pagination.** The list shows `pagination.pageSize` posts per page (6 by
  default). With more posts than that, the listing continues at `output/posts/1.html`,
  `output/posts/2.html`, ... with numbered navigation; a post slug that would clash
  with a page number fails the build with a clear error.
- **A 404 page.** Every build writes `output/404.html` that uses the same theme and
  gets `noindex`; put `content/pages/404.md` in the repository to replace it.
- **Safe by default.** Drafts are never rendered, stale output is removed on every
  build, and the build refuses to clean a directory that contains your sources.

## Installation

```sh
go install github.com/vladimirponomarev/gostaticblog/cmd/gostaticblog@v0.2.0
```

Requires Go 1.27 or newer (`go.mod` pins `go 1.27`). `gostaticblog --version` prints
the version together with the Go version and platform.

## Quick start

```sh
gostaticblog init my-blog   # scaffold a content repository
cd my-blog
gostaticblog build          # write the site into ./output
gostaticblog clean          # delete ./output
```

`init` creates:

```
my-blog/
├── config.yaml
├── content/
│   ├── posts/                     # 7 sample posts
│   │   ├── hello-world.md
│   │   ├── markdown-basics.md
│   │   ├── front-matter.md
│   │   ├── code-blocks.md
│   │   ├── templates-and-layouts.md
│   │   ├── drafts-and-publishing.md
│   │   └── feed-sitemap-and-404.md
│   └── pages/
│       └── about.md
├── templates/
│   ├── 404.html
│   ├── base.html
│   ├── index.html
│   ├── page.html
│   └── post.html
├── static/
│   ├── app.js
│   ├── apple-touch-icon.png
│   ├── favicon.ico
│   ├── favicon.svg
│   └── style.css
├── .gitignore
└── README.md
```

The seven sample posts exceed the default `pagination.pageSize` of 6, so the first
build already renders the pagination navigation: `index.html` lists the six newest
posts and links to `output/posts/2.html`.

The copies in `templates/` and `static/` are byte for byte the embedded theme, which
makes them the place to edit: nothing in the build output changes until a copy is
touched, and deleting a copy puts that one file back on the embedded version.
`gostaticblog init --no-theme my-blog` skips the copies and leaves the project on the
embedded theme. `init` never overwrites existing files: it checks every target first
and aborts before writing anything when one of them already exists.

## Commands

| Command | Description |
| --- | --- |
| `gostaticblog init [--no-theme] [dir]` | Create a new content repository with a copy of the default theme (defaults to the current directory). |
| `gostaticblog build [flags]` | Render the site into the output directory. |
| `gostaticblog clean [flags]` | Remove the output directory. |
| `gostaticblog version` | Print version, Go version and platform. |
| `gostaticblog help` | Print usage. |

### Build flags

Flags override the matching keys in `config.yaml`:

| Flag | Config key |
| --- | --- |
| `-config` | path to `config.yaml` (default `config.yaml`) |
| `-content` | `contentDir` |
| `-templates` | `templatesDir` |
| `-static` | `staticDir` |
| `-output` | `outputDir` |
| `-page-size` | `pagination.pageSize` (`0` disables pagination) |

`clean` accepts `-config` and `-output`.

Compression flags have no config keys:

| Flag | Default | Description |
| --- | --- | --- |
| `-no-minify` | off | skip HTML/CSS/JS minification (useful when debugging templates) |
| `-no-precompress` | off | do not create `.gz`/`.br` files |
| `-precompress-algos` | `gzip,br` | comma separated list of pre-compression algorithms |
| `-report` | off | print size and savings for every written file |

Paths are resolved relative to the directory the command runs in, not relative to
`config.yaml`.

## Configuration

```yaml
# Every key is optional; the values below are the defaults.
siteTitle: "My Blog"
baseURL: "https://example.com"

contentDir: "./content"
templatesDir: "./templates" # optional: only files that override the default theme
staticDir: "./static"       # optional: only files that override the default theme
outputDir: "./output"

feed:
  enabled: true
  filename: "feed.xml" # path relative to outputDir
  limit: 20            # newest posts in the feed; 0 includes every post
  author: ""           # empty: siteTitle
  id: ""               # empty: baseURL + "/" + filename

seo:                   # optional; Open Graph and Twitter Card defaults
  description: "A minimal static blog built with gostaticblog."
  image: "og-default.png" # file static/og-default.png; an https:// URL works too
  locale: "en_US"         # og:locale, for example ru_RU
  twitter:
    site: "@yoursite"     # both handles must start with "@"
    creator: "@yourauthor"

notFound:              # optional; output/404.html
  enabled: true
  title: "404 — Page Not Found"
  message: "The page you are looking for does not exist. Try the home page."

urls:                  # optional; how page addresses are written
  extensionless: false # true: /about instead of /about.html (see nginx below)

pagination:            # optional; post list pages (see Pagination below)
  pageSize: 6          # posts per listing page; 0 puts every post on index.html
```

`baseURL` may include a sub-path, for example `https://example.com/blog`. Every
generated link and asset URL is prefixed with that path, so the site works when it is
served from a subdirectory. It is required and must be an absolute `http(s)` URL: the
Atom ids, `og:url`, `og:image` and the canonical link have to be absolute. A trailing
slash is accepted and normalized away, so `https://example.com/` and
`https://example.com` produce identical URLs. The same value is the single source of
every absolute URL: canonical links, `og:url`, Atom ids, `sitemap.xml` and the
`Sitemap:` line in `robots.txt`.

`urls.extensionless` changes how the addresses are written, not what the build
writes: the files stay `about.html` and `posts/hello-world.html`. With
`extensionless: true` the canonical link, `og:url`, the Atom ids and links,
`sitemap.xml` and every link between the pages say `/about` and
`/posts/hello-world`. The web server then has to serve such an address from the
file of the same name and redirect `.html` to it — the
[nginx configuration](#deploying-with-nginx) below does exactly that. Keep the
default `false` when the host does not rewrite addresses (GitHub Pages serves a
file only at its own name), because then `/about` would be a 404.

`pagination.pageSize` controls how many posts one listing page holds. The default is
6: with at most that many published posts `index.html` lists them all and no numbered
pages are written. More posts than that and the listing continues at
`output/posts/1.html`, `output/posts/2.html`, ... (see [Pagination](#pagination)).
`pageSize: 0` disables pagination and keeps every post on the home page; a negative
value fails the build.

## Writing content

A post is a Markdown file in `contentDir/posts/`. A page is a Markdown file in
`contentDir/pages/`. Both start with an optional YAML front matter block:

```markdown
---
title: "Hello, world"
date: 2024-01-15
updated: 2024-02-20
slug: hello-world
draft: false
description: "The first post on a brand-new blog."
author: "Jane Doe"
tags: go, static site          # comma-separated; a YAML list works too
image: "covers/hello-world.png"
twitter: "@janedoe"
layout: post
---

Тело поста. Поддерживается **Markdown**, `код`, таблицы, списки и ссылки.
```

| Key | Applies to | Notes |
| --- | --- | --- |
| `title` | posts, pages | Used in `<title>`, the page heading and `og:title`. |
| `date` | posts | Publication date: `YYYY-MM-DD`, `YYYY-MM-DDTHH:MM:SS`, `YYYY-MM-DD HH:MM:SS` or RFC3339. Orders posts, is shown on the post page and in lists, and becomes `article:published_time`. |
| `updated` | posts | Update date: shown as an `Updated` line on the post page and in lists, emitted as `article:modified_time` and feed `<updated>`; falls back to `date` in the feed and SEO. |
| `slug` | posts, pages | Defaults to the file name without `.md`. Must be a single path segment. `404` is reserved for the not-found page. |
| `draft` | posts | `true` posts are parsed but never rendered, never listed and never syndicated. |
| `description` | posts, pages | Shown under the post title, used as the feed `<summary>` and as `meta description`, `og:description`, `twitter:description`. |
| `author` | posts | Feed author and `article:author`; falls back to `feed.author`, then `siteTitle` in the feed. |
| `tags` | posts | Comma-separated (`tags: go, static site`) or a YAML list (`tags: ["go", "static site"]`). One `<category term="...">` in the feed and one `article:tag` per tag. |
| `image` | posts, pages | `og:image` / `twitter:image`: a file in `static/` (`covers/x.png`), a site-absolute path or an absolute URL. Overrides `seo.image`. |
| `twitter` | posts, pages | `twitter:creator`; a missing `@` is added. Overrides `seo.twitter.creator`. |
| `layout` | posts, pages | Template name; defaults to `post` / `page`. |

Dates are formatted as `January 2, 2006` in the default theme. Posts without a date
sort last and render without a timestamp. When `updated` is set, the post page and
the post list also show an `Updated ...` timestamp; machine-readable output
(`article:modified_time`, Atom `<updated>`) falls back to `date` when it is absent.

## Output layout

| Source | Output |
| --- | --- |
| `content/posts/<file>.md` | `output/posts/<slug>.html` |
| `content/pages/<file>.md` | `output/<slug>.html` |
| content index | `output/index.html` (newest published post first; listing page 1) |
| pagination | `output/posts/1.html`, `output/posts/2.html`, ... (only when the posts exceed `pagination.pageSize`) |
| 404 page | `output/404.html` (or `content/pages/404.md`; skipped with `notFound.enabled: false`) |
| sitemap | `output/sitemap.xml` (the canonical URL of every indexable page) |
| robots | `output/robots.txt` (crawl rules plus the `Sitemap:` line) |
| Atom feed | `output/feed.xml` (or `feed.filename`) |
| embedded static files | `output/style.css`, `output/app.js`, `output/favicon.svg`, `output/favicon.ico`, `output/apple-touch-icon.png` |
| every text file | `output/<file>.gz` and `output/<file>.br` next to the original, when the variant is smaller |

The output directory is deleted and recreated on every build, so removed posts do not
linger. Static files are written before pages, which means a generated page always
wins if a static file happens to use the same name.

## Pagination

The post list is paginated by `pagination.pageSize` (6 posts per page by default).
As long as the number of published posts does not exceed it, nothing changes:
`index.html` lists every post and no numbered pages are written. With more posts the
listing is split, newest first, and page 1 stays on the home page while the numbered
copies are written next to the posts:

```
output/index.html        page 1 (same listing as posts/1.html)
output/posts/1.html      page 1, numbered
output/posts/2.html      page 2
output/posts/3.html      page 3 (the rest)
```

Every listing page carries the same navigation below the posts — `← Newer`, the
numbers `1 2 3`, `Older →` — with links in the site's address style, so with
`urls.extensionless: true` they point at `/posts/2` instead of `/posts/2.html`. Page 1
is the home page, so the `1` link and the `← Newer` link on page 2 point at `/` (or the
base path of a sub-path deployment), never at `/posts/1.html`. The
current page is rendered as text with `aria-current="page"`, and the neighbours get
`rel="prev"` / `rel="next"` links. Titles of pages 2..N are `Page 2`, `Page 3`, ...;
page 1 keeps the site title.

Canonical URLs follow the same rules as everywhere else:

| Page | File | Canonical URL |
| --- | --- | --- |
| listing page 1 | `index.html`, `posts/1.html` | `<baseURL>/` (the home page) |
| listing page 2..N | `posts/<N>.html` | `<baseURL>/posts/<N>.html` |
| listing page 2..N, extensionless | `posts/<N>.html` | `<baseURL>/posts/<N>` |

`posts/1.html` repeats the home page byte for byte, so its canonical points at
`<baseURL>/` instead of competing with it; the pagination navigation links to page 1
through the home page, so `/posts/1.html` is never linked. Pages 2..N are canonical to
themselves and are listed in `sitemap.xml` (page 1 is already there as the home page).
The Atom feed is not paginated: it keeps the newest `feed.limit` posts.

Drafts never count towards pagination. Pagination pages live next to the posts, so a
post whose slug is a page number (`1`, `2`, ...) would fight for the same file: the
build stops with an error naming the slug and `pagination.pageSize` instead of
overwriting a post. Set `pagination.pageSize: 0` to disable pagination entirely and
keep every post on `index.html`; the `--page-size=N` build flag overrides the config
key for a single run (`--page-size=0` disables pagination, a negative value fails the
build).

## Compression and favicon

The build runs three independent compression steps over `output/`:

| Step | Applies to | Mechanism |
| --- | --- | --- |
| Minification | `.html`, `.css`, `.js` | [`github.com/tdewolff/minify/v2`](https://github.com/tdewolff/minify). Comments are removed (conditional `<!--[if ...]>` comments are kept), quotes around attribute values are dropped where valid, whitespace is collapsed. Whitespace inside `<pre>`, `<code>`, `<textarea>`, `<script>` and `<style>` is preserved. |
| Pre-compression | `.html`, `.css`, `.js`, `.svg`, `.xml`, `.txt`, `.json`, `.map` | `<file>.gz` (`compress/gzip`, best compression) and `<file>.br` (`github.com/andybalholm/brotli`, best compression) are written next to the original. |
| Binary assets | `.png`, `.jpg`, `.webp`, `.ico`, `.woff2`, ... | copied byte for byte: no minification and no pre-compression, because compressing them again only wastes space. |

A `.gz` or `.br` twin is written only when it is smaller than the original: both
formats carry a fixed header, so a 65-byte `robots.txt` gzips to 82 bytes and gets
only `.br`. A skipped variant shows as `-` in `--report`, and its size does not count
towards the totals.

The Atom feed is the exception: `feed.xml` is pre-compressed like every other text
file but never minified (see [Atom 1.0 feed](#atom-10-feed)).

Pre-compression is part of `build`; there is no separate command. Existing `.gz`/`.br`
files are never compressed again, and the gzip header stays at its zero value, so
repeated builds of unchanged sources are byte-identical.

If the hosting does not serve `.br`, drop the algorithm or turn pre-compression off (the
[nginx configuration](#deploying-with-nginx) below uses both twins and falls back to
gzip when the brotli module is missing):

```sh
gostaticblog build --precompress-algos=gzip   # .gz files only
gostaticblog build --no-precompress           # plain files only
```

`--no-minify` writes HTML/CSS/JS unchanged (handy when debugging a template) while
pre-compression still runs. `--report` prints the sizes and savings of every step:

```
$ gostaticblog build --report
Built 1 post(s), 1 page(s), 5 asset(s) into ./output

Compression report (each step measured against the previous one):
                    FILE  ORIGINAL  MINIFIED    GZIP  BROTLI  MINIFY SAVED  GZIP SAVED  BROTLI SAVED
              about.html    1.3 kB    1.2 kB   692 B   477 B          7.4%       43.9%         61.3%
                  app.js     654 B     370 B   262 B   188 B         43.4%       29.2%         49.2%
    apple-touch-icon.png     798 B     798 B       -       -             -           -             -
             favicon.ico    4.2 kB    4.2 kB       -       -             -           -             -
             favicon.svg     204 B     204 B   181 B   148 B             -       11.3%         27.5%
                feed.xml    1.5 kB    1.5 kB   735 B   552 B             -       52.2%         64.1%
              index.html    1.2 kB    1.1 kB   622 B   454 B          8.8%       44.6%         59.5%
  posts/hello-world.html    1.7 kB    1.6 kB   894 B   656 B          6.6%       45.5%         60.0%
               style.css    3.8 kB    3.0 kB  1.2 kB  1.0 kB         21.2%       59.7%         66.4%
                   TOTAL   15.4 kB   14.0 kB  4.5 kB  3.4 kB          9.1%       67.6%         75.4%
Binary assets are copied as-is: no minification, no pre-compression.
XML (the Atom feed) is pre-compressed but never minified.
```

The report measures every step against the previous one: `MINIFIED` against `ORIGINAL`,
`GZIP`/`BROTLI` against `MINIFIED`. The feed keeps `ORIGINAL` and `MINIFIED` equal,
which is how the table shows that XML is never minified.

### Favicon

The default theme ships three icons:

```
favicon.svg          32x32 vector icon, the primary one
favicon.ico          32x32 raster fallback for old browsers
apple-touch-icon.png 180x180 icon for iOS home screens
```

`base.html` links all three through `baseURL`, so they resolve on nested pages as well
(`/blog/favicon.svg` when `baseURL` is `https://example.com/blog`). `init` copies the
three files into `static/`, so a custom icon is an overwrite of that copy:

```sh
static/favicon.svg   # replaces the vector icon
static/favicon.ico   # replaces the raster fallback
```

Overrides are per file: a replaced `static/favicon.svg` does not touch the other
icons, and a deleted copy falls back to the embedded file. Which icons are linked at
all is decided by `templates/base.html`.

Pre-compressed copies do not shrink the repository — they are uploaded next to the
originals — but they cut the transferred bytes. Hosting that compresses on the fly
(Cloudflare, nginx `gzip_static`/`brotli_static`, Caddy) works without them; keeping
them gives a deterministic baseline that does not depend on server configuration.

## Atom 1.0 feed

Every build writes an Atom 1.0 (RFC 4287) feed and advertises it in the `<head>` of
every page:

```html
<link rel="alternate" type="application/atom+xml" title="Atom Feed" href="https://example.com/feed.xml">
```

The feed is on by default; `feed.enabled: false` removes both the file and the link.
Only published posts are syndicated, newest first, capped at `feed.limit` (20 by
default, `0` for every post).

| Element | Value |
| --- | --- |
| `<feed><id>` | `feed.id`, otherwise `baseURL + "/" + feed.filename` |
| `<feed><title>` | `siteTitle` |
| `<feed><author><name>` | `feed.author`, otherwise `siteTitle` |
| `<feed><updated>` | the newest entry `<updated>`; the build time for an empty feed |
| `<link rel="self">` | the absolute feed URL |
| `<link rel="alternate">` | the canonical home URL, `baseURL` with a trailing slash |
| entry `<id>` and link | the post's canonical URL, stable across builds and identical to its sitemap `<loc>` |
| entry `<author><name>` | front matter `author`, then `feed.author`, then `siteTitle` |
| entry `<published>`, `<updated>` | RFC 3339; `updated` falls back to `date`, an undated post uses the build time |
| entry `<summary>` | `description`, otherwise the first ~200 characters of the body as plain text, cut at a word boundary |
| entry `<content type="html">` | the rendered HTML, escaped (`<b>` becomes `&lt;b&gt;`), not wrapped in CDATA |
| entry `<category term="...">` | one per `tags` entry |

`feed.filename` is a path relative to `outputDir`; it may not start with `/`, climb
out with `..` or end in `.html`, so a typo cannot overwrite a page. `feed.id` must be
an absolute URL. `feed.format` accepts only `atom`: `feed.format: rss` fails the
build with an explicit error instead of being ignored.

Feed ids never change between builds, and the gzip header is deterministic, so a
rebuild of unchanged sources produces byte-identical `feed.xml`, `feed.xml.gz` and
`feed.xml.br` (a post without a `date` is the only exception: it uses the build time).

### XML is compressed, not minified

`feed.xml` is written byte for byte as rendered: it is an `.xml` file, so it goes
through pre-compression (`feed.xml.gz`, `feed.xml.br`) but never through the
minifier. XML gains little from minification, and an indented feed is easier to read
when a validator complains. In `--report` the feed therefore shows equal `ORIGINAL`
and `MINIFIED` sizes and only the gzip/brotli savings.

### Validating the feed

Run the result through the [W3C Feed Validator](https://validator.w3.org/feed/): it
checks RFC 4287 compliance, dates, ids and escaping. When the feed code changes,
open the output in a reader as well (Feedly, Miniflux, Inoreader) — that catches the
problems validators do not, such as an unreachable `<link rel="self">`.

Autodiscovery needs no tools: view the page source and look for the
`<link rel="alternate" type="application/atom+xml">` tag, or use the feed icon in
the address bar.

### Why only Atom?

Atom 1.0 is a strict, modern standard: RFC 3339 dates, mandatory `id` and an
explicit content type. Every current reader and aggregator supports it, so a second
format would only add code and tests for no reader. RSS 2.0 is not generated on
purpose — it is redundant for a blog. A feed for podcasts (Apple Podcasts, Spotify)
needs enclosure handling and belongs in a separate feature rather than in a
"just in case" code path.

## SEO and social cards

Every generated HTML page carries the metadata that link previews and search
engines read. Nothing has to be added to the templates:

- **Open Graph** — `og:type`, `og:title`, `og:url`, `og:site_name` on every page;
  `og:description`, `og:image` and `og:locale` when a value exists.
- **Articles** — posts also get `article:published_time` and `article:modified_time`
  (RFC 3339; `updated` falls back to `date`), `article:author` and one `article:tag`
  per front matter tag.
- **Twitter Cards** — `twitter:card`, `twitter:title` and, when a value exists,
  `twitter:description`, `twitter:image`, `twitter:site` and `twitter:creator`.
- **Search engines** — `<meta name="description">` and
  `<link rel="canonical">` with the absolute page URL.

Both sets are emitted at the same time on purpose: Facebook, Telegram, LinkedIn and
VK read Open Graph, while Twitter/X reads its own tags. Duplication is expected.

`og:type` is `website` for the home page and for static pages, `article` for posts.
`og:url` is always `baseURL` plus the page path, and `og:image` is always absolute.

Values fall back from the specific to the general:

| Tag | Order |
| --- | --- |
| `og:title`, `twitter:title` | front matter `title`, then `siteTitle` |
| `og:description`, `twitter:description`, `meta description` | front matter `description`, then `seo.description`, otherwise the tags are omitted |
| `og:image`, `twitter:image` | front matter `image`, then `seo.image`, otherwise both tags are omitted and `twitter:card` stays `summary` |
| `twitter:creator` | front matter `twitter`, then `seo.twitter.creator` |
| `og:locale` | `seo.locale`, otherwise omitted |

```yaml
seo:
  description: "A minimal static blog built with gostaticblog."
  image: "og-default.png" # static/og-default.png; an https:// URL works too
  locale: "en_US"
  twitter:
    site: "@yoursite"
    creator: "@yourauthor"
```

A post overrides any of those values through its front matter:

```markdown
---
title: "Hello, world"
description: "What this post is about."
image: "covers/hello-world.png"
author: "Jane Doe"
twitter: "@janedoe"
tags: ["go", "ssg"]
---
```

`image` follows the same rules in `config.yaml` and in front matter: `covers/x.png`
means `static/covers/x.png`, `/x.png` is a path from the domain root and
`https://cdn.example.com/x.png` is used as is. Static files are served from the site
root, so write `og.png`, not `/static/og.png`: that prefix is not part of the URL.

`twitter.site` and `twitter.creator` must start with `@`; a handle without it fails
the build, because the tag would otherwise be invalid. In front matter the `@` is
added automatically.

An empty tag is never rendered: no `<meta property="og:description" content="">`, no
empty image. All values go through `html/template`, so a title containing `<` or `&`
is escaped correctly.

To see the actual card, run the site through:

- [Facebook Sharing Debugger](https://developers.facebook.com/tools/debug/)
- [Twitter Card Validator](https://cards-dev.twitter.com/validator)
- [LinkedIn Post Inspector](https://www.linkedin.com/post-inspector/)

## Canonical URLs

Every indexable HTML page gets exactly one `<link rel="canonical">` in `<head>`:

```html
<link rel="canonical" href="https://example.com/posts/hello-world.html">
```

With `urls.extensionless: true` the same tag says
`https://example.com/posts/hello-world` — the base is always `baseURL` plus the page
path, and only the suffix depends on that one key.

Nothing has to be configured: the canonical URL is always `baseURL` plus the page
path, and no config key can override it.

| Page | File | Canonical URL |
| --- | --- | --- |
| home | `index.html` | `<baseURL>/` (always with the trailing slash) |
| listing page 1 | `posts/1.html` | `<baseURL>/` (repeats the home page) |
| listing page 2..N | `posts/<N>.html` | `<baseURL>/posts/<N>.html` |
| post | `posts/<slug>.html` | `<baseURL>/posts/<slug>.html` |
| page | `<slug>.html` | `<baseURL>/<slug>.html` |
| 404 | `404.html` | none: the page is `noindex` |

`urls.extensionless: true` drops the suffix from the last two rows:
`<baseURL>/posts/<slug>` and `<baseURL>/<slug>` (the home page keeps its `/`). The
files keep their names, so `about.html` is still what the build writes; only the
address changes — and it changes everywhere at once, because the tag, `og:url`,
the feed, the sitemap and the links between the pages share one helper. Switching
only some of them would point the canonical at a URL the server redirects away,
which is exactly the duplicate address the tag exists to remove.

`baseURL` is normalized first, so `https://example.com/`, `https://example.com` and
`https://example.com///` behave as `https://example.com`, and
`https://example.com/blog/` as `https://example.com/blog`. An empty `baseURL`, a
relative one (`example.com`) or one without the `http(s)` scheme fails the build with
an error instead of producing a canonical search engines cannot use. Query strings and
fragments never appear in a canonical URL.

A page therefore has exactly one indexable address, and the
[nginx configuration](#deploying-with-nginx) answers `200` on that address only:
`/about.html` and `/about/` are `301` to `/about`. The tag never names a URL that
redirects somewhere else, which is also why the option changes the links inside the
pages and the feed ids in the same commit as the canonical.

The link is not built separately from the rest of the site: `internal/siteurl` is the
single helper behind the canonical link, `og:url`, the Atom entry `<id>` and
`<link rel="alternate">`, the sitemap `<loc>` and the `Sitemap:` line in `robots.txt`.
A post therefore has one address everywhere, with no differences in scheme, sub-path
or trailing slash. The canonical link is skipped whenever a page is marked `noindex`,
which today is only `404.html`.

To check what Google picked, deploy the site, open Search Console, run **URL
Inspection** on a post and compare the *Google-selected canonical* with the tag. A
quick manual check works too:

```sh
curl -s https://example.com/posts/hello-world | grep canonical
curl -s https://example.com/posts/hello-world.html | grep canonical   # ...=false
```

The main use case is a site reachable through several addresses (`www` and non-`www`,
`http` and `https`): set `baseURL` to the address you want indexed and every canonical,
sitemap entry and feed id points there, which solves the duplicate-content problem.

Paginated listings follow the same rules. Page 1 of the list is the home page and
`posts/1.html` repeats it byte for byte, so both point their canonical at
`<baseURL>/`; pages 2..N are canonical to themselves (`<baseURL>/posts/2.html`). The
navigation carries `rel="prev"` and `rel="next"` links as well — Google ignores them
since 2019, but other crawlers still read them. See [Pagination](#pagination).

## Sitemap and robots.txt

Every build writes `output/sitemap.xml` with the canonical URL of the home page, the
listing pages 2..N when the posts are paginated, every published post and every page:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>https://example.com/</loc>
  </url>
  <url>
    <loc>https://example.com/posts/hello-world.html</loc>
  </url>
</urlset>
```

With `urls.extensionless: true` the `<loc>` entries lose the suffix as well
(`https://example.com/posts/hello-world`), so the sitemap lists the same addresses
the pages link to.

`posts/1.html` is not listed separately: it repeats the home page and shares its
canonical URL, so the home page entry already covers it. Drafts, the `noindex` 404
page and non-HTML files such as `feed.xml` stay out. Only
`<loc>` is written: there is no reliable modification date for every page and a wrong
`<lastmod>` is worse than none. The output is deterministic, so an unchanged site
rebuilds byte-identically.

`output/robots.txt` allows every crawler and points at the sitemap:

```text
User-agent: *
Allow: /

Sitemap: https://example.com/sitemap.xml
```

If the repository has its own `static/robots.txt`, it is kept as written and only gains
a `Sitemap:` line when it has none, so hand-written crawl rules survive the build. A
`static/sitemap.xml` is replaced by the generated one, because the sitemap has to list
the pages that were actually built. Both files go through the normal pre-compression
step (`sitemap.xml.gz`, `robots.txt.br`, ...) and appear in `--report`.

## 404 page

Every build writes `output/404.html`. It uses the same `base.html` as every other
page — favicon, feed autodiscovery link, Open Graph and Twitter tags — plus
`<meta name="robots" content="noindex">`, so search engines keep it out of the index.
It is not part of the post list, the Atom feed or `sitemap.xml`, and because it is
`noindex` it has no `<link rel="canonical">` either.

The text comes from `config.yaml`:

```yaml
notFound:
  enabled: true
  title: "404 — Page Not Found"
  message: "The page you are looking for does not exist. Try the home page."
```

`notFound.enabled: false` skips the file entirely.

To customise it with Markdown, add `content/pages/404.md`. Its `title` replaces
`notFound.title`, its body replaces `notFound.message`, and `description`, `image`
and `twitter` work as on any other page. Without a `layout` key the page uses the
normal `page` layout; add `layout: 404` to keep the default template and its
"← Back to home" link:

```markdown
---
title: "Lost?"
layout: 404
---

This page does not exist. Try the [home page](/).
```

`404.html` goes through the normal compression pipeline: `--no-minify` and
`--report` treat it like any other page, and `404.html.gz` / `404.html.br` are
written next to it.

Tell the hosting to serve it:

| Hosting | Configuration |
| --- | --- |
| Netlify | `_redirects` with `/* /404.html 404` |
| GitHub Pages | automatic: `404.html` in the site root |
| nginx | `error_page 404 /404.html;` ([full config](#deploying-with-nginx)) |
| Caddy | `handle_errors { rewrite * /404.html; file_server }` |

## Deploying with nginx

`gostaticblog build` produces a plain directory of files, so any static web server can
host it. The configuration below is the one the output was designed for: it serves the
pre-compressed `.gz`/`.br` twins written by the build instead of compressing on the fly,
keeps `404.html` internal, opens pages at extension-less addresses (`/about`,
`/posts/hello-world`) while redirecting `.html` and trailing slashes to them,
redirects `www` and plain HTTP to the address named in `baseURL`, and uses the
standard Let's Encrypt paths for the certificate.

It expects `urls: extensionless: true` in `config.yaml`, so the canonical links,
`og:url`, Atom ids, `sitemap.xml` and the links between the pages name the same
addresses nginx answers `200` on. Without the key the site still works, but every
internal link would carry `.html` and take the redirect below.

```sh
gostaticblog build
rsync -a --delete output/ server:/var/www/example.com/
```

```nginx
# /etc/nginx/sites-available/example.com
#
# Serves a site built with `baseURL: "https://example.com"`; upload the contents of
# output/ to /var/www/example.com.
#
# Modules used:
#   ngx_http_gzip_static_module — `gzip_static on` (nginx -full, or --with-http_gzip_static_module)
#   ngx_brotli                  — `brotli_static on`; drop the line if the module is missing,
#                                 nginx then serves the .gz twin instead
#   ngx_http_v2_module          — `http2 on` (nginx >= 1.25.1; older: `listen 443 ssl http2`)

# HTTP exists only for the ACME challenge and for the redirect to HTTPS.
server {
    listen      80;
    listen      [::]:80;
    server_name example.com www.example.com;

    # certbot --webroot -w /var/www/certbot
    location /.well-known/acme-challenge/ {
        root /var/www/certbot;
    }

    location / {
        return 301 https://example.com$request_uri;
    }
}

# www -> apex: exactly the host the canonical URLs, og:url and the sitemap use.
server {
    listen      443 ssl;
    listen      [::]:443 ssl;
    http2       on;
    server_name www.example.com;

    ssl_certificate         /etc/letsencrypt/live/example.com/fullchain.pem;
    ssl_certificate_key     /etc/letsencrypt/live/example.com/privkey.pem;

    return 301 https://example.com$request_uri;
}
```

The site itself, appended to the same file:

```nginx
server {
    listen      443 ssl;
    listen      [::]:443 ssl;
    http2       on;
    server_name example.com;

    # --- TLS ---------------------------------------------------------------
    # Any PEM pair works; these are the certbot / Let's Encrypt paths.
    ssl_certificate         /etc/letsencrypt/live/example.com/fullchain.pem;
    ssl_certificate_key     /etc/letsencrypt/live/example.com/privkey.pem;

    ssl_protocols       TLSv1.2 TLSv1.3;
    ssl_ciphers         ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305;
    ssl_prefer_server_ciphers off;
    ssl_session_cache   shared:SSL:10m;
    ssl_session_timeout 1d;
    ssl_session_tickets off;

    # OCSP stapling is not configured: Let's Encrypt turned off its OCSP
    # responders in August 2025 and now publishes revocation data as CRLs.

    # --- Site --------------------------------------------------------------
    root  /var/www/example.com;   # the contents of output/
    index index.html;

    charset       utf-8;
    charset_types text/css application/javascript application/xml text/plain image/svg+xml;
    server_tokens off;

    # Serve the files the build already compressed: no on-the-fly compression needed.
    gzip_static   on;
    brotli_static on;

    # Headers every response gets. `add_header` is not inherited by a location that sets
    # headers of its own, which is why caching below uses `expires` instead.
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains" always;
    add_header X-Content-Type-Options    "nosniff" always;
    add_header Referrer-Policy           "strict-origin-when-cross-origin" always;
    add_header X-Frame-Options           "SAMEORIGIN" always;

    # --- Routing ------------------------------------------------------------
    # The pages are flat files (index.html, about.html, posts/hello-world.html)
    # but their addresses have no suffix: /, /about and /posts/hello-world.
    # /about.html and /about/ are redirected to /about, not served: the canonical
    # links, og:url, Atom ids, sitemap.xml and the internal links all name the
    # extension-less address, so one page answers 200 on exactly one URL.
    location = / {
        try_files /index.html =404;
        expires -1;                            # Cache-Control: no-cache, ETag revalidates
    }

    location = /404.html {
        internal;                              # reachable only through error_page
        expires -1;
    }

    # The 404 page is not an address of its own.
    location = /404 {
        return 404;
    }

    # The home page has one address: "/". /index, /index/ and /blog/index.html
    # point at it (or at /blog/ for a sub-path deployment).
    location = /index.html {
        return 301 /;
    }

    location ~ ^/(?<dir>.*/)?index(?:\.html)?/?$ {
        return 301 /$dir;
    }

    # Page 1 of the listing repeats the home page: /posts/1 and /posts/1.html
    # point at the home page instead of serving a duplicate of index.html.
    # The prefix keeps a sub-path deployment (/blog/posts/1 -> /blog/).
    location ~ ^/(?<prefix>.*/)?posts/1(?:\.html|/)?$ {
        return 301 /$prefix$is_args$args;
    }

    # The file name is not the address: /about.html -> /about. Relative redirects
    # keep the sub-path of a `baseURL: "https://example.com/blog/"` deployment.
    location ~ ^/(?<clean>.+)\.html$ {
        return 301 /$clean$is_args$args;
    }

    # A trailing slash is not part of the address: /about/ -> /about. A directory
    # with an index.html of its own (/blog/) is served instead, so a sub-path
    # deployment keeps working.
    location ~ ^/(?<clean>.+[^/])/$ {
        if (-f $document_root/$clean.html) {
            return 301 /$clean$is_args$args;
        }
        try_files /$clean/index.html =404;
        expires -1;
    }

    # The address itself: /about is served from about.html, /posts/hello-world
    # from posts/hello-world.html.
    location ~ ^/(?<page>(?:[^/.]+/)*[^/.]+)$ {
        # A directory that has an index.html of its own (/blog/) is a home page.
        if (-f $document_root/$page/index.html) {
            return 301 /$page/;
        }
        try_files /$page.html =404;
        expires -1;
    }

    location ~* \.(css|js|svg|ico|png|jpg|jpeg|webp|woff2?)$ {
        expires 7d;
        access_log off;
    }

    location / {
        try_files $uri =404;
    }

    error_page 404 /404.html;

    # Optional HTTP/3 (nginx built with --with-http_v3_module):
    # listen 443 quic reuseport;
    # listen [::]:443 quic reuseport;
    # add_header Alt-Svc 'h3=":443"; ma=86400' always;
}
```

Issue the certificate, enable the site and reload:

```sh
sudo mkdir -p /var/www/certbot /var/www/example.com
sudo certbot certonly --webroot -w /var/www/certbot -d example.com -d www.example.com
sudo ln -s /etc/nginx/sites-available/example.com /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
sudo certbot renew --dry-run      # renewal timer plus reload hook
```

A few things worth knowing:

- `baseURL` and `server_name` must agree: `baseURL: "https://example.com"` (no `www`,
  no trailing path) is what the canonical links, `og:url`, Atom ids, `sitemap.xml` and
  the `Sitemap:` line in `robots.txt` contain, so the redirects above only point the
  "wrong" addresses at the one search engines index. For a sub-path deployment
  (`baseURL: "https://example.com/blog/"`) upload `output/` to `/var/www/blog/` and
  keep `root /var/www`: the redirects are relative, so they stay inside `/blog/`, and
  `/blog/` is served from `/blog/index.html`.
- Extension-less addresses are the real ones: `/about` and `/posts/hello-world` answer
  `200` from `about.html` / `posts/hello-world.html`, because `urls.extensionless` makes
  the canonical link, `og:url`, the Atom ids, `sitemap.xml` and every internal link name
  the same address. `/about.html` and `/about/` are `301` to `/about`, and the query
  string is kept. There is no `try_files $uri.html` fallback behind them on purpose: a
  page that answered `200` on both `/about` and `/about.html` would be the duplicate
  address canonical URLs exist to remove. `/index.html` and `/index` redirect to `/`,
  the home page's only address, and `/404` returns a real `404` instead of serving the
  error page with `200`. The numbered copy of page 1, `/posts/1` (and `/posts/1.html`),
  redirects to the home page as well.
- The `.html` addresses are still what the build writes, so nothing breaks if you keep
  the default `urls.extensionless: false`: remove the three redirect blocks
  (`/index*`, `\.html$`, trailing slash) and the extension-less `location` — the
  remaining `location / { try_files $uri =404; }` serves every file at its own name and
  the `.html` URL in the canonical tag becomes the one that answers `200`. The
  `location = /` block stays either way.
- `gzip_static on` does not need `gzip on`: every text file large enough to profit has
  its `.gz` twin, so nginx never compresses during a request. A file without a twin
  (the 65-byte `robots.txt` is one) is served as-is, which is smaller than its `.gz`
  copy would be. If the `brotli` module is not installed, delete
  `brotli_static on;` and clients get the gzip twin; with `--no-precompress` do the
  opposite and add plain `gzip on;`.
- HTML is served with `expires -1` (`Cache-Control: no-cache`): the browser asks again
  and gets a cheap `304` from the `ETag` after a rebuild, so a new post never hides
  behind a stale cache. Styles, scripts, icons and images get a week (`7d` in the
  config), which is short enough that a theme change is picked up without a rename.
- `location = /404.html { internal; }` keeps the page reachable only through
  `error_page 404`, and the response keeps the 404 status instead of `200`, so it stays
  out of the index even without the `noindex` meta.
- `Strict-Transport-Security` with `includeSubDomains` also covers every other subdomain
  of the domain. Drop `includeSubDomains` if those are not HTTPS-only yet: browsers
  remember the header, so enabling it too early is hard to undo.
- No CSP is included on purpose: the policy depends on the theme and on what you embed.
  The default theme loads only `style.css` and `app.js` from the same origin, so
  `default-src 'self'` is a reasonable starting point if you add one.

Check the deployment from the outside:

```sh
curl -sI https://example.com/style.css | grep -i -E 'content-encoding|cache-control'
curl -s  https://example.com/sitemap.xml | head -5
curl -sI https://example.com/posts/hello-world | head -1         # HTTP/2 200
curl -sI https://example.com/about | head -1                     # HTTP/2 200
curl -sI https://example.com/about.html | grep -i -E 'HTTP/|location'  # 301 -> /about
curl -sI https://example.com/about/ | grep -i -E 'HTTP/|location'      # 301 -> /about
curl -sI https://example.com/index.html | grep -i location             # 301 -> /
curl -sI https://example.com/nope | head -1                      # HTTP/2 404
curl -s  https://example.com/about | grep canonical              # https://example.com/about
```

## Overriding the theme

The default theme is embedded in the binary and `init` copies it into `templates/`
and `static/`, so a fresh project can edit any of these files in place:

```
templates/base.html    document skeleton, navigation, footer, all <head> metadata
templates/index.html   post list
templates/post.html    single post
templates/page.html    single page
templates/404.html     not-found page
static/style.css       typography and dark mode
static/app.js          footer year and back-to-top button
static/favicon.svg     site icon (vector)
static/favicon.ico     raster fallback for old browsers
static/apple-touch-icon.png  iOS home screen icon
```

The overlay is per file and byte for byte: a file present in the repository replaces
the embedded one, and a file missing from `templates/` or `static/` — deleted, or never
copied by `init --no-theme` — comes from the binary again while every other repository
file stays in use.

Templates use Go's `html/template`:

- `base.html` defines the `base` template, the document skeleton and the `content`
  block; `<title>` is built from `.Page.Title` and `.Site.Title`, and the metadata in
  `<head>` (description, Open Graph, Twitter Cards, canonical, robots) comes from
  `.SEO`;
- every page template defines the `content` block;
- layouts are named after the file, so `post.html` becomes layout `post` and a post
  with `layout: notes` looks for `notes.html`;
- only `*.html` files directly in `templates/` are read: subdirectories are ignored,
  and shared pieces belong in `{{define "name"}}` blocks inside one of the files;
- everything in `<head>` — description, canonical, Open Graph, Twitter Cards, the icon
  and feed links — is produced by `base.html`, so a rewritten base has to keep those
  tags to preserve the page metadata.

The data passed to templates is:

| Field | Contents |
| --- | --- |
| `.Site` | `Title`, `BaseURL`, `BasePath`, `FeedURL`, `SEO` (`Description`, `Image`, `Locale`, `TwitterSite`, `TwitterCreator`), `Year` |
| `.Page` | `Title`, `Description`, `Slug`, `Layout`, `URL`, `Date`, `DateISO`, `Updated`, `UpdatedISO`, `IsPost`, `Tags` (posts only; empty on pages) |
| `.SEO` | `Type`, `Title`, `URL`, `SiteName`, `Description`, `Image`, `Locale`, `PublishedTime`, `ModifiedTime`, `Author`, `Tags`, `TwitterCard`, `TwitterSite`, `TwitterCreator`, `NoIndex` |
| `.Posts` | index only: `Title`, `Description`, `URL`, `Date`, `DateISO`, `Updated`, `UpdatedISO`, `Tags` |
| `.Message` | 404 template only: `notFound.message` when the page has no Markdown body |
| `.Content` | the rendered Markdown, marked safe for HTML output |

A minimal `templates/post.html`:

```html
{{define "content"}}
<article class="post">
  <h1>{{.Page.Title}}</h1>
  {{.Content}}
</article>
{{end}}
```

Missing or empty `templates/` and `static/` directories are fine: the embedded theme
is used as is, which is exactly the state `init --no-theme` leaves behind.

## Project layout

```
cmd/gostaticblog/       CLI: init, build, clean (flags, usage, size report)
internal/build/         the pipeline: Build the site, prepare and clean outputDir
internal/config/        config.yaml loading, defaults, validation
internal/content/       front matter parsing, Markdown, post/page loading
internal/theme/         embedded default theme and per-file overlays
internal/theme/templates/   the embedded page templates
internal/theme/static/      the embedded static files
internal/render/        html/template setup and rendering
internal/render/site.go     site-wide template data and URL helpers
internal/render/seo.go      Open Graph and Twitter Card metadata
internal/render/page.go     per-document view models and template context
internal/siteurl/       canonical URL builder shared by pages, feed, sitemap and robots
internal/feed/          Atom 1.0 feed rendering (RFC 4287)
internal/sitemap/       sitemap.xml rendering
internal/robots/        robots.txt rendering (keeps a static/robots.txt)
internal/assets/        static file copying, HTML/CSS/JS minification
internal/precompress/   .gz/.br variants of the text files in the output
internal/scaffold/      content repository generator
examples/blog/          a scaffolded blog used as a smoke test for the example build
```

Only `cmd/gostaticblog` is a main package. Every other package lives under
`internal/`, so the module cannot be imported from outside: the generator is a
command, not a library. `internal/build.Site` is the entry point the CLI calls;
it is importable by anything inside this module.

## Development

```sh
make check     # gofmt check + go vet + go test
make build     # go build ./...
make race      # go test -race ./...
make fmt       # gofmt -w .
make fix       # apply the current modernizers; prints nothing when up to date
```

The same commands work without make:

```sh
go build ./...
go test ./...
go vet ./...
go fix ./...   # apply the current modernizers; prints nothing when the code is up to date
```


Release builds can stamp the version:

```sh
go build -ldflags "-X main.version=v1.0.0" ./cmd/gostaticblog
```

Without `-ldflags`, `gostaticblog --version` uses the module version recorded by
`go install` and falls back to the current release version (`v0.2.0`) for source builds,
never to a development placeholder.
