package main

import (
	"log"

	"github.com/guimartiins/social/internal/env"
)

func main() {
	env.LoadEnvs()

	cfg := Config{
		addr: env.GetString("PORT", ":3000"),
	}
	app := &Application{
		config: cfg,
	}

	mux := app.mount()

	log.Fatal(app.serve(mux))
}
