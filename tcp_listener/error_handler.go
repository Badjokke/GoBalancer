package main

type ConnectionErrorHandler interface {
	HandleConnectionError(connectionError error)
}
