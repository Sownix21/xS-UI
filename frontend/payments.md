# xS-Pay

Open **Settings → xS-Pay**. Methods start disabled. Add a priced offer, configure the methods you accept and select **Save payments**. Test each method with your merchant account before offering it to subscribers.

## First card payment

1. Enable **Card transfer** and enter a 16-digit destination card and holder. Keep the 30-minute invoice lifetime for the first test.
2. Select **Add offer**. Enter a name and a price in toman. Choose **Renew** for an existing plan and enter both days and quota, for example 30 days and 50 GiB. For **New** and **Renew**, set quota to **0 GiB** for unlimited traffic during the plan period. Renewal resets usage. **Add-on** preserves usage. Only **New** plans appear in the public web storefront. Add-ons and renewals require an existing subscription. **New** creates separate credentials and requires selected inbounds and an HTTPS subscription base. When an additional web gateway such as Kartik can process a public plan, the bot’s subscription menu and private dashboard show **Storefront**. **Renew** lists eligible web gateways for that subscriber and links to the dashboard’s xS-Pay section. Card-only, wallet-only and Stars-only setups keep their existing menus.
3. Save. In **Clients**, open an enabled test subscriber’s private dashboard. Select the offer and card transfer. Check the exact amount and destination. The subscriber submits a bank reference and can attach a receipt.
4. Open **Invoices** and refresh. Compare the reference, receiving account and amount against your bank records before approving. For optional phone matching, follow the [Android Relay setup guide](../android/relay/README.md).

## Other options

### Kartik

