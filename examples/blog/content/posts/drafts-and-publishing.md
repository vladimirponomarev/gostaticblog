---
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
