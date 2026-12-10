package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mytiez/internal/store"

	"github.com/egoist/mygo/ui"
)

func TestResolveMemDebugAddr(t *testing.T) {
	cases := []struct {
		name  string
		isDev bool
		args  []string
		env   string
		want  string
	}{
		{name: "dev default", isDev: true, want: defaultMemDebugAddr},
		{name: "prod default", isDev: false, want: ""},
		{name: "prod env 1", isDev: false, env: "1", want: defaultMemDebugAddr},
		{name: "prod env port", isDev: false, env: ":7070", want: "127.0.0.1:7070"},
		{name: "dev env off", isDev: true, env: "0", want: ""},
		{name: "cli overrides env off", isDev: false, env: "0", args: []string{"--pprof"}, want: defaultMemDebugAddr},
		{name: "cli explicit addr", isDev: false, args: []string{"--pprof=127.0.0.1:8088"}, want: "127.0.0.1:8088"},
		{name: "cli off overrides dev", isDev: true, args: []string{"--pprof=off"}, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveMemDebugAddr(tc.isDev, tc.args, tc.env); got != tc.want {
				t.Fatalf("resolveMemDebugAddr(%v, %v, %q) = %q, want %q", tc.isDev, tc.args, tc.env, got, tc.want)
			}
		})
	}
}

func TestMemDebugHTTPHandlers(t *testing.T) {
	st, err := store.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	a := newClipApp(st, nil)
	a.items = []store.ClipItem{{ID: 1, Kind: store.KindText, Text: "hello"}}
	a.thumbs.put("img-1.png", &ui.Bitmap{})
	a.richCache.spans = map[int64][]ui.Span{1: {{Text: "rich"}}}

	h := a.newMemDebugHandler()

	// Text breakdown
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/mem", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /debug/mem status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Go Runtime Memory", "HeapAlloc", "ThumbsCache:", "Items: 1"} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected %q in /debug/mem output, got:\n%s", want, body)
		}
	}

	// JSON + gc=1
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/mem?format=json&gc=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /debug/mem?format=json&gc=1 status = %d", rec.Code)
	}
	var report memReport
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode JSON report: %v", err)
	}
	if report.Before == nil || report.Action != "gc+freeos" {
		t.Fatalf("expected before sample and gc+freeos action, got before=%v action=%q", report.Before != nil, report.Action)
	}
	if report.After.Go.HeapAllocBytes == 0 || !report.App.Sampled || report.App.ItemsCount != 1 || report.App.ThumbsCount != 1 || report.App.RichSpanCacheCount != 1 {
		t.Fatalf("unexpected report counters: %+v", report)
	}

	// pprof index & heap text
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /debug/pprof/ status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/debug/pprof/heap?debug=1", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "heap profile:") {
		t.Fatalf("unexpected /debug/pprof/heap?debug=1 status=%d", rec.Code)
	}
}

func TestStartAndStopMemDebugServer(t *testing.T) {
	st, err := store.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	t.Setenv("MYTIEZ_PPROF", "127.0.0.1:0")
	a := newClipApp(st, nil)
	a.startMemDebugServer()
	defer a.stopMemDebugServer()

	if a.memDebug.addr == "" {
		t.Fatal("expected memDebug server to bind an address")
	}
	addrFile := filepath.Join(st.BaseDir(), memDebugAddrFileName)
	raw, err := os.ReadFile(addrFile)
	if err != nil {
		t.Fatalf("read pprof.addr: %v", err)
	}
	if strings.TrimSpace(string(raw)) != "http://"+a.memDebug.addr {
		t.Fatalf("unexpected pprof.addr content: %q", string(raw))
	}

	resp, err := http.Get("http://" + a.memDebug.addr + "/debug/mem?format=json")
	if err != nil {
		t.Fatalf("GET /debug/mem: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /debug/mem status = %d", resp.StatusCode)
	}

	a.stopMemDebugServer()
	if _, err := os.Stat(addrFile); !os.IsNotExist(err) {
		t.Fatalf("expected pprof.addr removed on stop, stat err=%v", err)
	}
}
