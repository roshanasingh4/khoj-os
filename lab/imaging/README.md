# Imaging a lab from one teacher computer

Three ways, from simplest. All of them need only one teacher PC running Linux (any distribution, or a Khoj OS PC for
the USB route) and `khoj-lab-imaging` from this folder. Run it as root.

Get the image from the [releases](https://github.com/roshanasingh4/khoj-os/releases) (`khoj-os.img.zst` and `SHA256SUMS`,
in the same folder: the checksum is checked before anything is written).

## 1. USB sticks (blank PCs, or PCs with another OS)

```sh
sudo ./khoj-lab-imaging write khoj-os.img.zst /dev/sdX   # the stick; you type /dev/sdX again to confirm
```

The tool never picks a disk by itself. It refuses partitions (`/dev/sdb1`), the disk the teacher PC runs from and disks
with mounted partitions, and shows the size and model before you confirm. One stick can do the whole lab, one PC after
another; with several sticks, several PCs at once.

On each lab PC:

1. Start it from the stick (the boot menu key is usually F12, F11, F9 or Esc).
2. Hold Shift while it starts, to see the GRUB menu, and choose **Khoj recovery**.
3. Press Ctrl+K then Ctrl+R (a stick that was never set up has no guardian PIN), choose **3**, choose the stick's own
   Khoj OS, type the internal disk's name (shown in the list, for example `sda` or `nvme0n1`) and confirm with YES.
4. When it says done, remove the stick. The PC restarts into Khoj OS with first-time setup.

The copy makes its own machine id and starts with a factory reset, so PCs imaged from the same stick do not share an
identity or files.

## 2. Over the LAN (PCs that already run Khoj OS)

To give every lab PC the version the teacher has (a newer release, or after a bad update), without carrying sticks:

```sh
sudo ./khoj-lab-imaging serve khoj-os.img.zst      # or an OSTree archive repo; needs ostree and python3
```

It prints an address (`http://<teacher-pc>:8737`) and a checksum. On each lab PC: Khoj recovery, guardian PIN, **7**,
type the address and the first 16 characters of the checksum. The PC downloads the OS with `ostree pull` (only what
changed), checks it against the checksum, deploys it next to the current one (files and settings are kept, `/etc` is
merged as in any update) and restarts. If the new version is bad, **Khoj OS: previous version** is still in the menu.
From a root shell the same is `khoj-lab lan-update http://<teacher-pc>:8737 <checksum>`.

The PCs and the teacher PC must be on the same network (a switch is enough; port 8737 must be open on the teacher PC).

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
- Images are checked (GPT header; SHA-256 when `SHA256SUMS` or `<image>.sha256` is next to them) before writing.
