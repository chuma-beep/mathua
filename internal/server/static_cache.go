package server

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// preencodedJSON holds an immutable JSON payload serialized and gzip-compressed
// once at first read (or startup) with a strong content-hash ETag. Serving from
// these byte slices avoids repeated reflection, heap allocations and per-request
// gzip compression on hot corpus endpoints such as /api/graph.
type preencodedJSON struct {
	raw     []byte
	gzipped []byte
	etag    string
}

func buildPreencodedJSON(v any) (*preencodedJSON, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	raw = append(raw, '\n')
	sum := sha256.Sum256(raw)
	etag := `"` + hex.EncodeToString(sum[:12]) + `"`

	var gzBuf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&gzBuf, gzip.DefaultCompression)
	if err != nil {
		return &preencodedJSON{raw: raw, etag: etag}, nil
	}
	_, wErr := gz.Write(raw)
	cErr := gz.Close()
	var gzBytes []byte
	if wErr == nil && cErr == nil && gzBuf.Len() < len(raw) {
		gzBytes = gzBuf.Bytes()
	}
	return &preencodedJSON{
		raw:     raw,
		gzipped: gzBytes,
		etag:    etag,
	}, nil
}

func etagMatches(ifNoneMatch, etag string) bool {
	if ifNoneMatch == "" || etag == "" {
		return false
	}
	if strings.TrimSpace(ifNoneMatch) == "*" {
		return true
	}
	cleanTarget := strings.TrimPrefix(strings.TrimSpace(etag), "W/")
	for _, part := range strings.Split(ifNoneMatch, ",") {
		cand := strings.TrimPrefix(strings.TrimSpace(part), "W/")
		if cand == cleanTarget {
			return true
		}
	}
	return false
}

func (p *preencodedJSON) serve(w http.ResponseWriter, r *http.Request, cacheControl string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("ETag", p.etag)
	w.Header().Add("Vary", "Accept-Encoding")
	if cacheControl != "" {
		w.Header().Set("Cache-Control", cacheControl)
	}
	if etagMatches(r.Header.Get("If-None-Match"), p.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if len(p.gzipped) > 0 && acceptsGzip(r.Header.Get("Accept-Encoding")) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Length", strconv.Itoa(len(p.gzipped)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(p.gzipped)
		return
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(p.raw)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(p.raw)
}
