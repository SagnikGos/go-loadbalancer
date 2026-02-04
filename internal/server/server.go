package server

import "sync/atomic"

type Server struct {
	ID string
	Address string
	Weight int
	
	alive atomic.Bool
	connCount atomic.Int64
}

func NewServer(id, address string, weight int) *Server {
	s := &Server{
		ID: id,
		Address: address,
		Weight: weight,
	}
	s.alive.Store(true)
	return s

}

func (s *Server) IsAlive() bool {
	return s.alive.Load()
}

func (s *Server) SetAlive(alive bool) {
	s.alive.Store(alive)
}

func (s *Server) ConnCount() int64 {
	return s.connCount.Load()
}

func (s *Server) IncrConn() int64 {
	return s.connCount.Add(1)
}

func (s *Server) DecrConn() int64 {
	return s.connCount.Add(-1)
}


