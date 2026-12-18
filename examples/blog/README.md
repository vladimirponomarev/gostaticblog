# My Blog

A static blog built with the gostaticblog generator.

## Build

    gostaticblog build

The finished site appears in `output/`. To remove it:

    gostaticblog clean

## Structure

- content/posts/ — posts (Markdown + YAML front matter); the example ships with seven
  posts, so pagination is rendered out of the box;
- content/pages/ — standalone pages;
- templates/ — theme templates: base.html, index.html, post.html, page.html, 404.html;
- static/ — styles, script and icons: style.css, app.js, favicon.svg, favicon.ico,
  apple-touch-icon.png, and nested files such as images/hello.svg;
- config.yaml — site settings.

## Changing the theme

`gostaticblog init` copied the theme into the project, so every file can be changed:
templates live in `templates/`, styles, script and icons in `static/`. Edit the copies in
place.

- base.html — the whole document and the whole `<head>`: title, description, canonical,
  Open Graph, Twitter Cards, links to the icons and the feed. If you edit it, keep these
  tags: this is the file that emits them.
- index.html, post.html, page.html, 404.html — the body of the matching pages; each file
  fills the `content` block declared in base.html.
- a new file `templates/notes.html` becomes the `notes` layout: set `layout: notes` in
  the front matter of a post or page.
- overrides are per file: a file deleted from `templates/` or `static/` falls back to
  the embedded theme, while the rest of your copies stay as they are.
- `templates/` is read without subdirectories: declare extra templates with
  `{{define "name"}}` inside one of the files.
- files in `static/` are served from the site root, preserving their relative paths:
  `static/img/logo.png` → `/img/logo.png`, `static/images/hello.svg` →
  `/images/hello.svg`. Subdirectories are copied recursively, with no extra
  configuration, so scripts, styles and images can live either at the root or in
  folders.

A project without a copy of the theme (only config.yaml, content/ and README.md):

    gostaticblog init --no-theme

## Compression and favicon

The build minifies and pre-compresses everything that benefits from it:

- minification — HTML, CSS and JavaScript are stripped of comments, redundant quotes
  and whitespace;
- pre-compression — next to every text file (HTML, CSS, JS, SVG, XML, TXT, JSON) the
  build writes ready-made `<file>.gz` and `<file>.br` twins, and nginx or Caddy serve
  them without compressing on the fly; a compressed twin is written only when it is
  smaller than the original — a tiny robots.txt would get a larger `.gz`, so it only
  gets `.br`;
- binary files (PNG, JPG, ICO, WOFF2) are copied byte for byte: compressing them again
  does not help.

If the host cannot serve `.br`:

    gostaticblog build --precompress-algos=gzip   # .gz only
    gostaticblog build --no-precompress           # no .gz and no .br at all

`--no-minify` disables minification (handy when debugging templates), and `--report`
prints a size table before and after every compression step.

Pre-compressed files do not shrink the repository but do reduce traffic. If the host
(Cloudflare, nginx `gzip_static`) compresses on the fly, `.gz`/`.br` are optional,
although with them the result does not depend on server settings.

## How to replace the favicon

Copies of the theme icons already live in `static/` — just replace the files:

    static/favicon.svg            # vector icon for modern browsers
    static/favicon.ico            # raster 32x32 fallback for old browsers
    static/apple-touch-icon.png   # optional: iOS home screen icon

Overrides are per file: replacing only `favicon.svg` leaves the other icons yours;
deleting a file brings the embedded version back. Links are built through `baseURL`, so
the icons resolve on nested pages (`/posts/...`) too. Which icons are linked is decided
by `templates/base.html`.

## Feed (Atom 1.0)

The build creates `output/feed.xml` — an Atom 1.0 feed (RFC 4287) — and adds
`<link rel="alternate" type="application/atom+xml">` to the `<head>` of every page, so
browsers, readers and extensions discover the feed automatically.

Settings in config.yaml (the feed is enabled by default):

    feed:
      enabled: true        # false: no file and no feed link
      filename: "feed.xml" # path relative to outputDir
      limit: 20            # newest posts in the feed; 0 includes every post
      author: "Your Name"  # author used when a post has no author of its own
      id: ""               # defaults to baseURL + "/" + filename

Only published posts reach the feed (`draft: true` is skipped), newest first. Every
entry has a stable id (`baseURL/posts/<slug>.html`), dates in RFC 3339, escaped HTML in
`<content type="html">` and `<summary>`: the `description` from the front matter or the
first ~200 characters of text without HTML. The front matter fields `updated`, `author`
and `tags` are honoured too — `updated` becomes the entry `<updated>` (falling back to
`date`) and is shown as an `Updated ...` line on the post page, while tags become
`<category term>` elements.

