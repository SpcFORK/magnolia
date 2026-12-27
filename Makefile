RUN = go run -race .
LDFLAGS = -ldflags="-s -w"
INCLUDES = runners:test/runners,std.test:test/std.test,build:test/build,bitwise.test:test/bitwise.test.oak,hints.test:test/hints.test.oak,bmp.test:test/bmp.test.oak,ico.test:test/ico.test.oak,ppm.test:test/ppm.test.oak,tga.test:test/tga.test.oak,qoi.test:test/qoi.test.oak,build.test:test/build.test.oak,class.test:test/class.test.oak,delete.test:test/delete.test.oak,cli.test:test/cli.test.oak,compression.test:test/compression.test.oak,compression-ans.test:test/compression-ans.test.oak,rmqr.test:test/rmqr.test.oak,crypto.test:test/crypto.test.oak,dataprot.test:test/dataprot.test.oak,datetime.test:test/datetime.test.oak,debug.test:test/debug.test.oak,fmt.test:test/fmt.test.oak,go.test:test/go.test.oak,gpu.test:test/gpu.test.oak,gui.test:test/gui.test.oak,http.test:test/http.test.oak,import-ext.test:test/import-ext.test.oak,json.test:test/json.test.oak,mg.test:test/mg.test.oak,msgpack.test:test/msgpack.test.oak,macro.test:test/macro.test.oak,comprehensions.test:test/comprehensions.test.oak,foreign.test:test/foreign.test.oak,mir.test:test/mir.test.oak,comptime.test:test/comptime.test.oak,errors.test:test/errors.test.oak,math.test:test/math.test.oak,md.test:test/md.test.oak,pack.test:test/pack.test.oak,path.test:test/path.test.oak,random.test:test/random.test.oak,shell.test:test/shell.test.oak,sort.test:test/sort.test.oak,std.test:test/std.test.oak,str.test:test/str.test.oak,syntax.test:test/syntax.test.oak,syscall.test:test/syscall.test.oak,thread.test:test/thread.test.oak,transpile.test:test/transpile.test.oak,vfs-bundle.test:test/vfs-bundle.test,video.test:test/video.test.oak,virtual.test:test/virtual.test,collections.test:test/collections.test,VirtualToken.test:test/VirtualToken.test,websocket.test:test/websocket.test,windows.test:test/windows.test.oak,Linux.test:test/Linux.test.oak,writes.test:test/writes.test.oak,audio.test:test/audio.test.oak,ast-targets.test:test/ast-targets.test.oak,voxel.test:test/voxel.test.oak,applet.test:test/applet.test.oak,ast-js:lib/ast-js.oak,ast-ts:lib/ast-ts.oak,ast-lua:lib/ast-lua.oak,ast-java:lib/ast-java.oak,ai.test:test/ai.test.oak,gui-native-win.test:test/gui-native-win.test.oak,gui-raster.test:test/gui-raster.test.oak,gui-shader.test:test/gui-shader.test.oak,gui-lighting.test:test/gui-lighting.test.oak,gui-fonts.test:test/gui-fonts.test.oak,worker.test:test/worker.test.oak,async-event-bus.test:test/async-event-bus.test.oak,go-native.test:test/go-native.test.oak,data-formats.test:test/data-formats.test.oak,mermaid.test:test/mermaid.test.oak,syntaxfmt.test:test/syntaxfmt.test.oak,codegen-common.test:test/codegen-common.test.oak,ast-ir.test:test/ast-ir.test.oak,ui-surface.test:test/ui-surface.test.oak

all: ci

# run the interpreter
run:
	${RUN}

# run the autoformatter (from system Oak)
fmt:
	magnolia fmt --changes --fix
f: fmt

# run Go tests
tests:
	go test -race . ./internal/userpath ./internal/nativecall
t: tests

# run Oak tests
test-oak:
	${RUN} test/main.oak
tk: test-oak

# run oak build tests
test-bundle:
	${RUN} build --entry test/main.oak --output /tmp/oak-test.oak --include ${INCLUDES}
	${RUN} /tmp/oak-test.oak

# run oak pack tests
test-pack:
	${RUN} pack --entry test/main.oak --output /tmp/oak-pack --include ${INCLUDES}
	/tmp/oak-pack

# run oak build --web tests
test-js:
	${RUN} build --entry test/main.oak --output /tmp/oak-test.js --web --include ${INCLUDES}
	node /tmp/oak-test.js

# Native engine's declared binary integer profile; no WABT required.
# This does not imply the engine can execute the generated Oak Wasm VM yet.
.PHONY: test-wasm-engine
test-wasm-engine:
	go test -v ./internal/wasm
	go test -run '^TestWasmCLI$$' .

# Default Wasm tests exercise the native engine, not the generated Oak VM.
.PHONY: test-wasm test-wasm-wabt
test-wasm: test-wasm-engine

# Optional external assembly/validation only (not an execution/oracle test).
# wasm-interp consumes binary Wasm, not the WAT previously passed here.
test-wasm-wabt:
	${RUN} build --entry test/main.oak --output /tmp/oak-test.wat --wasm --include ${INCLUDES}
	wat2wasm /tmp/oak-test.wat -o /tmp/oak-test.wasm
	wasm-validate /tmp/oak-test.wasm

# build for a specific GOOS target
build-%:
	@mkdir -p build
	GOOS=$* go build ${LDFLAGS} -o build/magnolia-$*$(if $(filter windows,$*),.exe,) .

# build for all OS targets
build: build-linux build-darwin build-windows build-openbsd

# build Oak sources for the website
site:
	magnolia build --entry www/src/app.js.oak --output www/static/js/bundle.js --web
	magnolia build --entry www/src/highlight.js.oak --output www/static/js/highlight.js --web

# build Oak source for the website on file change, using entr
site-w:
	ls www/src/app.js.oak | entr -cr make site

# generate static site pages
site-gen:
	magnolia www/src/gen.oak

# Install for the current user; customize with INSTALL_FLAGS (see installer -h).
install:
	go run ./cmd/install $(INSTALL_FLAGS)

# ci in travis
ci: tests test-oak test-bundle test-pack

.PHONY: selfopt selfaudit

selfopt:
	${RUN} cmd/selfopt.oak

selfaudit:
	go run ./tools/runtimeaudit -output -
