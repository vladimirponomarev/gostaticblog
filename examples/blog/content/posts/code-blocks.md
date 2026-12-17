---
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
