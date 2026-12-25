# CI only: one image for the teacher and the agents (classroom.yml). Build context: the repo root.
FROM debian:trixie-slim
COPY classroom/bin/ /usr/lib/khoj-classroom/
COPY classroom/www/ /usr/share/khoj-os/classroom/www/
COPY web/www/shared/ /usr/share/khoj-os/www/shared/
COPY classroom/ci/kiosk-stub/ /usr/share/khoj-classroom-dev/
COPY classroom/ci/books/ /usr/share/khoj-os/books/
RUN useradd --system --home /var/lib/khoj-classroom khoj-classroom && install -d -o khoj-classroom /var/lib/khoj-classroom
USER khoj-classroom
