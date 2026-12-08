# Releasing the SDK packages

The SDK packages under `sdks/js/` (`@geto11y/core`, `@geto11y/node` and `@geto11y/browser`) are published to npm with [Changesets](https://changesets.dev), apart from the binary. Each package has its own version and follows [semantic versioning](https://semver.org): a release bumps only the packages that changed, plus a patch of those that depend on them. `@geto11y/node` and `@geto11y/browser` depend on the exact version of `@geto11y/core` they were released with.

A release of a package leaves a git tag `<name>@<version>`, such as `@geto11y/core@0.1.0`, and a GitHub release of the same name with its entry of `CHANGELOG.md`. The tags `vX.Y.Z` and their releases belong to the binary ([`release.yml`](../.github/workflows/release.yml)).

## One-time setup

These steps are manual, and the workflow fails without them.

1. **Reserve the `@geto11y` organization on npm**, at [npmjs.com/org/create](https://www.npmjs.com/org/create), on the free plan. The free plan only allows public packages, which is what [`.changeset/config.json`](../.changeset/config.json) publishes (`"access": "public"`).
2. **Add the trusted publisher of each package.** In the settings of `@geto11y/core`, `@geto11y/node` and `@geto11y/browser` on npmjs.com, under _Trusted Publisher_, choose GitHub Actions with the owner `joansgarcia`, the repository `o11y` and the workflow `sdk-js.yml`, and no environment.
3. **Let the workflow open pull requests**: in _Settings > Actions > General_, enable "Allow GitHub Actions to create and approve pull requests".

With [trusted publishing](https://docs.npmjs.com/trusted-publishers) there is no npm token: the `publish` job of the workflow proves to npm, with a short-lived OIDC token, that it runs from `sdk-js.yml` of this repository. Only that job has `id-token: write`; the packages are built and packed in another one, without credentials.

A new package cannot be released this way the first time, since npm only takes a trusted publisher for a package that exists. Publish its first version by hand, with `pnpm publish` from its directory after `npm login`, and then add its trusted publisher.

## Releasing a change

1. In the pull request that changes a package, run `pnpm changeset`, choose the packages and the bump (patch, minor or major), and write the line that goes into the changelog. Commit the file it adds under `.changeset/`.
2. When the pull request is merged into `main`, [`sdk-js.yml`](../.github/workflows/sdk-js.yml) opens the pull request "Version Packages", or updates it. It holds the new versions and the `CHANGELOG.md` of each package, and it collects every changeset merged since the last release.
3. Merging "Version Packages" publishes the packages: the workflow builds and tests them, publishes to npm each version that is not there yet, pushes the tags and creates the GitHub releases.

A change that needs no release, such as one to the tests, needs no changeset.

## The first release

The three packages went out at `0.1.0` without a changeset, since they were at that version and not on npm: a changeset would have bumped them first. That release used an npm token, since a trusted publisher needs the package to exist, and has no `CHANGELOG.md` to take the notes from, so its three GitHub releases were written by hand.

That first release has no `CHANGELOG.md` to take the notes from, so its three GitHub releases were written by hand.

`pnpm changeset publish-plan` lists what a push to `main` would publish.
