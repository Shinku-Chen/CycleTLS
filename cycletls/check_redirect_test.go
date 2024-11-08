package cycletls

import (
	"encoding/json"
	nhttp "net/http"
	"net/http/httptest"
	"testing"

	fhttp "github.com/Danny-Dasilva/fhttp"
)

const redirectTestJA3 = "771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,0-23-65281-10-11-35-16-5-13-18-51-45-43-27-21,29-23-24,0"
const redirectTestUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.106 Safari/537.36"

func TestCheckRedirectHook(t *testing.T) {
	ts := httptest.NewServer(nhttp.HandlerFunc(func(w nhttp.ResponseWriter, r *nhttp.Request) {
		if r.URL.Path == "/start" {
			nhttp.Redirect(w, r, "/final", nhttp.StatusFound)
			return
		}
		w.WriteHeader(nhttp.StatusOK)
	}))
	defer ts.Close()

	client := Init()
	defer client.Close()

	called := 0
	resp, err := client.Do(ts.URL+"/start", Options{
		Ja3:       redirectTestJA3,
		UserAgent: redirectTestUA,
		CheckRedirect: func(req *fhttp.Request, via []*fhttp.Request) error {
			called++
			return fhttp.ErrUseLastResponse
		},
	}, "GET")
	if err != nil {
		t.Fatalf("custom CheckRedirect request failed: %v", err)
	}
	if called != 1 {
		t.Errorf("CheckRedirect called %d times, want 1", called)
	}
	if resp.Status != nhttp.StatusFound {
		t.Errorf("custom CheckRedirect status = %d, want %d", resp.Status, nhttp.StatusFound)
	}
	if resp.FinalUrl != ts.URL+"/start" {
		t.Errorf("custom CheckRedirect final URL = %q, want %q", resp.FinalUrl, ts.URL+"/start")
	}

	// A client without a hook must keep following redirects: the hook set on
	// the previous request must not leak through the client pool.
	resp, err = client.Do(ts.URL+"/start", Options{
		Ja3:       redirectTestJA3,
		UserAgent: redirectTestUA,
	}, "GET")
	if err != nil {
		t.Fatalf("default redirect request failed: %v", err)
	}
	if resp.Status != nhttp.StatusOK {
		t.Errorf("default redirect status = %d, want %d", resp.Status, nhttp.StatusOK)
	}
	if resp.FinalUrl != ts.URL+"/final" {
		t.Errorf("default redirect final URL = %q, want %q", resp.FinalUrl, ts.URL+"/final")
	}

	// DisableRedirect must win over a custom hook.
	called = 0
	resp, err = client.Do(ts.URL+"/start", Options{
		Ja3:             redirectTestJA3,
		UserAgent:       redirectTestUA,
		DisableRedirect: true,
		CheckRedirect: func(req *fhttp.Request, via []*fhttp.Request) error {
			called++
			return nil
		},
	}, "GET")
	if err != nil {
		t.Fatalf("DisableRedirect request failed: %v", err)
	}
	if called != 0 {
		t.Errorf("CheckRedirect called %d times with DisableRedirect set, want 0", called)
	}
	if resp.Status != nhttp.StatusFound {
		t.Errorf("DisableRedirect status = %d, want %d", resp.Status, nhttp.StatusFound)
	}

	// The function value must stay out of JSON so the worker transport keeps
	// working.
	if _, err := json.Marshal(Options{CheckRedirect: func(*fhttp.Request, []*fhttp.Request) error { return nil }}); err != nil {
		t.Fatalf("Options with CheckRedirect must stay JSON-marshalable: %v", err)
	}
}
