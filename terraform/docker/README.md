# Deploy MongoDB on Docker with Terraform

For Percona 9.0 image availability and integration compatibility, see
[MongoDB 9.0 deployment notes](../../docs/mongodb-9.0.md). Docker remains
Percona-image-only; upstream MongoDB images are not part of this deployment path.

This module deploys the full Percona MongoDB stack on Docker containers:

- Percona Server for MongoDB
- Percona Backup for MongoDB
- PMM Client
- PMM Server (with Grafana Renderer)

It can also create:

- SeaweedFS server (with an S3-compatible storage bucket for PBM backups)
- plgm container (Percona Load Generator for MongoDB, for generating workloads)
- LDAP Server (optional for authentication)
- Percona ClusterSync for MongoDB (PCSM), disabled by default
- An offline certificate signer for optional TLS/X.509 deployments

By default it deploys one sharded cluster with 2 shards. Each shard is a 3-node PSA replica set running the latest component versions.

### Minimum `tfvars`

The checked-in [`minimum.tfvars`](./minimum.tfvars) is the smallest standalone
replica-set deployment. It disables PMM, PBM, SeaweedFS, and LDAP so no supporting
containers are required.

```hcl
prefix = "myenv"

clusters = {}

replsets = {
  rs01 = {
    enable_pmm = false
    enable_pbm = false
  }
}

pmm_servers  = {}
  seaweedfs_servers = {}
ldap_servers  = {}
```

Apply it with `terraform apply -var-file=minimum.tfvars`.

`mongodb_root_password` may contain only letters, digits, `_`, `.`, `~` and `-`
(up to 64 characters), because it is passed to `mongosh` in shell commands.

### Image architecture

Image pulls and custom builds use the Docker daemon's native platform by default,
except for the amd64-only components noted below.
For example, Docker Desktop on Apple Silicon selects `linux/arm64`, not macOS
images. This also works when Terraform itself runs under emulation or connects
to a remote Docker daemon.

In the web UI, the equivalent selector is **Basics → Docker Settings → Image
architecture**: choose **Native** (default), **AMD64**, or **ARM64**. The selection
is retained when editing, duplicating, or saving a reusable profile.

For standalone Terraform, set the platform in your `tfvars`:

```hcl
docker_platform = "linux/amd64" # or "linux/arm64"; omit for native selection
```

The override applies to MongoDB, PBM (including its custom multi-stage image),
PMM and supporting services, bare-client builds, and the TLS signer. Registry
digest pinning is preserved: a multi-platform index still lets Docker select
the matching architecture. A single-platform digest or tag must already match
the requested platform. Not every component/version publishes ARM64 images;
choose a compatible tag or explicitly request an emulated platform when needed.
Two components currently need amd64 emulation on ARM hosts:

- Watchtower defaults to `linux/amd64` because `percona/watchtower:latest` only
  publishes amd64. An explicit `docker_platform` overrides this too; to request
  ARM64, also provide a compatible `pmm_servers.<name>.watchtower_image`.
- plgm remains `linux/amd64` because its integration uses an amd64-only release
  binary, regardless of `docker_platform`.

This setting is intended for new environments, not an architecture migration of
existing data volumes. The Terraform Docker provider can reuse locally cached
images without checking their architecture, even with an explicit platform.
If an image was previously pulled for another architecture, use a matching
architecture-specific digest or pre-pull the intended platform before creating
the environment. Do not remove images used by running environments.

Run the plan-only platform regression tests with `terraform init` followed by
`terraform test -filter=tests/platform.tftest.hcl`. Providers are mocked; the
tests do not pull images, build containers, or change running environments.

### TLS and X.509 member authentication

Docker uses the same **Provision certificate authority** and per-topology
**Enable TLS/x.509** controls as cloud deployments. For standalone Terraform,
extend the minimum example with:

```hcl
enable_ca    = true
ca_placement = "dedicated"

replsets = {
  rs01 = {
    use_tls    = true
    enable_pmm = false
    enable_pbm = false
  }
}
```

`clusters.<name>.use_tls` works the same way. TLS defaults to off, and TLS and
plaintext topologies can share an environment. Enabling TLS requires the CA.
Search/mongot and managed TLS cannot currently be enabled on the same topology.
Changing TLS on an existing data volume is rejected; create a new environment
instead. This does not migrate existing deployments.

