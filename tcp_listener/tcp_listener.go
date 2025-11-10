package main

import (
	"fmt"
	"github.com/GoBalancer/tcp_listener/server_configuration"
	"github.com/GoBalancer/tcp_listener/worker_pool"
	"log/slog"
	"net"
)

func bindTcpServerSocket(configuration server_configuration.ServerConfiguration) net.Listener {
	listener, err := net.Listen(configuration.Network, configuration.GetHostAndPort())
	fmt.Print(listener)
	if err != nil {
		panic(fmt.Sprintf("Failed to bind network %s socket to host name and port: %s", configuration.Network, configuration.GetHostAndPort()))
	}
	return listener
}

func acceptTcpConnections(listener net.Listener, workerPool *worker_pool.WorkerPool, connectionErrorHandler ConnectionErrorHandler) {
	for {
		connection, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error, aaaa")
			//connectionErrorHandler.HandleConnectionError(err)
		}
		var buffer []byte = make([]byte, 1024)
		var helloWorld = []byte{'h', 'e', 'l', 'l', 'o'}

		workerPool.Submit(func() {
			connection.Read(buffer)
			connection.Write(helloWorld)
			connection.Write(buffer)
			connection.Close()

		})
	}
}

func main() {
	logger := CreateSlogStdoutTextHandler()
	slog.SetDefault(slog.New(logger))
	serverConfiguration := server_configuration.ServerConfig
	slog.Info("Binding tcp server to configuration", "serverConfiguration", serverConfiguration)
	listener := bindTcpServerSocket(serverConfiguration)
	workerPool := worker_pool.NewWorkerPool(100, 2)
	workerPool.Start()
	acceptTcpConnections(listener, workerPool, nil)
	slog.Info("Leaving")
}
