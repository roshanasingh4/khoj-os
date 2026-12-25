# Khoj OS (खोज)

**A computer for learning, made for Indian students, families and schools.**

Khoj OS is a free, open-source operating system built on Debian. It starts straight into the [Khoj browser](https://github.com/roshanasingh4/khoj-browser) and works without internet: NCERT books with search, a tutor that runs on the computer itself, offline Wikipedia and coding tools, in English and Hindi. Parents and schools link a computer to their own dashboard and choose when it runs, what it can open and whether new apps can be installed. The system can't be broken by students: it is read-only, updates in one step and rolls back if an update fails.

> **Status: early development.** Nothing to install yet. See [PLAN.md](PLAN.md) for the plan.

## How it is built

Images are built and boot-tested only in GitHub Actions ([build.yml](.github/workflows/build.yml)):

- [debos](https://github.com/go-debos/debos) builds Debian trixie and commits it to OSTree.
- The commit is deployed into a disk image that boots on both UEFI and BIOS PCs.
- QEMU boots the image and checks that the Khoj kiosk session starts.

## License

BSD 3-Clause, the same as the Khoj browser.
