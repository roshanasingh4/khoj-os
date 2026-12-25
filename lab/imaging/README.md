# Imaging a lab from one teacher computer

Three ways, from simplest. All of them need only one teacher PC running Linux (any distribution, or a Khoj OS PC for
the USB route) and `khoj-lab-imaging` from this folder. Run it as root.

Get the image from the [releases](https://github.com/roshanasingh4/khoj-os/releases): `khoj-os.img.zst`, `SHA256SUMS`
and its signature `SHA256SUMS.asc`, in the same folder. Khoj recovery writes only images whose `SHA256SUMS` is signed
with the Khoj OS key (the same key as the updates, `updates/keys/`) and whose checksum matches.

## 1. USB sticks (blank PCs, or PCs with another OS)

```sh
sudo ./khoj-lab-imaging write khoj-os.img.zst /dev/sdX   # the stick; you type /dev/sdX again to confirm
```

The tool never picks a disk by itself. It refuses partitions (`/dev/sdb1`), the disk the teacher PC runs from and disks
with mounted partitions, and shows the size and model before you confirm. After the image it adds a partition
`KHOJ-IMAGE` with the image, `SHA256SUMS` and `SHA256SUMS.asc` (needs `gdisk` and `exfatprogs` or `dosfstools`, and a
stick about twice the image's size). Without room, put those three files on a second stick. One stick can do the
whole lab, one PC after another; with several sticks, several PCs at once.

On each lab PC:

1. Start it from the stick (the boot menu key is usually F12, F11, F9 or Esc).
2. Press Esc as it starts (or hold Shift) to see the start-up menu, and choose **Khoj recovery**.
3. Press Ctrl+K then Ctrl+R (the stick was never set up, so it has no parent or teacher PIN), choose **3**, choose the
   image on `KHOJ-IMAGE`, then choose the disk by number from the list ("1  Inside this computer, 240 GB, has
   Windows"). The next screen says what will be lost; type YES. The signature and the checksum are checked before
   anything is written. Option 3 says "not ready yet" until a stick with a signed image is plugged in.
4. When it says done, remove the stick. The PC restarts into Khoj OS with first-time setup.

The copy makes its own machine id and starts with a factory reset, so PCs imaged from the same stick do not share an
identity or files.

## 2. Over the LAN (PCs that already run Khoj OS)

To give every lab PC a newer version without carrying sticks, serve a signed Khoj OS repo as an update mirror: the
`khoj-os-repo` of an `updates-*` release, unpacked, or a Khoj OS hub's own mirror (`updates/`, `khoj-update-serve`).

```sh
sudo ./khoj-lab-imaging serve khoj-os-repo/      # needs ostree and python3; port 8750
```

It prints an address (`http://<teacher-pc>:8750/khoj-update/repo`). On each lab PC: Khoj recovery, parent or teacher PIN, **7**,
type the address. The address is added to the PC's update mirrors (`/etc/khoj-update/mirrors`) and `khoj-update` takes
the newer version with all its checks (signed with the Khoj OS keys, the right collection and channel, never older,
never a known-bad version), pulls only what changed, deploys it next to the current one (files and settings are
kept) and the PC restarts. If the new version does not start, boot counting goes back to the previous one. From a root
shell the same is `khoj-lab lan-update http://<teacher-pc>:8750/khoj-update/repo`.

The PCs and the teacher PC must be on the same network (a switch is enough; port 8750 must be open on the teacher PC).
This route cannot install an older version or a build that is not signed: for that, re-image (route 1).

## 3. Clonezilla (many blank PCs at once, multicast)

For a lab of 20 to 40 PCs, [Clonezilla](https://clonezilla.org/) Live in **Lite Server** mode copies one disk to many over
the network at the same time (multicast), with the PCs started over the network (PXE) or from Clonezilla sticks:

1. Put Khoj OS on one PC with route 1. Start it, open Khoj recovery, choose **2** (factory reset) and then **2**
   (turn off). Its disk is now ready to copy: every copy makes its own machine id and starts with first-time setup.
2. Start that PC from Clonezilla Live and save its disk as an image (`device-image`, `savedisk`) to a USB disk.
3. Start the teacher PC from Clonezilla Live, choose `Lite Server`, the saved image and `restoredisk`, multicast, and
   the number of clients. Start the lab PCs over the network (PXE) or from Clonezilla sticks as clients.

Do not start the master PC from its disk between step 1 and step 2, or it makes a machine id that every copy would share.

## Safety

- Nothing in `lab/` writes to a disk it chose by itself: the device is always typed (or given) by name and confirmed.
- Recovery never overwrites the disk the PC is running from, a USB or removable disk, or the source.
- Khoj recovery writes only signed images (`SHA256SUMS.asc` checked with the Khoj OS key, then the SHA-256, then the
  GPT header, and the SHA-256 again on the bytes written). `khoj-lab-imaging write` checks the SHA-256 when
  `SHA256SUMS` or `<image>.sha256` is next to the image.
