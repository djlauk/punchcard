# Changelog

All notable changes to this project will be documented in this file.

## Unreleased

[Compare with v0.4.7](https://github.com/djlauk/punchcard/compare/v0.4.7...HEAD)

### Bug Fixes

- Write data file atomically ([6e061d6](https://github.com/djlauk/punchcard/commit/6e061d634705633f4df9f6074c7e0a44b3fd604d))
- Allow resuming the entry with id 0 ([9bceb81](https://github.com/djlauk/punchcard/commit/9bceb813495a75695713c16858992dfa44f13190))
- Escape quotes in CSV output ([70f211b](https://github.com/djlauk/punchcard/commit/70f211b9f48d6121c51b1698b2338279803aabb5))
- Show 0% instead of NaN in empty summaries ([9141568](https://github.com/djlauk/punchcard/commit/9141568d6615786a13aff301f3a1636d5f144566))
- Report broken or missing config files ([e81548c](https://github.com/djlauk/punchcard/commit/e81548cc02e3b8648c719d5c8cee3ac733cb15ed))
- Use --message instead of the nonexistent --note ([c529316](https://github.com/djlauk/punchcard/commit/c529316a7ac907ec7bbb2bd0f49248b20c578f9e))

### Build

- Update Go and all dependencies to latest ([d64f40d](https://github.com/djlauk/punchcard/commit/d64f40d64166b48e94a77a843859361ed4381187))

### Documentation

- Fix formatting in example config ([af21aa1](https://github.com/djlauk/punchcard/commit/af21aa11a57483d5817c505bfa396f335192c8f4))
- Generate the changelog with git-cliff ([bfa97d7](https://github.com/djlauk/punchcard/commit/bfa97d7cd1694c7383b0f67fc4eec91e7a0e6fda))

### Features

- Record exact times and round them in reports ([1d55530](https://github.com/djlauk/punchcard/commit/1d5553058b6aec258236fb9db6bda45331389c7f))
- Reject entries that overlap existing ones ([b285e87](https://github.com/djlauk/punchcard/commit/b285e87977856ffd76e31a7511388a501f1ae519))

### Refactor

- Return errors instead of exiting via log.Fatal ([3219bc2](https://github.com/djlauk/punchcard/commit/3219bc2e90d345aeaa9639c61902763624d66e44))

## 0.4.7 - 2020-09-02

[Compare with v0.4.6](https://github.com/djlauk/punchcard/compare/v0.4.6...v0.4.7)

### Features

- Round timestamps to multiples ([35167e0](https://github.com/djlauk/punchcard/commit/35167e0a6209f6929234c7de92ce952548f32ad5)), closes [#12](https://github.com/djlauk/punchcard/issues/12)

## 0.4.6 - 2020-05-22

[Compare with v0.4.5](https://github.com/djlauk/punchcard/compare/v0.4.5...v0.4.6)

### Features

- Add command report daily-totals ([6586a69](https://github.com/djlauk/punchcard/commit/6586a69131961e141849863098a0d41818c5e6b7)), closes [#11](https://github.com/djlauk/punchcard/issues/11)

## 0.4.5 - 2020-04-21

[Compare with v0.4.4](https://github.com/djlauk/punchcard/compare/v0.4.4...v0.4.5)

### Features

- Add option to list all work entries ([35e7c8a](https://github.com/djlauk/punchcard/commit/35e7c8af5ab125be498fdf032271038705b40a86)), closes [#10](https://github.com/djlauk/punchcard/issues/10)

## 0.4.4 - 2020-04-16

[Compare with v0.4.2](https://github.com/djlauk/punchcard/compare/v0.4.2...v0.4.4)

### Features

- Support resuming arbitrary work log entries ([426c9ab](https://github.com/djlauk/punchcard/commit/426c9ab11aca308074a81fae14499c4820f6d32c)), closes [#9](https://github.com/djlauk/punchcard/issues/9)

## 0.4.2 - 2020-04-08

[Compare with v0.4.1](https://github.com/djlauk/punchcard/compare/v0.4.1...v0.4.2)

### Features

- Add option --finish-current ([2d7da94](https://github.com/djlauk/punchcard/commit/2d7da94ed329b2f0765536c40863f37738792f90)), closes [#7](https://github.com/djlauk/punchcard/issues/7)
- Add aliases for primary commands ([e61297a](https://github.com/djlauk/punchcard/commit/e61297af01677ac2ba246277c032b88bee4d8519)), closes [#8](https://github.com/djlauk/punchcard/issues/8)

## 0.4.1 - 2020-04-08

[Compare with v0.4.0](https://github.com/djlauk/punchcard/compare/v0.4.0...v0.4.1)

### Features

- Support relative times ([a814f86](https://github.com/djlauk/punchcard/commit/a814f8623cf83fe829e2d62fa897ead64fe2993f)), closes [#5](https://github.com/djlauk/punchcard/issues/5)

## 0.4.0 - 2020-04-07

[Compare with v0.3.0](https://github.com/djlauk/punchcard/compare/v0.3.0...v0.4.0)

### Bug Fixes

- Fix parsing times ([c7118d6](https://github.com/djlauk/punchcard/commit/c7118d6e17c7673410701c66913d049ae17fec26))

### Features

- Add parsing relative dates ([e9819ac](https://github.com/djlauk/punchcard/commit/e9819ac86d7b6d1960839b0b096de2097b56c4d5))
- Make reports default to current day ([93152bd](https://github.com/djlauk/punchcard/commit/93152bde55e27bf8b22e44088c4b7de502b788c9))

### Miscellaneous Tasks

- Release version 0.4.0 ([0034286](https://github.com/djlauk/punchcard/commit/00342867afb42739990a6eda5d7c6477eedbef3b))

## 0.3.0 - 2020-03-23

[Compare with v0.1.0](https://github.com/djlauk/punchcard/compare/v0.1.0...v0.3.0)

### Bug Fixes

- Fix report summary ([0101255](https://github.com/djlauk/punchcard/commit/0101255fa3cd22ed21ccefadbd0c7141ec3c92e8)), fixes [#3](https://github.com/djlauk/punchcard/issues/3)

### Documentation

- Update CHANGELOG.md ([040178e](https://github.com/djlauk/punchcard/commit/040178ee25b9bebff17a957600d8e2a717e2b4de))

### Features

- Add new command project list ([20a79e3](https://github.com/djlauk/punchcard/commit/20a79e3f8bd24de138dbdb3fe8de46c86d4934c6)), fixes [#1](https://github.com/djlauk/punchcard/issues/1)
- Add new command project rename ([addcbbb](https://github.com/djlauk/punchcard/commit/addcbbbc437150f2b6f445c7d6724a99d71c0835)), fixes [#2](https://github.com/djlauk/punchcard/issues/2)

## 0.1.0 - 2020-03-19

### Miscellaneous Tasks

- Initial commit ([377a441](https://github.com/djlauk/punchcard/commit/377a4411880f6e1adedb80bf2b42131dbad5d742))

<!-- generated by git-cliff -->
