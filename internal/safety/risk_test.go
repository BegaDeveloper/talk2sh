package safety

import "testing"

func TestIsRiskyCommand(t *testing.T) {
	testCases := []struct {
		name     string
		command  string
		expected bool
	}{
		{name: "safe command", command: "ls -la", expected: false},
		{name: "rm file", command: "rm -f hello.txt", expected: true},
		{name: "rm directory", command: "rm -rf build", expected: true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(test *testing.T) {
			actual := IsRiskyCommand(testCase.command)
			if actual != testCase.expected {
				test.Fatalf("expected %v, got %v", testCase.expected, actual)
			}
		})
	}
}
