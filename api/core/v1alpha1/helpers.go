package v1alpha1

import (
	"strings"

	clustersv1alpha1 "github.com/openmcp-project/openmcp-operator/api/clusters/v1alpha1"
)

// AddFinalizersIgnoredForShootDeletion adds the given finalizers to the list of finalizers which are ignored when checking for foreign finalizers before shoot deletion.
// This function is idempotent, finalizers which are already present will not be added again.
// The annotation's value might be formatted, but without modifying the order or removing existing entries.
func AddFinalizersIgnoredForShootDeletion(cluster *clustersv1alpha1.Cluster, fins ...string) {
	if cluster == nil || len(fins) == 0 {
		return
	}

	if cluster.Annotations == nil {
		cluster.Annotations = map[string]string{}
	}

	finalizersToIgnoreRaw, ok := cluster.Annotations[FinalizersIgnoredForShootDeletionAnnotation]
	var finalizersToIgnore []string
	check := map[string]struct{}{}
	if !ok {
		finalizersToIgnore = []string{}
	} else {
		tmp := strings.Split(finalizersToIgnoreRaw, ",")
		finalizersToIgnore = make([]string, 0, len(tmp))
		for _, f := range tmp {
			if f != "" {
				sanitized := strings.TrimSpace(f)
				finalizersToIgnore = append(finalizersToIgnore, sanitized)
				check[sanitized] = struct{}{}
			}
		}
	}

	for _, f := range fins {
		sanitized := strings.TrimSpace(f)
		if sanitized == "" {
			continue
		}
		if _, exists := check[sanitized]; !exists {
			finalizersToIgnore = append(finalizersToIgnore, sanitized)
			check[sanitized] = struct{}{}
		}
	}
	if len(finalizersToIgnore) > 0 {
		cluster.Annotations[FinalizersIgnoredForShootDeletionAnnotation] = strings.Join(finalizersToIgnore, ",")
	}
}
