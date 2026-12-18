#!/bin/sh
############################################################################################
# Installer for entry_point, always will download the latest version                               #
############################################################################################
set -e

get_arch() {
  arch=$(uname -m)
  case $arch in
    x86_64) arch="amd64" ;;
    x86) arch="386" ;;
  esac
  echo ${arch}
}

# The latest release is read from the redirect GitHub answers for /releases/latest
# (to /releases/tag/<tag>), not from the REST API: the API allows 60 unauthenticated
# calls per hour per address, and every image build behind the same address shares them.
release_version() {
    wget -q -S --spider "${REPO_URL}/releases/latest" 2>&1 \
        | sed -n 's|^ *[Ll]ocation: .*/releases/tag/\([^[:space:]]*\).*$|\1|p' | tail -n 1
}

check_sha() {
    org=$1
    expected=$2

    current=$(sha256sum $1 | cut -d ' ' -f 1)
    if [ "$expected" != "$current" ]; then
        echo "failed sha256sum for '$org', ${expected} vs ${current} don't match"
        return 1
    fi
}

BINARY=entry_point
REPO=docker_entrypoint
FORMAT=tar.gz
BINDIR=${BINDIR:-/}
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(get_arch)
REPO_URL=https://github.com/Vauxoo/${REPO}
TAG=$(release_version)
if [ -z "${TAG}" ]; then
    echo "could not read the latest release from ${REPO_URL}/releases/latest"
    exit 1
fi
# goreleaser names the archive <project>_<version>_<os>_<arch>, the version being the tag without "v"
FULLNAME=${BINARY}_${TAG#v}_${OS}_${ARCH}.${FORMAT}
URL=${REPO_URL}/releases/download/${TAG}/${FULLNAME}
CHECKSUMS=${REPO_URL}/releases/download/${TAG}/checksums.txt
TEMP=$(mktemp -d)
SUMSLOCAL=${TEMP}/checksums.txt


download() {
    url=$1
    dest=$2
    wget -q -O ${dest} "${url}"
}

echo "Version ${TAG} will be installed"
echo "Downloading binaries..."
download ${URL} ${TEMP}/${FULLNAME}
download ${CHECKSUMS} ${SUMSLOCAL}
# Check sha256 sum
echo "Cheking sha of the file"
sha=$(grep "${FULLNAME}" "${SUMSLOCAL}" 2>/dev/null | tr '\t' ' ' | cut -d ' ' -f 1)
check_sha ${TEMP}/${FULLNAME} $sha

echo "Decompressing and installing"
(cd "${TEMP}" && tar --no-same-owner -xzf "${FULLNAME}" && mv ${BINARY} ${BINDIR})

rm -r ${TEMP}

echo "Done"
