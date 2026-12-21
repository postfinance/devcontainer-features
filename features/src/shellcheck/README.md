# ShellCheck (shellcheck)

Installs ShellCheck.

## Example Usage

```json
"features": {
    "ghcr.io/postfinance/devcontainer-features/shellcheck:1.0.0": {
        "version": "latest",
        "downloadUrl": ""
    }
}
```

## Options

| Option | Description | Type | Default Value | Proposals |
|-----|-----|-----|-----|-----|
| version | The version of ShellCheck to install. | string | latest | latest, 0.10.0, 0.9 |
| downloadUrl | The download URL to use for ShellCheck binaries. | string | &lt;empty&gt; | https://mycompany.com/artifactory/github-releases-remote |
