package main

import (
	"builder/installer"
	"flag"
	"fmt"
	"os"
)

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
	flag.Parse()

	// Load settings from an external file
	if err := installer.LoadOverrides(); err != nil {
		return err
	}

	// Create and process the feature
	feature := installer.NewFeature("GoReleaser", true,
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("GoReleaser", *version),
			Repository:    "goreleaser/goreleaser",
			DownloadUrl:   *downloadUrl,
			OverrideKey:   "goreleaser-download-url",
			ArchMapping:   map[string]string{installer.AMD64: "x86_64", installer.ARM64: "arm64"},
			AssetName:     "goreleaser_Linux_{arch}.tar.gz",
			// The PATH is extended in the devcontainer-feature.json
			InstallDir: "/usr/local/goreleaser",
		})
	return feature.Process()
}
