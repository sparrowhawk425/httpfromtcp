package response

import (
	"fmt"
	"io"

	"github.com/sparrowhawk425/httpfromtcp/internal/headers"
)

const crlf = "\r\n"

type StatusCode int

const (
	StatusOK          StatusCode = 200
	StatusBadRequest  StatusCode = 400
	StatusServerError StatusCode = 500
)

type writerState int

const (
	writerStateStatusLine = iota
	writerStateHeaders
	writerStateBody
)

type Writer struct {
	writer io.Writer

	state writerState
}

func NewResponseWriter(w io.Writer) Writer {
	return Writer{
		writer: w,
		state:  writerStateStatusLine,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != writerStateStatusLine {
		return fmt.Errorf("Status Line written out of order")
	}
	reason := ""
	switch statusCode {
	case StatusOK:
		reason = "OK"
	case StatusBadRequest:
		reason = "Bad Request"
	case StatusServerError:
		reason = "Internal Server Error"
	}
	_, err := fmt.Fprintf(w, "HTTP/1.1 %d %s\r\n", statusCode, reason)
	if err != nil {
		return err
	}
	w.state = writerStateHeaders
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", fmt.Sprint(contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	return h
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.state != writerStateHeaders {
		return fmt.Errorf("Headers written out of order")
	}
	for k, v := range headers {
		_, err := fmt.Fprintf(w, "%s: %s\r\n", k, v)
		if err != nil {
			return err
		}
	}
	w.Write([]byte("\r\n"))
	w.state = writerStateBody
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.state != writerStateBody {
		return 0, fmt.Errorf("Body written out of order")
	}
	return w.Write(p)
}

func (w *Writer) Write(data []byte) (int, error) {
	return w.writer.Write(data)
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.state != writerStateBody {
		return 0, fmt.Errorf("Body written out of order")
	}
	n := len(p)
	fmt.Fprintf(w, "%X\r\n", n)
	w.Write(p)
	w.Write([]byte(crlf))
	return n, nil
}

func (w *Writer) WriteChunkedBodyDone(hash []byte, length int) (int, error) {
	n, _ := w.Write([]byte("0\r\n"))
	t := headers.NewHeaders()
	t.Set("X-Content-SHA256", fmt.Sprintf("%x", hash))
	t.Set("X-Content-Length", fmt.Sprintf("%d", length))
	w.WriteTrailers(t)
	return n, nil
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	for k, v := range h {
		_, err := fmt.Fprintf(w, "%s: %s\r\n", k, v)
		if err != nil {
			return err
		}
	}
	w.Write([]byte(crlf))
	return nil
}
