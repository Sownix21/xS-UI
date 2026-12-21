"""Telegram Stars and payment notifications for the integrated worker."""
import asyncio
import base64
import logging

from telegram import WebAppInfo, InlineKeyboardButton, InlineKeyboardMarkup, LabeledPrice
from telegram.error import BadRequest, Forbidden
from .controls import label
from telegram.ext import (
    ApplicationHandlerStop, CallbackQueryHandler, CommandHandler,
    MessageHandler, PreCheckoutQueryHandler, filters,
)

log = logging.getLogger(__name__)

WEB_METHODS = {
    "manual": "Manual", "kartik": "Kartik", "zarinpal": "Zarinpal", "zibal": "Zibal", "nextpay": "NextPay",
    "aqaye": "Aqaye Pardakht", "vandar": "Vandar", "paystar": "PayStar", "bitpay": "BitPay.ir",
    "nowpayments": "NOWPayments", "plisio": "Plisio", "trx": "TRX", "ton": "TON",
}


def web_renewal(language, client):
    """Describe eligible dashboard methods without creating a Telegram checkout."""
    portal = client.get("portalURL", "")
    methods = [WEB_METHODS[key] for key in client.get("renewalMethods", []) if key in WEB_METHODS]
    if not methods or not portal.startswith("https://"):
        return "", None
    text = label(language, "web_methods") + " · " + ", ".join(methods)
    return text, portal + "#shop"


