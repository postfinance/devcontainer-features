package installer

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/roemer/gover"
)

// Default regex for GitHub tags in the form of v1.2.3.
var GitHubDefaultVersionRegex = regexp.MustCompile(`^v(?P<raw>(\d+)\.(\d+)\.(\d+))$`)

// Generic component that installs assets from GitHub releases.
//
// The following placeholders can be used in ReleaseTag, AssetName, AlpineAssetName and BinarySource:
//   - {version}: the raw version (e.g. 1.2.3)
//   - {arch}: the architecture according to ArchMapping
type GitHubReleaseComponent struct {
	*ComponentBase
	// GitHub repository in the form "owner/repo".
	Repository string
	// Explicit download URL (e.g. from the feature options). If empty, it is resolved
	// with HandleGitHubOverride using the Repository and the OverrideKey.
	DownloadUrl string
	// Key of the override for the download URL (e.g. "github-cli-download-url").
	OverrideKey string
	// Regex to parse the versions from the tags. Defaults to GitHubDefaultVersionRegex.
	VersionRegex *regexp.Regexp
	// Name of the release tag. Defaults to "v{version}".
	ReleaseTag string
	// Mapping from the architecture (AMD64/ARM64) to the value used in the asset name.
	// Defaults to the plain architecture names.
	ArchMapping map[string]string
	// Name of the asset to download.
	AssetName string
	// Optional name of the asset to download on Alpine (musl).
	AlpineAssetName string
	// Strip the root folder of the archive when extracting.
	StripRootFolder bool
	// If set, the whole archive is extracted into this directory (replacing existing content)
	// and the binary is symlinked instead of copied.
	InstallDir string
	// Name of the installed binary. Required if the asset itself is the binary.
	// Can be empty if InstallDir is used and no binary should be linked.
	Binary string
	// Path of the binary inside the extracted archive. Defaults to Binary.
	BinarySource string
	// Directory where the binary is installed to. Defaults to /usr/local/bin.
	BinDir string
	// Optional hook that is executed after the installation.
	PostInstall func(version *gover.Version) error
}

// GetAllVersions retrieves all versions of the GitHub release based on the tags.
func (c *GitHubReleaseComponent) GetAllVersions() ([]*gover.Version, error) {
	owner, repo, ok := strings.Cut(c.Repository, "/")
	if !ok || owner == "" || repo == "" {
		return nil, fmt.Errorf("invalid repository '%s', expected 'owner/repo'", c.Repository)
	}
	tags, err := Tools.GitHub.GetTags(owner, repo)
	if err != nil {
		return nil, err
	}
	versionRegex := c.VersionRegex
	if versionRegex == nil {
		versionRegex = GitHubDefaultVersionRegex
	}
	return Tools.Versioning.ParseVersionsFromList(tags, versionRegex, true)
}

// InstallVersion installs the specified version of the GitHub release.
func (c *GitHubReleaseComponent) InstallVersion(version *gover.Version) error {
	// Preparations
	archMapping := c.ArchMapping
	if archMapping == nil {
		archMapping = map[string]string{AMD64: AMD64, ARM64: ARM64}
	}
	archPart, err := Tools.System.MapArchitecture(archMapping)
	if err != nil {
		return err
	}
	replacer := strings.NewReplacer("{version}", version.Raw, "{arch}", archPart)

	// Download the asset
	assetName := c.AssetName
	if c.AlpineAssetName != "" && Tools.System.OsInfo().IsAlpine() {
		assetName = c.AlpineAssetName
	}
	assetName = replacer.Replace(assetName)
	releaseTag := c.ReleaseTag
	if releaseTag == "" {
		releaseTag = "v{version}"
	}
	baseUrl := c.DownloadUrl
	HandleGitHubOverride(&baseUrl, c.Repository, c.OverrideKey)
	downloadUrl, err := Tools.Http.BuildUrl(baseUrl, replacer.Replace(releaseTag), assetName)
	if err != nil {
		return err
	}
	tempDir, err := os.MkdirTemp("", "github-release-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)
	assetPath := filepath.Join(tempDir, assetName)
	if err := Tools.Download.ToFile(downloadUrl, assetPath, c.GetName()); err != nil {
		return err
	}

	binDir := c.BinDir
	if binDir == "" {
		binDir = "/usr/local/bin"
	}

	if !Tools.Compression.IsArchive(assetName) {
		// The asset is the binary itself
		if c.Binary == "" {
			return fmt.Errorf("asset '%s' is not an archive, a binary name must be defined", assetName)
		}
		if err := Tools.System.InstallBinaryToDir(assetPath, binDir, c.Binary); err != nil {
			return err
		}
	} else {
		// Extract the archive
		extractDir := filepath.Join(tempDir, "extracted")
		if c.InstallDir != "" {
			extractDir = c.InstallDir
			if err := os.RemoveAll(extractDir); err != nil {
				return err
			}
		}
		if err := Tools.Compression.Extract(assetPath, extractDir, c.StripRootFolder); err != nil {
			return err
		}
		// Install the binary
		if c.Binary != "" {
			source := c.BinarySource
			if source == "" {
				source = c.Binary
			}
			sourcePath := filepath.Join(extractDir, replacer.Replace(source))
			if c.InstallDir != "" {
				if err := os.MkdirAll(binDir, 0755); err != nil {
					return err
				}
				if err := Tools.FileSystem.CreateSymLink(sourcePath, filepath.Join(binDir, c.Binary), false); err != nil {
					return err
				}
			} else if err := Tools.System.InstallBinaryToDir(sourcePath, binDir, c.Binary); err != nil {
				return err
			}
		}
	}

	if c.PostInstall != nil {
		return c.PostInstall(version)
	}
	return nil
}
