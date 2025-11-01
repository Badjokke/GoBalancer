package main

import (
	"io"
	"log/slog"
	"os"
)

func CreateSlogStdoutTextHandler() *slog.TextHandler {
	return slog.NewTextHandler(os.Stdout, nil)
}

func CreateSlogFileBasedJSONHandler(filePath string) (*slog.JSONHandler, *os.File) {
	fileHandler, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR, os.ModePerm)
	if err != nil {
		panic("Unable to open logger file. Exiting.")
	}
	return slog.NewJSONHandler(io.Writer(fileHandler), nil), fileHandler
}
