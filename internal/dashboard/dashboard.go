// Package dashboard serves a read-only web page of every FlagGuard: the flag,
// whether Flagsmith serves it on, the guard's phase and mode, the last request
// reading and the incident timeline. It reads the controller's cache and never
// changes anything, so it needs no extra permissions.
package dashboard

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"sort"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/Pradyuman-aviator/flagbreaker/api/v1alpha1"
)

//go:embed index.html
var page []byte

// Guard is what the page shows of a FlagGuard. The environment key is left
// out: it is a client-side key, but the page doesn't need it.
type Guard struct {
	Namespace string                     `json:"namespace"`
	Name      string                     `json:"name"`
	Flag      string                     `json:"flag"`
	Workload  v1alpha1.WorkloadReference `json:"workload"`
	Requests  bool                       `json:"requests"`
	Status    v1alpha1.FlagGuardStatus   `json:"status"`
}

// Handler serves the page at / and the guards as JSON at /api/guards.
func Handler(c client.Reader) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; script-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(page)
	})
	mux.HandleFunc("GET /api/guards", func(w http.ResponseWriter, r *http.Request) {
		var list v1alpha1.FlagGuardList
		if err := c.List(r.Context(), &list); err != nil {
			http.Error(w, "can't list FlagGuards", http.StatusInternalServerError)
			return
		}
		out := make([]Guard, 0, len(list.Items))
		for _, g := range list.Items {
			out = append(out, Guard{
				Namespace: g.Namespace, Name: g.Name, Flag: g.Spec.Flag,
				Workload: g.Spec.Workload, Requests: g.Spec.Requests != nil, Status: g.Status,
			})
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Namespace != out[j].Namespace {
				return out[i].Namespace < out[j].Namespace
			}
			return out[i].Name < out[j].Name
		})
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(out)
	})
	return mux
}
