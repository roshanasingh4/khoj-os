#!/bin/bash
# shellcheck disable=SC2154  # moddir, systemdsystemunitdir and initdir come from dracut
# dracut module for CI only (branding/ci/make-test-boot.sh): walks the splash through each of its states and tells
# the host when to take a screenshot. Never in the image.
check() { return 255; }
depends() { echo plymouth; }
install() {
  inst_script "$moddir/khojshot.sh" /usr/bin/khojshot
  inst_simple "$moddir/khojshot.service" "$systemdsystemunitdir/khojshot.service"
  inst_multiple sleep grep dmesg head cut tr cat ls
  systemctl -q --root "$initdir" add-wants sysinit.target khojshot.service
}
