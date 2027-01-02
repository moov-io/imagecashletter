// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package files

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/moov-io/base"
	moovhttp "github.com/moov-io/base/http"
	"github.com/moov-io/base/log"
	"github.com/moov-io/imagecashletter"
	"github.com/moov-io/imagecashletter/internal/metrics"
	"github.com/moov-io/imagecashletter/internal/storage"
)

var (
	errNoFileId       = errors.New("no File ID found")
	errNoCashLetterId = errors.New("no CashLetter ID found")
)

// AppendRoutes registers the v1 file routes. controllerOpts (if non-nil) provides
// base ValidateOpts that are merged (via ValidateOpts.Merge) with any per-request
// opts for create file paths.
func AppendRoutes(logger log.Logger, r *mux.Router, repo storage.ICLFileRepository, controllerOpts *imagecashletter.ValidateOpts) {
	r.Methods("GET").Path("/files").HandlerFunc(getFiles(logger, repo))
	r.Methods("POST").Path("/files/create").HandlerFunc(createFile(logger, repo, controllerOpts))
	r.Methods("GET").Path("/files/{fileId}").HandlerFunc(getFile(logger, repo))
	r.Methods("POST").Path("/files/{fileId}").HandlerFunc(updateFileHeader(logger, repo))
	r.Methods("DELETE").Path("/files/{fileId}").HandlerFunc(deleteFile(logger, repo))

	r.Methods("GET").Path("/files/{fileId}/contents").HandlerFunc(getFileContents(logger, repo))
	r.Methods("GET").Path("/files/{fileId}/validate").HandlerFunc(validateFile(logger, repo))

	r.Methods("POST").Path("/files/{fileId}/cashLetters").HandlerFunc(addCashLetterToFile(logger, repo))
	r.Methods("DELETE").Path("/files/{fileId}/cashLetters/{cashLetterId}").HandlerFunc(removeCashLetterFromFile(logger, repo))
}

func getFileId(w http.ResponseWriter, r *http.Request) string {
	v, ok := mux.Vars(r)["fileId"]
	if !ok || v == "" {
		moovhttp.Problem(w, errNoFileId)
		return ""
	}
	return v
}

func getCashLetterId(w http.ResponseWriter, r *http.Request) string {
	v, ok := mux.Vars(r)["cashLetterId"]
	if !ok || v == "" {
		moovhttp.Problem(w, errNoCashLetterId)
		return ""
	}
	return v
}

