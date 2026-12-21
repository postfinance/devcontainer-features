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
	// Check Preconditions
	osInfo := installer.Tools.System.OsInfo()
	if osInfo.IsDebian() {
		if osInfo.MajorVersion() < 13 {
			return fmt.Errorf("unsupported debian version: %s", osInfo.VersionId)
		}
	}

	// Handle the flags
	version := flag.String("version", "latest", "")
	downloadUrl := flag.String("downloadUrl", "", "")
	flag.Parse()

	// Load settings from an external file
	if err := installer.LoadOverrides(); err != nil {
		return err
	}

	// Create and process the feature
	feature := installer.NewFeature("APM", true,
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("APM", *version),
			Repository:    "microsoft/apm",
			DownloadUrl:   *downloadUrl,
			OverrideKey:   "apm-download-url",
			ArchMapping:   map[string]string{installer.AMD64: "x86_64", installer.ARM64: "arm64"},
			AssetName:     "apm-linux-{arch}.tar.gz",
			// Keep the whole archive in /opt/apm to preserve the dependencies.
			// Can be simplified if the release is changed to a single binary.
			InstallDir:      "/opt/apm",
			StripRootFolder: true,
			Binary:          "apm",
		})
	return feature.Process()
}
