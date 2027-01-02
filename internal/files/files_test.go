// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package files

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gdamore/encoding"
	"github.com/moov-io/base"
	"github.com/moov-io/imagecashletter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateOptsFromRequest_invalidBoolDoesNotSkip(t *testing.T) {
	req := httptest.NewRequest("POST", "/files/create?skipAll=xyzzy", nil)
	require.Nil(t, ValidateOptsFromRequest(req))

	req = httptest.NewRequest("POST", "/files/create?skipCountValidation=xyzzy", nil)
	require.Nil(t, ValidateOptsFromRequest(req))

	req = httptest.NewRequest("POST", "/files/create?skipAll=true", nil)
	opts := ValidateOptsFromRequest(req)
	require.NotNil(t, opts)
	require.True(t, opts.SkipAll)

	req = httptest.NewRequest("POST", "/files/create?skipInvalidContactPhoneNumbers=xyzzy", nil)
	require.Nil(t, ValidateOptsFromRequest(req))

	req = httptest.NewRequest("POST", "/files/create?skipInvalidContactPhoneNumbers=true", nil)
	opts = ValidateOptsFromRequest(req)
	require.NotNil(t, opts)
	require.True(t, opts.SkipInvalidContactPhoneNumbers)
}

func TestFileId(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/foo", nil)

	fileID := getFileId(w, req)

	assert.Empty(t, fileID)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body)
}

func TestCashLetterId(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/foo", nil)

	cashLetterID := getCashLetterId(w, req)

	assert.Empty(t, cashLetterID)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body)
}

func TestFiles_getFiles(t *testing.T) {
	repo := &testICLFileRepository{
		file: &imagecashletter.File{
			ID: base.ID(),
		},
	}
	env := newTestEnvironment(t, withRepo(repo))

	resp, files := env.listFiles(t)
	require.Equal(t, http.StatusOK, resp.Code, resp.Body)
	require.Len(t, files, 1)

	repo.err = errors.New("bad error")
	resp, _ = env.listFiles(t)
	require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
}

func TestFiles_determineBufferSize(t *testing.T) {
	env := t.Name()

	size := determineBufferSize(env, 10001)
	require.Equal(t, 10001, size)

	t.Setenv(env, "452181")

	size = determineBufferSize(env, 10001)
	require.Equal(t, 452181, size)
}

func TestFiles_createFile(t *testing.T) {
	repo := &testICLFileRepository{}
	env := newTestEnvironment(t, withRepo(repo))

	resp, file := env.createFile(t, "", openTestFile(t, "valid-ebcdic.x937"))
	require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
	require.Equal(t, "Wave Money", file.Header.ImmediateDestinationName)

	// error case
	repo.err = errors.New("bad error")
	resp, _ = env.createFile(t, "", openTestFile(t, "valid-ebcdic.x937"))
	require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
}

func TestFiles_create_missingBundleControl(t *testing.T) {
	env := newTestEnvironment(t)

	wantBundleControl := imagecashletter.NewBundleControl()
	wantBundleControl.BundleItemsCount = 4
	wantBundleControl.BundleTotalAmount = 400000
	wantBundleControl.MICRValidTotalAmount = 400000
	wantBundleControl.BundleImagesCount = 4
	wantBundleControl.CreditTotalIndicator = 0

	resp, file := env.createFile(t, "application/json", openTestFile(t, "missing-bundle-control.json"))
	require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
	require.Len(t, file.CashLetters, 1)
	require.Equal(t, "118507", file.CashLetters[0].CashLetterHeader.CashLetterID)
	require.Len(t, file.CashLetters[0].Bundles, 1)
	require.Len(t, file.CashLetters[0].Bundles[0].Checks, 4)
	require.Equal(t, *wantBundleControl, *file.CashLetters[0].Bundles[0].BundleControl)

	// GET the file
	resp, rawFile := env.getFileContents(t, file.ID)
	require.Equal(t, http.StatusOK, resp.Code, resp.Body)

	// POST the fetched file
	resp, newFile := env.createFile(t, "application/octet-stream", bytes.NewReader(rawFile))
	require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
	require.Len(t, newFile.CashLetters, 1)
	require.Equal(t, "118507", newFile.CashLetters[0].CashLetterHeader.CashLetterID)
	require.Len(t, newFile.CashLetters[0].Bundles, 1)
	require.Len(t, newFile.CashLetters[0].Bundles[0].Checks, 4)
	require.Equal(t, *wantBundleControl, *newFile.CashLetters[0].Bundles[0].BundleControl)
}

