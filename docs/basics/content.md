---
title: Content Section
index: 3
---

The content section is where your markdown is displayed.

![Content](<../assets/content.png>)

The page title comes from the front matter, or from the file name, so you don't need to start the file with a `#` heading.

## Markdown support

Doco supports GitHub Flavored Markdown, including tables, task lists, strikethrough and automatic links. Raw HTML is not rendered, so videos can't be embedded.

## Headings

Every heading can be linked to: hover over it to reveal the `#` link. Second and third level headings are listed under "On this page".

## Code blocks

Add a language after the opening backticks to highlight the syntax. Every block has a "Copy" button, which leaves out the leading `$` prompts.

## Images

Put your images in the `assets` folder of your documentation and link them with a relative path. Readers can click an image to enlarge it. The `assets` folder is copied to the generated site, and the build fails if it doesn't exist.

## Links between pages

Link to other pages with their generated path, such as `/getting_started.html`.

## Copy page

The "Copy page" button copies the markdown of the page, without its front matter.
