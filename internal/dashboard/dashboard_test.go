package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/Pradyuman-aviator/flagbreaker/api/v1alpha1"
)

func TestGuardsAreListedWithoutTheEnvironmentKey(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	on := false
	guard := &v1alpha1.FlagGuard{
		ObjectMeta: metav1.ObjectMeta{Name: "checkout-new-pricing", Namespace: "shop"},
		Spec: v1alpha1.FlagGuardSpec{Flag: "new_pricing", EnvironmentKey: "secret-ish-key",
			Workload: v1alpha1.WorkloadReference{Kind: "Deployment", Name: "checkout"}},
		Status: v1alpha1.FlagGuardStatus{Phase: v1alpha1.PhaseTripped, FlagEnabled: &on},
	}
	h := Handler(fake.NewClientBuilder().WithScheme(scheme).WithObjects(guard).Build())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/guards", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret-ish-key") {
		t.Fatal("the environment key reached the page")
	}
	var got []Guard
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Flag != "new_pricing" || got[0].Status.Phase != v1alpha1.PhaseTripped || *got[0].Status.FlagEnabled {
		t.Fatalf("got %+v", got)
	}
}

func TestOnlyGetIsServed(t *testing.T) {
	h := Handler(fake.NewClientBuilder().WithScheme(runtime.NewScheme()).Build())
	for _, path := range []string{"/", "/api/guards"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s: status %d, want 405", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Flagbreaker") {
		t.Fatalf("GET /: status %d", rec.Code)
	}
}
