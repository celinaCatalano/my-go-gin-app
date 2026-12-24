package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestRoutes(t *testing.T) {
	tests := []struct {
		name string
		path string
		want map[string]string
	}{
		{
			name: "healthz",
			path: "/healthz",
			want: map[string]string{"status": "ok"},
		},
		{
			name: "root",
			path: "/",
			want: map[string]string{"service": "my-go-gin-app", "status": "ok"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)

			newRouter().ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want %d", test.path, recorder.Code, http.StatusOK)
			}

			var response map[string]string
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("decode %s response: %v", test.path, err)
			}
			if !reflect.DeepEqual(response, test.want) {
				t.Fatalf("GET %s response = %#v, want %#v", test.path, response, test.want)
			}
		})
	}
}
