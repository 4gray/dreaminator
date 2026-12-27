package enigma

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStatusNamesTheChannelNotTheProgramme(t *testing.T) {
	for body, want := range map[string]string{
		`{"inStandby":"false","currservice_station":"Arte HD","currservice_name":"Evening News"}`:             "Arte HD",
		`{"inStandby":"false","currservice_station":"","currservice_name":"Evening News"}`:                    "Evening News",
		`{"inStandby":"false","currservice_station":"","currservice_name":"N/A"}`:                             "",
		`{"inStandby":"false","currservice_station":"http://h/live/user/pass/1.ts","currservice_name":"N/A"}`: "",
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(body)) }))
		st, err := WebIf{BaseURL: srv.URL}.Status(context.Background())
		srv.Close()
		if err != nil || st.Current != want {
			t.Errorf("%s: got %q, %v; want %q", body, st.Current, err, want)
		}
	}
}
