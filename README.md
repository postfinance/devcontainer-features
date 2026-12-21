# devcontainer-features

This repository provides features that can be used in dev containers.

The features provided here have the following benefits:
* AMD64 and ARM compatible (when possible)
* Support for Debian, Ubuntu, Alpine (where possible)
* Corporate ready (download URLs can be overwritten with e.g. an Artifactory cache but default to the official source)
* Small and fast
* Good extensibility

## Features

Below is a list with included features, click on the link for more details.

| Name | Description |
| --- | --- |
| [apm](./features/src/apm/README.md) | Installs APM (Agent Package Manager). |
| [aws-cli](./features/src/aws-cli/README.md) | Installs the AWS CLI. |
| [browsers](./features/src/browsers/README.md) | Installs various browsers and their dependencies. |
| [build-essential](./features/src/build-essential/README.md) | Installs build essentials like gcc. |
| [claude-code](./features/src/claude-code/README.md) | Installs Claude Code, Anthropic's AI coding assistant CLI. |
| [cypress-deps](./features/src/cypress-deps/README.md) | Installs all dependencies required to run Cypress. |
| [docker-in](./features/src/docker-in/README.md) | Installs and runs a full Docker daemon. |
| [docker-out](./features/src/docker-out/README.md) | Installs a Docker client which re-uses the host Docker socket. |
| [dotnet](./features/src/dotnet/README.md) | A package which installs .NET SDKs, runtimes and workloads. |
| [eclipse-deps](./features/src/eclipse-deps/README.md) | Installs all dependencies required to run the Eclipse IDE. |
| [git-lfs](./features/src/git-lfs/README.md) | Installs Git LFS. |
| [github-cli](./features/src/github-cli/README.md) | Installs the GitHub CLI. |
| [github-copilot-cli](./features/src/github-copilot-cli/README.md) | Installs GitHub Copilot CLI (copilot), the AI-powered coding assistant for the terminal. |
| [gitlab-cli](./features/src/gitlab-cli/README.md) | Installs the GitLab CLI. |
| [go](./features/src/go/README.md) | Installs Go. |
| [gonovate](./features/src/gonovate/README.md) | Installs Gonovate. |
| [goreleaser](./features/src/goreleaser/README.md) | Installs GoReleaser. |
| [instant-client](./features/src/instant-client/README.md) | Installs the Oracle Instant Client Basic package. |
| [jfrog-cli](./features/src/jfrog-cli/README.md) | Installs the JFrog CLI. |
| [kubectl](./features/src/kubectl/README.md) | Installs kubectl and other tools for managing kubernetes. |
| [locale](./features/src/locale/README.md) | Allows setting the locale. |
| [make](./features/src/make/README.md) | Installs Make. |
| [mingw](./features/src/mingw/README.md) | Installs MinGW. |
| [nginx](./features/src/nginx/README.md) | Installs Nginx. |
| [node](./features/src/node/README.md) | Installs Node.js. |
| [npm-packages](./features/src/npm-packages/README.md) | Installs NPM packages globally. |
| [nvidia-cuda](./features/src/nvidia-cuda/README.md) | A package which installs NVIDIA CUDA. |
| [opencode](./features/src/opencode/README.md) | Installs opencode, the open source AI coding agent. |
| [playwright-deps](./features/src/playwright-deps/README.md) | Installs all dependencies required to run Playwright. |
| [python](./features/src/python/README.md) | Installs Python. |
| [rust](./features/src/rust/README.md) | A package which installs Rust, common Rust utilities and their required dependencies. |
| [shellcheck](./features/src/shellcheck/README.md) | Installs ShellCheck. |
| [shfmt](./features/src/shfmt/README.md) | Installs shfmt. |
| [sonar-scanner-cli](./features/src/sonar-scanner-cli/README.md) | Installs the SonarScanner CLI. |
| [system-packages](./features/src/system-packages/README.md) | Install arbitrary system packages using the system package manager. |
| [terraform](./features/src/terraform/README.md) | Installs the Terraform CLI. |
| [timezone](./features/src/timezone/README.md) | Allows setting the timezone. |
| [vault-cli](./features/src/vault-cli/README.md) | Installs the Vault CLI. |
| [waza](./features/src/waza/README.md) | Installs Waza, the AI-powered development agent from Microsoft. |
| [zig](./features/src/zig/README.md) | Installs Zig. |

## Usage

### Tokens

Some version lookups depend on APIs with a rate limit. Use the following environment variables to set api tokens to increase those limits:
* `DEV_FEATURE_TOKEN_GITHUB_API` - Set a token to use the GitHub API.

### Versions

Most features allow you to define one or more versions of the software that should be installed by the feature.

