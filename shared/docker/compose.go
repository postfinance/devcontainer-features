package docker

import "builder/installer"

// Creates the component to install the Docker Compose CLI plugin.
func NewDockerComposeComponent(version string, downloadUrl string, overrideKey string) *installer.GitHubReleaseComponent {
	return &installer.GitHubReleaseComponent{
		ComponentBase: installer.NewComponentBase("Docker Compose", version),
		Repository:    "docker/compose",
		DownloadUrl:   downloadUrl,
		OverrideKey:   overrideKey,
		ArchMapping:   map[string]string{installer.AMD64: "x86_64", installer.ARM64: "aarch64"},
		AssetName:     "docker-compose-linux-{arch}",
		Binary:        "docker-compose",
		BinDir:        "/usr/local/lib/docker/cli-plugins",
	}
}
