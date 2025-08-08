package config

import "github.com/rs/zerolog"

func SetupLogger() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
}
