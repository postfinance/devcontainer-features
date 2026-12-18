package main

import (
	"builder/installer"
	"flag"
	"fmt"
	"os"

	"github.com/roemer/goext"
	"github.com/roemer/gover"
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
	feature := installer.NewFeature("Git LFS", false,
		&installer.GitHubReleaseComponent{
			ComponentBase:   installer.NewComponentBase("Git LFS", *version),
			Repository:      "git-lfs/git-lfs",
			DownloadUrl:     *downloadUrl,
			OverrideKey:     "git-lfs-download-url",
			AssetName:       "git-lfs-linux-{arch}-v{version}.tar.gz",
			StripRootFolder: true,
			Binary:          "git-lfs",
			PostInstall: func(version *gover.Version) error {
				return goext.CmdRunners.Console.Run("git", "lfs", "install")
			},
		},
	)
	return feature.Process()
}
