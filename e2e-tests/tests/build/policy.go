package build

// Sorted alphabetically.
// See the Conforma release policy docs: https://conforma.dev/docs/policy/release_policy.html
const allowedPackageSources = "sbom_spdx.allowed_package_sources"
const baseImagePermittedIbmJava = "base_image_registries.base_image_permitted:docker.io/library/ibmjava"
const baseImagePermittedNode = "base_image_registries.base_image_permitted:docker.io/library/node"
const baseImagePermittedPython = "base_image_registries.base_image_permitted:quay.io/devfile/python"
const baseImagePermittedRustBuilder = "base_image_registries.base_image_permitted:quay.io/konflux-ci/rust-builder"
const baseImagePermittedYarn4 = "base_image_registries.base_image_permitted:quay.io/konflux-ci/yarn4-nodejs22-ubi9-minimal"
const cve = "cve"
const cveResultsFound = "cve.cve_results_found"
const erredEcosystemCertPreflightChecks = "test.no_erred_tests:ecosystem-cert-preflight-checks"
const failedEcosystemCertPreflightChecks = "test.no_failed_tests:ecosystem-cert-preflight-checks"
const hermeticTask = "hermetic_task"
const hermetoAttributionRequired = "sbom_spdx.hermeto_attribution_required"
const imageBuiltByTrustedTask = "slsa_build_scripted_build.image_built_by_trusted_task"
const requiredTpaScan = "tasks.required_tasks_found:tpa-scan"
const requiredUntrustedTaskFound = "tasks.required_untrusted_task_found"
const rpmRepos = "rpm_repos"
const skippedSastCryptoScan = "test.no_skipped_tests:sast-crypto-scan"
const skippedSastCryptoScanOciTa = "test.no_skipped_tests:sast-crypto-scan-oci-ta"
const skippedSastSnykCheck = "test.no_skipped_tests:sast-snyk-check"
const skippedSastSnykCheckOciTa = "test.no_skipped_tests:sast-snyk-check-oci-ta"
const sourceImage = "source_image"
const trustedTask = "trusted_task.trusted"

var defaultPolicyExclusions = []string{
	hermeticTask,
	rpmRepos,
	sourceImage,
	cve,
	requiredTpaScan,
	baseImagePermittedPython,
	erredEcosystemCertPreflightChecks,
	failedEcosystemCertPreflightChecks,
	skippedSastSnykCheck,
	skippedSastCryptoScan,
	requiredUntrustedTaskFound,
	trustedTask,
	imageBuiltByTrustedTask,
}

var defaultOciTaPolicyExclusions = []string{
	hermeticTask,
	rpmRepos,
	sourceImage,
	cve,
	requiredTpaScan,
	baseImagePermittedPython,
	erredEcosystemCertPreflightChecks,
	failedEcosystemCertPreflightChecks,
	skippedSastSnykCheckOciTa,
	skippedSastCryptoScanOciTa,
	requiredUntrustedTaskFound,
	trustedTask,
	imageBuiltByTrustedTask,
}

var noBaseImagePolicyExclusions = []string{
	hermeticTask,
	rpmRepos,
	sourceImage,
	requiredTpaScan,
	erredEcosystemCertPreflightChecks,
	failedEcosystemCertPreflightChecks,
	skippedSastSnykCheck,
	skippedSastCryptoScan,
	// TODO: remove CVE results once we support roxctl-scan task in the test pipeline bundle.
	cveResultsFound,
	requiredUntrustedTaskFound,
	trustedTask,
	imageBuiltByTrustedTask,
}

var prefetchPolicyExclusions = []string{
	sourceImage,
	rpmRepos,
	requiredTpaScan,
	skippedSastSnykCheck,
	skippedSastCryptoScan,
	requiredUntrustedTaskFound,
	trustedTask,
	imageBuiltByTrustedTask,
}

func withExclusions(base []string, extra ...string) []string {
	result := make([]string, 0, len(base)+len(extra))
	result = append(result, base...)
	return append(result, extra...)
}
