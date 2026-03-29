package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLineParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Valid single header with extra whitespace
	headers = NewHeaders()
	data = []byte("  Host:   localhost:42069  \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 29, n)
	assert.False(t, done)

	// Test: Valid multiple headers
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nAccept: text/html\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)
	n2, done, err := headers.Parse(data[n:])
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "text/html", headers["accept"])
	assert.Equal(t, 19, n2)
	assert.False(t, done)
	n3, done, err := headers.Parse(data[n+n2:])
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, 2, len(headers))
	assert.Equal(t, 2, n3)
	assert.True(t, done)

	// Test: Valid empty header
	headers = NewHeaders()
	data = []byte("\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, 0, len(headers))
	assert.Equal(t, 2, n)
	assert.True(t, done)

	// Test: Valid lowercase header key
	headers = NewHeaders()
	data = []byte("X-API-Key: SEJIOAFE0F9032DSJI\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "SEJIOAFE0F9032DSJI", headers["x-api-key"])
	assert.Equal(t, 31, n)
	assert.False(t, done)

	// Test: Valid special char header key
	headers = NewHeaders()
	data = []byte("Ho$t: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["ho$t"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Valid header with multiple values
	headers = NewHeaders()
	headers["accept"] = "application/json"
	data = []byte("Accept: text/html\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "application/json, text/html", headers["accept"])
	assert.Equal(t, 19, n)
	assert.False(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Invalid characters in header key
	headers = NewHeaders()
	data = []byte("A©cepts: SEJIOAFE0F9032DSJI\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}
