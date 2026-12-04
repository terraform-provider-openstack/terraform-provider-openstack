# Releasing

Releases follow [semantic versioning](https://semver.org): patch for bug
fixes, minor for new features, major for breaking changes. A major version
also changes the Go module path in `go.mod` (`/v3` → `/v4`).

## 1. Check that main is green

Run every functional workflow on `main` and wait for them to pass:

```shell
for wf in .github/workflows/functional-*.yml; do
  gh workflow run "$(basename "$wf")" --ref main
done
```

## 2. Open a release PR

- Add the new version on top of `CHANGELOG.md`:

  ```markdown
  ## 3.6.0 (15 January 2027)

  BREAKING CHANGES
  FEATURES
  IMPROVEMENTS
  BUG FIXES
  NOTES
  ```

  Only keep the sections that have entries. Add one line per merged PR since
  the last release, with a link:
  `* Add X to openstack_y ([#1234](https://github.com/terraform-provider-openstack/terraform-provider-openstack/pull/1234))`.
  `NOTES` is for dependency bumps, CI and other changes users don't see
  directly.
- For a minor or major release, update the version in the example in
  `docs/index.md` (`version = "~> 3.6.0"`).

## 3. Tag

After the release PR is merged:

```shell
git checkout main && git pull
git tag v3.6.0
git push origin v3.6.0   # the terraform-provider-openstack/terraform-provider-openstack remote
```

The `Release` workflow runs GoReleaser, which builds and signs the binaries and
creates a **draft** GitHub release.

## 4. Publish

On the draft release, check that the archives, `SHA256SUMS`, its signature
and the `manifest.json` are attached. Paste the `CHANGELOG.md` section as the
release notes and publish. The Terraform and OpenTofu registries pick the
release up after that.

## If the release workflow fails

Don't move or reuse a pushed tag: registries and users may already have seen
it. Fix the problem, release the next patch version, and add a note under the
failed version in `CHANGELOG.md`, as for `3.5.0`.
