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
	feature := installer.NewFeature("opencode", false,
		&installer.GitHubReleaseComponent{
			ComponentBase:   installer.NewComponentBase("opencode", *version),
			Repository:      "anomalyco/opencode",
			DownloadUrl:     *downloadUrl,
			OverrideKey:     "opencode-download-url",
			ArchMapping:     map[string]string{installer.AMD64: "x64", installer.ARM64: "arm64"},
			AssetName:       "opencode-linux-{arch}.tar.gz",
			AlpineAssetName: "opencode-linux-{arch}-musl.tar.gz",
			Binary:          "opencode",
		})
	return feature.Process()
}
