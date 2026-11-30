package main

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	resourceservice "github.com/stuttgart-things/machinery/resourceservice"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/tools/cache"
)

const orderIDLabel = "stuttgart-things.com/order-id"

var harvesterGVR = schema.GroupVersionResource{
	Group: "resources.stuttgart-things.com", Version: "v1alpha1", Resource: "harvestervms",
}

// labelledVM is a HarvesterVM with the given labels (nil = none).
func labelledVM(name string, lbls map[string]string) *unstructured.Unstructured {
	vm := harvesterVM(name, "default")
	if lbls != nil {
		vm.SetLabels(lbls)
	}
	return vm
}

func names(rs []*resourceservice.ResourceStatus) []string {
	out := make([]string, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.GetName())
	}
	return out
}

func TestGetResources_LabelSelector(t *testing.T) {
	s := newTestServer(t,
		labelledVM("vm-a", map[string]string{orderIDLabel: "ord-1"}),
		labelledVM("vm-b", nil),
		labelledVM("vm-c", map[string]string{orderIDLabel: "ord-2"}),
	)

	cases := []struct {
		selector string
		want     []string
	}{
		{"", []string{"vm-a", "vm-b", "vm-c"}},
		{orderIDLabel + "=ord-1", []string{"vm-a"}},
		{orderIDLabel, []string{"vm-a", "vm-c"}},
		{"!" + orderIDLabel, []string{"vm-b"}},
		{orderIDLabel + "=ord-9", []string{}},
	}
	for _, c := range cases {
		resp, err := s.GetResources(context.Background(),
			&resourceservice.ResourceRequest{Kind: "HarvesterVM", LabelSelector: c.selector})
		if err != nil {
			t.Fatalf("selector %q: %v", c.selector, err)
		}
		if got := names(resp.Resources); !slices.Equal(got, c.want) {
			t.Errorf("selector %q: got %v, want %v", c.selector, got, c.want)
		}
	}
}

func TestLabelSelector_Invalid(t *testing.T) {
	s := newTestServer(t)
	bad := "stuttgart-things.com/order-id==="

	_, err := s.GetResources(context.Background(),
		&resourceservice.ResourceRequest{Kind: "HarvesterVM", LabelSelector: bad})
	if st, _ := status.FromError(err); st.Code() != codes.InvalidArgument {
		t.Errorf("GetResources: expected InvalidArgument, got %v (err=%v)", st.Code(), err)
	}

	stream := &mockWatchStream{ctx: context.Background(), sent: make(chan *resourceservice.ResourceEvent, 1)}
	err = s.WatchResources(&resourceservice.ResourceRequest{Kind: "HarvesterVM", LabelSelector: bad}, stream)
	if st, _ := status.FromError(err); st.Code() != codes.InvalidArgument {
		t.Errorf("WatchResources: expected InvalidArgument, got %v (err=%v)", st.Code(), err)
	}

	rr, _ := getAPI(t, s, "/api/v1/resources?kind=HarvesterVM&labelSelector="+bad)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("REST: expected 400, got %d", rr.Code)
	}

	// annotation=<empty key>=value would silently filter nothing.
	rr, _ = getAPI(t, s, "/api/v1/resources?kind=HarvesterVM&annotation==ord-1")
	if rr.Code != http.StatusBadRequest {
		t.Errorf("REST empty annotation key: expected 400, got %d", rr.Code)
	}
}

