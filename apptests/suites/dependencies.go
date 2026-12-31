package suites

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/wait"

	"github.com/nutanix-cloud-native/nkp-ai-applications-catalog/apptests/harness"
)

const (
	certManagerManifestURL = "https://github.com/cert-manager/cert-manager/releases/download/v1.19.3/cert-manager.yaml"
	//nolint:lll // upstream Istio CRD bundle URL cannot be shortened.
	istioCRDsManifestURL = "https://raw.githubusercontent.com/istio/istio/1.25.0/manifests/charts/base/files/crd-all.gen.yaml"

	// kommanderCAManifest creates a CA-backed ClusterIssuer named kommander-ca
	// so apps annotating Ingresses with cert-manager.io/cluster-issuer: kommander-ca
	// (such as runai-control-plane) receive TLS secrets with ca.crt on Kind.
	kommanderCAManifest = `apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: kommander-ca-bootstrap
spec:
  selfSigned: {}
---
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: kommander-ca
  namespace: cert-manager
spec:
  isCA: true
  commonName: kommander-ca
  secretName: kommander-ca-secret
  issuerRef:
    name: kommander-ca-bootstrap
    kind: ClusterIssuer
---
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: kommander-ca
spec:
  ca:
    secretName: kommander-ca-secret
`

	traefikIngressClassManifest = `apiVersion: networking.k8s.io/v1
kind: IngressClass
metadata:
  name: kommander-traefik
spec:
  controller: traefik.io/ingress-controller
`
)

var (
	deploymentGVK    = schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}
	clusterIssuerGVK = schema.GroupVersionKind{Group: "cert-manager.io", Version: "v1", Kind: "ClusterIssuer"}
)

// dependencyProvisioners installs a lightweight stand-in on Kind for each
// hard platform dependency an app names in metadata dependsOn (optional: false).
var dependencyProvisioners = map[string]func(context.Context) error{
	"agent-sandbox": provisionAgentSandbox,
	"cert-manager":  provisionCertManager,
	"istio-helm":    provisionIstioCRDs,
	"kuberay":       provisionKubeRay,
	"traefik":       provisionTraefik,
}

type dependsOnEntry struct {
	Type     string `yaml:"type"`
	Name     string `yaml:"name"`
	Optional bool   `yaml:"optional"`
}

// provisionDependencies installs every hard dependency the app declares in its
// metadata, so metadata.yaml is the single source of truth shared by the Helm
// and Kustomize suites.
func provisionDependencies(ctx context.Context, appName string) error {
	deps, err := requiredDependencies(appName)
	if err != nil {
		return err
	}
	for _, dep := range deps {
		provision, ok := dependencyProvisioners[dep]
		if !ok {
			return fmt.Errorf(
				"app %q requires %q, which has no provisioner in dependencyProvisioners", appName, dep,
			)
		}
		if err := provision(ctx); err != nil {
			return fmt.Errorf("provisioning %q for %q: %w", dep, appName, err)
		}
	}
	return nil
}

func requiredDependencies(appName string) ([]string, error) {
	path, err := metadataPath(appName, harness.Default.AppVersion())
	if err != nil {
		return nil, err
	}

	// #nosec G304 -- path is built from the fixed repo layout and validated app inputs.
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var metadata struct {
		DependsOn []dependsOnEntry `yaml:"dependsOn"`
	}
	if err := yaml.Unmarshal(content, &metadata); err != nil {
		return nil, err
	}

	var names []string
	for _, dep := range metadata.DependsOn {
		if dep.Optional {
			continue
		}
		if dep.Name == "" {
			return nil, fmt.Errorf("app %q has a dependsOn entry with empty name", appName)
		}
		names = append(names, dep.Name)
	}
	return names, nil
}

// metadataPath resolves applications/<app>/<version>/metadata.yaml.
func metadataPath(appName, version string) (string, error) {
	if version == "" {
		return "", fmt.Errorf("app version is required to locate metadata for %q", appName)
	}
	appsDir, err := harness.ApplicationsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(appsDir, appName, version, "metadata.yaml"), nil
}

func provisionCertManager(ctx context.Context) error {
	if err := applyRemoteManifest(ctx, certManagerManifestURL); err != nil {
		return err
	}
	for _, deployment := range []string{"cert-manager", "cert-manager-webhook", "cert-manager-cainjector"} {
		if err := harness.WaitForCondition(
			ctx, harness.Default.Client(), deploymentGVK,
			"cert-manager", deployment, "Available", 5*time.Minute, 2*time.Second,
		); err != nil {
			return fmt.Errorf("waiting for %s to become Available: %w", deployment, err)
		}
	}
	// Retry applying kommander-ca while cert-manager-webhook finishes registering
	// its CA bundle after the deployment becomes Available.
	if err := wait.PollUntilContextTimeout(ctx, 2*time.Second, 2*time.Minute, true,
		func(ctx context.Context) (bool, error) {
			return harness.Default.ApplyYAML(ctx, []byte(kommanderCAManifest)) == nil, nil
		},
	); err != nil {
		return fmt.Errorf("applying kommander-ca ClusterIssuer: %w", err)
	}
	if err := harness.WaitForCondition(
		ctx, harness.Default.Client(), clusterIssuerGVK,
		"", "kommander-ca", "Ready", 2*time.Minute, 2*time.Second,
	); err != nil {
		return fmt.Errorf("waiting for kommander-ca ClusterIssuer to become Ready: %w", err)
	}
	return nil
}

// provisionTraefik creates the kommander-traefik IngressClass stand-in so apps
// that declare traefik as a required dependency can reconcile their Ingresses on Kind.
func provisionTraefik(ctx context.Context) error {
	return harness.Default.ApplyYAML(ctx, []byte(traefikIngressClassManifest))
}

func provisionIstioCRDs(ctx context.Context) error {
	return applyRemoteManifest(ctx, istioCRDsManifestURL)
}

// provisionKubeRay installs the KubeRay catalog app dependency so downstream
// apps like ray-cluster can reconcile their CRs in E2E.
func provisionKubeRay(ctx context.Context) error {
	if err := harness.Default.InstallApp(ctx, "kuberay", harness.Default.AppVersion()); err != nil {
		return err
	}
	return harness.WaitForCondition(
		ctx, harness.Default.Client(), helmReleaseGVK,
		harness.Default.Namespace(), "kuberay", "Ready",
		helmReleaseReadyTimeout, harness.Default.PollInterval(),
	)
}

// provisionAgentSandbox installs the Agent Sandbox catalog app that runtimes
// like openshell build on. Agent Sandbox is versioned independently of the app
// under test, so it installs its own latest version, not AppVersion().
func provisionAgentSandbox(ctx context.Context) error {
	version, err := harness.LatestVersion("agent-sandbox")
	if err != nil {
		return err
	}
	if err := harness.Default.InstallApp(ctx, "agent-sandbox", version); err != nil {
		return err
	}
	return harness.WaitForCondition(
		ctx, harness.Default.Client(), helmReleaseGVK,
		harness.Default.Namespace(), "agent-sandbox", "Ready",
		helmReleaseReadyTimeout, harness.Default.PollInterval(),
	)
}

// applyRemoteManifest fetches a multi-doc YAML manifest and server-side applies
// it through the harness, so it lands on whichever cluster the backend selected.
func applyRemoteManifest(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("fetching %s: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetching %s: unexpected status %s", url, resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading %s: %w", url, err)
	}
	return harness.Default.ApplyYAML(ctx, data)
}
