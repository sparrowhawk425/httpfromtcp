package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/sparrowhawk425/httpfromtcp/internal/request"
	"github.com/sparrowhawk425/httpfromtcp/internal/response"
)

type Handler func(w *response.Writer, req *request.Request)

type Server struct {
	listener net.Listener
	handler  Handler
	isClosed atomic.Bool
}

func Serve(port int, handler Handler) (*Server, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	server := &Server{
		listener: l,
		handler:  handler,
	}
	go server.listen()
	return server, nil
}

func (s *Server) Close() error {
	defer s.listener.Close()

	s.isClosed.Store(true)
	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.isClosed.Load() {
				return
			}
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	res := response.NewResponseWriter(conn)
	req, err := request.RequestFromReader(conn)
	if err != nil {
		res.WriteStatusLine(response.StatusBadRequest)
		msg := []byte(err.Error())
		res.WriteHeaders(response.GetDefaultHeaders(len(msg)))
		res.WriteBody(msg)
		return
	}
	s.handler(&res, req)
}
