package main

import (
	"log/slog"
	"os"
)

func CreateSlogStdoutTextHandler() *slog.TextHandler {
	return slog.NewTextHandler(os.Stdout, nil)
}
func CreateSlogFileBasedJSONHandler(filePath string) *slog.JSONHandler {
	fileHandler, err := os.OpenFile(filePath, os.O_APPEND, os.ModeAppend)
	return slog.NewJSONHandler(fileHandler.Write, nil)
}
