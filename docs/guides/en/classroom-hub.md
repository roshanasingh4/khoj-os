---
title: Phones in class: the hub for students' phones
summary: One Khoj OS computer makes its own Wi-Fi, and students' phones open the books, Wikipedia, coding and the tutor. No internet needed.
section: teachers
order: 10
status: early
where: both
---

On the computer, this is called **Phones in class**. The hub works best with a USB Wi-Fi adapter on the teacher's computer. With the computer's own Wi-Fi, keep it to about 10 phones.

> [!note]
> The hub works in development builds. You turn it on and off yourself, with the parent or teacher PIN. A button to open the teacher view from [[Settings]] is still being added; until then, open `localhost:8736` in the browser on the teacher's computer. If the school set Phones in class to be always on, it starts by itself and cannot be turned off here.

> [!warning]
> The teacher view shows the hub's Wi-Fi password to anyone sitting at that computer. Close it when you have shared the password, and do not leave the computer alone with it open.

## Start the hub

1. Open the teacher view, **Phones in class**. It shows **Off: phones can't join**.

   ![The teacher view with the hub off](shot:hub-teacher-off)

2. Choose [[Turn on Phones in class]] and type the PIN in **Parent or teacher PIN**.

   ![Typing the PIN to start the hub](shot:hub-teacher-pin)

3. Wait until it says **On: phones can join**. Under **How students join** it shows the Wi-Fi name (like `Khoj-4821`), the password and a Wi-Fi code. [[Show code on full screen]] makes the code big for the class.

   ![The teacher view with the hub on](shot:hub-teacher-on)

## Students join

1. Students scan the Wi-Fi code with their phone camera, or type the Wi-Fi name and password.

   ![A phone joining the hub's Wi-Fi](shot:phone-join-wifi)

2. The phone opens the Khoj page by itself. If it does not, open the browser and go to `khoj.lan`.

   ![The phone home page](shot:hub-phone-home)

3. Students choose Books, Ask the tutor, Wikipedia or Coding. The teacher view counts the phones that are connected.

   ![Asking the tutor on a phone](shot:hub-phone-ask)

## Stop the hub

1. Choose [[Turn off Phones in class]] and type the PIN. Phones lose the books and the tutor.

   ![Stopping the hub](shot:hub-teacher-stop)

> [!tip]
> Phones on the hub cannot reach the internet or the teacher's settings. Khoj only counts phones. It does not know whose they are and keeps no record of what anyone read or asked.
