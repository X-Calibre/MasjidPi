#!/usr/bin/env bash

install_packages() {

    local mode="${1:-release}"

    local -a install_options=()
    if [[ "$mode" == "standalone-update" ]]; then
        # The worker has refreshed indexes and upgraded the OS already.
        # Apply the same conservative policy when satisfying new runtime
        # dependencies, without changing the fresh/manual installer.
        export DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=l UCF_FORCE_CONFFOLD=1
        install_options=(
            -o DPkg::Lock::Timeout=120
            -o APT::Get::AllowUnauthenticated=false
            -o Acquire::AllowInsecureRepositories=false
            -o Acquire::AllowDowngradeToInsecureRepositories=false
            -o Dpkg::Options::=--force-confold
            --no-remove
        )
    else
        info "Updating package lists..."
        apt-get update
    fi

    info "Installing shared runtime dependencies..."

    apt-get "${install_options[@]}" install -y \
        curl \
        jq \
        ca-certificates \
        tar || return 1

    if $INSTALL_LISTEN; then
        info "Installing Listen runtime dependencies..."
        apt-get "${install_options[@]}" install -y \
            mpv \
            ffmpeg \
            minisign \
            alsa-utils || return 1
    fi

    if $INSTALL_BOARD; then
        info "Installing MasjidBoard display dependencies..."
        apt-get "${install_options[@]}" install -y \
            cog \
            libwpewebkit-2.0-1 || return 1

        if is_raspberry_pi_board; then
            info "Installing Raspberry Pi Board splash dependencies..."
            apt-get "${install_options[@]}" install -y \
                plymouth \
                plymouth-themes || return 1
        fi
    fi

    if [[ "$mode" == "source" ]]; then
        info "Installing source-build dependencies..."
        apt-get "${install_options[@]}" install -y \
            git \
            wget \
            build-essential || return 1
    fi

    success "Dependencies installed."
}

# Run only from the independent, approved standalone update worker. Do not
# call during fresh installation or from the A/B appliance update path.
# The worker must retain diagnostics and report a reboot requirement separately.
upgrade_standalone_os() {
    local audit
    local -a apt_options=(
        -o DPkg::Lock::Timeout=120
        -o APT::Get::AllowUnauthenticated=false
        -o Acquire::AllowInsecureRepositories=false
        -o Acquire::AllowDowngradeToInsecureRepositories=false
    )

    info "Checking package database health..."
    if ! audit="$(dpkg --audit)"; then
        error "Unable to check the package database. OS update cancelled."
        return 1
    fi
    if [[ -n "$audit" ]]; then
        error "Package database requires repair before an OS update: $audit"
        return 1
    fi

    info "Refreshing operating-system package lists..."
    if ! apt-get "${apt_options[@]}" -o APT::Update::Error-Mode=any update; then
        error "OS package lists could not be refreshed. Update cancelled."
        return 1
    fi

    # Allow new dependencies (including new kernel packages), but never remove
    # existing packages, change distribution release, or run autoremove.
    # Preserve locally modified conffiles. APT and dpkg may restart services;
    # the independent worker must survive those restarts.
    info "Applying operating-system package updates..."
    if ! DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=l UCF_FORCE_CONFFOLD=1 \
        apt-get "${apt_options[@]}" \
            -o Dpkg::Options::=--force-confold \
            -y --no-remove --with-new-pkgs upgrade; then
        error "OS package update failed. Application upgrade will not start; inspect APT/dpkg logs."
        return 1
    fi

    if ! audit="$(dpkg --audit)" || [[ -n "$audit" ]]; then
        error "OS update left the package database requiring attention: $audit"
        return 1
    fi

    success "Operating-system package updates completed."
}

