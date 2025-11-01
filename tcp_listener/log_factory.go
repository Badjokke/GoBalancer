package main

import (
	"io"
	"log/slog"
	"os"
)

const noParentDir = -1

func CreateSlogStdoutTextHandler() *slog.TextHandler {
	return slog.NewTextHandler(os.Stdout, nil)
}

func CreateSlogFileBasedJSONHandler(filePath string) (*slog.JSONHandler, *os.File) {
	ensureLogFileParentDirExists(filePath)
	fileHandler, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0744)
	if err != nil {
		panic("Unable to open logger file.")
	}
	return slog.NewJSONHandler(io.Writer(fileHandler), nil), fileHandler
}

func ensureLogFileParentDirExists(filePath string) {
	fileSeparatorIndex := extractFileSeparatorIndex(filePath)
	if fileSeparatorIndex == noParentDir {
		return
	}
	ensureParentDirExists(filePath[:fileSeparatorIndex])
}

func ensureParentDirExists(parentDirPath string) {
	err := os.MkdirAll(parentDirPath, os.ModePerm)
	if err != nil {
		panic("Unable to create parent dir for logger.")
	}
}

func extractFileSeparatorIndex(filePath string) int {
	for i := len(filePath) - 1; i >= 0; i-- {
		if filePath[i] == os.PathSeparator {
			return i
		}
	}
	return noParentDir
}
