package harness

import (
	"path/filepath"
	"testing"
)

const (
	milvusPrevVersion    = "1.3.6"
	milvusCurrentVersion = "1.3.13"
	kfpPrevVersion       = "2.15.0"
	kfpCurrentVersion    = "2.18.2"
)

func TestCompareVersionStrings(t *testing.T) {
	t.Parallel()
	cases := []struct {
		a, b string
		want int
	}{
		{milvusPrevVersion, milvusCurrentVersion, -1},
		{milvusCurrentVersion, milvusPrevVersion, 1},
		{kfpPrevVersion, kfpCurrentVersion, -1},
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

	prev, err := previousVersion("milvus-operator", milvusCurrentVersion)
	if err != nil {
		t.Fatalf("previousVersion(milvus-operator, %s): %v", milvusCurrentVersion, err)
	}
	if prev != milvusPrevVersion {
		t.Fatalf("previousVersion(milvus-operator, %s)=%q, want %s", milvusCurrentVersion, prev, milvusPrevVersion)
	}
}

func TestPreviousVersionKubeflow(t *testing.T) {
	t.Parallel()

	prev, err := previousVersion("kubeflow-pipelines", kfpCurrentVersion)
	if err != nil {
		t.Fatalf("previousVersion(kubeflow-pipelines, %s): %v", kfpCurrentVersion, err)
	}
	if prev != kfpPrevVersion {
		t.Fatalf("previousVersion(kubeflow-pipelines, %s)=%q, want %s", kfpCurrentVersion, prev, kfpPrevVersion)
	}
}
