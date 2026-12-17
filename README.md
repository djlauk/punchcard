# punchcard

A simple CLI for tracking time.

## Getting started

Create a configuration file in `$HOME/.punchcard.yaml`:

```yaml
# ~/.punchcard.yaml
# configuration for punchcard
storage:
  data: ~/punchcard/data.yaml

# round start and end times in reports to the nearest multiple of this duration
# (times are always recorded exactly; use `report ... --exact` to see them)
# for details on the format see https://pkg.go.dev/time#ParseDuration
roundTimestampsTo: 15m
```

Run the commands for instructions and/or examples:

```
punchcard help

punchcard examples
```

## Developer documentation

Some short information on how to keep this going. (Because I tend to forget these things.)

### Contributing

1.  Create an issue.
1.  Fork the repository.
1.  Run tests (all should be OK): `go test ./...`
1.  Write tests.
1.  Run tests (some should fail).
1.  Implement fix / feature.
1.  Run tests (all should be OK again).
1.  Commit, push and send a pull request, referencing the issue from step 1.

### Releasing a new version

I use [git-cliff](https://git-cliff.org/) to generate the [CHANGELOG](./CHANGELOG.md) from the [conventional commits](https://www.conventionalcommits.org/).

1.  Run `git cliff --bumped-version`. Note the next version number, e.g. `v0.5.0`.
1.  Set the version number in `cmd/root.go` (without the `v`).
1.  Run `git cliff --unreleased --tag v0.5.0 --prepend CHANGELOG.md`.
1.  Run `git commit -am "chore(release): 0.5.0"`.
1.  Run `git tag -a v0.5.0 -m "chore(release): 0.5.0"`.
1.  Run `git push --follow-tags origin master`.

## LICENSE

GPLv3 (or later). See file [LICENSE](./LICENSE) for the full license text.
