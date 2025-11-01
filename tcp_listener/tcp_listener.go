package main

import (
	"fmt"
	"github.com/GoBalancer/tcp_listener/server_configuration"
	"log/slog"
	"net"
)

func bindTcpServerSocket(configuration server_configuration.ServerConfiguration, connectionErrorHandler ConnectionErrorHandler) {
	listener, err := net.Listen(configuration.Network, configuration.GetHostAndPort())
	fmt.Print(listener)
	if err != nil {
		fmt.Errorf("Failed to bind network %s socket to host name and port: %s", configuration.Network, configuration.GetHostAndPort)
		return
	}
}

func main() {
	const logFilePath string = "./log/json/log.json"
	jsonLogger, jsonFileHandler := CreateSlogFileBasedJSONHandler(logFilePath)
	defer jsonFileHandler.Close()
	slog.SetDefault(slog.New(jsonLogger))
	serverConfiguration := server_configuration.ServerConfig
	slog.Info("Binding tcp server to configuration", "serverConfiguration", serverConfiguration)
	//bindTcpServerSocket(serverConfiguration, nil)
}
