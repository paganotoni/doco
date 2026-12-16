---
index: 1
title: The meta.md file
---

The root `_meta.md` file configures the whole site. `doco init` creates it in your documentation folder. Its settings go in a YAML block:

```yml
---
name: Acme
description: "Documentation for Acme."
keywords: "acme,api,docs"
favicon: "/assets/favicon.png"
ogimage: "/assets/og.png"
copy: "© $YEAR Acme"
index: -1

logo:
  src: "/assets/logo.png"
  dark_src: "/assets/logo-dark.png"
  link: "/"

theme:
  color: "#2d31a6"

github: "https://github.com/acme/acme"

announcement:
  text: "Version 2 is out"
  link: "/changelog.html"

external_links:
  - text: "Docs"
    link: "/"

cta:
  text: "Install"
  link: "/getting_started.html"

quick_links:
  - text: "Repository"
    link: "https://github.com/acme/acme"
    icon: "code"

root_title: "Start"
copy_page: true
toc: true
---
```

## All options

| Option | What it sets | When not set |
| --- | --- | --- |
| `name` | Name of the site, used in page titles | `Doco` |
| `description` | Description for pages without their own | `Documentation site` |
| `keywords` | Keywords for pages without their own | `documentation, site, doco` |
| `favicon` | Browser tab icon | No icon |
| `ogimage` | Preview image when a page is shared | No social meta tags |
| `copy` | Footer text, `$YEAR` becomes the current year | `© $YEAR Doco` |
| `index` | Position of the root pages among the groups | At the end |
| `logo.src` | Logo image | Doco's logo, bundled |
| `logo.dark_src` | Logo on the dark theme | Same as `logo.src` |
| `logo.link` | Where the logo leads | `/` |
| `theme.color` | Accent color | Indigo |
| `github` | GitHub link in the top bar | Doco's repository |
| `announcement` | `text` and `link` next to the search | Hidden |
| `external_links` | List of `text` and `link` in the top bar | None |
| `cta` | `text` and `link` of the highlighted button | Hidden |
| `quick_links` | List of `text`, `link` and `icon` in the sidebar | None |
| `root_title` | Sidebar heading for the root pages | No heading |
| `copy_page` | "Copy page" button | `true` |
| `toc` | "On this page" list | `true` |
