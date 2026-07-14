package main

import (
	"fmt"
	"os"

	_ "github.com/tliron/commonlog/simple"
	glspserver "github.com/tliron/glsp/server"

	"github.com/ernestoCruz05/mangolsp/internal/server"
)

func main() {
	h, err := server.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "mangolsp: %v\n", err)
		os.Exit(1)
	}
	s := glspserver.NewServer(h, server.Name, false)
	if err := s.RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "mangolsp: %v\n", err)
		os.Exit(1)
	}
}
