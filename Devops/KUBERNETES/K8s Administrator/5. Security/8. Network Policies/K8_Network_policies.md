## NETWORK POLICIES
-------------------------------------------------------------

### SUMMARY
- Prereq for networking
    * pods should be able to communicate with eachother without additional configurations.
    * kubernetes configured with an all allow rule 
        - allows traffic from any pod to any other pod or services within cluster
- Network policy
    * Object that allows traffic rules
        - allow ingress from only allowed specified rule.

### DETAILS
1. **Pod selector**: select pods by label
1. **Policy Types**:
    1. Ingress
    1. Egress
1. **Namespace selector**: select namespaces by label
    - If you only have namespace selector all pods in that namespace can reach the pod.
1. **IP Block Selector**: Select Ip address ranges.

- Commands:
    ```bash
    kubectl get networkpolicy || kubectl get netpol

    kubectl describe networkpolicy
    ```
    
