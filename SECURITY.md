# Security

## Supported versions

Only the latest release gets fixes.

## Report a vulnerability

Do not open a public issue.
Use [Report a vulnerability](https://github.com/IDisposable/syncmkv/security/advisories/new) on the Security tab.
Give the version, the operating system, the command, and the steps to reproduce.

You get an answer within 7 days.

## Verify a download

Each release archive and Debian package has a build provenance attestation from the release workflow.

```sh
gh attestation verify syncmkv_v1.3.2_linux_amd64.tar.gz -R IDisposable/syncmkv
```

The release also has the attestation bundle, `syncmkv_<version>.intoto.jsonl`, for offline checks with `gh attestation verify <file> -R IDisposable/syncmkv --bundle <bundle>`.
`checksums.txt` in each release has the SHA-256 of each file.
The APT repository is signed with the key at `https://idisposable.github.io/syncmkv/syncmkv.gpg`.
