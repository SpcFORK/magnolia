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
subpath. The registered `pages` Oak suite checks links, attribution and the
static-only notices before upload. The workflow also supports manual dispatch.

Enable **Settings → Pages → Build and deployment → Source → GitHub Actions**
for the repository. Once the workflow succeeds, GitHub reports the deployed
URL in the `github-pages` environment. Pages is static: it cannot run the
server-backed notebook or remote syntax-highlighting proxy. Visitors to those
pages see an explanation instead of a nonfunctional form.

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

## Dynamic server

`www/src/main.oak` serves the site and adds a remote highlighting proxy and a
server-backed notebook. From a source checkout, build the runtime at the repo
root, then start the server from `www/`:

```sh
go build -o magnolia .
cd www
../magnolia src/main.oak
```

The server listens on port 9898. **The notebook executes submitted code and is
not a sandbox.** Run it only in a trusted environment; do not expose it to
untrusted users. The dynamic server is not part of the GitHub Pages deployment.
