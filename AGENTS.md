# Agent instructions

Rules for AI coding agents that work in this repository.

## Project

syncmkv is a Go command that sets the segment title of MKV files from their tags or their path.

| Path | Contents |
| --- | --- |
| `cmd/syncmkv` | Entry point |
| `internal/batch` | Options, the file walk, and the read and write of each file |
| `internal/name` | Title rules from tags and from the path |
| `packaging/homebrew` | Homebrew formula template |
| `.github/workflows` | CI, release, and package channel workflows |

## Before a change is done

Run each of these. All must pass.

```sh
gofmt -l .
go vet ./...
go test ./...
```

For a change to `internal/name`, also run `make fuzz FUZZTIME=10s`.

## Code

- Add or change a test for each change in behavior.
- Keep the dependencies to the Go standard library and `mkvgo`. Ask before you add a module.
- Comments tell what is not clear from the code. Do not write history in comments.

## Text

- Write comments, documentation, help text, and messages in ASD-STE100 Simplified English, with American spelling.
- Use the Oxford comma: `A, B, and C`.
- Do not use em-dashes, en-dashes, arrows, or emoji.
- Add each change that a user can see to the `[Unreleased]` section of `CHANGELOG.md`. Do not change a released section.
- When an option changes, update the help text in `internal/batch`, `README.md`, and the tests.

## Limits

- Do not push, tag, or make a release. The maintainer does these.
- Do not change the workflows that publish packages unless the task is about them.
- Do not add secrets, tokens, keys, or personal data to any file.
