package docker

import "builder/installer"

// Creates the component to install the Docker buildx CLI plugin.
func NewDockerBuildxComponent(version string, downloadUrl string, overrideKey string) *installer.GitHubReleaseComponent {
	return &installer.GitHubReleaseComponent{
		ComponentBase: installer.NewComponentBase("Docker buildx", version),
		Repository:    "docker/buildx",
		DownloadUrl:   downloadUrl,
		OverrideKey:   overrideKey,
		AssetName:     "buildx-v{version}.linux-{arch}",
		Binary:        "docker-buildx",
		BinDir:        "/usr/local/lib/docker/cli-plugins",
	}
}
