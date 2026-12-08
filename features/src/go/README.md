# Go (go)

Installs Go.

## Example Usage

```json
"features": {
    "ghcr.io/postfinance/devcontainer-features/go:1.1.0": {
        "version": "latest",
        "golangciLintVersion": "none",
        "downloadUrl": "",
        "latestUrl": "",
        "versionsUrl": "",
        "golangciLintDownloadUrl": ""
    }
}
```

## Options

| Option | Description | Type | Default Value | Proposals |
|-----|-----|-----|-----|-----|
| version | The version of Go to install. | string | latest | latest, 1.24, 1.21.8 |
| golangciLintVersion | The version of golangci-lint to install. | string | none | latest, none, 2.5, 2.5.0 |
| downloadUrl | The download URL to use for Go binaries. | string | &lt;empty&gt; | https://mycompany.com/artifactory/dl-google-generic-remote/go |
| latestUrl | The URL to fetch the latest Go version from. | string | &lt;empty&gt; |  |
| versionsUrl | The URL to fetch the available Go versions from. | string | &lt;empty&gt; |  |
| golangciLintDownloadUrl | The download URL to use for golangci-lint binaries. | string | &lt;empty&gt; |  |

## Customizations

### VS Code Extensions

- `golang.Go`

## Notes

### System Compatibility

Debian, Ubuntu, Alpine

### Accessed Urls

Needs access to the following URL for downloading:
* https://dl.google.com
* https://github.com (golangci-lint)

Needs access to the following URL for resolving:
* https://go.dev
* https://api.github.com (golangci-lint)

### golangci-lint

[golangci-lint](https://golangci-lint.run/) can be installed by setting the `golangciLintVersion` option. It is installed from the pre-built release binaries as recommended by the [official documentation](https://golangci-lint.run/docs/welcome/install/local/).

Note that golangci-lint must be built with a Go version that is equal to or newer than the Go version of the project being linted.
