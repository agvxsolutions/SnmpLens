# This fork

`agvx` is the original's latest release with changes of its own, and every release of this repository is made from it.
`main` is the original's, untouched: a contribution to the original starts there.

- **Taking a release of the original** is a merge of its tag into `agvx`, never a rebase: the branch is published.
- **A version has the original's first two numbers and a last one from 100**: `v1.19.100`, `v1.19.101`, then
  `v1.20.100`. A suffix (`v1.19.0-agvx.1`) would be a pre-release, older than `v1.19.0` and never offered.
- **Never push the original's tags here** (`git push --tags`): each `v*` pushed starts `release.yml`.
- **A build is updated from this repository and by this repository's key alone** (`pkg/updater/home.go`, `verify.go`),
  which `home_test.go` holds through a merge. The private key is in no file of the repository: it is the secret
  `UPDATER_PRIVATE_KEY` of the environment `release`.
- A release is tried first: `gh workflow run release.yml --ref agvx -f version=vX.Y.1NN` builds every package and
  publishes nothing.
- **No macOS here**: neither `ci.yml` nor `release.yml` has its line of the matrix, nor the release its packages, since
  a runner for it was waited for longer than all the rest took. The steps that package it stay, run by nothing, so that a merge has less to
  settle. A merge that brings the lines back is to be undone there.
