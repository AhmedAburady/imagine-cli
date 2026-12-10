package openai

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/AhmedAburady/imagine-cli/internal/webui"
)

// startSignin serves the callback and the page's API as subscriptionLogin
// does, on a free port.
func startSignin(t *testing.T) (base string, page *signinPage, codeCh chan string, link string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server, err := webui.New([]net.Listener{ln})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	page = newSigninPage()
	codeCh = make(chan string, 1)
	link = server.Link(signinRoute)
	server.Handle("GET "+callbackPath, callbackHandler("good-state", page, link, codeCh))
	server.Serve(page.routes())
	return "http://" + ln.Addr().String(), page, codeCh, link
}

var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func callback(t *testing.T, base, query string) string {
	t.Helper()
	res, err := noRedirect.Get(base + callbackPath + "?" + query)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusFound {
		t.Fatalf("callback: %d, want 302", res.StatusCode)
	}
	return res.Header.Get("Location")
}

func status(t *testing.T, base, link string) map[string]string {
	t.Helper()
	token := link[strings.Index(link, "#token=")+len("#token="):]
	req, _ := http.NewRequest(http.MethodGet, base+"/api/signin/status", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", res.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestSigninCallback_CodeGoesToThePage(t *testing.T) {
	base, page, codeCh, link := startSignin(t)
	if loc := callback(t, base, "state=good-state&code=abc"); loc != link {
		t.Errorf("redirect to %q, want %q", loc, link)
	}
	if code := <-codeCh; code != "abc" {
		t.Errorf("code %q", code)
	}
	if st := status(t, base, link); st["state"] != stateFinishing {
		t.Errorf("before the exchange: %v", st)
	}
	select {
	case <-page.shown:
		t.Fatal("a finishing state should not count as shown")
	default:
	}
	page.succeed()
	if st := status(t, base, link); st["state"] != stateSignedIn {
		t.Errorf("after: %v", st)
	}
	select {
	case <-page.shown:
	case <-time.After(time.Second):
		t.Fatal("the end state was read but not marked shown")
	}
}

func TestSigninCallback_Failures(t *testing.T) {
	for query, reason := range map[string]string{
		"state=wrong&code=abc":          reasonState,
		"error=access_denied":           reasonState, // no state: a stray request
		"state=good-state&error=denied": reasonDenied,
		"state=good-state":              reasonNoCode,
	} {
		t.Run(reason+"/"+query, func(t *testing.T) {
			base, page, codeCh, link := startSignin(t)
			if loc := callback(t, base, query); loc != link {
				t.Errorf("redirect to %q, want the page", loc)
			}
			select {
			case <-page.failed:
			default:
				t.Fatal("the sign-in should have failed")
			}
			if len(codeCh) != 0 {
				t.Error("a failed callback sent a code")
			}
			if st := status(t, base, link); st["state"] != stateFailed || st["reason"] != reason {
				t.Errorf("status %v, want failed/%s", st, reason)
			}
			if page.err() == nil {
				t.Error("no error for the terminal")
			}
		})
	}
}

func TestSigninCallback_OnlyTheFirstCounts(t *testing.T) {
	base, page, codeCh, link := startSignin(t)
	callback(t, base, "state=good-state&code=abc")
	if loc := callback(t, base, "state=good-state&error=denied"); loc != link {
		t.Errorf("second callback redirect %q", loc)
	}
	if <-codeCh != "abc" {
		t.Error("lost the first code")
	}
	select {
	case <-page.failed:
		t.Error("a second callback failed a sign-in already under way")
	default:
	}
}

func TestSigninPage_ServesTheAppAndGuardsTheAPI(t *testing.T) {
	base, _, _, _ := startSignin(t)
	res, err := http.Get(base + signinRoute)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		t.Errorf("%s: %d %s, want the app", signinRoute, res.StatusCode, res.Header.Get("Content-Type"))
	}
	res, err = http.Get(base + "/api/signin/status")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("status without the token: %d, want 401", res.StatusCode)
	}
}

func TestSigninPage_WaitShownGivesUp(t *testing.T) {
	page := newSigninPage()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() { page.waitShown(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("waitShown ignored a cancelled context")
	}
}
