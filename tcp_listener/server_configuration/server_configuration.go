package server_configuration

import "fmt"

type ServerConfiguration struct {
	Network string
	Host    string
	Port    uint32
}

func (serverConfig *ServerConfiguration) GetHostAndPort() string {
	return fmt.Sprintf("%s:%d", serverConfig.Host, serverConfig.Port)
}

var ServerConfig = ServerConfiguration{"tcp", "127.0.0.1", 33322}
