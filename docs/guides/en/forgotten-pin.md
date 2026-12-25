---
title: Forgotten parent or teacher PIN
summary: What the parent or teacher PIN is for, what to do after wrong tries, and how to set a new one.
section: parents
order: 80
status: ready
where: both
---

The parent or teacher PIN is set during setup. It opens [[Settings]] on the computer, adds 30 minutes when time is over, and starts the classroom hub.

## Too many wrong tries

1. After a few wrong PINs the computer asks you to wait. The screen shows how long.

   ![The wait message after wrong PINs](shot:os-guardian-wait)

2. Wait until it says **You can try again now**, then type the PIN slowly.

   ![Typing the PIN again](shot:os-guardian-locked)

## If you cannot remember it

1. If the computer is linked, you do not need the PIN to change its rules. Change them on the dashboard.

   ![The rules on the dashboard](shot:dash-rules-hours)

2. To set a new PIN, ask the person who installed Khoj OS. They can set one from an administrator terminal on the computer, with this command:

   ```sh
   sudo khoj-policyd ctl POST /v1/pin '{"new_pin":"<new PIN>"}'
   ```

   ![An administrator terminal](shot:os-admin-terminal)

> [!warning]
> Choose a PIN that is hard to guess. Khoj OS refuses PINs like `1111`, `1234` or a year like `2015`. Keep it secret from children.