func TestFiles_createFileJSON(t *testing.T) {
	env := newTestEnvironment(t)

	resp, file := env.createFile(t, "application/json", openTestFile(t, "icl-valid.json"))
	require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
	require.Equal(t, "US", file.Header.CountryCode)

	// error case
	resp, _ = env.createFile(t, "application/json", strings.NewReader("{invalid-json"))

	require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
}

func TestFiles_createFile_withValidateOpts(t *testing.T) {
	t.Run("json: mismatch rejected by default", func(t *testing.T) {
		env := newTestEnvironment(t)
		resp, _ := env.createFileWithQuery(t, "application/json", mismatchedAddendumJSON(t), "skipAll=false")
		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})

	t.Run("json: SkipAll allows the file", func(t *testing.T) {
		env := newTestEnvironment(t, withValidateOpts(&imagecashletter.ValidateOpts{SkipAll: true}))
		resp, file := env.createFile(t, "application/json", mismatchedAddendumJSON(t))
		require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
		require.NotEmpty(t, file.ID)
	})

	t.Run("json: SkipCountValidation allows the file", func(t *testing.T) {
		env := newTestEnvironment(t, withValidateOpts(&imagecashletter.ValidateOpts{SkipCountValidation: true}))
		resp, _ := env.createFile(t, "application/json", mismatchedAddendumJSON(t))
		require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
	})

	t.Run("json: SkipAll via per-request query param allows the file", func(t *testing.T) {
		env := newTestEnvironment(t) // no controller opts
		resp, file := env.createFileWithQuery(t, "application/json", mismatchedAddendumJSON(t), "skipAll=true")
		require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
		require.NotEmpty(t, file.ID)
	})

	t.Run("json: invalid skipAll does not bypass validation", func(t *testing.T) {
		env := newTestEnvironment(t)
		resp, _ := env.createFileWithQuery(t, "application/json", mismatchedAddendumJSON(t), "skipAll=xyzzy")
		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})

	t.Run("json: invalid skipCountValidation does not bypass validation", func(t *testing.T) {
		env := newTestEnvironment(t)
		resp, _ := env.createFileWithQuery(t, "application/json", mismatchedAddendumJSON(t), "skipCountValidation=xyzzy")
		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})

	t.Run("json: SkipCountValidation via per-request query param allows the file", func(t *testing.T) {
		env := newTestEnvironment(t)
		resp, _ := env.createFileWithQuery(t, "application/json", mismatchedAddendumJSON(t), "skipCountValidation=true")
		require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
	})

	t.Run("json: controller SkipCount + per-request SkipAll merge", func(t *testing.T) {
		env := newTestEnvironment(t, withValidateOpts(&imagecashletter.ValidateOpts{SkipCountValidation: true}))
		resp, _ := env.createFileWithQuery(t, "application/json", mismatchedAddendumJSON(t), "skipAll=true")
		require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
	})

	t.Run("upload: mismatch rejected by default", func(t *testing.T) {
		env := newTestEnvironment(t)
		resp, _ := env.createFileWithQuery(t, "", bytes.NewReader(addendumCountMismatchX937(t)), "skipAll=false")
		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})

	t.Run("upload: SkipAll allows the file", func(t *testing.T) {
		env := newTestEnvironment(t, withValidateOpts(&imagecashletter.ValidateOpts{SkipAll: true}))
		resp, file := env.createFile(t, "", bytes.NewReader(addendumCountMismatchX937(t)))
		require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
		require.NotEmpty(t, file.ID)
	})

	t.Run("upload: SkipAll via per-request query param allows the file", func(t *testing.T) {
		env := newTestEnvironment(t)
		resp, file := env.createFileWithQuery(t, "", bytes.NewReader(addendumCountMismatchX937(t)), "skipAll=true")
		require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
		require.NotEmpty(t, file.ID)
	})
}

