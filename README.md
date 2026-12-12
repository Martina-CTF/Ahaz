# Ahaz

Ahaz is a CTF container task solution allowing teams to deploy instances of tasks in a Kubernetes cluster.

# Setup

There are two ways to deploy Ahaz - via Docker Compose (outside Kubernetes deployment) or via Helm Chart (in-Kubernetes deployment).

## Docker Compose Deployment

The following environment variables must be set for Ahaz to function:

- `PUBLIC_DOMAINNAME` (Default: `ahaz.lan`), the domain name through which the Ahaz VPN pods will be addressed with. It should resolve to the server(s) that will host VPN pods.
- `K8S_IP_RANGE` (Default: `10.42.0.0 255.255.255.0`), an IP+Mask or CIDR string specifying the IP address range used within the cluster. It will be used to generate VPN certificates.
- `DB_IP` (Default: `None`), IP address at which the database may be accessed.
- `KEY_STORAGE_SECRET` (Default: `ifsomeonereadthisanddecidedtouseitonmydbiwouldsurebeinawholelotoftrouble`), the key used to encrypt the generated certificates' private keys at rest in the database.
!! MUST BE CHANGED IN PRODUCTION DEPLOYMENTS. CHANGING IT AFTER CERTIFICATES HAVE BEEN GENERATED (EVEN ACROSS RESTARTS) WILL MAKE PREVIOUSLY GENERATED CERTIFICATES UNREADABLE. !!

The following environment variables may be set to customise Ahaz functionality:
- `DB_DBNAME` (Default: `ahaz`), the name of the database to use.
- `DB_USERNAME` (Default: `mongodb`), the username for connecting to the database.
- `DB_PASSWORD` (Default: `I_LOVE_NOSQL!!!`), the password for connecting to the database.
- `DB_TLS_ENABLED` (Default: `false`), whether or not to connect to the database over TLS.
- `DB_TLS_INSECURE` (Default: `none`), set to `true` to skip verification of the database's TLS certificate (insecure).
- `DB_TLS_CA_FILE` (Default: `none`), path to the CA file used to verify the database's TLS certificate. With `DB_TLS_ENABLED=true`, this must be set unless `DB_TLS_INSECURE=true`, otherwise the controller will refuse to start.
- `DB_TLS_CLIENT_CERT` (Default: `none`), path to a client certificate for TLS authentication with the database. Must be a single PEM file containing both the certificate and its private key.

- `REDIS_URL` (Default: `redis://localhost:6379`), the connection URL for the Redis instance.
- `WORK_QUEUE_KEY` (Default: `work:runnable`), the Redis key of the queue holding runnable work.
- `WORKER_COUNT` (Default: `4`), the number of worker processes to spawn (in addition to a single recovery process).
- `WORKER_MAX_ATTEMPTS` (Default: `5`), the number of times a piece of work is attempted before giving up on it.
- `WORKER_LEASE_SECONDS` (Default: `30`), how long a worker holds a lease on a piece of work before it is considered dead and the work is requeued.
- `RECOVERY_INTERVAL` (Default: `5`), how often (in seconds) the recovery process checks for expired leases.

- `K8S_IMAGEPULLSECRET_NAME` (Default: `regcred`), the name of the Kubernetes secret used for pulling container images (useful for pulling task images from a private Docker registry).
- `K8S_IMAGEPULLSECRET_NAMESPACE` (Default: `default`), the namespace where the image pull secret is located.

- `TEAM_PORT_RANGE_START` (Default: `31000`), the starting port number for the range of ports allocated to teams.
- `TEAM_PORT_RANGE_END` (Default: `32767`), the ending port number for the range of ports allocated to teams.

- `LOGLEVEL` (Default: `INFO`), sets the logging level for the application.

- `OVPN_IMAGE` (Default: `lisenet/openvpn`), the Docker image to use for OpenVPN pods.
- `OVPN_TAG` (Default: `latest`), the tag for the OpenVPN Docker image.

