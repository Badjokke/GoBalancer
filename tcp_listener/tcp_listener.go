package main

import (
	"fmt"
	"github.com/GoBalancer/tcp_listener/server_configuration"
	"net"
)

func bindTcpServerSocket(configuration server_configuration.ServerConfiguration, connectionErrorHandler ConnectionErrorHandler) {
	listener, err := net.Listen(configuration.Network, configuration.GetHostAndPort())
	if err != nil {
		fmt.Errorf("Failed to bind network %s socket to host name and port: %s", configuration.Network, configuration.GetHostAndPort)
		return
	}

}

func main() {
	a := server_configuration.ServerConfig
	fmt.Println(a)
}
