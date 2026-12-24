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

package stats_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/andrejacobs/go-aj/stats"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintTimeTaken(t *testing.T) {
	var buf bytes.Buffer
	start := time.Now()
	stats.PrintTimeTaken(&buf, "test", start, start.Add(time.Minute))
	assert.Equal(t, "test took: 1m0s\n", buf.String())
}

// The elapsed time depends on how fast the test runs (it was flaky with
// -race under load), so only check that it is a sensible duration.
func TestMeasureElapsedTime(t *testing.T) {
	var buf bytes.Buffer
	stats.MeasureElapsedTime(&buf, "test", time.Now().Add(-1*time.Minute))

	out := buf.String()
	require.True(t, strings.HasPrefix(out, "test took: "), out)
	elapsed, err := time.ParseDuration(strings.TrimSpace(strings.TrimPrefix(out, "test took: ")))
	require.NoError(t, err)
	assert.GreaterOrEqual(t, elapsed, time.Minute)
	assert.Less(t, elapsed, 2*time.Minute)
}
