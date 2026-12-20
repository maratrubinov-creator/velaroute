package main

import (
	"strings"
	"testing"
)

func TestExitDisplay(t *testing.T) {
	good := `{"success":true,"ip":"203.0.113.7","country":"Латвия","country_code":"LV","connection":{"isp":"Example"}}`
	if !strings.Contains(describeExit([]byte(good)), "🇱🇻 Латвия (LV)  ·  Example") {
		t.Fatal("display")
	}
	for _, s := range []string{"{}", strings.Replace(good, "true", "false", 1), strings.Replace(good, "LV", "X1", 1), strings.Replace(good, "203.0.113.7", "127.0.0.1", 1)} {
		if describeExit([]byte(s)) != "" {
			t.Fatal("invalid exit")
		}
	}
	if exitInfo(resolver{}, nil) != "" {
		t.Fatal("missing tunnel")
	}
}
