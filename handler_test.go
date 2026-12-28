package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestGreet(t *testing.T) {
	cases := map[string]string{
		"":       "hello, tekton!",
		"kind":   "hello, kind!",
		"  ci  ": "hello, ci!",
	}
	for in, want := range cases {
		if got := Greet(in); got != want {
			t.Errorf("Greet(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHelloHandler(t *testing.T) {
	srv := httptest.NewServer(newMux())
	defer srv.Close()

	res, err := http.Get(srv.URL + "/hello?name=pipeline")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
}

// TestSlow는 TEST_DELAY(예: 5s)만큼 기다린다. 기본값은 0이라 바로 끝난다.
// 테스트 Task가 오래 걸리는 상황을 만들고 싶을 때 쓴다.
func TestSlow(t *testing.T) {
	d, err := time.ParseDuration(os.Getenv("TEST_DELAY"))
	if err != nil || d <= 0 {
		t.Skip("TEST_DELAY not set")
	}
	t.Logf("sleeping %s", d)
	time.Sleep(d)
}