The logic in the feature to decide which version to install is as follows:
- The passed version number is a full version (e.g. 1.24.3) -> Directly install it and fail if it does not work
- The passed version number is a partial version (e.g. 1.24) -> Lookup the versions and find the highest one which still matches the given one
- The passed version number is `latest` -> Lookup the versions and find the highest one.

The preferred way to do this is always by defining the full version number.

NOTE: The URLs for resolving the versions are usually in separate configuration options. This is so that a feature can be configured to use a cache service (e.g. Artifactory) for downloading the binaries but use the `live` URL for checking versions.

### Global overrides

Each feature that needs to download something provides options to override the download URL.
This is good if a few projects need a few features.
But if many projects need many features, it can become a nightmare to maintain that.

For this reason, there is a possibility to globally set those overrides (e.g. for the whole company):

An environment variable `DEV_FEATURE_OVERRIDE_LOCATION` can be set to a location where a text file with the overrides can be found.
* The variable itself can be defined in the `devcontainer.json` file or already be set in your base images used for dev containers.
* This file can either be on a reachable web or file path. So it can be hosted in a git repository or directly copied into your base images used for dev containers.

The content of the file is simple `key=value` like an env file.
The key names are `DEV_FEATURE_OVERRIDE_<key-to-override>`, but you can also just skip the `DEV_FEATURE_OVERRIDE_` and directly use the desired key name. So for example:
```
GO_DOWNLOAD_URL=https://mycompany.com/artifactory/dl-google-generic-remote/go
```
As the remote can be configured differently (e.g. by including or excluding sub-paths), you might need to check and see which part of the path is expected to be included. Usually as much as possible.

See [override-all.env](./override-all.env) for a file with all possible override variables.

The precedence for the overrides is:

1. Value set via feature parameter
2. Value set via environment variable
3. Values from `DEV_FEATURE_OVERRIDE_LOCATION`

#### Special overrides

There are a few sources which are used in multiple installations. For those sources, there is an override that globally overrides all installations from this sources. Here is the list of those sources and their keys.

```
DEV_FEATURE_OVERRIDE_GITHUB_DOWNLOAD_URL=...
DEV_FEATURE_OVERRIDE_GITLAB_DOWNLOAD_URL=...
```
#### Unset an Override via Parameter

If an override is set, setting the corresponding parameter to `""` will not unset the override. To achieve this, set the parameter to `none`.

**Example:**  
This environment variable is set: `DOCKER_OUT_CONFIG_PATH=https://example.com/config.json`

Then set this in your feature to explicitly unset it:

```json
{
    "ghcr.io/postfinance/devcontainer-features/docker-out:0.3.0": {
        "version": "28.3.3",
        "configPath": "none"
    }
}
```

### Updating Versions Inside Features

To update tool versions within a feature (for example, updating the Node.js version in the Node feature), we provide presets for automation tools like Renovate. These presets handle version updates automatically and consistently.

**Presets & documentation:**  
https://github.com/postfinance/devcontainer-features-update-presets

This repository contains the presets along with usage instructions and additional details.

### Extend an existing feature

TBD

## Development

### Testing features

To test a feature, you can compile it and copy or mount the installer into a container with root privileges.

Here is an example to compile a feature:
```go
go build -o kubectl.bin features/src/kubectl/installer.go
```
Then you can run a simple docker container which mounts the folder with the installer and then just run the installer:
```bash
docker run --rm -it -v $PWD:/data debian /bin/bash
```
and then run the installer:
```bash
/data/kubectl.bin --version=1.35.0
```

If you are running this command inside a devcontainer (for example via docker-out), note that bind mount source paths are resolved by the Docker daemon host, not by the devcontainer filesystem. If the mounted folder looks empty in the second container, use a host-valid absolute path or use `docker cp` as a fallback.

Quick troubleshooting check (replace `<host-path>` with the path you want to mount):
```bash
docker run --rm -v <host-path>:/data debian ls -la /data
```

Fallback example using `docker cp`:
```bash
cid=$(docker create -it debian /bin/bash)
docker cp ./kubectl.bin $cid:/data/kubectl.bin
docker start -ai $cid
```

Inside the container:
```bash
ls -l /data
/data/kubectl.bin --version=1.35.0
```

Alternatively, you can just pack a feature (use the tasks from `build/build.go`) and simply extract it into a `.devcontainer` folder and then use it from there as a local feature (`.my-feature {}`).

Here is a one-liner that prepares the defined feature in this project:
```bash
FEATURE="go"; go run "./build" --target "Feature:$FEATURE:Package"; mkdir -p ".devcontainer/$FEATURE"; tar -xvf "output/devcontainer-feature-$FEATURE.tgz" -C ".devcontainer/$FEATURE"
```