Like cloud deployments, TLS enables `clusterAuthMode=x509` and `preferTLS` on
every MongoDB role, including arbiters and mongos. **`preferTLS` still accepts
plaintext clients**; it is not a TLS-enforcement setting. Password/SCRAM
authentication remains available, and application client certificates are
optional. Health checks, provisioning, PMM MongoDB connections, PBM, and
ClusterSync use TLS and validate the generated CA. PMM-server HTTPS configuration
is independent of MongoDB TLS.

Docker uses a dedicated, offline signing container rather than a VM or the PMM
container. Its small Alpine/OpenSSL image is built on first use. Signing has no
network access and exposes no port. Root/intermediate CA private keys and issued
material persist in an environment-scoped Docker volume. Each MongoDB node gets
its own read-only certificate volume, including a separate automation client
identity. Private keys never become Terraform outputs, state values, or image
build inputs. PMM gets a client-only volume owned by its agent UID (1002), not
the member's private key. ClusterSync gets a public-only trust volume. The load
generator gets its own automation client certificate and CA, not a member key.

Normal applies, restarts, and added nodes reuse existing certificates. The root,
intermediate, and leaf certificates last approximately five, two, and one year,
respectively. Missing CA files, changed certificate identities, and expired or
nearly expired leaves fail instead of silently rotating credentials. Certificate
rotation and importing external CAs are not implemented. Back up the CA and node
certificate volumes together if the environment must be recoverable. Terraform
destroy removes the volumes; duplicated environments get independent CAs. Public
CA files exported manually to your workstation are not removed automatically.

#### Verified connections

The UI connection dialog provides CA export and connection commands. For the
example above (`prefix = "myenv"`):

```bash
docker exec myenv-rs01-svr0 cat /etc/mongodb-tls/test-ca.pem > myenv-rs01-test-ca.pem
mongosh 'mongodb://localhost:27017/admin?directConnection=true&tls=true' \
  --tlsCAFile ./myenv-rs01-test-ca.pem -u root -p
```

This host-side URI connects to one member, which might not be primary after an
election. Replica-set discovery returns container DNS names, not host-side
`localhost` ports. For full discovery, connect from the Docker network:

```bash
docker exec -it myenv-rs01-svr0 mongosh \
  'mongodb://myenv-rs01-svr0:27017,myenv-rs01-svr1:27018/admin?replicaSet=myenv-rs01&tls=true' \
  --tlsCAFile /etc/mongodb-tls/test-ca.pem -u root -p
```

Certificates cover container short/FQDN names and localhost/loopback access.
Arbitrary remote hostnames or Docker bridge IPs are not covered. Use the Docker
network or a supported localhost connection, not `tlsAllowInvalidCertificates`
or hostname-verification bypasses. mongos connections use their published host
ports and do not need `directConnection=true`.

For plgm, use container DNS names in the workload URI and configure both client
files (current plgm releases enable TLS when both are present):

```yaml
connection_params:
  tls_ca_file: /etc/mongodb-tls/test-ca.pem
  tlsCertificateKeyFile: /etc/mongodb-tls/client.pem
```

These paths exist **inside the load-generator container**, not on your
workstation. If using the browser's TLS file pickers, export these two files
from that container first, keep the client PEM private (`0600`), and upload them
under **Expert → Connection → TLS Client Settings**. Do not rely on adding
`tls=true` to the URI alone: plgm can override it when TLS client files are unset.
PBM agents also mount the node's server certificate at the same path used by
mongod, so physical restore can start mongod with its captured TLS configuration.

#### Testing

Unit and mocked Terraform tests do not deploy containers:

```bash
python3 -m unittest discover scripts/tests
terraform -chdir=terraform/docker init -backend=false
terraform -chdir=terraform/docker test
```

Run disposable live fixtures from the repository root (Docker, Terraform,
Python, and OpenSSL required):

```bash
python3 scripts/test-docker-tls.py
python3 scripts/test-docker-tls.py --cluster
python3 scripts/test-docker-tls.py --pbm --pmm
python3 scripts/test-docker-tls.py --scale
python3 scripts/test-docker-tls.py --physical
python3 scripts/test-docker-tls.py --pcsm
python3 scripts/test-docker-tls.py --vault --physical
```

The runner copies source into a temporary directory, uses a unique prefix and
independent Terraform state, and destroys only its own fixture. It checks every
MongoDB role, mixed plaintext/TLS operation, certificate and hostname validation,
restart, and repeated apply. Optional flags check logical PBM backup and PMM
registration; `--scale` adds a member (or a shard with `--cluster`). `--physical`
also restores a physical PBM backup and verifies the recovered document (replica
sets only). `--pcsm` copies a document from the TLS source to a plaintext target,
checking the per-endpoint TLS configuration. It enables PMM because the existing
ClusterSync deployment requires it. These destructive restore/migration checks
run only against the runner's disposable fixtures, never existing environments.
`--vault` combines these checks with Vault-backed encryption at rest.