// TestToResourceStatus_FleetKeysOnly: annotations and labels carry only
// the stuttgart-things.com/ keys, never last-applied-configuration or
// foreign labels.
func TestToResourceStatus_FleetKeysOnly(t *testing.T) {
	vm := labelledVM("vm-a", map[string]string{
		orderIDLabel:                   "ord-1",
		"app.kubernetes.io/managed-by": "flux",
	})
	vm.SetAnnotations(map[string]string{
		"stuttgart-things.com/source-path":                 "a.yaml",
		orderIDLabel:                                       "ord-1",
		"kubectl.kubernetes.io/last-applied-configuration": `{"spec":{"secret":"x"}}`,
	})
	s := newTestServer(t, vm)

	resp, err := s.GetResources(context.Background(), &resourceservice.ResourceRequest{Kind: "HarvesterVM"})
	if err != nil || len(resp.Resources) != 1 {
		t.Fatalf("GetResources: %v, %d resources", err, len(resp.GetResources()))
	}
	got := resp.Resources[0]
	wantAnn := map[string]string{"stuttgart-things.com/source-path": "a.yaml", orderIDLabel: "ord-1"}
	if len(got.Annotations) != len(wantAnn) {
		t.Errorf("annotations: got %v, want %v", got.Annotations, wantAnn)
	}
	for k, v := range wantAnn {
		if got.Annotations[k] != v {
			t.Errorf("annotation %s: got %q, want %q", k, got.Annotations[k], v)
		}
	}
	if len(got.Labels) != 1 || got.Labels[orderIDLabel] != "ord-1" {
		t.Errorf("labels: got %v, want only %s=ord-1", got.Labels, orderIDLabel)
	}

	// No fleet keys at all: nil maps, not empty ones.
	plain := toResourceStatus(labelledVM("vm-b", map[string]string{"app": "x"}), "HarvesterVM", ResourceKind{})
	if plain.Annotations != nil || plain.Labels != nil {
		t.Errorf("expected nil maps, got annotations=%v labels=%v", plain.Annotations, plain.Labels)
	}
}

// nextEvent returns the next event or fails after a timeout.
func nextEvent(t *testing.T, stream *mockWatchStream, step string) *resourceservice.ResourceEvent {
	t.Helper()
	select {
	case ev := <-stream.sent:
		return ev
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: no event", step)
		return nil
	}
}

func expectEvent(t *testing.T, stream *mockWatchStream, step string, typ resourceservice.EventType, name string) {
	t.Helper()
	ev := nextEvent(t, stream, step)
	if ev.Type != typ || ev.Resource.GetName() != name {
		t.Fatalf("%s: got %v %s, want %v %s", step, ev.Type, ev.Resource.GetName(), typ, name)
	}
}

func setLabels(t *testing.T, fc *dynamicfake.FakeDynamicClient, name string, lbls map[string]string, ann map[string]string) {
	t.Helper()
	ri := fc.Resource(harvesterGVR).Namespace("default")
	obj, err := ri.Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("get %s: %v", name, err)
	}
	obj.SetLabels(lbls)
	if ann != nil {
		obj.SetAnnotations(ann)
	}
	if _, err := ri.Update(context.Background(), obj, metav1.UpdateOptions{}); err != nil {
		t.Fatalf("update %s: %v", name, err)
	}
}

