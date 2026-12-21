package main

import (
	"builder/installer"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/roemer/goext"
	"github.com/roemer/gotaskr"
	"github.com/roemer/gotaskr/gttools"
	"github.com/roemer/gotaskr/log"
)

////////////////////////////////////////////////////////////
// Main
////////////////////////////////////////////////////////////

func main() {
	os.Exit(gotaskr.Execute())
}

////////////////////////////////////////////////////////////
// Initialize Tasks
////////////////////////////////////////////////////////////

func init() {
	gotaskr.Task("Update-Readme-Files", func() error {
		featureList, err := getFeatures()
		if err != nil {
			return err
		}
		for _, feature := range featureList {
			if err := BuildReadmeForFeature(fmt.Sprintf("features/src/%s", feature)); err != nil {
				return err
			}
		}
		return nil
	})

	gotaskr.Task("Update-Readme-Main", func() error {
		// Read file and split by newlines
		content, err := os.ReadFile("README.md")
		if err != nil {
			return err
		}
		lines := strings.Split(string(content), "\n")

		isInTable := false
		outputLines := []string{}
		for _, line := range lines {
			if isInTable {
				if strings.HasPrefix(line, "| [") {
					continue
				}
				if line == "" {
					isInTable = false
					featureList, err := getFeatures()
					if err != nil {
						return err
					}
					for _, feature := range featureList {
						jsonData, err := ParseFeatureJson(filepath.Join("features", "src", feature))
						if err != nil {
							return err
						}
						outputLines = append(outputLines, fmt.Sprintf("| [%s](./features/src/%s/README.md) | %s |", feature, feature, jsonData.Description))
					}
				}
			}
			if line == "| Name | Description |" {
				isInTable = true
			}
			outputLines = append(outputLines, line)
		}
		return os.WriteFile("README.md", []byte(strings.Join(outputLines, "\n")), os.ModePerm)
	})

	////////// publish features
	gotaskr.Task("Features:Publish", func() error { return publishFeatures() })

	////////// apm
	gotaskr.Task("Feature:apm:Package", func() error { return packageFeature("apm") })
	gotaskr.Task("Feature:apm:Test", func() error { return testFeature("apm") })

	////////// aws-cli
	gotaskr.Task("Feature:aws-cli:Package", func() error { return packageFeature("aws-cli") })
	gotaskr.Task("Feature:aws-cli:Test", func() error { return testFeature("aws-cli") })

	////////// browsers
	gotaskr.Task("Feature:browsers:Package", func() error { return packageFeature("browsers") })
	gotaskr.Task("Feature:browsers:Test", func() error { return testFeature("browsers") })

	////////// claude-code
	gotaskr.Task("Feature:claude-code:Package", func() error { return packageFeature("claude-code") })
	gotaskr.Task("Feature:claude-code:Test", func() error { return testFeature("claude-code") })

	////////// build-essential
	gotaskr.Task("Feature:build-essential:Package", func() error { return packageFeature("build-essential") })
	gotaskr.Task("Feature:build-essential:Test", func() error { return testFeature("build-essential") })

	////////// cypress-deps
	gotaskr.Task("Feature:cypress-deps:Package", func() error { return packageFeature("cypress-deps") })
	gotaskr.Task("Feature:cypress-deps:Test", func() error { return testFeature("cypress-deps") })

	////////// docker-in
	gotaskr.Task("Feature:docker-in:Package", func() error { return packageFeature("docker-in") })
	gotaskr.Task("Feature:docker-in:Test", func() error { return testFeature("docker-in") })

	////////// docker-out
	gotaskr.Task("Feature:docker-out:Package", func() error { return packageFeature("docker-out") })
	gotaskr.Task("Feature:docker-out:Test", func() error { return testFeature("docker-out") })

	////////// dotnet
	gotaskr.Task("Feature:dotnet:Package", func() error { return packageFeature("dotnet") })
	gotaskr.Task("Feature:dotnet:Test", func() error { return testFeature("dotnet") })

	////////// eclipse-deps
	gotaskr.Task("Feature:eclipse-deps:Package", func() error { return packageFeature("eclipse-deps") })
	gotaskr.Task("Feature:eclipse-deps:Test", func() error { return testFeature("eclipse-deps") })

	////////// git-lfs
	gotaskr.Task("Feature:git-lfs:Package", func() error { return packageFeature("git-lfs") })
	gotaskr.Task("Feature:git-lfs:Test", func() error { return testFeature("git-lfs") })

	////////// github-cli
	gotaskr.Task("Feature:github-cli:Package", func() error { return packageFeature("github-cli") })
	gotaskr.Task("Feature:github-cli:Test", func() error { return testFeature("github-cli") })

	////////// github-copilot-cli
	gotaskr.Task("Feature:github-copilot-cli:Package", func() error { return packageFeature("github-copilot-cli") })
	gotaskr.Task("Feature:github-copilot-cli:Test", func() error { return testFeature("github-copilot-cli") })

	////////// gitlab-cli
	gotaskr.Task("Feature:gitlab-cli:Package", func() error { return packageFeature("gitlab-cli") })
	gotaskr.Task("Feature:gitlab-cli:Test", func() error { return testFeature("gitlab-cli") })

	////////// go
	gotaskr.Task("Feature:go:Package", func() error { return packageFeature("go") })
	gotaskr.Task("Feature:go:Test", func() error { return testFeature("go") })

	////////// gonovate
	gotaskr.Task("Feature:gonovate:Package", func() error { return packageFeature("gonovate") })
	gotaskr.Task("Feature:gonovate:Test", func() error { return testFeature("gonovate") })

	////////// goreleaser
	gotaskr.Task("Feature:goreleaser:Package", func() error { return packageFeature("goreleaser") })
	gotaskr.Task("Feature:goreleaser:Test", func() error { return testFeature("goreleaser") })

	////////// instant-client
	gotaskr.Task("Feature:instant-client:Package", func() error { return packageFeature("instant-client") })
	gotaskr.Task("Feature:instant-client:Test", func() error { return testFeature("instant-client") })

	////////// jfrog-cli
	gotaskr.Task("Feature:jfrog-cli:Package", func() error { return packageFeature("jfrog-cli") })
	gotaskr.Task("Feature:jfrog-cli:Test", func() error { return testFeature("jfrog-cli") })

	////////// kubectl
	gotaskr.Task("Feature:kubectl:Package", func() error { return packageFeature("kubectl") })
	gotaskr.Task("Feature:kubectl:Test", func() error { return testFeature("kubectl") })

	////////// locale
	gotaskr.Task("Feature:locale:Package", func() error { return packageFeature("locale") })
	gotaskr.Task("Feature:locale:Test", func() error { return testFeature("locale") })

	////////// make
	gotaskr.Task("Feature:make:Package", func() error { return packageFeature("make") })
	gotaskr.Task("Feature:make:Test", func() error { return testFeature("make") })

	////////// mingw
	gotaskr.Task("Feature:mingw:Package", func() error { return packageFeature("mingw") })
	gotaskr.Task("Feature:mingw:Test", func() error { return testFeature("mingw") })

	////////// nginx
	gotaskr.Task("Feature:nginx:Package", func() error { return packageFeature("nginx") })
	gotaskr.Task("Feature:nginx:Test", func() error { return testFeature("nginx") })

	////////// opencode
	gotaskr.Task("Feature:opencode:Package", func() error { return packageFeature("opencode") })
	gotaskr.Task("Feature:opencode:Test", func() error { return testFeature("opencode") })

	////////// node
	gotaskr.Task("Feature:node:Package", func() error { return packageFeature("node") })
	gotaskr.Task("Feature:node:Test", func() error { return testFeature("node") })

	////////// nvidia-cuda
	gotaskr.Task("Feature:nvidia-cuda:Package", func() error { return packageFeature("nvidia-cuda") })
	gotaskr.Task("Feature:nvidia-cuda:Test", func() error { return testFeature("nvidia-cuda") })

	////////// npm-packages
	gotaskr.Task("Feature:npm-packages:Package", func() error { return packageFeature("npm-packages") })
	gotaskr.Task("Feature:npm-packages:Test", func() error { return testFeature("npm-packages") })

	////////// playwright-deps
	gotaskr.Task("Feature:playwright-deps:Package", func() error { return packageFeature("playwright-deps") })
	gotaskr.Task("Feature:playwright-deps:Test", func() error { return testFeature("playwright-deps") })

	////////// python
	gotaskr.Task("Feature:python:Package", func() error { return packageFeature("python") })
	gotaskr.Task("Feature:python:Test", func() error { return testFeature("python") })

	////////// rust
	gotaskr.Task("Feature:rust:Package", func() error { return packageFeature("rust") })
	gotaskr.Task("Feature:rust:Test", func() error { return testFeature("rust") })

	////////// shellcheck
	gotaskr.Task("Feature:shellcheck:Package", func() error { return packageFeature("shellcheck") })
	gotaskr.Task("Feature:shellcheck:Test", func() error { return testFeature("shellcheck") })

	////////// shfmt
	gotaskr.Task("Feature:shfmt:Package", func() error { return packageFeature("shfmt") })
	gotaskr.Task("Feature:shfmt:Test", func() error { return testFeature("shfmt") })

	////////// sonar-scanner-cli
	gotaskr.Task("Feature:sonar-scanner-cli:Package", func() error { return packageFeature("sonar-scanner-cli") })
	gotaskr.Task("Feature:sonar-scanner-cli:Test", func() error { return testFeature("sonar-scanner-cli") })

	////////// system-packages
	gotaskr.Task("Feature:system-packages:Package", func() error { return packageFeature("system-packages") })
	gotaskr.Task("Feature:system-packages:Test", func() error { return testFeature("system-packages") })

	////////// terraform
	gotaskr.Task("Feature:terraform:Package", func() error { return packageFeature("terraform") })
	gotaskr.Task("Feature:terraform:Test", func() error { return testFeature("terraform") })

	////////// timezone
	gotaskr.Task("Feature:timezone:Package", func() error { return packageFeature("timezone") })
	gotaskr.Task("Feature:timezone:Test", func() error { return testFeature("timezone") })

	////////// vault-cli
	gotaskr.Task("Feature:vault-cli:Package", func() error { return packageFeature("vault-cli") })
	gotaskr.Task("Feature:vault-cli:Test", func() error { return testFeature("vault-cli") })

	////////// waza
	gotaskr.Task("Feature:waza:Package", func() error { return packageFeature("waza") })
	gotaskr.Task("Feature:waza:Test", func() error { return testFeature("waza") })

	////////// zig
	gotaskr.Task("Feature:zig:Package", func() error { return packageFeature("zig") })
	gotaskr.Task("Feature:zig:Test", func() error { return testFeature("zig") })
}

