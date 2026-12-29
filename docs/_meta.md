---
# Name of the website, is used on the pages description and
# In the meta tags.
name: Doco
url: "https://doco.sh"
description: "Doco is a CLI tool to generate static documentation websites from markdown files."
keywords: "keywords,for,seo"
ogimage: "/assets/og.png"

# Index defines where the pages in the root will be positioned.
index: -1
favicon: "/assets/favicon.png"

logo:
  src: "/assets/logo.png"
  # Used instead of src on the dark theme
  dark_src: "/assets/logo-dark.png"
  link: "/"

# Accent color of the site
theme:
  color: "#2d31a6"

# Sidebar heading for the pages in the root folder
root_title: "Start"

# Link to the Github repository, shown on the top right of the site
github: "https://github.com/paganotoni/doco"

# External links go in the top navigation bar.
external_links:
  - text: "Docs"
    link: "/"
  - text: "Changelog"
    link: "https://github.com/paganotoni/doco/releases"

# CTA button shows on the top bar.
cta:
  text: "Install"
  link: "/getting_started.html"

# Page features, both are enabled by default
copy_page: true
toc: true

# Optional:
# announcement:
#   text: "Check our Github repository."
#   link: "https://github.com/paganotoni/doco"
# quick_links:
#   - text: "Repository"
#     link: "https://github.com/paganotoni/doco"
#     # Icons use google material icons
#     icon: "code"

# Shows on each of the documentation pages
# $YEAR is replaced with the current year.
copy: "© $YEAR Doco"
---
