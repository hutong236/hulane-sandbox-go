package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthz(t *testing.T) {
	server := httptest.NewServer(NewMux(NewStore()))
	defer server.Close()

	resp, err := http.Get(server.URL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status = %q, want ok", body["status"])
	}
}

func TestItemsRoundTrip(t *testing.T) {
	server := httptest.NewServer(NewMux(NewStore()))
	defer server.Close()

	resp, err := http.Post(server.URL+"/api/items", "application/json", bytes.NewBufferString(`{"name":"第一件"}`))
	if err != nil {
		t.Fatalf("POST /api/items: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", resp.StatusCode)
	}
	var created Item
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	resp.Body.Close()
	if created.ID != 1 || created.Name != "第一件" {
		t.Fatalf("created = %+v, want {ID:1 Name:第一件}", created)
	}

	listResp, err := http.Get(server.URL + "/api/items")
	if err != nil {
		t.Fatalf("GET /api/items: %v", err)
	}
	defer listResp.Body.Close()
	var list struct {
		Items []Item `json:"items"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Items) != 1 || list.Items[0] != created {
		t.Fatalf("list = %+v, want one item %+v", list.Items, created)
	}
}

func TestBlankNameRejected(t *testing.T) {
	server := httptest.NewServer(NewMux(NewStore()))
	defer server.Close()

	resp, err := http.Post(server.URL+"/api/items", "application/json", bytes.NewBufferString(`{"name":"   "}`))
	if err != nil {
		t.Fatalf("POST /api/items: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["error"] != "name is required" {
		t.Fatalf("error = %q, want name is required", body["error"])
	}
}

func TestUnknownRoute(t *testing.T) {
	server := httptest.NewServer(NewMux(NewStore()))
	defer server.Close()

	resp, err := http.Get(server.URL + "/nope")
	if err != nil {
		t.Fatalf("GET /nope: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}
