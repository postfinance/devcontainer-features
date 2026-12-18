package main

import (
	"builder/installer"
	"flag"
	"fmt"
	"os"
	"regexp"

	"github.com/roemer/gover"
)

//////////
// Configuration
//////////

// Full Regex versioning, like v3.15.0-rc.2
var semVerRegex *regexp.Regexp = regexp.MustCompile(`^v?(?P<raw>(\d+)\.(\d+)(?:\.(\d+))?(?:-([a-z]+)(?:\.?(\d+))?)?)$`)

// Regex with 2-3 digits like v1.0 or v2.3.4
var threeDigitRegex *regexp.Regexp = regexp.MustCompile(`^v?(?P<raw>(\d+)\.(\d+)(?:\.(\d+))?)$`)

// Kustomize tags are prefixed, like kustomize/v5.4.3
var kustomizeRegex *regexp.Regexp = regexp.MustCompile(`^kustomize/v?(?P<raw>(\d+)\.(\d+)(?:\.(\d+))?)$`)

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
	kubectxVersion := flag.String("kubectxVersion", "latest", "")
	kubensVersion := flag.String("kubensVersion", "latest", "")
	k9sVersion := flag.String("k9sVersion", "none", "")
	helmVersion := flag.String("helmVersion", "none", "")
	kustomizeVersion := flag.String("kustomizeVersion", "none", "")
	kubeconformVersion := flag.String("kubeconformVersion", "none", "")
	kubescoreVersion := flag.String("kubescoreVersion", "none", "")
	downloadUrl := flag.String("downloadUrl", "", "")
	kubectxDownloadUrl := flag.String("kubectxDownloadUrl", "", "")
	kubensDownloadUrl := flag.String("kubensDownloadUrl", "", "")
	k9sDownloadUrl := flag.String("k9sDownloadUrl", "", "")
	helmDownloadUrl := flag.String("helmDownloadUrl", "", "")
	kustomizeDownloadUrl := flag.String("kustomizeDownloadUrl", "", "")
	kubeconformDownloadUrl := flag.String("kubeconformDownloadUrl", "", "")
	kubescoreDownloadUrl := flag.String("kubescoreDownloadUrl", "", "")
	flag.Parse()

	// Load settings from an external file
	if err := installer.LoadOverrides(); err != nil {
		return err
	}

	// Apply override logic for URLs
	installer.HandleOverride(downloadUrl, "https://dl.k8s.io/release", "kubectl-download-url")
	installer.HandleOverride(helmDownloadUrl, "https://get.helm.sh", "kubectl-helm-download-url")

	// Create and process the feature
	feature := installer.NewFeature("kubectl", true,
		&kubectlComponent{
			ComponentBase: installer.NewComponentBase("kubectl", *version),
			DownloadUrl:   *downloadUrl,
		},
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("kubectx", *kubectxVersion),
			Repository:    "ahmetb/kubectx",
			DownloadUrl:   *kubectxDownloadUrl,
			OverrideKey:   "kubectl-kubectx-download-url",
			VersionRegex:  threeDigitRegex,
			ArchMapping:   map[string]string{installer.AMD64: "x86_64", installer.ARM64: "arm64"},
			AssetName:     "kubectx_v{version}_linux_{arch}.tar.gz",
			Binary:        "kubectx",
		},
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("kubens", *kubensVersion),
			Repository:    "ahmetb/kubectx", // Yes, this is the kubectx repo
			DownloadUrl:   *kubensDownloadUrl,
			OverrideKey:   "kubectl-kubens-download-url",
			VersionRegex:  threeDigitRegex,
			ArchMapping:   map[string]string{installer.AMD64: "x86_64", installer.ARM64: "arm64"},
			AssetName:     "kubens_v{version}_linux_{arch}.tar.gz",
			Binary:        "kubens",
		},
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("k9s", *k9sVersion),
			Repository:    "derailed/k9s",
			DownloadUrl:   *k9sDownloadUrl,
			OverrideKey:   "kubectl-k9s-download-url",
			VersionRegex:  threeDigitRegex,
			AssetName:     "k9s_Linux_{arch}.tar.gz",
			Binary:        "k9s",
		},
		&helmComponent{
			ComponentBase: installer.NewComponentBase("helm", *helmVersion),
			DownloadUrl:   *helmDownloadUrl,
		},
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("kustomize", *kustomizeVersion),
			Repository:    "kubernetes-sigs/kustomize",
			DownloadUrl:   *kustomizeDownloadUrl,
			OverrideKey:   "kubectl-kustomize-download-url",
			VersionRegex:  kustomizeRegex,
			ReleaseTag:    "kustomize/v{version}",
			AssetName:     "kustomize_v{version}_linux_{arch}.tar.gz",
			Binary:        "kustomize",
		},
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("kubeconform", *kubeconformVersion),
			Repository:    "yannh/kubeconform",
			DownloadUrl:   *kubeconformDownloadUrl,
			OverrideKey:   "kubectl-kubeconform-download-url",
			VersionRegex:  threeDigitRegex,
			AssetName:     "kubeconform-linux-{arch}.tar.gz",
			Binary:        "kubeconform",
		},
		&installer.GitHubReleaseComponent{
			ComponentBase: installer.NewComponentBase("kubescore", *kubescoreVersion),
			Repository:    "zegl/kube-score",
			DownloadUrl:   *kubescoreDownloadUrl,
			OverrideKey:   "kubectl-kubescore-download-url",
			VersionRegex:  threeDigitRegex,
			AssetName:     "kube-score_{version}_linux_{arch}.tar.gz",
			Binary:        "kube-score",
		},
		&fzfComponent{
			ComponentBase: installer.NewComponentBase("fzf", installer.VERSION_SYSTEM_DEFAULT),
		},
	)
	return feature.Process()
}

