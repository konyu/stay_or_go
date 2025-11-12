package parser_test

import (
	"os"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"

	"github.com/uzumaki-inc/stay_or_go/parser"
)

func TestJSParser_Parse(t *testing.T) {
	t.Parallel()
	// Create a temporary file for testing
	content := `{
  "name": "test-project",
  "version": "1.0.0",
  "dependencies": {
    "react": "^18.2.0",
    "express": "^4.18.2"
  },
  "devDependencies": {
    "jest": "^29.5.0"
  }
}`

	tempFile, err := os.CreateTemp(t.TempDir(), "package-*.json")
	if err != nil {
		t.Fatal(err)
	}

	defer tempFile.Close()
	defer os.Remove(tempFile.Name())

	// Write content to the file
	_, err = tempFile.WriteString(content)
	if err != nil {
		t.Fatal(err)
	}

	// Parse the file using JSParser
	p := parser.JSParser{}

	libInfoList, err := p.Parse(tempFile.Name())
	if err != nil {
		t.Fatal(err)
	}

	// Assertions
	assert.Len(t, libInfoList, 3)

	// Check if all expected packages are present
	names := make(map[string]bool)
	for _, lib := range libInfoList {
		names[lib.Name] = true
	}

	assert.True(t, names["react"])
	assert.True(t, names["express"])
	assert.True(t, names["jest"])
}

//nolint:paralleltest // Uses httpmock which doesn't support parallel tests
func TestJSParser_GetRepositoryURL(t *testing.T) {
	// Mock HTTP requests for npm registry API
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	// Setup mock responses
	httpmock.RegisterResponder("GET", "https://registry.npmjs.org/react",
		httpmock.NewStringResponder(200, `{"repository": {"type": "git", "url": "https://github.com/facebook/react.git"}}`))

	httpmock.RegisterResponder("GET", "https://registry.npmjs.org/express",
		httpmock.NewStringResponder(200, `{"repository": "https://github.com/expressjs/express.git"}`))

	httpmock.RegisterResponder("GET", "https://registry.npmjs.org/lodash",
		httpmock.NewStringResponder(200, `{"repository": ""}`))

	// Create initial LibInfo list
	libInfoList := []parser.LibInfo{
		{Name: "react"},
		{Name: "express"},
		{Name: "lodash"},
	}

	// Run GetRepositoryURL method
	p := parser.JSParser{}
	updatedLibInfoList := p.GetRepositoryURL(libInfoList)

	// Assertions
	assert.Equal(t, "https://github.com/facebook/react", updatedLibInfoList[0].RepositoryURL)
	assert.Equal(t, "https://github.com/expressjs/express", updatedLibInfoList[1].RepositoryURL)
	assert.Empty(t, updatedLibInfoList[2].RepositoryURL)
	assert.True(t, updatedLibInfoList[2].Skip)
	assert.Equal(t, "Does not support libraries hosted outside of Github", updatedLibInfoList[2].SkipReason)
}
