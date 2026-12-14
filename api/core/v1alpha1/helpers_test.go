package v1alpha1_test

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	clustersv1alpha1 "github.com/openmcp-project/openmcp-operator/api/clusters/v1alpha1"

	providerv1alpha1 "github.com/openmcp-project/cluster-provider-gardener/api/core/v1alpha1"
)

func clusterWithAnnotation(value string) *clustersv1alpha1.Cluster {
	return &clustersv1alpha1.Cluster{
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				providerv1alpha1.FinalizersIgnoredForShootDeletionAnnotation: value,
			},
		},
	}
}

func clusterWithoutAnnotation() *clustersv1alpha1.Cluster {
	return &clustersv1alpha1.Cluster{}
}

func TestAddFinalizersIgnoredForShootDeletion(t *testing.T) {
	tests := []struct {
		name           string
		cluster        *clustersv1alpha1.Cluster
		fins           []string
		wantAnnotation *string // nil means annotation must be absent
	}{
		{
			name:           "adds finalizers when annotation does not exist",
			cluster:        clusterWithoutAnnotation(),
			fins:           []string{"example.com/a", "example.com/b"},
			wantAnnotation: new("example.com/a,example.com/b"),
		},
		{
			name:           "appends to existing annotation without duplicates or reordering",
			cluster:        clusterWithAnnotation("example.com/a,example.com/b"),
			fins:           []string{"example.com/b", "example.com/c"},
			wantAnnotation: new("example.com/a,example.com/b,example.com/c"),
		},
		{
			name:           "no-op when fins is empty and annotation does not exist",
			cluster:        clusterWithoutAnnotation(),
			fins:           []string{},
			wantAnnotation: nil,
		},
		{
			name:           "no-op when fins is empty and annotation already exists",
			cluster:        clusterWithAnnotation("example.com/a"),
			fins:           []string{},
			wantAnnotation: new("example.com/a"),
		},
		{
			name:           "empty string fin does not create annotation when it does not exist",
			cluster:        clusterWithoutAnnotation(),
			fins:           []string{""},
			wantAnnotation: nil,
		},
		{
			name:           "empty string fin formats annotation without changing content when it exists",
			cluster:        clusterWithAnnotation(" example.com/a , example.com/b "),
			fins:           []string{""},
			wantAnnotation: new("example.com/a,example.com/b"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			providerv1alpha1.AddFinalizersIgnoredForShootDeletion(tt.cluster, tt.fins...)

			got, exists := tt.cluster.Annotations[providerv1alpha1.FinalizersIgnoredForShootDeletionAnnotation]
			if tt.wantAnnotation == nil {
				if exists {
					t.Errorf("expected annotation to be absent, got %q", got)
				}
				return
			}
			if !exists {
				t.Errorf("expected annotation %q, but it was absent", *tt.wantAnnotation)
				return
			}
			if got != *tt.wantAnnotation {
				t.Errorf("annotation value: got %q, want %q", got, *tt.wantAnnotation)
			}
		})
	}
}
