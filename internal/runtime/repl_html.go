package runtime

// repl-html: browser REPL/notebook host. GET / serves a self-contained
// notebook page; POST /eval evaluates Oak source in a fresh engine context
// with stdout captured, returning {ok, output, error} JSON. Binds 0.0.0.0 so
// sandbox previews and container use work. The terminal REPL stays `repl`.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// evalOakCapture evaluates Oak source in a fresh context, capturing stdout.
func evalOakCapture(src string) (output string, evalErr error) {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w
	ctx := NewContextWithCwd()
	ctx.LoadBuiltins()
	ctx.currentFile = "(repl-html)"
	defer ctx.Wait()
	// prelude: surface the common std bindings so cells behave like script code
	prelude := "{" +
		"println: println\nstring: string\nkeys: keys\nlen: len\ntype: type\n" +
		"map: map\nfilter: filter\neach: each\nrange: range\nslice: slice\n" +
		"default: default\nappend: append\nclone: clone\nmerge: merge\n" +
		"reduce: reduce\ncontains?: contains?\n} := import('std')\n"
	_, preludeErr := ctx.Eval(strings.NewReader(prelude))
	if preludeErr != nil {
		return "", preludeErr
	}
	_, evalErr = ctx.Eval(strings.NewReader(src))
	w.Close()
	os.Stdout = oldStdout
	data, _ := io.ReadAll(r)
	return string(data), evalErr
}

func runReplHTML(addr string) int {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, replHTMLPage())
	})
	http.HandleFunc("/eval", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		out, evalErr := evalOakCapture(string(body))
		resp := map[string]any{"ok": evalErr == nil, "output": out}
		if evalErr != nil {
			resp["error"] = evalErr.Error()
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	fmt.Fprintf(os.Stderr, "repl-html listening on http://%s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Fprintf(os.Stderr, "repl-html: %v\n", err)
		return 1
	}
	return 0
}

func replHTMLPage() string {
	return `<!doctype html><html><head><meta charset="utf-8"><title>Magnolia Notebook</title><style>
body{background:#14161a;color:#d7dae0;font-family:ui-monospace,Menlo,Consolas,monospace;margin:0;padding:24px;max-width:860px;margin:0 auto}
h1{font-size:18px;color:#8fb4f0}h1 span{color:#5c6370;font-size:12px}
.cell{margin:14px 0;background:#1b1e24;border:1px solid #2a2e37;border-radius:8px}
textarea{width:100%;box-sizing:border-box;background:transparent;color:#d7dae0;border:0;outline:0;padding:10px 12px;font:inherit;resize:vertical;min-height:64px}
.bar{display:flex;gap:8px;padding:6px 10px;border-top:1px solid #2a2e37}
button{background:#2b6cb0;color:#fff;border:0;border-radius:5px;padding:5px 14px;cursor:pointer;font:inherit}
button.alt{background:#333a45}
.out{padding:8px 12px;white-space:pre-wrap;color:#9ecb8f;border-top:1px solid #2a2e37;min-height:8px}
.out.err{color:#e88080}
.hint{color:#5c6370;font-size:12px}
</style></head><body>
<h1>Magnolia Notebook <span>&mdash; browser REPL (lib abstracted, served by the engine)</span></h1>
<div id="cells"></div>
<button class="alt" onclick="addCell()">+ cell</button>
<p class="hint">Each cell evaluates in a fresh context. Stdout is captured; errors return with the engine message.</p>
<script>
const cells=document.getElementById('cells');
function addCell(src){const c=document.createElement('div');c.className='cell';
c.innerHTML='<textarea spellcheck="false"></textarea><div class="bar"><button>run</button><button class="alt">clear out</button></div><div class="out"></div>';
const ta=c.querySelector('textarea'),out=c.querySelector('.out');
if(src)ta.value=src;
const run=async()=>{const r=await fetch('/eval',{method:'POST',body:ta.value});const j=await r.json();
out.className='out'+(j.ok?'':' err');out.textContent=(j.output||'')+(j.error?('\n'+j.error):'');};
c.querySelectorAll('button')[0].onclick=run;
c.querySelectorAll('button')[1].onclick=()=>{out.textContent='';out.className='out';};
ta.onkeydown=e=>{if((e.metaKey||e.ctrlKey)&&e.key==='Enter')run();};
cells.appendChild(c);return c;}
addCell("println('hello from magnolia')\n2 + 3 * 4");
</script></body></html>`
}
