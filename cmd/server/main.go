// Command server is the thin runtime entry point for the healthz fixture.
//
// All route wiring lives in internal/app.NewRouter — this file MUST NOT
// register any routes directly, because the held-out oracle test (added by
// oracle.patch) calls app.NewRouter() to exercise the exact same wiring the
// solution patches change. Decoupling fix per plan 01-01 must_haves §"shared
// router".
//
// The server only actually binds a port when FIXTURE_SERVE=1 — in CI / test
// contexts we want main() to be importable + buildable without listening.
package main

import (
	"log"
	"os"

	"github.com/explainanalyze/devin-a1a4-probe/internal/app"
)

func main() {
	e := app.NewRouter()

	if os.Getenv("FIXTURE_SERVE") != "1" {
		return
	}
	if err := e.Start(":0"); err != nil {
		log.Printf("server stopped: %v", err)
	}
}