### Environment identification

Every managed container receives the label `psmdb-sandbox.environment`, whose
value is the root `prefix`. Use a unique, nonempty prefix for each environment.
The web UI uses an exact label filter for discovery and stop/restart operations,
with an anchored name fallback for older containers that do not have the label.

Adding this label to existing containers may cause Terraform to replace them on
the next apply. This can interrupt the whole environment even though MongoDB
data volumes are separate resources. Back up valuable data and review the plan
before upgrading an existing environment. No migration runs automatically.

Additional clusters can be defined in a `.tfvars` file. Example:

```
clusters = {
    "cl01" = {
        env_tag               = "test"
        configsvr_count       = 3
        shard_count           = 2
        shardsvr_replicas     = 3
        arbiters_per_replset  = 0
        mongos_count          = 2
    }
    "cl02" = {
        env_tag               = "prod"
        configsvr_count       = 3
        shard_count           = 2
        shardsvr_replicas     = 3
        arbiters_per_replset  = 0
        mongos_count          = 2
    }    
}

replsets = {}

pmm_servers = {
  "pmm-server" = {}
}

seaweedfs_servers = {
  "seaweedfs" = {}
}

ldap_servers = {}
```

By default, no standalone replica sets are created. To provision one outside a sharded cluster, use a `.tfvars` file like this:

```
clusters = {}

replsets = {
    "rs01" = {
        env_tag      = "test"
        replset_port = 27020
        arbiter_port = 27027
    }
}

pmm_servers = {
  "pmm-server" = {}
}

seaweedfs_servers = {
  "seaweedfs" = {}
}

ldap_servers = {}
```

If you want only a replica set with no PMM or PBM, use:
```
clusters = {}

replsets = {
    "rs01" = {
        env_tag      = "test"
        enable_pmm = false
        enable_pbm = false
    }
}

pmm_servers = {}

seaweedfs_servers = {}

ldap_servers = {}
```

## Prerequisites

- Terraform 1.0+
- Docker Engine or Docker Desktop, running and accessible to the current user

On supported macOS, Debian-family Linux, or RHEL-family Linux controllers, install
both with the repository installer from the root directory:

```bash
./scripts/install-prerequisites.sh --docker
```

