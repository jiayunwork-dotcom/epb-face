package cli

import (
	"log"

	"epb-face/internal/server"
)

func RunServe(args []string) error {
	addr := ":8080"
	if len(args) > 0 {
		addr = args[0]
	}
	log.Printf("epb-face listening on %s", server.FormatAddr(addr))
	return server.ListenAndServe(server.Config{Addr: addr})
}
