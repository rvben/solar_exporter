package services

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGinlongStatus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /cpro/login/validateLogin.json", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("userName") != "fixture@example.com" || r.FormValue("password") != "fixture-password" {
			t.Error("login request did not contain the configured credentials")
			http.Error(w, "bad credentials", http.StatusBadRequest)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "test-session"})
	})
	mux.HandleFunc("POST /cpro/epc/plantDetail/showPlantDetailAjax.json", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("JSESSIONID")
		if err != nil || cookie.Value != "test-session" || r.FormValue("plantId") != "42" {
			t.Error("plant detail request did not contain the login cookie and plant ID")
			http.Error(w, "bad plant detail request", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"result":{"plantAllWapper":{"plantData":{"power":245,"energyToday":1.5}}}}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	provider := NewGinlongProvider("fixture", "fixture@example.com", "fixture-password", "42", 10, nil)
	status, err := provider.getSolarStatus(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if status.PowerNow != 245 || status.EnergyToday != 1500 {
		t.Errorf("unexpected solar status: %+v", status)
	}
}

func TestGinlongLoginWithoutSessionCookie(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cpro/login/validateLogin.json" {
			t.Errorf("rejected login sent an unexpected request to %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	provider := NewGinlongProvider("fixture", "fixture@example.com", "fixture-password", "42", 10, nil)
	status, err := provider.getSolarStatus(server.URL)
	if status != nil || err == nil || !strings.Contains(err.Error(), "JSESSIONID (HTTP 401)") {
		t.Errorf("rejected login returned status %+v and error %v", status, err)
	}
}
