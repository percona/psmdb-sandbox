# MongoDB environments with Terraform and Ansible

Create and manage MongoDB environments on AWS, GCP, Azure, CHAOS, or local Docker
containers. Provision local Libvirt/KVM virtual machines for manual configuration
with Ansible.

Use the **PSMDB Sandbox web UI** to configure and manage environments in your
browser, or run Terraform and Ansible directly.

The project supports Percona Server for MongoDB (PSMDB), with MongoDB Community
and Enterprise package options for VM-based deployments. Optional integrations
include Percona Backup for MongoDB (PBM), Percona Monitoring and Management (PMM),
and Percona ClusterSync for MongoDB (PCSM).

## What you can build

- Replica sets and sharded clusters, including multiple topologies in one environment.
- Backup and restore environments using PBM and provider object storage or SeaweedFS.
- Monitoring environments with PMM, including PMM clients without MongoDB on Docker,
  CHAOS, AWS, GCP, and Azure.
- Cluster synchronization scenarios with PCSM.
- Hosts with [Percona Toolkit](https://docs.percona.com/percona-toolkit/) installed on every
  MongoDB node (AWS, GCP, Azure, and CHAOS).
- Workload experiments using [plgm](https://github.com/Percona-Lab/percona-load-generator-mongodb) (Percona Load Generator for MongoDB).
- Environments with TLS, audit logging, LDAP authentication, or Vault-backed PSMDB
  encryption at rest.

Feature availability depends on the deployment target, MongoDB distribution, and
version. See the linked guides for configuration and compatibility.

## Deployment targets

| Target | Infrastructure | Software configuration | Web UI |
|---|---|---|---|
| [AWS](terraform/aws/README.md) | Terraform | Ansible | Yes |
| [GCP](terraform/gcp/README.md) | Terraform | Ansible | Yes |
| [Azure](terraform/azure/README.md) | Terraform | Ansible | Yes |
| [CHAOS](terraform/chaos/README.md) | Terraform with the private CHAOS provider | Ansible | Yes |
| [Docker](terraform/docker/README.md) | Terraform | Container configuration through Terraform | Yes |
| [Libvirt/KVM](terraform/libvirt/README.md) | Terraform | Run Ansible manually after provisioning | No |

Docker deployments use Percona MongoDB images. AWS, GCP, Azure, and CHAOS support
PSMDB, MongoDB Community, and MongoDB Enterprise package selections, subject to
package availability.

Docker also supports the cloud-style TLS/x.509 controls, with an offline signing
container and verified client connections. See [Docker TLS](terraform/docker/README.md#tls-and-x509-member-authentication)
for setup and the `preferTLS` plaintext-client limitation.

## Quick start: local Docker with the web UI

### 1. Download a release

Each [GitHub release](https://github.com/percona/psmdb-sandbox/releases) ships a
prebuilt bundle for Linux and macOS on amd64 and arm64. The bundle holds the web UI
binary together with the Terraform, Ansible, and script files it runs, so no Go
toolchain or repository checkout is needed. For example, on an Apple silicon Mac:

```bash
VERSION=0.36.0   # pick the latest release
curl -LO https://github.com/percona/psmdb-sandbox/releases/download/$VERSION/psmdb-sandbox_${VERSION}_darwin_arm64.tar.gz
tar -xzf psmdb-sandbox_${VERSION}_darwin_arm64.tar.gz
cd psmdb-sandbox
```

Use `linux_amd64`, `linux_arm64`, or `darwin_amd64` for other systems. Each release
also has a `SHA256SUMS` file to verify the download with `shasum -a 256 -c`.

The macOS binaries are not signed, so Gatekeeper blocks them when they were
downloaded with a browser. Clear the quarantine flag once after extracting:

```bash
xattr -d com.apple.quarantine psmdb-sandbox
```

To run from source instead, clone the repository and follow the
[web UI guide](ui-go/README.md#run-from-source).

### 2. Install prerequisites

If the tools are not already installed, run from the bundle directory:

```bash
./scripts/install-prerequisites.sh --docker
```

The installer supports macOS with an existing Homebrew installation, Debian-family
Linux, and RHEL-family Linux. It installs common controller tools and required
Ansible collections, plus Docker. Add `--ui` when running from source to install Go.

Start Docker Desktop on macOS. On Linux, ensure Docker is running and your user has
permission to access it; group changes require a new login session.

### 3. Start the web UI

```bash
./psmdb-sandbox
```

Open **http://127.0.0.1:5001**. The UI finds the Terraform and Ansible files next to
the binary and keeps its state in the `data/` directory of the bundle.

### 4. Create an environment

1. Select **Docker**.
2. Configure a replica set or sharded cluster and select any supporting services.
3. Save the configuration and choose **Deploy**.
4. Follow deployment output in the browser.
5. Use **Hosts & Connections** to find connection commands and service URLs.
   For Docker TLS connections, **Connect** separates host connections (export the
   CA first, then use the displayed URI or host mongosh command) from in-container
   connections (use the container's existing CA; no export needed). Commands appear
   in dark code boxes, each with a **Copy to clipboard** button.
   Both host and in-container connection commands include the test credentials.
6. Choose **Destroy** when finished to remove the environment's resources.

The UI also supports cloud deployments, stop/restart operations, reset operations,
and supported topology expansion. It is written in Go with no third-party Go
dependencies; deployments use the external tools described below.

See the [web UI guide](ui-go/README.md) for provider settings, screenshots,
environment states, upgrades, and building from source.

## Prerequisites

Use **Terraform 1.9+** for all targets. VM-based MongoDB installation also requires
**Ansible core 2.14+**, controller-side **Python 3.9+**, the collections in
`ansible/requirements.yml`, and SSH access. Running the UI from source requires
**Go 1.22+**; the release bundles do not. Docker deployments require a reachable Docker Engine 20.10+.

Install common controller tools from the repository root:

```bash
./scripts/install-prerequisites.sh
```

Select additional dependencies for your target:

```bash
./scripts/install-prerequisites.sh --aws
./scripts/install-prerequisites.sh --gcp
./scripts/install-prerequisites.sh --azure
./scripts/install-prerequisites.sh --libvirt
```

Add `--ui` to install Go for the web UI. Use `--all` to install every applicable
target dependency, or `--dry-run` to preview installation commands. The installer
requires `sudo` on Linux.

Collections are installed as the invoking user, not root. Run the installer as
the same user that runs the UI. It checks minimum controller tool versions and
stops with guidance if an OS repository supplies an obsolete version; upgrade
that tool and rerun. The UI prerequisite dialog also checks collection versions
and Docker daemon access, rather than only checking whether executables exist.

Additional setup:

- **AWS, GCP, and Azure:** configure provider credentials, account permissions, and
  SSH keys. The UI requires the corresponding cloud CLI; manual Terraform workflows
  can use the provider's supported authentication methods.
- **CHAOS:** install the privately distributed `percona/chaos` Terraform provider
  separately and configure provider credentials and SSH access.
- **Libvirt/KVM:** use a Linux host and follow the target guide for virtualization,
  images, and access configuration.

The prerequisite installer does not configure cloud credentials, generate SSH keys,
bootstrap Homebrew, or obtain the private CHAOS provider.

## Deploy without the web UI

Each target directory contains its own configuration examples and deployment
instructions:

- [AWS](terraform/aws/README.md)
- [GCP](terraform/gcp/README.md)
- [Azure](terraform/azure/README.md)
- [CHAOS](terraform/chaos/README.md)
- [Docker](terraform/docker/README.md)
- [Libvirt/KVM](terraform/libvirt/README.md)

For a minimal local Docker replica set, with Docker running, start from the
repository root:

```bash
cd terraform/docker
terraform init
terraform plan -var-file=minimum.tfvars
terraform apply -var-file=minimum.tfvars
```

The checked-in `minimum.tfvars` disables PMM, PBM, SeaweedFS, and LDAP.

Remove that environment with:

```bash
terraform destroy -var-file=minimum.tfvars
```

For AWS, GCP, Azure, and CHAOS, Terraform provisions infrastructure and generates
inventories; run the [Ansible playbooks](ansible/README.md) afterward to install and
configure the software. The web UI orchestrates both steps.

Libvirt provisions base VMs. Prepare an inventory and run Ansible manually.

## Guides

| Topic | Documentation |
|---|---|
| Web UI and environment lifecycle | [UI guide](ui-go/README.md) |
| MongoDB installation and operational playbooks | [Ansible guide](ansible/README.md) |
| Supported topology expansion | [UI expansion workflow](ui-go/README.md#topology-expansion), [Ansible playbooks](ansible/README.md#running), [Docker expansion](terraform/docker/README.md#expanding-existing-docker-topologies) |
| plgm workloads | [Ansible workflow](ansible/README.md#plgm-load-generator), [Docker workflow](terraform/docker/README.md#simulating-a-workload-with-plgm) |
| ClusterSync | [Ansible workflow](ansible/README.md#percona-clustersync), [Docker workflow](terraform/docker/README.md#percona-clustersync-for-mongodb) |
| Vault-backed PSMDB encryption | [Encryption guide](docs/vault-encryption.md) |

## License

Licensed under the [Apache License 2.0](LICENSE).

## Support

This code is not supported by Percona. It is provided solely as a
community-contributed example and is not covered under any Percona services
agreement.
