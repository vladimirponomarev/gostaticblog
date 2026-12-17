---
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
