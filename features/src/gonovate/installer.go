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
	feature := installer.NewFeature("Gonovate", true,
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("Gonovate", *version),
			Repository:    "roemer/gonovate",
			DownloadUrl:   *downloadUrl,
			OverrideKey:   "gonovate-download-url",
			AssetName:     "gonovate-linux-{version}-{arch}.zip",
			Binary:        "gonovate",
		})
	return feature.Process()
}
