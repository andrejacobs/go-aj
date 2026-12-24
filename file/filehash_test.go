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

package file_test

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/andrejacobs/go-aj/file"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMD5(t *testing.T) {
	tempFile, err := makeHashFile()
	require.NoError(t, err)
	defer os.Remove(tempFile)

	hash, _, err := file.HashMD5(context.Background(), tempFile, nil)
	require.NoError(t, err)

	assert.Equal(t, expectedMD5, fmt.Sprintf("%x", hash))
}

func TestSHA1(t *testing.T) {
	tempFile, err := makeHashFile()
	require.NoError(t, err)
	defer os.Remove(tempFile)

	hash, _, err := file.HashSHA1(context.Background(), tempFile, nil)
	require.NoError(t, err)

	assert.Equal(t, expectedSHA1, fmt.Sprintf("%x", hash))
}

func TestSHA256(t *testing.T) {
	tempFile, err := makeHashFile()
	require.NoError(t, err)
	defer os.Remove(tempFile)

	hash, _, err := file.HashSHA256(context.Background(), tempFile, nil)
	require.NoError(t, err)

	assert.Equal(t, expectedSHA256, fmt.Sprintf("%x", hash))
}

func TestSHA512(t *testing.T) {
	tempFile, err := makeHashFile()
	require.NoError(t, err)
	defer os.Remove(tempFile)

	hash, _, err := file.HashSHA512(context.Background(), tempFile, nil)
	require.NoError(t, err)

	assert.Equal(t, expectedSHA512, fmt.Sprintf("%x", hash))
}

func TestCancel(t *testing.T) {

	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond*10)
	defer cancel()

	_, _, err := file.HashFromReader(ctx, rand.Reader, md5.New(), nil)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestOptionalWriter(t *testing.T) {
	expected := "The quick brown fox jumped over the lazy dog!"
	rd := strings.NewReader(expected)
	w := bytes.Buffer{}
	_, wcount, err := file.HashFromReader(context.Background(), rd, sha256.New(), &w)
	require.NoError(t, err)
	assert.Equal(t, uint64(len(expected)), wcount)

	result := make([]byte, len(expected))
	_, err = io.ReadFull(&w, result)
	require.NoError(t, err)
	assert.Equal(t, expected, string(result))
}

//-----------------------------------------------------------------------------

func makeHashFile() (string, error) {
	f, err := os.CreateTemp("", "unit-test-hashfile")
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := f.WriteString("The quick brown fox jumped over the lazy dog!"); err != nil {
		return "", err
	}

	return f.Name(), nil
}

const (
	expectedMD5    = "efc05c070367008abb4388b189ac2b1e"
	expectedSHA1   = "98f77361955d663bf42d2c828c929d507edc3613"
	expectedSHA256 = "2d2a94f4aebb2aaa87da022f344b14ed4d49843838cd2511b42065b6d661564f"
	expectedSHA512 = "cf12f85cfeada9999644c8f73e3b258a44d363506eea7f105e7c93304f80abdd51d3c5107b799a3bd149683f588ff3948be8e5bc697d40e6437785a69ab896dc"
)

// valueWriter is an io.Writer that is not a pointer.
type valueWriter struct{ n *int }

func (w valueWriter) Write(p []byte) (int, error) {
	*w.n += len(p)
	return len(p), nil
}

// HashFromReader used to panic (reflect.Value.IsNil) when w was a value type.
func TestHashFromReaderWithValueWriter(t *testing.T) {
	count := 0
	require.NotPanics(t, func() {
		_, n, err := file.HashFromReader(context.Background(), strings.NewReader("hello"), sha1.New(), valueWriter{n: &count}) //nolint:gosec // test only
		require.NoError(t, err)
		assert.Equal(t, uint64(5), n)
	})
	assert.Equal(t, 5, count)

	// A typed nil pointer is still treated as "no writer"
	var nilBuf *bytes.Buffer
	_, _, err := file.HashFromReader(context.Background(), strings.NewReader("hello"), sha1.New(), nilBuf) //nolint:gosec // test only
	require.NoError(t, err)
}
