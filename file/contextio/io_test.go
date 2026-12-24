// Copyright (c) 2025 Andre Jacobs
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of
// this software and associated documentation files (the "Software"), to deal in
// the Software without restriction, including without limitation the rights to
// use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
// the Software, and to permit persons to whom the Software is furnished to do so,
// subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
// FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
// COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
// IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
// CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

package contextio_test

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/andrejacobs/go-aj/file/contextio"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriter(t *testing.T) {
	var buf bytes.Buffer
	w := contextio.NewWriter(context.Background(), &buf)
	n, err := w.Write([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatal("5 bytes written expected")
	}
	if buf.String() != "hello" {
		t.Fatal("Bad content")
	}

	buf.Reset()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w = contextio.NewWriter(ctx, &buf)
	n, err = w.Write([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatal("5 bytes written expected")
	}
	if buf.String() != "hello" {
		t.Fatal("Bad content")
	}

	cancel()

	n, err = w.Write([]byte(", world"))
	if err != context.Canceled {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("0 bytes written expected")
	}
	if buf.String() != "hello" {
		t.Fatal("Bad content")
	}
}

func TestReaderCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r := contextio.NewReader(ctx, strings.NewReader("hello"))

	buf := make([]byte, 2)
	n, err := r.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, 2, n)

	cancel()
	_, err = r.Read(buf)
	assert.ErrorIs(t, err, context.Canceled)

	// Wrapping again with the same context returns the same reader
	assert.Same(t, r, contextio.NewReader(ctx, r))
}

// writerOnly hides any io.ReaderFrom implementation of the wrapped writer.
type writerOnly struct{ w io.Writer }

func (w writerOnly) Write(p []byte) (int, error) { return w.w.Write(p) }

func TestCopy(t *testing.T) {
	for _, tc := range []struct {
		name string
		dst  func(*bytes.Buffer) io.Writer
	}{
		{"ReaderFrom", func(b *bytes.Buffer) io.Writer { return b }},
		{"Writer", func(b *bytes.Buffer) io.Writer { return writerOnly{b} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			w := contextio.NewWriter(context.Background(), tc.dst(&buf))
			n, err := io.Copy(w, strings.NewReader("hello world"))
			require.NoError(t, err)
			assert.Equal(t, int64(11), n)
			assert.Equal(t, "hello world", buf.String())

			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			buf.Reset()
			w = contextio.NewWriter(ctx, tc.dst(&buf))
			_, err = io.Copy(w, strings.NewReader("hello world"))
			assert.ErrorIs(t, err, context.Canceled)
			assert.Empty(t, buf.String())
		})
	}
}

type countingCloser struct{ closed int }

func (c *countingCloser) Close() error {
	c.closed++
	return nil
}

func TestCloser(t *testing.T) {
	c := &countingCloser{}
	require.NoError(t, contextio.NewCloser(context.Background(), c).Close())
	assert.Equal(t, 1, c.closed)

	// A cancelled context still closes the underlying Closer (it used to leak)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := contextio.NewCloser(ctx, c).Close()
	assert.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 2, c.closed)
}