- `CRYPTO_KEY_ALGO` (Default: `ed25519`), the algorithm used for VPN key generation, one of `ed25519`, `rsa`, `ecdsa`.
- `CRYPTO_HASH_FUNCTION` (Default: `sha384`), the signature hash for Ahaz-issued certificates, one of `sha256`, `sha384`, `sha512`. Only applies to `rsa` and `ecdsa` keys; `ed25519` has its hash function defined in-spec, so this setting has no effect with it.
- `CRYPTO_CERT_ORGANIZATION` (Default: `Ahaz`), the organization name (O) set in Ahaz-issued certificates.

The deployment also necessitates a valid kubectl config file at `data/kubectl/config` (e.g. by copying and filling in `data/kubectl/config.example.yml`). Alternatively, you may modify the volume mount to mount a valid kubectl config file on `/.kube/config` in the container.

The controller can be started using `docker compose up`, much like any other Docker Compose project.

## Helm Deployment

The Helm deployment can be found in the [Helm chart repo](https://github.com/Martina-CTF/helm-charts). The Helm chart requires that you have [Kyverno](https://kyverno.io/) installed in your cluster.

In contrast to the Docker Compose deployment, the Helm chart will create a service account with the minimum required permissions to be able to perform full Ahaz functionality, permissions in namespaces are automatically added via Kyverno.

The deployment may be customised using the `values.yaml` file found inside the chart.

The chart can be deployed using `helm install ahaz oci://ghcr.io/martina-ctf/helm-charts/ahaz`, values for the chart can be found [here](https://github.com/Martina-CTF/helm-charts/blob/main/charts/ahaz/values.yaml).

## Development

For development purposes, a `kind` cluster can be created using `uv run create-cluster`. The cluster can later be removed using `uv run delete-cluster`.

The process also locally builds an Ahaz image and pushes it to the local registry, the image may be updated using `uv run build` or `uv run watch`, in which case the image will be rebuild on every file change in the project.

## Host Cluster

In addition to deploying Ahaz either through Docker Compose or through Helm, it is also necessary to configure the cluster which will host Ahaz namespaces.

As a bare minimum, it is necessary to apply the respective taints and labels to nodes that will be used to host the VPN and task pods.

The following taints may be applied to nodes:

- `ahaz-controller/node-role` - role of the node in Ahaz; may be either `PreferNoSchedule`, `NoSchedule` or `NoExecute` depending on the threat model
  - `vpn` - This node is provisioned to host VPN pods.
  - `task` - This node is provisioned to host task pods.
  - `shared` - This node is shared between both task and VPN pods.

The following labels may be applied to nodes:

- `ahaz-controller/node-role` - role of the node in Ahaz
  - `vpn` - This node may host VPN pods.
  - `task` - This node may host task pods.
  - `shared` - This node may host both task and VPN pods.
  - `unmanaged` - This node is not to be used by Ahaz.

### Examples

#### Single-node setup

```
kubectl label nodes <node-name> ahaz-controller/node-role=shared
```

#### Multi-node setup

On every VPN node:

```
kubectl taint nodes <node-name> ahaz-controller/node-role=NoExecute:vpn
kubectl label nodes <node-name> ahaz-controller/node-role=vpn
```

On every task node:

```
kubectl taint nodes <node-name> ahaz-controller/node-role=NoExecute:task
kubectl label nodes <node-name> ahaz-controller/node-role=task
```

# Updating/Inserting Challenges

To update or insert challenges into the Ahaz database, you may use a MySQL client to connect to the database and execute the necessary SQL commands.

If your deployment is running via Docker Compose, you may temporarily expose the database port by uncommenting the relevant lines in `docker-compose.yaml`:

```yaml
k8s_controller_db:
    ...
    networks:
        ...
#       default
#    ports:
#     - "3306:3306"
```

If your deployment is running via Helm, you may port-forward the database service to your local machine:

```
kubectl port-forward -n ahaz-system svc/ahaz-db 3306:3306
```

# License

Ahaz is distributed under [AGPL-3.0](./LICENSE).
