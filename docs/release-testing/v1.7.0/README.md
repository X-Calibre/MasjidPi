# Pi 3 release testing for v1.7.0

These files record the prototype tests and build procedures used during RC1 through RC6. The tested RC6 source is commit 8bc38003533ae3cd67facaca8316658ca363e10b.

Use these scripts only on disposable test hardware with recovery media available. Some stop services, replace files, change boot variables or deliberately trigger rollback. Earlier experiments include superseded fixes. The RC2 hostname is an example. Review each script and its prerequisites before use.

Build wrappers expect the original candidate package layout with a matching tagged checkout under `source/` beside the wrapper. Generated archives, binaries, credentials and signing keys are excluded.
