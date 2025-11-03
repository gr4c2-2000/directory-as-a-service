package main

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	log.Info().Str("file", "config.yaml").Msg("Loaded configuration")
	log.Warn().Msg("Low disk space")
}
