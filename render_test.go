package main

import "testing"

func TestDiffOutput(t *testing.T) {
	tests := []struct {
		name string
		sub  string
		sup  string
		want string
	}{
		{
			name: "missing key is marked",
			sub:  `{"user":{"name":"alice","email":"alice@example.com"}}`,
			sup:  `{"user":{"name":"alice"}}`,
			want: ` {
   "user": {
-    "email": "alice@example.com",
     "name": "alice"
   }
 }
`,
		},
		{
			name: "duplicate element left without a match is marked",
			sub:  `{"tags":["a","a"]}`,
			sup:  `{"tags":["a"]}`,
			want: ` {
   "tags": [
     "a",
-    "a"
   ]
 }
`,
		},
		{
			name: "unmatched object element is marked whole",
			sub:  `[{"id":1},{"id":2}]`,
			sup:  `[{"id":1}]`,
			want: ` [
   {
     "id": 1
   },
-  {
-    "id": 2
-  }
 ]
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := diffJSON(t, tt.sub, tt.sup); got != tt.want {
				t.Errorf("diff output =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func diffJSON(t *testing.T, sub, sup string) string {
	t.Helper()
	s := decode(t, sub)
	return formatDiff(s, mismatches(s, decode(t, sup)))
}
