package deployment
var controllerKind = apps.SchemeGroupVersion.WithKind("Deployment")

// < Code hidden >

// Run begins watching and syncing.
func (dc *DeploymentController) Run(workers int, stopCh <-chan struct{})

// < Code hidden >
// Add ReplicaSet
func (dc *DeploymentController) addReplicaSet(obj interface{})

// < A lot of code hidden >