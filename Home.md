# Welcome to the dasharez0ne-compendium wiki!

This is a thing

# How you can help

Find [untagged](TBD) macros that need to be captioned.

Click the "edit" link on one of them to edit it.

# Style Guide

```
---
original_text: "WOULD NOT MIND SEEING A TITY ALSO BUT THATS NOT WHAT THIS IS ABOUT MAINLY"
url: https://t.co/XlHr4zgPbZ
tags:
  - romantic
  - horny
  - rose
image: https://pbs.twimg.com/media/C3edGAoUEAABqjg?format=jpg&name=large
caption: |
  feeling
  ROMANTIC
  "The Hornieness Of the Soul"
---

![](https://pbs.twimg.com/media/C3edGAoUEAABqjg?format=jpg&name=large)
```

- This format is YAML front matter + Markdown
- The markdown just makes it easier to edit and see the image. All that really matters is the YAML
- `original_text`: should remain unchanged
- `url`: should remiain unchanged
- `tags`: A list of strings. See [the tag list](TBD) for all existing tags.
  - Feel free to make new ones
  - Tags should have conventional US spelling
  - Tags should be all lower case, but can container spaces for more complex ideas
  - Tags should be about the content (horny, romantic) as well as the presentation (rose, acrostic, cowboy)
- `image`: should remain unchanged
- `caption`: Multiline yaml string, which means it needs to be indented two spaces

  - Should closely approximate the original spelling
  - Should match the case of the original macro
  - Do your best to follow the order of text, left->right & top->down like a book
  - Don't add the watermark text unless it is unique

  # Advanced Mass Editing

  1. Clone the wiki git repo itself
  1. Use VScodium/VScode or a similar editor that has a markdown preview mode
  1. Use keyboard shortcuts and type away
  1. Git commit en-mass
