// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package imagecashletter

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// mockFile creates an imagecashletter file
func mockFile(t *testing.T) *File {
	t.Helper()

	f := NewFile()
	f.SetHeader(mockFileHeader())
	clh := mockCashLetterHeader()
	mockCashLetter := NewCashLetter(clh)
	mockCashLetter.CashLetterControl = mockCashLetterControl()
	f.AddCashLetter(mockCashLetter)

	require.NoError(t, f.Create())

	return f
}

func TestFileCreate(t *testing.T) {
	file := mockFile(t)
	require.NoError(t, file.Validate())
}

// TestFileCreate_TotalRecordCount checks that FileControl.TotalRecordCount matches the
// number of records the Writer writes, including Credit (61) and Routing Number Summary (85)
// records.
func TestFileCreate_TotalRecordCount(t *testing.T) {
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cd.AddImageViewDetail(mockImageViewDetail())
	cd.AddImageViewData(mockImageViewData())
	cd.AddImageViewAnalysis(mockImageViewAnalysis())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddCredit(mockCredit())
	cl.AddBundle(bundle)
	cl.AddRoutingNumberSummary(mockRoutingNumberSummary())
	require.NoError(t, cl.Create())

	file := NewFile().SetHeader(mockFileHeader())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf, WriteVariableLineLengthOption()).Write(file))

	// Count the records written by their 4-byte length prefixes:
	// 01, 10, 61, 20, 25, 26, 27, 28, 50, 52, 54, 70, 85, 90, 99
	written := 0
	for bs := buf.Bytes(); len(bs) >= 4; written++ {
		bs = bs[4+binary.BigEndian.Uint32(bs[:4]):]
	}
	require.Equal(t, 15, written)
	require.Equal(t, written, file.Control.TotalRecordCount)
}

func TestFileCreate_TotalItemCountCreditItems(t *testing.T) {
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddCreditItem(mockCreditItem())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())

	file := NewFile().SetHeader(mockFileHeader())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())

	// CreditTotalIndicator 1 means the Credit Item is included in the item totals
	require.Equal(t, 1, file.Control.CreditTotalIndicator)
	require.Equal(t, 2, cl.CashLetterControl.CashLetterItemsCount)
	require.Equal(t, 2, file.Control.TotalItemCount)
}

func TestFile_FileFromJSON(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("test", "testdata", "icl-valid.json"))
	require.NoError(t, err)

	file, err := FileFromJSON(bs)
	require.NoError(t, err)
	require.NoError(t, file.Validate())

	// error conditions

	f, err := FileFromJSON(nil)
	require.Nil(t, f)
	require.Error(t, err)

	f, err = FileFromJSON([]byte(`{invalid-json`))
	require.Nil(t, f)
	require.Error(t, err)
}

// TestFileFromJSON_BundleControlUserField verifies that building the BundleControl keeps its UserField
// and still computes the counts.
func TestFileFromJSON_BundleControlUserField(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("test", "testdata", "icl-valid.json"))
	require.NoError(t, err)
	file, err := FileFromJSON(bs)
	require.NoError(t, err)

	bc := file.CashLetters[0].Bundles[0].BundleControl
	want := *bc
	want.UserField = "BATCH 42"

	bc.UserField = "BATCH 42"
	bc.BundleItemsCount = 99
	bs, err = json.Marshal(file)
	require.NoError(t, err)

	file, err = FileFromJSON(bs)
	require.NoError(t, err)
	require.Equal(t, want, *file.CashLetters[0].Bundles[0].BundleControl)
}

func TestFileFromJSONWithOpts(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("test", "testdata", "icl-valid.json"))
	require.NoError(t, err)

	// Strict should work on valid
	file, err := FileFromJSONWithOpts(bs, nil)
	require.NoError(t, err)
	require.NoError(t, file.Validate())

	// With SkipAll should also succeed (and set opts on result)
	opts := &ValidateOpts{SkipAll: true}
	file, err = FileFromJSONWithOpts(bs, opts)
	require.NoError(t, err)
	require.NoError(t, file.Validate()) // still no error
	require.True(t, file.validateOpts != nil && file.validateOpts.SkipAll)
}

func TestFileCreateSkipAllLenient(t *testing.T) {
	// Under SkipAll, Create should succeed for degenerate/empty structures
	// that would fail strict validation (useful for partial archived data handling)
	f := NewFile()
	f.SetHeader(mockFileHeader())
	f.SetValidation(&ValidateOpts{SkipAll: true})

	// No CashLetters, no Bundles etc. -- would fail without SkipAll
	err := f.Create()
	require.NoError(t, err)

	// Also Validate is lenient
	require.NoError(t, f.Validate())
}

// TestFileCreate_CreditItemAmounts validates that the totals include Credit Item amounts when
// CreditTotalIndicator says that they do.
func TestFileCreate_CreditItemAmounts(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t)) // one check of 100000
	ci := mockCreditItem()
	ci.ItemAmount = 250000
	cl.AddCreditItem(ci)
	require.NoError(t, cl.Create())
	require.Equal(t, 1, cl.GetControl().CreditTotalIndicator)
	require.Equal(t, 350000, cl.GetControl().CashLetterTotalAmount)

	file := NewFile().SetHeader(mockFileHeader())
	file.AddCashLetter(cl)
	require.NoError(t, file.Create())
	require.Equal(t, 1, file.Control.CreditTotalIndicator)
	require.Equal(t, 350000, file.Control.FileTotalAmount)
}

// TestFileCreate_CreditItemsNotInTotals validates that the file totals leave out Credit Items when
// the cash letter's own control says they are not included. FileFromJSON keeps that control.
func TestFileCreate_CreditItemsNotInTotals(t *testing.T) {
	fd, err := os.Open(filepath.Join("test", "testdata", "BNK20181010121042882-A.icl"))
	require.NoError(t, err)
	defer fd.Close()
	in, err := NewReader(fd, ReadVariableLineLengthOption()).Read()
	require.NoError(t, err)
	require.Len(t, in.CashLetters[0].CreditItems, 1)
	require.Equal(t, 0, in.CashLetters[0].CashLetterControl.CreditTotalIndicator)

	bs, err := json.Marshal(in)
	require.NoError(t, err)
	out, err := FileFromJSON(bs)
	require.NoError(t, err)

	checks, cashLetterAmount := 0, 0
	for _, cl := range out.CashLetters {
		for _, b := range cl.Bundles {
			checks += len(b.Checks)
		}
		cashLetterAmount += cl.CashLetterControl.CashLetterTotalAmount
	}
	require.Equal(t, 400000, out.Control.FileTotalAmount)
	require.Equal(t, cashLetterAmount, out.Control.FileTotalAmount)
	require.Equal(t, checks, out.Control.TotalItemCount)
	require.Equal(t, 0, out.Control.CreditTotalIndicator)
}

// TestFileCreate_NilCreditItem validates that a nil Credit Item returns an error and does not panic
func TestFileCreate_NilCreditItem(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))
	require.NoError(t, cl.Create())
	cl.AddCreditItem(nil)
	require.ErrorContains(t, cl.Create(), "nil CreditItem at index 0")

	cl.GetControl().CreditTotalIndicator = 1
	file := NewFile().SetHeader(mockFileHeader())
	file.AddCashLetter(cl)
	require.ErrorContains(t, file.Create(), "nil CreditItem at index 0")

	bs, err := json.Marshal(file)
	require.NoError(t, err)
	_, err = FileFromJSON(bs)
	require.ErrorContains(t, err, "nil CreditItem at index 0")
}
