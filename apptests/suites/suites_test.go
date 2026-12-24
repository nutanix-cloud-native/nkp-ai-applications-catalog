package suites

import (
	"fmt"
	"testing"

	"github.com/nutanix-cloud-native/nkp-ai-applications-catalog/apptests/harness"
)

// enabledApps deploy via a HelmRelease and get the generic install + upgrade
// template test (registerDefaultTestsWithDependencies). Add a HelmRelease app
// here to enable its E2E test.
// Note: runai-cluster is omitted (like clearml-serving) because it requires
// runtime-generated credentials from a live control plane plus GPU/Prometheus
// platform dependencies that the generic Kind harness does not wire.
var enabledApps = []string{
	"milvus-operator",
	"kueue",
	"kai-scheduler",
	"jupyterhub",
	"slurm-operator",
	"ollama",
	"mlflow",
	"open-webui",
	"kuberay",
	"ray-cluster",
	"clearml",
	"agent-sandbox",
	"openshell",
	"runai-control-plane",
	"dynamo",
}

// customTestApps are Flux/baked apps that share the Kustomize suite
// (flux_kustomize_apps_test.go); platform dependencies come from each app's
// metadata.yaml. Add an app here only once it is graduated from
// parking-lot/drafts-repo into applications/, so its E2E test and CI matrix
// detection can resolve applications/<app>.
var customTestApps = []string{
	"kubeflow-pipelines",
}

//nolint:gochecknoinits // init required for test registration before suite runs
func init() {
	harness.InitSuite()
	for _, app := range enabledApps {
		registerDefaultTestsWithDependencies(app)
	}

	// Guard against an app being both auto-registered and custom-registered
	enabled := make(map[string]bool, len(enabledApps))
	for _, app := range enabledApps {
		enabled[app] = true
	}
	for _, app := range customTestApps {
		if enabled[app] {
			panic(fmt.Sprintf("app %q is listed in both enabledApps and customTestApps", app))
		}
	}
}

func TestApplications(t *testing.T) { harness.RunSuite(t) }