Configure your bank card and the Kartik Android app in [Kartik](https://kartik.club/docs). Enable Kartik in xS-Pay, enter a live website API key and your public HTTPS subscription base, then save. Only offers from 1,000 to 100,000,000 toman qualify. Use a separate card from manual SMS matching to avoid matching the same deposit twice.

Customers open their invoice and choose **Continue to payment**. Transfer exactly the amount displayed by Kartik. It includes a unique adjustment and may include fees. The original offer price determines wallet credit. Kartik sets the payment deadline, normally 48 hours. The callback and periodic checks use server-side verification. Keep the merchant key in place while payments are outstanding. No separate webhook configuration is required.

- Set prices in toman. For gateways and new subscriptions, enter the public HTTPS subscription base including its path, such as `https://example.org/sub/`. Forward requests under that path to the subscription listener.
- Enable card transfers to accept receipts. Check the actual deposit and its unique bank reference before approving. The panel shows the receipt. Enable receipt review under Telegram admin notifications for optional alerts.
- Optional SMS matching accepts a JSON body such as `{"text":"…"}` at `POST /sub/pay/deposit` with `Authorization: Bearer <token>`. Substitute your subscription path. SMS matches and optional receipt analysis are hints only. Receipt analysis sends the image to OpenAI with subscriber consent.
- Configure merchant credentials for each enabled gateway. Maintain the quoted toman rates for USD, TRX, TON and Stars. Test return URLs, duplicate notifications and fulfillment.
- Enable Stars for linked Telegram accounts and use `/pay` in the bot. Web checkout shows the enabled web methods.
- Anyone with the subscriber dashboard link can spend that subscription’s wallet balance. Keep links private and rotate exposed tokens. Protect backups containing payment details and provider keys. The [restricted subscription page](../docs/en/README.md#2-distribute-the-correct-link) provides imports without wallet authority.

## Plans and sales channels

Create a **New** offer for each set of inbounds you want to sell. Expand **Plan limits and activation** to set device, IP, connection and speed limits. Choose either a first-use start or a periodic quota reset. Under **Clients → Add**, apply a saved new-subscription plan to fill in the form. Review the limits before saving. A renewal offer with a policy replaces the previous limits. Each invoice keeps the policy it was sold with.

### Public sales

In **Settings → xS-Pay → Public sales**, turn on new sales, choose the channels and select **Save payments**. Closing sales blocks new subscriptions. It preserves existing orders and renewals. Turning off a payment provider globally can expire its unpaid invoices.

- **Web storefront** uses **New** offers. Accept every enabled web method or select a subset. An empty selection accepts none.
- **Telegram Mini App** has its own switch and uses Stars. Set the Stars rate and connect the bot.
- **Telegram bot** can sell **New** offers through eligible hosted gateways, manual payment, Stars and separate receipt-based plans by card transfer. Choose the existing bot card or an enabled xS-Pay destination card. Changing the sales card leaves the bot’s renewal card alone.

Existing bot plans and custom rates appear automatically. The first save makes xS-Pay the source of these settings. Existing orders retain their terms. The bot refreshes its menu settings every 30 seconds and checks again at checkout.

For bot transfers, add a fixed plan with a price, currency, duration and quota, or enable **Custom package** to replace the fixed menu. Enter a rate and upper limit for each variable quantity. A zero rate fixes that quantity at the configured days or quota. Keep at least one rate positive. Expand **Plan limits and activation** to set client limits. In automatic mode, select active inbounds. The bot creates the account after you verify and approve the receipt. In manual mode, enter the account details after approval.

Open **Telegram orders** to see pending receipts and delivery status. Review the actual receipt, approve or reject it and retry delivery in the bot. Web, Telegram gateway and Stars transactions remain in **Invoices**.

### Offer checkout in Telegram

1. Save a public HTTPS subscription base and enable the provider. For Kartik enter the live website key. Keep it private.
2. On the offer, include **Telegram** in **Sales channels**. Add **Subscriber dashboard** for the same offer on the private page. In **Allowed methods**, choose Kartik and optionally Manual payment, or leave this list empty for all eligible methods. Save. Manual payment must also allow Telegram and the order type.
3. For renewal, open the linked subscription in the bot and choose **Renew**. Select the button with the offer and provider name. A manual monthly renewal without a matching catalog offer remains manual. For new subscriptions, also enable Telegram public sales and assign inbounds.
4. **Pay via Kartik** opens the invoice-specific provider URL. Use the exact amount shown by Kartik. Reopening the menu resumes an outstanding checkout. An unavailable gateway may disappear until it recovers. A gateway failure never asks for a manual receipt. The Mini App uses its separate Stars flow.

### Subscriber history

Expand the order summary on the private dashboard to view invoices. The current payment remains accessible outside the collapsed list. Under **Clients → Edit → Telegram · xS-Pay**, select **Clear dashboard history** and confirm. This hides past invoices for this subscriber only. It preserves the administrative ledger, Telegram history, wallet balance, pending orders and subsequent activity. A later change such as a refund can make an invoice visible again.

### Store links

Set an HTTPS subscription base for web and Mini App sales. For a base of `https://example.org/sub/`, the public shop is at `https://example.org/sub/store/`. It sells new subscriptions. Orders are tied to the same browser with a 30-day secure cookie. Save the private dashboard link after delivery. For the Telegram shop, configure the integrated bot and Stars, then open the shop from `/pay`. The Mini App verifies Telegram launch data and uses Stars. Reopen it if the launch is over ten minutes old. Its URL is the subscription base followed by `store/mini`. Select an account linked to the Telegram user to see usage, expiry, wallet balance (when enabled), and eligible renewals, add-ons or wallet top-ups. Choose a new subscription to see new plans. Checkout in Telegram uses [Telegram Stars](https://core.telegram.org/bots/payments-stars). Use the independent subscriber dashboard for web gateways and eligible wallet purchases.

Enable wallet and automatic renewals to let subscribers opt into a renewal offer on their dashboard. At expiry the panel spends the wallet balance and resets the quota. It checks funds during the final day. Linked bot accounts can receive reminders. An edited offer pauses the old agreement. Subscribers can stop renewal from their dashboard.

## Rates and availability

For automatic rates, set `XS_RATE_URL` on the server and select **Automatic with manual fallback** per method. Supply a JSON object with a current Unix timestamp in seconds and whole toman per unit. For example, replace the sample time and values before use.

```json
{"timestamp":1800000000,"trx":20000,"ton":300000,"stars":1200,"plisio":90000,"nowpayments":90000}
```

Plisio and NOWPayments use toman per USD. Keep manual rates current. A feed value outside half to twice the manual rate is ignored. After 30 minutes the manual rate takes over. A margin reduces the effective feed rate, increasing the units charged. Open invoices keep their quoted amounts. Web gateway probes check reachability without placing an order. Three failures hide a method. After a ten-minute cooldown a successful reachability check permits a trial. A responding server alone does not confirm merchant access. Confirm merchant credentials separately.

## Review and recovery

- Identical receipt uploads are blocked. Similarity flags compare against up to 3,000 recent fingerprinted receipts. Compare images and bank records before deciding. A common receipt layout can produce similar images.
- A single recent matching amount provides a clue. Review unmatched deposits and link them manually when verified. The phone never approves an order.
- Check **Invoices** for payments awaiting delivery or a core sync. Correct the inbound or core problem before retrying. Paid orders keep retrying across restarts with a delay that grows to six hours. Five unsuccessful provisioning attempts pause new sales for an hour on this running instance. Check the buyer, offer, inbound and storage diagnostics. Pending refunds prevent delivery. A provider recheck still needs the gateway's confirmation. PayStar and BitPay need the original redirect data. An amount match or redirect alone cannot mark an invoice paid.
- Refunds require a reason. Wallet credit is internal. Record external payouts only after completing them separately and obtaining a unique reference. Telegram Stars supports full refunds for eligible charges without wallet effects. If Telegram's response is uncertain, verify the charge before reconciling. A refund does not remove previously issued service. Handle that separately in Clients.
