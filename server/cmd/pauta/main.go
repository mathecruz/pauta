// Command pauta serves the idea board on this machine: web page, API and MCP.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/mathecruz/pauta/server/internal/api"
	"github.com/mathecruz/pauta/server/internal/board"
	"github.com/mathecruz/pauta/server/internal/webdist"
)

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal("pauta: ", err)
	}
}

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	port := flag.Int("port", 8790, "porta em 127.0.0.1")
	data := flag.String("data", filepath.Join(home, ".pauta", "pauta.json"), "arquivo de dados")
	flag.Parse()

	// The port is taken before the file is read, so two servers on the default
	// port never share the data.
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		return err
	}
	store, err := board.Open(*data)
	if err != nil {
		return err
	}
	static, err := fs.Sub(webdist.FS, "dist")
	if err != nil {
		return err
	}
	log.Printf("Pauta em http://localhost:%d (MCP em /mcp), dados em %s", *port, *data)
	return http.Serve(ln, api.NewHandler(store, static, time.Now))
}
