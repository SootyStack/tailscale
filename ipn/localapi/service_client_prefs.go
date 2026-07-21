// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package localapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn"
	"tailscale.com/ipn/ipnlocal"
	"tailscale.com/util/httpm"
)

// serveServiceClientPrefs handles GET and POST /localapi/v0/prefs/service-clients. GET returns all of
// the current profile's service client prefs. POST merges one [apitype.ServiceClientPrefRequest] into
// the saved service client prefs and returns the full updated set.
func (h *Handler) serveServiceClientPrefs(w http.ResponseWriter, r *http.Request) {
	if !h.PermitRead {
		http.Error(w, "service-clients access denied", http.StatusForbidden)
		return
	}
	var out ipn.ServiceClientPrefs
	switch r.Method {
	case httpm.GET:
		var err error
		if out, err = h.b.ServiceClientPrefs(); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(resJSON{Error: err.Error()})
			return
		}
	case httpm.POST:
		if !h.PermitWrite {
			http.Error(w, "service-clients write access denied", http.StatusForbidden)
			return
		}
		var req apitype.ServiceClientPrefRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var err error
		if out, err = h.b.SetServiceClientPref(req); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, ipnlocal.ErrInvalidServiceClientPref) {
				status = http.StatusBadRequest
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(resJSON{Error: err.Error()})
			return
		}
	default:
		http.Error(w, "use GET or POST", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
