# Releasing the SDK packages

The SDK packages under `sdks/js/` (`@geto11y/core`, `@geto11y/node` and `@geto11y/browser`) are published to npm with [Changesets](https://changesets.dev), apart from the binary. Each package has its own version and follows [semantic versioning](https://semver.org): a release bumps only the packages that changed, plus a patch of those that depend on them. `@geto11y/node` and `@geto11y/browser` depend on the exact version of `@geto11y/core` they were released with.

A release of a package leaves a git tag `<name>@<version>`, such as `@geto11y/core@0.1.0`, and a GitHub release of the same name with its entry of `CHANGELOG.md`. The tags `vX.Y.Z` and their releases belong to the binary ([`release.yml`](../.github/workflows/release.yml)).

## One-time setup

These steps are manual, and the workflow fails without them.

1. **Reserve the `@geto11y` organization on npm**, at [npmjs.com/org/create](https://www.npmjs.com/org/create), on the free plan. The free plan only allows public packages, which is what [`.changeset/config.json`](../.changeset/config.json) publishes (`"access": "public"`).
2. **Create a granular access token** in the npm account, under _Access Tokens_: read and write permission, limited to the `@geto11y` scope, with the option to bypass two-factor authentication, since the workflow cannot answer a one-time password.
3. **Save it as the `NPM_TOKEN` secret** of the repository: `gh secret set NPM_TOKEN`.
4. **Let the workflow open pull requests**: in _Settings > Actions > General_, enable "Allow GitHub Actions to create and approve pull requests".

The token expires 7 days after it is created. Before a release, if the last token is older than that, repeat steps 2 and 3: the workflow fails at the publish step with an expired token.

## Releasing a change

1. In the pull request that changes a package, run `pnpm changeset`, choose the packages and the bump (patch, minor or major), and write the line that goes into the changelog. Commit the file it adds under `.changeset/`.
2. When the pull request is merged into `main`, [`sdk-js.yml`](../.github/workflows/sdk-js.yml) opens the pull request "Version Packages", or updates it. It holds the new versions and the `CHANGELOG.md` of each package, and it collects every changeset merged since the last release.
3. Merging "Version Packages" publishes the packages: the workflow builds and tests them, publishes to npm each version that is not there yet, pushes the tags and creates the GitHub releases.

A change that needs no release, such as one to the tests, needs no changeset.

## The first release

The three packages went out at `0.1.0` without a changeset, since they were at that version and not on npm: a changeset would have bumped them first.

That first release has no `CHANGELOG.md` to take the notes from, so its three GitHub releases were written by hand.

`pnpm changeset publish-plan` lists what a push to `main` would publish.