////////////////////////////////////////////////////////////
// Helpers
////////////////////////////////////////////////////////////

// Compiles the installer.
func buildGo(workingDirectory string, binaryName string) ([]string, error) {
	// Check if a go installer exists and only compile it then
	if _, err := os.Stat(filepath.Join(workingDirectory, "installer.go")); err != nil {
		if os.IsNotExist(err) {
			log.Information("No go installer found, skip compiling")
			return nil, nil
		} else {
			return nil, err
		}
	}

	// Compile for x86_64 and arm
	totalSize := int64(0)
	buildBinaries := []string{}
	for _, arch := range []string{"amd64", "arm64"} {
		archBinaryName := fmt.Sprintf("%s_%s", binaryName, arch)
		log.Informationf("Compiling for architecture %s", arch)
		// Force static linking
		os.Setenv("CGO_ENABLED", "0")
		// Compile the go installer
		cmdRunner := goext.CmdRunners.Console.WithWorkingDirectory(workingDirectory).
			WithEnvs(map[string]string{
				"GOOS":   "linux",
				"GOARCH": arch,
			})
		// Optimizations:
		//   ldflags -w (disable DWARF generation), -s (disable symbol table and debug information)
		//   gcflags -l (disable inlining), -B (disable bounds checking)
		if err := cmdRunner.Run("go", "build", "-o", archBinaryName, "-ldflags", "-w -s", "-gcflags", "all=-l -B", "."); err != nil {
			return buildBinaries, err
		}
		buildBinaries = append(buildBinaries, archBinaryName)
		fullPath := filepath.Join(workingDirectory, archBinaryName)
		fi, err := os.Stat(fullPath)
		if err != nil {
			return buildBinaries, err
		}
		totalSize += fi.Size()
		log.Informationf("Built %s with a size of %s", fullPath, installer.HumanizeBytes(fi.Size(), true))
	}
	log.Informationf("Total size of all binaries: %s", installer.HumanizeBytes(totalSize, true))
	return buildBinaries, nil
}

