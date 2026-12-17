# syncmkv

![syncmkv sets the segment title inside MKV files from their tags or their file names](.github/social-preview.svg)

[![CI](https://github.com/IDisposable/syncmkv/actions/workflows/ci.yml/badge.svg)](https://github.com/IDisposable/syncmkv/actions/workflows/ci.yml)
[![Release](https://github.com/IDisposable/syncmkv/actions/workflows/release.yml/badge.svg)](https://github.com/IDisposable/syncmkv/actions/workflows/release.yml)
[![GitHub release](https://img.shields.io/github/v/release/IDisposable/syncmkv)](https://github.com/IDisposable/syncmkv/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/IDisposable/syncmkv/total)](https://github.com/IDisposable/syncmkv/releases)
[![winget](https://img.shields.io/winget/v/IDisposable.syncmkv)](#windows)
[![Homebrew](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2FIDisposable%2Fhomebrew-tap%2Fmain%2FFormula%2Fsyncmkv.rb&search=version%20%22(.*)%22&replace=%241&label=homebrew)](https://github.com/IDisposable/homebrew-tap)
[![APT](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fidisposable.github.io%2Fsyncmkv%2FPackages&search=Version%3A%20(.*)&replace=%241&label=apt)](#ubuntu-and-debian)
[![License](https://img.shields.io/github/license/IDisposable/syncmkv)](LICENSE)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/IDisposable/syncmkv/badge)](https://scorecard.dev/viewer/?uri=github.com/IDisposable/syncmkv)

syncmkv sets the segment title inside each MKV file.
Players such as VLC show this title.
The program does not rename the file.

The title comes from the tags in the file.
MKV Tag Editor writes those tags.
A movie uses the movie title.
A TV episode uses the episode title.
Pass `-s` (`-series`) to use `Series - S01E01 - Episode Title` instead.

When a tag is missing, the program reads the folder name and the file name.

The program does not write a file until you pass `-a` (`-apply`).
`-apply` updates the header in place.
Pass `-r` (`-rewrite`) as well when a longer title does not fit in the header.
Without `-rewrite`, that file is skipped.

## Install

### Windows

Install with [winget](https://learn.microsoft.com/windows/package-manager/winget/):

```sh
winget install IDisposable.syncmkv
```

winget puts `syncmkv` on the `PATH`. Open a new terminal to use it.

| Task | Command |
| --- | --- |
| Upgrade | `winget upgrade IDisposable.syncmkv` |
| Uninstall | `winget uninstall IDisposable.syncmkv` |

### macOS and Linux with Homebrew

Install with [Homebrew](https://brew.sh):

```sh
brew install IDisposable/tap/syncmkv
```

| Task | Command |
| --- | --- |
| Upgrade | `brew upgrade syncmkv` |
| Uninstall | `brew uninstall syncmkv` |

### Ubuntu and Debian

Add the syncmkv APT repository one time:

```sh
sudo install -d -m 0755 /etc/apt/keyrings
sudo curl -fsSLo /etc/apt/keyrings/syncmkv.gpg https://idisposable.github.io/syncmkv/syncmkv.gpg
echo "deb [signed-by=/etc/apt/keyrings/syncmkv.gpg] https://idisposable.github.io/syncmkv ./" | sudo tee /etc/apt/sources.list.d/syncmkv.list
```

Then install:

```sh
sudo apt update
sudo apt install syncmkv
```

| Task | Command |
| --- | --- |
| Upgrade | `sudo apt update && sudo apt upgrade` |
| Uninstall | `sudo apt remove syncmkv` |

The repository has amd64 and arm64 packages of the latest release.
Each GitHub release also has the `.deb` files, for `sudo apt install ./syncmkv_<version>_amd64.deb`.

### Archives

The GitHub Releases page has builds for Linux, macOS, and Windows, on amd64 and arm64.
Each archive contains the `syncmkv` program, this file, and `LICENSE`.
`checksums.txt` has the SHA-256 of each archive and package.

On macOS, a downloaded program is blocked until you remove the quarantine attribute:

```sh
xattr -d com.apple.quarantine syncmkv
```

## Release

1. In `CHANGELOG.md`, rename `[Unreleased]` to the new version and date, add an empty `[Unreleased]` section, and update the links at the end. Commit.
2. Push an annotated tag that starts with `v`.

```sh
git tag -a v1.4.0 -m "syncmkv v1.4.0"
git push origin v1.4.0
```

The release workflow tests the code, builds each archive, and makes the GitHub release.
The text of the release is the `CHANGELOG.md` section for the version.
When that section is missing or empty, the workflow stops before it builds.

A tag with a hyphen, such as `v1.1.0-rc1`, makes a prerelease.
A prerelease with no section of its own uses the `[Unreleased]` section.
`syncmkv -version` shows the tag of the build.

For a release that is not a prerelease, the workflow also publishes the new version to APT, winget, and Homebrew.
Each channel is its own workflow and needs a repository secret. Without the secret, the workflow does nothing.

| Workflow | Action | Secret | Value |
| --- | --- | --- | --- |
| `apt.yml` | Deploy the APT repository to GitHub Pages | `APT_GPG_PRIVATE_KEY` | Armored GPG private key with no passphrase. Pages source must be "GitHub Actions", and the `github-pages` environment must allow tags `v*`. |
| `winget.yml` | Open a pull request on [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs) | `WINGET_TOKEN` | Classic, `public_repo` scope. Also needs a fork of winget-pkgs in the owner account. |
| `homebrew.yml` | Write `Formula/syncmkv.rb` to [IDisposable/homebrew-tap](https://github.com/IDisposable/homebrew-tap) | `HOMEBREW_TAP_TOKEN` | Fine-grained, Contents read and write on homebrew-tap |

To publish a release to one channel again, run its workflow by hand:

```sh
gh workflow run winget.yml -R IDisposable/syncmkv -f tag=v1.2.1
```

## Build

The program needs Go 1.27.5.
It uses [Feregotto Romain (@gravity-zero)](https://github.com/gravity-zero)'s excellent [`mkvgo`](https://github.com/gravity-zero/mkvgo/) module to read and write Matroska files.

```sh
go build -o bin/syncmkv ./cmd/syncmkv
```

`make build` also sets the version from `git describe`. Set `VERSION=...` to use a different version.

| Target | Result |
| --- | --- |
| `make test` | The unit tests |
| `make fuzz` | Each fuzz test for `FUZZTIME` (default `30s`) |
| `make cross` | A build for each release platform in `bin/<package>/` |
| `make dist` | The release archives, the `.deb` packages, and `checksums.txt` in `bin/dist/` |
| `make notes` | The `CHANGELOG.md` section for `VERSION` in `bin/notes.md` |
| `make formula` | The Homebrew formula in `bin/syncmkv.rb`, from `packaging/homebrew/syncmkv.rb` and `bin/dist/checksums.txt` |
| `make apt APT_KEY=<key ID>` | The signed APT repository in `bin/apt/`, from the `.deb` files in `bin/dist/` |
| `make clean` | Removes `bin/` |

`make dist` needs `zip`, `tar`, `sha256sum`, and `dpkg-deb`.
`make apt` needs `apt-ftparchive` (package `apt-utils`) and `gpg`.

## How this is built

The maintainer writes this project with help from AI coding agents.
The maintainer reads, tests, and commits each change.
Agents follow the rules in [AGENTS.md](AGENTS.md).
Only the release workflow builds release files, and each file has a build provenance attestation.
[SECURITY.md](SECURITY.md) tells how to verify a download and how to report a vulnerability.

## Use

```sh
syncmkv /path/to/videos
syncmkv -a /path/to/videos
```

A directory includes MKV files in its subdirectories.
The top directory does not need to contain an MKV file.
No path means the current directory.

### Options

| Short | Long | Result |
| --- | --- | --- |
| `-a` | `-apply` | Write the new title |
| `-s` | `-series` | Set a TV title to `Series - S01E01 - Title` |
| `-r` | `-rewrite` | Allow a full file copy when the title does not fit in the header |
| `-m` | `-movies` | Interpret every file as a movie |
| `-e` | `-episodes` | Interpret every file as an episode |
| `-t` | `-mark` | Add CONTENT_TYPE `Movie` (`-m`) or `TV Show` (`-e`) to a file that has none |
| `-n` | `-recurse=false` | Do not process subdirectories |
| `-v` | `-verbose` | Show files that already have the correct title |
| `-V` | `-version` | Show the program version |
| `-h` | `-help` | Show the help |

A long option can also start with two dashes, such as `--apply`.
Give each short option separately: `-a -s`, not `-as`.
Give `-m` or `-e`, not both. `-mark` needs one of them.

### Movie and episode folders

Use `-m` in a folder that holds only movies, and `-e` in a folder that holds only shows.

| Option | Result |
| --- | --- |
| `-m` | Ignores SHOW, season, and episode tags. Reads the path as a movie. The movie title is the first TITLE at the movie level, not a collection title. |
| `-e` | Lets the path give the show, season, and episode number when the tags do not. Keeps an episode title that is the same as the show name. |

A note shows on each file that `-m` or `-e` makes a different kind.

`-mark` adds a CONTENT_TYPE tag. It never changes or removes a tag.
When a file has CONTENT_TYPE `Movie` or `TV Show`, the program acts as with `-m` or `-e`, with no option.
An option overrides the tag, and a note shows.

## Title text

Movie: `Flyboys`

The year in parentheses is left out. `A View to a Kill (1985)` becomes `A View to a Kill`.
A part number stays. `The Weight (1)` stays `The Weight (1)`.

TV episode: `Under the Night (1)`

With `-series`: `Andromeda - S01E01 - Under the Night (1)`

An episode title that is the same as the show name is left out, and a note shows on the file.
Pass `-e` (`-episodes`) to keep it: `Lost - S01E04 - Lost`.

## Tags

The show title is a TITLE tag in its own tag group.
The season number is PART_NUMBER in its own tag group, or SEASON_NUMBER.
The episode number is EPISODE_ID, or PART_NUMBER on the episode group.
The episode name is TITLE on the episode group.
A movie stores its title in TITLE.
A movie can also store that same title in SHOW. That does not make it a series.

Some MP4 converters also write a season and an episode number on a movie, for example SHOW `Cell`, TITLE `Cell`, SEASON_NUMBER `1`, EPISODE_ID `101`.
An episode whose title is the same as its show has those same tags.
The program interprets such a group as an episode, and shows a note on the file.
Pass `-m` (`-movies`) if all files are movies.
Pass `-e` (`-episodes`) if all files are episodes. TITLE is then kept as the episode title.
The note shows on each such file, also when its title is already correct.
