# Reduce volume of transfered data in buildah-remote task

## Context

The `buildah-remote` task and its `-oci-ta` variant transfer build inputs onto a remote VM,
run the build, and then transfer outputs back onto the cluster.

In real-world Konflux deployments, the connection between the cluster and the VMs tends to be limited.
The volume of data transfered across becomes one of the largest bottlenecks.
The tasks need to minimize data transfers as much as possible.

Significant optimization happened in [buildah-remote 0.11.0](../task/buildah-remote/CHANGELOG.md#0110),
when the tasks stopped rsyncing the built image back to the cluster
and instead push the image to the image registry directly from the VM.

However, the remaining volume of data is still proving to be too much in practice.
This document explores more oppportunities for optimization.

## Forward transfers

The task transfers the following from the cluster to the VM before the build can proceed:

* The source git repo (ranges from a couple megabytes to gigabytes of data)
* The prefetched content for hermetic builds (often gigabytes of data)
* Relevant Secrets and ConfigMaps from the cluster (a couple megabytes at most)

For the Secrets and ConfigMaps, there is no better option than to rsync from the cluster to the VM.
The alternative would be to push them somewhere where the VM can get them.
But we're talking about secrets, so this would introduce a risk of exposure and the need for authentication.
Definitely not worth it to save a few megabytes.

But for the source repo and the prefetched content, **specifically for the `buildah-remote-oci-ta` task**,
the optimization is obvious.

### Optimization 1: fetch trusted artifacts directly on VM

In the `oci-ta` pipeline, tasks pass around the source repo and the prefetched content as artifacts
in a repository in an OCI registry (the same one where the pipelines push the built image).

Currently, the `buildah-remote-oci-ta` task fetches those artifacts onto the cluster,
then rsyncs them onto the VM. This is silly, the VM can instead fetch directly from the registry.

To address potential concerns:

* Even if the repository is private, the VM will have the credentials necessary,
  because it's the same repository where the VM pushes the built image.
* This does not introduce extra load on the OCI registry.
  The task fetches the same data, the only difference is that the client is the VM, not the cluster.
* If the `OCI registry <=> cluster` and the `cluster <=> VM` connections are both much faster than
  `OCI registry <=> VM`, then the direct transfer *could* be slower than the current indirect one.
  In practice, the opposite is often true, with the `cluster <=> VM` part being the bottleneck.

This optimization applies only to `oci-ta` pipelines.
The workspace-based `buildah-remote` task would stil need to rsync these inputs onto the VM.
But considering `buildah-remote-oci-ta` gets far more production use, this would be a big win anyway.

## Backward transfers

After the build completes, the task transfers the following back from the VM onto the cluster:

* Various metadata files needed for SBOM generation, in the `/shared` directory
  (dozens of megabytes, maybe a hundred in extreme cases)
* Files holding Tekton result values - `IMAGE_URL`, `IMAGE_DIGEST` etc. (under 4 KiB)

For the Tekton results, there is no meaningfully better option than to rsync them back.
They do need to come back to the cluster, because the Task must populate its own results
from within the Task Pod. They're small enough (under 4 KiB due to Tekton limitations)
that looking for workarounds (e.g. push the results into the OCI registry) is not worth it.

For the SBOM metadata files, there is a potential optimization available.

### Optimization 2: move SBOM finalization and uploading into build step

Currently, the `buildah-remote` tasks rsync the metadata files back to the cluster
and pass them to a separate step which runs on the cluster.

There is no strong reason why the step that assembles the final SBOM
and the step that uploads it to the registry couldn't all run on the VM.
With the SBOM already uploaded, there would be no reason to transfer any metadata back to the VM.

One caveat here is keyless signing. With keyless signing enabled, the task doesn't just sign the image
but also uploads the SBOM as a signed attestation. This cannot be done from the VM, because the task
also supports configurations where the sigstore service URLs are not accessible from outside the cluster.
To avoid having to rsync the SBOM back to the cluster, the keyless signing step could instead
fetch the SBOM back from the OCI registry (where the build step will already have uploaded it).

**With keyless signing disabled**, there's no need to re-fetch, making this a fairly clear improvement.
Whether this is an improvement or not with keyless signing enabled depends on the performance
of the `OCI registry <=> cluster` and `cluster <=> VM` connections.
In practice, it would likely be an improvement.

## Decision

Implement [optimization 1](#optimization-1-fetch-trusted-artifacts-directly-on-vm),
which will provide a much higher reduction of transfer volume on average.

If a good opportunity arises, or if optimization 1 proves insufficient,
implement also [optimization 2](#optimization-2-move-sbom-finalization-and-uploading-into-build-step),
which is the more complex change with lesser impact.

### Implementation details

For optimization 1, the build step (which runs in the `konflux-build-cli` image) will need
to fetch Trusted Artifacts on its own.

To do that, we will implement a `konflux-build-cli` subcommand that fetches Trusted Artifacts
in a manner compatible with the [current tooling](https://github.com/konflux-ci/build-trusted-artifacts/).

In the base `buildah-oci-ta` task, we will drop the separate step that fetches Trusted Artifacts
and do it inline in the build script. The `buildah-remote-oci-ta` task will inherit this change accordingly.
