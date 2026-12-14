# syncmkv

syncmkv sets the segment title inside each MKV file.
Players such as VLC show this title.
The program does not rename the file.

The title comes from the tags in the file.
MKV Tag Editor writes those tags.
A movie uses the movie title.
A TV episode uses the episode title.
Pass `-series` to use `Series - S01E01 - Episode Title` instead.

When a tag is missing, the program reads the folder name and the file name.

The program does not write a file until you pass `-apply`.
`-apply` updates the header in place.
Pass `-rewrite` as well when a longer title does not fit in the header.
Without `-rewrite`, that file is skipped.

## Download

On Windows, install with winget:

```sh
winget install IDisposable.syncmkv
```

The GitHub Releases page has builds for Linux, macOS, and Windows, on amd64 and arm64.
Each archive contains the `syncmkv` program, this file, and `LICENSE`.
`checksums.txt` has the SHA-256 of each archive.

## Release

Push a tag that starts with `v`. The release workflow tests the code, builds each archive, and makes the GitHub release.

```sh
git tag v1.0.0
git push origin v1.0.0
```

A tag with a hyphen, such as `v1.1.0-rc1`, makes a prerelease.
`syncmkv -version` shows the tag of the build.

For a release that is not a prerelease, the workflow also opens a pull request on [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs) for the new version.
This step needs the repository secret `WINGET_TOKEN`, a classic personal access token with `public_repo` scope, and a fork of winget-pkgs in the owner account.
Without the secret, the step does nothing.

## Build

The program needs Go 1.27.1.
It uses the `mkvgo` module to read and write Matroska files.

```sh
go build -o bin/syncmkv ./cmd/syncmkv
```

`make build` also sets the version from `git describe`. Set `VERSION=...` to use a different version.

| Target | Result |
| --- | --- |
| `make cross` | A build for each release platform in `bin/<package>/` |
| `make dist` | The release archives and `checksums.txt` in `bin/dist/` |
| `make clean` | Removes `bin/` |

`make dist` needs `zip`, `tar`, and `sha256sum`.

## Use

```sh
syncmkv /path/to/videos
syncmkv -apply /path/to/videos
```

A directory includes MKV files in its subdirectories.
The top directory does not need to contain an MKV file.
No path means the current directory.

## Title text

Movie: `Flyboys`

The year in parentheses is left out. `A View to a Kill (1985)` becomes `A View to a Kill`.
A part number stays. `The Weight (1)` stays `The Weight (1)`.

TV episode: `Under the Night (1)`

With `-series`: `Andromeda - S01E01 - Under the Night (1)`

## Tags

The show title is a TITLE tag in its own tag group.
The season number is PART_NUMBER in its own tag group, or SEASON_NUMBER.
The episode number is EPISODE_ID, or PART_NUMBER on the episode group.
The episode name is TITLE on the episode group.
A movie stores its title in TITLE.
A movie can also store that same title in SHOW. That does not make it a series.
