package models

import (
	"encoding/json"
	"testing"
)

func TestMilliExact(t *testing.T) {
	for _, test := range []struct {
		json string
		want Milli
	}{{"0.001", 1}, {"0.1", 100}, {"1.234", 1234}, {"1.000", 1000}, {"1000000000", 1000000000000}} {
		t.Run(test.json, func(t *testing.T) {
			var got Milli
			if err := json.Unmarshal([]byte(test.json), &got); err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("got %d want %d", got, test.want)
			}
		})
	}
}
func TestMilliRejectsInvalid(t *testing.T) {
	for _, input := range []string{"0", "-1", "0.0001", "1e2", "1000000000.001", "10000000000", "null", "\"1\"", "{}", "true", "1.2345"} {
		t.Run(input, func(t *testing.T) {
			var got Milli
			if err := json.Unmarshal([]byte(input), &got); err == nil {
				t.Fatalf("accepted %s", input)
			}
		})
	}
}
