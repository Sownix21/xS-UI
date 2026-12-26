# xS-Pay Relay

An optional Android 8+ companion for owners of an xS-UI panel. The UI follows the phone's language for Persian and otherwise uses English. The app matches a transfer amount to an invoice. **Check the actual bank transaction before approval.** Matching amounts do not prove who paid.

## Pair your phone

1. Open **Settings → xS-Pay** over HTTPS. Turn on card transfers and add the destination card and holder. Enter the public subscription base, for example `https://example.org/sub/`. Include any nonstandard port and the actual subscription path.
2. Enable SMS matching. Generate a token and transfer it privately to your own phone **before** saving. After saving the panel masks it. Generating and saving a new token invalidates the old one.
3. In Relay enter the subscription base or the complete `https://example.org/sub/pay/deposit` endpoint. Check the hostname carefully. Paste the token. Do not enter your panel password or Telegram bot token.
4. For automatic matching, enter the exact bank sender ID as received, including any country prefix. Separate multiple senders with commas. Save in both the panel and Relay. Every phone configuration save switches automatic matching off.
5. Start with **Manual mode**. Paste a deposit notice and tap **Preview amount**. Check the number and destination before sending. This mode needs no SMS permission.
6. Optionally enable **Automatic matching**, read the disclosure and grant permission to receive incoming SMS. If Android or the installer restricts permission, manual mode still works.

## Check the connection

Use a test subscriber and one open card invoice on a test panel. For a 150,000 toman invoice, try either of these sample notices in manual mode.

- `واریز ۱٬۵۰۰٬۰۰۰ ریال`
- `deposit 150,000 IRT`

Both preview as 150,000 toman. Sending marks a matching invoice for review. Avoid synthetic notices on real invoices. Refresh **Settings → xS-Pay → Invoices**. The customer still submits the bank reference. Only approve after independently checking the payment.

If there is no match, check the exact amount after any matching discount, token, valid HTTPS certificate, path and invoice age. The server requires one unambiguous card invoice created within three hours, either unexpired and open or awaiting review. A failed submission is not queued. Retry manually once connectivity returns.

## Privacy and limitations

- Automatic mode receives incoming SMS broadcasts from Android and checks exact sender IDs on the device. It does not read the inbox, access contacts, send SMS or read banking app notifications.
- Relay recognizes a limited set of deposit formats with an explicit currency. It rejects ambiguous amounts and common withdrawal, password and verification-code patterns. Bank formats vary. Unsupported formats may require manual bank review.
- A normalized amount and a random submission identifier such as `{"text":"deposit 150000 IRT","event":"<uuid>"}` are sent over HTTPS with the SMS bearer token. No SMS body, bank sender, account number, balance or transaction reference is included. Redirects are disabled.
- The token is encrypted using Android Keystore. Local settings include the endpoint, sender list and latest attempt time and result. Disconnect to clear them. Revoke SMS permission in Android settings if no longer needed. Rotate the token in xS-Pay if the phone is lost.

## Build locally

Run `./build.ps1` from PowerShell with Android SDK Platform 36, Build Tools 36.0.0 and JDK 21. Override `-Sdk` and `-Jdk` if needed. The script runs parser tests, builds the APK, signs with a local development key and verifies its signature. The output is `build/xS-Pay-Relay.apk`. Keep the local key private and use a dedicated release signing process before distributing to others.

## Working with xS-UI 1.3.6

Open **Settings → xS-Pay** to pair Relay and scroll to **Invoices** to review a deposit. The API endpoint is on the subscription listener. Do not paste a user's tokenized subscription URL, private dashboard URL or Application Center link into Relay. After changing domain or subscription path, update the phone, test manually, then enable automatic matching again if needed.

In **Settings → Bot & Sub Dashboard → Telegram admin notifications**, enable receipt review and payment failure alerts and send a test message. Notifications can be muted independently of reconciliation. Check pending invoices directly when notifications are off. A similar image, matching amount or notification alone is insufficient evidence of a completed deposit.

The linked guides cover the six panel languages. Relay itself uses the phone languages described above.

Relay is for matching bank deposits on the card-transfer workflow. Telegram hosted payments such as Kartik use the provider’s confirmation. They require no SMS relay or manual receipt. See [Telegram checkout](../../frontend/payments.md#offer-checkout-in-telegram).

## xS-UI 1.3.6 guides

[English](../../docs/en/README.md) · [فارسی](../../docs/fa/README.md) · [Русский](../../docs/ru/README.md) · [Tiếng Việt](../../docs/vi/README.md) · [简体中文](../../docs/zh-Hans/README.md) · [繁體中文](../../docs/zh-Hant/README.md)
