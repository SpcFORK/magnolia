package runtime

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// detailProfiler instruments tree-walker dispatch only. Each interval is
// inclusive wall time; it includes nested evaluations and profiler overhead.
// Aggregates are locked because goroutines and imported contexts share an engine.
type detailProfiler struct {
	mu     sync.Mutex
	sites  map[profileNodeKey]*detailProfileRow
	nextID int
}

type profileNodeKey struct {
	tok  *token
	kind string
}

type detailProfileRow struct {
	ID       int    `json:"id"`
	ParentID int    `json:"parent_id,omitempty"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Scope    string `json:"scope"`
	Category string `json:"category"`
	Kind     string `json:"kind"`
	Label    string `json:"label,omitempty"`
	Calls    uint64 `json:"calls"`
	TotalNs  int64  `json:"inclusive_ns"`
	MaxNs    int64  `json:"max_ns"`
}

func newDetailProfiler() *detailProfiler {
	return &detailProfiler{sites: make(map[profileNodeKey]*detailProfileRow)}
}

// Tokens are stable for a parsed/optimized tree. Kind distinguishes nodes
// created by optimization that deliberately retain another node's token.
func profileNodeIdentity(node astNode) (profileNodeKey, string) {
	switch n := node.(type) {
	case emptyNode:
		return profileNodeKey{n.tok, "empty"}, ""
	case nullNode:
		return profileNodeKey{n.tok, "null"}, ""
	case stringNode:
		return profileNodeKey{n.tok, "string"}, ""
	case intNode:
		return profileNodeKey{n.tok, "integer"}, ""
	case floatNode:
		return profileNodeKey{n.tok, "float"}, ""
	case boolNode:
		return profileNodeKey{n.tok, "boolean"}, ""
	case atomNode:
		return profileNodeKey{n.tok, "atom"}, n.payload
	case identifierNode:
		return profileNodeKey{n.tok, "identifier"}, n.payload
	case listNode:
		return profileNodeKey{n.tok, "list"}, ""
	case objectNode:
		return profileNodeKey{n.tok, "object"}, ""
	case assignmentNode:
		kind := "assignment"
		if n.isLocal {
			kind = "declaration"
		}
		label := "destructuring"
		if id, ok := n.left.(identifierNode); ok {
			label = id.payload
		}
		if prop, ok := n.left.(propertyAccessNode); ok {
			label = "property"
			if id, ok := prop.right.(identifierNode); ok {
				label = id.payload
			}
		}
		return profileNodeKey{n.tok, kind}, label
	case propertyAccessNode:
		label := "computed"
		if id, ok := n.right.(identifierNode); ok {
			label = id.payload
		}
		return profileNodeKey{n.tok, "property"}, label
	case unaryNode:
		return profileNodeKey{n.tok, "unary"}, token{kind: n.op}.String()
	case binaryNode:
		return profileNodeKey{n.tok, "binary"}, token{kind: n.op}.String()
	case fnCallNode:
		label := "dynamic"
		if id, ok := n.fn.(identifierNode); ok {
			label = id.payload
		}
		if prop, ok := n.fn.(propertyAccessNode); ok {
			label = "property"
			if id, ok := prop.right.(identifierNode); ok {
				label = id.payload
			}
		}
		return profileNodeKey{n.tok, "call"}, label
	case fnNode:
		return profileNodeKey{n.tok, "function"}, n.name
	case *fnNode:
		return profileNodeKey{n.tok, "function"}, n.name
	case classNode:
		return profileNodeKey{n.tok, "class"}, n.name
	case ifExprNode:
		return profileNodeKey{n.tok, "if"}, ""
	case blockNode:
		return profileNodeKey{n.tok, "block"}, ""
	default:
		return profileNodeKey{nil, fmt.Sprintf("%T", node)}, ""
	}
}

func profileScope(parent, name string, tok *token) string {
	if name == "" {
		name = "anonymous"
		if tok != nil {
			name = fmt.Sprintf("anonymous@%d:%d", tok.pos.line, tok.pos.col)
		}
	}
	if parent == "<module>" {
		return name
	}
	return parent + "/" + name
}

// indexNodes records lexical parentage. Only executed sites are emitted.
func (p *detailProfiler) indexNodes(nodes []astNode) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var walk func(astNode, string, int, bool)
	walk = func(node astNode, scope string, parent int, statement bool) {
		if node == nil {
			return
		}
		key, label := profileNodeIdentity(node)
		row := p.sites[key]
		if row == nil {
			p.nextID++
			row = &detailProfileRow{ID: p.nextID, ParentID: parent, Scope: scope, Kind: key.kind, Label: label, Category: "expression"}
			if key.tok != nil {
				row.File, row.Line, row.Column = key.tok.pos.fileName, key.tok.pos.line, key.tok.pos.col
			}
			if statement {
				row.Category = "statement"
			}
			p.sites[key] = row
		}
		id := row.ID
		child := func(n astNode) { walk(n, scope, id, false) }
		switch n := node.(type) {
		case listNode:
			for _, v := range n.elems {
				child(v)
			}
		case objectNode:
			for _, e := range n.entries {
				child(e.key)
				child(e.val)
			}
		case assignmentNode:
			child(n.left)
			child(n.right)
		case propertyAccessNode:
			child(n.left)
			child(n.right)
		case unaryNode:
			child(n.right)
		case binaryNode:
			child(n.left)
			child(n.right)
		case fnCallNode:
			child(n.fn)
			for _, a := range n.args {
				child(a)
			}
			child(n.restArg)
		case ifExprNode:
			child(n.cond)
			for _, b := range n.branches {
				child(b.target)
				child(b.body)
			}
		case blockNode:
			for _, e := range n.exprs {
				walk(e, scope, id, true)
			}
		case fnNode:
			walk(n.body, profileScope(scope, n.name, n.tok), id, false)
		case *fnNode:
			walk(n.body, profileScope(scope, n.name, n.tok), id, false)
		case classNode:
			name := n.name
			if name != "" {
				name = "class " + name
			}
			childScope := profileScope(scope, name, n.tok)
			for _, e := range n.staticExprs {
				walk(e, childScope, id, true)
			}
			for _, e := range n.parents {
				walk(e, childScope, id, false)
			}
			walk(n.body, childScope, id, false)
		}
	}
	for _, node := range nodes {
		walk(node, "<module>", 0, true)
	}
}

func (p *detailProfiler) record(node astNode, start time.Time) {
	elapsed := time.Since(start).Nanoseconds()
	key, label := profileNodeIdentity(node)
	p.mu.Lock()
	row := p.sites[key]
	if row == nil {
		// Dynamically evaluated/generated code may not have been indexed.
		p.nextID++
		row = &detailProfileRow{ID: p.nextID, Scope: "<unindexed>", Category: "expression", Kind: key.kind, Label: label}
		if key.tok != nil {
			row.File, row.Line, row.Column = key.tok.pos.fileName, key.tok.pos.line, key.tok.pos.col
		}
		p.sites[key] = row
	}
	row.Calls++
	row.TotalNs += elapsed
	if elapsed > row.MaxNs {
		row.MaxNs = elapsed
	}
	p.mu.Unlock()
}

func (p *detailProfiler) snapshot(file, scope string) []detailProfileRow {
	p.mu.Lock()
	defer p.mu.Unlock()
	rows := make([]detailProfileRow, 0, len(p.sites))
	for _, r := range p.sites {
		if r.Calls > 0 && strings.Contains(r.File, file) && strings.Contains(r.Scope, scope) {
			rows = append(rows, *r)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].TotalNs != rows[j].TotalNs {
			return rows[i].TotalNs > rows[j].TotalNs
		}
		if rows[i].File != rows[j].File {
			return rows[i].File < rows[j].File
		}
		if rows[i].Line != rows[j].Line {
			return rows[i].Line < rows[j].Line
		}
		if rows[i].Column != rows[j].Column {
			return rows[i].Column < rows[j].Column
		}
		return rows[i].ID < rows[j].ID
	})
	return rows
}