func TestFiles_getFile(t *testing.T) {
	fileID := base.ID()
	repo := &testICLFileRepository{
		file: &imagecashletter.File{
			ID: fileID,
		},
	}
	env := newTestEnvironment(t, withRepo(repo))

	t.Run("file not found", func(t *testing.T) {
		resp, _ := env.getFile(t, "foo")
		require.Equal(t, http.StatusNotFound, resp.Code, resp.Body)
	})

	t.Run("successful request", func(t *testing.T) {
		resp, file := env.getFile(t, fileID)
		require.Equal(t, http.StatusOK, resp.Code, resp.Body)
		require.Equal(t, fileID, file.ID)
	})

	t.Run("repo error", func(t *testing.T) {
		defer func() {
			repo.err = nil
		}()
		repo.err = errors.New("bad error")
		resp, _ := env.getFile(t, fileID)
		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})
}

func TestFiles_updateFileHeader(t *testing.T) {
	env := newTestEnvironment(t)

	f := parseTestFile(t, "BNK20180905121042882-A.icl")
	f.ID = base.ID()
	f.Header.UserField = "before"
	require.NoError(t, env.repo.SaveFile(f))

	t.Run("file not found", func(t *testing.T) {
		resp, _ := env.updateFileHeader(t, "foo", f.Header)

		require.Equal(t, http.StatusNotFound, resp.Code, resp.Body)
	})

	t.Run("successful request", func(t *testing.T) {
		newHeader := f.Header
		newHeader.UserField = "after"

		resp, file := env.updateFileHeader(t, f.ID, newHeader)
		require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
		assert.Equal(t, "after", file.Header.UserField)

		// check the repo as well
		updated, err := env.repo.GetFile(f.ID)
		require.NoError(t, err)
		assert.Equal(t, "after", updated.Header.UserField)
	})
}

func TestFiles_deleteFile(t *testing.T) {
	env := newTestEnvironment(t)

	f1 := base.ID()
	f2 := base.ID()
	require.NoError(t, env.repo.SaveFile(&imagecashletter.File{ID: f1}))
	require.NoError(t, env.repo.SaveFile(&imagecashletter.File{ID: f2}))

	t.Run("file not found", func(t *testing.T) {
		resp := env.deleteFile(t, "foo")

		require.Equal(t, http.StatusNotFound, resp.Code, resp.Body)
	})

	t.Run("successful request", func(t *testing.T) {
		resp := env.deleteFile(t, f1)

		require.Equal(t, http.StatusOK, resp.Code, resp.Body)
		assert.JSONEq(t, `{"error": null}`, resp.Body.String())

		listResp, files := env.listFiles(t)
		require.Equal(t, http.StatusOK, listResp.Code, listResp.Body)
		require.Len(t, files, 1)
		require.Equal(t, f2, files[0].ID)
	})

	t.Run("repo error", func(t *testing.T) {
		repo := &testICLFileRepository{
			err: errors.New("bad error"),
		}
		mockEnv := newTestEnvironment(t, withRepo(repo))
		resp := mockEnv.deleteFile(t, f1)

		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})

}

func TestFiles_getFileContents(t *testing.T) {
	env := newTestEnvironment(t)
	f := parseTestFile(t, "BNK20180905121042882-A.icl")
	f.ID = base.ID()
	f.Header.UserField = "user"
	require.NoError(t, env.repo.SaveFile(f))

	t.Run("file not found", func(t *testing.T) {
		resp, _ := env.getFileContents(t, "foo")

		require.Equal(t, http.StatusNotFound, resp.Code, resp.Body)
	})

	t.Run("successful request", func(t *testing.T) {
		resp, file := env.getFileContents(t, f.ID)

		require.Equal(t, http.StatusOK, resp.Code, resp.Body)
		require.Equal(t, "text/plain", resp.Header().Get("Content-Type"), "unexpected content type")
		wantUserField, _ := encoding.EBCDIC.NewEncoder().String("user")
		require.Contains(t, string(file), wantUserField)
	})

	t.Run("repo error", func(t *testing.T) {
		repo := &testICLFileRepository{
			err: errors.New("bad error"),
		}
		mockEnv := newTestEnvironment(t, withRepo(repo))
		resp, _ := mockEnv.getFileContents(t, "foo")

		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})
}