class Payments:
    def __init__(self, bot):
        self.b = bot
        self.wakeup = asyncio.Event()

    def text(self, uid, key):
        return label(getattr(self.b, "user_language", lambda _: "en")(uid), key)

    async def request(self, action, **data):
        api = self.b.api_client
        await api.ensure_session()
        async with api.session.post(
            api.base_url + "/payments", json={"Action": action, **data}, allow_redirects=False,
        ) as response:
            response.raise_for_status()
            message = await api.decode_json_response(response)
            if not message.get("success"):
                raise ValueError("payment unavailable")
            return message["obj"]

    def install(self, app):
        # Settlement must not get intercepted by a wizard or membership check.
        app.add_handler(PreCheckoutQueryHandler(self.precheckout), group=-3)
        app.add_handler(MessageHandler(filters.SUCCESSFUL_PAYMENT, self.success), group=-3)
        app.add_handler(CommandHandler("devices", self.devices, filters=filters.ChatType.PRIVATE))
        app.add_handler(CommandHandler("pay", self.menu, filters=filters.ChatType.PRIVATE))
        app.add_handler(CommandHandler("paysupport", self.support, filters=filters.ChatType.PRIVATE))
        app.add_handler(CallbackQueryHandler(self.choose, pattern=r"^xsp:"))

    async def devices(self, update, context, cid=0, device=0):
        uid = update.effective_user.id
        if update.effective_chat.type != "private":
            return
        rows = []
        text = "Devices"
        if not cid:
            ids = self.b.telegram_clients.get(uid, [])
            clients = await self.b.get_client_map()
            for item in (ids if isinstance(ids, list) else [ids]):
                if item and self.b.user_has_client_access(uid, int(item)):
                    label = (clients.get(int(item)) or {}).get("name") or str(item)
                    rows.append([InlineKeyboardButton(label, callback_data=f"xsp:devices:{item}:0")])
        elif self.b.user_has_client_access(uid, cid):
            data = await self.request("forget" if device else "devices", ClientID=cid, UID=uid, Device=device)
            text = f"{data['name']} · Devices · {data['limit'] or '∞'}"
            for d in (data.get("devices") or [])[:25]:
                name = (d["Label"] or d["App"] or "Device")[:38]
                text += f"\n{name} · {d['System'][:28]}"
                if data["forget"]:
                    rows.append([InlineKeyboardButton("Forget " + name, callback_data=f"xsp:devices:{cid}:{d['ID']}")])
        else:
            return
        await update.effective_message.reply_text(text, reply_markup=InlineKeyboardMarkup(rows[:60]) if rows else None)

    async def support(self, update, context):
        uid = update.effective_user.id
        if not await self.b.rate_limiter.check_rate_limit(uid):
            return
        await context.bot.send_message(self.b.ADMIN_TELEGRAM_ID, f"xS-Pay · {self.text(self.b.ADMIN_TELEGRAM_ID, 'help')} · {uid}")
        await update.message.reply_text(self.text(uid, "support"))

    async def menu(self, update, context, *, client=None, offset=0):
        uid = update.effective_user.id
        if update.effective_chat.type != "private":
            return
        ids = self.b.telegram_clients.get(uid, [])
        ids = ids if isinstance(ids, list) else [ids]
        ids = list(dict.fromkeys(int(c) for c in ids if c and self.b.user_has_client_access(uid, int(c))))
        if client is not None and client != 0 and client not in ids:
            return await update.effective_message.reply_text(self.b.tr(uid, "no_access"))
        rows = []
        size = 8
        title = "⭐ xS-Pay  ·  Telegram Stars"
        if client is None and not ids:
            client = 0
        try:
            if client is None:
                # One name lookup per page, independent of the number of offers.
                clients = await self.b.get_client_map()
                new = await self.request("menu", UID=uid, ClientID=0)
                if new.get("Offers"):
                    rows.append([InlineKeyboardButton("＋ " + self.text(uid, "new"), callback_data="xsp:client:0")])
                for cid in ids[offset:offset+size]:
                    name = (clients.get(cid) or {}).get("name") or f"#{cid}"
                    rows.append([InlineKeyboardButton(str(name)[:56], callback_data=f"xsp:client:{cid}")])
                count, prefix = len(ids), "xsp:page"
                title += "\n" + self.b.tr(uid, "select_subscription", count=count)
            else:
                menu = await self.request("menu", UID=uid, ClientID=client)
                offers = menu.get("Offers") or []
                if client:
                    title += "\n" + menu["Name"]
                for offer in offers[offset:offset+size]:
                    text = f"{offer['Title'][:44]}  ·  ⭐ {offer['Stars']}"
                    callback = f"xsp:buy:{client}:{offer['Index']}:{menu['Revision']}"
                    rows.append([InlineKeyboardButton(text, callback_data=callback)])
                count, prefix = len(offers), f"xsp:client:{client}"
            store = (new if client is None else menu).get("Store")
            if store:
                rows.append([InlineKeyboardButton("◈ xS-Pay", web_app=WebAppInfo(url=store))])
            if not rows:
                title += "\n" + self.text(uid, "empty")
            nav = []
            if offset:
                nav.append(InlineKeyboardButton("‹", callback_data=f"{prefix}:{max(0,offset-size)}"))
            if offset+size < count:
                nav.append(InlineKeyboardButton("›", callback_data=f"{prefix}:{offset+size}"))
            if nav:
                rows.append(nav)
            if client is not None and ids:
                rows.append([InlineKeyboardButton(self.b.tr(uid, "back_subscriptions"), callback_data="xsp:page:0")])
            rows.append([InlineKeyboardButton(self.b.tr(uid, "main_menu"), callback_data="main_menu")])
            markup = InlineKeyboardMarkup(rows)
            if update.callback_query:
                try:
                    return await update.callback_query.edit_message_text(title, reply_markup=markup)
                except BadRequest as exc:
                    if "message is not modified" in str(exc).lower():
                        return
                    raise
            await update.effective_message.reply_text(title, reply_markup=markup)
        except Exception:
            log.warning("Payment menu unavailable")
            await update.effective_message.reply_text(self.text(uid, "offline"))

    async def choose(self, update, context):
        query = update.callback_query
        await query.answer()
        if update.effective_chat.type != "private":
            return
        uid = update.effective_user.id
        if not await self.b.rate_limiter.check_rate_limit(uid):
            return
        try:
            parts = query.data.split(":")
            if len(parts) == 4 and parts[1] == "devices":
                return await self.devices(update, context, int(parts[2]), int(parts[3]))
            if parts[1] == "page" and len(parts) == 3:
                return await self.menu(update, context, offset=max(0, int(parts[2])))
            if parts[1] == "client" and len(parts) in (3, 4):
                return await self.menu(update, context, client=int(parts[2]),
                                       offset=max(0, int(parts[3])) if len(parts) == 4 else 0)
            if len(parts) != 5 or parts[1] != "buy":
                return
            _, _, cid, idx, rev = parts
            if int(cid) and not self.b.user_has_client_access(uid, int(cid)):
                return
            i = await self.request("invoice", UID=uid, ClientID=int(cid), Index=int(idx), Revision=rev)
            title = i["Title"]
            detail = self.text(uid, "renew" if i["Renew"] else "new" if i["InboundIDs"] else "deposit" if i["TopUp"] else "extra")
            if i["Days"]:
                detail += f" · {i['Days']} {self.text(uid, 'days')}"
            if i["GiB"]:
                detail += f" · {i['GiB']} GiB"
            elif i["Renew"] or i["InboundIDs"]:
                detail += " · ∞ GiB"
            await context.bot.send_invoice(
                chat_id=uid, title=title[:32], description=f"{detail} · {i['Name']}"[:255],
                payload=f"xsp:{cid}:{i['ID']}", provider_token="", currency="XTR",
                prices=[LabeledPrice(title[:32], i["Units"])], start_parameter="xspay",
            )
        except Exception:
            await query.message.reply_text(self.text(uid, "expired"))

    async def precheckout(self, update, context):
        q = update.pre_checkout_query
        ok = False
        try:
            prefix, cid, key = q.invoice_payload.split(":")
            uid = q.from_user.id
            if prefix == "xsp" and (not int(cid) or self.b.user_has_client_access(uid, int(cid))):
                ok = await asyncio.wait_for(self.request(
                    "check", ID=key, UID=uid, ClientID=int(cid), Currency=q.currency, Stars=q.total_amount,
                ), timeout=6)
        except Exception:
            log.warning("xS-Pay checkout unavailable")
        await q.answer(ok=bool(ok), error_message=None if ok else self.text(q.from_user.id, "expired"))
        raise ApplicationHandlerStop

    async def success(self, update, context):
        payment = update.message.successful_payment
        uid = update.effective_user.id
        prefix, _, key = payment.invoice_payload.partition(":")
        if prefix != "xsp":
            return
        key = key.split(":")[-1]
        for pause in (0, 1, 3):
            await asyncio.sleep(pause)
            try:
                await self.request("paid", ID=key, UID=uid, Currency=payment.currency,
                                   Stars=payment.total_amount, Charge=payment.telegram_payment_charge_id)
                break
            except Exception:
                log.warning("xS-Pay settlement needs reconciliation")
        else:
            await context.bot.send_message(self.b.ADMIN_TELEGRAM_ID, f"Check Stars payment · {uid} · {key} · {payment.telegram_payment_charge_id}")
            await update.message.reply_text(self.text(uid, "waiting") + " /paysupport")
        raise ApplicationHandlerStop

    async def reminders(self, app):
        pending = await self.request("reminders")
        if not pending:
            return
        recipients = {}
        for uid, ids in list(self.b.telegram_clients.items()):
            for cid in ids if isinstance(ids, list) else [ids]:
                if cid:
                    recipients.setdefault(int(cid), set()).add(uid)
        for item in pending:
            cid, status = item["ClientID"], item["Status"]
            if status != "Scheduled":
                for uid in recipients.get(cid, ()):
                    if not self.b.user_has_client_access(uid, cid) or (getattr(self.b, "commerce", None) and await self.b.commerce.muted(uid)):
                        continue
                    try:
                        await app.bot.send_message(uid, f"xS-Pay · {item['Name']}\n{status} · /usage")
                    except Forbidden:
                        log.info("Buyer unavailable for renewal reminder")
            await self.request("reminded", ClientID=cid, Born=item["Born"], Revision=status)

    async def notifications(self, app):
        while True:
            try:
                if hasattr(self.b, "sales_ui") and not getattr(self.b, "commerce", None):
                    await self.b.sales_ui.refresh()
                if not getattr(self.b, "commerce", None):
                    self.b.xs_pay_enabled = bool(await self.request("status"))
                for i in await self.request("events") or []:
                    try:
                        uid = i.get("TelegramID")
                        if uid and i["State"] == "delivered" and i["IssuedID"] and not i.get("AssignmentDone"):
                            self.b.add_client_assignment(uid, i["IssuedID"])
                            if "AssignmentDone" in i:
                                await self.request("assigned", ID=i["ID"], Revision=i["State"])
                        def summary(recipient):
                            return (f"xS-Pay  ·  {self.text(recipient, i['State'])}\n"
                                    f"{i['Title']}  ·  {i['Amount']:,} {i.get('Currency') or self.text(recipient, 'toman')}\n"
                                    f"{i['Method']}  ·  #{i['ID'][-8:]}")
                        if uid and not i.get("BuyerDone") and i["State"] in ("delivered","failed","rejected"):
                            try:
                                await app.bot.send_message(uid, summary(uid) + "\n/usage")
                            except Forbidden:
                                # A buyer blocking the bot must not block the admin queue.
                                log.info("Buyer unavailable for payment notification")
                            if "BuyerDone" in i:
                                await self.request("sentBuyer", ID=i["ID"], Revision=i["State"])
                        admin = self.b.ADMIN_TELEGRAM_ID
                        location = self.b.tr(admin, "settings") if hasattr(self.b, "tr") else "Settings"
                        if not i.get("Silent"):
                            message = summary(admin) + f"\n{i['Name']} · {location} → xS-Pay"
                            if i["State"] == "paid" and i.get("HoldDelivery"):
                                key = InlineKeyboardButton(self.b.commerce.text(admin, "release"), callback_data="mp:release:"+i["ID"])
                                await app.bot.send_message(admin, message, reply_markup=InlineKeyboardMarkup([[key]]))
                            elif i["State"] == "review":
                                action = "verify" if i["Method"] == "card" else "accept"
                                keys = InlineKeyboardMarkup([[
                                    InlineKeyboardButton("✓", callback_data="mp:"+action+":"+i["ID"]),
                                    InlineKeyboardButton("✕", callback_data="mp:reject:"+i["ID"]) ]])
                                message += "\n" + self.b.commerce.text(admin, "check") + "\n" + (i.get("Claim") or "")
                                if i.get("Similar"):
                                    message += "\n⚠ " + i["Similar"]
                                if i.get("HasReceipt"):
                                    image = await self.request("receipt", ID=i["ID"], UID=admin)
                                    await app.bot.send_photo(admin, base64.b64decode(image), caption=message[:1024], reply_markup=keys)
                                else:
                                    await app.bot.send_message(admin, message, reply_markup=keys)
                            else:
                                await app.bot.send_message(admin, message)
                            if "BuyerDone" in i:
                                await self.request("sentAdmin", ID=i["ID"], Revision=i["State"])
                        await self.request("ack", ID=i["ID"], Revision=i["State"])
                    except Exception:
                        log.warning("Payment notification pending")
                        await self.request("retry", ID=i["ID"], Revision=i["State"])
            except Exception:
                if not getattr(self.b, "commerce", None):
                    self.b.xs_pay_enabled = False
                log.debug("xS-Pay notification poll unavailable")
            if getattr(self.b, "telegram_clients", None):
                try:
                    await self.reminders(app)
                except Exception:
                    log.warning("Renewal reminder pending")
            if getattr(self.b, "commerce", None):
                try:
                    await asyncio.wait_for(self.wakeup.wait(), 30)
                except asyncio.TimeoutError:
                    pass
                self.wakeup.clear()
            else:
                await asyncio.sleep(30)
