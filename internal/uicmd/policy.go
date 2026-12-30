package uicmd

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"time"

	"github.com/anoop2811/software-factory-template/internal/policy"
)

// The only body-bearing route keeps the proposed path out of URLs.
// specs/007-policy-explorer.md:68
func (c *console) preview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != "http://"+c.host {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || kind != "application/x-www-form-urlencoded" {
		w.WriteHeader(http.StatusUnsupportedMediaType)
		return
	}
	select {
	case c.reading <- struct{}{}:
		defer func() { <-c.reading }()
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
	if err != nil {
		var oversized *http.MaxBytesError
		if errors.As(err, &oversized) {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
		} else {
			w.WriteHeader(http.StatusBadRequest)
		}
		return
	}
	v, err := url.ParseQuery(string(body))
	if err != nil || len(v) != 4 || len(v["harness"]) != 1 || len(v["role"]) != 1 || len(v["action"]) != 1 || len(v["path"]) != 1 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	s := policy.Scenario{Harness: v.Get("harness"), Role: v.Get("role"), Action: v.Get("action"), Path: v.Get("path")}
	if !s.Valid() {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	result, err := policy.Preview(ctx, s)
	if err != nil || ctx.Err() != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
