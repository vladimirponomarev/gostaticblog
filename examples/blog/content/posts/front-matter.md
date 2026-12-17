---
title: "Front matter"
date: 2020-01-05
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
    slug: my-post
    draft: false
    description: "A short summary for search engines and the feed."
    tags: go, static site
    layout: post
    ---

- title is the page heading and the title of the page;
- date orders the posts: the newest published post comes first;
- slug names the output file posts/<slug>.html;
- draft: true keeps the post out of the build;
- description becomes the meta description, Open Graph description and Atom
  summary;
- tags are written comma-separated (tags: go, static site) or as a YAML list;
  they become article:tag tags and Atom categories;
- layout picks the template: post, page or your own templates/<name>.html.
