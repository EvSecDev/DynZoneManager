package main

import "testing"

func TestParseTSIGFile(t *testing.T) {
	type TestCase struct {
		name           string
		input          string
		expectedOutput TSIGConfig
		expectedErr    bool
	}
	testCases := []TestCase{
		{
			name: "Standard multi-line format",
			input: `key "test" {
	algorithm hmac-sha256;
    secret "dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg==";
};`,
			expectedOutput: TSIGConfig{
				name:      "test",
				algorithm: "hmac-sha256.",
				secret:    "dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg==",
			},
		},
		{
			name: "Partial multi-line",
			input: `key "test.name" {
	algorithm hmac-sha256;secret "dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg=="; };`,
			expectedOutput: TSIGConfig{
				name:      "test.name",
				algorithm: "hmac-sha256.",
				secret:    "dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg==",
			},
		},
		{
			name:  "One line no space",
			input: `key"test"{algorithm hmac-sha512;secret"dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg==";};`,
			expectedOutput: TSIGConfig{
				name:      "test",
				algorithm: "hmac-sha512.",
				secret:    "dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg==",
			},
		},
		{
			name:  "One line spaces",
			input: `key     "test2" {   algorithm hmac-sha256 ;    secret "dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg=="    ; } ;`,
			expectedOutput: TSIGConfig{
				name:      "test2",
				algorithm: "hmac-sha256.",
				secret:    "dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg==",
			},
		},
		{
			name:           "Missing one field",
			input:          `key"test"{algorithm hmac-sha256;};`,
			expectedOutput: TSIGConfig{},
			expectedErr:    true,
		},
		{
			name:  "Duplicate fields",
			input: `key "test" { algorithm hmac-sha512; algorithm hmac-sha256; secret"dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg==";} key "test2";`,
			expectedOutput: TSIGConfig{
				name:      "test",
				algorithm: "hmac-sha512.",
				secret:    "dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg==",
			},
			expectedErr: false,
		},
		{
			name:           "Empty input",
			input:          ``,
			expectedOutput: TSIGConfig{},
			expectedErr:    true,
		},
		{
			name:           "Empty fields",
			input:          `key "" {algorithm ; secret "";};`,
			expectedOutput: TSIGConfig{},
			expectedErr:    true,
		},
		{
			name:           "Unsupported algorithm",
			input:          `key "test" { algorithm hmac-sha1024; secret "dGVzdHRlc3R0ZXN0dGVzdHRlc3R0ZXN0Cg=="; };`,
			expectedOutput: TSIGConfig{},
			expectedErr:    true,
		},
		{
			name:           "Invalid secret characters",
			input:          `key "test" { algorithm hmac-sha512; secret "dG#Vzd%HRlc(*3R0Z}XN0d!GVzdHRlc\n\t3R0ZXN0Cg=="; };`,
			expectedOutput: TSIGConfig{},
			expectedErr:    true,
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			// Call the function under test
			tsigOutput, errOutput := parseTSIGFile(test.input)

			// Validate
			if test.expectedErr && errOutput == nil {
				t.Error("Expected err, but got nil")
			} else if !test.expectedErr && errOutput != nil {
				t.Errorf("Expected no error, but got '%v'", errOutput)
			} else if test.expectedOutput.name != tsigOutput.name {
				t.Errorf("Expected key name '%s' but got '%s'", test.expectedOutput.name, tsigOutput.name)
			} else if test.expectedOutput.algorithm != tsigOutput.algorithm {
				t.Errorf("Expected algorithm '%s' but got '%s'", test.expectedOutput.algorithm, tsigOutput.algorithm)
			} else if test.expectedOutput.secret != tsigOutput.secret {
				t.Errorf("Expected key secret '%s' but got '%s'", test.expectedOutput.secret, tsigOutput.secret)
			}
		})
	}
}
