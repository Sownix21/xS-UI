# xS-Pay

Open **Settings → xS-Pay**. Methods start disabled. Add a priced offer, configure the methods you accept and select **Save payments**. Test each method with your merchant account before offering it to subscribers.

- Set prices in toman. For gateways and new subscriptions, enter the public HTTPS subscription base including its path, such as `https://example.org/sub/`. Forward requests under that path to the subscription listener.
- Enable card transfers to accept receipts. Check the actual deposit and its unique bank reference before approving. The bot alerts the admin and the panel shows the receipt.
- Optional SMS matching accepts a JSON body such as `{"text":"…"}` at `POST /sub/pay/deposit` with `Authorization: Bearer <token>`. Substitute your subscription path. SMS matches and optional receipt analysis are hints only. Receipt analysis sends the image to OpenAI with subscriber consent.
- Configure merchant credentials for each enabled gateway. Maintain the quoted toman rates for USD, TRX, TON and Stars. Test return URLs, duplicate notifications and fulfillment.
- Enable Stars for linked Telegram accounts and use `/pay` in the bot. Web checkout shows the enabled web methods.
- Anyone with the subscriber dashboard link can spend that subscription’s wallet balance. Keep links private and rotate exposed tokens. Protect backups containing payment details and provider keys.
