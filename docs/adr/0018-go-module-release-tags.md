# 0018 — Go module release tags carry built admin assets

- Status: accepted
- Date: 2026-12-21

## Context

The Go module `github.com/igorkrosh/root-cms/backend` is fetched from git tags,
and its binary embeds `backend/public/build`. Development branches ignore that
directory, so a plain tag on `main` gives clients a module without the admin
panel.

## Decision

- A release is a detached child commit of a `main` commit that adds
  `backend/public/build` (manifest and assets), tagged `backend/vX.Y.Z`.
- `infrastructure/scripts/release-module.sh <version>` creates a temporary
  worktree from `HEAD`, runs `npm ci` and `npm run build`, commits the built
  directory with `git add -f`, verifies the tag tree contains the manifest, and
  creates an annotated tag. It never pushes.
- `main` stays source-only; the release commit is reachable through its tag and
  is not merged back. The script refuses a dirty tree, an existing tag or a
  build without a manifest or assets.
- The same version is used for the Go module and the runtime image.

## Consequences

- Clients fetch a complete module with `go get
  github.com/igorkrosh/root-cms/backend@vX.Y.Z`; no Node build is needed on the
  client for core assets.
- Release commits carry build artifacts only in their tagged history, not on
  `main`. Deleting a release tag can leave its commit unreachable; stable tags
  are kept.
- The tag push is still a deliberate step (`git push origin backend/vX.Y.Z`).

## Alternatives

- Commit `public/build` to `main` — rejected: ordinary commits would carry
  generated files.
- Build assets in the client module — rejected: clients would need Node and the
  core source, defeating the embedded single-binary model.
