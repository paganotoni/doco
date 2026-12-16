---
index: 6
---

Each page can have its own settings, in a YAML block at the top of the file:

```yml
---
title: Getting Started
description: Learn how to get started with Doco, from installation to initializing the documentation folder.
keywords: getting started, installation, doco
index: 2
---
```

### Title

Shown as the heading of the page, in the sidebar and in the browser tab. When not set, it comes from the file name: `getting_started.md` becomes "Getting Started".

### Description

Used in the meta tags of the page. When not set, the site's description is used.

### Keywords

Used in the meta tags of the page. When not set, the site's keywords are used.

### Index

Position of the page within its group. Pages without it go at the end.
