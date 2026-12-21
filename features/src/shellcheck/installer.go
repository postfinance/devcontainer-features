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
	feature := installer.NewFeature("ShellCheck", true,
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("ShellCheck", *version),
			Repository:    "koalaman/shellcheck",
			DownloadUrl:   *downloadUrl,
			OverrideKey:   "shellcheck-download-url",
			ArchMapping:   map[string]string{installer.AMD64: "x86_64", installer.ARM64: "aarch64"},
			AssetName:     "shellcheck-v{version}.linux.{arch}.tar.xz",
			BinarySource:  "shellcheck-v{version}/shellcheck",
			Binary:        "shellcheck",
		})
	return feature.Process()
}
