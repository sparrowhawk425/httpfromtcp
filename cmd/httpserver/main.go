package main

import (
	"crypto/sha256"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/sparrowhawk425/httpfromtcp/internal/request"
	"github.com/sparrowhawk425/httpfromtcp/internal/response"
	"github.com/sparrowhawk425/httpfromtcp/internal/server"
)

const port = 42069

func DefaultRequestHandler(w *response.Writer, req *request.Request) {
	statusCode := response.StatusOK
	body := ""
	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		statusCode = response.StatusBadRequest
		body = `<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`
	case "/myproblem":
		statusCode = response.StatusServerError
		body = `<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`
	default:
		body = `<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`
	}
	err := w.WriteStatusLine(statusCode)
	if err != nil {
		log.Printf("Error writing status line to response: %v", err)
	}
	b := []byte(body)
	headers := response.GetDefaultHeaders(len(b))
	headers.Overwrite("Content-Type", "text/html")
	err = w.WriteHeaders(headers)
	if err != nil {
		log.Printf("Error writing headers to response: %v", err)
	}
	w.WriteBody(b)
}

const httpbin = "/httpbin"
const httpbinUrl = "https://httpbin.org"
const bufSize = 1024

func ProxyHandler(w *response.Writer, req *request.Request) {
	target := req.RequestLine.RequestTarget
	if path, ok := strings.CutPrefix(target, httpbin); ok {
		resp, err := http.Get(httpbinUrl + path)
		if err != nil {
			log.Printf("Error getting response from httpbin: %v", err)
			return
		}
		defer resp.Body.Close()

		w.WriteStatusLine(response.StatusOK)
		headers := response.GetDefaultHeaders(0)
		headers.Delete("Content-Length")
		headers.Overwrite("Content-Type", "text/html")
		headers.Set("Transfer-Encoding", "chunked")
		headers.Set("Trailer", "X-Content-SHA256, X-Content-Length")
		w.WriteHeaders(headers)
		// Write the body
		buf := make([]byte, bufSize)
		payload := []byte{}
		for {
			n, err := resp.Body.Read(buf)
			if err != nil {
				if errors.Is(err, io.EOF) {
					hash := sha256.Sum256(payload)
					w.WriteChunkedBodyDone(hash[:], len(payload))
					return
				}
				log.Printf("Error reading httpbin response: %v", err)
				return
			}
			n, err = w.WriteChunkedBody(buf[:n])
			payload = append(payload, buf[:n]...)

		}
	} else {
		DefaultRequestHandler(w, req)
	}
}

func VideoHandler(w *response.Writer, req *request.Request) {
	if req.RequestLine.RequestTarget == "/video" {
		data, err := os.ReadFile("assets/vim.mp4")
		if err != nil {
			log.Printf("Error reading video: %v", err)
			return
		}
		w.WriteStatusLine(response.StatusOK)
		h := response.GetDefaultHeaders(len(data))
		h.Overwrite("Content-Type", "video/mp4")
		w.WriteHeaders(h)
		w.WriteBody(data)
	} else {
		DefaultRequestHandler(w, req)
	}
}

func main() {
	server, err := server.Serve(port, VideoHandler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