// TestWatchResources_LabelSelectorBoundary checks the snapshot and live
// events across the selector boundary: label added → ADDED, label removed
// → DELETED, change while matching → MODIFIED, objects outside the
// selector never show up. Non-matching changes are made right before a
// matching one, so the next event proves nothing was sent for them (one
// informer delivers in order).
func TestWatchResources_LabelSelectorBoundary(t *testing.T) {
	fc := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(), testListKinds,
		labelledVM("vm-a", map[string]string{orderIDLabel: "ord-1"}),
		labelledVM("vm-b", nil),
		labelledVM("vm-c", map[string]string{orderIDLabel: "ord-2"}),
	)
	s := buildTestServer(t, fc, defaultConfig())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream := &mockWatchStream{ctx: ctx, sent: make(chan *resourceservice.ResourceEvent, 16)}
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.WatchResources(&resourceservice.ResourceRequest{
			Kind: "HarvesterVM", LabelSelector: orderIDLabel + "=ord-1",
		}, stream)
	}()

	// Snapshot: only vm-a matches. vm-b and vm-c would be replayed
	// before any live event, so the next live check covers them too.
	expectEvent(t, stream, "snapshot", resourceservice.EventType_ADDED, "vm-a")

	// The snapshot proves the cache is synced, not that the fake
	// client's watch is open; a change made before that is lost. Touch
	// vm-a (still matching) until its MODIFIED arrives.
	for n := 0; ; n++ {
		setLabels(t, fc, "vm-a", map[string]string{orderIDLabel: "ord-1"},
			map[string]string{"stuttgart-things.com/canary": strconv.Itoa(n)})
		select {
		case ev := <-stream.sent:
			if ev.Type != resourceservice.EventType_MODIFIED || ev.Resource.GetName() != "vm-a" {
				t.Fatalf("canary: got %v %s, want MODIFIED vm-a", ev.Type, ev.Resource.GetName())
			}
		case <-time.After(200 * time.Millisecond):
			if n > 25 {
				t.Fatal("canary: watch never delivered")
			}
			continue
		}
		break
	}

	// vm-c changes but stays outside (ord-2 → ord-3); then vm-b gets the
	// label: it enters the selector → ADDED.
	setLabels(t, fc, "vm-c", map[string]string{orderIDLabel: "ord-3"}, nil)
	setLabels(t, fc, "vm-b", map[string]string{orderIDLabel: "ord-1"}, nil)
	expectEvent(t, stream, "label added", resourceservice.EventType_ADDED, "vm-b")

	// vm-a changes while still matching → MODIFIED.
	setLabels(t, fc, "vm-a", map[string]string{orderIDLabel: "ord-1"},
		map[string]string{"stuttgart-things.com/source-path": "a.yaml"})
	ev := nextEvent(t, stream, "change while matching")
	if ev.Type != resourceservice.EventType_MODIFIED || ev.Resource.GetName() != "vm-a" ||
		ev.Resource.GetAnnotations()["stuttgart-things.com/source-path"] != "a.yaml" {
		t.Fatalf("change while matching: got %v %s %v, want MODIFIED vm-a with the new annotation",
			ev.Type, ev.Resource.GetName(), ev.Resource.GetAnnotations())
	}

	// vm-a loses the label → DELETED (it left the selector).
	// It carries the last matching state, so the client still sees which
	// order it belonged to.
	setLabels(t, fc, "vm-a", nil, nil)
	ev = nextEvent(t, stream, "label removed")
	if ev.Type != resourceservice.EventType_DELETED || ev.Resource.GetName() != "vm-a" ||
		ev.Resource.GetLabels()[orderIDLabel] != "ord-1" {
		t.Fatalf("label removed: got %v %s labels=%v, want DELETED vm-a with %s=ord-1",
			ev.Type, ev.Resource.GetName(), ev.Resource.GetLabels(), orderIDLabel)
	}

	// Outside the selector: a new unlabelled object and deleting vm-c
	// send nothing; deleting the matching vm-b → DELETED.
	ri := fc.Resource(harvesterGVR).Namespace("default")
	if _, err := ri.Create(context.Background(), labelledVM("vm-d", nil), metav1.CreateOptions{}); err != nil {
		t.Fatalf("create vm-d: %v", err)
	}
	if err := ri.Delete(context.Background(), "vm-c", metav1.DeleteOptions{}); err != nil {
		t.Fatalf("delete vm-c: %v", err)
	}
	if err := ri.Delete(context.Background(), "vm-b", metav1.DeleteOptions{}); err != nil {
		t.Fatalf("delete vm-b: %v", err)
	}
	expectEvent(t, stream, "matching delete", resourceservice.EventType_DELETED, "vm-b")

	cancel()
	if err := <-errCh; err != nil {
		t.Errorf("WatchResources returned %v, want nil on client cancel", err)
	}
}

