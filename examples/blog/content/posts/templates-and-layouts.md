---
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