func getFiles(logger log.Logger, repo storage.ICLFileRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if requestID := moovhttp.GetRequestID(r); requestID != "" {
			logger = logger.Set("requestID", log.String(requestID))
		}

		w = metrics.WrapResponseWriter(logger, w, r)

		files, err := repo.GetFiles() // TODO(adam): implement soft and hard limits
		if err != nil {
			err = logger.LogErrorf("error getting ICL files: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}
		logger.Logf("found %d files", len(files))

		w.Header().Set("X-Total-Count", fmt.Sprintf("%d", len(files)))
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(files)
	}
}

var (
	maxReaderBufferSize = determineBufferSize("READER_BUFFER_SIZE", bufio.MaxScanTokenSize)
)

func determineBufferSize(env string, nominal int) int {
	v, exists := os.LookupEnv(env)
	if exists {
		n, _ := strconv.ParseInt(v, 10, 32)
		return int(n)
	}
	return nominal
}

// ValidateOptsFromRequest extracts ValidateOpts (e.g. skipAll, skipCountValidation)
// from query parameters on the HTTP request. This enables per-request control over
// validation when creating files via the API. Unrecognized, absent, or non-boolean
// params are ignored (invalid values must not enable a skip).
func ValidateOptsFromRequest(r *http.Request) *imagecashletter.ValidateOpts {
	q := r.URL.Query()

	var opts imagecashletter.ValidateOpts
	if vals := q["skipAll"]; len(vals) > 0 {
		v := vals[0]
		if v == "" {
			opts.SkipAll = true
		} else if b, err := strconv.ParseBool(v); err == nil {
			opts.SkipAll = b
		}
	}
	if vals := q["skipCountValidation"]; len(vals) > 0 {
		v := vals[0]
		if v == "" {
			opts.SkipCountValidation = true
		} else if b, err := strconv.ParseBool(v); err == nil {
			opts.SkipCountValidation = b
		}
	}
	if vals := q["skipInvalidContactPhoneNumbers"]; len(vals) > 0 {
		v := vals[0]
		if v == "" {
			opts.SkipInvalidContactPhoneNumbers = true
		} else if b, err := strconv.ParseBool(v); err == nil {
			opts.SkipInvalidContactPhoneNumbers = b
		}
	}
	if !opts.SkipAll && !opts.SkipCountValidation && !opts.SkipInvalidContactPhoneNumbers {
		return nil
	}
	return &opts
}

// createFile returns a handler. controllerOpts provides base ValidateOpts (merged
// with per-request opts from the request).
func createFile(logger log.Logger, repo storage.ICLFileRepository, controllerOpts *imagecashletter.ValidateOpts) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if requestID := moovhttp.GetRequestID(r); requestID != "" {
			logger = logger.Set("requestID", log.String(requestID))
		}

		w = metrics.WrapResponseWriter(logger, w, r)

		req := imagecashletter.NewFile()
		if req.ID == "" {
			req.ID = base.ID()
		}

		bs, err := io.ReadAll(r.Body)
		if err != nil {
			err = logger.LogErrorf("error reading request body: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		h := r.Header.Get("Content-Type")

		// Per-request ValidateOpts (e.g. from the HTTP request) are merged with
		// any controller-level opts passed to createFile/AppendRoutes.
		requestOpts := ValidateOptsFromRequest(r)
		effectiveOpts := controllerOpts.Merge(requestOpts)

		if strings.Contains(h, "application/json") {
			file, err := imagecashletter.FileFromJSONWithOpts(bs, effectiveOpts)
			if err != nil {
				err = logger.LogErrorf("error creating file from JSON: %v", err).Err()
				moovhttp.Problem(w, err)
				return
			} else {
				req = file
			}
		} else {
			reader := bytes.NewReader(bs)
			opts := []imagecashletter.ReaderOption{
				imagecashletter.ReadVariableLineLengthOption(),
				imagecashletter.ReadEbcdicEncodingOption(),
				imagecashletter.BufferSizeOption(maxReaderBufferSize),
			}
			if effectiveOpts != nil {
				opts = append(opts, imagecashletter.ReadValidateOpts(effectiveOpts))
			}
			f, err := imagecashletter.NewReader(reader, opts...).Read()
			if err != nil {
				err = logger.LogErrorf("error reading image cache letter: %v", err).Err()
				moovhttp.Problem(w, err)
				return
			} else {
				req = &f
			}
		}
		if req.ID == "" {
			req.ID = base.ID()
		}

		// Save the ICL file
		if err := repo.SaveFile(req); err != nil {
			err = logger.LogErrorf("problem saving file %s: %v", req.ID, err).Err()
			moovhttp.Problem(w, err)
			return
		}
		logger.Logf("created file=%s", req.ID)

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(req)
	}
}

func getFile(logger log.Logger, repo storage.ICLFileRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if requestID := moovhttp.GetRequestID(r); requestID != "" {
			logger = logger.Set("requestID", log.String(requestID))
		}

		w = metrics.WrapResponseWriter(logger, w, r)

		fileId := getFileId(w, r)
		if fileId == "" {
			return
		}

		file, err := repo.GetFile(fileId)
		if err != nil {
			err = logger.LogErrorf("problem reading file=%s: %v", fileId, err).Err()
			moovhttp.Problem(w, err)
			return
		}

		if file == nil {
			logger.Logf("file %q was not found", fileId)
			http.NotFound(w, r)
			return
		}

		logger.Log("rendering file")

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(file)
	}
}

