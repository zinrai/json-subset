package main

import "testing"

func TestContains(t *testing.T) {
	tests := []struct {
		name string
		sub  string
		sup  string
		want bool
	}{
		{"object with extra keys contains subset", `{"a":1}`, `{"a":1,"b":2}`, true},
		{"missing key is not contained", `{"a":1,"c":3}`, `{"a":1,"b":2}`, false},
		{"string is compared by equality, not substring", `{"name":"ali"}`, `{"name":"alice"}`, false},
		{"large integers are compared exactly", `{"id":9007199254740993}`, `{"id":9007199254740992}`, false},
		{"numbers are compared by value, not notation", `[1,100,0.5]`, `[1.0,1e2,5E-1]`, true},
		{"array order is ignored", `[2,1]`, `[1,2,3]`, true},
		{"array element not present is not contained", `[1,4]`, `[1,2,3]`, false},
		{"duplicate elements need as many matching elements", `[1,1]`, `[1]`, false},
		{"partially matching elements are paired regardless of order", `[{"a":1},{"a":1,"b":2}]`, `[{"a":1,"b":2},{"a":1}]`, true},
		{"nested object is compared recursively", `{"user":{"name":"alice"}}`, `{"user":{"name":"alice","age":30}}`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containsJSON(t, tt.sub, tt.sup); got != tt.want {
				t.Errorf("contains(%s, %s) = %v, want %v", tt.sub, tt.sup, got, tt.want)
			}
		})
	}
}

func containsJSON(t *testing.T, sub, sup string) bool {
	t.Helper()
	return contains(decode(t, sub), decode(t, sup))
}

func decode(t *testing.T, s string) any {
	t.Helper()
	v, err := decodeJSON([]byte(s))
	if err != nil {
		t.Fatalf("decode %s: %v", s, err)
	}
	return v
}
