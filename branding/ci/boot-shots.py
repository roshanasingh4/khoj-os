#!/usr/bin/env python3
"""CI only (branding.yml): boots the test kernel and initramfs from make-test-boot.sh in QEMU at each screen size and
theme, and takes a screenshot (QMP screendump) whenever the guest's test driver asks for one on the serial port.
Also shows the GRUB menu theme from grub.iso. Usage: boot-shots.py <dir from make-test-boot.sh> <screenshot dir>
"""
import json
import os
import socket
import subprocess
import sys
import time

SRC, SHOTS = sys.argv[1], sys.argv[2]
os.makedirs(SHOTS, exist_ok=True)
SIZES = [(1024, 600), (1366, 768), (1920, 1080)]
CMDLINE = open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'boot', 'cmdline.txt')).read().strip()
KVM = os.access('/dev/kvm', os.R_OK | os.W_OK)


class QMP:
    def __init__(self, path):
        self.s = connect(path)
        self.f = self.s.makefile('rw')
        self.f.readline()
        self.cmd('qmp_capabilities')

    def cmd(self, name, **args):
        self.f.write(json.dumps({'execute': name, 'arguments': args}) + '\n')
        self.f.flush()
        while True:
            r = json.loads(self.f.readline())
            if 'return' in r or 'error' in r:
                if 'error' in r:
                    print('QMP error:', r['error'])
                return r


def connect(path, tries=100):
    for _ in range(tries):
        try:
            s = socket.socket(socket.AF_UNIX)
            s.connect(path)
            return s
        except OSError:
            time.sleep(0.1)
    raise RuntimeError(f'cannot connect to {path}')


def qemu(tag, extra, w, h):
    run = os.path.join(SHOTS, '.run')
    os.makedirs(run, exist_ok=True)
    qs, ss = os.path.join(run, f'{tag}.qmp'), os.path.join(run, f'{tag}.serial')
    for p in (qs, ss):
        if os.path.exists(p):
            os.remove(p)
    cmd = ['qemu-system-x86_64', '-machine', 'q35,accel=' + ('kvm' if KVM else 'tcg'), '-m', '1024', '-smp', '2',
           '-display', 'none', '-vga', 'none', '-device', f'virtio-vga,xres={w},yres={h}',
           '-qmp', f'unix:{qs},server=on,wait=off', '-chardev', f'socket,id=ser,path={ss},server=on,wait=off',
           '-serial', 'chardev:ser', '-no-reboot'] + extra
    print(' '.join(cmd), flush=True)
    p = subprocess.Popen(cmd)
    return p, QMP(qs), connect(ss)


def shot(qmp, name):
    out = os.path.abspath(os.path.join(SHOTS, name + '.png'))
    qmp.cmd('screendump', filename=out, format='png')
    print('  shot', name, flush=True)


def keys(qmp, names):
    for k in names:
        qmp.cmd('send-key', keys=[{'type': 'qcode', 'data': k}])
        time.sleep(0.12)


# Centre-top background of each theme (khoj: #111D42 to #080D22, khoj-light: #F3F6FB to #E4EAF4). Plymouth's own
# text fallback is a grey near #2E3436, so a boot that fell back fails the job instead of slipping past review.
BG = {'dark': (17, 29, 66), 'light': (243, 246, 251)}


def themed(qmp, theme, tag):
    out = os.path.abspath(os.path.join(SHOTS, '.run', tag + '.ppm'))
    qmp.cmd('screendump', filename=out)
    data = open(out, 'rb').read()
    _, size, _, px = data.split(b'\n', 3)  # QEMU writes "P6\n<w> <h>\n255\n" then RGB bytes
    w = int(size.split()[0])
    i = (w * 8 + w // 2) * 3
    got = tuple(px[i:i + 3])
    # Compared in any channel order: at some widths the dump's rows do not start on a pixel boundary.
    want = BG[theme]
    ok = any(all(abs(got[(k + j) % 3] - want[j]) <= 24 for j in range(3)) for k in range(3))
    print(f'  {tag}: background {got}, {theme} theme {"shown" if ok else "NOT shown"}', flush=True)
    return ok


def splash(w, h, theme, run=0):
    tag = f'{w}x{h}-{theme}' + (f'-run{run}' if run else '')
    shown = True
    append = f'root=LABEL=khoj-none rd.retry=600 {CMDLINE} plymouth.ignore-serial-consoles ' \
             f'console=ttyS0,115200 console=tty0 video=Virtual-1:{w}x{h} plymouth.debug=stream:/run/plymouth-debug.log'
    if theme == 'light':
        append += ' plymouth.splash=khoj-light'
    p, qmp, ser = qemu(tag, ['-kernel', os.path.join(SRC, 'vmlinuz'), '-initrd', os.path.join(SRC, 'initrd.img'),
                             '-append', append], w, h)
    log = open(os.path.join(SHOTS, f'serial-{tag}.log'), 'w')
    ser.settimeout(1)
    buf, deadline, done = b'', time.time() + 150, False
    while time.time() < deadline and not done and p.poll() is None:
        try:
            data = ser.recv(4096)
        except socket.timeout:
            continue
        if not data:
            break
        log.write(data.decode('utf-8', 'replace'))
        buf += data
        while b'\n' in buf:
            ln, buf = buf.split(b'\n', 1)
            ln = ln.decode('utf-8', 'replace').strip()
            if not ln.startswith('KHOJSHOT '):
                continue
            name = ln.split()[1]
            if name == 'finished':
                done = True
                break
            shot(qmp, f'{tag}-{name}')
            if name in ('boot-late', 'password', 'shutdown'):
                shown = themed(qmp, theme, f'{tag}-{name}') and shown
            if name == 'password':
                keys(qmp, ['k', 'h', 'o', 'j', 'o', 's'])
                time.sleep(0.6)
                shot(qmp, f'{tag}-password-typed')
                keys(qmp, ['ret'])
    log.close()
    text = open(os.path.join(SHOTS, f'serial-{tag}.log'), encoding='utf-8', errors='replace').read()
    if 'KHOJLOG' in text:
        print(f'::group::{tag} evidence\n' + text[text.index('KHOJLOG'):] + '\n::endgroup::', flush=True)
    p.kill()
    p.wait()
    if not done:
        print(f'::error::{tag}: the guest did not finish (see serial-{tag}.log)')
        return False
    if not shown:
        print(f'::error::{tag}: the Khoj OS {theme} splash was not shown (see serial-{tag}.log)')
    return shown


def grub():
    p, qmp, _ = qemu('grub', ['-cdrom', os.path.join(SRC, 'grub.iso')], 1366, 768)
    time.sleep(8)
    shot(qmp, 'grub-menu')
    keys(qmp, ['down'])
    time.sleep(1)
    shot(qmp, 'grub-menu-second')
    p.kill()
    p.wait()


ok = True
for theme in ('dark', 'light'):
    for w, h in SIZES:
        ok = splash(w, h, theme) and ok
# Extra boots, to catch a splash that only sometimes falls back (BOOT_REPEATS, default 4). 1366 x 768, the most
# common low-cost laptop panel, is not a whole number of 8-pixel CVT steps, so it gets every repeat; the others one.
for run in range(1, int(os.environ.get('BOOT_REPEATS', '6')) + 1):
    for theme in ('dark', 'light'):
        for w, h in SIZES:
            if (w, h) == (1366, 768) or run == 1:
                ok = splash(w, h, theme, run) and ok
grub()
sys.exit(0 if ok else 1)
