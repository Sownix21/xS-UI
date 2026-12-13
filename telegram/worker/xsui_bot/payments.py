"""Telegram Stars and payment notifications for the integrated worker."""
import asyncio
import logging

from telegram import InlineKeyboardButton, InlineKeyboardMarkup, LabeledPrice
from telegram.error import Forbidden
from telegram.ext import (
    ApplicationHandlerStop, CallbackQueryHandler, CommandHandler,
    MessageHandler, PreCheckoutQueryHandler, filters,
)

log = logging.getLogger(__name__)


class Payments:
    def __init__(self, bot):
        self.b = bot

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
        app.add_handler(PreCheckoutQueryHandler(self.precheckout), group=-2)
        app.add_handler(MessageHandler(filters.SUCCESSFUL_PAYMENT, self.success), group=-2)
        app.add_handler(CommandHandler("pay", self.menu, filters=filters.ChatType.PRIVATE))
        app.add_handler(CommandHandler("paysupport", self.support, filters=filters.ChatType.PRIVATE))
        app.add_handler(CallbackQueryHandler(self.choose, pattern=r"^xsp:"))

    async def support(self, update, context):
        uid = update.effective_user.id
        await context.bot.send_message(self.b.ADMIN_TELEGRAM_ID, f"xS-Pay · payment support requested by {uid}")
        await update.message.reply_text("Payment support requested. Keep your Telegram transaction ID.")

    async def menu(self, update, context):
        uid = update.effective_user.id
        ids = self.b.telegram_clients.get(uid, [])
        ids = ids if isinstance(ids, list) else [ids]
        clients = [0] + [int(c) for c in ids if c and self.b.user_has_client_access(uid, int(c))]
        page = 0
        if update.callback_query:
            page = int(update.callback_query.data.split(":")[-1])
        rows = []
        try:
            for cid in clients[page:page+6]:
                menu = await self.request("menu", UID=uid, ClientID=cid)
                for offer in menu.get("Offers") or []:
                    text = f"{menu['Name']} · " if cid else ""
                    text += f"{offer['Title']} · ⭐ {offer['Stars']}"
                    callback = f"xsp:buy:{cid}:{offer['Index']}:{menu['Revision']}"
                    rows.append([InlineKeyboardButton(text, callback_data=callback)])
        except Exception:
            await update.effective_message.reply_text("Payments are unavailable.")
            return
        if page:
            rows.append([InlineKeyboardButton("‹", callback_data=f"xsp:page:{page-6}")])
        if page+6 < len(clients):
            rows.append([InlineKeyboardButton("›", callback_data=f"xsp:page:{page+6}")])
        await update.effective_message.reply_text(
            "xS-Pay · Telegram Stars" if rows else "No available offers.",
            reply_markup=InlineKeyboardMarkup(rows) if rows else None,
        )

    async def choose(self, update, context):
        query = update.callback_query
        await query.answer()
        if update.effective_chat.type != "private":
            return
        if query.data.startswith("xsp:page:"):
            return await self.menu(update, context)
        uid = update.effective_user.id
        try:
            _, _, cid, idx, rev = query.data.split(":")
            if int(cid) and not self.b.user_has_client_access(uid, int(cid)):
                return
            i = await self.request("invoice", UID=uid, ClientID=int(cid), Index=int(idx), Revision=rev)
            title = i["Title"]
            detail = "Renew and reset quota" if i["Renew"] else "New subscription" if i["InboundIDs"] else "Wallet deposit" if i["TopUp"] else "Add-on"
            if i["Days"]:
                detail += f" · {i['Days']} days"
            if i["GiB"]:
                detail += f" · {i['GiB']} GiB"
            await context.bot.send_invoice(
                chat_id=uid, title=title[:32], description=f"{detail} · {i['Name']}"[:255],
                payload=f"xsp:{cid}:{i['ID']}", provider_token="", currency="XTR",
                prices=[LabeledPrice(title[:32], i["Units"])], start_parameter="xspay",
            )
        except Exception:
            await query.message.reply_text("Offer unavailable. Refresh with /pay.")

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
        await q.answer(ok=bool(ok), error_message=None if ok else "Order expired or unavailable. Use /pay.")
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
            await update.message.reply_text("Payment received. Delivery is under review. /paysupport")
        raise ApplicationHandlerStop

    async def notifications(self, app):
        while True:
            try:
                self.b.xs_pay_enabled = bool(await self.request("status"))
                for i in await self.request("events") or []:
                    try:
                        uid = i.get("TelegramID")
                        if uid and i["State"] == "delivered" and i["IssuedID"]:
                            self.b.add_client_assignment(uid, i["IssuedID"])
                        text = f"xS-Pay · {i['State']} · {i['Title']} · {i['Amount']:,} toman · {i['Method']}"
                        if uid and i["State"] == "delivered":
                            try:
                                await app.bot.send_message(uid, text + "\n/usage")
                            except Forbidden:
                                # A buyer blocking the bot must not block the admin queue.
                                log.info("Buyer unavailable for payment notification")
                        await app.bot.send_message(self.b.ADMIN_TELEGRAM_ID,
                                                   text + f"\n{i['Name']} · Settings → xS-Pay")
                        await self.request("ack", ID=i["ID"], Revision=i["State"])
                    except Exception:
                        log.warning("Payment notification pending")
            except Exception:
                self.b.xs_pay_enabled = False
                log.debug("xS-Pay notification poll unavailable")
            await asyncio.sleep(30)
