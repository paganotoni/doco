---
index: 2
title: General Options
---

General options name your site and give it your brand. They go in the root [`_meta.md` file](/customization/meta_file.html).

## Site details

```yml
name: Doco
url: https://doco.sh
description: Doco is a CLI tool to generate static documentation websites from markdown files.
keywords: keywords,for,seo
favicon: /assets/favicon.png
ogimage: /assets/og.png
copy: "© $YEAR Doco"
index: -1
```

- **name**: Name of the site, shown in the browser tab next to the page title.
- **url**: Base URL of the deployed site (for example `https://doco.sh`). Used to generate absolute links in `llms.txt` and to emit `sitemap.xml`.
- **description** and **keywords**: Used in the meta tags of pages that don't set their own.
- **favicon**: Icon of the browser tab.
- **ogimage**: Image shown when a page is shared. The social meta tags are only added when it is set.
- **copy**: Footer text. `$YEAR` is replaced with the current year.
- **index**: Position of the root pages among the sidebar groups.

## Brand

```yml
logo:
  src: /assets/logo.png
  dark_src: /assets/logo-dark.png
  link: /
theme:
  color: "#2d31a6"
```

- **logo.src**: Your logo.
- **logo.dark_src**: Logo used on the dark theme. Defaults to `logo.src`.
- **theme.color**: Accent color, as a hex value or a color name. The dark theme uses a lighter shade of it.

## Layout

```yml
cta:
  text: Install
  link: /getting_started.html
root_title: Start
copy_page: true
toc: true
```

- **cta**: Highlighted button in the top bar.
- **root_title**: Sidebar heading for the pages in the root folder. Without it they are listed with no heading.
- **copy_page**: Shows a button that copies the page as markdown. Enabled by default.
- **toc**: Shows the "On this page" list of headings. Enabled by default.
- **llms**: Generates markdown mirrors, `llms.txt`, and `llms-full.txt` for AI agents. Enabled by default.

## AI agents

By default, every Doco build emits machine-friendly files alongside the HTML site so AI coding agents can read your docs without scraping HTML:

- **Per-page `.md` mirrors**: Every page (such as `/getting_started.html`) has a clean markdown counterpart (`/getting_started.md`) linked from `<head>` via `<link rel="alternate" type="text/markdown">`.
- **`/llms.txt`**: A structured markdown index of all sections and pages in sidebar order.
- **`/llms-full.txt`**: All documentation pages concatenated in order for single-request ingestion.
- **`/sitemap.xml`**: Generated automatically when `url` is set in `_meta.md`.
- **Content negotiation in `doco serve`**: Requests with `Accept: text/markdown` receive the markdown mirror directly.

Set `llms: false` in `_meta.md` to disable the `.md` mirrors and `llms*.txt` files.

## Custom styles

To override Doco's default styles, create a `styles.css` file at the root of your documentation folder. Doco embeds it after the default theme on every generated page, so you only need to write the rules or CSS variables you want to change:

```css
:root {
  --accent: #0f766e;
  --bg: #fffdf9;
  --side-w: 290px;
}

#sidebar {
  border-right: 1px solid var(--line);
}
```

Key CSS variables include `--accent`, `--brand`, `--bg`, `--side-bg`, `--panel`, `--ink`, `--soft`, `--line`, `--code-bg`, `--code-ink`, `--display`, `--body`, `--mono`, `--side-w`, and `--toc-w`.

## 404 page

Doco generates a `404.html` page automatically so static hosts such as GitHub Pages or Cloudflare Pages can serve it for missing routes. To customize its content, add a `_404.md` file at the root of your documentation folder (it is excluded from the sidebar and search index).
