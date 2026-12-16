---
index: 4
title: Navigation Order
---
By default pages are in alphabetical order. You can change the order by adding an `index` property to folders and files. The `index` property is a number that defines the order of the page in the navigation. The lower the number, the higher the page will be in the navigation.

## Folders

To order the folders, you need to add an `index` property to the `_meta.md` file of the folder. The `index` property is a number that defines the order of the folder in the navigation. The lower the number, the higher the folder will be in the navigation.

A folder's `_meta.md` also accepts a `title`, to replace the one taken from the folder name, and `collapsed`, to keep the group closed until the reader opens it or visits one of its pages:

```yml
---
index: 3
title: The CLI
collapsed: true
---
```

## Files

To order files, add an `index` property to the front matter at the top of the file. The `index` property is a number that defines the order of the file in the navigation. Same rule applies: The lower the number, the higher the file will be in the navigation.

## Items without an index

Pages without an `index` go after the ones that have it, in alphabetical order.

Folders work a bit differently:

- A folder with a `_meta.md` but no `index` goes at the end.
- A folder without a `_meta.md` counts as `index: 0`, so it goes near the top.
