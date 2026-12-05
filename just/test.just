all:
  go test ../...

cli:
  go test ../internal/cli

config:
  go test ../internal/config

handlers:
  go test ../internal/handlers

helpers:
  go test ../internal/helpers

logger:
  go test ../internal/logger

server:
  go test ../internal/server
