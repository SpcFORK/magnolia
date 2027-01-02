package main

import (
	"embed"

	magnolia "github.com/spcfork/magnolia/internal/runtime"
)

//go:embed lib cmd/*.oak installer/main.oak LICENSE OAK-LICENSE internal/readline/LICENSE internal/readline/LICENSE-Go internal/readline/unix/LICENSE internal/websocket/LICENSE internal/websocket/LICENSE-Go
var assets embed.FS

func main() { magnolia.Main(assets) }
