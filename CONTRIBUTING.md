# Contributing

Thanks for considering a contribution to `entitlements-api`.

The [SweetRPG contribution policy](https://github.com/sweetrpg/.github/blob/master/CONTRIBUTING.md)
applies to this repo. Read it first: it covers signing, commit messages, AI-assisted work, review,
and credit. **All commits must be signed**, with a signature GitHub shows as Verified; we can't
merge a PR without that. This file covers what is specific to `entitlements-api`.

## Branching

This repo follows the sweetrpg platform's git-flow convention (`docs/git-flow.md` in
`sweetrpg/platform`):

* `develop` is the integration branch. All feature and fix branches merge here.
* `master` reflects the latest released state. Nothing is committed here directly.
* Branch names: `feature/<description>` for new functionality, `fix/<description>` for bug
  fixes, `hotfix/<description>` for urgent fixes to a released version.

```bash
git checkout develop
git pull
git checkout -b feature/my-change
# ... work, commit ...
git push -u origin feature/my-change
# open a PR: feature/my-change -> develop
```

## Running checks locally

```bash
test -z "$(gofmt -l .)"
go vet ./...
go test -race ./...
```

## Releases

Versions are tagged from `master` via the "Prepare Release" workflow (`workflow_dispatch`),
which opens a `release/<version>` PR with an updated `CHANGELOG.md` for review before tagging.
