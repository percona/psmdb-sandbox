# PSMDB Sandbox

A portable, zero-dependency web frontend for **psmdb-sandbox** written in Go.

## Overview

The UI lets you configure, deploy, stop, restart, reset, and destroy environments without
editing `.tfvars` files manually. It writes Terraform variable files into the matching
`terraform/<platform>/` directory and streams job output live in the browser.

Supported platforms:

- AWS
- GCP
- Azure
- CHAOS
- Docker

MongoDB 9.0 is available as an explicit Community/Enterprise package selection
for fresh VM environments. PSMDB releases and Docker images depend on published
Percona artifacts. See [MongoDB 9.0 deployment notes](../docs/mongodb-9.0.md) for
integration compatibility and examples. New configurations default to the latest
available GA PSMDB release.

## Requirements

- Nothing extra when using a [release bundle](#release-bundles)
- **Go 1.22+** to run from source (install with `./scripts/install-prerequisites.sh --ui` from the repository root)

Optional, depending on the environment type you want to deploy:

- Terraform 1.9+ for all platforms. AWS, GCP, Azure, and CHAOS also need Ansible core 2.14+, controller Python 3.9+, OpenSSH, and the collections in `ansible/requirements.yml` (`./scripts/install-prerequisites.sh`)
- A reachable Docker Engine 20.10+ for Docker environments (`./scripts/install-prerequisites.sh --docker`)
- The corresponding cloud CLI for AWS, GCP, or Azure (`--aws`, `--gcp`, or `--azure`); the UI uses these commands to configure and validate credentials

The installer supports macOS with Homebrew already installed plus Debian- and
RHEL-family Linux. It does not configure provider credentials. See the root
[prerequisites](../README.md#prerequisites) for all target flags and requirements.

## Release bundles

Every [GitHub release](https://github.com/percona/psmdb-sandbox/releases) has a
`psmdb-sandbox_<version>_<os>_<arch>.tar.gz` bundle for `linux` and `darwin` on
`amd64` and `arm64`, plus a `SHA256SUMS` file. Windows is not supported, since
Ansible cannot run on a Windows controller. A bundle extracts to:

```
psmdb-sandbox/
  psmdb-sandbox      the web UI binary
  terraform/         Terraform code for every platform
  ansible/           playbooks and templates
  scripts/           prerequisite installer and helpers Terraform calls
  docs/  README.md  LICENSE
```

Start it from anywhere; it locates `terraform/` and `ansible/` next to the binary:

```bash
./psmdb-sandbox            # serve the UI on http://127.0.0.1:5001
./psmdb-sandbox -version   # print the release version
```

Terraform writes each environment's state, variables, inventory, and SSH config into
`terraform/<platform>/`, and the UI keeps its registry, settings, jobs, and secrets in
`data/`, so the bundle directory must stay writable.

The macOS binaries are not signed. If Gatekeeper refuses to open one downloaded
through a browser, clear the quarantine flag:

```bash
xattr -d com.apple.quarantine psmdb-sandbox
```

### Upgrading

Stop the UI and extract the new release over the existing directory, from the
directory that contains `psmdb-sandbox/`:

```bash
tar -xzf psmdb-sandbox_<new-version>_<os>_<arch>.tar.gz
```

Extracting in place replaces the code and keeps the files the UI created, since the
archive contains no state.

Keep the installation at the same absolute path. Settings, `.tfvars` files,
inventories, SSH configs, and Terraform state record absolute paths inside it, such as
uploaded SSH keys under `data/secrets/` and Vault material, so copying them into a
directory at a different path leaves those references pointing at the old location.
To start from a clean copy, move the old directory aside, extract the new release at
the original path, and move `data/` and the generated `terraform/<platform>/` files
(`*.tfstate*`, `*.tfvars`, `*_inventory_*`, `*_ssh_config_*`) back into it.

## Run from source

```bash
git clone https://github.com/percona/psmdb-sandbox.git
cd psmdb-sandbox/ui-go
UI_REPO_DIR=.. go run .
```

Then open `http://127.0.0.1:5001` in your browser.

To build a binary:

```bash
cd ui-go
go build .
UI_REPO_DIR=/path/to/psmdb-sandbox ./psmdb-sandbox
```

To build a release bundle locally from the committed `HEAD`:

```bash
scripts/package-release.sh 0.0.0-dev darwin arm64   # writes dist/psmdb-sandbox_0.0.0-dev_darwin_arm64.tar.gz
```

Pushing a tag such as `0.36.0` runs `.github/workflows/release.yml`, which tests,
builds all four bundles, and attaches them with `SHA256SUMS` to the GitHub release.

## Environment Variables

| Variable      | Default           | Description                                                    |
|---------------|-------------------|----------------------------------------------------------------|
| `PORT`        | `5001`            | TCP port to listen on                                          |
| `UI_HOST`     | `127.0.0.1`       | Bind address; use `0.0.0.0` to listen on all interfaces        |
| `UI_ALLOWED_HOSTS` | empty | Comma-separated host names accepted in the `Host` header, besides `localhost`, IP addresses, and `UI_HOST` |
| `UI_AUTH_TOKEN` | empty | Token required on every request; mandatory when `UI_HOST` is not a loopback address (minimum 16 characters: letters, digits, `_ . ~ -`) |
| `UI_REPO_DIR` | binary's directory | Repository root containing `terraform/` and `ansible/`. Required unless those directories sit next to the binary, as in a release bundle |
| `UI_DATA_DIR` | `./data`, or `data/` next to the binary when `UI_REPO_DIR` is unset | Writable directory for state, settings, jobs, and secrets |

The web UI templates and static assets are embedded in the PSMDB Sandbox binary. The
Terraform and Ansible files still run from disk, which is why release bundles ship
them next to the binary.

### Default images

An optional `.env` file in the repository root sets the images the configure page starts
new environments and blocks with, for example to try a release candidate:

```
PMM_SERVER_IMAGE=perconalab/pmm-server:3.10.0-rc
PMM_CLIENT_IMAGE=perconalab/pmm-client:3.10.0-rc
PMM_EXTENSIONS_IMAGE=percona/pmm-extensions:3.10.0-rc1
```

It is read at startup and applies to new environments only; editing an existing environment
keeps the built-in defaults, so saving it does not change an image it never set.

## Screenshots

### Environment list

The environment list shows each environment's status, platform and location,
topology, MongoDB/PBM/PMM versions, and age. Filter by name or platform, sort by
name, status, or creation time, and use **Show destroyed** to include destroyed
environments, which are hidden by default. The **⋯** menu on each row offers
**Duplicate**, **Start**, **Stop**, **Restart**, **Destroy**, and **Remove**.
**Start** runs the restart action, which also brings up stopped services and
containers. Destroy from the menu keeps the definition; use **Remove** afterwards
to delete it. Click a row to manage it. **Refresh** reloads the list from
`data/environments.json`, picking up changes made outside the UI. **Settings** opens
provider credentials and SSH configuration.

For container images, the versions are read from the running containers after
each successful deploy, so a floating tag such as `latest` or `8.0` shows the
real version (for example `8.0.32-14`). This covers PSMDB, PBM and PMM Server on
Docker, and the PMM Server container on cloud and VM platforms. Until an
environment has been deployed, the list shows the configured tag.

![Environment list](static/readme/environment-list.png)

### Environment detail

The environment detail page provides deployment actions, topology summary,
Hosts & Connections, and links to service web consoles (PMM, LDAP, SeaweedFS, and
the plgm load generator Web UI when enabled).

![Environment detail](static/readme/environment-detail.png)

---

## Environment states

| Status                    | Platform        | Meaning                                                                                                           |
|---------------------------|-----------------|-------------------------------------------------------------------------------------------------------------------|
| **Configured**            | all             | Saved but no infrastructure exists yet.                                                                           |
| **Deploy In Progress**    | all             | Terraform (+ Ansible for cloud) running in the background.                                                        |
| **Running**               | all             | All resources up and healthy. Reached after `Deploy`, `Install`, or `Restart`.                                    |
| **Stopped**               | all             | Resources gracefully stopped (`docker stop` / Ansible stop playbook).                                             |
| **Provision In Progress** | cloud only      | Terraform provisioning infra (no Ansible yet).                                                                    |
| **Provision Success**     | cloud only      | Terraform done; Ansible `Install` step starting automatically.                                                    |
| **Provisioned**           | cloud only      | Infra exists but Ansible has not run yet. Set after `Reset` or configure failure — run `Install` to continue.     |
| **Configure In Progress** | cloud only      | Ansible playbooks running. On success → **Running** (there is no `Configure Success` state).                      |
| **Destroy In Progress**   | all             | `terraform destroy` running.                                                                                      |
| **Deleted**               | all             | All resources were destroyed. The record remains in the list until **Cleanup Deleted** permanently purges it.     |
| **\*\_Failed**            | all             | Any action may fail; the status becomes `<action>_failed`. Re-run the action to retry.                            |

## How it works

1. **Platform selection** – choose AWS, GCP, Azure, CHAOS or Docker.
2. **Configuration editor** – opens in Templates; move freely between Templates,
    Basics, Clusters & replica sets, Resources,
    Optional services, Security, and Advanced. Sections that do not apply to the platform
    are omitted (for example, Docker has no cloud Resources section).
    - For Docker, **Basics → Docker Settings → Image architecture** selects
      **Native** (default), **AMD64**, or **ARM64**. Native matches the Docker
      daemon; forcing a different architecture requires Docker emulation and
      compatible image tags. The selection is saved with the environment and
      reusable profiles. Watchtower defaults to AMD64 and plgm always uses AMD64.
      Forcing ARM64 requires a compatible replacement Watchtower image. Use this
      setting for new environments, not to migrate existing data volumes.
    - **Customize** and advanced-settings panels start collapsed, including when
      editing saved configurations. Collapsing never clears their values.
      Validation can open a panel to reveal a setting that needs attention.
    - Collapsed topology cards summarize the distribution/image, member counts,
      monitoring, backups, Search, and TLS. **Edit** exposes the topology and
      major and minor/package versions. New clusters and replica sets open for
      editing with the latest available PSMDB in the release (GA) channel selected.
      Docker offers PSMDB only, with versions derived from available image tags.
      Environment tags sit beside the topology name; member counts are grouped
      under **Topology**. Audit logging sits alongside the other feature checkboxes.
      **Advanced Settings & Packages** holds MongoDB distribution, OS images, repository channels,
      agent package pins, custom images, audit filters, and port overrides.
      PMM/PBM major selectors are initialized from cached package versions while
      live metadata loads. Refreshes preserve valid version pins. Empty and failed
      lookups show an explanation and a Retry action instead of blank selectors;
      saving waits for current lookups and rejects enabled components with no
      available packages. PMM testing/experimental and OS-specific lookups never
      substitute Docker release tags for missing packages.
    - **Optional services → Add an optional service** enables the selected service
      and shows its checked control and settings. Uncheck it to disable the service
      and hide its section; select it again to re-enable it. Existing dependency
      confirmations still apply. Selecting PMM clients adds the first client;
      unchecking that service removes its clients. The info tooltip explains this
      and where to find Search and security settings. Search is configured
      per topology in Clusters & replica sets; TLS/CA, encryption, LDAP, and credentials are in Security.
      PMM clients without MongoDB are available on Docker, CHAOS, AWS, GCP, and Azure.
      AWS, GCP, and Azure clients use the environment machine image and replica set
      machine type, with a boot disk and no separate MongoDB data disk. Each client
      can override its PMM package channel and version. Clients require a PMM server,
      which the editor enables automatically.
    - **Backup (PBM)** on AWS, GCP, Azure, and CHAOS includes **Schedule & Retention**.
      **Backup schedule** and **Cleanup schedule** are 5-field cron expressions
      (minute hour day-of-month month day-of-week) with presets such as every
      6 hours or weekly; empty uses the default (daily at 00:02). Cron runs in the
      hosts' time zone, normally UTC. **Retention (days)** sets how long the cleanup
      job keeps backups, with new buckets also using it as their lifecycle expiry,
      and applies to existing buckets too. Values are passed to Ansible as
      `pbm_backup_schedule`, `pbm_purge_schedule`, and `pbm_retention_days` on the
      next deploy, and are included in reusable profiles. Docker has no scheduled
      backups, so the controls are not shown there.
    - New AWS and GCP configurations use the **Dev** hardware preset and automatically
      select **Ubuntu 24.04** when it is available in the machine image list. Saved
      image selections and hardware settings are preserved.
    - CHAOS compute/storage controls appear once in Resources, since they are
      shared by node role across the environment. Network rules and lifetime are
      directly editable, without a redundant Customize toggle.
    - A persistent summary shows MongoDB node totals (including arbiters, config
      servers and routers), hardware selection, services, and relevant warnings.
      Supporting service hosts are not included in the MongoDB node total.
    - The **Topology diagram** above the sections redraws as you edit. It shows
      the hosts each topology will create (mongos routers, config servers, shards,
      data nodes and arbiters). Each MongoDB node lists its main process
      (`mongod` or `mongos`) followed by the optional components deployed beside
      it: `pmm-agent`, `pbm-agent`, `mongot` and Percona Toolkit. On Docker the
      agents and `mongot` run as sidecar containers and are drawn dashed. It
      also shows the supporting hosts: PMM server, backup storage,
      Vault, CA, LDAP, plgm, PCSM and PMM clients. Arrows show how they
      interact. Data path, monitoring, backup and security arrows use different
      colours and line styles, and each family can be hidden from the legend.
      Large topologies collapse into "+N more" placeholders. Focusing a setting
      highlights what it affects, and selecting an element opens its settings.
      **Keep visible while scrolling** pins the diagram on wide screens; it is off
      by default because a pinned diagram covers part of the form. The diagram is
      read-only and is not saved with the configuration.
    - The environment page shows the same diagram, built from the saved
      configuration, under **Configuration Summary**. It reflects the definition
      rather than live host state. Selecting an element opens **Edit
      Configuration** at that topology or service; this is disabled while an
      operation is running.
    - The sticky **Save & Configure** action saves every section, including hidden
      settings. Saving does not deploy infrastructure. Validation errors link back
      to the affected setting and open its section when a field can be identified.
    - The editor reuses the existing defaults and service dependency rules. PMM
      agents require a PMM server, PBM agents require backup storage, and TLS
      requires a CA. Dependency changes are still reported by the form.
    - Image tags are fetched live from Docker Hub on startup and cached for 5 minutes.
    - Docker deployments can change the Percona image namespace, for example from
      `percona` to `perconalab`, while still using the same tag dropdowns.
    - Percona package release identifiers (`psmdb-80`, …) are fetched from the Percona
      repository listing on startup.
    - Cloud deployments can select `release`, `testing`, or `experimental` Percona
      repository channels for MongoDB, PBM, and PMM client packages.
    - Each cluster and replica set includes audit plugin controls. Audit is disabled by
      default. Docker environments use the built-in write-only filter for non-system users
      unless you override it.
    - An optional [plgm](https://github.com/Percona-Lab/percona-load-generator-mongodb) load
      generator can be enabled for Docker and cloud environments. The environment page links
      to the plgm Web UI (Docker: `http://localhost:9999`; cloud: `http://127.0.0.1:29999`
      through the SSH tunnel from the generated ssh_config). Workloads are configured in plgm.
3. **Save** – writes `<env_id>.tfvars` inside the corresponding `../terraform/<platform>/`
   directory and records the environment in `environments.json`.
4. **Deploy** – runs `terraform init && terraform apply` (and Ansible for cloud platforms)
   in a background goroutine. Output is streamed live via Server-Sent Events.
   If an existing environment's topology changed, the UI compares the saved desired
   topology with the last successful deploy before running Terraform.
5. **Stop / Restart** – for Docker environments, uses `docker stop` / `docker restart`
   selected by the exact `psmdb-sandbox.environment` container label; unlabeled
   legacy containers use an anchored environment-name match. For cloud environments, runs the Ansible
   `stop.yml` / `restart.yml` playbooks.
6. **Destroy** – runs `terraform destroy`. On success, the environment is marked
   **Deleted** and its Terraform files are removed. Use **Cleanup Deleted** from the
   environments list to permanently remove the record.
7. **Hosts & Connections** – after a successful deploy the environment detail page shows
   every host or container with its IP address, a copy-pasteable connect command
   (`ssh user@host` or `docker exec -it <name> bash`), MongoDB connection strings for
   every replica set and cluster, and clickable **Open** buttons for PMM and SeaweedFS
    Console URLs. All PMM-related containers (server, Grafana renderer, Watchtower,
     and per-node PMM client sidecars) are grouped together under a single **PMM** section.

PCSM logs in the environment page are displayed as plain text, with terminal color
and formatting codes removed. This applies to Docker and cloud environments;
stored ClusterSync passwords remain redacted.

### Starter templates and environment profiles

The **Templates** menu section includes four editable starting
points. Choosing one is optional; configure the environment directly in the other
sections to start without a template or profile.

- **Three-node replica set**: three data-bearing nodes, no arbiters.
- **Two-shard sandbox**: two shards with three data nodes each, three config
  servers, two routers, no arbiters.
- **Benchmark lab**: a three-node replica set and a dedicated plgm load generator,
  with Spot disabled. Review hardware sizing before benchmarking.
- **Migration lab**: two three-node replica sets and a dedicated ClusterSync
  service. Starting replication is a separate action; it can replace target data.

Check **Save this configuration as a reusable profile** to reveal the profile name
and **Save profile** button, then save the validated configuration under a new name.
Profiles are platform-specific, shared by this UI instance, and stored in
`UI_DATA_DIR/environment-profiles.json` with private file permissions and atomic
writes. Duplicate names are rejected rather than silently overwritten. To delete a
profile, open **Settings → Profiles** on the home page, select the profile, click
**Delete profile**, and confirm. Profiles from all platforms are listed with their
platform names, including disabled platforms. Deletion takes effect immediately;
the Settings **Save** button is not required and **Cancel** does not undo it.
Existing environments are not modified. Starter templates cannot be deleted.

Profiles retain topology, versions, hardware, and service choices. A server-side
allowlist excludes credentials, SSH keys and paths, cloud account/project
identities, arbitrary Ansible overrides, existing storage endpoints and details,
custom audit filters, labels, firewall rules, environment prefix, and host ports.
Re-enter those environment-specific settings when using a profile. Existing
backup storage must be selected/configured again if the profile used it.

Selecting a template or saved profile immediately opens a fresh configuration
with a blank environment name, discarding unsaved form changes. Applying a template/profile never
saves, deploys, or modifies an existing environment. Changing the resulting form
does not update the original profile.
The info tooltip beside **Templates** summarizes profile
scope and exclusions; it is available on hover and keyboard focus.

### Configuration editor tests

Run `go test ./...` for the Go suite, rendered JavaScript syntax checks, and
Node-based topology summary and topology diagram tests (Node checks are skipped
if Node.js is absent).
For optional Chromium browser coverage, install Playwright outside the repository:

```bash
# Run from ui-go/. Use a temporary directory; no Node dependency is added to the app.
browser_tools=$(mktemp -d)
npm install --prefix "$browser_tools" playwright
"$browser_tools/node_modules/.bin/playwright" install chromium
UI_BROWSER_TESTS=1 NODE_PATH="$browser_tools/node_modules" go test -run '^TestConfigureEditor' -v
```

The browser tests render synthetic fixtures for every platform and intercept all
requests. They check navigation, save-payload parity with the unenhanced form,
dynamic topology cards, the live topology diagram, explicit version selection, reusable-profile actions
(including deletion in home page Settings),
starter-template navigation, service dependencies, hidden-field validation, and mobile
layout. They do not read, save, or deploy real environments.

To explore the running GCP replica-set template with real, read-only API responses:

```bash
UI_LIVE_SOURCE=1 UI_LIVE_ASSERT=1 NODE_PATH="$browser_tools/node_modules" node tests/configure-editor.live.cjs
```

This targets `http://127.0.0.1:5001/configure/gcp?template=replica-set`. It blocks
all write requests except advisory hardware validation. `UI_LIVE_SOURCE=1`
overlays the current local browser helpers, profile tooltip, and static assets
without restarting the running UI; the rendered defaults and API responses still
come from that server. Backend changes require rebuilding/restarting the UI to
take effect. The test exercises distributions, agent versions and channels,
audit/PBM compatibility, presets, Spot warnings, tooltip focus, and mobile layout.

### Docker host port conflicts

Docker environments publish fixed host ports (replica set members and arbiters,
PMM, SeaweedFS API/admin/filer UI, the phpLDAPadmin UI and the plgm Web UI).
Before saving or deploying, the UI looks at the containers currently publishing
host ports (`docker ps`) and tries to bind every port the environment needs, so
unrelated containers and local processes are detected as well as other sandbox
environments. Containers labelled `psmdb-sandbox.environment=<env>` belong to
that environment and never count as conflicts for it.

- Until an environment has been deployed successfully, a busy port is moved
  automatically to the next free one, on **Save & Configure** and again at
  **Deploy**, because a port that was free when the environment was saved may be
  taken by deploy time. Moves are logged and returned as `notices` by the save
  API; the new ports appear in the saved configuration.
- After the first successful deploy ports no longer move, since data and clients
  depend on them. A conflict is reported with the holder, for example
  `port 27017 (replica set) is in use by container other-rs01-0`.
- If the Docker CLI cannot be queried, only the bind check is used.

### State and operation safety

- On SIGINT/SIGTERM, the UI stops admitting jobs, terminates running job process
  groups, and waits up to 15 seconds for job status and environment history to be
  saved. Jobs stopped during shutdown are recorded as `interrupted` in history;
  their environment action is marked failed.
- On startup, abandoned jobs and unfinished environment actions are marked
  interrupted/failed. Recovery never assumes an apply or destroy succeeded,
  deletes infrastructure state, or retries an operation automatically. Inspect
  the logs and infrastructure before retrying. After a hard crash, external
  processes may still be running; ensure they have stopped first. Run only one
  UI instance per data directory.

- Every environment uses its own Terraform backend metadata directory at
  `UI_DATA_DIR/terraform/<platform>/<env_id>/` (`TF_DATA_DIR`). The existing state
  paths, `terraform/<platform>/<env_id>.tfstate`, are unchanged and passed to
  Terraform as absolute paths. UI jobs always use the default Terraform workspace.
- Registry updates are serialized read–modify–write transactions. Registry,
  settings, and generated tfvars files use synced temporary files and atomic
  replacement, with owner-only permissions.
- Only one modifying operation can run per environment, including configuration
  edits, lifecycle jobs, and ClusterSync actions. Conflicting requests return
  HTTP 409. Jobs use an independent configuration snapshot; changing an existing
  environment's platform is not supported. Different environments may run in parallel.
- Losing the browser's log stream does not unlock lifecycle actions. The page
  continues polling the server for completion.
- Removing a definition is allowed only before deployment or after successful
  destruction. If a state file or backup still contains managed resources, or
  cannot be verified, removal is refused. Destroy failed or partially deployed
  environments with **Destroy** before removing them; do not delete their state files.
- Permanently removing a definition also deletes its per-environment Terraform
  provider/module cache. Destroyed definitions kept for redeployment retain it.

Run only one UI process against a given repository/data directory. The registry
transactions and operation locks coordinate requests within that process, not
separate UI processes or manual Terraform/Ansible commands.

**Docker upgrade note:** all managed containers now receive the environment label.
The next **Deploy** of an existing Docker environment may replace containers to add
it, causing downtime. Data volumes remain separate, but back up valuable data and
inspect the Terraform plan before redeploying. Stop, Restart, and Hosts & Connections
continue working with unlabeled containers before that deployment.

## Cloud Provider Credentials

SSH-key uploads (including the platform upload API) are limited to a **1 MiB
multipart request** and validated with `ssh-keygen`. Public uploads must contain
one OpenSSH public key. Private uploads accept OpenSSH keys (including encrypted
OpenSSH keys) and unencrypted PEM keys supported by `ssh-keygen`; passphrase-based
SSH access still requires an appropriately configured SSH agent. Every upload
gets a unique, mode-0600 file under `UI_DATA_DIR/secrets/ssh/`; the original
filename is only a display label. The APIs return an absolute managed path and
never write uploads into Terraform source directories or overwrite earlier keys.

Unencrypted private-key payloads are decoded before acceptance. Encrypted OpenSSH
uploads have their container and public section checked; validating the encrypted
private payload requires the passphrase and is deferred to SSH/your agent.
Ansible readiness probes use the deployment's `ansible/ansible.cfg` and validate
the collection versions resolved by Ansible, including search-path precedence.

Open **Settings** from the environments page and configure credentials for the cloud provider you want to use:

- AWS: access key ID, secret access key, profile, and default region. The UI writes isolated AWS config files under `UI_DATA_DIR/secrets/cloud/aws/` and runs Terraform with `AWS_SHARED_CREDENTIALS_FILE`, `AWS_CONFIG_FILE`, and `AWS_PROFILE`.
- GCP: service account JSON file and project ID. The UI stores the uploaded key under `UI_DATA_DIR/secrets/cloud/gcp/`, uses an isolated `CLOUDSDK_CONFIG`, and runs Terraform with `GOOGLE_APPLICATION_CREDENTIALS`.
- Azure: service principal tenant ID, subscription ID, client ID, and client secret. The UI uses an isolated `AZURE_CONFIG_DIR` and runs Terraform with the matching `ARM_*` environment variables.

Use the provider-specific **Configure** button after entering credentials, then **Test** to validate them. Deploy, Provision, and Destroy validate provider credentials before Terraform runs.

## Compute & Storage (AWS, GCP, Azure)

Machine types, disk sizes and disk types are set once per environment in the
**Compute & Storage** section and apply to every cluster and replica set.

On AWS and GCP the section also offers benchmark tunables: provisioned disk
IOPS and throughput, a separate config server disk type, boot disk type and size,
compact placement, and extra labels/tags. GCP adds the minimum CPU platform,
gVNIC/Tier_1 networking and zone placement. The plgm client machine type is set
in the **Load Generator** section.

A **Hardware Preset** fills these fields with a production-like profile (Atlas-like
M30–M80, IO-heavy, and a latest-generation profile); every field stays editable.
The rules for machine-series and disk compatibility, value ranges and placement
live in `hardware.go`. The form checks them as you type (`POST /api/hardware/validate`)
and the server checks them again on save. Presets are also available from
`GET /api/hardware/presets?platform=aws|gcp`.

## Topology Expansion

The UI supports additive topology changes for deployed environments:

- Increase `shard_count` to add shards to an existing sharded cluster.
- Increase `data_nodes_per_replset` to add data-bearing members to an existing standalone replica set.
- Add a new sharded cluster or standalone replica set to an existing environment.

For cloud platforms, Deploy runs `terraform apply` first, then runs the matching Ansible scale-out playbook:

- `ansible/add_shard.yml` for each newly added shard.
- `ansible/add_replset_member.yml` for each expanded standalone replica set.
- `ansible/main.yml` for entirely new clusters or replica sets.

For Docker, Deploy runs Terraform only; the Docker Terraform modules run the supported MongoDB topology changes through their `null_resource` provisioners.

The UI refuses unsupported changes before Terraform runs:

- Reducing `shard_count` or `data_nodes_per_replset`.
- Changing `configsvr_count` after deployment.
- Changing `shardsvr_replicas` on existing shards.
- Changing `arbiters_per_replset` on existing sharded clusters or standalone replica sets.

Use **Deploy** for topology expansion. **Provision** is intentionally refused for topology expansion because it would only create infrastructure and would not run the required MongoDB reconfiguration playbook.

## Security note

This tool is intended for **local use only** (it binds to `127.0.0.1:5001` by default).
Anyone who can use the UI can deploy, destroy, and run commands with the UI user's cloud
credentials and SSH keys.

On a loopback address the UI needs no authentication. When `UI_HOST` is anything else,
such as `0.0.0.0`, the UI refuses to start unless `UI_AUTH_TOKEN` is set. You can also
set `UI_AUTH_TOKEN` on a loopback bind to require it there. With a token set, every
request, including pages and static files, needs it:

```bash
UI_HOST=0.0.0.0 UI_AUTH_TOKEN="$(openssl rand -hex 32)" ./psmdb-sandbox
```

- In a browser, open `http://<host>:5001/?token=<UI_AUTH_TOKEN>` once. The UI stores the
  token in an `HttpOnly`, `SameSite=Strict` cookie and redirects to the page without it.
- Scripts send `Authorization: Bearer <UI_AUTH_TOKEN>`.

The token travels in clear text over plain HTTP, so put a TLS reverse proxy in front of
the UI on untrusted networks. The cookie is marked `Secure` when the proxy sends
`X-Forwarded-Proto: https`.

To stop other websites from driving the UI through your browser, the server rejects
`POST`, `PUT`, `PATCH`, and `DELETE` requests when:

- `Sec-Fetch-Site` is present and is not `same-origin` or `none`.
- `Origin` is present and its host differs from the request `Host`.
- The request has a body whose `Content-Type` is not `application/json` or `multipart/form-data`.

Scripts that call the API without browser headers keep working. A reverse proxy in
front of the UI must preserve the original `Host` header.

To block DNS rebinding, every request (including `GET`) must use `localhost`, an IP
address, or the `UI_HOST` value in its `Host` header. Requests for any other host name
get `421 Misdirected Request`. If you reach the UI by a host name, such as through a
reverse proxy or a DNS alias, list it in `UI_ALLOWED_HOSTS`:

```bash
UI_ALLOWED_HOSTS=sandbox.example.com,sandbox ./psmdb-sandbox
```

File names built from cluster and replica set names are also checked before the UI reads
or deletes them, so a name that contains a path separator or glob character is ignored
even if it is already in `environments.json`.

Cluster and replica set names must match `^[a-z0-9][a-z0-9-]{0,30}$` (lowercase
letters, digits, and hyphens, up to 31 characters) and be unique across both kinds.
The names are used in file names, shell commands, and host names, so the server
rejects anything else when an environment or profile is saved.

Ansible variable names in an environment must be letters, digits, and underscores, not
starting with a digit (up to 64 characters). MongoDB, PBM, and PMM user names and
passwords (`mongo_admin_user`, `mongo_admin_password`, `pbmpwd`, `mongodb_pmm_user_pwd`,
`pmm_server_pwd`, and similar) must match `^[A-Za-z0-9_.~-]{1,64}$`, because they are
used in shell commands and connection URIs. Ansible variable values from the UI are
passed to Ansible as unsafe, so Ansible uses them literally and never renders `{{ }}`
in them as a template.