func TestFiles_validateFile(t *testing.T) {
	env := newTestEnvironment(t)
	f := parseTestFile(t, "BNK20180905121042882-A.icl")
	f.ID = base.ID()
	require.NoError(t, env.repo.SaveFile(f))

	t.Run("file not found", func(t *testing.T) {
		resp := env.validateFile(t, "foo")

		require.Equal(t, http.StatusNotFound, resp.Code, resp.Body)
	})

	t.Run("valid file", func(t *testing.T) {
		resp := env.validateFile(t, f.ID)

		require.Equal(t, http.StatusOK, resp.Code, resp.Body)
		assert.JSONEq(t, `{"error": null}`, resp.Body.String())
	})

	t.Run("invalid file", func(t *testing.T) {
		invalidFile := *f
		invalidFile.ID = base.ID()
		invalidFile.Header = imagecashletter.NewFileHeader()
		require.NoError(t, env.repo.SaveFile(&invalidFile))
		resp := env.validateFile(t, invalidFile.ID)

		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
		require.Contains(t, resp.Body.String(), "TestFileIndicator  is a mandatory field")
	})

	t.Run("repo error", func(t *testing.T) {
		repo := &testICLFileRepository{
			err: errors.New("bad error"),
		}
		mockEnv := newTestEnvironment(t, withRepo(repo))
		resp := mockEnv.validateFile(t, "foo")

		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})
}

func TestFiles_addCashLetterToFile(t *testing.T) {
	env := newTestEnvironment(t)

	f := parseTestFile(t, "BNK20180905121042882-A.icl")
	cashLetter := f.CashLetters[0]
	f.CashLetters = nil
	f.ID = base.ID()
	require.NoError(t, env.repo.SaveFile(f))

	t.Run("file not found", func(t *testing.T) {
		resp, _ := env.addCashLetter(t, "foo", cashLetter)

		require.Equal(t, http.StatusNotFound, resp.Code, resp.Body)
	})

	t.Run("successful request", func(t *testing.T) {
		resp, file := env.addCashLetter(t, f.ID, cashLetter)

		require.Equal(t, http.StatusOK, resp.Code, resp.Body)
		assert.Len(t, file.CashLetters, 1, "expected one cashLetter")
	})

	t.Run("repo error", func(t *testing.T) {
		repo := &testICLFileRepository{
			err: errors.New("bad error"),
		}
		mockEnv := newTestEnvironment(t, withRepo(repo))
		resp, _ := mockEnv.addCashLetter(t, "foo", cashLetter)

		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})
}

func TestFiles_removeCashLetterFromFile(t *testing.T) {
	env := newTestEnvironment(t)

	f := parseTestFile(t, "BNK20180905121042882-A.icl")
	f.ID = base.ID()
	cashLetterId := base.ID()
	f.CashLetters[0].ID = cashLetterId
	require.NoError(t, env.repo.SaveFile(f))

	t.Run("file not found", func(t *testing.T) {
		resp := env.removeCashLetter(t, "foo", cashLetterId)

		require.Equal(t, http.StatusNotFound, resp.Code, resp.Body)
	})

	t.Run("successful request", func(t *testing.T) {
		resp := env.removeCashLetter(t, f.ID, cashLetterId)

		require.Equal(t, http.StatusOK, resp.Code, resp.Body)
		assert.JSONEq(t, `{"error": null}`, resp.Body.String())
		file, err := env.repo.GetFile(f.ID)
		require.NoError(t, err)
		require.Len(t, file.CashLetters, 1)
		require.NotEqual(t, cashLetterId, file.CashLetters[0].ID)
	})

	t.Run("repo error", func(t *testing.T) {
		repo := &testICLFileRepository{
			err: errors.New("bad error"),
		}
		mockEnv := newTestEnvironment(t, withRepo(repo))
		resp := mockEnv.removeCashLetter(t, f.ID, cashLetterId)

		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	})
}

