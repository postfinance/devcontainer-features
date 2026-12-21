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
	feature := installer.NewFeature("shfmt", true,
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("shfmt", *version),
			Repository:    "mvdan/sh",
			DownloadUrl:   *downloadUrl,
			OverrideKey:   "shfmt-download-url",
			AssetName:     "shfmt_v{version}_linux_{arch}",
			Binary:        "shfmt",
		})
	return feature.Process()
}
