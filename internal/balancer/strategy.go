package balancer

import (
	"github.com/SagnikGos/go-loadbalancer/internal/server"
)

type Strategy interface {
	Next()(*server.Server, error)

	OnRequestStart(ServerID string)
	OnRequestEnd(ServerID string)
	
}

