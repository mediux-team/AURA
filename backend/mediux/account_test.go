package mediux

import (
	"aura/database"
	"aura/logging"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeAccount is a MediUX that signs in one account, and keeps the connection in memory
type fakeAccount struct {
	sync.Mutex
	pendingPolls  int    // How many polls answer authorization_pending
	refreshToken  string // The refresh token MediUX takes
	refreshes     int
	refreshError  string // The 400 every refresh gets, when set
	refreshTries  int
	revoked       string
	relationships []string // Pages of relationships
	connection    *database.MediuxConnection
}

func useFakeAccount(t *testing.T, fake *fakeAccount) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fake.Lock()
		defer fake.Unlock()
		_ = r.ParseForm()
		switch {
		case r.URL.Path == "/api/auth/device/code":
			if r.Form.Get("client_id") != ClientID || r.Form.Get("resource") != APIURL || !strings.Contains(r.Form.Get("scope"), "relationships:read") {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"device_code":"device","user_code":"ABCD-EFGH","verification_uri":"https://mediux.io/link",
"verification_uri_complete":"https://mediux.io/link?code=ABCD-EFGH","expires_in":600,"interval":0}`))
		case r.URL.Path == "/api/auth/oauth2/token" && r.Form.Get("grant_type") == "urn:ietf:params:oauth:grant-type:device_code":
			if fake.pendingPolls > 0 {
				fake.pendingPolls--
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"authorization_pending"}`))
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"access-1","refresh_token":"refresh-1","expires_in":3600}`))
		case r.URL.Path == "/api/auth/oauth2/token" && r.Form.Get("grant_type") == "refresh_token":
			fake.refreshTries++
			if fake.refreshError != "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(fake.refreshError))
				return
			}
			if r.Form.Get("refresh_token") != fake.refreshToken {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
				return
			}
			fake.refreshes++
			fake.refreshToken = "refresh-2"
			_, _ = w.Write([]byte(`{"access_token":"access-2","refresh_token":"refresh-2","expires_in":3600}`))
		case r.URL.Path == "/api/auth/oauth2/revoke":
			fake.revoked = r.Form.Get("token")
		case r.URL.Path == "/account" && strings.HasPrefix(r.Header.Get("Authorization"), "Bearer access-"):
			_, _ = w.Write([]byte(`{"data":{"kind":"user","id":"u1","username":"Viewer","avatar":{"id":"av","extension":"png"},"scopes":["relationships:read","offline_access"]}}`))
		case r.URL.Path == "/relationships" && r.Header.Get("Authorization") == "Bearer access-2":
			page := 0
			if r.URL.Query().Get("after") == "next" {
				page = 1
			}
			_, _ = w.Write([]byte(fake.relationships[page]))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"data":null,"error":{"code":"auth.invalidToken","message":"The token is not valid."}}`))
		}
	}))
	previousURL, previousPoll := APIURL, minPollInterval
	previousGet, previousSave, previousDelete := getConnection, saveConnection, deleteConnection
	t.Cleanup(func() {
		server.Close()
		APIURL, minPollInterval = previousURL, previousPoll
		getConnection, saveConnection, deleteConnection = previousGet, previousSave, previousDelete
		signIn.Lock()
		signIn.pending, signIn.stop, signIn.lastError = nil, nil, ""
		signIn.Unlock()
		clearFollowedAndHidden()
	})
	APIURL, minPollInterval = server.URL, 10*time.Millisecond
	getConnection = func(ctx context.Context) (database.MediuxConnection, bool, logging.LogErrorInfo) {
		fake.Lock()
		defer fake.Unlock()
		if fake.connection == nil {
			return database.MediuxConnection{}, false, logging.LogErrorInfo{}
		}
		return *fake.connection, true, logging.LogErrorInfo{}
	}
	saveConnection = func(ctx context.Context, connection database.MediuxConnection) logging.LogErrorInfo {
		fake.Lock()
		defer fake.Unlock()
		fake.connection = &connection
		return logging.LogErrorInfo{}
	}
	deleteConnection = func(ctx context.Context) logging.LogErrorInfo {
		fake.Lock()
		defer fake.Unlock()
		fake.connection = nil
		return logging.LogErrorInfo{}
	}
}

