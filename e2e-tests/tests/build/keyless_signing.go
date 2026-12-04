package build

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/konflux-ci/e2e-tests/pkg/framework"
	"github.com/konflux-ci/e2e-tests/pkg/utils/build"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/openshift/library-go/pkg/image/reference"
	tekton "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	v1 "k8s.io/api/core/v1"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/config"
)

// EnableKeylessSigning turns on keyless signing and returns the cluster OIDC issuer
// plus a function that restores the previous configuration.
func EnableKeylessSigning(f *framework.Framework, componentName string) (oidcIssuer string, disableFunc func()) {
	oidcIssuer = getClusterOIDCIssuer(f)
	config := map[string]any{
		"enableKeylessSigning": true,
		"fulcioInternalUrl":    "http://fulcio-server.fulcio-system.svc.cluster.local",
		"rekorInternalUrl":     "http://rekor-server.rekor-system.svc.cluster.local",
		"tufInternalUrl":       "http://tuf-server.tuf-system.svc.cluster.local",
		"defaultOIDCIssuer":    oidcIssuer,
		"tektonChainsIdentity": fmt.Sprintf(
			"https://kubernetes.io/namespaces/%s/serviceaccounts/build-pipeline-%s",
			f.UserNamespace, componentName,
		),
	}

	c := f.AsKubeAdmin.CommonController.KubeRest()

	configMapBefore := getConfigMapData(c)
	konfluxClusterConfigBefore := getKonfluxClusterConfigData(c)

	backupKonfluxClusterConfig := map[string]any{}
	backupConfigMap := map[string]any{}
	for key := range config {
		backupKonfluxClusterConfig[key] = konfluxClusterConfigBefore[key]
		if value, ok := configMapBefore[key]; ok {
			backupConfigMap[key] = value
		} else {
			backupConfigMap[key] = nil
		}
	}

	patchKonfluxClusterConfigData(c, config)
	patchConfigMapData(c, config)
	GinkgoWriter.Printf("Keyless signing configuration is enabled\n")

	disableFunc = func() {
		patchKonfluxClusterConfigData(c, backupKonfluxClusterConfig)
		patchConfigMapData(c, backupConfigMap)
		GinkgoWriter.Printf("Keyless signing configuration is disabled\n")
	}
	return oidcIssuer, disableFunc
}

// newKonfluxCR returns an empty Konflux custom resource for the cluster singleton.
func newKonfluxCR() *unstructured.Unstructured {
	konflux := &unstructured.Unstructured{}
	konflux.SetAPIVersion("konflux.konflux-ci.dev/v1alpha1")
	konflux.SetKind("Konflux")
	konflux.SetName("konflux")
	return konflux
}

// getKonfluxClusterConfigData returns the data map from the Konflux cluster config.
func getKonfluxClusterConfigData(c client.Client) map[string]any {
	konfluxCR := newKonfluxCR()
	err := c.Get(context.Background(), client.ObjectKey{Name: "konflux"}, konfluxCR)
	Expect(err).ShouldNot(HaveOccurred())
	data, _, err := unstructured.NestedMap(konfluxCR.Object, "spec", "info", "spec", "clusterConfig", "data")
	Expect(err).ShouldNot(HaveOccurred())
	if data == nil {
		return map[string]any{}
	}
	return data
}

// patchKonfluxClusterConfigData merges the given keys into the Konflux cluster config.
func patchKonfluxClusterConfigData(c client.Client, data map[string]any) {
	patch, err := json.Marshal(map[string]any{
		"spec": map[string]any{
			"info": map[string]any{
				"spec": map[string]any{
					"clusterConfig": map[string]any{"data": data},
				},
			},
		},
	})
	Expect(err).ShouldNot(HaveOccurred())
	err = c.Patch(context.Background(), newKonfluxCR(), client.RawPatch(types.MergePatchType, patch))
	Expect(err).ShouldNot(HaveOccurred())
}

// newConfigMap returns an empty cluster-config ConfigMap in the konflux-info namespace.
func newConfigMap() *v1.ConfigMap {
	configMap := &v1.ConfigMap{}
	configMap.Namespace = "konflux-info"
	configMap.Name = "cluster-config"
	return configMap
}

// getConfigMapData returns the cluster-config ConfigMap data, or an empty map if it is missing.
func getConfigMapData(c client.Client) map[string]string {
	configMap := newConfigMap()
	err := c.Get(context.Background(), client.ObjectKey{Namespace: configMap.Namespace, Name: configMap.Name}, configMap)
	if k8serrors.IsNotFound(err) {
		return map[string]string{}
	}
	Expect(err).ShouldNot(HaveOccurred())
	if configMap.Data == nil {
		return map[string]string{}
	}
	return configMap.Data
}

// patchConfigMapData merges the given keys into the cluster-config ConfigMap, creating it if missing.
func patchConfigMapData(c client.Client, values map[string]any) {
	data := make(map[string]any, len(values))
	for key, value := range values {
		if value == nil {
			data[key] = nil
			continue
		}
		data[key] = fmt.Sprint(value)
	}
	patch, err := json.Marshal(map[string]any{"data": data})
	Expect(err).ShouldNot(HaveOccurred())

	configMap := newConfigMap()
	err = c.Patch(context.Background(), configMap, client.RawPatch(types.MergePatchType, patch))
	if k8serrors.IsNotFound(err) {
		configMap = newConfigMap()
		configMap.Data = map[string]string{}
		for key, value := range data {
			if value != nil {
				configMap.Data[key] = value.(string)
			}
		}
		err = c.Create(context.Background(), configMap)
	}
	Expect(err).ShouldNot(HaveOccurred())
}