func updateFileHeader(logger log.Logger, repo storage.ICLFileRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if requestID := moovhttp.GetRequestID(r); requestID != "" {
			logger = logger.Set("requestID", log.String(requestID))
		}

		w = metrics.WrapResponseWriter(logger, w, r)

		var req imagecashletter.FileHeader
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			err = logger.LogErrorf("error reading request body: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		fileId := getFileId(w, r)
		if fileId == "" {
			logger.LogError(errNoFileId)
			return
		}
		logger = logger.Set("fileID", log.String(fileId))

		file, err := repo.GetFile(fileId)
		if err != nil {
			err = logger.LogErrorf("error retrieving file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		if file == nil {
			logger.Logf("file %q was not found", fileId)
			http.NotFound(w, r)
			return
		}

		file.Header = req
		if err := repo.SaveFile(file); err != nil {
			err = logger.LogErrorf("error saving file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}
		logger.Log("updated FileHeader")

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(file)
	}
}

func deleteFile(logger log.Logger, repo storage.ICLFileRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if requestID := moovhttp.GetRequestID(r); requestID != "" {
			logger = logger.Set("requestID", log.String(requestID))
		}

		w = metrics.WrapResponseWriter(logger, w, r)

		fileId := getFileId(w, r)
		if fileId == "" {
			logger.LogError(errNoFileId)
			return
		}
		logger = logger.Set("fileID", log.String(fileId))

		file, err := repo.GetFile(fileId)
		if err != nil {
			err = logger.LogErrorf("error retrieving file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		if file == nil {
			logger.Logf("file %q was not found", fileId)
			http.NotFound(w, r)
			return
		}

		if err := repo.DeleteFile(fileId); err != nil {
			err = logger.LogErrorf("error deleting file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		logger.Log("deleted file")

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": nil})
	}
}

func getFileContents(logger log.Logger, repo storage.ICLFileRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if requestID := moovhttp.GetRequestID(r); requestID != "" {
			logger = logger.Set("requestID", log.String(requestID))
		}

		w = metrics.WrapResponseWriter(logger, w, r)

		fileId := getFileId(w, r)
		if fileId == "" {
			logger.LogError(errNoFileId)
			return
		}
		logger = logger.Set("fileID", log.String(fileId))

		file, err := repo.GetFile(fileId)
		if err != nil {
			err = logger.LogErrorf("error retrieving file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		if file == nil {
			logger.Logf("file %q was not found", fileId)
			http.NotFound(w, r)
			return
		}

		logger.Log("rendering file contents")

		opts := []imagecashletter.WriterOption{
			imagecashletter.WriteVariableLineLengthOption(),
			imagecashletter.WriteEbcdicEncodingOption(),
		}

		w.Header().Set("Content-Type", "text/plain")
		if err := imagecashletter.NewWriter(w, opts...).Write(file); err != nil {
			err = logger.LogErrorf("problem rendering file contents: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func validateFile(logger log.Logger, repo storage.ICLFileRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if requestID := moovhttp.GetRequestID(r); requestID != "" {
			logger = logger.Set("requestID", log.String(requestID))
		}

		w = metrics.WrapResponseWriter(logger, w, r)

		fileId := getFileId(w, r)
		if fileId == "" {
			logger.LogError(errNoFileId)
			return
		}
		logger = logger.Set("fileID", log.String(fileId))

		file, err := repo.GetFile(fileId)
		if err != nil {
			err = logger.LogErrorf("error retrieving file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		if file == nil {
			logger.Logf("file %q was not found", fileId)
			http.NotFound(w, r)
			return
		}

		if err := file.Create(); err != nil { // Create calls Validate
			err = logger.LogErrorf("file=%s was invalid: %v", fileId, err).Err()
			moovhttp.Problem(w, err)
			return
		}

		logger.Log("validated file")

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": nil})
	}
}

// updateFileControl recalculates the FileControl totals after the CashLetters of a file change.
func updateFileControl(file *imagecashletter.File) error {
	if len(file.CashLetters) > 0 {
		file.CashLetters = copyBundles(file.CashLetters)
		return file.Create()
	}
	// Create returns an error for a file without CashLetters, so reset the totals here.
	file.Control.CashLetterCount = 0
	file.Control.TotalRecordCount = 2 // FileHeader and FileControl
	file.Control.TotalItemCount = 0
	file.Control.FileTotalAmount = 0
	file.Control.CreditTotalIndicator = 0
	return nil
}

// copyBundles returns the CashLetters with a copy of their Bundles. Create rebuilds the BundleControl
// of each Bundle, and the stored file, which shares its Bundles, must not change until it is saved.
func copyBundles(cashLetters []imagecashletter.CashLetter) []imagecashletter.CashLetter {
	out := slices.Clone(cashLetters)
	for i := range out {
		out[i].Bundles = slices.Clone(out[i].Bundles)
		for j, b := range out[i].Bundles {
			if b != nil {
				bundle := *b
				out[i].Bundles[j] = &bundle
			}
		}
	}
	return out
}

func addCashLetterToFile(logger log.Logger, repo storage.ICLFileRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if requestID := moovhttp.GetRequestID(r); requestID != "" {
			logger = logger.Set("requestID", log.String(requestID))
		}

		w = metrics.WrapResponseWriter(logger, w, r)

		var req imagecashletter.CashLetter
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			err = logger.LogErrorf("error reading request body: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		fileId := getFileId(w, r)
		if fileId == "" {
			logger.LogError(errNoFileId)
			return
		}
		logger = logger.Set("fileID", log.String(fileId))

		file, err := repo.GetFile(fileId)
		if err != nil {
			err = logger.LogErrorf("error retrieving file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		if file == nil {
			logger.Logf("file %q was not found", fileId)
			http.NotFound(w, r)
			return
		}

		file.AddCashLetter(req)
		if err := updateFileControl(file); err != nil {
			err = logger.LogErrorf("error updating file control: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}
		if err := repo.SaveFile(file); err != nil {
			err = logger.LogErrorf("error saving file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		logger.Logf("added CashLetter=%s to file", req.ID)

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(file)
	}
}

func removeCashLetterFromFile(logger log.Logger, repo storage.ICLFileRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if requestID := moovhttp.GetRequestID(r); requestID != "" {
			logger = logger.Set("requestID", log.String(requestID))
		}

		w = metrics.WrapResponseWriter(logger, w, r)

		fileId := getFileId(w, r)
		if fileId == "" {
			logger.LogError(errNoFileId)
			return
		}
		logger = logger.Set("fileID", log.String(fileId))

		cashLetterId := getCashLetterId(w, r)
		if cashLetterId == "" {
			logger.LogError(errNoCashLetterId)
			return
		}
		logger = logger.Set("cashLetterID", log.String(cashLetterId))

		file, err := repo.GetFile(fileId)
		if err != nil {
			err = logger.LogErrorf("error retrieving file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		if file == nil {
			logger.Logf("file %q was not found", fileId)
			http.NotFound(w, r)
			return
		}

		// Build a new slice, the stored file shares its CashLetters with this copy.
		var cashLetters []imagecashletter.CashLetter
		for i := range file.CashLetters {
			if file.CashLetters[i].ID != cashLetterId {
				cashLetters = append(cashLetters, file.CashLetters[i])
			}
		}
		if len(cashLetters) != len(file.CashLetters) {
			file.CashLetters = cashLetters
			if err := updateFileControl(file); err != nil {
				err = logger.LogErrorf("error updating file control: %v", err).Err()
				moovhttp.Problem(w, err)
				return
			}
		}
		if err := repo.SaveFile(file); err != nil {
			err = logger.LogErrorf("error saving file: %v", err).Err()
			moovhttp.Problem(w, err)
			return
		}

		logger.Log("removed CashLetter from file")

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": nil})
	}
}
