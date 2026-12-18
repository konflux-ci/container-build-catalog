# Changelog

<!-- Format guidelines: https://keepachangelog.com/en/1.1.0/#how -->

## Unreleased

<!--
When you make changes without bumping the version right away, document them here.
If that's not something you ever plan to do, consider removing this section.
-->

*Nothing yet.*

## 0.4.2

### Changed

- Updated Konflux Build CLI from 1.0.1 to [1.2.1][kbc-1.2.1].

[kbc-1.2.1]: https://github.com/konflux-ci/konflux-build-cli/blob/main/CHANGELOG.md#121---2026-12-15

## 0.4.1

### Changed

- Mobster version bumped from 1.2.1 to 2.4.0.

## 0.4

### Added

- `IMAGE_PLATFORM_MAP` parameter: optional per-image platform mapping
  (`imageRef=os/arch` entries) passed to `konflux-build-cli` as
  `--image-platform-map`. This sets the platform on each index entry explicitly,
  which is required for OCI artifacts whose empty config carries no platform
  information (e.g. disk images), where the platform would otherwise be null.
  When empty (the default), behaviour is unchanged.

## 0.3.1

### Fixed

- Export `SBOM_SKIP_VALIDATION` into the step environment so the create-sbom step honors the parameter.
The parameter did nothing before. Now it works as expected.

## 0.3

### Changed

- The task now uses `konflux-build-cli` for the build step instead of an inline bash
  implementation. This provides more robust error handling and simplified maintenance.
- When `ALWAYS_BUILD_INDEX` is `false` and multiple images are provided, the task now
  creates an image index instead of failing. The previous behavior (failing with an error)
  was not useful.
- Image reference validation is now stricter and will fail earlier for invalid formats.

### Removed

- `COMMIT_SHA` parameter (was not used by the task implementation)
- `IMAGE_EXPIRES_AFTER` parameter (was not used by the task implementation)

## 0.2

### Added

- Started tracking changes in this file.
