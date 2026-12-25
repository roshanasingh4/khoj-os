# ADR: WhatsApp (and SMS) notifications for guardians

- **Status:** proposed, not built. Nothing has been signed up for.
- **Date:** 25 Dec 2026
- **Owner:** `dashboard/` (notifications)
- **Related:** `docs/contracts.md` ("Guardian notifications", "Privacy rules"), `compliance/DATA-MAP.md` (C15)

## Context

Guardians get notifications from the dashboard by Web Push (`dashboard/internal/notify`): the dashboard installs as an
app, and the guardian's browser receives encrypted messages such as "time is over" or "more time asked", with
Approve and Say no buttons. Web Push costs nothing, needs no account with anyone, and keeps the "no Khoj cloud" rule:
the dashboard the family, school or NGO runs talks straight to the browser's push service.

Web Push has gaps for our users:

- Many guardians in India use WhatsApp every day but rarely open a web app. Web Push needs the guardian to open the
  dashboard once in the browser and allow notifications.
- On iPhones, Web Push works only after the dashboard is added to the Home Screen (iOS 16.4 and later), and has no
  buttons.
- Budget Android phones with aggressive battery savers can delay or drop push messages to the browser.
- Some guardians have a feature phone and no smartphone at all; only SMS reaches them.

So we looked at WhatsApp, with SMS as the fallback.

## The WhatsApp Business Platform

What sending a notification over WhatsApp takes (as Meta documents it at the time of writing; check the current
terms and rate card before building anything):

**Accounts.** A Meta Business account, business verification, a WhatsApp Business Account (WABA), and a phone number
not used on the WhatsApp app, with a display name Meta approves. Messages go through Meta's Cloud API (hosted by Meta)
or a Business Solution Provider (BSP) such as Gupshup, Twilio or a local reseller, which adds its own fee. The
dashboard would also need a public HTTPS webhook to receive delivery receipts and button taps.

**Templates.** A business may message a user first only with a pre-approved template. Each template has a category
(utility, authentication or marketing), fixed text with numbered variables, an optional header and footer, and up to
a few quick-reply or link buttons. Meta reviews each template (usually minutes to a day) and can re-categorise or
pause one that users block or report. Our notifications would be **utility** templates, one per kind and language,
for example:

