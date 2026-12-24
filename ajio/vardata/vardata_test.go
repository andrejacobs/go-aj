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

package vardata_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"io"
	"runtime"
	"reflect"
	"testing"

	"github.com/andrejacobs/go-aj/ajio/vardata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInit(t *testing.T) {
	u8 := vardata.NewVariableDataUint8()
	assert.Equal(t, 1, u8.PrefixSize())
	assert.Equal(t, math.MaxUint8, int(u8.MaxSize()))
	assert.Equal(t, binary.LittleEndian, u8.ByteOrder())

	u16 := vardata.NewVariableDataUint16()
	assert.Equal(t, 2, u16.PrefixSize())
	assert.Equal(t, math.MaxUint16, int(u16.MaxSize()))
	assert.Equal(t, binary.LittleEndian, u16.ByteOrder())

	u32 := vardata.NewVariableDataUint32()
	assert.Equal(t, 4, u32.PrefixSize())
	assert.Equal(t, binary.LittleEndian, u32.ByteOrder())

	u64 := vardata.NewVariableDataUint64()
	assert.Equal(t, 8, u64.PrefixSize())
	assert.Equal(t, uint64(math.MaxUint64), u64.MaxSize())
	assert.Equal(t, binary.LittleEndian, u64.ByteOrder())

	u16BigEndian := vardata.NewVariableDataUint16().BigEndian()
	assert.Equal(t, 2, u16BigEndian.PrefixSize())
	assert.Equal(t, math.MaxUint16, int(u16BigEndian.MaxSize()))
	assert.Equal(t, binary.BigEndian, u16BigEndian.ByteOrder())

	assert.Equal(t, binary.LittleEndian, vardata.NewVariableDataUint8().LittleEndian().ByteOrder())
	assert.Equal(t, binary.BigEndian, vardata.NewVariableDataUint8().BigEndian().ByteOrder())
	assert.Equal(t, binary.NativeEndian, vardata.NewVariableDataUint8().NativeEndian().ByteOrder())

	vd := vardata.NewVariableData()
	assert.Equal(t, binary.LittleEndian, vd.ByteOrder())
}

func TestWriteAndReadUint8(t *testing.T) {
	expectedData := []byte("The quick brown fox")
	buffer := bytes.Buffer{}

	v := vardata.NewVariableDataUint8()
	wcount, err := v.Write(&buffer, expectedData)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), wcount)

	data, rcount, err := v.Read(&buffer, nil)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), rcount)
	assert.Equal(t, expectedData, data)
}

func TestWriteAndReadUint16(t *testing.T) {
	expectedData := []byte("The quick brown fox")
	buffer := bytes.Buffer{}

	v := vardata.NewVariableDataUint16()
	wcount, err := v.Write(&buffer, expectedData)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), wcount)

	data, rcount, err := v.Read(&buffer, nil)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), rcount)
	assert.Equal(t, expectedData, data)
}

func TestWriteAndReadUint32(t *testing.T) {
	expectedData := []byte("The quick brown fox")
	buffer := bytes.Buffer{}

	v := vardata.NewVariableDataUint32()
	wcount, err := v.Write(&buffer, expectedData)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), wcount)

	data, rcount, err := v.Read(&buffer, nil)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), rcount)
	assert.Equal(t, expectedData, data)
}

func TestWriteAndReadUint64(t *testing.T) {
	expectedData := []byte("The quick brown fox")
	buffer := bytes.Buffer{}

	v := vardata.NewVariableDataUint64()
	wcount, err := v.Write(&buffer, expectedData)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), wcount)

	data, rcount, err := v.Read(&buffer, nil)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), rcount)
	assert.Equal(t, expectedData, data)
}

func TestReadUsingExistingBuffer(t *testing.T) {
	expectedData := []byte("The quick brown fox")
	buffer := bytes.Buffer{}

	v := vardata.NewVariableDataUint8()
	wcount, err := v.Write(&buffer, expectedData)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), wcount)

	// Large enough buffer, so no alloc
	intoBuffer := make([]byte, len(expectedData)+4)
	data, rcount, err := v.Read(&buffer, intoBuffer)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), rcount)
	assert.Equal(t, expectedData, data)
	assert.True(t, samePointer(intoBuffer, data))

	// Smaller buffer, so need an alloc
	buffer.Reset()
	_, err = v.Write(&buffer, expectedData)
	require.NoError(t, err)

	smallBuffer := make([]byte, len(expectedData)-2)
	data, rcount, err = v.Read(&buffer, smallBuffer)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+v.PrefixSize(), rcount)
	assert.Equal(t, expectedData, data)
	assert.False(t, samePointer(smallBuffer, data))

}

