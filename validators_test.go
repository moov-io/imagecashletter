// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package imagecashletter

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidSize(t *testing.T) {
	require.True(t, validSizeInt(10))
	require.True(t, validSizeInt(1e7))

	require.False(t, validSizeInt(1e8+1))
	require.False(t, validSizeInt(1e9))
	require.False(t, validSizeInt(math.MaxInt))

	t.Run("converters", func(t *testing.T) {
		c := &converters{}

		// Do nothing if the request is too large
		require.Equal(t, "", c.alphaField("a", 1e9))
		require.Equal(t, "", c.numericField(7, 1e9))
		require.Equal(t, "", c.nbsmField("b", 1e9))
		require.Equal(t, "", c.stringField("c", 1e9))
	})

	t.Run("field width", func(t *testing.T) {
		require.True(t, validFieldLength(1, maxImageReferenceKeyLength))
		require.True(t, validFieldLength(maxImageReferenceKeyLength, maxImageReferenceKeyLength))
		require.False(t, validFieldLength(maxImageReferenceKeyLength+1, maxImageReferenceKeyLength))
		require.True(t, validFieldLength(maxDigitalSignatureLength, maxDigitalSignatureLength))
		require.False(t, validFieldLength(maxDigitalSignatureLength+1, maxDigitalSignatureLength))
		require.False(t, validFieldLength(0, maxImageReferenceKeyLength))
		require.True(t, validFieldLength(maxImageDataLength, maxImageDataLength))
		require.False(t, validFieldLength(maxImageDataLength+1, maxImageDataLength))
	})

	t.Run("formatLengthField", func(t *testing.T) {
		c := &converters{}
		require.Equal(t, "0001", c.formatLengthField("00001", 1, maxImageReferenceKeyLength, 4, false))
		require.Equal(t, "0001", c.formatLengthField("1", 1, maxImageReferenceKeyLength, 4, false))
		require.Equal(t, "0001", c.formatLengthField("+1", 1, maxImageReferenceKeyLength, 4, false))
		require.Equal(t, "0001", c.formatLengthField(" 1", 1, maxImageReferenceKeyLength, 4, false))
		require.Equal(t, "0001", c.formatLengthField("\t1", 1, maxImageReferenceKeyLength, 4, false))
		require.Equal(t, "0000", c.formatLengthField("10000000", 10000000, maxImageReferenceKeyLength, 4, false))
		require.Equal(t, "00010", c.formatLengthField("000010", 10, maxDigitalSignatureLength, 5, true))
		require.Equal(t, "0    ", c.formatLengthField("0    ", 0, maxDigitalSignatureLength, 5, true))
		require.Equal(t, "00000", c.formatLengthField("-1", -1, maxDigitalSignatureLength, 5, true))
	})

	t.Run("don't grow", func(t *testing.T) {
		cdAddendumB := &CheckDetailAddendumB{}
		cdAddendumB.LengthImageReferenceKey = fmt.Sprintf("%0.0f", 1e9)
		require.Equal(t, "0               0000                        ", cdAddendumB.String())

		// 1e7 is below maxBufferGrowth but above the 4-digit image reference key field.
		cdAddendumB.LengthImageReferenceKey = "10000000"
		require.Less(t, len(cdAddendumB.String()), 128)

		ivData := &ImageViewData{}
		ivData.LengthImageReferenceKey = fmt.Sprintf("%0.0f", 1e9)
		ivData.LengthDigitalSignature = fmt.Sprintf("%0.0f", 1e9)
		ivData.LengthImageData = fmt.Sprintf("%0.0f", 1e9)
		expected := "00000000000010101                                                                 0                0000000000000000"
		require.Equal(t, expected, ivData.String())

		ivData.LengthImageReferenceKey = "10000000"
		ivData.LengthDigitalSignature = "10000000"
		ivData.LengthImageData = "10000000"
		ivData.ImageData = []byte{0x01}
		require.Less(t, len(ivData.String()), 1024)

		rdAddendumC := &ReturnDetailAddendumC{}
		rdAddendumC.LengthImageReferenceKey = fmt.Sprintf("%0.0f", 1e9)
		expected = "0               0000                        "
		require.Equal(t, expected, rdAddendumC.String())

		ug := &UserGeneral{}
		ug.LengthUserData = fmt.Sprintf("%0.0f", 1e9)
		expected = "0                                   0000000"
		require.Equal(t, expected, ug.String())
	})

	t.Run("int", func(t *testing.T) {
		require.False(t, validSizeInt(int(1e9)))
	})

	t.Run("uint", func(t *testing.T) {
		a := uint(100)
		b := uint(201)

		require.False(t, validSizeUint(a-b))
		require.True(t, validSizeUint(b-a))
	})
}