// readFileContents downloads the X9 file, which has to be readable, and returns it.
func readFileContents(t *testing.T, env *testEnvironment, fileID string) imagecashletter.File {
	t.Helper()

	resp, contents := env.getFileContents(t, fileID)
	require.Equal(t, http.StatusOK, resp.Code, resp.Body)

	file, err := imagecashletter.NewReader(
		bytes.NewReader(contents),
		imagecashletter.ReadVariableLineLengthOption(),
		imagecashletter.ReadEbcdicEncodingOption(),
	).Read()
	require.NoError(t, err)
	return file
}

func requireFileTotals(t *testing.T, control imagecashletter.FileControl, cashLetters, records, items, amount int) {
	t.Helper()

	require.Equal(t, cashLetters, control.CashLetterCount, "CashLetterCount")
	require.Equal(t, records, control.TotalRecordCount, "TotalRecordCount")
	require.Equal(t, items, control.TotalItemCount, "TotalItemCount")
	require.Equal(t, amount, control.FileTotalAmount, "FileTotalAmount")
}

// createValidFile creates a file with two cash letters, whose IDs are "first" and "second".
func createValidFile(t *testing.T, env *testEnvironment) *imagecashletter.File {
	t.Helper()

	resp, f := env.createFile(t, "application/json", openTestFile(t, "icl-valid.json"))
	require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
	requireFileTotals(t, f.Control, 2, 74, 8, 800000)

	f.CashLetters[0].ID = "first"
	f.CashLetters[1].ID = "second"
	require.NoError(t, env.repo.SaveFile(f))
	return f
}

func TestFiles_addCashLetterToFile_updatesFileControl(t *testing.T) {
	env := newTestEnvironment(t)

	t.Run("totals include the new cash letter", func(t *testing.T) {
		f := createValidFile(t, env)
		cashLetter := f.CashLetters[0]
		header := *cashLetter.CashLetterHeader
		header.CashLetterID = "A3"
		cashLetter.CashLetterHeader = &header

		resp, updated := env.addCashLetter(t, f.ID, cashLetter)
		require.Equal(t, http.StatusOK, resp.Code, resp.Body)
		requireFileTotals(t, updated.Control, 3, 110, 12, 1200000)

		contents := readFileContents(t, env, f.ID)
		require.Len(t, contents.CashLetters, 3)
		requireFileTotals(t, contents.Control, 3, 110, 12, 1200000)
	})

	t.Run("invalid cash letter is not added", func(t *testing.T) {
		f := createValidFile(t, env)
		f.CashLetters[0].Bundles[0].BundleControl.BundleItemsCount = 999
		cashLetter := f.CashLetters[1]
		cashLetter.CashLetterControl = nil

		resp, _ := env.addCashLetter(t, f.ID, cashLetter)
		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
		require.Contains(t, resp.Body.String(), "CashLetterControl record is mandatory")

		contents := readFileContents(t, env, f.ID)
		requireFileTotals(t, contents.Control, 2, 74, 8, 800000)
		require.Equal(t, 999, contents.CashLetters[0].Bundles[0].BundleControl.BundleItemsCount)
	})
}

