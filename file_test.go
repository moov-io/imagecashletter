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
	"time"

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

func TestFile_CashLetterIDUnique(t *testing.T) {
	day1 := time.Date(2026, time.December, 30, 0, 0, 0, 0, time.UTC)
	day1Later := day1.Add(15 * time.Hour)
	day2 := day1.AddDate(0, 0, 1)
	const bankX, bankY = "121042882", "231380104"

	type cashLetter struct {
		id           string
		institution  string
		businessDate time.Time
	}
	cases := []struct {
		name        string
		cashLetters []cashLetter
		wantErr     string
	}{
		{"distinct", []cashLetter{{"A1", bankX, day1}, {"A2", bankX, day1}, {"A3", bankX, day1}}, ""},
		{"adjacent duplicate", []cashLetter{{"A1", bankX, day1}, {"A1", bankX, day1}, {"A2", bankX, day1}}, "CashLetterID A1 is not unique"},
		{"separated duplicate", []cashLetter{{"A1", bankX, day1}, {"A2", bankX, day1}, {"A1", bankX, day1}}, "CashLetterID A1 is not unique"},
		{"same date at another time", []cashLetter{{"A1", bankX, day1}, {"A2", bankX, day1}, {"A1", bankX, day1Later}}, "CashLetterID A1 is not unique"},
		{"adjacent on another date", []cashLetter{{"A1", bankX, day1}, {"A1", bankX, day2}}, ""},
		{"separated on another date", []cashLetter{{"A1", bankX, day1}, {"A2", bankX, day1}, {"A1", bankX, day2}}, ""},
		{"adjacent from another institution", []cashLetter{{"A1", bankX, day1}, {"A1", bankY, day1}}, ""},
		{"separated from another institution", []cashLetter{{"A1", bankX, day1}, {"A2", bankX, day1}, {"A1", bankY, day1}}, ""},
		{"empty", []cashLetter{{"", bankX, day1}}, "CashLetterID  is not unique"},
		{"empty after another", []cashLetter{{"A1", bankX, day1}, {"", bankX, day1}}, "CashLetterID  is not unique"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			file := NewFile().SetHeader(mockFileHeader())
			for _, cl := range tc.cashLetters {
				clh := mockCashLetterHeader()
				clh.CashLetterID = cl.id
				clh.ECEInstitutionRoutingNumber = cl.institution
				clh.CashLetterBusinessDate = cl.businessDate
				file.AddCashLetter(NewCashLetter(clh))
			}

			err := file.Validate()
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.wantErr)
		})
	}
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
