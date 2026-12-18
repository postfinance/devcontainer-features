package main

import (
	"builder/installer"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/roemer/gover"
)

//////////
// Configuration
//////////

var versionRegexp *regexp.Regexp = regexp.MustCompile(`(?m:)^go(?P<raw>(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:([a-z]+)(\d+)?)?)$`)

var golangciLintVersionRegexp *regexp.Regexp = regexp.MustCompile(`^v(?P<raw>(\d+)\.(\d+)\.(\d+))$`)

//////////
// Main
//////////

func main() {
	if err := runMain(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func runMain() error {
	// Handle the flags
	version := flag.String("version", "latest", "")
	downloadUrl := flag.String("downloadUrl", "", "")
	latestUrl := flag.String("latestUrl", "", "")
	versionsUrl := flag.String("versionsUrl", "", "")
	golangciLintVersion := flag.String("golangciLintVersion", "none", "")
	golangciLintDownloadUrl := flag.String("golangciLintDownloadUrl", "", "")
	flag.Parse()

	// Load settings from an external file
	if err := installer.LoadOverrides(); err != nil {
		return err
	}

	installer.HandleOverride(downloadUrl, "https://dl.google.com/go", "go-download-url")
	installer.HandleOverride(latestUrl, "https://go.dev/VERSION?m=text", "go-latest-url")
	installer.HandleOverride(versionsUrl, "https://go.dev/dl/?mode=json&include=all", "go-versions-url")

	// Create and process the feature
	feature := installer.NewFeature("Go", true,
		&goComponent{
			ComponentBase: installer.NewComponentBase("Go", *version),
			DownloadUrl:   *downloadUrl,
			LatestUrl:     *latestUrl,
			VersionsUrl:   *versionsUrl,
		},
		&installer.GitHubReleaseComponent{
			ComponentBase:   installer.NewComponentBase("golangci-lint", *golangciLintVersion),
			Repository:      "golangci/golangci-lint",
			DownloadUrl:     *golangciLintDownloadUrl,
			OverrideKey:     "go-golangci-lint-download-url",
			AssetName:       "golangci-lint-{version}-linux-{arch}.tar.gz",
			StripRootFolder: true,
			Binary:          "golangci-lint",
		})
	return feature.Process()
}

//////////
// Implementation
//////////

type goComponent struct {
	*installer.ComponentBase
	DownloadUrl string
	LatestUrl   string
	VersionsUrl string
}

func (c *goComponent) GetLatestVersion() (*gover.Version, error) {
	versionFileContent, err := installer.Tools.Download.AsString(c.LatestUrl)
	if err != nil {
		return nil, err
	}
	// Only use the first line
	lines := strings.Split(strings.ReplaceAll(versionFileContent, "\r\n", "\n"), "\n")
	if len(lines) == 0 {
		return nil, fmt.Errorf("no version found in go latest")
	}
	version, err := gover.ParseVersionFromRegex(lines[0], versionRegexp)
	if err != nil {
		return nil, err
	}
	return version, err
}

func (c *goComponent) GetAllVersions() ([]*gover.Version, error) {
	versionFileContent, err := installer.Tools.Download.AsBytes(c.VersionsUrl)
	if err != nil {
		return nil, err
	}
	var jsonData []map[string]any
	if err := json.Unmarshal(versionFileContent, &jsonData); err != nil {
		return nil, err
	}
	versions := []*gover.Version{}
	for _, entry := range jsonData {
		versionString := entry["version"].(string)
		version, err := gover.ParseVersionFromRegex(versionString, versionRegexp)
		if err != nil {
			return nil, err
		}
		versions = append(versions, version)
	}

	return versions, nil
}

func (c *goComponent) InstallVersion(version *gover.Version) error {
	// Download the file
	archPart, err := installer.Tools.System.MapArchitecture(map[string]string{
		installer.AMD64: "amd64",
		installer.ARM64: "arm64",
	})
	if err != nil {
		return err
	}
	fileName := fmt.Sprintf("go%s.linux-%s.tar.gz", version.Raw, archPart)
	downloadUrl, err := installer.Tools.Http.BuildUrl(c.DownloadUrl, fileName)
	if err != nil {
		return err
	}
	if err := installer.Tools.Download.ToFile(downloadUrl, fileName, "Go"); err != nil {
		return err
	}
	// Extract it
	if err := installer.Tools.Compression.ExtractTarGz(fileName, "/usr/local", false); err != nil {
		return err
	}
	// Cleanup
	if err := os.Remove(fileName); err != nil {
		return err
	}
	return nil
}

//////////
// golangci-lint
//////////

type golangciLintComponent struct {
	*installer.ComponentBase
	DownloadUrl string
}

func (c *golangciLintComponent) GetAllVersions() ([]*gover.Version, error) {
	tags, err := installer.Tools.GitHub.GetTags("golangci", "golangci-lint")
	if err != nil {
		return nil, err
	}
	return installer.Tools.Versioning.ParseVersionsFromList(tags, golangciLintVersionRegexp, true)
}

func (c *golangciLintComponent) InstallVersion(version *gover.Version) error {
	// Download
	archPart, err := installer.Tools.System.MapArchitecture(map[string]string{
		installer.AMD64: "amd64",
		installer.ARM64: "arm64",
	})
	if err != nil {
		return err
	}
	fileName := fmt.Sprintf("golangci-lint-%s-linux-%s.tar.gz", version.Raw, archPart)
	downloadUrl, err := installer.Tools.Http.BuildUrl(c.DownloadUrl, "v"+version.Raw, fileName)
	if err != nil {
		return err
	}
	if err := installer.Tools.Download.ToFile(downloadUrl, fileName, "golangci-lint"); err != nil {
		return err
	}
	// Extract
	if err := installer.Tools.Compression.ExtractTarGz(fileName, "golangci-lint", true); err != nil {
		return err
	}
	// Install
	if err := installer.Tools.System.InstallBinaryToUsrLocalBin("golangci-lint/golangci-lint", "golangci-lint"); err != nil {
		return err
	}
	// Cleanup
	if err := os.Remove(fileName); err != nil {
		return err
	}
	if err := os.RemoveAll("golangci-lint"); err != nil {
		return err
	}
	return nil
}
