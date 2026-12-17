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

I use [git-cliff](https://git-cliff.org/) to generate the [CHANGELOG](./CHANGELOG.md) from the [conventional commits](https://www.conventionalcommits.org/) and to determine the next version number.
The version shown by `punchcard --version` comes from the git tag; there's no version number to update in the code.

Run these steps in Git Bash:

1.  Check that everything is fine:

    ```sh
    go vet ./... && go test ./... && go run golang.org/x/vuln/cmd/govulncheck@latest ./...
    ```

1.  Determine the next version (e.g. `v0.5.0`):

    ```sh
    v=$(git cliff --bumped-version) && echo "$v"
    ```

1.  Update the changelog, commit and tag:

    ```sh
    git cliff --bump -o CHANGELOG.md
    git add CHANGELOG.md
    git commit -m "chore(release): ${v#v}"
    git tag -a "$v" -m "chore(release): ${v#v}"
    ```

1.  Publish: `git push --follow-tags origin master`

## LICENSE

GPLv3 (or later). See file [LICENSE](./LICENSE) for the full license text.
