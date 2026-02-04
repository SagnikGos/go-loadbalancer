package balancer

import (
	"github.com/SagnikGos/go-loadbalancer/internal/server"
)

type LoadBalancer struct {
	strategy Strategy	
}

func NewLoadBalancer(strategy Strategy) *LoadBalancer {
	return &LoadBalancer{
		strategy: strategy,
	}
}

func (lb *LoadBalancer) PickServer() (*server.Server, error) {
	return lb.strategy.Next()
}

func (lb *LoadBalancer) OnRequestStart(ServerID string) {
	lb.strategy.OnRequestStart(ServerID)
}

func (lb *LoadBalancer) OnRequestEnd(ServerID string) {
	lb.strategy.OnRequestEnd(ServerID)
}

