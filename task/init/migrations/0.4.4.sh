#!/usr/bin/env bash

set -euo pipefail

# Created for task: init@0.4.4
# Creation time: 2026-12-04T09:33:40+00:00
#
# Temporarily add sast-crypto-scan to the build pipeline.

declare -r pipeline_file=${1:?missing pipeline file}

kind=$(yq '.kind' "$pipeline_file")
case "$kind" in
    Pipeline)
        tasks_selector=".spec.tasks[]"
        ;;
    PipelineRun)
        # Only migrate push runs to avoid heavy check in pull request builds.
        # PaC uses CEL in current pipelines and the on-event annotation in older pipelines.
        cel_expression=$(yq '.metadata.annotations."pipelinesascode.tekton.dev/on-cel-expression" // ""' "$pipeline_file")
        push_event_pattern="(^|[^[:alnum:]_.])event[[:space:]]*==[[:space:]]*['\"]push['\"]"
        if [[ -n "$cel_expression" ]]; then
            if [[ ! "$cel_expression" =~ $push_event_pattern ]]; then
                echo "Not a push PipelineRun, skipping migration"
                exit 0
            fi
        elif ! yq -e '.metadata.annotations."pipelinesascode.tekton.dev/on-event" // "[]" | from_yaml | .[] | select(. == "push")' "$pipeline_file" >/dev/null 2>&1; then
            echo "Not a push PipelineRun, skipping migration"
            exit 0
        fi
        tasks_selector=".spec.pipelineSpec.tasks[]"
        ;;
    *)
        echo "Not a Pipeline or PipelineRun, skipping migration"
        exit 0
        ;;
esac

# Check if sast-crypto-scan task already exist
if yq -e "${tasks_selector} | select(
    .name == \"sast-crypto-scan\" or .name == \"sast-crypto-scan-oci-ta\" or
    .taskRef.name == \"sast-crypto-scan\" or .taskRef.name == \"sast-crypto-scan-oci-ta\" or
    (.taskRef.params[] | select(.name == \"name\" and
        (.value == \"sast-crypto-scan\" or .value == \"sast-crypto-scan-oci-ta\")))
)" "$pipeline_file" >/dev/null 2>&1; then
    echo "sast-crypto-scan task already exists, skipping migration"
    exit 0
fi

# These tasks provide the image results and the sources used by the scan.
for task_name in build-image-index prefetch-dependencies; do
    if ! yq -e "${tasks_selector} | select(.name == \"${task_name}\")" "$pipeline_file" >/dev/null 2>&1; then
        echo "No ${task_name} task found, skipping migration"
        exit 0
    fi
done

prefetch_selector="${tasks_selector} | select(.name == \"prefetch-dependencies\")"
prefetch_ref=$(yq "${prefetch_selector} | (.taskRef.params[] | select(.name == \"name\").value) // .taskRef.name" "$pipeline_file")

extra_params=()
workspace_binding=""
case "$prefetch_ref" in
    prefetch-dependencies-oci-ta|prefetch-dependencies-oci-ta-min)
        task_ref=sast-crypto-scan-oci-ta
        # shellcheck disable=SC2016
        extra_params=(--param 'SOURCE_ARTIFACT=$(tasks.prefetch-dependencies.results.SOURCE_ARTIFACT)')
        ;;
    prefetch-dependencies)
        task_ref=sast-crypto-scan
        # Reuse the source workspace binding, including any custom subPath.
        if ! workspace_binding=$(yq -e -o=json -I=0 "${prefetch_selector} | .workspaces[] | select(.name == \"source\") | .name = \"workspace\"" "$pipeline_file"); then
            echo "No prefetch source workspace found, skipping migration"
            exit 0
        fi
        ;;
    *)
        echo "Unrecognized prefetch-dependencies task reference, skipping migration"
        exit 0
        ;;
esac

echo "Adding sast-crypto-scan task using ${task_ref}"
# shellcheck disable=SC2016
pmt add-task "quay.io/konflux-ci/tekton-catalog/task-${task_ref}:0.4.0" "$pipeline_file" \
    --pipeline-task-name sast-crypto-scan \
    --run-after build-image-index \
    --skip-checks \
    --param 'image-digest=$(tasks.build-image-index.results.IMAGE_DIGEST)' \
    --param 'image-url=$(tasks.build-image-index.results.IMAGE_URL)' \
    "${extra_params[@]}"

# add-task does not expose workspace bindings, so add the PVC binding separately.
if [[ -n "$workspace_binding" ]]; then
    task_path=$(yq -o=json -I=0 "${tasks_selector} | select(.name == \"sast-crypto-scan\") | path" "$pipeline_file")
    pmt modify -f "$pipeline_file" generic insert "$task_path" "{\"workspaces\": [${workspace_binding}]}"
fi
