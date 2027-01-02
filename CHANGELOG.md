# Changelog

This file records the changes in each release.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
The version numbers follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Fixed

- `make dist` builds the Debian packages when the repository is on a Windows drive in WSL.

## [1.3.4] - 2027-01-01

### Changed

- The build uses mkvgo v0.79.3.
- Each release has the build provenance bundle as `syncmkv_<version>.intoto.jsonl`.
- CodeQL scans the Go code and the workflows.
- Each workflow sets its token permissions at the top level.
- CI runs only the fuzz seed inputs. The full fuzz run is a separate weekly workflow, which you can also run by hand.

### Fixed

- `-apply` does not update a damaged file in place when the write is not safe. Before, the write could erase the media in the file. Such a file needs `-rewrite`.
- `-apply` updates a file that has a short run of null bytes between elements. Before, the file gave the error "invalid VINT: leading zero byte".
- A full rewrite (`-rewrite`) keeps the languages and flags of chapters, and the flags and codec state of blocks.

## [1.3.3] - 2026-12-16

### Added

- Status badges in `README.md` for CI, the release workflow, the latest release, downloads, winget, Homebrew, APT, the license, and the OpenSSF Scorecard.
- Build provenance attestations for each release archive and Debian package. Verify a download with `gh attestation verify <file> -R IDisposable/syncmkv`.
- `SECURITY.md` with how to report a vulnerability and how to verify a download.
- `AGENTS.md` with the rules for AI coding agents, and a README section on how the project is built.
- Fuzz tests for the path and title rules, and `make fuzz`.
- CI runs `govulncheck` and a short fuzz run. Dependabot updates Go modules and GitHub Actions each week. OpenSSF Scorecard runs each week.

### Changed

- `-show-title-is-movie` is now `-movies`, and `-show-title-is-episode` is now `-episodes`. The short options `-m` and `-e` do not change.
- The build uses Go 1.27.5.

### Fixed

- The release workflow does not fail when the package is not yet in winget-pkgs. The winget job skips the submit and writes a notice.

## [1.3.2] - 2026-12-16

### Fixed

- A file below a season folder with no episode number in its name, such as `Season 09/Featurettes/Clara's Journey!.mkv`, gets its file name as the title. Before, it was skipped with "episode title is missing". With `-s` it is still skipped, because the episode number is missing.

## [1.3.1] - 2026-12-16

### Added

- `CHANGELOG.md` in the release archives, and `/usr/share/doc/syncmkv/changelog.gz` in the Debian packages.
- The text of each GitHub release is the section of this file for its version.

## [1.3.0] - 2026-12-16

### Added

- Short options: `-a`, `-s`, `-r`, `-m`, `-e`, `-t`, `-n`, `-v`, `-V`, `-h`.
- Each long option also starts with two dashes, such as `--apply`.
- `-verbose` is the long name of `-v`.
- `-m` (`-show-title-is-movie`) interprets every file as a movie. It ignores SHOW, season, and episode tags, and reads the path as a movie. The movie title is the first TITLE at the movie level, not a collection title.
- `-e` (`-show-title-is-episode`) interprets every file as an episode. The path can give the show, season, and episode number. An episode title that is the same as the show name is kept.
- `-t` (`-mark`) adds CONTENT_TYPE `Movie` or `TV Show` to a file that has none. It needs `-m` or `-e`. It never changes or removes a tag.
- Notes on files that can be a movie or an episode, on episodes whose title is the same as the show name, and on files that `-m` or `-e` makes a different kind.

### Changed

- A file with CONTENT_TYPE `Movie` or `TV Show` is interpreted as with `-m` or `-e`. An option overrides the tag.
- A file with a note is listed also when its title is already correct.

## [1.2.3] - 2026-12-15

### Changed

- The build uses the released mkvgo v0.77.0 in place of a patched copy.

## [1.2.2] - 2026-12-14

### Fixed

- A title that does not fit in the header is found by the mkvgo error type, not by the error text.

## [1.2.1] - 2026-12-14

### Added

- Homebrew formula in the tap `IDisposable/tap`, for macOS and Linux.
- Debian packages for amd64 and arm64.
- APT repository at `https://idisposable.github.io/syncmkv`.

## [1.2.0] - 2026-12-14

### Added

- winget package `IDisposable.syncmkv`.
- MIT license.

### Changed

- The archives hold their files at the root, with no version folder.

## [1.1.0] - 2026-12-14

### Added

- `-version` shows the program version.
- Release archives for Linux, macOS, and Windows, on amd64 and arm64.

### Fixed

- A full rewrite (`-rewrite`) keeps the target level of each tag. Before, an episode lost its episode title and number.
- A `_` in a file name matches any one character in the title, because a file name cannot hold some characters. `What Time_` matches the title `What Time?`.

## [1.0.0] - 2026-10-11

### Added

- First release.

[Unreleased]: https://github.com/IDisposable/syncmkv/compare/v1.3.4...HEAD
[1.3.4]: https://github.com/IDisposable/syncmkv/compare/v1.3.3...v1.3.4
[1.3.3]: https://github.com/IDisposable/syncmkv/compare/v1.3.2...v1.3.3
[1.3.2]: https://github.com/IDisposable/syncmkv/compare/v1.3.1...v1.3.2
[1.3.1]: https://github.com/IDisposable/syncmkv/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/IDisposable/syncmkv/compare/v1.2.3...v1.3.0
[1.2.3]: https://github.com/IDisposable/syncmkv/compare/v1.2.2...v1.2.3
[1.2.2]: https://github.com/IDisposable/syncmkv/compare/v1.2.1...v1.2.2
[1.2.1]: https://github.com/IDisposable/syncmkv/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/IDisposable/syncmkv/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/IDisposable/syncmkv/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/IDisposable/syncmkv/releases/tag/v1.0.0
