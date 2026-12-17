# Changelog

## Unreleased

<!--
When you make changes without bumping the version right away, document them here.
If that's not something you ever plan to do, consider removing this section.
-->

*Nothing yet.*

## 0.4.5

- Updated Konflux Build CLI from 1.0.1 to [1.2.1][kbc-1.2.1].

[kbc-1.2.1]: https://github.com/konflux-ci/konflux-build-cli/blob/main/CHANGELOG.md#121---2026-12-15

## 0.4.4

- Pipeline upgrade: Add sast-crypto-scan task into build pipeline.

## 0.4.3

- Pipeline upgrade: Add opt-in reproducibility parameters `source-date-epoch`, `rewrite-timestamp`, and `omit-history` at pipeline level, wired into the buildah build task

## 0.4.2

- Pipeline upgrade: Remove PipelineRun parameter `sast-target-dirs` with invalid attributes from PipelineRun `.spec.params` definition

## 0.4.1

- Pipeline upgrade: Promote `TARGET_DIRS` parameter from SAST task level to pipeline level as `sast-target-dirs`

## 0.4

- Task started using konflux build cli instead of bash script.

## 0.3

- Remove params `image-url`, `rebuild` and `skip-checks`
- Remove task result `build`