Validate the feed at https://validator.w3.org/feed/ and in a reader (Feedly, Miniflux,
Inoreader). Only Atom is generated: it is the modern standard with a strict
specification, while RSS 2.0 is redundant for a blog — if RSS for podcasts is ever
needed, that will be a separate feature.

## SEO and social networks

Every HTML page produced by the build includes:

- Open Graph (og:type, og:title, og:url, og:site_name and, when available,
  og:description, og:image, og:locale) — read by Facebook, Telegram, LinkedIn, VK;
- Twitter Cards (twitter:card, twitter:title and, when available, descriptions, images
  and accounts) — read by Twitter/X;
- `<meta name="description">` and `<link rel="canonical">` (the absolute page URL).

Duplicating OG and Twitter Cards is deliberate: they are different tag sets for
different platforms. Values come from the post front matter, then from the `seo`
section of config.yaml:

    seo:
      description: "A blog about Go and static sites."
      image: "og-default.png" # file static/og-default.png; an https:// URL works too
      locale: "en_US"
      twitter:
        site: "@yoursite"     # both handles must start with "@"
        creator: "@yourauthor"

Post front matter overrides these values:

    ---
    title: "My post"
    description: "What the post is about — goes to meta description, OG and the feed <summary>."
    image: "covers/my-post.png"  # file static/covers/my-post.png
    author: "Jane Doe"           # article:author
    twitter: "@janedoe"          # twitter:creator
    tags: go, ssg                # comma-separated; also article:tag
    ---

Tags may be comma-separated (`tags: go, ssg`) or a YAML list; spaces around commas and
duplicate tags are dropped. Each tag becomes an `article:tag` and an Atom `<category>`.

`og:type` is `website` on the home page and static pages and `article` on posts (which
also carry `article:published_time`, `article:modified_time` (from `updated`, falling
back to `date`), `article:author` and `article:tag`). When `updated` is set, the post
page and the list show an `Updated ...` line. An image is
specified like this: `covers/og.png` is the file `static/covers/og.png` (static files
are served from the site root, so the URL is `/covers/og.png`); `/og.png` is a path from
the domain root; an `https://` URL is used as is. The `/static/` prefix is not part of
the URL: write `og.png`, not `/static/og.png`. A Twitter handle in front matter may omit
the leading "@" — it is added automatically; in config.yaml the "@" is required,
otherwise the build fails with a clear error.

Preview how the card looks here:

- Facebook Sharing Debugger — https://developers.facebook.com/tools/debug/
- Twitter Card Validator — https://cards-dev.twitter.com/validator
- LinkedIn Post Inspector — https://www.linkedin.com/post-inspector/

## Canonical URLs

Every indexable page gets exactly one `<link rel="canonical">` with an absolute URL:

- home page — baseURL with a trailing slash: https://example.com/;
- post — https://example.com/posts/<slug>.html;
- static page — https://example.com/<slug>.html.

The value is always computed from `baseURL` and the page path: there is no separate
setting, and an arbitrary URL cannot break the canonical link. A trailing slash in
`baseURL` is normalised, so https://example.com/ and https://example.com give the same
result; query parameters and fragments (`#...`) never appear in canonical URLs. An
empty `baseURL` or a string without an http(s) scheme (for example `example.com`) stops
the build with a clear error.

The key `urls.extensionless: true` removes the extension from addresses: `/about` and
`/posts/hello-world` instead of `/about.html` and `/posts/hello-world.html`. Only
addresses change — files keep their extensions — but everything changes at once:
canonical links, og:url, Atom ids and entry links, sitemap.xml and every link between
pages. The host must therefore serve `/about` from `about.html` and redirect `.html` to
that address; without that rule the address returns 404, and the key is off by default.
A ready nginx configuration is below in this README and in the generator's README.

Canonical is not alone: og:url, the Atom id and entry link, `<loc>` in sitemap.xml and
the `Sitemap:` line in robots.txt are built from the same value. That keeps the address
of a post identical everywhere — no differences in scheme, subdirectory or trailing
slash. `404.html` gets no canonical link: the page is marked `noindex`.

Every build also creates:

- `output/sitemap.xml` — the canonical URLs of the home page, all published posts and
  pages; drafts, 404.html and feed.xml are not listed;
