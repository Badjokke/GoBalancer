package server_configuration

import "strconv"

type ServerConfiguration struct {
	Network string
	Host    string
	Port    uint32
}

func (serverConfig *ServerConfiguration) GetHostAndPort() string {
	return serverConfig.Network + ":" + string(strconv.FormatUint(uint64(serverConfig.Port), 10))
}

var ServerConfig = ServerConfiguration{"tcp", "127.0.0.1", 33322}