// Copies the feature to targetDir, compiles and cleans it.
func prepareFeature(featureName string, targetDir string) error {
	featurePath := path.Join("features/src", featureName)

	// Make sure the target is clean and exists
	os.RemoveAll(targetDir)
	os.MkdirAll(targetDir, os.ModePerm)

	// Copy the feature
	if err := os.CopyFS(targetDir, os.DirFS(featurePath)); err != nil {
		return err
	}
	// Copy the functions file
	if err := installer.Tools.FileSystem.CopyFile("features/src/functions.sh", filepath.Join(targetDir, "functions.sh")); err != nil {
		return err
	}
	// Build the installer
	_, err := buildGo(targetDir, "installer")
	if err != nil {
		return err
	}
	// Remove unneeded files
	os.Remove(filepath.Join(targetDir, "installer.go"))
	os.Remove(filepath.Join(targetDir, "NOTES.md"))

	return nil
}

func packageFeature(featureName string) error {
	tempDir := ".prepared-feature"
	defer os.RemoveAll(tempDir)
	if err := prepareFeature(featureName, tempDir); err != nil {
		return err
	}

	// Package the feature
	settings := &gttools.DevContainerCliFeaturesPackageSettings{
		Target:                 tempDir,
		ForceCleanOutputFolder: gttools.True,
	}
	settings.OutputToConsole = true
	return gotaskr.Tools.DevContainerCli.FeaturesPackage(settings)
}

