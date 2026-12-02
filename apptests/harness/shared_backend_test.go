package harness

import (
	"path/filepath"
	"testing"
)

func TestCompareVersionStrings(t *testing.T) {
	t.Parallel()
	cases := []struct {
		a, b string
		want int
	}{
		{"1.3.6", "1.3.13", -1},
		{"1.3.13", "1.3.6", 1},
		{"2.15.0", "2.18.2", -1},
		{"0.21.0", "0.18.0", 1},
	}
	for _, tc := range cases {
		got := compareVersionStrings(tc.a, tc.b)
		if (tc.want < 0 && got >= 0) || (tc.want > 0 && got <= 0) || (tc.want == 0 && got != 0) {
			t.Fatalf("compareVersionStrings(%q, %q)=%d, want sign of %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestPreviousVersionMilvusSemver(t *testing.T) {
	t.Parallel()

	appsDir, err := ApplicationsDir()
	if err != nil {
		t.Fatalf("ApplicationsDir: %v", err)
	}
	milvusDir := filepath.Join(appsDir, "milvus-operator")
	if _, err := filepath.Glob(filepath.Join(milvusDir, "*")); err != nil {
		t.Fatalf("milvus dir: %v", err)
	}

	prev, err := previousVersion("milvus-operator", "1.3.13")
	if err != nil {
		t.Fatalf("previousVersion(milvus-operator, 1.3.13): %v", err)
	}
	if prev != "1.3.6" {
		t.Fatalf("previousVersion(milvus-operator, 1.3.13)=%q, want 1.3.6", prev)
	}
}

func TestPreviousVersionKubeflow(t *testing.T) {
	t.Parallel()

	prev, err := previousVersion("kubeflow-pipelines", "2.18.2")
	if err != nil {
		t.Fatalf("previousVersion(kubeflow-pipelines, 2.18.2): %v", err)
	}
	if prev != "2.15.0" {
		t.Fatalf("previousVersion(kubeflow-pipelines, 2.18.2)=%q, want 2.15.0", prev)
	}
}
