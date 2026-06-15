package domain

import (
	"encoding/json"
	"testing"
)

func TestJSONMapValue(t *testing.T) {
	emptyValue, err := (JSONMap)(nil).Value()
	if err != nil {
		t.Fatalf("nil value returned error: %v", err)
	}
	if string(emptyValue.([]byte)) != "{}" {
		t.Fatalf("expected empty JSON object, got %s", emptyValue)
	}

	value, err := (JSONMap{"action": "deposit", "amount": "10.00"}).Value()
	if err != nil {
		t.Fatalf("map value returned error: %v", err)
	}

	var decoded map[string]string
	if err := json.Unmarshal(value.([]byte), &decoded); err != nil {
		t.Fatalf("decode JSONMap value: %v", err)
	}
	if decoded["action"] != "deposit" || decoded["amount"] != "10.00" {
		t.Fatalf("unexpected JSONMap value: %+v", decoded)
	}
}

func TestJSONMapScan(t *testing.T) {
	var fromBytes JSONMap
	if err := fromBytes.Scan([]byte(`{"entity":"ACCOUNT"}`)); err != nil {
		t.Fatalf("scan bytes: %v", err)
	}
	if fromBytes["entity"] != "ACCOUNT" {
		t.Fatalf("unexpected bytes scan result: %+v", fromBytes)
	}

	var fromString JSONMap
	if err := fromString.Scan(`{"decision":"REVIEW"}`); err != nil {
		t.Fatalf("scan string: %v", err)
	}
	if fromString["decision"] != "REVIEW" {
		t.Fatalf("unexpected string scan result: %+v", fromString)
	}

	var fromNil JSONMap
	if err := fromNil.Scan(nil); err != nil {
		t.Fatalf("scan nil: %v", err)
	}
	if len(fromNil) != 0 {
		t.Fatalf("expected nil scan to produce empty map, got %+v", fromNil)
	}

	var invalid JSONMap
	if err := invalid.Scan(123); err == nil {
		t.Fatal("expected unsupported scan value to fail")
	}
}
