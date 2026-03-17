package app

import "testing"

func TestIsDeterministicDomainInput(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected bool
	}{
		{name: "git command", input: "show me commit history", expected: true},
		{name: "project task", input: "build this project", expected: true},
		{name: "filesystem task", input: "create file notes.txt", expected: true},
		{name: "general question", input: "what is the weather today", expected: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(test *testing.T) {
			actual := isDeterministicDomainInput(testCase.input)
			if actual != testCase.expected {
				test.Fatalf("expected %v, got %v", testCase.expected, actual)
			}
		})
	}
}