func TestWriteTooBig(t *testing.T) {
	tooBig := make([]byte, math.MaxUint8+1)
	buffer := bytes.Buffer{}

	v := vardata.NewVariableDataUint8()
	wcount, err := v.Write(&buffer, tooBig)
	require.Error(t, err)
	assert.Equal(t, 0, wcount)
}

func TestWriteAndReadString(t *testing.T) {
	expected := "The quick brown fox jumped over the lazy dog!"
	buffer := bytes.Buffer{}

	v8 := vardata.NewVariableDataUint8()
	wcount, err := v8.WriteString(&buffer, expected)
	require.NoError(t, err)
	assert.Equal(t, len(expected)+v8.PrefixSize(), wcount)

	s, rcount, err := v8.ReadString(&buffer)
	require.NoError(t, err)
	assert.Equal(t, expected, s)
	assert.Equal(t, len(expected)+v8.PrefixSize(), rcount)

	v16 := vardata.NewVariableDataUint16()
	wcount, err = v16.WriteString(&buffer, expected)
	require.NoError(t, err)
	assert.Equal(t, len(expected)+v16.PrefixSize(), wcount)

	s, rcount, err = v16.ReadString(&buffer)
	require.NoError(t, err)
	assert.Equal(t, expected, s)
	assert.Equal(t, len(expected)+v16.PrefixSize(), rcount)

	v32 := vardata.NewVariableDataUint32()
	wcount, err = v32.WriteString(&buffer, expected)
	require.NoError(t, err)
	assert.Equal(t, len(expected)+v32.PrefixSize(), wcount)

	s, rcount, err = v32.ReadString(&buffer)
	require.NoError(t, err)
	assert.Equal(t, expected, s)
	assert.Equal(t, len(expected)+v32.PrefixSize(), rcount)

	v64 := vardata.NewVariableDataUint64()
	wcount, err = v64.WriteString(&buffer, expected)
	require.NoError(t, err)
	assert.Equal(t, len(expected)+v64.PrefixSize(), wcount)

	s, rcount, err = v64.ReadString(&buffer)
	require.NoError(t, err)
	assert.Equal(t, expected, s)
	assert.Equal(t, len(expected)+v64.PrefixSize(), rcount)
}

//-----------------------------------------------------------------------------
//varint

func TestWriteAndReadVarInt(t *testing.T) {
	expectedData := []byte("The quick brown fox")
	buffer := bytes.Buffer{}

	v := vardata.NewVariableData()
	wcount, err := v.Write(&buffer, expectedData)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+1, wcount)

	data, rcount, err := v.Read(&buffer, nil)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+1, rcount)
	assert.Equal(t, expectedData, data)

	// 2 bytes
	buffer.Reset()
	expectedData = make([]byte, 200)
	wcount, err = v.Write(&buffer, expectedData)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+2, wcount)

	data, rcount, err = v.Read(&buffer, nil)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+2, rcount)
	assert.Equal(t, expectedData, data)
}

func TestReadVarIntUsingExistingBuffer(t *testing.T) {
	expectedData := []byte("The quick brown fox")
	buffer := bytes.Buffer{}

	v := vardata.NewVariableData()
	wcount, err := v.Write(&buffer, expectedData)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+1, wcount)

	// Large enough buffer, so no alloc
	intoBuffer := make([]byte, len(expectedData)+binary.MaxVarintLen64)
	data, rcount, err := v.Read(&buffer, intoBuffer)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+1, rcount)
	assert.Equal(t, expectedData, data)
	assert.True(t, samePointer(intoBuffer, data))

	// Smaller buffer, so need an alloc
	buffer.Reset()
	_, err = v.Write(&buffer, expectedData)
	require.NoError(t, err)

	smallBuffer := make([]byte, len(expectedData)-2)
	data, rcount, err = v.Read(&buffer, smallBuffer)
	require.NoError(t, err)
	assert.Equal(t, len(expectedData)+1, rcount)
	assert.Equal(t, expectedData, data)
	assert.False(t, samePointer(smallBuffer, data))
}

