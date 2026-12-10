package openai

// Interactive "Sign in with ChatGPT" browser flow, wired as the subscription
// AuthMethod's Login (see register.go): spin a loopback listener, open the
// browser to the authorize URL, capture the redirect, exchange the code, and
// persist the tokens, while the web UI's sign-in page shows how it went.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/AhmedAburady/imagine-cli/internal/webui"
)

// subscriptionLogin runs the OAuth/PKCE sign-in and writes the tokens to the
// store. Honors ctx cancellation (Ctrl+C aborts a pending sign-in).
//
// The callback hands the browser to the web UI's /sign-in page, which
// follows the sign-in through the token exchange to its end; the server
// stays up until the page has shown that end, or for pageWait.
func subscriptionLogin(ctx context.Context, out io.Writer) error {
	pk, err := newPKCE()
	if err != nil {
		return err
	}
	state, err := randomState()
	if err != nil {
		return err
	}

	lns, port, err := listenCallback()
	if err != nil {
		return err
	}
	server, err := webui.New(lns)
	if err != nil {
		for _, ln := range lns {
			_ = ln.Close()
		}
		return err
	}
	defer func() { _ = server.Close() }()

	redirectURI := fmt.Sprintf("http://localhost:%d%s", port, callbackPath)
	authURL := buildAuthorizeURL(pk.challenge, state, redirectURI)

	page := newSigninPage()
	codeCh := make(chan string, 1)
	server.Handle("GET "+callbackPath, callbackHandler(state, page, server.Link(signinRoute), codeCh))
	server.Serve(page.routes())

	fmt.Fprintf(out, "\n  Opening your browser to sign in with ChatGPT…\n  If it doesn't open automatically, visit:\n\n    %s\n\n", authURL)
	if oerr := webui.OpenBrowser(authURL); oerr != nil {
		fmt.Fprintf(out, "  (couldn't launch a browser automatically: %v — paste the URL above)\n\n", oerr)
	}

	var code string
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-page.failed:
		page.waitShown(ctx)
		return page.err()
	case code = <-codeCh:
	}

	if err := saveSignin(ctx, code, pk.verifier, redirectURI); err != nil {
		page.fail(err.reason, err)
		page.waitShown(ctx)
		return err
	}
	page.succeed()
	page.waitShown(ctx)
	fmt.Fprintf(out, "  Signed in. Credentials stored at %s\n", loginStorePath())
	return nil
}

// saveSignin exchanges the code for tokens and stores them.
func saveSignin(ctx context.Context, code, verifier, redirectURI string) *signinError {
	tr, err := exchangeCode(ctx, code, verifier, redirectURI)
	if err != nil {
		return &signinError{reason: reasonExchange, err: fmt.Errorf("token exchange failed: %w", err)}
	}
	var sa storedAuth
	sa.Tokens.AccessToken = tr.AccessToken
	sa.Tokens.IDToken = tr.IDToken
	sa.Tokens.RefreshToken = tr.RefreshToken
	sa.Tokens.AccountID = accountIDFromIDToken(tr.IDToken)
	sa.LastRefresh = time.Now()
	if err := saveAuth(loginStorePath(), &sa); err != nil {
		return &signinError{reason: reasonSave, err: err}
	}
	return nil
}

// callbackHandler validates state and takes the code, or fails the sign-in,
// then sends the browser to the sign-in page either way. Only the first
// callback counts: a later one just shows the page as it stands.
func callbackHandler(state string, page *signinPage, pageLink string, codeCh chan<- string) http.Handler {
	var once sync.Once
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() {
			q := r.URL.Query()
			// State first: a stray local request (e.g. ?error=denied with no
			// valid state) must not be able to abort an in-flight sign-in.
			switch {
			case q.Get("state") != state:
				page.fail(reasonState, errors.New("OAuth state mismatch — sign-in aborted for safety"))
			case q.Get("error") != "":
				page.fail(reasonDenied, fmt.Errorf("authorization denied: %s %s", q.Get("error"), q.Get("error_description")))
			case q.Get("code") == "":
				page.fail(reasonNoCode, errors.New("no authorization code in callback"))
			default:
				codeCh <- q.Get("code")
			}
		})
		http.Redirect(w, r, pageLink, http.StatusFound)
	})
}

// listenCallback binds the primary port, then the fallback — Codex keeps both
// on its redirect-URI allow-list, so an arbitrary free port won't work. It
// binds both loopback families (127.0.0.1 and ::1) so the browser's redirect to
// http://localhost reaches us regardless of how localhost resolves on the host.
func listenCallback() ([]net.Listener, int, error) {
	for _, port := range []int{callbackPort, callbackPortFallback} {
		// 127.0.0.1 is what localhost resolves to on virtually every host, so
		// we must own it on the chosen port — if it's taken, move to the next
		// port rather than half-owning this one and handing the browser a port
		// where someone else answers on IPv4.
		v4, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			continue
		}
		lns := []net.Listener{v4}
		// ::1 is best-effort, for hosts that resolve localhost to IPv6.
		if v6, verr := net.Listen("tcp", fmt.Sprintf("[::1]:%d", port)); verr == nil {
			lns = append(lns, v6)
		}
		return lns, port, nil
	}
	return nil, 0, fmt.Errorf("could not bind localhost port %d or %d for the sign-in callback — close whatever is using them and retry", callbackPort, callbackPortFallback)
}
