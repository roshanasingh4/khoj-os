# A Debian trixie system with systemd, laid out like the Khoj OS image, for profiles/ci/container-test.sh.
FROM debian:trixie
ENV DEBIAN_FRONTEND=noninteractive container=docker
RUN apt-get update -qq && apt-get install -y -qq --no-install-recommends \
      systemd systemd-sysv dbus libpam-systemd login passwd nftables curl jq ca-certificates python3 procps iproute2 \
    && rm -rf /var/lib/apt/lists/*
# Containers cannot set the audit login uid.
RUN sed -i 's/^session\s\+required\s\+pam_loginuid.so/session optional pam_loginuid.so/' /etc/pam.d/login
# The image's own files (the kiosk unit, the student user), then the components as the image build installs them.
COPY overlay/rootfs/usr/ /usr/
COPY policyd/ /src/policyd/
COPY profiles/ /src/profiles/
COPY web/www/shared/ /usr/share/khoj-os/www/shared/
# The desktop session unit as desktop/install-into-rootfs.sh installs it when the kiosk stays the default (its
# labwc session is a CI stand-in, below).
COPY desktop/session/khoj-desktop.service /usr/lib/systemd/system/khoj-desktop.service
COPY desktop/session/kiosk-manual.conf /usr/lib/systemd/system/khoj-kiosk.service.d/60-khoj-desktop.conf
RUN ROOTDIR=/ sh /src/policyd/install-into-rootfs.sh && ROOTDIR=/ sh /src/profiles/install-into-rootfs.sh
COPY profiles/ci/container/ /
RUN systemctl mask getty@tty1.service console-getty.service systemd-firstboot.service systemd-networkd-wait-online.service \
    && systemctl set-default multi-user.target
STOPSIGNAL SIGRTMIN+3
CMD ["/sbin/init"]
