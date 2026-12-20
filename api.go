package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"google.golang.org/grpc/status"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// annotationPrefix selects the annotations the JSON API returns. Only the
// fleet's own keys (stuttgart-things.com/source-path, /management-cluster,
// ...) go out: kubectl's last-applied-configuration and similar carry the
// whole object, sometimes with secrets in it, and no consumer needs them.
const annotationPrefix = "stuttgart-things.com/"

// apiResource is one XR as GET /api/v1/resources returns it. The
// annotations are what a consumer needs to act on the object in git:
// source-path names the file the XR lives in, management-cluster the
// plane that reconciles it (stuttgart-things#4073). infoFields are the
// kind's configured infoFields by label, the same values the detail view
// and gRPC show (e.g. a VM's CPU, Memory and Disk for Backstage's resize
// form, sthings-backstage#378).
type apiResource struct {
	Kind              string            `json:"kind"`
	APIVersion        string            `json:"apiVersion"`
	Name              string            `json:"name"`
	Namespace         string            `json:"namespace,omitempty"`
	Ready             bool              `json:"ready"`
	StatusMessage     string            `json:"statusMessage,omitempty"`
	CreationTimestamp string            `json:"creationTimestamp,omitempty"`
	Annotations       map[string]string `json:"annotations,omitempty"`
	Labels            map[string]string `json:"labels,omitempty"`
	InfoFields        map[string]string `json:"infoFields,omitempty"`
}

type apiResourceList struct {
	Items []apiResource `json:"items"`
}

// handleAPIResources serves the informer cache as JSON for programmatic
// clients (the Backstage claim picker). Filters, all optional:
//
//	kind=ClusterStack,NativeVsphereVM   (default: every watched kind)
//	namespace=default                    (comma-separated)
//	annotation=stuttgart-things.com/source-path   (only objects carrying it)
//	annotation=stuttgart-things.com/order-id=ord-123   (... with this value)
//	labelSelector=stuttgart-things.com/order-id=ord-123   (Kubernetes selector)
func (w *webServer) handleAPIResources(rw http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	kinds, err := w.srv.resolveKinds(q.Get("kind"))
	if err != nil {
		writeJSONError(rw, http.StatusBadRequest, status.Convert(err).Message())
		return
	}
	sel, err := parseLabelSelector(q.Get("labelSelector"))
	if err != nil {
		writeJSONError(rw, http.StatusBadRequest, status.Convert(err).Message())
		return
	}
	nsFilter := parseCSV(q.Get("namespace"))
	// annotation=key checks presence, annotation=key=value the value too.
	// Annotation keys cannot contain "=", so the first one splits.
	mustHave, wantValue, checkValue := strings.Cut(strings.TrimSpace(q.Get("annotation")), "=")
	if checkValue && mustHave == "" {
		writeJSONError(rw, http.StatusBadRequest, "annotation filter needs a key: annotation=key or annotation=key=value")
		return
	}

	out := apiResourceList{Items: []apiResource{}}
	for _, kind := range kinds {
		inf, ok := w.srv.informer(kind)
		if !ok {
			// Kind not served by the cluster (yet): same as GetResources.
			continue
		}
		objs, err := inf.Lister().List(sel)
		if err != nil {
			slog.Error("failed to list cached resources for api", "kind", kind, "error", err)
			writeJSONError(rw, http.StatusInternalServerError, "failed to list "+kind)
			return
		}
		rk := w.srv.config.Resources[kind]
		for _, obj := range objs {
			item, ok := obj.(*unstructured.Unstructured)
			if !ok {
				continue
			}
			if len(nsFilter) > 0 {
				if _, ok := nsFilter[item.GetNamespace()]; !ok {
					continue
				}
			}
			ann := fleetAnnotations(item)
			if mustHave != "" {
				v, ok := ann[mustHave]
				if !ok || (checkValue && v != wantValue) {
					continue
				}
			}
			st := toResourceStatus(item, kind, rk)
			out.Items = append(out.Items, apiResource{
				Kind:              kind,
				APIVersion:        item.GetAPIVersion(),
				Name:              st.Name,
				Namespace:         st.Namespace,
				Ready:             st.Ready,
				StatusMessage:     st.StatusMessage,
				CreationTimestamp: st.CreationTimestamp,
				Annotations:       ann,
				Labels:            st.Labels,
				InfoFields:        nilIfEmpty(st.InfoFields),
			})
		}
	}

	// Same order as GetResources: kind, namespace, name.
	sort.Slice(out.Items, func(i, j int) bool {
		a, b := out.Items[i], out.Items[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Namespace != b.Namespace {
			return a.Namespace < b.Namespace
		}
		return a.Name < b.Name
	})

	rw.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(rw).Encode(out); err != nil {
		slog.Error("failed to encode api resources", "error", err)
	}
}

// nilIfEmpty leaves an empty map out of the JSON (omitempty skips nil and
// empty maps alike; this keeps the struct value nil for tests too).
func nilIfEmpty(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	return m
}

// fleetAnnotations returns the object's annotations under annotationPrefix,
// or nil when it has none.
func fleetAnnotations(item *unstructured.Unstructured) map[string]string {
	return withFleetPrefix(item.GetAnnotations())
}

// fleetLabels returns the object's labels under annotationPrefix (the
// same rule as for annotations), or nil when it has none.
func fleetLabels(item *unstructured.Unstructured) map[string]string {
	return withFleetPrefix(item.GetLabels())
}

func withFleetPrefix(in map[string]string) map[string]string {
	var out map[string]string
	for k, v := range in {
		if strings.HasPrefix(k, annotationPrefix) {
			if out == nil {
				out = map[string]string{}
			}
			out[k] = v
		}
	}
	return out
}

func writeJSONError(rw http.ResponseWriter, code int, msg string) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(code)
	_ = json.NewEncoder(rw).Encode(map[string]string{"error": msg})
}
