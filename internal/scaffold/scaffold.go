// Package scaffold creates a minimal content repository for gostaticblog.
// The generated project contains no Go code: only Markdown, YAML, templates,
// static assets and text.
package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/vladimirponomarev/gostaticblog/internal/theme"
)

// Options controls what Init writes into the project.
type Options struct {
	// NoTheme skips the copy of the default theme, so the project gets no
	// templates/ or static/ directory and the build uses the embedded theme as
	// is. The zero value copies the theme, which makes every template, style
	// and icon editable in place.
	NoTheme bool
}

// file is one scaffold entry: a slash-separated path relative to the project
// directory and the exact bytes to write there.
type file struct {
	name    string
	content []byte
}

// Init writes a small sample blog into dir, creating directories as needed.
// The project starts with seven posts, which exceeds the default
// pagination.pageSize of 6, so the standard theme renders pagination right
// away.
// Unless opts.NoTheme is set, the embedded default theme is copied into
// templates/ and static/ too: those files shadow the embedded theme from then
// on, and a file deleted from the project falls back to the embedded copy.
//
// Existing files are never overwritten: Init checks every target first and
// aborts before writing anything when one of them already exists. It returns
// the paths it created.
func Init(dir string, opts Options) ([]string, error) {
	if dir == "" {
		dir = "."
	}

	entries := []file{
		{"config.yaml", []byte(configFile)},
		{"content/posts/hello-world.md", []byte(fmt.Sprintf(helloWorldPost, time.Now().Format("2006-01-02")))},
		{"content/posts/markdown-basics.md", []byte(markdownBasicsPost)},
		{"content/posts/front-matter.md", []byte(frontMatterPost)},
		{"content/posts/code-blocks.md", []byte(codeBlocksPost)},
		{"content/posts/templates-and-layouts.md", []byte(templatesAndLayoutsPost)},
		{"content/posts/drafts-and-publishing.md", []byte(draftsAndPublishingPost)},
		{"content/posts/feed-sitemap-and-404.md", []byte(feedSitemapAnd404Post)},
		{"content/pages/about.md", []byte(aboutPage)},
		{".gitignore", []byte(gitignoreFile)},
		{"README.md", []byte(readmeFile)},
	}
	if !opts.NoTheme {
		themeEntries, err := themeFiles()
		if err != nil {
			return nil, err
		}
		entries = append(entries, themeEntries...)
	}

	targets := make([]string, len(entries))
	for i, entry := range entries {
		target := filepath.Join(dir, filepath.FromSlash(entry.name))
		targets[i] = target
		if _, err := os.Stat(target); err == nil {
			return nil, fmt.Errorf("%s already exists, refusing to overwrite", target)
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("stat %s: %w", target, err)
		}
	}

	created := make([]string, 0, len(entries))
	for i, entry := range entries {
		target := targets[i]
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return created, fmt.Errorf("create directory for %s: %w", target, err)
		}
		if err := os.WriteFile(target, entry.content, 0o644); err != nil {
			return created, fmt.Errorf("write %s: %w", target, err)
		}
		created = append(created, target)
	}
	return created, nil
}

