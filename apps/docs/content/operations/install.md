---
title: "Install and verify"
description: "Download a Gaia release, verify its signature and checksum, install it on Linux, macOS or Windows, and update it."
---

# Install and verify

Install a release binary in this order: download the archive, verify it, then install it. Run the blocks of those three steps in the same empty directory. Each block sets what it needs, so it also runs in a new shell.

The commands name the release these pages are written for. For another release from the [releases page](https://github.com/stain-win/gaia/releases), change `VERSION` in each block: it is the release tag without its leading `v`.

## Download

Each release has one archive per operating system and processor, a `checksums.txt` with their SHA-256 sums, and `checksums.txt.sigstore.json`, the signature of that list. The Linux and macOS blocks need `curl`. Each block picks the x86_64 or arm64 archive for the machine it runs on.

### Linux

```bash
VERSION=0.0.2
ARCHIVE="gaia_${VERSION}_Linux_$(uname -m | sed 's/aarch64/arm64/').tar.gz"
curl -fsSLO "https://github.com/stain-win/gaia/releases/download/v${VERSION}/${ARCHIVE}"
```

### macOS

```bash
VERSION=0.0.2
ARCHIVE="gaia_${VERSION}_Darwin_$(uname -m).tar.gz"
curl -fsSLO "https://github.com/stain-win/gaia/releases/download/v${VERSION}/${ARCHIVE}"
```

### Windows

Run in PowerShell.

```powershell
$VERSION = (ConvertFrom-StringData @'
VERSION=0.0.2
'@).VERSION
$ARCH = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'x86_64' }
Invoke-WebRequest -Uri "https://github.com/stain-win/gaia/releases/download/v$VERSION/gaia_${VERSION}_Windows_${ARCH}.zip" -OutFile "gaia_${VERSION}_Windows_${ARCH}.zip"
```

## Verify the download

There are two checks. [cosign](https://github.com/sigstore/cosign) 2.4 or later checks that `checksums.txt` was signed by the release workflow of the Gaia repository for this tag. The checksum then checks that your archive is the one the list names. The signature is keyless, so there is no public key to fetch. Do not install an archive that fails either check.

### Linux

```bash
VERSION=0.0.2
ARCHIVE="gaia_${VERSION}_Linux_$(uname -m | sed 's/aarch64/arm64/').tar.gz"
BASE="https://github.com/stain-win/gaia/releases/download/v${VERSION}"
curl -fsSLO "${BASE}/checksums.txt"
curl -fsSLO "${BASE}/checksums.txt.sigstore.json"
cosign verify-blob \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity "https://github.com/stain-win/gaia/.github/workflows/release.yml@refs/tags/v${VERSION}" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt &&
  grep -F "  ${ARCHIVE}" checksums.txt > archive.sha256 &&
  sha256sum -c archive.sha256
```

The archive passed when cosign prints `Verified OK` and the last line is the archive name followed by `OK`.

### macOS

```bash
VERSION=0.0.2
ARCHIVE="gaia_${VERSION}_Darwin_$(uname -m).tar.gz"
BASE="https://github.com/stain-win/gaia/releases/download/v${VERSION}"
curl -fsSLO "${BASE}/checksums.txt"
curl -fsSLO "${BASE}/checksums.txt.sigstore.json"
cosign verify-blob \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity "https://github.com/stain-win/gaia/.github/workflows/release.yml@refs/tags/v${VERSION}" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt &&
  grep -F "  ${ARCHIVE}" checksums.txt > archive.sha256 &&
  shasum -a 256 -c archive.sha256
```

The archive passed when cosign prints `Verified OK` and the last line is the archive name followed by `OK`.

### Windows

```powershell
$VERSION = (ConvertFrom-StringData @'
VERSION=0.0.2
'@).VERSION
$ARCH = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'x86_64' }
$ARCHIVE = "gaia_${VERSION}_Windows_${ARCH}.zip"
$BASE = "https://github.com/stain-win/gaia/releases/download/v$VERSION"
Invoke-WebRequest -Uri "$BASE/checksums.txt" -OutFile checksums.txt
Invoke-WebRequest -Uri "$BASE/checksums.txt.sigstore.json" -OutFile checksums.txt.sigstore.json
$global:LASTEXITCODE = 1
cosign verify-blob `
  --bundle checksums.txt.sigstore.json `
  --certificate-identity "https://github.com/stain-win/gaia/.github/workflows/release.yml@refs/tags/v$VERSION" `
  --certificate-oidc-issuer https://token.actions.githubusercontent.com `
  checksums.txt
$signed = $LASTEXITCODE -eq 0
$hash = (Get-FileHash -Algorithm SHA256 $ARCHIVE).Hash
$listed = (Get-Content checksums.txt) -contains "$hash  $ARCHIVE"
if ($signed -and $listed) { "$ARCHIVE is verified" } else { Write-Warning "$ARCHIVE is NOT verified: do not install it" }
```

The archive passed when the last line says it is verified.

## Install

Continue only when both checks passed.

### Linux

```bash
VERSION=0.0.2
tar -xzf "gaia_${VERSION}_Linux_$(uname -m | sed 's/aarch64/arm64/').tar.gz" gaia
sudo install -m 0755 gaia /usr/local/bin/gaia
```

### macOS

```bash
VERSION=0.0.2
tar -xzf "gaia_${VERSION}_Darwin_$(uname -m).tar.gz" gaia
sudo mkdir -p /usr/local/bin
sudo install -m 0755 gaia /usr/local/bin/gaia
```

### Windows

This installs for your user, without administrator rights, and adds the folder to your `Path`.

```powershell
$VERSION = (ConvertFrom-StringData @'
VERSION=0.0.2
'@).VERSION
$ARCH = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'x86_64' }
Expand-Archive -Path "gaia_${VERSION}_Windows_${ARCH}.zip" -DestinationPath gaia-release -Force
$dir = "$env:LOCALAPPDATA\Programs\gaia"
New-Item -ItemType Directory -Force -Path $dir | Out-Null
Copy-Item -Path gaia-release\gaia.exe -Destination $dir -Force
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($userPath -split ';') -notcontains $dir) { [Environment]::SetEnvironmentVariable('Path', "$userPath;$dir", 'User') }
$env:Path = "$env:Path;$dir"
```

## Check the installed version

```bash
gaia version
```

The first line of its output names the release:

```text
Gaia 0.0.2
```

If it names another version, another `gaia` comes earlier on your `PATH`. `command -v gaia` (`Get-Command gaia` in PowerShell) shows which file runs.

## Update

To see whether a newer release exists:

```bash
gaia update
```

It compares your version with the latest release on GitHub, leaving release candidates out, and changes nothing. When a newer release exists, it offers to print manual steps. Those printed steps do not verify the download, so use the steps on this page instead.

On Linux and macOS the updater can also install the release itself:

```bash
sudo /usr/local/bin/gaia update --install
```

It asks for confirmation, downloads the archive for this machine, checks the signature of `checksums.txt` against the release workflow for that tag, checks the archive against that list, and then replaces the binary it runs from. It refuses a release that has no signature. It needs to reach GitHub and Sigstore. The [`gaia update` reference](/reference/cli/update) lists its flags.

On Windows the updater cannot replace the binary: repeat Download, Verify the download and Install with the new `VERSION`.

A running daemon keeps the old binary until you restart it. A restarted daemon is locked until you unlock it, unless it reads a passphrase file, as the [deployment guides](/deployment) set up. On a host set up with the [Ansible guide](/deployment/ansible), update with its `update.yml` playbook instead.

> [!WARNING]
>
> `gaia update --install --skip-signature` installs a release without proof that the Gaia release workflow made it. The updater downloads its own copy, so a copy you verified by hand does not cover it. If the signature check fails, do not add the flag: follow Download, Verify the download and Install on this page.