// waitFor waits until the sign in isn't pending any more
func waitFor(t *testing.T, done func(AccountStatus) bool) AccountStatus {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if status := GetAccountStatus(testContext()); done(status) {
			return status
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the sign in didn't finish")
	return AccountStatus{}
}

func TestSignIn(t *testing.T) {
	fake := &fakeAccount{pendingPolls: 2}
	useFakeAccount(t, fake)

	status, Err := StartSignIn(testContext())
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if status.Connected || status.Pending == nil || status.Pending.UserCode != "ABCD-EFGH" ||
		status.Pending.VerificationURIComplete != "https://mediux.io/link?code=ABCD-EFGH" {
		t.Fatalf("status = %+v, want the code to approve", status)
	}

	status = waitFor(t, func(s AccountStatus) bool { return s.Pending == nil })
	if !status.Connected || status.Username != "Viewer" || status.AvatarID != "av" || status.Error != "" {
		t.Fatalf("status = %+v, want signed in", status)
	}
	if fake.connection.RefreshToken != "refresh-1" || fake.connection.AccessToken != "access-1" || fake.connection.UserID != "u1" {
		t.Errorf("connection = %+v", fake.connection)
	}
}

func TestSignInDenied(t *testing.T) {
	fake := &fakeAccount{}
	useFakeAccount(t, fake)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/auth/device/code" {
			_, _ = w.Write([]byte(`{"device_code":"device","user_code":"CODE","expires_in":600,"interval":0}`))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"access_denied"}`))
	}))
	t.Cleanup(server.Close)
	APIURL = server.URL

	if _, Err := StartSignIn(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	status := waitFor(t, func(s AccountStatus) bool { return s.Pending == nil })
	if status.Connected || status.Error == "" {
		t.Errorf("status = %+v, want not signed in with why", status)
	}
}

func TestFollowedAndHiddenCreatorsRefreshTheToken(t *testing.T) {
	fake := &fakeAccount{refreshToken: "refresh-1", relationships: []string{
		`{"data":[{"kind":"follow","target":{"id":"c1","username":"Liked","avatar":{"id":"a1","extension":"jpg"}}}],"meta":{"limit":100,"nextCursor":"next"}}`,
		`{"data":[{"kind":"hide","target":{"id":"c2","username":"Hidden","avatar":null}}],"meta":{"limit":100,"nextCursor":null}}`,
	}}
	// The access token ran out
	fake.connection = &database.MediuxConnection{UserID: "u1", Username: "Viewer", AccessToken: "access-1",
		AccessExpires: time.Now().Add(-time.Minute), RefreshToken: "refresh-1"}
	useFakeAccount(t, fake)

	creators, Err := fetchFollowedAndHiddenCreators(testContext())
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if len(creators) != 2 || !creators[0].Follow || creators[0].Avatar != "a1" || !creators[1].Hide || creators[1].Username != "Hidden" {
		t.Errorf("creators = %+v", creators)
	}
	// The new refresh token is kept, and the new access token is used until it runs out
	if fake.refreshes != 1 || fake.connection.RefreshToken != "refresh-2" || fake.connection.AccessToken != "access-2" {
		t.Errorf("refreshes = %d, connection = %+v", fake.refreshes, fake.connection)
	}
}

func TestSignedOutWhenMediuxDoesntTakeTheRefreshToken(t *testing.T) {
	fake := &fakeAccount{refreshToken: "another"}
	fake.connection = &database.MediuxConnection{Username: "Viewer", AccessExpires: time.Now().Add(-time.Minute), RefreshToken: "refresh-1"}
	useFakeAccount(t, fake)

	if _, Err := fetchFollowedAndHiddenCreators(testContext()); Err.Message == "" {
		t.Fatal("want an error")
	}
	status := GetAccountStatus(testContext())
	if status.Connected || !status.NeedsReconnect || status.Username != "Viewer" {
		t.Errorf("status = %+v, want a sign in again", status)
	}
	// Without a working sign in there are no followed or hidden creators
	if creators, Err := fetchFollowedAndHiddenCreators(testContext()); Err.Message != "" || len(creators) != 0 {
		t.Errorf("creators = %+v, %q", creators, Err.Message)
	}
}

func TestAnyRefresh400SignsOutWithoutTryingAgain(t *testing.T) {
	for _, body := range []string{`{"error":"invalid_request"}`, `{"data":null,"error":{"code":"auth.invalid","message":"Bad token"}}`, `Bad Request`} {
		fake := &fakeAccount{refreshToken: "refresh-1", refreshError: body}
		fake.connection = &database.MediuxConnection{Username: "Viewer", AccessExpires: time.Now().Add(-time.Minute), RefreshToken: "refresh-1"}
		useFakeAccount(t, fake)

		for range 3 {
			_, _ = fetchFollowedAndHiddenCreators(testContext())
		}
		if _, Err := KeepSignedIn(testContext()); Err.Message != "" {
			t.Errorf("%s: Keep Signed In = %q, want nothing to do", body, Err.Message)
		}
		if !GetAccountStatus(testContext()).NeedsReconnect {
			t.Errorf("%s: want a sign in again", body)
		}
		if fake.refreshTries != 1 {
			t.Errorf("%s: refresh tries = %d, want 1", body, fake.refreshTries)
		}
	}
}

func TestNotSignedInHasNoFollowedOrHiddenCreators(t *testing.T) {
	useFakeAccount(t, &fakeAccount{})
	if creators, Err := fetchFollowedAndHiddenCreators(testContext()); Err.Message != "" || len(creators) != 0 {
		t.Errorf("creators = %+v, %q", creators, Err.Message)
	}
}

func TestSignOut(t *testing.T) {
	fake := &fakeAccount{}
	fake.connection = &database.MediuxConnection{Username: "Viewer", RefreshToken: "refresh-1"}
	useFakeAccount(t, fake)

	if Err := SignOut(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if fake.connection != nil || fake.revoked != "refresh-1" {
		t.Errorf("connection = %+v, revoked = %q", fake.connection, fake.revoked)
	}
	if GetAccountStatus(testContext()).Connected {
		t.Error("want signed out")
	}
}
