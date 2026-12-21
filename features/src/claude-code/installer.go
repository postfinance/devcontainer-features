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
	feature := installer.NewFeature("claude-code", false,
		&installer.GitHubReleaseComponent{
			ComponentBase:   installer.NewComponentBase("claude-code", *version),
			Repository:      "anthropics/claude-code",
			DownloadUrl:     *downloadUrl,
			OverrideKey:     "claude-code-download-url",
			ArchMapping:     map[string]string{installer.AMD64: "x64", installer.ARM64: "arm64"},
			AssetName:       "claude-linux-{arch}.tar.gz",
			AlpineAssetName: "claude-linux-{arch}-musl.tar.gz",
			Binary:          "claude",
		})
	return feature.Process()
}
