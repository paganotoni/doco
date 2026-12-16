---
title: Sidebar
index: 2
---

The sidebar holds the logo, your quick links and the navigation of your site.

![Side Bar](../assets/sidebar.png "Side Bar")

## Logo

Set with `logo`. Use `logo.dark_src` when your logo is hard to read on the dark theme.

## Quick links

Optional links listed above the navigation, set with `quick_links`. Each one has a `text`, a `link` and an `icon` from [Google's Material Symbols](https://fonts.google.com/icons).

## Navigation

The navigation is generated from your files and folders:

- Each folder is a group, named after the folder.
- Pages in the root folder come without a heading, unless you set `root_title`.
- Groups can be opened and closed by the reader.
- Navigation has **one level**: folders and the pages inside them.
- Files starting with an underscore, such as `_meta.md`, are not pages.

See [Navigation Order](/customization/navigation.html) to sort, rename or collapse groups.
