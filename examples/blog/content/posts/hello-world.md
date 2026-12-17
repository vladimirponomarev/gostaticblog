---
title: "Hello, world"
date: 2026-12-11
slug: hello-world
draft: false
description: "The first post on a brand-new blog."
layout: post
tags: go, static site
---

This is the first post. More to come.

![Hello](/images/hello.svg)

The image above is `static/images/hello.svg`: subdirectories of `static/` are copied
recursively, so nested assets keep their paths (`/images/hello.svg`), just like the root
ones (`/style.css`).

The site is built by **gostaticblog**: Markdown with YAML on top, and out comes plain static HTML.

## What next

- add a new file to content/posts/;
- edit the templates and styles in templates/ and static/;
- put new scripts, styles or images in static/ — subdirectories such as static/images/
  are copied too;
- rebuild the site with gostaticblog build.
