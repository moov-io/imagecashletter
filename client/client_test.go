// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package openapi_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/imagecashletter"
	openapi "github.com/moov-io/imagecashletter/client"

	"github.com/stretchr/testify/require"
)

func TestClient__EndorsingBankItemSequenceNumber(t *testing.T) {
	t.Run("CheckDetailAddendumC", func(t *testing.T) {
		bs, err := json.Marshal(openapi.CheckDetailAddendumC{EndorsingBankItemSequenceNumber: "123456"})
		require.NoError(t, err)
		require.Contains(t, string(bs), `"endorsingBankItemSequenceNumber":"123456"`)
		require.NotContains(t, string(bs), "endorsingBankSequenceNumber")

		var addenda imagecashletter.CheckDetailAddendumC
		require.NoError(t, json.Unmarshal(bs, &addenda))
		require.Equal(t, "123456", addenda.EndorsingBankItemSequenceNumber)
	})

	t.Run("ReturnDetailAddendumD", func(t *testing.T) {
		bs, err := json.Marshal(openapi.ReturnDetailAddendumD{EndorsingBankItemSequenceNumber: "123456"})
		require.NoError(t, err)
		require.Contains(t, string(bs), `"endorsingBankItemSequenceNumber":"123456"`)
		require.NotContains(t, string(bs), "endorsingBankSequenceNumber")

		var addenda imagecashletter.ReturnDetailAddendumD
		require.NoError(t, json.Unmarshal(bs, &addenda))
		require.Equal(t, "123456", addenda.EndorsingBankItemSequenceNumber)
	})
}

// TestClient__CreateICLFileRoundtrip reads the sample file through the client models
// and then reads the result as the server does.
func TestClient__CreateICLFileRoundtrip(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("..", "test", "testdata", "icl-valid.json"))
	require.NoError(t, err)

	var request openapi.CreateIclFile
	require.NoError(t, json.Unmarshal(bs, &request))

	body, err := json.Marshal(request)
	require.NoError(t, err)
	require.Contains(t, string(body), "endorsingBankItemSequenceNumber")
	require.False(t, strings.Contains(string(body), "endorsingBankSequenceNumber"))

	var file imagecashletter.File
	require.NoError(t, json.NewDecoder(bytes.NewReader(body)).Decode(&file))
	require.NoError(t, file.Create())

	var found int
	for _, cl := range file.CashLetters {
		for _, b := range cl.Bundles {
			for _, c := range b.Checks {
				for _, a := range c.CheckDetailAddendumC {
					require.NotEmpty(t, a.EndorsingBankItemSequenceNumber)
					found++
				}
			}
			for _, r := range b.Returns {
				for _, a := range r.ReturnDetailAddendumD {
					require.NotEmpty(t, a.EndorsingBankItemSequenceNumber)
					found++
				}
			}
		}
	}
	require.Positive(t, found)
}
