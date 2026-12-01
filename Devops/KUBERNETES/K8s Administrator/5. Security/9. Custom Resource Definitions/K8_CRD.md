## CUSTOM RESOURCE DEFINITIONS
-------------------------------------------------------------

### Resources
- create a deployment
    * k8s makes a deployment and stores it in etcd store.
    * create get delete deployment just changes it in etcd store.
    * job of a deployment controller.
        - written in go and part of kubernetes source code.
- Resources & Controllers
    * ReplicaSet
    * Deployment
    * Jop
    * CronJob
    * Statefulset
    * Namespace
    

### Custom Resource
- Example: Flight Resource
    > **flightticket-custom-definition.yaml**
    ```yaml
    apiVersion: apiextensions.k8s.io/v1
    kind: CustomResourceDefinition
    metadata:
        name: flighttickets.flights.com
    spec:
        scope: Namspaced
        group: flights.com
        names:
            kind: FlightTicket
            singular: flightticket
            plural: flighttickets
            shortNames:
                - ft
        versions:
            - name: v1
              served: true
              storage: true
              schema:
                openAPIV3Schema:
                    type: object
                    properties:
                        from:
                            type: string
                        to:
                            type: string
                        number:
                            type: integer
                            minimum: 1
                            maximum: 10
    ```
    > **flightticket.yaml**
    ```yaml
    apiVersion: flights.com/v1
    kind: FlightTicket
    metadata:
        name: my-flight-ticket
    spec:
        from: Mumbai
        to: London
        number: 2
    ```
    > **Commands**
    ```bash
    # Create Custom Resource.
    kubectl create -f flightticket-custom-definition.yaml
    # Create Resource.
    kubectl create -f flightticket.yaml
    # Get resource.
    kubectl get flightticket
    # Delete resource.
    kubectl delete flightticket.yaml
    ```

    > **flightticket_controller.go**
    ```golang
    package flightticket
    var controllerKind = apps.SomeGroupVersion.WithKind("flightticket")

    // < Code hidden >
    // Run begins watching and syncing.
    func (dc *DeploymentController) Run(workers int, stopCh <-chan struct{})

    // < Code hidden >
    // Call BookFlightAPIReplicaSet
    func (dc *DeploymentController) callBookFlightAPI (obj interface{})

    // < A lot of code hidden >
    ```


### Custom Controller
- Install Golang
    ```bash
    go
    ```
- Clone Sample controller
    ```bash
    git clone https://github.com/kubernetes/sample-controller.git
    ```
- Get into correct directory
    ```bash
    cd sample-controller
    ```
- customize `controller.go`

- build the code
    ```bash
    # build the code.
    go build -o sample-controller .

    run the code (specify config file).
    ./sample-controller -kubeconfig=$HOME/.kube/config
    ```


### Operator Framework
- Packages Custom Resource Definition and Custom Controller into a single package.
- Maintains:
    * backups.
    * fixes issues.
- How to install a pre-existing (`operatorhub.io`)
    ```bash
    # 1. Install Operator Lifecycle Manager (OLM), a tool to help manage the Operators running on your cluster.
    curl -sL https://github.com/operator-framework/operator-lifecycle-manager/releases/downloaded/v0.32.0/install.sh | bash -s v-.32.0

    # 2. Install the operator by running the following command:
    kubectl create -f https://operatorhub.io/install/etcd.yaml

    # 3. After install, watch your operator come up using the next command.
    kubectl get csv -n my-etcd

    # To use it, checkout the custom resource definitions (CRDs) introduced by this operator to start using it.
    ```


### External Secrets Operator 
- The External Secrets Operator (ESO) is a Kubernetes operator that helps synchronize secrets stored in external secret-management systems-such as AWS Secrets Manager, HashiCorp Vault, Google Secret Manager, and Azure Key Vault-with Kubernetes Secrets. It uses resources such as ExternalSecret, SecretStore, and ClusterSecretStore to define where secrets are stored and how they should be synchronized into the cluster.

- This topic is not part of the CKA exam scope and is provided only as an optional resource for learners who want to explore more advanced approaches to Kubernetes secrets management.

- For more information, refer to the [official documentation](https://external-secrets.io/latest/)