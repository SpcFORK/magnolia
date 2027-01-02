// Command runtimeaudit inventories build-selected dependencies and package state.
// It is deliberately read-only and has a bounded go-list subprocess.
package main

import (
 "context"
 "encoding/json"
 "flag"
 "fmt"
 "go/ast"
 "go/parser"
 "go/token"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "sort"
 "strings"
 "time"
)

type dependency struct {Path string `json:"path"`; Module,Version string; DirectImporters []string `json:"direct_importers"`}
type global struct {File string `json:"file"`;Line int `json:"line"`;Name string `json:"name"`;Category string `json:"category"`}
type inventory struct {Schema int `json:"schema"`;Scope string `json:"scope"`;Dependencies []dependency `json:"dependencies"`;Globals []global `json:"package_variables"`; ParseErrors []string `json:"parse_errors,omitempty"`}
func main(){
 output:=flag.String("output","","JSON output path (stdout by default)");flag.Parse()
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,"go","list","-deps","-json",".");cmd.Stderr=os.Stderr
 stdout,e:=cmd.StdoutPipe();check(e);check(cmd.Start())
 type pkg struct{ImportPath string;Standard bool;Imports []string;Module *struct{Path,Version string}}
 packages:=[]pkg{};dec:=json.NewDecoder(stdout)
 for {var p pkg;e:=dec.Decode(&p);if e==io.EOF{break};check(e);packages=append(packages,p)}
 check(cmd.Wait())
 inv:=inventory{Schema:1,Scope:"Current-host production build dependency graph; syntactic package-var declarations across root and internal Go sources on all platforms; not a mutation/ownership proof."}
 for _,p:=range packages {if p.Standard||p.Module==nil||p.Module.Path=="github.com/spcfork/magnolia"{continue};d:=dependency{Path:p.ImportPath,Module:p.Module.Path,Version:p.Module.Version};for _,q:=range packages{for _,i:=range q.Imports{if i==p.ImportPath{d.DirectImporters=append(d.DirectImporters,q.ImportPath)}}};sort.Strings(d.DirectImporters);inv.Dependencies=append(inv.Dependencies,d)}
 fs:=token.NewFileSet();paths,_:=filepath.Glob("*.go")
 check(filepath.WalkDir("internal",func(path string,d os.DirEntry,e error)error{if os.IsNotExist(e){return nil};if e!=nil{return e};if !d.IsDir()&&strings.HasSuffix(path,".go"){paths=append(paths,path)};return nil}))
 sort.Strings(paths)
 for _,path:=range paths{if strings.HasSuffix(path,"_test.go"){continue};f,e:=parser.ParseFile(fs,path,nil,0);if e!=nil{inv.ParseErrors=append(inv.ParseErrors,e.Error());continue};for _,decl:=range f.Decls {g,ok:=decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue};for _,spec:=range g.Specs {v:=spec.(*ast.ValueSpec);for _,n:=range v.Names{category:="ownership-review";if path=="internal/runtime/lib.go"||path=="internal/runtime/command.go"&&strings.HasPrefix(n.Name,"cmd")||path=="main.go"&&n.Name=="assets"{category="embedded-or-registration"};inv.Globals=append(inv.Globals,global{path,fs.Position(n.Pos()).Line,n.Name,category})}}}}
 sort.Slice(inv.Dependencies,func(i,j int)bool{return inv.Dependencies[i].Path<inv.Dependencies[j].Path})
 data,e:=json.MarshalIndent(inv,"","  ");check(e);data=append(data,'\n');if *output==""{_,e=os.Stdout.Write(data)}else{e=os.WriteFile(*output,data,0644)};check(e)
}
func check(e error){if e!=nil{fmt.Fprintln(os.Stderr,"runtimeaudit:",e);os.Exit(1)}}