- `output/robots.txt` — `User-agent: *` and `Allow: /` rules plus a `Sitemap:` line
  with the absolute sitemap.xml URL. If `static/robots.txt` carries custom rules, the
  file is kept as written and the `Sitemap:` line is added only when it is missing.

Check it in Google Search Console: deploy the site, open "URL Inspection" for a post and
compare the "Google-selected canonical" with the tag value in the page source. Quick
check from a terminal:

    curl -s https://example.com/posts/hello-world.html | grep canonical

The main scenario: the site answers on both `www` and the apex domain, over HTTP and
HTTPS. Put the address that should be indexed into `baseURL` — canonical links, the
sitemap and the feed will point only to it.

## Pagination

The example ships with seven posts, so the default page size of 6 already produces a
second listing page: `index.html` shows the six newest posts with numbered navigation,
and the seventh continues at `output/posts/2.html` (`/posts/2.html`, or `/posts/2` with
`urls.extensionless: true`).

As long as there are no more published posts than `pagination.pageSize` (6 by default),
index.html shows all of them and there are no numbered pages. Once there are more
posts, the list is split into pages: page 1 stays on the home page, and the numbered
pages are written to `output/posts/1.html`, `output/posts/2.html` and so on. Navigation
appears at the bottom of the list: "← Newer", the page numbers and "Older →".

    pagination:
      pageSize: 6   # posts per listing page; 0 disables pagination

For a one-off build the number can be overridden with a flag:
`gostaticblog build --page-size=4` (0 disables pagination, a negative value is an
error).

`posts/1.html` repeats the home page, so its canonical points to `/`, and the `1` and
`← Newer` links on page 2 point at `/` (or the base path), never at `/posts/1.html`.
Pages 2..N are canonical to themselves — each pagination page — and are listed in
sitemap.xml. Drafts do not participate in pagination. If a post slug matches a page
number (for example `posts/1`), the build stops with an error: rename the post or
change `pagination.pageSize`.

## 404 page

Every build creates `output/404.html`: the same theme as the other pages (favicon,
feed, OG tags), but with `<meta name="robots" content="noindex">` and without
`<link rel="canonical">`. It appears in neither the feed nor sitemap.xml, and `noindex`
keeps it out of search results.

Settings in config.yaml:

    notFound:
      enabled: true
      title: "404 — Page Not Found"
      message: "The page you are looking for does not exist. Try the home page."

Full customisation — the file `content/pages/404.md`: its title replaces
`notFound.title` and its body replaces `notFound.message`. Without the `layout` key the
page is rendered by the ordinary `page` template; add `layout: 404` to keep the standard
404 layout with a link to the home page. The 404 layout is `templates/404.html`, which
already lives in the project like the other templates and is edited in place.

To make the host serve the page:

- Netlify: the rule "/* /404.html 404" in `_redirects`;
- GitHub Pages: `404.html` at the root is served automatically;
- nginx: `error_page 404 /404.html;`.

## Nginx

`gostaticblog build` produces a plain directory of files, so any static web server can
host it. The configuration below is tuned for this blog: it serves the pre-compressed
`.gz`/`.br` twins instead of compressing on the fly, caches static assets at the root
(`style.css`, `app.js`) and in subdirectories (`images/hello.svg`, `js/app.js`,
`fonts/...`), keeps `404.html` internal and opens pages at extension-less addresses
(`/about`, `/posts/hello-world`, `/posts/2` for pagination pages), redirecting `.html`
and trailing slashes to them.

It expects `urls: extensionless: true` in config.yaml — uncomment those two lines in
this project. Canonical links, og:url, Atom ids, sitemap.xml and the links between
pages then name the same addresses nginx answers `200` on. With the default
`urls.extensionless: false` the site still works: remove the redirect blocks (`/index*`,
`\.html$`, trailing slash) and the extension-less `location`; the remaining
`location / { try_files $uri =404; }` serves every file at its own name.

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

# HTTP only for the ACME challenge and the redirect to HTTPS.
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

# www -> apex: the host used by canonical URLs, og:url and the sitemap.
server {
    listen      443 ssl;
    listen      [::]:443 ssl;
    http2       on;
    server_name www.example.com;

    ssl_certificate         /etc/letsencrypt/live/example.com/fullchain.pem;
    ssl_certificate_key     /etc/letsencrypt/live/example.com/privkey.pem;

    return 301 https://example.com$request_uri;
}

# --- main server -----------------------------------------------------------

