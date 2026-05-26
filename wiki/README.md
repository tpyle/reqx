# Wiki source

This directory contains the source files for the [reqx GitHub wiki](https://github.com/tpyle/reqx/wiki).

GitHub wikis are separate Git repositories at `<repo-url>.wiki.git`. Files at the root of that repo become wiki pages (one `.md` file = one page). The special files `_Sidebar.md` and `_Footer.md` are rendered as the navigation sidebar and page footer.

## Publishing

1. Enable the wiki on the GitHub repository (Settings → Features → Wikis).

2. Clone the wiki repo:

   ```sh
   git clone https://github.com/tpyle/reqx.wiki.git /tmp/reqx-wiki
   ```

3. Copy the files from this directory:

   ```sh
   cp wiki/*.md /tmp/reqx-wiki/
   ```

4. Push:

   ```sh
   cd /tmp/reqx-wiki
   git add .
   git commit -m "Update wiki"
   git push
   ```

Or, if you prefer to keep the wiki source inside this repo and push it automatically:

```sh
# One-liner from the repo root (after enabling the wiki on GitHub)
git clone https://github.com/tpyle/reqx.wiki.git /tmp/reqx-wiki \
  && cp wiki/*.md /tmp/reqx-wiki/ \
  && git -C /tmp/reqx-wiki add . \
  && git -C /tmp/reqx-wiki commit -m "Update wiki from reqx/wiki/" \
  && git -C /tmp/reqx-wiki push
```
