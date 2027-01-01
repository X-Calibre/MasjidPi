# Standalone Web UI upgrades (v1.7.3 development)

This is the implementation plan for issue #133. Standalone Web UI upgrades
remain unavailable in production while the release safety gate is in place.
The independent systemd worker, verified bounded extraction, OS/application
stages, attempt-specific persistent progress and controller reconciliation are
implemented for integration testing. Before enabling the production route,
validate interrupted runtime transaction recovery across unexpected power loss
and post-reboot service health on real systems. The durable runtime recovery
and guarded Restart Now flow are implemented for integration testing. Automatic
standalone display detection (issue #134) is implemented for integration testing;
real DRM hotplug and boot/upgrade validation remain necessary.

## Scope

For a supported existing ARM64 or AMD64 standalone installation on an APT-based
Linux distribution, an approved MasjidFrame release update must cover both the
application and operating-system packages. The Pi 3B v1.2 appliance continues
to use its signed A/B image update, without running APT against the active
appliance root partition. A damaged A/B installation is not a standalone
installation.

Operating-system package updates stay within the existing distribution and
configured release repositories. Major distribution upgrades, repository or
release changes, forced removals, and automatic removal of packages are out of
scope. Standalone OS upgrades are part of the approved MasjidFrame release
transaction, not a new independent background OS-update schedule.

## Transaction and safety

1. Select the approved stable release's matching architecture archive and
   checksum manifest. Download over HTTPS, require the GitHub release API
   SHA-256 digests for both files, and verify the unique archive entry in
   the manifest. A replaced asset invalidates the previous verification and
   approval. This is integrity verification against the official GitHub
   release, not the independent minisign trust model used for appliance images.
2. Check the existing component profile, free space, package-manager health,
   and supported installation type. Reverify the archive before extracting
   it into a private, bounded staging workspace. Reject unsafe archive
   paths, links, special files and incompatible or incomplete packages.
3. After the existing approval and playback/schedule/Adhaan policy permits
   execution, launch a uniquely locked, independent systemd worker that is not
   a child of the MasjidFrame service cgroup. Record progress and a durable
   final result, including the target version and attempt identifier. The
   installer and OS package manager may restart the backend or network,
   so the worker cannot depend on the Web UI connection or backend lifetime.
4. Refresh authenticated APT package indexes, requiring all configured
   repositories to refresh successfully. Check dpkg before and after
   upgrading. Run noninteractive upgrades, including new dependencies and
   kernel updates where available, with no package removals and preservation of
   locally modified configuration files. Respect package lock contention;
   never delete a package lock or interrupt an active dpkg transaction.
   On package failure, report the failure and do not activate the application.
5. Install component-specific runtime dependencies and stage the verified
   application, preserving its existing component profile, settings, favourites,
   network configuration and time zone. For Board the local display is managed
   automatically according to DRM connector status; headless systems are valid. Validate the
   running service and enabled components and use the existing application
   durable runtime backup/rollback mechanism if validation fails. The monitor
   unit, local display unit and their enablement are included in the unit snapshot. A boot-time
   recovery service checks for an interrupted activation before starting the
   application or display services, restoring the previous runtime and unit
   snapshot if the activation was not committed.
6. Reconcile the worker result from durable storage on backend restart.
   Distinguish operating-system failure, application failure/rollback,
   completion and a required/recommended reboot. On a successful update,
   identify whether the OS needs a reboot (including kernel changes on
   distributions without a reboot-required marker) and expose that state in
   the UI. Apply the agreed maintenance or explicit user-confirmation policy
   before restarting; never request an unrelated automatic reboot while
   package installation is in progress.

Standalone application rollback restores the application runtime, not the
operating system. APT transactions can change installed packages and package
maintainer scripts can change configuration or restart services; this is not
an atomic root-filesystem update. OS failures must remain visible and offer
actionable diagnostics; never claim that the OS has been rolled back.
The A/B appliance continues to provide whole-image rollback.

## Required validation before enabling standalone Web UI upgrades

- ARM64 and AMD64 upgrade from an existing standalone installation, using
  architecture-specific official archives and configured APT repositories.
- Failed archive verification, incompatible architecture, package manager
  contention, partial repository refresh and a failed/interrupted OS upgrade.
- Application self-test failure and rollback, including durable status
  across backend restart and duplicate install prevention.
- Existing Listen, Board and combined profiles, including headless Board
  deployments (issue #134); preserve local configuration and favourites. Test
  connected/disconnected boot, hotplug, reconnects, headless upgrade and unstable
  renderer rejection. Headless health never requires an active local display.
- OS/kernel update requiring a reboot, safe reboot notification and
  successful post-reboot application health.
- Regression test the existing signed Pi 3B A/B upgrade and ensure the
  standalone package manager is never invoked by that path.