func TestFiles_addCashLetterToFile_nullRecords(t *testing.T) {
	tests := []struct {
		name     string
		bundle   *imagecashletter.Bundle
		expected string
	}{
		{"bundle", nil, "nil Bundle"},
		{"check", &imagecashletter.Bundle{Checks: []*imagecashletter.CheckDetail{nil}}, "nil CheckDetail"},
		{"return", &imagecashletter.Bundle{Returns: []*imagecashletter.ReturnDetail{nil}}, "nil ReturnDetail"},
	}
	for _, tc := range tests {
		for _, skipAll := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s skipAll=%v", tc.name, skipAll), func(t *testing.T) {
				env := newTestEnvironment(t, withValidateOpts(&imagecashletter.ValidateOpts{SkipAll: skipAll}))
				resp, f := env.createFile(t, "application/json", openTestFile(t, "icl-valid.json"))
				require.Equal(t, http.StatusCreated, resp.Code, resp.Body)
				cashLetter := f.CashLetters[0]
				cashLetter.Bundles = []*imagecashletter.Bundle{tc.bundle}

				resp, _ = env.addCashLetter(t, f.ID, cashLetter)
				require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
				require.Contains(t, resp.Body.String(), tc.expected)

				contents := readFileContents(t, env, f.ID)
				requireFileTotals(t, contents.Control, 2, 74, 8, 800000)
			})
		}
	}
}

func TestFiles_addCashLetterToFile_skipAll(t *testing.T) {
	env := newTestEnvironment(t, withValidateOpts(&imagecashletter.ValidateOpts{SkipAll: true}))
	resp, f := env.createFile(t, "application/json", openTestFile(t, "icl-valid.json"))
	require.Equal(t, http.StatusCreated, resp.Code, resp.Body)

	cashLetter := f.CashLetters[0]
	cashLetter.CashLetterControl = nil

	resp, updated := env.addCashLetter(t, f.ID, cashLetter)
	require.Equal(t, http.StatusOK, resp.Code, resp.Body)
	requireFileTotals(t, updated.Control, 3, 110, 12, 1200000)
}

func TestFiles_removeCashLetterFromFile_updatesFileControl(t *testing.T) {
	env := newTestEnvironment(t)

	t.Run("unknown cash letter", func(t *testing.T) {
		f := createValidFile(t, env)
		resp := env.removeCashLetter(t, f.ID, "other")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body)

		contents := readFileContents(t, env, f.ID)
		requireFileTotals(t, contents.Control, 2, 74, 8, 800000)
	})

	t.Run("file is unchanged when its totals can't be calculated", func(t *testing.T) {
		f := createValidFile(t, env)
		f.CashLetters[0].Bundles[0].BundleControl.BundleItemsCount = 999
		// the second cash letter fails after the bundles of the first one are rebuilt
		f.CashLetters[1].CashLetterControl = nil
		third := f.CashLetters[0]
		third.ID = "third"
		f.CashLetters = append(f.CashLetters, third)

		resp := env.removeCashLetter(t, f.ID, "third")
		require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)

		_, stored := env.getFile(t, f.ID)
		require.Len(t, stored.CashLetters, 3)
		require.Equal(t, "first", stored.CashLetters[0].ID)
		require.Equal(t, "second", stored.CashLetters[1].ID)
		require.Equal(t, "third", stored.CashLetters[2].ID)
		require.Equal(t, 999, stored.CashLetters[0].Bundles[0].BundleControl.BundleItemsCount)
	})

	t.Run("totals leave out the removed cash letter", func(t *testing.T) {
		f := createValidFile(t, env)
		resp := env.removeCashLetter(t, f.ID, "first")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body)

		contents := readFileContents(t, env, f.ID)
		require.Len(t, contents.CashLetters, 1)
		requireFileTotals(t, contents.Control, 1, 38, 4, 400000)
	})

	t.Run("last cash letter", func(t *testing.T) {
		f := createValidFile(t, env)
		f.CashLetters = f.CashLetters[:1]

		resp := env.removeCashLetter(t, f.ID, "first")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body)

		_, file := env.getFile(t, f.ID)
		require.Empty(t, file.CashLetters)
		requireFileTotals(t, file.Control, 0, 2, 0, 0)
	})
}

func TestFiles_createFile_Issue228(t *testing.T) {
	env := newTestEnvironment(t)

	resp, _ := env.createFile(t, "application/json", openTestFile(t, "issue228.json"))

	require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body)
	require.Contains(t, resp.Body.String(), "CashLetterControl record is mandatory")
}