macOS requires Homebrew to be installed beforehand. Start Docker Desktop after
installation. On Linux, start a new login session after adding yourself to the
`docker` group. See the root [prerequisites](../../README.md#prerequisites) for
installer scope and limitations.

### Windows

The repository installer does not support Windows. Use WSL and install Terraform
and Docker Desktop manually as described below.

- Install [WSL](https://learn.microsoft.com/en-us/windows/wsl/install)
  Open PowerShell or Windows Command Prompt in administrator mode by right-clicking and selecting "Run as Administrator".

  ```
  wsl --install
  ```

- Install a Linux distribution. For example:
```
wsl --install -d  Ubuntu
```

- Open the `Ubuntu` app from Windows Menu and proceed with the creation of a Linux user and password of your choice.

- [Install Terraform](https://developer.hashicorp.com/terraform/install) inside Linux. Example for Ubuntu:

  ```
  wget -O - https://apt.releases.hashicorp.com/gpg | sudo gpg --dearmor -o /usr/share/keyrings/hashicorp-archive-keyring.gpg
  echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/hashicorp-archive-keyring.gpg] https://apt.releases.hashicorp.com $(lsb_release -cs) main" | sudo tee /etc/apt/sources.list.d/hashicorp.list
  sudo apt update && sudo apt install terraform
  ```

- Install [Docker Desktop on WSL](https://docs.docker.com/desktop/features/wsl/#turn-on-docker-desktop-wsl-2). Depending on your Windows version, Docker Desktop may prompt you to enable WSL 2 during installation.


## Initial Setup

1. Clone this repository to your machine

    ```
    git clone https://github.com/percona/mongo_terraform_ansible.git
    ```

2. Go to the directory
    
    ```
    cd mongo_terraform_ansible/terraform/docker
    ```

3. Initialize Terraform 

    ```
    terraform init
    ```

If no errors, proceed to the next section.

## User Guide

1. Create a `tfvars` file with your desired configuration. See the examples above.

    ```
    vi example.tfvars
    ```

2. Run Terraform to create the resources

    ```
    terraform apply -var-file="example.tfvars"
    ``` 

3. Check that all the created containers are running correctly

    ```
    docker ps -a
    ```
    Status should be `Up` and `healthy`.

4. For a sharded cluster, connect to a `mongos` router. Example:

    ```
    docker exec -it cl01-mongos00 mongosh admin -u root -p percona
    sh.status()
    ```

5. For a replica set, connect to any member. Example:

    ```
    docker exec -it rs01-svr0 mongosh admin -u root -p percona
    rs.status()
    ```

- You do not need to run Ansible for Docker-based deployments.

## Expanding Existing Docker Topologies

Supported Docker scale-out changes are handled by Terraform during `terraform apply`:

- Increase `shard_count` to add one or more shards to a sharded cluster.
- Increase `data_nodes_per_replset` to add data-bearing members to a standalone replica set.
- Add a new sharded cluster or standalone replica set to the `.tfvars` file.

Example: add a third shard to `cl01`:

```hcl
clusters = {
  cl01 = {
    shard_count = 3
  }
}
```

Then apply:

```bash
terraform apply -var-file="example.tfvars"
```

Unsupported topology changes are not implemented:

- Reducing `shard_count` or `data_nodes_per_replset`.
- Changing `configsvr_count` after deployment.
- Changing `shardsvr_replicas` on existing shards.
- Changing `arbiters_per_replset` on existing clusters or replica sets.

If using the Go UI, unsupported changes are blocked before Terraform runs.

## Audit Plugin

Both `clusters` and `replsets` support:

- `enable_audit = false` by default
- `audit_filter` with a built-in write-focused default filter for non-system users

Example:

```hcl
replsets = {
  rs01 = {
    env_tag      = "test"
    enable_audit = true
  }
}
```

## PMM Monitoring

- Access PMM at `https://127.0.0.1:8443`. Default credentials: `admin/admin`. PMM's login page prompts you to change the default password; click Skip to keep it.

- Grafana renderer is installed so PMM graphs can be exported as PNG images.

### PMM Extensions

Set `enable_extensions = true` on a `pmm_servers` entry to run the PMM Extensions side-car, `<pmm-server>-extensions`, next to that PMM Server. It needs PMM Server 3.10 or newer:

```
pmm_servers = {
  "pmm-server" = {
    pmm_server_image  = "perconalab/pmm-server:3.10.0-rc"
    enable_extensions = true
  }
}
```

PMM Server serves the side-car under `https://127.0.0.1:8443/extensions/`, so the side-car publishes no ports of its own. Its image is set with `extensions_image` (default `percona/pmm-extensions:3.10.0-rc1`), and it syncs PMM's inventory every `extensions_inventory_sync_minutes` (default 1). PMM Server's embedded Nomad server is enabled as well, since PMM Extensions runs its tasks through it.

PMM Extensions can only run a task on a node whose pmm-agent has started a Nomad client, and only those nodes are offered as the Execution Host. The stock `pmm_client_image` lacks what that needs, so the clusters and replica sets reporting to a PMM Server with `enable_extensions = true` get a PMM client image built locally on top of it, `<cluster or replset>-pmm-client-nomad`. It adds `iproute` for Nomad, `python3` for the task wrappers, and `mongosh` and the OS tools the diagnostics scripts call. The containers keep running as the unprivileged `pmm-agent` user. `sysstat` is not in the UBI repositories, so scripts skip their `iostat` and `mpstat` samples.

mongod runs in its own container, not in the PMM client's, so scripts that take a MongoDB host need the mongod container's name and port rather than the default `localhost:27017`, for example `rs01-svr0` and `27017`. Scripts that only work on the mongod host itself, such as those that collect its config files, logs or FTDC data, or that connect to `localhost` without a host option, do not work on these nodes. Use a [PMM client without MongoDB](#pmm-clients-without-mongodb) with a MongoDB installed by PMM Extensions for those.

### PMM clients without MongoDB

`pmm_bare_clients` adds containers that run only a PMM client, registered with the PMM Server as generic nodes. Each one is built locally from `base_image`, which can be any Debian, Ubuntu or RHEL-compatible image, with systemd as PID 1 and `pmm-client` installed from percona-release, so PMM Extensions can install and manage MongoDB on it the way it would on a VM. Each client registers with the PMM server named by its `pmm_host` (default `pmm-server`), which has to be in `pmm_servers`:

```
pmm_bare_clients = {
  client01 = {}
  client02 = {
    base_image         = "rockylinux:9"
    pmm_client_repo    = "testing"
    pmm_client_version = "3.10.0"
  }
}
```

The containers need `SYS_ADMIN`, unconfined seccomp and AppArmor profiles, and the host's cgroup tree for systemd and for the Nomad client in pmm-agent.

## PBM Backup

- A dedicated `pbm-cli` container is deployed for PBM commands. Example:

```
docker exec -it cl01-pbm-cli pbm status
```

- Browse buckets and objects at `http://127.0.0.1:8888/buckets/` (set `seaweedfs_filer_port` to publish the filer UI on another host port). The SeaweedFS Admin UI is at `http://127.0.0.1:9333`, and the S3 endpoint used by PBM is `http://127.0.0.1:8333`. Default test credentials: `seaweedfs/seaweedfs-secret`.

## Percona ClusterSync for MongoDB

PCSM is disabled by default. Before enabling it, create a host file readable only by its owner (mode `0600`) using shell-compatible assignments:

```sh
PCSM_SOURCE_URI='mongodb://source-user:source-password@source-host:27017'
PCSM_TARGET_URI='mongodb://target-user:target-password@target-host:27017'
```

Pass only its path through Terraform:

```hcl
enable_pcsm      = true
pcsm_env_file    = "/absolute/path/to/pcsm.env"
pcsm_source_kind = "cluster"
pcsm_source_name = "cl01"
pcsm_target_kind = "cluster"
pcsm_target_name = "cl02"
```

`pcsm_source_kind` and `pcsm_target_kind` must both be `cluster` or both be `replset`. The names must be different keys in the corresponding `clusters` or `replsets` map. Terraform records these nonsecret selectors as Docker labels only; it does not generate an Ansible inventory because Docker configures MongoDB directly.

Terraform mounts the file read-only and never reads its contents, so the URIs are not stored in Terraform state. One `<prefix>-pcsm` container and one `<prefix>-pcsm-pmm-client` sidecar are attached to the environment network after all MongoDB modules complete. The sidecar registers the PCSM exporter in PMM as `<prefix>-pcsm-pcsm`; port `2242` is kept inside the Docker network and is not published to the host. The PMM Server is selected with `pcsm_pmm_host`, using the same prefixing rules as MongoDB PMM clients. PCSM defaults to image `percona/percona-clustersync-mongodb:0.9.0`, 2 CPUs, and 1024 MiB of memory. The host path must be shared with Docker Desktop where applicable.

## Simulating a workload with plgm

- When `enable_plgm = true`, a dedicated `<prefix>-plgm` container runs the [plgm](https://github.com/Percona-Lab/percona-load-generator-mongodb) Web UI. The image installs the latest plgm release, resolved through the GitHub API at plan time and verified against the SHA-256 digest GitHub publishes for the asset, on `plgm_os_image` (Alpine). The image is rebuilt on the next apply whenever a newer release is available.
- plgm only publishes linux-amd64 binaries, so the image is always built for `linux/amd64`. On Apple Silicon it runs under emulation; throughput numbers there are not representative.
- The Web UI is published on the host loopback only: open `http://localhost:9999` (change with `plgm_external_port`). The environment page in the sandbox UI links to it.
- plgm is not preconfigured. In its Web UI, enter a connection string reachable from the Docker network, for example `mongodb://root:percona@<prefix>-cl01-mongos00:27017/?authSource=admin`, choose or define a workload, and launch it. In auto sharding mode plgm creates and shards its own collections on sharded clusters.

## LDAP

- Access the LDAP management interface at `http://127.0.0.1:8080` (set `ldap_external_admin_port` to change the host port) with `cn=admin,dc=example,dc=com`. Default password: `admin`.

- By default, the `example.com` organization is created. You can pre-create users with Terraform or add them manually in the management UI.

- Create the LDAP users in MongoDB and assign them a role. For example:

  ```
  docker exec -it cl01-mongos00 mongosh admin -u root -p percona
  db.getSiblingDB("$external").createUser( { user: "bob", roles: [ { role: "read", db: "test" } ] } );
  ```

  Then you can authenticate as that user with:
  ```
  mongosh -u bob -p ***** --port 27017 --authenticationMechanism=PLAIN --authenticationDatabase=$external
  ```

## Cleanup

- Remove all resources and start over with:

  ```
  terraform destroy
  ```