> `{{1}}: computer time is over for today.` (variable: the computer's nickname)
> `More time asked on {{1}}: {{2}} minutes.` with quick replies "Give time" and "Say no"

Free-form messages are allowed only inside the 24-hour customer service window after the guardian last wrote to the
business number.

**Opt-in.** WhatsApp's policy requires the user's opt-in before a business messages them: they must agree to get
messages from this business on WhatsApp, with the business named, and must be able to stop. For us that means a
checkbox on the dashboard's Notifications page with the guardian's number, a confirmation message, and "STOP"
handling. Under the DPDP Act 2023 the guardian's phone number is their personal data, collected with their consent,
for this purpose only, and deleted when they turn WhatsApp off.

**Cost in India.** Meta charged per 24-hour conversation until mid-2025 and now charges per delivered template message,
by category and the recipient's country code. At the rates published for India in 2025, a utility template cost
around ₹0.12 to ₹0.15 a message (marketing templates several times more), and utility templates sent inside an open
customer service window were free. A BSP adds a markup or a monthly fee. A family with one computer that gets a
"5 minutes left", a "time is over" and one request a day would send about 90 utility messages a month: roughly ₹10 to
₹15 a month plus the BSP's fee. For an NGO with 500 families that is ₹5,000 to ₹7,500 a month. Prices change; the
operator would see the current rate in their own Meta account.

**Privacy.** WhatsApp's end-to-end encryption covers chats between people. Business messages sent through the Cloud API
are handled by Meta as the business's processor: Meta's servers see the message text, the guardian's phone number,
and when each message was sent and read. Through a BSP, the BSP sees them too. Meta's business terms allow it to use
metadata for its own purposes. Compared with Web Push (an encrypted payload the push service cannot read), this is a
real step down: a third party learns which phone number belongs to a guardian of a child using a Khoj OS computer,
and when that child's time ends. The contract's privacy rule still applies to the text: the computer's nickname and a
fixed sentence, never a site, a title or anything the child typed; the nickname can be left out of the template.

## SMS as the fallback

**India's DLT rules.** Under TRAI's TCCCPR 2018, every business SMS must come from a registered entity, with a
registered 6-character sender ID (header) and a registered template, on a telecom operator's DLT platform. Templates
are "transactional" or "service" (implicit or explicit consent) or "promotional". Variables are limited, and links in
SMS must be whitelisted. Registration takes days, and needs the operator's company or organisation documents, so a
family running its own dashboard can rarely do it.

**Cost.** Service or transactional SMS through an Indian aggregator is around ₹0.15 to ₹0.30 per message, plus a DLT
registration fee per operator portal. SMS has no buttons: a guardian could only reply with a keyword (for example
"YES 30"), which needs a two-way number (more cost) and a public webhook.

**Privacy.** SMS is not encrypted. The aggregator and the telecom operators see every message and number. The text
would be the same fixed sentences as WhatsApp.

## Options

1. **Web Push only (now).** Free, private, works today on Android and desktop, and on iOS from the Home Screen.
2. **WhatsApp through the operator's own account.** The dashboard gets optional settings for the operator's Cloud API
   token, phone number id and template names. Each operator (a school, an NGO) signs up with Meta and pays Meta. Khoj
   runs nothing. Families running their own dashboard on a home server would rarely set it up.
3. **WhatsApp through a Khoj-run relay.** One Khoj WhatsApp number, one sign-up, cheap for families. This breaks the
   rule that there is no Khoj cloud: Khoj would hold every guardian's phone number and see every notification's timing,
   and would become a data processor for every family and school. Rejected.
4. **SMS through the operator's own DLT-registered provider.** Only for guardians without a smartphone, and only for a
   few kinds (time over, safety alert), with no answer buttons.

## Decision

- Build nothing for WhatsApp or SMS now. **Web Push is the channel.** Make it easy to turn on (the Notifications page,
  install prompt, test button) and measure, with schools and NGOs, how many guardians it misses.
- If the gap is real, build **option 2** (the operator's own WhatsApp Business account, opt-in per guardian, utility
  templates only), and **option 4** only for schools or NGOs that already send DLT-registered SMS. Both stay off unless
  the operator configures them.
- Never build option 3.

## If we build it: rules

- Off by default; the operator turns the channel on; each guardian opts in with their own number and can stop at any
  time (Notifications page and "STOP").
- Same kinds, same per-kind settings and quiet hours as Web Push. One channel per kind per guardian (no duplicate
  push and WhatsApp for the same event).
- Utility templates only, in the guardian's language, with the computer's nickname as the only variable (or none),
  and the fixed sentences used for Web Push. Never a site, address, title, app the child used, or anything the child
  typed or saw. No marketing.
- Request buttons (quick replies) answer through requests/ with the same one-time tokens; the reply is checked as
  for the push buttons. SMS has no answer path.
- The phone number is stored on the dashboard only while WhatsApp or SMS is on for that guardian, appears in
  `compliance/DATA-MAP.md` with Meta or the SMS provider as a named processor, and is deleted with the account.
- Keys and tokens (Meta access token, webhook secret, SMS API key) are deploy secrets of the operator, never committed.

## Consequences

- Guardians on iPhones who do not add the dashboard to the Home Screen, and guardians without a smartphone, get no
  notifications for now; they see requests and time on the dashboard, and the child can still ask a grown-up at the
  computer (the PIN).
- No new third party gets guardians' phone numbers.
- Revisit after the first school or NGO pilot reports how many guardians turned Web Push on.