//////////
// kubectl
//////////

type kubectlComponent struct {
	*installer.ComponentBase
	DownloadUrl string
}

func (c *kubectlComponent) GetAllVersions() ([]*gover.Version, error) {
	tags, err := installer.Tools.GitHub.GetTags("kubernetes", "kubernetes")
	if err != nil {
		return nil, err
	}
	return installer.Tools.Versioning.ParseVersionsFromList(tags, semVerRegex, true)
}

func (c *kubectlComponent) InstallVersion(version *gover.Version) error {
	// Download
	archPart, err := installer.Tools.System.MapArchitecture(map[string]string{
		installer.AMD64: "amd64",
		installer.ARM64: "arm64",
	})
	if err != nil {
		return err
	}
	downloadUrl := fmt.Sprintf("%s/v%s/bin/linux/%s/kubectl", c.DownloadUrl, version.Raw, archPart)
	fileName := "kubectl"
	if err := installer.Tools.Download.ToFile(downloadUrl, fileName, "kubectl"); err != nil {
		return err
	}
	// Install
	if err := installer.Tools.System.InstallBinaryToUsrLocalBin(fileName, "kubectl"); err != nil {
		return err
	}
	// Cleanup
	if err := os.Remove(fileName); err != nil {
		return err
	}
	return nil
}

//////////
// helm
//////////

type helmComponent struct {
	*installer.ComponentBase
	DownloadUrl string
}

func (c *helmComponent) GetAllVersions() ([]*gover.Version, error) {
	tags, err := installer.Tools.GitHub.GetTags("helm", "helm")
	if err != nil {
		return nil, err
	}
	return installer.Tools.Versioning.ParseVersionsFromList(tags, semVerRegex, true)
}

func (c *helmComponent) InstallVersion(version *gover.Version) error {
	// Download
	archPart, err := installer.Tools.System.MapArchitecture(map[string]string{
		installer.AMD64: "amd64",
		installer.ARM64: "arm64",
	})
	if err != nil {
		return err
	}
	fileName := fmt.Sprintf("helm-v%s-linux-%s.tar.gz", version.Raw, archPart)
	downloadUrl, err := installer.Tools.Http.BuildUrl(c.DownloadUrl, fileName)
	if err != nil {
		return err
	}
	if err := installer.Tools.Download.ToFile(downloadUrl, fileName, "helm"); err != nil {
		return err
	}
	// Extract
	if err := installer.Tools.Compression.ExtractTarGz(fileName, "helm", false); err != nil {
		return err
	}
	// Install
	if err := installer.Tools.System.InstallBinaryToUsrLocalBin(fmt.Sprintf("helm/linux-%s/helm", archPart), "helm"); err != nil {
		return err
	}
	// Cleanup
	if err := os.Remove(fileName); err != nil {
		return err
	}
	if err := os.RemoveAll("helm"); err != nil {
		return err
	}
	return nil
}

//////////
// fzf
//////////

type fzfComponent struct {
	*installer.ComponentBase
}

func (c *fzfComponent) InstallVersion(version *gover.Version) error {
	return installer.Tools.System.InstallPackages("fzf")
}
