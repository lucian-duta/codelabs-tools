# claat-public backup

Copies of the assets every `claat export` page loads from
`https://storage.googleapis.com/claat-public/`. The upstream project is archived,
so these are kept in case Google takes that bucket down.

First backed up: 2026-12-10. Re-fetch with `./fetch.sh` (updates `SHA256SUMS`).

**If the CDN goes away:** host this folder anywhere (e.g. GitHub Pages) and either
replace `https://storage.googleapis.com/claat-public/` in the exported `index.html`
files, or export with `claat export -prefix https://your-host` — claat appends
`/claat-public/<file>`, so serve this folder at that path.
