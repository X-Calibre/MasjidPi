# Pi 3 RC3 build and signing

Operator log from masjidframe-dev, ~/rc3-pi3/artifacts, commit df66ca2859df022d3ce4da5e1eb57edbb260b34c. Build v1.7.0-rc.3, runtime v1.7.0-rc.3-image.

Image decompression test passed at 14,235,467,776 bytes. All four artifact checksums passed on the build host. Minisign verified the signature and trusted comment. Appliance payload verification, installation, probation and rollback remain pending.

SHA256 from signing log

```
a2c8e74061cea4b1c2976f539934af1141fc7ea3916c6aa658cdf7981b6075ab  masjidframe-update-v1.7.0-rc.3-pi3.tar.zst
2275360cf1a1f1cab13367338ed13424bda4230767ab4750627c3e07f9229799  masjidframe-update-v1.7.0-rc.3-pi3.tar.zst.minisig
```

## Upgrade preflight

The build host verifier passed the signature, archive contents, manifest, compressed and decompressed root filesystem, kernel, initramfs and device tree checks for df66ca2. Both trial overrides were removed. The Pi reported v1.6.9-image, both services active, running/active/rollback slot A, no pending upgrade and 4.3 GiB available on /persistent. Device-side planning and installation are pending.

The prototype verified the RC3 signature and payloads. Plan passed from v1.6.9 on slot A to slot B (/dev/mmcblk0p3), 4294967296 bytes. Boot space available 137355264 bytes, required 47050834. Installation pending.

The Pi wrote and verified all 4 GiB on SYSTEM_B, preserved device identity and armed the trial. Before reboot, running A, active B, rollback A, upgrade_available=1, bootcount=0, bootlimit=2. Trial boot and probation pending.

## Pi 3B trial and recovery

RC3 failed display acceptance on both slot B boots. On kernel 6.18.65 the DSI panel was connected and lit, but 3fc00000.v3d had no driver link and Cog repeatedly exited with SIGSEGV. Both browser environments failed on the B kernel. The live device tree used brcm,vc4-v3d while the staged B DTB contained brcm,bcm2835-v3d. Both identifiers appeared in both kernel drivers. The cause of the missing binding is unresolved.

The operator manually stopped automatic confirmation on each B trial. Boot counts reached 1 and 2. On the following boot U-Boot automatically restored slot A. Running, active and rollback slots were A, upgrade_available=0, bootcount=0 and bootlimit empty. v1.6.9-image ran from /dev/mmcblk0p2 on 6.18.50, 3fc00000.v3d bound to vc4_v3d, both services were active, no units failed, the display recovered and all settings were retained.

PASS for automatic rollback of an unconfirmed trial. Automatic rejection of a crashing display still needs a test without manual intervention. Do not promote RC3. Compare a fresh RC3 card on the same Pi with the upgraded slot before choosing a boot or kernel fix.

## Fresh RC3 installation on the same Pi 3B

The operator confirmed that the setup wizard rendered and touch worked on the spare card. The upgraded slot B failed on both boots. Fresh-card kernel, live V3D binding, firmware files and post-setup dashboard remain to be checked. The contrast points to the upgrade path but does not isolate the responsible boot component.

## Confirmed kernel and device-tree incompatibility

Fresh slot A reported v1.7.0-rc.3-image, 6.18.65, brcm,bcm2835-v3d and a bound vc4_v3d driver. The favourites API returned taqwabrits once. The original and RC3 images have matching start.elf, fixup.dat, u-boot.bin and vc4-kms-v3d.dtbo SHA256 values. The Pi 3B base DTB differs in the V3D compatible property and GPIO interrupts.

Inspected vc4.ko from both local images. The driver relocation at .data+0x1198 references vc4_v3d_dt_match. Decoding the 200-byte arm64 of_device_id records including the terminator gives:
- 6.18.50 file offset 0xcfd0, 800 bytes: brcm,bcm2835-v3d, brcm,cygnus-v3d, brcm,vc4-v3d, end.
- 6.18.65 file offset 0xd020, 600 bytes: brcm,bcm2835-v3d, brcm,cygnus-v3d, end.

The old string elsewhere in the new binary is outside this match table. The upgraded live tree used only brcm,vc4-v3d. This explains the missing binding. Check future upgrade candidates against both live identifiers and test GPU binding and display stability before automatic confirmation.