func TestAPIResources_LabelSelectorAndAnnotationValue(t *testing.T) {
	a := labelledVM("vm-a", map[string]string{orderIDLabel: "ord-1", "app": "x"})
	a.SetAnnotations(map[string]string{orderIDLabel: "ord-1"})
	b := labelledVM("vm-b", nil)
	b.SetAnnotations(map[string]string{orderIDLabel: "ord-2"})
	c := labelledVM("vm-c", map[string]string{orderIDLabel: "ord-2"})
	srv := newTestServer(t, a, b, c)

	cases := []struct {
		query string
		want  []string
	}{
		{"labelSelector=" + orderIDLabel + "=ord-1", []string{"vm-a"}},
		{"labelSelector=" + orderIDLabel, []string{"vm-a", "vm-c"}},
		{"annotation=" + orderIDLabel, []string{"vm-a", "vm-b"}},
		{"annotation=" + orderIDLabel + "=ord-2", []string{"vm-b"}},
		{"annotation=" + orderIDLabel + "=ord-9", []string{}},
		{"labelSelector=" + orderIDLabel + "&annotation=" + orderIDLabel + "=ord-1", []string{"vm-a"}},
	}
	for _, tc := range cases {
		url := "/api/v1/resources?kind=HarvesterVM&" + tc.query
		rr, list := getAPI(t, srv, url)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", url, rr.Code)
		}
		got := []string{}
		for _, it := range list.Items {
			got = append(got, it.Name)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", url, got, tc.want)
		}
	}

	// labels in the response: fleet keys only.
	_, list := getAPI(t, srv, "/api/v1/resources?kind=HarvesterVM&labelSelector="+orderIDLabel+"=ord-1")
	if len(list.Items) != 1 || len(list.Items[0].Labels) != 1 || list.Items[0].Labels[orderIDLabel] != "ord-1" {
		t.Errorf("expected labels {%s: ord-1} only, got %+v", orderIDLabel, list.Items)
	}
}

// TestWatchHandler_SelectorDirect pins the handler's selector semantics
// without an informer, including the tombstone a missed delete delivers.
func TestWatchHandler_SelectorDirect(t *testing.T) {
	sel, err := labels.Parse(orderIDLabel + "=ord-1")
	if err != nil {
		t.Fatal(err)
	}
	events := make(chan *resourceservice.ResourceEvent, 8)
	overflow := make(chan struct{}, 1)
	h := watchHandler("HarvesterVM", ResourceKind{}, sel, events, overflow)

	in := labelledVM("vm-in", map[string]string{orderIDLabel: "ord-1"})
	out := labelledVM("vm-out", map[string]string{orderIDLabel: "ord-2"})
	gone := labelledVM("vm-in", nil)

	type ev struct {
		typ   resourceservice.EventType
		order string // labels[order-id] of the carried state
	}
	cases := []struct {
		name string
		fire func()
		want []ev
	}{
		{"add matching", func() { h.OnAdd(in, false) }, []ev{{resourceservice.EventType_ADDED, "ord-1"}}},
		{"add other", func() { h.OnAdd(out, false) }, nil},
		{"update matching", func() { h.OnUpdate(in, in) }, []ev{{resourceservice.EventType_MODIFIED, "ord-1"}}},
		{"update into", func() { h.OnUpdate(out, in) }, []ev{{resourceservice.EventType_ADDED, "ord-1"}}},
		{"update out of", func() { h.OnUpdate(in, gone) }, []ev{{resourceservice.EventType_DELETED, "ord-1"}}},
		{"update outside", func() { h.OnUpdate(out, gone) }, nil},
		{"delete matching", func() { h.OnDelete(in) }, []ev{{resourceservice.EventType_DELETED, "ord-1"}}},
		{"delete other", func() { h.OnDelete(out) }, nil},
		{"tombstone matching", func() {
			h.OnDelete(cache.DeletedFinalStateUnknown{Key: "default/vm-in", Obj: in})
		}, []ev{{resourceservice.EventType_DELETED, "ord-1"}}},
		{"tombstone other", func() {
			h.OnDelete(cache.DeletedFinalStateUnknown{Key: "default/vm-out", Obj: out})
		}, nil},
	}
	for _, c := range cases {
		c.fire()
		var got []ev
		for len(events) > 0 {
			e := <-events
			got = append(got, ev{e.Type, e.Resource.GetLabels()[orderIDLabel]})
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if len(overflow) != 0 {
		t.Error("unexpected overflow")
	}
}
