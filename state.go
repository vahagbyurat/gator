package main

import (
	"github.com/vahagbyurat/gator/internal/config"
	"github.com/vahagbyurat/gator/internal/database"
)

type state struct {
	db *database.Queries
	cfg *config.Config
}