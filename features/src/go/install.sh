. ./functions.sh

"./installer_$(detect_arch)" \
    -version="${VERSION:-"latest"}" \
    -downloadUrl="${DOWNLOADURL:-""}" \
    -latestUrl="${LATESTURL:-""}" \
    -versionsUrl="${VERSIONSURL:-""}" \
    -golangciLintVersion="${GOLANGCILINTVERSION:-"none"}" \
    -golangciLintDownloadUrl="${GOLANGCILINTDOWNLOADURL:-""}"