// themeFiles reads the embedded default theme and lays it out as templates/
// and static/ entries, so a new project owns an editable copy of every file.
// fs.WalkDir visits names in lexical order, which keeps the created list and
// the written files deterministic.
func themeFiles() ([]file, error) {
	var files []file
	for _, source := range []struct {
		dir  string
		fsys fs.FS
	}{
		{"templates", theme.DefaultTemplates()},
		{"static", theme.DefaultStatic()},
	} {
		err := fs.WalkDir(source.fsys, ".", func(name string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			data, err := fs.ReadFile(source.fsys, name)
			if err != nil {
				return err
			}
			files = append(files, file{name: source.dir + "/" + name, content: data})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("scaffold: read embedded theme: %w", err)
		}
	}
	return files, nil
}

const configFile = `# gostaticblog configuration.
siteTitle: "My Blog"
# baseURL is required and must be absolute: canonical links, og:url, Atom ids,
# sitemap.xml and robots.txt are all built from it. A trailing "/" is fine.
baseURL: "https://example.com"

# Paths are relative to the directory where gostaticblog runs.
contentDir: "./content"
templatesDir: "./templates" # optional: only files that override the default theme
staticDir: "./static"       # optional: only files that override the default theme
outputDir: "./output"

# How page addresses are written in the canonical links, og:url, Atom ids,
# sitemap.xml and the links between the pages. false: /about.html — works on
# any static host. true: /about — the host must then serve /about from
# about.html and redirect .html to it (the nginx configuration in the
# generator's README does both).
# urls:
#   extensionless: false

# Post pagination: index.html lists the newest pageSize posts. When there are
# more, the numbered pages are written to output/posts/1.html, posts/2.html, ...
# and linked from the list (posts/1 repeats the home page and its links point
# at the home page).
# pagination:
#   pageSize: 6   # posts per listing page; 0 disables pagination

# Atom 1.0 feed: output/feed.xml plus an autodiscovery <link> in every page.
# The defaults below are already active; uncomment to change them.
# feed:
#   enabled: true        # false: no feed and no <link rel="alternate">
#   filename: "feed.xml" # path relative to outputDir
#   limit: 20            # newest posts in the feed; 0 includes every post
#   author: "Your Name"  # used when a post has no "author"
#   id: ""               # defaults to baseURL + "/" + filename

# Open Graph and Twitter Cards: site-wide defaults, overridable in front matter.
# Without this section the tags still work: og:title falls back to siteTitle,
# there is no description or image, and twitter:card is "summary".
# seo:
#   description: "A minimal static blog built with gostaticblog."
#   image: "og-default.png" # static/og-default.png; a full https:// URL works too
#   locale: "en_US"         # og:locale, for example ru_RU
#   twitter:
#     site: "@yoursite"     # both handles must start with "@"
#     creator: "@yourauthor"

# 404 page: output/404.html, generated on every build.
# Put content/pages/404.md in the repository to replace the title and text.
# notFound:
#   enabled: true
#   title: "404 — Page Not Found"
#   message: "The page you are looking for does not exist. Try the home page."
`

// helloWorldPost is a fmt template: %s is replaced with the creation date.
const helloWorldPost = `---
title: "Hello, world"
date: %s
slug: hello-world
draft: false
description: "The first post on a brand-new blog."
layout: post
tags: go, static site
---

This is the first post. More to come.

The site is built by **gostaticblog**: Markdown with YAML on top, and out comes plain static HTML.

## What next

- add a new file to content/posts/;
- edit the templates and styles in templates/ and static/;
- rebuild the site with gostaticblog build.
`

// The six posts below ship with every new project alongside hello-world.md.
// With the default pagination.pageSize of 6 they make the listing span two
// pages, so the standard theme renders its pagination navigation right away.
// They are dated in 2020 so hello-world.md (dated today) stays the newest.
const markdownBasicsPost = `---
title: "Markdown basics"
date: 2020-01-06
slug: markdown-basics
draft: false
description: "Headings, lists, links, quotes and tables in Markdown."
layout: post
tags: markdown, writing
---

Every post is a Markdown file: write the text, and the build turns it into HTML.
The renderer understands GitHub Flavored Markdown, so the usual syntax works
out of the box.

## Headings and emphasis

Start headings with #, make text **bold** or *italic*, and link to
[other pages](/about.html). Headings get stable ids automatically, so sections
can be linked directly.

## Lists, quotes and tables

- lists start with a dash;
- quotes start with a greater-than sign;
- tables use pipes and a separator row.

| Feature   | Supported |
| --------- | --------- |
| Tables    | yes       |
| Task list | yes       |
`

const frontMatterPost = `---
title: "Front matter"
date: 2020-01-05
updated: 2020-01-07
slug: front-matter
draft: false
description: "The YAML block at the top of every post."
layout: post
tags: yaml, front matter
---

Each Markdown file starts with a YAML front matter block between two --- lines.
The build reads it before rendering the body.

    ---
    title: "My post"
    date: 2024-01-15
    updated: 2024-02-20
    slug: my-post
    draft: false
    description: "A short summary for search engines and the feed."
    tags: go, static site
    layout: post
    ---

- title is the page heading and the title of the page;
- date is the publication date: it orders the posts and is shown on the post
  page and in the list;
- updated is the modification date: when set, the page and the list show an
  Updated line, and article:modified_time and the Atom feed use it; without it
  date is used;
- slug names the output file posts/<slug>.html;
- draft: true keeps the post out of the build;
- description becomes the meta description, Open Graph description and Atom
  summary;
- tags are written comma-separated (tags: go, static site) or as a YAML list;
  they become article:tag tags and Atom categories;
- layout picks the template: post, page or your own templates/<name>.html.
`

const codeBlocksPost = `---
title: "Code blocks"
date: 2020-01-04
slug: code-blocks
draft: false
description: "How to show code in a post."
layout: post
tags: markdown, code
---

There are two ways to show code in Markdown.

## Indented code

Indent every line by four spaces or one tab:

    package main

    import "fmt"

    func main() {
        fmt.Println("Hello, world")
    }

## Inline code

Wrap a short snippet in backticks to render it inline, for example
gostaticblog build or --page-size=4.

## Escaping HTML

Raw HTML in Markdown is passed through to the page, so write &lt;b&gt; when you
want to show the tag itself instead of making the text bold.
`

const templatesAndLayoutsPost = `---
title: "Templates and layouts"
date: 2020-01-03
slug: templates-and-layouts
draft: false
description: "How templates/ overrides the default theme."
layout: post
tags: templates, theme
---

The default theme is built into the binary. gostaticblog init copies it into
templates/ and static/, so every file can be edited in place.

- templates/base.html holds the whole document and the <head>: title,
  description, canonical, Open Graph, Twitter Cards and the feed link;
- templates/index.html, post.html, page.html and 404.html fill the content
  block declared in base.html;
- a new file templates/notes.html becomes the notes layout: put layout: notes
  in the front matter of a post or a page;
- a file deleted from templates/ or static/ falls back to the embedded theme,
  while the files you keep stay as they are.

Files in static/ are served from the root of the site, including nested
directories: static/images/logo.png becomes /images/logo.png.
`

const draftsAndPublishingPost = `---
title: "Drafts and publishing"
date: 2020-01-02
slug: drafts-and-publishing
draft: false
description: "From a draft in content/posts/ to the finished output/ directory."
layout: post
---

A post with draft: true is loaded but not published: it gets no page, stays out
of the listing, the feed and sitemap.xml, and does not count towards
pagination. Remove the line or set it to false when the post is ready.

## Build

    gostaticblog build

The finished site is written to output/: HTML pages, static assets, 404.html,
feed.xml, sitemap.xml and robots.txt. Text files are minified and get
pre-compressed .gz and .br twins next to them.

## Clean

    gostaticblog clean

Removes the output directory. Every build starts with an empty output
directory anyway, so stale pages never survive a rebuild.
`

const feedSitemapAnd404Post = `---
title: "Feed, sitemap and 404"
date: 2020-01-01
slug: feed-sitemap-and-404
draft: false
description: "The files every build generates for readers and search engines."
layout: post
---

Besides the pages, every build writes a few files for readers and search
engines:

- output/feed.xml is an Atom 1.0 feed of the newest published posts, limited
  by feed.limit (20 by default); every page links to it so readers find it
  automatically;
- output/sitemap.xml lists the canonical URLs of the home page, the published
  posts, the pagination pages and the static pages;
- output/robots.txt allows crawling and points at sitemap.xml;
- output/404.html uses the same theme as the rest of the site and is marked
  noindex.

To customise the 404 page, add content/pages/404.md with your own title and
text. On nginx, serve it with error_page 404 /404.html.
`

const aboutPage = `---
title: "About"
slug: about
layout: page
---

This is the "About" page. It lives in content/pages/about.md and is built into about.html.

Use it to tell people about yourself, the blog, or how to get in touch.
`

const gitignoreFile = "output/\n"

const readmeFile = `# My Blog

Статический блог, собранный генератором gostaticblog.

## Сборка

    gostaticblog build

Готовый сайт появится в каталоге output/. Удалить его:

    gostaticblog clean

## Структура

- content/posts/ — посты (Markdown + YAML front matter);
- content/pages/ — статические страницы;
- templates/ — шаблоны темы: base.html, index.html, post.html, page.html, 404.html;
- static/ — стили, скрипт и иконки: style.css, app.js, favicon.svg, favicon.ico,
  apple-touch-icon.png;
- config.yaml — настройки сайта.

## Как менять тему

gostaticblog init скопировал тему в проект, поэтому менять можно любой файл:
шаблоны — в templates/, стили, скрипт и иконки — в static/. Правьте копии на месте.

- base.html — весь документ и весь <head>: title, description, canonical, Open Graph,
  Twitter Cards, ссылки на иконки и ленту. Если правите его, сохраните эти теги —
  их выводит именно он.
- index.html, post.html, page.html, 404.html — содержимое соответствующих страниц;
  каждый файл заполняет блок content, объявленный в base.html.
- новый файл templates/notes.html становится layout'ом notes: укажите layout: notes
  во front matter поста или страницы.
- переопределение пофайловое: файл, удалённый из templates/ или static/, снова берётся
  из встроенной темы, а остальные ваши копии остаются как есть.
- templates/ читается без подкаталогов: дополнительные шаблоны объявляйте через
  {{define "имя"}} внутри одного из файлов.
- файлы из static/ отдаются из корня сайта: static/img/logo.png → /img/logo.png.

Проект без копии темы (только config.yaml, content/ и README.md):

    gostaticblog init --no-theme

## Сжатие и favicon

Сборка сжимает всё, что имеет смысл сжимать:

- минификация — HTML, CSS и JavaScript очищаются от комментариев, лишних кавычек
  и пробелов;
- pre-compression — рядом с каждым текстовым файлом (HTML, CSS, JS, SVG, XML, TXT,
  JSON) появляются готовые <файл>.gz и <файл>.br, и nginx или Caddy отдают их без
  сжатия на лету; сжатая версия появляется, только если она меньше исходника —
  у крошечного robots.txt .gz вышел бы больше самого файла, поэтому у него только .br;
- бинарные файлы (PNG, JPG, ICO, WOFF2) копируются байт в байт: повторное сжатие
  им не помогает.

Если хостинг не умеет отдавать .br:

    gostaticblog build --precompress-algos=gzip   # только .gz
    gostaticblog build --no-precompress           # вообще без .gz и .br

Флаг --no-minify отключает минификацию (удобно при отладке шаблонов), а --report
печатает таблицу размеров до и после каждого шага сжатия.

Pre-compressed файлы не уменьшают репозиторий, но уменьшают трафик. Если хостинг
(Cloudflare, nginx gzip_static) сжимает на лету, .gz/.br не обязательны, однако с
ними результат не зависит от настроек сервера.

## Как заменить favicon

Копии иконок темы уже лежат в static/ — достаточно заменить файлы:

    static/favicon.svg            # векторная иконка для современных браузеров
    static/favicon.ico            # растровый fallback 32x32 для старых браузеров
    static/apple-touch-icon.png   # опционально: иконка для iOS

Переопределение пофайловое: заменили только favicon.svg — остальные иконки остаются
своими; удалили файл — вместо него снова используется встроенная версия. Ссылки
строятся через baseURL, поэтому иконки находятся и на вложенных страницах
(/posts/...). Какие иконки подключать, решает templates/base.html.

## Лента (Atom 1.0)

Сборка создаёт output/feed.xml — ленту Atom 1.0 (RFC 4287), а в <head> каждой
страницы появляется <link rel="alternate" type="application/atom+xml">, поэтому
браузеры, читалки и расширения находят ленту автоматически.

Настройки в config.yaml (по умолчанию лента включена):

    feed:
      enabled: true        # false: ни файла, ни ссылки на ленту
      filename: "feed.xml" # путь относительно outputDir
      limit: 20            # сколько последних постов попадает в ленту; 0 — все
      author: "Your Name"  # автор, если в посте не указан свой
      id: ""               # по умолчанию baseURL + "/" + filename

В ленту попадают только опубликованные посты (draft: true пропускается), новые
сверху. У каждой записи стабильный id (baseURL/posts/<slug>.html), даты в RFC
3339, экранированный HTML в <content type="html"> и <summary>: description из
front matter либо первые ~200 символов текста без HTML. Поля front matter
updated, author и tags тоже учитываются: updated становится <updated> записи
(без него берётся date), author — именем автора, tags превращаются
в <category term>.

Ленту стоит проверить на https://validator.w3.org/feed/ и в читалке (Feedly,
Miniflux, Inoreader). Генерируется только Atom: это современный стандарт со
строгой спецификацией, а RSS 2.0 для блога избыточен — если понадобится RSS для
подкастов, это будет отдельная фича.

## SEO и соцсети

Во всех HTML-страницах сборка автоматически выводит:

- Open Graph (og:type, og:title, og:url, og:site_name и, если есть данные,
  og:description, og:image, og:locale) — их читают Facebook, Telegram, LinkedIn, VK;
- Twitter Cards (twitter:card, twitter:title и, если есть данные, описания,
  картинки и аккаунты) — их читает Twitter/X;
- <meta name="description"> и <link rel="canonical"> (абсолютный URL страницы).

Дублирование OG и Twitter Cards сделано сознательно: это разные наборы тегов для
разных платформ. Значения берутся из front matter поста, затем из секции seo в
config.yaml:

    seo:
      description: "Блог о Go и статических сайтах."
      image: "og-default.png" # файл static/og-default.png; можно https:// URL
      locale: "ru_RU"
      twitter:
        site: "@yoursite"     # оба аккаунта должны начинаться с "@"
        creator: "@yourauthor"

Front matter поста перекрывает эти значения:

    ---
    title: "Мой пост"
    date: 2024-05-06             # дата публикации: сортировка и article:published_time
    updated: 2024-06-07          # дата обновления: строка Updated и article:modified_time
    description: "О чём пост — уходит в meta description, OG и <summary> ленты."
    image: "covers/my-post.png"  # файл static/covers/my-post.png
    author: "Jane Doe"           # article:author
    twitter: "@janedoe"          # twitter:creator
    tags: go, ssg                # можно через запятую; article:tag для каждого тега
    ---

Теги можно писать через запятую (tags: go, ssg) или YAML-списком; пробелы вокруг
запятых и повторяющиеся теги отбрасываются. Каждый тег становится article:tag и
категорией Atom-ленты.

Дата публикации (date) выводится на странице и в списке; если указана дата
обновления (updated), на странице и в списке появляется строка Updated. В
машиночитаемых данных updated попадает в article:modified_time и <updated> ленты,
а без него используется date.

og:type: website на главной и статических страницах, article на постах (там же
article:published_time, article:modified_time, article:author и article:tag).
Картинка указывается так:
covers/og.png — это файл static/covers/og.png (статические файлы отдаются из корня
сайта, поэтому URL — /covers/og.png); /og.png — путь от корня домена; https:// URL
используется как есть. Префикс /static/ в URL не входит: пишите og.png, а не
/static/og.png. Twitter-аккаунт из front matter можно писать без «@» — он добавится
автоматически; в config.yaml «@» обязателен, иначе сборка падает с понятной ошибкой.

Посмотреть, как выглядит карточка, можно здесь:

- Facebook Sharing Debugger — https://developers.facebook.com/tools/debug/
- Twitter Card Validator — https://cards-dev.twitter.com/validator
- LinkedIn Post Inspector — https://www.linkedin.com/post-inspector/

## Канонические URL

На каждой индексируемой странице сборка выводит ровно один
<link rel="canonical"> с абсолютным URL:

- главная — baseURL с завершающим слэшем: https://example.com/;
- пост — https://example.com/posts/<slug>.html;
- статическая страница — https://example.com/<slug>.html.

Значение всегда вычисляется из baseURL и пути страницы: отдельной настройки нет,
и сломать canonical произвольным URL нельзя. Хвостовой слэш в baseURL
нормализуется, поэтому https://example.com/ и https://example.com дают одинаковый
результат; query-параметров и якорей (#...) в canonical не бывает. Пустой baseURL
или строка без схемы http(s) (например example.com) останавливают сборку с
понятной ошибкой.

Ключ urls.extensionless: true убирает расширение из адресов: /about и
/posts/hello-world вместо /about.html и /posts/hello-world.html. Меняются только
адреса — файлы остаются с расширением, — но меняются сразу везде: в canonical,
og:url, id и ссылках ленты, sitemap.xml и во всех ссылках между страницами.
Поэтому хостинг должен отдавать /about из about.html и перенаправлять .html на
такой адрес; без этого правила адрес вернёт 404, и ключ по умолчанию выключен.
Готовая конфигурация nginx есть в README генератора.

Canonical не одинок: из того же значения строятся og:url, id и ссылка записи в
Atom-ленте, <loc> в sitemap.xml и строка Sitemap: в robots.txt. Поэтому адрес
поста везде одинаковый — без расхождений в схеме, подкаталоге и завершающем
слэше. На 404.html canonical не выводится: страница помечена noindex.

Заодно каждая сборка создаёт:

- output/sitemap.xml — canonical-URL главной, всех опубликованных постов и
  страниц; черновики, 404.html и feed.xml туда не попадают;
- output/robots.txt — правила «User-agent: *» и «Allow: /» плюс строка Sitemap:
  с абсолютным адресом sitemap.xml. Если в static/robots.txt лежат свои правила,
  файл сохраняется как есть, а строка Sitemap: добавляется только если её нет.

Проверка в Google Search Console: разверните сайт, откройте «Проверка URL» для
поста и сравните «Выбранный Google canonical» со значением тега в исходном коде.
Быстрая проверка из терминала:

    curl -s https://example.com/posts/hello-world.html | grep canonical

Главный сценарий: сайт доступен и с www, и без, и по http, и по https. Укажите в
baseURL тот адрес, который должен индексироваться, — canonical, sitemap и лента
будут указывать только на него.

## Пагинация

Пока опубликованных постов не больше pagination.pageSize (по умолчанию 6),
index.html показывает их все, а пронумерованных страниц нет. Когда постов
становится больше, список делится на страницы: первая остаётся на главной, а
пронумерованные лежат в output/posts/1.html, output/posts/2.html и т.д. Внизу
списка появляется навигация «← Newer», номера страниц и «Older →».

Новый проект создаётся с семью постами, поэтому навигация по страницам видна
сразу после первой сборки: главная показывает шесть новых постов, а седьмой
попадает на output/posts/2.html.

    pagination:
      pageSize: 6   # постов на странице; 0 выключает пагинацию

Для разовой сборки число можно переопределить флагом: gostaticblog build
--page-size=4 (0 выключает пагинацию, отрицательное значение — ошибка).

Страница posts/1.html повторяет главную, поэтому её canonical указывает на "/",
а ссылки навигации на первую страницу («1» и «← Newer» на второй странице) ведут
на главную, а не на /posts/1.html. У страниц 2..N canonical свой — на саму
страницу пагинации; они же попадают в sitemap.xml. Черновики в пагинации не
участвуют. Если слаг поста совпадает с номером страницы (например, posts/1),
сборка остановится с ошибкой: переименуйте пост или измените
pagination.pageSize.

## Страница 404

Каждая сборка создаёт output/404.html: ту же тему, что и остальные страницы
(favicon, лента, OG-теги), но с <meta name="robots" content="noindex"> и без
<link rel="canonical">. В ленту и в sitemap.xml она не попадает, а noindex
исключает её из поиска.

Настройки в config.yaml:

    notFound:
      enabled: true
      title: "404 — Page Not Found"
      message: "Такой страницы нет. Попробуйте начать с главной."

Полная кастомизация — файл content/pages/404.md: его title заменяет
notFound.title, а тело — notFound.message. Без ключа layout страница рендерится
обычным шаблоном page; добавьте layout: 404, чтобы сохранить стандартную вёрстку
404 со ссылкой на главную. Вёрстка 404 — это templates/404.html, он уже лежит в
проекте, как и остальные шаблоны, и правится на месте.

Чтобы хостинг отдавал страницу:

- Netlify: правило "/* /404.html 404" в _redirects;
- GitHub Pages: 404.html в корне отдаётся автоматически;
- nginx: "error_page 404 /404.html;".

## Версия генератора

Версию фиксирует установка:

    go install github.com/vladimirponomarev/gostaticblog/cmd/gostaticblog@v0.3.0
`
