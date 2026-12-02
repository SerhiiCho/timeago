# Release Notes v4

## v4.0.3 (2026-12-02)

- 🐛 Fixed concurrent `Parse` was able to repopulate translation cache with stale config. Closes [#60](https://github.com/SerhiiCho/timeago/issues/60) with help of [Beehtrix](https://github.com/Beehtrix).

## v4.0.2 (2026-12-01)

- 🐛 Fixed incorrect results and timestamp parsing on 32-bit architectures. Timestamps and time differences now stay in `int64`. Closes [#61](https://github.com/SerhiiCho/timeago/issues/61).
- 🐛 Fixed future dates created close to `time.Now()` showing one unit less because of sub-second drift in the time difference calculation. Closes [#63](https://github.com/SerhiiCho/timeago/issues/63).
- 🐛 Fixed month and year counts rounding up before a full duration elapsed. Month/year differences now use full time comparison instead of calendar-day-only comparison. Closes [#65](https://github.com/SerhiiCho/timeago/issues/65).
- 🐛 Fixed `Parse` errors for unsupported languages missing the `[Timeago]:` prefix and exposing the embedded language file path. The error now reads `[Timeago]: language "xx" is not supported`. Closes [#64](https://github.com/SerhiiCho/timeago/issues/64) with help of [Beehtrix](https://github.com/Beehtrix).

## v4.0.1 (2026-11-30)

- 🐛 Fixed timestamps near `int64` limits producing invalid negative month counts. `Parse` now returns an out-of-range error for timestamps outside the range `time.Unix` can represent. Closes [#62](https://github.com/SerhiiCho/timeago/issues/62).
- 🐛 Fixed `OptUpcoming` removing the `ago` suffix for past dates. It now only suppresses the suffix for future dates. This option will be removed in `v5.0.0` so don't use it, future dates are handled automatically so passing it doesn't add any value. Closes [#59](https://github.com/SerhiiCho/timeago/issues/59).

## v4.0.0 (2026-11-25)

Read the full [Migration guide](https://timeago.serhiicho.com/v4/upgrade) from `v3` to `v4`.

- 🐛 Fixed rounding up issues and inconsistencies, so everything is floored instead of rounded. Closes [#54](https://github.com/SerhiiCho/timeago/issues/54).
- 🐛 Fixed month and year calculations to use calendar boundaries instead of fixed-duration approximations, including month-end, leap-year and future-date cases.
- ⚠️ **BREAKING CHANGE**. Remove support for Go version `1.20`.
- ⚠️ **BREAKING CHANGE**. `Parse` now returns an error for `uint` and `uint64` timestamps greater than `math.MaxInt64` instead of silently wrapping to negative dates. Closes [#52](https://github.com/SerhiiCho/timeago/issues/52).
- ⚠️ **BREAKING CHANGE**. `Parse` now returns an error for invalid datetime strings instead of silently using the zero time and producing results like `292 years ago` which are misleading. Closes [#50](https://github.com/SerhiiCho/timeago/issues/50).

## [Release Notes v3](.github/CHANGELOGV3.md)
## [Release Notes v2](.github/CHANGELOGV2.md)
## [Release Notes v1](.github/CHANGELOGV1.md)
