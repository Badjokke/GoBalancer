package constant

type server_config struct {
	protocol string
	host     string
	port     int32
}

var ServerConfig = server_config{"tcp4", "127.0.0.1", 33322}