server {
    listen      443 ssl;
    listen      [::]:443 ssl;
    http2       on;
    server_name example.com;

    root  /var/www/example.com;   # the contents of output/
    index index.html;

    ssl_certificate         /etc/letsencrypt/live/example.com/fullchain.pem;
    ssl_certificate_key     /etc/letsencrypt/live/example.com/privkey.pem;

    ssl_protocols       TLSv1.2 TLSv1.3;
    ssl_ciphers         ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305;
    ssl_prefer_server_ciphers off;
    ssl_session_cache   shared:SSL:10m;
    ssl_session_timeout 1d;
    ssl_session_tickets off;

    # No OCSP stapling: Let's Encrypt turned off its OCSP responders in 2025.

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

    location = / {
        try_files /index.html =404;
        expires -1;                            # Cache-Control: no-cache, ETag revalidates
    }

    location = /404.html {
        internal;                              # reachable only through error_page
        expires -1;
    }

    location = /404 {
        return 404;
    }

    location = /index.html {
        return 301 /;
    }

    location ~ ^/(?<dir>.*/)?index(?:\.html)?/?$ {
        return 301 /$dir;
    }

    # Page 1 of the listing repeats the home page: /posts/1 and /posts/1.html
    # point at the home page instead of serving a duplicate of index.html.
    location ~ ^/(?<prefix>.*/)?posts/1(?:\.html|/)?$ {
        return 301 /$prefix$is_args$args;
    }

    # /about.html -> /about; relative redirects keep sub-path deployments working.
    location ~ ^/(?<clean>.+)\.html$ {
        return 301 /$clean$is_args$args;
    }

    # /about/ -> /about; a directory with its own index.html is served instead.
    location ~ ^/(?<clean>.+[^/])/$ {
        if (-f $document_root/$clean.html) {
            return 301 /$clean$is_args$args;
        }
        try_files /$clean/index.html =404;
        expires -1;
    }

    # /about from about.html, /posts/hello-world from posts/hello-world.html,
    # /posts/2 from posts/2.html (pagination pages).
    location ~ ^/(?<page>(?:[^/.]+/)*[^/.]+)$ {
        if (-f $document_root/$page/index.html) {
            return 301 /$page/;
        }
        try_files /$page.html =404;
        expires -1;
    }

    # Static assets at the root (style.css, app.js) and in subdirectories
    # (images/hello.svg, js/app.js, fonts/...): the extension matches anywhere.
    location ~* \.(css|js|svg|ico|png|jpg|jpeg|gif|webp|avif|woff2?|ttf|otf|eot|mp4|webm)$ {
        try_files $uri =404;
        expires 7d;
        access_log off;
    }

    location / {
        try_files $uri =404;
    }

    error_page 404 /404.html;
}
```

Enable the site and issue a certificate:

```sh
sudo mkdir -p /var/www/certbot /var/www/example.com
sudo certbot certonly --webroot -w /var/www/certbot -d example.com -d www.example.com
sudo ln -s /etc/nginx/sites-available/example.com /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
```

Things worth knowing:

- `baseURL` and `server_name` must agree. Upload `output/` to `/var/www/example.com`
  for the root deployment; for a sub-path (`baseURL: "https://example.com/blog/"`)
  upload `output/` to `/var/www/blog/` and keep `root /var/www`, because the redirects
  are relative and stay inside `/blog/`.
- `location = /404.html { internal; }` keeps the page reachable only through
  `error_page 404`, and the response keeps the 404 status instead of `200`.
- `gzip_static on` needs no `gzip on`: every text file large enough to profit has a
  `.gz` twin. A file without a twin (a tiny `robots.txt`) is served as is. Without the
  `brotli` module, drop `brotli_static on;` and clients get the `.gz` twin; with
  `--no-precompress`, add plain `gzip on;` instead.
- HTML is served with `expires -1` (`Cache-Control: no-cache`): the browser revalidates
  and gets a cheap `304` from the `ETag` after a rebuild, so a new post never hides
  behind a stale cache. Styles, scripts, icons, images and fonts — at the root or in
  subdirectories — get a week (`7d`), long enough to cut requests and short enough that
  a theme change is picked up without renaming files.
- Pagination pages need no extra rules: `/posts/2` is served from `posts/2.html` by the
  same extension-less location as `/about`, and `/posts/1` (as well as `/posts/1.html`)
  redirects to `/`, its canonical address.
- No CSP is included on purpose: the policy depends on the theme and on what you embed.
  The default theme loads only `style.css` and `app.js` from the same origin, so
  `default-src 'self'` is a reasonable starting point.

## Generator version

The version is pinned by the installation:

    go install github.com/vladimirponomarev/gostaticblog/cmd/gostaticblog@v0.3.0

