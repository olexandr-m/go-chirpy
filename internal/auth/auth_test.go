package auth

import (
	"net/http"
	"testing"
)

func TestGetBearerToken(t *testing.T) {
	type testCase struct {
		headers  http.Header
		expected string
		wantErr  bool
	}

	cases := []testCase{
		{
			headers: http.Header{
				"Authorization": []string{"Bearer valid_token_string"},
			},
			expected: "valid_token_string",
			wantErr:  false,
		},
		{
			headers:  http.Header{},
			expected: "",
			wantErr:  true,
		},
		{
			headers: http.Header{
				"Authorization": []string{"InvalidBearer token_string"},
			},
			expected: "",
			wantErr:  true,
		},
		{
			headers: http.Header{
				"Authorization": []string{"Bearer"},
			},
			expected: "",
			wantErr:  true,
		},
	}

	for _, c := range cases {
		actual, err := GetBearerToken(c.headers)
		if (err != nil) != c.wantErr {
			t.Errorf("GetBearerToken(%v) error = %v; wantErr %v", c.headers, err, c.wantErr)
		}
		if actual != c.expected {
			t.Errorf("GetBearerToken(%v) = %q; want %q", c.headers, actual, c.expected)
		}
	}
}