func TestWriteAndReadStringVarInt(t *testing.T) {
	expected := "The quick brown fox jumped over the lazy dog!"
	buffer := bytes.Buffer{}

	v := vardata.NewVariableData()
	wcount, err := v.WriteString(&buffer, expected)
	require.NoError(t, err)
	assert.Equal(t, len(expected)+1, wcount)

	s, rcount, err := v.ReadString(&buffer)
	require.NoError(t, err)
	assert.Equal(t, expected, s)
	assert.Equal(t, len(expected)+1, rcount)

	// 2 bytes
	buffer.Reset()
	expected = string(make([]byte, 200))
	wcount, err = v.WriteString(&buffer, expected)
	require.NoError(t, err)
	assert.Equal(t, len(expected)+2, wcount)

	s, rcount, err = v.ReadString(&buffer)
	require.NoError(t, err)
	assert.Equal(t, expected, s)
	assert.Equal(t, len(expected)+2, rcount)
}

// -----------------------------------------------------------------------------
// https://stackoverflow.com/questions/58636694/how-to-know-if-2-go-maps-reference-the-same-data
func samePointer(x, y interface{}) bool {
	return reflect.ValueOf(x).Pointer() == reflect.ValueOf(y).Pointer()
}

// A corrupt size prefix of MaxUint64 used to panic (negative int conversion).
func TestReadHugeSizeDoesNotPanic(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, binary.Write(&buf, binary.LittleEndian, uint64(math.MaxUint64)))
	buf.WriteString("abc")

	require.NotPanics(t, func() {
		_, _, err := vardata.NewVariableDataUint64().Read(bytes.NewReader(buf.Bytes()), nil)
		assert.ErrorIs(t, err, vardata.ErrDataTooLarge)
	})

	var vbuf [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(vbuf[:], math.MaxUint64)
	require.NotPanics(t, func() {
		_, _, err := vardata.NewVariableData().Read(bytes.NewReader(vbuf[:n]), nil)
		assert.ErrorIs(t, err, vardata.ErrDataTooLarge)
	})
}

// A size prefix that claims far more data than is available must not cause
// an allocation of that size.
func TestReadTruncatedLargeSizeAllocatesLittle(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, binary.Write(&buf, binary.LittleEndian, uint32(1<<30))) // claims 1 GiB
	buf.WriteString("only a few bytes")

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	_, _, err := vardata.NewVariableDataUint32().Read(bytes.NewReader(buf.Bytes()), nil)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)

	runtime.ReadMemStats(&after)
	assert.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(64<<20), "should not allocate anything close to 1 GiB")
}

func TestReadLargeData(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789abcdef"), (3<<20)/16) // 3 MiB, read in chunks

	for _, v := range []interface {
		Write(w io.Writer, data []byte) (int, error)
	}{vardata.NewVariableDataUint32(), vardata.NewVariableData()} {
		var buf bytes.Buffer
		wn, err := v.Write(&buf, data)
		require.NoError(t, err)

		var got []byte
		var rn int
		switch vd := v.(type) {
		case vardata.VariableDataFixedLen[uint32]:
			got, rn, err = vd.Read(&buf, nil)
		case vardata.VariableData:
			got, rn, err = vd.Read(&buf, nil)
		}
		require.NoError(t, err)
		assert.Equal(t, wn, rn)
		assert.Equal(t, data, got)
	}
}

func TestReadWithLimit(t *testing.T) {
	var buf bytes.Buffer
	_, err := vardata.NewVariableDataUint16().Write(&buf, []byte("0123456789"))
	require.NoError(t, err)
	_, _, err = vardata.NewVariableDataUint16().WithLimit(9).Read(bytes.NewReader(buf.Bytes()), nil)
	assert.ErrorIs(t, err, vardata.ErrDataTooLarge)
	data, _, err := vardata.NewVariableDataUint16().WithLimit(10).Read(bytes.NewReader(buf.Bytes()), nil)
	require.NoError(t, err)
	assert.Equal(t, "0123456789", string(data))

	buf.Reset()
	_, err = vardata.NewVariableData().WriteString(&buf, "0123456789")
	require.NoError(t, err)
	v := vardata.NewVariableData().WithLimit(9)
	assert.Equal(t, uint64(9), v.Limit())
	_, _, err = v.ReadString(bytes.NewReader(buf.Bytes()))
	assert.ErrorIs(t, err, vardata.ErrDataTooLarge)
}

// The number of bytes read was reported as 1 when nothing could be read.
func TestReadVarIntCountOnEmptyInput(t *testing.T) {
	_, n, err := vardata.NewVariableData().Read(bytes.NewReader(nil), nil)
	assert.ErrorIs(t, err, io.EOF)
	assert.Equal(t, 0, n)
}
