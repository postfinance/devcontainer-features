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
	feature := installer.NewFeature("GitHub CLI", false,
		&installer.GitHubReleaseComponent{
			ComponentBase:   installer.NewComponentBase("GitHub CLI", *version),
			Repository:      "cli/cli",
			DownloadUrl:     *downloadUrl,
			OverrideKey:     "github-cli-download-url",
			AssetName:       "gh_{version}_linux_{arch}.tar.gz",
			StripRootFolder: true,
			Binary:          "gh",
			BinarySource:    "bin/gh",
		})
	return feature.Process()
}
