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
