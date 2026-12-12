package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/blond-beard-catboy/payments/internal/domain"
)

type fakeStore struct {
	records []domain.Record
	pingErr error
}

func (s *fakeStore) Ping(context.Context) error { return s.pingErr }
func (s *fakeStore) ListRecords(context.Context) ([]domain.Record, error) {
	return append([]domain.Record(nil), s.records...), nil
}
func (s *fakeStore) CreateRecord(_ context.Context, name string) (domain.Record, error) {
	record := domain.Record{ID: int64(len(s.records) + 1), Name: name, CreatedAt: time.Unix(1, 0).UTC()}
	s.records = append(s.records, record)
	return record, nil
}

func TestHealthAndReadiness(t *testing.T) {
	store := &fakeStore{}
	handler := New(store, nil)

	for _, path := range []string{"/healthz", "/readyz"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, response.Code)
		}
	}

	store.pingErr = errors.New("database down")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness status = %d, want 503", response.Code)
	}
}

func TestCreateAndListRecords(t *testing.T) {
	store := &fakeStore{}
	handler := New(store, nil)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/records", strings.NewReader("{\"name\":\"first\"}"))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body=%s", response.Code, response.Body.String())
	}

	var created domain.Record
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Name != "first" {
		t.Fatalf("created name = %q", created.Name)
	}

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/v1/records", nil))
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), "first") {
		t.Fatalf("list response = %d %s", list.Code, list.Body.String())
	}
}

func TestCreateRecordRejectsInvalidJSONAndInput(t *testing.T) {
	handler := New(&fakeStore{}, nil)
	longName := strings.Repeat("x", 121)
	cases := []struct {
		name string
		body string
		want int
	}{
		{name: "invalid json", body: "{", want: http.StatusBadRequest},
		{name: "unknown field", body: "{\"name\":\"ok\",\"extra\":true}", want: http.StatusBadRequest},
		{name: "empty name", body: "{\"name\":\"  \"}", want: http.StatusUnprocessableEntity},
		{name: "oversized name", body: "{\"name\":\"" + longName + "\"}", want: http.StatusUnprocessableEntity},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/records", strings.NewReader(test.body)))
			if response.Code != test.want {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, test.want, response.Body.String())
			}
		})
	}
}
