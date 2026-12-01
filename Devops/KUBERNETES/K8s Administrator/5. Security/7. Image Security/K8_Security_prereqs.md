## SECURITY IN DOCKER
-------------------------------------------------------------

- Containers are not completely isolated by host.
    * they share same kernel.
- containers are isolated using namespaces in linux.
    * all processes in container are run on host themselves but in a different namespace.
    * Process Isolation
        - different process ids for same process in different namespaces.
- list all processes
    ```bash
    ps aux
    ````
- Enforce user security
    * set user in docker run command
        ```bash
        docker run --user=1001 ubuntu sleep 3600

        ps aux
        ```
    * set user in Dockerfile
        ```Dockerfile
        FROM ubuntu

        USER 1001
        ```
        ```bash
        docker build -t my-ubuntu-image .

        ps aux
        ```
    * See the user used to execute the sleep process within a pod
        ```bash
        kubectl exec $POD_NAME -- whoami
        ```
- What happens when you run containers as root user?
    * Docker implements a set of security features that limits root user (unlike root on host).
    * Linux a root user can do anything.
        ```bash
        # See all capabilities of root on linux system
        cat /usr/include/linux/capability.h
        ```
    * Docker runs a container with limited capabilities by default.
        - Example of priviledges
            1. CHOWN    DAC     KILL    SETFCAP     SETPCAP     SETGID      SETUID      NET_BIND
            2. NET_RAW  MAC_ADMIN   BROADCAST   NET_ADMIN   SYS_ADMIN   SYS_CHROOT  AUDIT_WRITE
        ```bash
        # Override this behavior and add aditional priviledges.
        docker run --cap-add $PRIVILEDGE ubuntu

        # Drop priviledges
        docker run --cap-drop $PRIVILEDGE ubuntu

        # Run with all priviledges
        docker run --priviliedged ubuntu
        ```

