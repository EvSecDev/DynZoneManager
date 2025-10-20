// DZM
package main

import "testing"

func TestNormalizeFQDN(t *testing.T) {
	type TestCase struct {
		name           string
		input          string
		expectedOutput string
		expectedErr    bool
	}
	testCases := []TestCase{
		{
			name:           "top level",
			input:          "com.",
			expectedOutput: "com.",
			expectedErr:    false,
		},
		{
			name:           "standard long",
			input:          "service.subdomain.mydomain.com",
			expectedOutput: "service.subdomain.mydomain.com.",
			expectedErr:    false,
		},
		{
			name:           "dash in name",
			input:          "domain-site.",
			expectedOutput: "domain-site.",
			expectedErr:    false,
		},
		{
			name:           "invalid character 1",
			input:          "domain!.com",
			expectedOutput: "",
			expectedErr:    true,
		},
		{
			name:           "starts with dot",
			input:          ".site.net.",
			expectedOutput: "",
			expectedErr:    true,
		},
		{
			name:           "no end dot",
			input:          "mysite.com",
			expectedOutput: "mysite.com.",
			expectedErr:    false,
		},
		{
			name:           "invalid character 2",
			input:          "my+site.net",
			expectedOutput: "",
			expectedErr:    true,
		},
		{
			name:           "empty input",
			input:          "",
			expectedOutput: "",
			expectedErr:    true,
		},
		{
			name:           "too short",
			input:          ".",
			expectedOutput: "",
			expectedErr:    true,
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			output, err := normalizeFQDN(test.input)

			if err != nil && !test.expectedErr {
				t.Errorf("expected no error but got error %v", err)
			} else if err == nil && test.expectedErr {
				t.Errorf("expected error but got nil for error")
			} else if test.expectedOutput != output {
				t.Errorf("expected output '%s' but got output '%s'", test.expectedOutput, output)
			}
		})
	}
}
