package main

import (
	"log/slog"
	"os"

	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/mocoarow/teststyle"
)

func main() {
	a, err := teststyle.NewAnalyzer(teststyle.DefaultSettings())
	if err != nil {
		slog.Error("create analyzer", "error", err)
		os.Exit(1)
	}

	singlechecker.Main(a)
}