func testFeature(featureName string) error {
	// For debugging
	keepImage := false
	// Prepare the temporary folder for the devcontainer spec
	testPath := ".scenario-test"
	os.RemoveAll(testPath)
	os.MkdirAll(testPath, os.ModePerm)

	// Read the images that should be used for testing
	testImagesFile := path.Join("features/test", featureName, "test-images.json")
	testImagesContent, err := os.ReadFile(testImagesFile)
	if err != nil {
		return err
	}
	var testImages []string
	if err := json.Unmarshal(testImagesContent, &testImages); err != nil {
		return err
	}

	// Read and parse the scenario file
	scenariosFile := path.Join("features/test", featureName, "scenarios.json")
	fileContent, err := os.ReadFile(scenariosFile)
	if err != nil {
		return err
	}
	var jsonData map[string]json.RawMessage
	if err := json.Unmarshal(fileContent, &jsonData); err != nil {
		return err
	}
	// Loop thru the scenarios
	for scenarioName, scenarioContent := range jsonData {
		log.Informationf("Processing scenario '%s'", scenarioName)

		// Loop thru the base images
		for _, testImage := range testImages {
			log.Informationf("Testing with image '%s'", testImage)

			// Clear and prepare the devcontainer path
			devcontainerPath := path.Join(testPath, ".devcontainer")
			os.RemoveAll(devcontainerPath)
			os.MkdirAll(devcontainerPath, os.ModePerm)

			// Write the devcontainer spec file
			devcontainerSpecPath := path.Join(devcontainerPath, "devcontainer.json")
			if err := os.WriteFile(devcontainerSpecPath, scenarioContent, os.ModePerm); err != nil {
				return err
			}

			// Copy the verify-script
			data, err := os.ReadFile(path.Join("features/test", featureName, scenarioName+".sh"))
			if err != nil {
				return err
			}
			if err := os.WriteFile(path.Join(devcontainerPath, "check.sh"), data, os.ModePerm); err != nil {
				return err
			}

			// Copy the functions.sh file
			data, err = os.ReadFile(path.Join("features/test/functions.sh"))
			if err != nil {
				return err
			}
			if err := os.WriteFile(path.Join(devcontainerPath, "functions.sh"), data, os.ModePerm); err != nil {
				return err
			}

			// Write the Dockerfile
			if err := os.WriteFile(path.Join(devcontainerPath, "Dockerfile"), fmt.Appendf(nil, `
				FROM %s
				ADD check.sh /tmp/check.sh
				ADD functions.sh /tmp/functions.sh
			`, testImage), os.ModePerm); err != nil {
				return err
			}

			// Prepare the required feature
			copiedFeaturePath := path.Join(devcontainerPath, featureName)
			if err := prepareFeature(featureName, copiedFeaturePath); err != nil {
				return err
			}

			// Read the feature json to see if some settings are relevant for build/run
			featureSpec, err := ParseFeatureJson(copiedFeaturePath)
			if err != nil {
				return err
			}

			// Build the devcontainer
			log.Information("Building the devcontainer for testing...")
			imageName := fmt.Sprintf("dev-container-feature-%s-scenario-%s-test", featureName, scenarioName)
			if err := gotaskr.Tools.DevContainerCli.Build(&gttools.DevContainerCliBuildSettings{
				ToolSettingsBase: gttools.ToolSettingsBase{OutputToConsole: true},
				WorkspaceFolder:  testPath,
				ImageNames:       []string{imageName},
			}); err != nil {
				return err
			}
			if !keepImage {
				defer goext.CmdRunners.Default.Run("docker", "image", "rm", imageName)
			}

			// Run the check in the container
			log.Information("Running the check in the container...")
			runArgs := []string{"run", "-t", "--rm"}
			if featureSpec.Privileged {
				runArgs = append(runArgs, "--privileged")
			}
			if len(featureSpec.Mounts) > 0 {
				for _, mount := range featureSpec.Mounts {
					runArgs = append(runArgs, "-v", fmt.Sprintf("%s:%s", ExpandDevContainerFeatureVars(mount.Source), mount.Target))
				}
			}
			if featureSpec.EntryPoint != "" {
				runArgs = append(runArgs, "--entrypoint", featureSpec.EntryPoint)
			}
			runArgs = append(runArgs, imageName, "sh", "-c", "/tmp/check.sh")
			checkError := goext.CmdRunners.Console.Run("docker", runArgs...)
			if checkError != nil {
				return fmt.Errorf("check failed: %w", checkError)
			}
			fmt.Println("Check was successful")
		}
	}

	return nil

	// TODO: Somewhen in the future this can be done with the devcontainer cli
	/*featurePath := path.Join("features/src", featureName)
	// Build the installer
	if err := buildGo(featurePath, "installer"); err != nil {
		return err
	}
	defer os.Remove(filepath.Join(featurePath, "installer"))

	if err := gotaskr.Tools.DevContainerCli.FeaturesTest(&gttools.DevContainerCliFeaturesTestSettings{
		ToolSettingsBase:  gttools.ToolSettingsBase{OutputToConsole: true},
		ProjectFolder:     "./features",
		Features:          []string{featureName},
		LogLevel:          gttools.DEV_CONTAINER_CLI_LOG_LEVEL_DEBUG,
		SkipAutogenerated: gttools.True,
		SkipDuplicated:    gttools.True,
	}); err != nil {
		return err
	}*/
}

