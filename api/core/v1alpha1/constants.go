package v1alpha1

const (
	// LandscapeFinalizer is the finalizer that is used by the Landscape controller on Landscape resources.
	LandscapeFinalizer = GroupName + "/landscape"
	// ProviderConfigFinalizer is the finalizer that is used by the ProviderConfig controller on ProviderConfig resources.
	ProviderConfigFinalizer = GroupName + "/providerconfig"
	// ClusterFinalizer is the finalizer that is used by the Cluster controller on Cluster resources.
	ClusterFinalizer = GroupName + "/cluster"
	// AccessRequestFinalizer is the finalizer that is used by the AccessRequest controller on AccessRequest resources.
	AccessRequestFinalizer = GroupName + "/accessrequest"

	// FinalizersIgnoredForShootDeletionAnnotation is an annotation that holds a comma-separated list of finalizers which should be ignored in the check whether the shoot can be deleted.
	// Usually, the shoot is only deleted if all finalizers but the Gardener provider's own one are gone. All other finalizers listed in here will be ignored in this check.
	FinalizersIgnoredForShootDeletionAnnotation = GroupName + "/finalizers-ignored-for-shoot-deletion"

	// ShootNameLabel is the label on Cluster resources that allows to overwrite the shoot name, which is otherwise generated based on the Cluster name and namespace.
	ShootNameLabel = GroupName + "/shoot-name"

	// ClusterConfigHashAnnotation is the name of the annotation that is used to store a hash over the names of the referenced ClusterConfig resources.
	// This is used to detect changes in the ClusterConfig references.
	ClusterConfigHashAnnotation = GroupName + "/clusterconfigs"

	// ManagedByNameLabel is used to mark resources that are managed by the Gardener ClusterProvider.
	ManagedByNameLabel = GroupName + "/managed-by-name"
	// ManagedByNamespaceLabel is used to mark resources that are managed by the Gardener ClusterProvider.
	ManagedByNamespaceLabel = GroupName + "/managed-by-namespace"

	// ClusterReferenceLabelName is the label on the shoot that holds the name of the Cluster resource that created it.
	ClusterReferenceLabelName = GroupName + "/cluster-name"
	// ClusterReferenceLabelNamespace is the label on the shoot that holds the namespace of the Cluster resource that created it.
	ClusterReferenceLabelNamespace = GroupName + "/cluster-namespace"
	// ClusterReferenceLabelProvider is the label on the shoot that holds the name of the provider that is responsible for the Cluster resource that created it.
	ClusterReferenceLabelProvider = GroupName + "/provider-name"
	// ClusterReferenceLabelEnvironment is the label on the shoot that holds the name of the environment that the responsible provider is in.
	ClusterReferenceLabelEnvironment = GroupName + "/environment"

	// InfrastructureLabel is put on Cluster resources and contains the information about the underlying infrastructure.
	// This is derived from the .spec.type field in the used Gardener CloudProfile.
	InfrastructureLabel = GroupName + "/infrastructure"
)

const (
	ConditionMeta                = "Meta"
	ConditionLandscapeManagement = "LandscapeManagement"

	AccessRequestConditionFoundClusterAndProfile = "FoundClusterAndProfile"
	AccessRequestConditionSecretExistsAndIsValid = "SecretExistsAndIsValid"
	AccessRequestConditionShootAccess            = "ShootAccess"
	AccessRequestConditionCleanup                = "Cleanup"

	ClusterConditionShootManagement       = "ShootManagement"
	ClusterConditionClusterConfigurations = "ClusterConfigurations"
	ClusterConditionShootObservability    = "ShootObservability"
	ClusterConditionForeignFinalizers     = "ForeignFinalizers"

	ProviderConfigConditionCloudProfile             = "CloudProfile"
	ProviderConfigConditionClusterProfileManagement = "ClusterProfileManagement"

	LandscapeConditionGardenClusterAccess = "GardenClusterAccess"
)
