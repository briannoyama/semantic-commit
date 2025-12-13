# Semantic Commit

(For the lonely developer)

## Who is this for?

For small development use-cases (1 or maybe 2-3 developers) who want the benefits of [semantic-versioning](https://semver.org/) driven by [conventional commits](https://www.conventionalcommits.org/en/v1.0.0/), without having to setup or maintain continuous integration (CI) in their remote repository.

## Who is this not for?

Large teams working on a single repo at the same time. For this use-case, set up CI and use [semantic-release](https://github.com/semantic-release/semantic-release).

## Setup

First install binaries:

```bash
go install github.com/briannoyama/semantic-commit/...@latest
```

Next install semantic commitmsg + postcommit by calling the following in the base directory of a git project.

```bash
semantic-commit install
```

## How does it work?

When using `git commit -m "..."` semantic commit searches the commit for the following keywords:

- `BREAKING CHANGE:` triggers a major release. Creates a branch `v<Major+1>.0` before commit.
- `feat:` triggers a minor relase. Creates a branch `v<Major>.<Minor+1>` before commit.
- `fix:` triggers a patch. Attempts to apply the changes in the commit to every `v<Major>.<Minor>` branch where `Minor` is equal or greater to the current `Minor` branch for the current `Major` release.

Conventional commits are auto-tagged with their corresponding `v<Major>.<Minor>.<Patch>`, creating a "release". The commit messages are also added to the `CHANGELOG.md` file.

To push all branches and tags use (and/or alias):

```bash
git push --all
git push --tags
```
