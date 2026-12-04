package auth

import "testing"

func TestCheckPasswordHash(t *testing.T) {
	password1 := "correctPassword123!"
	password2 := "anotherPassword456!"
	hash1, _ := HashPassword(password1)
	hash2, _ := HashPassword(password2)

	type testCase struct {
		password string
		hash     string
		wantErr  bool
		expected bool
	}

	cases := []testCase{
		{
			password: password1,
			hash:     hash1,
			wantErr:  false,
			expected: true,
		},
		{
			password: "wrongPassword",
			hash:     hash1,
			wantErr:  false,
			expected: false,
		},
		{
			password: password1,
			hash:     hash2,
			wantErr:  false,
			expected: false,
		},
		{
			password: "",
			hash:     hash1,
			wantErr:  false,
			expected: false,
		},
		{
			password: password1,
			hash:     "invalidhash",
			wantErr:  true,
			expected: false,
		},
	}

	for _, c := range cases {
		actual, err := CheckPasswordHash(c.password, c.hash)
		if (err != nil) != c.wantErr {
			t.Errorf("CheckPasswordHash(%q, %q) error = %v; wantErr %v", c.password, c.hash, err, c.wantErr)
		}
		if actual != c.expected {
			t.Errorf("CheckPasswordHash(%q, %q) = %v; want %v", c.password, c.hash, actual, c.expected)
		}
	}
}