// getClusterOIDCIssuer returns the cluster OIDC issuer from the API server discovery document.
func getClusterOIDCIssuer(f *framework.Framework) string {
	path := "/.well-known/openid-configuration"
	raw, err := f.AsKubeAdmin.CommonController.KubeInterface().Discovery().RESTClient().Get().AbsPath(path).DoRaw(context.Background())
	Expect(err).ShouldNot(HaveOccurred())

	var jsonData struct {
		Issuer string `json:"issuer"`
	}

	err = json.Unmarshal(raw, &jsonData)
	Expect(err).ShouldNot(HaveOccurred())
	Expect(jsonData.Issuer).ShouldNot(BeEmpty())
	return jsonData.Issuer
}

type serviceProxy struct {
	server *http.Server
	port   int
}

// url returns the local base URL of the proxy.
func (p *serviceProxy) url() string {
	return fmt.Sprintf("http://127.0.0.1:%d", p.port)
}

// stop shuts down the local proxy server.
func (p *serviceProxy) stop() {
	err := p.server.Close()
	Expect(err).ShouldNot(HaveOccurred())
}

// startServiceProxy exposes an in-cluster Service on a local port through the API server.
func startServiceProxy(namespace, service string, servicePort int) *serviceProxy {
	clusterConfig, err := config.GetConfig()
	Expect(err).ShouldNot(HaveOccurred())

	// The transport carries the API server credentials, the local listener is plain HTTP.
	transport, err := rest.TransportFor(clusterConfig)
	Expect(err).ShouldNot(HaveOccurred())

	host := strings.TrimSuffix(clusterConfig.Host, "/")
	target, err := url.Parse(fmt.Sprintf("%s/api/v1/namespaces/%s/services/%s:%d/proxy", host, namespace, service, servicePort))
	Expect(err).ShouldNot(HaveOccurred())

	proxy := &httputil.ReverseProxy{
		Transport: transport,
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = target.Path + req.URL.Path
			req.Host = target.Host
		},
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).ShouldNot(HaveOccurred())

	server := &http.Server{Handler: proxy, ReadHeaderTimeout: 30 * time.Second}
	go func() {
		defer GinkgoRecover()
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			GinkgoWriter.Printf("Sigstore service proxy for %s/%s stopped: %v\n", namespace, service, err)
		}
	}()

	return &serviceProxy{server: server, port: listener.Addr().(*net.TCPAddr).Port}
}

// IsSigstoreStackDeployed reports whether the Fulcio, Rekor, and TUF services exist.
func IsSigstoreStackDeployed(c client.Client) bool {
	sigstoreServices := []client.ObjectKey{
		{Namespace: "fulcio-system", Name: "fulcio-server"},
		{Namespace: "rekor-system", Name: "rekor-server"},
		{Namespace: "tuf-system", Name: "tuf-server"},
	}

	for _, key := range sigstoreServices {
		if err := c.Get(context.Background(), key, &v1.Service{}); err != nil {
			GinkgoWriter.Printf("Sigstore service %s/%s is not available: %v\n", key.Namespace, key.Name, err)
			return false
		}
	}
	return true
}

// runCosignCmd runs cosign with the given arguments and fails the test on a non-zero exit.
func runCosignCmd(args ...string) {
	GinkgoWriter.Printf("Running cosign %s\n", strings.Join(args, " "))
	cmd := exec.Command("cosign", args...)
	output, err := cmd.CombinedOutput()
	Expect(err).ShouldNot(HaveOccurred(), string(output))
}

// getImageDigestRef returns the built image as a digest reference from the PipelineRun.
func getImageDigestRef(pr *tekton.PipelineRun) string {
	image := build.GetBinaryImage(pr)
	Expect(image).ShouldNot(BeEmpty())

	imageRef, err := reference.Parse(image)
	Expect(err).ShouldNot(HaveOccurred())

	imageTag, err := build.GetImageTag(imageRef.Namespace, imageRef.Name, imageRef.Tag)
	Expect(err).ShouldNot(HaveOccurred())

	return fmt.Sprintf("%s/%s/%s@%s", imageRef.Registry, imageRef.Namespace, imageRef.Name, imageTag.ManifestDigest)
}

// VerifyImageSignature checks the image signature and SPDX attestation with cosign.
func VerifyImageSignature(pr *tekton.PipelineRun, namespace string, oidcIssuer string) {
	tuf := startServiceProxy("tuf-system", "tuf-server", 80)
	defer tuf.stop()

	runCosignCmd("initialize", "--mirror="+tuf.url(), "--root="+tuf.url()+"/root.json")

	imageDigestRef := getImageDigestRef(pr)
	// The build pipeline signs with its own service account,
	// so the certificate identity is that account, in this scenario's namespace.
	identityRegexp := fmt.Sprintf(`^https://kubernetes\.io/namespaces/%s/serviceaccounts/build-pipeline-[a-z0-9-]+$`, regexp.QuoteMeta(namespace))

	commonArgs := []string{
		"--certificate-identity-regexp=" + identityRegexp,
		"--certificate-oidc-issuer=" + oidcIssuer,
	}

	verifyArgs := append([]string{"verify"}, commonArgs...)
	runCosignCmd(append(verifyArgs, imageDigestRef)...)

	verifyAttestationArgs := append([]string{"verify-attestation", "--type=spdxjson"}, commonArgs...)
	runCosignCmd(append(verifyAttestationArgs, imageDigestRef)...)
}
