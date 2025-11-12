package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/uzumaki-inc/stay_or_go/utils"
)

type JSParser struct{}

type PackageJSON struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

type NPMRepository struct {
	Repository interface{} `json:"repository"`
}

type NPMRepositoryObject struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

// Parse メソッド
func (p JSParser) Parse(filePath string) ([]LibInfo, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFiledToOpenFile, err)
	}
	defer file.Close()

	bodyBytes, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFailedToReadFile, err)
	}

	var packageJSON PackageJSON

	err = json.Unmarshal(bodyBytes, &packageJSON)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFailedToUnmarshalJSON, err)
	}

	var libs []LibInfo

	// Parse dependencies
	for name := range packageJSON.Dependencies {
		lib := NewLibInfo(name)
		libs = append(libs, lib)
	}

	// Parse devDependencies
	for name := range packageJSON.DevDependencies {
		lib := NewLibInfo(name)
		libs = append(libs, lib)
	}

	return libs, nil
}

func (p JSParser) GetRepositoryURL(libInfoList []LibInfo) []LibInfo {
	client := &http.Client{}

	for i := range libInfoList {
		libInfo := &libInfoList[i]
		name := libInfo.Name

		if libInfo.Skip {
			continue
		}

		repoURL, err := p.getGitHubRepositoryURL(client, name)
		if err != nil {
			libInfo.Skip = true
			libInfo.SkipReason = "Does not support libraries hosted outside of Github"

			utils.StdErrorPrintln("%s does not support libraries hosted outside of Github: %s", name, err)

			continue
		}

		libInfo.RepositoryURL = repoURL
	}

	return libInfoList
}

func (p JSParser) getGitHubRepositoryURL(client *http.Client, name string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeOutSec*time.Second)
	defer cancel()

	baseURL := "https://registry.npmjs.org/"
	repoURL := baseURL + name
	utils.DebugPrintln("Fetching: " + repoURL)

	parsedURL, err := url.Parse(repoURL)
	if err != nil {
		return "", ErrFailedToGetRepository
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedURL.String(), nil)
	if err != nil {
		return "", ErrFailedToGetRepository
	}

	response, err := client.Do(req)
	if err != nil {
		return "", ErrFailedToGetRepository
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", ErrNotAGitHubRepository
	}

	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return "", ErrFailedToReadResponseBody
	}

	var repo NPMRepository

	err = json.Unmarshal(bodyBytes, &repo)
	if err != nil {
		return "", ErrFailedToUnmarshalJSON
	}

	repoURLFromNPM, err := p.extractRepositoryURL(repo.Repository)
	if err != nil {
		return "", err
	}

	if repoURLFromNPM == "" || !strings.Contains(repoURLFromNPM, "github.com") {
		return "", ErrNotAGitHubRepository
	}

	return repoURLFromNPM, nil
}

func (p JSParser) extractRepositoryURL(repository interface{}) (string, error) {
	if repository == nil {
		return "", ErrNotAGitHubRepository
	}

	// repository can be a string or an object
	switch repo := repository.(type) {
	case string:
		return p.normalizeGitHubURL(repo), nil
	case map[string]interface{}:
		if urlValue, ok := repo["url"].(string); ok {
			return p.normalizeGitHubURL(urlValue), nil
		}

		return "", ErrNotAGitHubRepository
	default:
		return "", ErrNotAGitHubRepository
	}
}

func (p JSParser) normalizeGitHubURL(rawURL string) string {
	// Remove git+https:// prefix
	rawURL = strings.TrimPrefix(rawURL, "git+")
	// Remove git:// prefix and replace with https://
	rawURL = strings.Replace(rawURL, "git://", "https://", 1)
	// Remove .git suffix
	rawURL = strings.TrimSuffix(rawURL, ".git")
	// Remove git@ prefix and convert to https://
	if strings.HasPrefix(rawURL, "git@github.com:") {
		rawURL = strings.Replace(rawURL, "git@github.com:", "https://github.com/", 1)
	}

	return rawURL
}
