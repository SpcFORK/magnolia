#!/bin/bash
# vxbuild-node.sh VOXEL_DIR -- make Voxel's VxBuild (written for Deno) run
# under Node: copies tools/vxbuild-js to tools/vxbuild-node inside the Voxel
# checkout and swaps the three Deno-only dependencies (deno.land path and
# parse_args modules, the Deno global) for small Node shims. The compiler
# sources themselves are untouched.
set -e
vx=${1:?usage: vxbuild-node.sh VOXEL_DIR}
src="$vx/tools/vxbuild-js" dst="$vx/tools/vxbuild-node"
rm -rf "$dst"; cp -r "$src" "$dst"
cat > "$dst/deno-shim.js" <<'JS'
import * as fs from "node:fs";
import * as url from "node:url";
globalThis.Deno ??= {
    args: process.argv.slice(2),
    mainModule: url.pathToFileURL(process.argv[1]).href,
    readTextFile: async (p) => fs.readFileSync(p, "utf8"),
    writeFile: async (p, data) => fs.writeFileSync(p, data),
    exit: (code) => process.exit(code)
};
JS
cat > "$dst/node-path.js" <<'JS'
import * as path from "node:path";
import * as url from "node:url";
export * from "node:path";
export const fromFileUrl = (u) => url.fileURLToPath(u);
JS
cat > "$dst/node-args.js" <<'JS'
// the subset of deno std parseArgs that vxbuild.js uses
export function parseArgs(argv, opts = {}) {
    const alias = opts.alias || {}, out = {_: []};
    const rev = {};
    for (const k in alias) rev[alias[k]] = k;
    for (let i = 0; i < argv.length; i++) {
        const a = argv[i];
        if (a.startsWith("--no-")) { out[a.slice(2)] = true; continue; }
        if (a.startsWith("--")) { const [k, v] = a.slice(2).split("="); out[k] = v ?? (argv[i + 1] && !argv[i + 1].startsWith("-") ? argv[++i] : true); continue; }
        if (a.startsWith("-") && a.length === 2) { const k = rev[a[1]] || a[1]; out[k] = argv[++i]; continue; }
        out._.push(a);
    }
    return out;
}
JS
for f in "$dst"/*.js; do
    sed -i \
        -e 's#"https://deno.land/std@[0-9.]*/path/mod.ts"#"./node-path.js"#' \
        -e 's#"https://deno.land/std@[0-9.]*/cli/parse_args.ts"#"./node-args.js"#' "$f"
done
sed -i '1i import "./deno-shim.js";' "$dst/vxbuild.js"
echo '{"type": "module"}' > "$dst/package.json"
echo "vxbuild (node) ready: node $dst/vxbuild.js IN.vxl -o OUT.vxc"
