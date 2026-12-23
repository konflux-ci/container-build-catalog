# Changelog

<!-- Format guidelines: https://keepachangelog.com/en/1.1.0/#how -->

## Unreleased

<!--
When you make changes without bumping the version right away, document them here.
If that's not something you ever plan to do, consider removing this section.
-->

*Nothing yet.*

## 0.6.0

### Added

- Optional `IMAGE_EXPIRES_AFTER` parameter to set the source image's Quay
  expiration label.

## 0.5.0

### Changed

- The task runs the Konflux Build CLI instead of the Python `source_build.py`.
  Finding the base image moved into the same step, so the separate
  `get-base-images` step is gone and the task has a single step.

The parameters, results and workspace are unchanged.

### Removed

- The task no longer writes `source_build_result.json` to the workspace. Its
  only reader was the `summary` task, which has been removed.

## 0.4.1

### Changed

- Version bump to stay aligned with `source-build-oci-ta`. No change to task behavior.

## 0.4.0

### Changed

- Renamed workspace directory `$(workspaces.workspace.path)/cachi2` to `$(workspaces.workspace.path)/prefetch`.

Requires `prefetch-dependencies` >= 0.11.0

## 0.3.2

### Fixed

- Cargo prefetched dependencies are now included in the source image. They are
  vendored as unpacked source trees rather than archives, so previously they
  were missed by the archive-type filter and left out of the source image.

## 0.3.1

### Changed

- Nothing. Started using semver specification for version labels.

## 0.3

### Added

- BREAKING: new required parameter: `BINARY_IMAGE_DIGEST`.

  For pipelines that include the `build-image-index` task, pass its result to this param:

  ```yaml
  - name: BINARY_IMAGE_DIGEST
    value: "$(tasks.build-image-index.results.IMAGE_DIGEST)"
  ```

  For those that don't, pass the result from the `build-container` task instead:

  ```yaml
  - name: BINARY_IMAGE_DIGEST
    value: "$(tasks.build-container.results.IMAGE_DIGEST)"
  ```

  *Note: the MintMaker PR updating source-build to v0.3 should apply these changes automatically.*

- Started tracking changes in this file.
