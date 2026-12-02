# Changelog

<!-- Format guidelines: https://keepachangelog.com/en/1.1.0/#how -->

<!--
Regular Hermeto updates should use patch task version bumps.
Use a minor task version bump only when it provides a significant user-facing update.
-->

## Unreleased

<!--
When you make changes without bumping the version right away, document them here.
If that's not something you ever plan to do, consider removing this section.
-->

*Nothing yet.*

## 0.12.2

### Changed

- Right-size TA/prefetch resources after repo pin `hack/generate-ta-tasks.sh` → `ta-generator@v1.2.0` (KONFLUX-14361 / KONFLUX-16476).
- `use-trusted-artifact`: `2Gi`/`350m` via recipe `additionalSteps`.
- `create-trusted-artifact`: `8Gi`/`1100m` (req=lim, no `limits.cpu`).
- `prefetch-dependencies`: `6Gi`/`1950m` (inherits from base).

## 0.12.1

- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.65.1>
- Fixes [CVE-2026-135765](https://github.com/hermetoproject/hermeto/security/advisories/GHSA-fx94-7jj8-99cw) (GHSA-fx94-7jj8-99cw, High, CVSS 8.1): Yarn workspace focus runs lifecycle scripts from nested workspaces
- Fixes [CVE-2026-135766](https://github.com/hermetoproject/hermeto/security/advisories/GHSA-xwf3-xg63-p59r) (GHSA-xwf3-xg63-p59r, High, CVSS 8.2): pnpm backend follows `.npmrc` symlink, leaking files outside the source tree
- Fixes [CVE-2026-135767](https://github.com/hermetoproject/hermeto/security/advisories/GHSA-fwc7-5v7f-vgm4) (GHSA-fwc7-5v7f-vgm4, High, CVSS 7.4): dependency confusion in bundler backend when a registry proxy is configured
- Also bundles Hermeto 0.65.0 - <https://github.com/hermetoproject/hermeto/releases/tag/0.65.0>
- Hermeto 0.63 and 0.64 images were released only on amd64, starting with 0.65.1, they are released on arm64 as well again.

## 0.12.0

### Changed

- Prefetch output uses `/prefetch` and `prefetch.env` instead of `/cachi2` and
  `cachi2.env`. `cachi2.env` is no longer written; only `prefetch.env` and
  `prefetch-env.json` are produced.
- If your Dockerfile (or scripts it calls) references `/cachi2/cachi2.env` or
  `/cachi2/output`, update them to `/prefetch/prefetch.env` and `/prefetch/output`.
- With matching buildah versions, the old `/cachi2/...` paths still work for a
  limited time; they will be removed in a future release.

Requires `buildah-oci-ta` >= 0.15.0

## 0.11.2

Default log level changed from `debug` to `info`.

## 0.11.1

- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.64.0>

## 0.11.0

### Changed

- Renamed Trusted Artifact result `CACHI2_ARTIFACT` to `PREFETCH_ARTIFACT`.
- Renamed Trusted Artifact path `/var/workdir/cachi2` to `/var/workdir/prefetch`.

Recommended to use `buildah-oci-ta` >= 0.14.0 and `source-build-oci-ta` >= 0.4.0 for naming
consistency of the result.

## 0.10.4

<!-- Hermeto's minor reflects a Python version bump -> does not warrant a task minor version bump. -->
- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.63.0>

## 0.10.3

- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.62.0>

## 0.10.2

- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.61.1>

## 0.10.1

### Changed

- When `input` is empty, only run the `skip-ta` step and skip other steps
- Use `quay.io/konflux-ci/task-runner` for the `skip-ta` step instead of `ubi-minimal`

## 0.10.0

- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.61.0>

## 0.9.0

### Added

- Added optional `pip-index-url` parameter to pass `PIP_INDEX_URL` to Hermeto for pip dependency prefetch.
  When set, this URL is used as a fallback package index when `requirements.txt` does not specify `--index-url`.
  To use this parameter, add `pip-index-url` (type: string, default: `""`) to your pipeline params
  and pass it to the prefetch-dependencies task.

## 0.8.0

- Add Bundler and Cargo package registry proxy support - <https://github.com/konflux-ci/konflux-build-cli/pull/229>

## 0.7.1

- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.60.1>
- Fixes [GHSA-rfhj-wcpf-9jcx](https://github.com/hermetoproject/hermeto/security/advisories/GHSA-rfhj-wcpf-9jcx)
- Fixes [GHSA-rpww-j58f-22xr](https://github.com/hermetoproject/hermeto/security/advisories/GHSA-rpww-j58f-22xr)
- Fixes [GHSA-pxcg-wp85-mcrg](https://github.com/hermetoproject/hermeto/security/advisories/GHSA-pxcg-wp85-mcrg)
- Fixes [GHSA-wx26-fvpq-v9rp](https://github.com/hermetoproject/hermeto/security/advisories/GHSA-wx26-fvpq-v9rp)

## 0.7.0

- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.60.0>
- The `.repo` file for RPM dependencies is now named `hermeto.repo` instead of `cachi2.repo`

## 0.6.0

- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.59.0>

## 0.5.0

- Hermeto release - <https://github.com/hermetoproject/hermeto/releases/tag/0.58.0>

## 0.4.1

### Fixed

- Mount the `trusted-ca` volume in the `use-trusted-artifact` and `create-trusted-artifact` steps.
  Previously, the mount was missing, which means the task did not support container registries
  with certificates signed by a private/self-signed CA.

## 0.4.0

- Hermeto releases from 0.55.0 to 0.57.1 - <https://github.com/hermetoproject/hermeto/compare/0.55.0...0.57.1>

## 0.3.2

- Added `enable-package-registry-proxy` parameter to enable use of the package registry proxy when prefetching dependencies.
- Added `SERVICE_CA_TRUST_CONFIG_MAP_NAME` and `SERVICE_CA_TRUST_CONFIG_MAP_KEY` parameters to mount the OpenShift service CA for verifying TLS connections to in-cluster services such as the package registry proxy.

## 0.3.1

### Added

- In addition to the `cachi2.env` file, the output directory will also have
  a `prefetch.env` file.
  - Both files have the same content, `prefetch.env` is the primary one.
    `cachi2.env` stays for now, for backwards compatibility with existing Tasks.
- In addition to the `*.env` files, the output directory will also have
  a `prefetch-env.json` file.
  - This will enable future versions of the buildah Task to inject prefetch environment
    variables without any invasive editing of the containerfile.

## 0.3

- Removed deprecated `dev-package-managers` parameter.
- Switched from bash implementation to Konflux Build CLI.