func publishFeatures() error {
	registry := "ghcr.io"
	namespace := "postfinance/devcontainer-features"

	tempDir := ".prepared-features"
	// Ensure the temp dir is clean before preparing the features and removed after publishing
	os.RemoveAll(tempDir)
	defer os.RemoveAll(tempDir)
	featureList, err := getFeatures()
	if err != nil {
		return err
	}
	for _, feature := range featureList {
		if err := prepareFeature(feature, path.Join(tempDir, feature)); err != nil {
			return err
		}
	}

	// No authentication needed - DevContainerCLI supports GITHUB_TOKEN
	// os.Setenv("DEVCONTAINERS_OCI_AUTH", "ghcr.io|USERNAME|"+os.Getenv("GITHUB_TOKEN"))

	// Build and publish the feature
	settings := &gttools.DevContainerCliFeaturesPublishSettings{
		Target:    tempDir,
		Registry:  registry,
		Namespace: namespace,
	}
	settings.OutputToConsole = true
	return gotaskr.Tools.DevContainerCli.FeaturesPublish(settings)
}

func getFeatures() ([]string, error) {
	featuresDir := "features/src"
	entries, err := os.ReadDir(featuresDir)
	if err != nil {
		return nil, err
	}
	var features []string
	for _, entry := range entries {
		if entry.IsDir() {
			features = append(features, entry.Name())
		}
	}
	return features, nil
}
