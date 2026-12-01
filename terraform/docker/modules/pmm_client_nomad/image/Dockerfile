# percona/pmm-client plus what PMM Extensions tasks need to run in it: iproute
# for the Nomad client's network fingerprinting, python3 for the task wrappers,
# and mongosh and the OS tools the MongoDB and node diagnostics scripts call.
# The image has an RPM database but no package manager, so the packages are
# installed from a UBI builder and only the files of new or changed packages are
# copied back, keeping the image's user, entrypoint and environment.
ARG PMM_CLIENT_IMAGE=percona/pmm-client:latest
ARG BUILDER_IMAGE=redhat/ubi9:latest

FROM ${PMM_CLIENT_IMAGE} AS pmm-client

FROM ${BUILDER_IMAGE} AS builder
ARG PSMDB_REPO=psmdb-80
# sysstat is not in the UBI repositories; the scripts skip iostat and mpstat without it.
ARG PACKAGES="iproute python3 util-linux procps-ng gzip xz hostname file percona-mongodb-mongosh"
RUN dnf install -y https://repo.percona.com/yum/percona-release-latest.noarch.rpm \
 && percona-release enable-only ${PSMDB_REPO} release
COPY --from=pmm-client / /rootfs
RUN rpm --root /rootfs -qa | sort > /before \
 && dnf install -y --installroot /rootfs --releasever 9 --setopt reposdir=/etc/yum.repos.d \
        --setopt install_weak_deps=false --nodocs ${PACKAGES} \
 && rpm --root /rootfs -qa | sort > /after \
 && mkdir /out \
 && comm -13 /before /after \
    | xargs -r rpm --root /rootfs -ql \
    | grep -v '^(contains no files)$' \
    | while read -r f; do \
        p="$(readlink -f "/rootfs$(dirname "$f")")/$(basename "$f")"; \
        case "$p" in /rootfs/*) [ -e "$p" ] || [ -L "$p" ] && echo ".${p#/rootfs}";; esac; \
      done \
    | sort -u | tar -C /rootfs --no-recursion -cf - -T - | tar -C /out -xf - \
 && mkdir -p /out/var/lib \
 && cp -a /rootfs/var/lib/rpm /out/var/lib/

FROM ${PMM_CLIENT_IMAGE}
COPY --from=builder /out/ /
