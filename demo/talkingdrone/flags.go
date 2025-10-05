package main

import (
	"flag"
	"fmt"
	"os"
	"path"
)

var (
	voiceDir *string
	lang     *string
	voice    *string
	useGPU   *bool
	speak    *bool

	wasmVisionURL *string
)

func showUsage() {
	fmt.Println("usage")
}

func handleFlags() error {
	voiceDir = flag.String("voice-dir", "/home/ron/voices/", "voices directory to use")
	lang = flag.String("lang", "en-US", "language")
	voice = flag.String("voice", "amy-low", "voice name")
	useGPU = flag.Bool("gpu", true, "use GPU")
	wasmVisionURL = flag.String("wasmvision-mcp", "http://localhost:9090/mcp", "url for wasmvision MCP server")
	speak = flag.Bool("speak", true, "speaking mode")

	flag.Parse()

	if len(*voiceDir) == 0 {
		homedir, _ := os.UserHomeDir()
		*voiceDir = path.Join(homedir, "voices")
	}

	return nil
}
