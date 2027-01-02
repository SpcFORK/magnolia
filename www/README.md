# Magnolia website

The Magnolia website is maintained by [SpcFORK](https://github.com/SpcFORK).
Magnolia is based on [Oak](https://github.com/thesephist/oak), created by
[Linus Lee](https://thesephist.com/). Magnolia's posts and the historical Oak
blog are separate: the Oak archive identifies Linus and links to the original
publication. Existing archived URLs remain available for continuity.

## Static GitHub Pages site

`.github/workflows/pages.yml` builds and checks the site on relevant pull
requests and deploys changes to `main`. It builds Magnolia, regenerates the
library reference and blog from the current source, then runs
`www/src/pages.oak` to prepare a static copy for the repository's Pages
subpath, including a generated JavaScript interpreter for the serverless
notebook. The registered `pages` Oak suite checks links, attribution and
notebook assets before upload. The workflow also supports manual dispatch.

Enable **Settings → Pages → Build and deployment → Source → GitHub Actions**
for the repository. Once the workflow succeeds, GitHub reports the deployed
URL in the `github-pages` environment. The notebook evaluates in the visitor's
browser, without a server-side execution endpoint. The remote syntax-highlighting
proxy still needs the dynamic server; its static page explains that limitation.

To build locally from the repository root with Go 1.26+:

```sh
go build -o magnolia .
./magnolia www/src/gen.oak
./magnolia www/src/pages.oak /tmp/magnolia-site /magnolia/
MAGNOLIA_PAGES_DIR=/tmp/magnolia-site MAGNOLIA_PAGES_BASE=/magnolia/ ./magnolia test/main.oak pages
```

The output directory must not already exist. Use the actual project URL path
as the second argument, including leading and trailing slashes. `gen.oak`
writes generated HTML under `www/static/`; `pages.oak` only writes the separate
output directory. The static build converts the dynamic server's extensionless
library and post links into file links.

## Content and attribution

- `content/` contains Markdown articles. Magnolia articles use frontmatter
  `origin: magnolia` and `author: SpcFORK`.
- `src/blog.oak` identifies the historical Oak articles from the original Oak
  repository; they are not listed as Magnolia updates. Their local copies are
  marked as archive material and link back to the original Oak posts. Articles
  without recognized origin are not silently attributed to either author.
- `tpl/` contains the generator's HTML templates. `static/` contains the home
  page, styles, assets, and a generated copy of the reference and posts.
- `src/gen.oak` generates the reference, the separate blog indexes and article
  pages. `src/pages-lib.oak` and `src/pages.oak` prepare the static deployment.

## Notebook

The static build compiles `www/src/notebook-app.oak` for the browser, using
Magnolia's self-hosted `Virtual` interpreter. One Magnolia program runs on the
page and in its worker; no handwritten JavaScript is required. Each run gets a new worker;
Stop and a 15-second timeout terminate it. Cells do not share state. The
browser bundle supports the included web-compatible libraries, not the full
native operating-system API, and runs synchronously. Code is not posted to an
evaluation server, but code can make browser network requests. Only run trusted
code: a worker is not a security sandbox.

The generated browser bundle is committed at `www/static/notebook/notebook.js`
so the checked-out site works without a build. After changing the notebook or
its dependencies, regenerate it with `magnolia build --web --entry
www/src/notebook-app.oak --output www/static/notebook/notebook.js` and commit
the updated bundle. The Pages build regenerates it as well.

`www/src/main.oak` also serves the source site and adds a remote highlighting
proxy; it no longer has a notebook execution endpoint. Static hosting is
sufficient for the notebook.
