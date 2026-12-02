#!/bin/bash

set -euo pipefail

ROOT="$( cd "$( dirname "${BASH_SOURCE[0]}" )/.." >/dev/null 2>&1 && pwd )"

cd "${ROOT}/buildah-remote-generator"
GOTOOLCHAIN=auto GOSUMDB=sum.golang.org go build -o /tmp/buildah-remote-generator main.go

# Workspace remote: full generate from buildah.
/tmp/buildah-remote-generator \
    --buildah-task="${ROOT}/task/buildah/buildah.yaml" \
    --remote-task="${ROOT}/task/buildah-remote/buildah-remote.yaml"

# OCI-TA remote: do not full-regenerate (the generator reformats the whole
# file). Sync version from buildah-oci-ta and set use-TA resources surgically.
REMOTE_OCI_TA="${ROOT}/task/buildah-remote-oci-ta/buildah-remote-oci-ta.yaml"
BUILDAH_OCI_TA="${ROOT}/task/buildah-oci-ta/buildah-oci-ta.yaml"
VERSION="$(yq -r '.metadata.labels."app.kubernetes.io/version"' "${BUILDAH_OCI_TA}")"

python3 - "${REMOTE_OCI_TA}" "${VERSION}" <<'PY'
import re, sys
from pathlib import Path
path = Path(sys.argv[1])
version = sys.argv[2]
text = path.read_text()
text2, n = re.subn(
    r'(app\.kubernetes\.io/version:\s*)["\']?[^"\'\n]+["\']?',
    rf'\g<1>{version}',
    text,
    count=1,
)
if n != 1:
    raise SystemExit(f"failed to set version on {path}: replacements={n}")

# Replace existing use-trusted-artifact computeResources block (empty or full)
# Match from computeResources through the image/name pair for that step.
pat = re.compile(
    r"(    computeResources:(?: \{\}|)\n(?:      .*\n)*?)"
    r"(    image: quay\.io/konflux-ci/build-trusted-artifacts:.*\n"
    r"    name: use-trusted-artifact\n)",
    re.M,
)
repl = (
    "    computeResources:\n"
    "      limits:\n"
    "        memory: 3Gi\n"
    "      requests:\n"
    "        cpu: 850m\n"
    "        memory: 3Gi\n"
    r"\2"
)
text3, n = pat.subn(repl, text2, count=1)
if n != 1:
    raise SystemExit(f"failed to set use-TA computeResources on {path}: replacements={n}")
path.write_text(text3)
print(f"updated {path}: version={version}, use-TA=3Gi/850m")
PY
