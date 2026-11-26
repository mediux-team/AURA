package database

import (
	"testing"
	"time"
)

func TestMediuxResponses(t *testing.T) {
	db := openTestMediaDB(t)
	previousClient := Client
	Client = db
	t.Cleanup(func() { Client = previousClient })
	ctx := testContext()

	if _, found, Err := GetMediuxResponse(ctx, "https://api/a"); Err.Message != "" || found {
		t.Fatalf("found = %v, %s, want none", found, Err.Message)
	}
	a := MediuxResponse{URL: "https://api/a", ETag: `"a"`, Body: []byte("aaaa"), Version: "v1"}
	b := MediuxResponse{URL: "https://api/b", ETag: `"b"`, Body: []byte("bbbb")}
	if Err := SaveMediuxResponses(ctx, []MediuxResponse{a, b}, nil); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	got, found, Err := GetMediuxResponse(ctx, a.URL)
	if Err.Message != "" || !found || got.ETag != a.ETag || string(got.Body) != "aaaa" || got.Version != "v1" {
		t.Fatalf("a = %+v, %v, %s", got, found, Err.Message)
	}
	// Saving the same URL replaces it
	a.ETag, a.Body = `"a2"`, []byte("aa")
	if Err := SaveMediuxResponses(ctx, []MediuxResponse{a}, nil); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if got, _, _ := GetMediuxResponse(ctx, a.URL); got.ETag != `"a2"` || string(got.Body) != "aa" {
		t.Errorf("a after saving again = %+v", got)
	}

	// b used last, so a is the one trimmed
	time.Sleep(10 * time.Millisecond)
	if Err := SaveMediuxResponses(ctx, nil, []string{b.URL}); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if removed, Err := TrimMediuxResponses(ctx, 5); Err.Message != "" || removed != 1 {
		t.Fatalf("removed = %d, %s; want 1", removed, Err.Message)
	}
	if _, found, _ := GetMediuxResponse(ctx, a.URL); found {
		t.Error("a should be trimmed")
	}
	if _, found, _ := GetMediuxResponse(ctx, b.URL); !found {
		t.Error("b should be kept")
	}
	// Under the limit nothing goes
	if removed, _ := TrimMediuxResponses(ctx, 100); removed != 0 {
		t.Errorf("removed = %d, want 0", removed)
	}
}
