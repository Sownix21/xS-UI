"""Worker-side adapter. The panel owns quotes, receipt images and decisions."""
import asyncio
import base64
import html
import logging
import time
from types import SimpleNamespace
from telegram import InlineKeyboardButton as Button, InlineKeyboardMarkup as Keys, Update
from telegram.ext import ApplicationHandlerStop, CallbackQueryHandler, TypeHandler

from .membership import validate_membership
from .payments import WEB_METHODS
from .outgoing_localization import copyable_ltr_code, preserve_dynamic_text

log = logging.getLogger(__name__)
WORDS = {
    "days": ("📦 Duration: {days} days", "📦 مدت: {days} روز", "📦 Срок: {days} дн.", "📦 时长：{days} 天"),
    "release": ("Deliver", "تحویل", "Выдать", "交付"),
    "quota": ("Quota exhausted", "حجم تمام شده", "Лимит трафика исчерпан", "流量已用完"),
    "expired": ("Subscription expired", "اشتراک منقضی شده", "Подписка истекла", "订阅已到期"),
    "reminder": ("Subscription expires soon", "اشتراک رو به پایان است", "Срок подписки истекает", "订阅即将到期"),
    "pay": ("Pay via", "پرداخت با", "Оплатить через", "支付方式"),
    "offers": ("Payment options", "روش‌های پرداخت", "Способы оплаты", "付款方式"),
    "manual": ("Manual payment", "پرداخت دستی", "Ручной платёж", "人工付款"),
    "history": ("Payment history", "تاریخچه پرداخت", "История платежей", "支付记录"),
    "devices": ("Devices", "دستگاه‌ها", "Устройства", "设备"),
    "wallet": ("Wallet", "کیف پول", "Кошелёк", "钱包"),
    "image": ("Send a receipt photo", "عکس رسید را بفرستید", "Пришлите фото чека", "发送收据照片"),
    "reference": ("Send the transfer reference", "شماره پیگیری را بفرستید", "Пришлите номер перевода", "发送交易编号"),
    "both": ("Send a receipt photo with the reference as caption", "عکس رسید را با کد پیگیری در کپشن بفرستید", "Пришлите фото чека с номером перевода в подписи", "发送收据照片并在说明中填写交易编号"),
    "check": ("Verify the deposit before approval", "واریز را پیش از تأیید بررسی کنید", "Проверьте поступление перед подтверждением", "批准前请核实到账"),
    "mute": ("Reminders", "یادآوری‌ها", "Напоминания", "提醒"),
    "messages": ("Payment alerts", "اعلان پرداخت", "Уведомления об оплате", "付款提醒"),
}


ARCHIVE_WARNING = {
    "en": "Your expired subscription {name} will be removed from active accounts in {days} days unless you renew. An administrator can restore it from the archive.",
    "fa": "اشتراک منقضی‌شدهٔ {name} در صورت تمدید نکردن، تا {days} روز دیگر از فهرست حساب‌های فعال حذف و بایگانی می‌شود. مدیر می‌تواند آن را بازیابی کند.",
    "ru": "Если не продлить подписку {name}, через {days} дн. она будет удалена из списка активных и перенесена в архив. Администратор сможет её восстановить.",
    "vi": "Nếu bạn không gia hạn, gói {name} sẽ được chuyển khỏi danh sách đang hoạt động vào kho lưu trữ sau {days} ngày. Quản trị viên có thể khôi phục gói.",
    "zh": "您的订阅 {name} 已过期。如未续费，将在 {days} 天后从活跃账户中移除并归档。管理员可恢复。",
    "zh-TW": "您的訂閱 {name} 已到期。如未續費，將在 {days} 天後從使用中帳戶移除並封存。管理員可還原。",
}


class Commerce:
    def __init__(self, payments):
        self.pay = payments
        self.b = payments.b
        self.buy = self.active = self.wallet = False
        self.request = payments.request
        self.options = {}
        self.contacts = {}
        self.rev = ""
        self.sync_time = 0
        self.scheduled = -300

    def text(self, uid, key):
        return WORDS[key][{"fa": 1, "ru": 2, "zh": 3}.get(self.b.user_language(uid), 0)]

    def install(self, app):
        app.add_handler(TypeHandler(Update, self.observe), group=-1)
        app.add_handler(CallbackQueryHandler(self.callback, pattern=r"^mp:"))

    async def muted(self, uid):
        if not self.options.get("Reminders", True):
            return True
        return (await self.request("preferences", UID=uid))["MuteReminders"]

    async def refresh(self):
        data = await self.request("options")
        o = data["Options"]
        b = self.b
        if o["Revision"]:
            validate_membership(o["Membership"])
            if o["Membership"] != b.membership_store.data:
                b.membership_store.save(o["Membership"])
                b.membership_ui.attempts.clear()
            if o.get("Guides"):
                try:
                    b.connection_guide_store.import_legacy(o["Guides"])
                except (ValueError, OSError):
                    log.warning("Could not import legacy connection guides")
            b.ADMIN_TIMEZONE = o["Timezone"]
            b.CPU_ALERT_THRESHOLD = o["CPU"]
            b.RAM_ALERT_THRESHOLD = o["RAM"]
            b.BOT_DISPLAY_NAME = o["Name"]
            b.REMINDER_DAYS = o["Days"] if o["Reminders"] else []
            b.REMINDER_COOLDOWN = o["Cooldown"] * 3600
        if getattr(self,"config_revision",None) != data.get("ConfigRevision"):
            b.clients_cache = None
            b.clients_cache_time = 0
            self.config_revision = data.get("ConfigRevision")
        self.options = o
        self.options["Web"] = data["Web"]
        self.buy = data["Buy"]
        self.wallet = data["Wallet"]
        self.manual = data["Manual"]
        self.active = self.manual["Enabled"] and "telegram" in self.manual["Channels"]
        if not await b.sales_ui.refresh():
            raise ValueError("catalogue sync failed")
        b.xs_pay_enabled = bool(await self.request("status"))

    async def listen(self, app):
        while True:
            try:
                revision = await self.request("watch", Revision=self.rev)
                if revision != self.rev or time.monotonic() - self.sync_time >= 30:
                    await self.refresh()
                    self.rev = revision
                    self.sync_time = time.monotonic()
                    self.pay.wakeup.set()
                if time.monotonic() - self.scheduled >= 300:
                    await self.request("schedule")
                    self.scheduled = time.monotonic()
                    await self.b.sales_ui.retry_notifications(app)
                for job in await self.request("synced", Revision=self.rev) or []:
                    try:
                        await self.execute(app, job)
                    except Exception:
                        log.warning("Panel command pending: %s", job["Action"])
                        await self.request("job", ID=job["ID"], Revision=job["Action"])
                    else:
                        await self.request("job", ID=job["ID"], Approve=True)
            except Exception:
                log.warning("Panel sync pending")
                await asyncio.sleep(5)

    async def execute(self, app, job):
        b, action = self.b, job["Action"]
        uid, cid = job["UID"], job["ClientID"]
        if action == "archiveWarning":
            if not b.user_has_client_access(uid, cid):
                raise ValueError("assignment changed")
            language = b.user_language(uid)
            if language in ("zh-Hant", "zhtw"):
                language = "zh-TW"
            template = ARCHIVE_WARNING.get(language, ARCHIVE_WARNING["en"])
            days = f"{job['Hours'] / 24:g}"
            text = template.format(name="\u2068" + job["Target"] + "\u2069", days=days)
            if language == "en" and days == "1":
                text = text.replace("in 1 days", "in 1 day")
            keys = Keys([[Button(b.tr(uid, "renew"), callback_data=f"renew_start_{cid}")]])
            await app.bot.send_message(uid, text, reply_markup=keys)
            return
        if action in ("reminder", "expired", "quota"):
            if not b.user_has_client_access(uid, cid) or (await self.request("preferences", UID=uid))["MuteReminders"]:
                return
            keys = Keys([[Button(b.tr(uid, "renew"), callback_data=f"renew_start_{cid}")]])
            text = self.text(uid, action) + " · " + job["Target"]
            if action == "reminder":
                text += "\n" + b.reminder_remaining_text(b.user_language(uid), int(job["Days"]))
            await app.bot.send_message(uid, text, reply_markup=keys)
            return
        if action in ("link", "unlink"):
            before = list(b.telegram_clients.get(uid, []))
            ids = [i for i in before if i != cid]
            if action == "link":
                ids.append(cid)
            if ids:
                b.telegram_clients[uid] = ids
            else:
                b.telegram_clients.pop(uid, None)
            try:
                b.save_assignments()
            except Exception:
                b.telegram_clients[uid] = before
                raise
            b.clients_cache = None
            return
        if action not in ("approve", "reject", "show"):
            raise ValueError("obsolete command")
        key = job["Target"]
        ui = b.sales_ui
        admin = b.ADMIN_TELEGRAM_ID
        order = ui.store.data["orders"][key]
        if order["status"] == "pending" and action != "show":
            order = ui.store.update_order(key, {"pending"}, status="approved" if action == "approve" else "rejected")
        if action == "reject" and order["status"] == "rejected" and not order.get("notified"):
            await ui.notify(app, key, order, "rejected")
        async def reply(text, **kw):
            return await app.bot.send_message(admin, text, **kw)
        view = SimpleNamespace(effective_user=SimpleNamespace(id=admin), effective_message=SimpleNamespace(reply_text=reply))
        if action == "approve" and order["mode"] == "automatic" and order["status"] in ("approved", "creating"):
            await ui.fulfil(view, app, key)
        if action == "show" and order.get("receipt"):
            media = order["receipt"]
            method = app.bot.send_photo if media["kind"] == "photo" else app.bot.send_document
            await method(admin, media["file_id"])
        await ui.show_order(view, key, ui.store.data["orders"][key])

    def menu(self, uid, rows):
        if not self.options:
            return rows
        b = self.b
        cid = b.telegram_clients.get(uid, [])
        items = {}
        for row in rows:
            key = row[0].callback_data
            items[{"my_usage": "usage", "connection_guides": "guides"}.get(key, "buy")] = row
        if self.buy:
            row = items.setdefault("buy", [])
            row.insert(0 if self.manual["Preferred"] else len(row), Button(self.text(uid, "offers"), callback_data="mp:menu:0"))
        if cid:
            if self.active or b.xs_pay_enabled or self.options.get("Web"):
                items["renew"] = [Button(b.tr(uid, "renew"), callback_data="mp:renew")]
            if self.wallet:
                items["wallet"] = [Button(self.text(uid, "wallet"), callback_data="mp:wallet")]
            items["devices"] = [Button(self.text(uid, "devices"), callback_data="xsp:devices:0:0")]
            items["apps"] = [Button(b.tr(uid, "app_center"), callback_data="mp:apps")]
        items["history"] = [Button(self.text(uid, "history"), callback_data="mp:history")]
        if self.options["Support"]:
            items["support"] = [Button(self.pay.text(uid, "help"), url=self.options["Support"])]
        return [items[k] for k in self.options["Menu"] if k in items]

    async def observe(self, update, context):
        if not update.effective_user or not update.effective_chat or update.effective_chat.type != "private":
            return
        uid = update.effective_user.id
        msg = update.message
        query = update.callback_query
        # Retired renewal callbacks must never fall through to the legacy
        # handler, even when Telegram or the panel cannot respond.
        if query and isinstance(query.data, str):
            locked = ("settings_payments", "settings_price_", "settings_plans", "settings_currency",
                      "settings_set_monthly", "settings_set_card", "renew_choose_", "renew_appr_", "renew_rej_")
            locked += ("membership_admin", "membership_toggle", "membership_add", "membership_remove_",
                       "settings_set_display_name", "tools_alerts", "tools_CPU", "tools_RAM",
                       "settings_timezone", "settings_web_panel")
            if query.data.startswith(locked):
                try:
                    await query.answer("xS-Pay · /usage", show_alert=True)
                except Exception:
                    log.debug("Retired callback already expired")
                raise ApplicationHandlerStop
        try:
            cached = self.contacts.get(uid)
            if cached is None or time.monotonic() - cached[0] >= 60:
                await self.contact(update)
            if msg and msg.text and msg.text in getattr(getattr(self.b, "controls", None), "SHORTCUTS", {}):
                return
            if not msg or not (msg.photo or msg.document or (msg.text and not msg.text.startswith("/"))):
                return
            if uid == self.b.ADMIN_TELEGRAM_ID and (
                "new_connection_guide" in context.user_data or "connection_guide_edit" in context.user_data
            ):
                return
            if uid == self.b.ADMIN_TELEGRAM_ID and context.user_data.get("verify_card") and msg.text:
                key, prompt, deadline = context.user_data["verify_card"]
                if time.monotonic() > deadline or not msg.reply_to_message or msg.reply_to_message.message_id != prompt:
                    return
                context.user_data.pop("verify_card")
                await self.request("review", ID=key, UID=uid, Claim=msg.text.strip(), Approve=True)
                await msg.reply_text("✓ xS-Pay")
                raise ApplicationHandlerStop
            sale = self.b.sales_store.open_order(uid)
            if sale and sale[1]["status"] == "receipt":
                return
            i = (await self.request("manualPending", UID=uid))["Pending"]
            if not i:
                return
            encoded = ""
            if i["Proof"] != "reference":
                if not msg.photo and not msg.document:
                    return
                photo = next((p for p in reversed(msg.photo) if (p.file_size or 0) <= 900000 and p.width*p.height <= 3000000), None)
                media = photo or msg.document
                if not media or (media.file_size or 0) > 900000 or (not photo and media.mime_type not in ("image/jpeg", "image/png")):
                    await msg.reply_text("JPEG / PNG · ≤ 900 KB")
                    raise ApplicationHandlerStop
                file = await media.get_file()
                encoded = base64.b64encode(await file.download_as_bytearray()).decode()
            claim = msg.text if i["Proof"] == "reference" else msg.caption if i["Proof"] == "both" else ""
            if i["Proof"] != "image" and not claim:
                await msg.reply_text(self.text(uid, i["Proof"]))
                raise ApplicationHandlerStop
            await self.request("manualSubmit", UID=uid, ID=i["ID"], Receipt=encoded, Claim=claim or "")
            await msg.reply_text(self.b.tr(uid, "receipt_sent") + " · #" + i["ID"][-8:])
            raise ApplicationHandlerStop
        except ApplicationHandlerStop:
            raise
        except Exception:
            log.warning("Payment or contact update unavailable")
            if msg and (msg.photo or msg.document or locals().get("i") or locals().get("key")):
                await msg.reply_text(self.b.tr(uid, "renew_submit_failed"))
                raise ApplicationHandlerStop

    async def contact(self, update, pref="", mute=False):
        user = update.effective_user
        u = await self.request("contact", UID=user.id, ID=user.username or "", Language=self.b.user_language(user.id),
                               Revision=pref, Approve=mute)
        if len(self.contacts) >= 5000:
            self.contacts.clear()
        self.contacts[user.id] = (time.monotonic(), u)
        return u

    def plan_label(self, uid, offer):
        amount = f"{offer['Amount']:,} {offer.get('Currency') or 'TOMAN'}"
        if offer.get("KeepQuota") and offer["Days"] % 30 == 0:
            return self.b.tr(uid, "renew_plan_button", months=offer["Days"] // 30, amount_text=amount)
        method = offer.get("Method", "manual")
        label = self.text(uid, "manual") if method == "manual" else WEB_METHODS[method]
        return f"{label} · {offer['Title'][:32]} · {amount}"

    def gateway_button(self, uid, invoice):
        method = invoice["Method"]
        url = invoice.get("PaymentURL", "")
        if method == "manual" or not url.startswith("https://"):
            raise ValueError("Invalid gateway checkout")
        return Button(f"{self.text(uid, 'pay')} {WEB_METHODS[method]} ↗", url=url)

    def transfer_message(self, uid, invoice):
        # Keep the original localized renewal layout, using only the quoted payment details.
        def tr(key, **values):
            return self.b.tr(uid, key, **values)

        def literal(value):
            return preserve_dynamic_text(html.escape(value))

        lines = [tr("renew_payment") if invoice["Renew"] else "💳 " + self.text(uid, "manual"), ""]
        if not invoice["KeepQuota"]:
            lines.append(literal(invoice["Title"]))
        if invoice["Days"]:
            days = invoice["Days"]
            lines.append(tr("duration_value", months=days // 30) if days % 30 == 0
                         else self.text(uid, "days").format(days=days))
        lines.append(tr("amount_value", amount_text=f"{invoice['Amount']:,} {html.escape(invoice['Currency'])}"))
        if invoice["Card"]:
            label = tr("card_number_value", card_number="").rstrip()
            lines.append(f"{label} {copyable_ltr_code(invoice['Card'])}")
        if invoice["IBAN"]:
            lines.append("IBAN\n" + copyable_ltr_code(invoice["IBAN"]))
        if invoice["Holder"]:
            lines.append(tr("card_holder_value", holder=literal(invoice["Holder"])))
        if invoice["Instructions"]:
            lines.extend(["", literal(invoice["Instructions"])])
        proof = invoice["Proof"]
        lines.extend(["", tr("payment_instructions") if proof == "image" and invoice["Card"] and not invoice["IBAN"]
                      else self.text(uid, proof)])
        return "\n".join(lines)

    async def plans(self, uid, cid, offset=0):
        data = await self.request("manualMenu", UID=uid, ClientID=cid, Language=self.b.user_language(uid))
        if data.get("Pending"):
            if data["Pending"].get("Method", "manual") != "manual":
                return [[self.gateway_button(uid, data["Pending"])]]
            return [[Button("🧾 " + data["Pending"]["Title"], callback_data="mp:pending")]]
        offers = data.get("Offers") or []
        size = 12
        if not 0 <= offset < len(offers):
            offset = 0
        rows = []
        for idx, offer in enumerate(offers[offset:offset+size], offset):
            method = offer.get("Method", "manual")
            verb = "new" if method == "manual" else "go:" + method
            rows.append([Button(self.plan_label(uid, offer), callback_data=f"mp:{verb}:{cid}:{idx}:{data['Revision']}")])
        pages = [Button(f"{start+1}–{min(start+size, len(offers))}", callback_data=f"mp:menu:{cid}:{start}")
                 for start in (offset-size, offset+size) if 0 <= start < len(offers)]
        if pages:
            rows.append(pages)
        return rows

    async def callback(self, update, context):
        q, uid = update.callback_query, update.effective_user.id
        if update.effective_chat.type != "private":
            return
        await q.answer()
        b = self.b
        _, action, *args = q.data.split(":")
        rows = []
        text = "xS-Pay"
        try:
            if action in ("accept", "reject", "verify", "release"):
                if uid != b.ADMIN_TELEGRAM_ID:
                    return
                if action == "verify":
                    from telegram import ForceReply
                    prompt = await q.message.reply_text(self.text(uid, "reference")+" · #"+args[0][-8:], reply_markup=ForceReply())
                    context.user_data["verify_card"] = (args[0], prompt.message_id, time.monotonic()+300)
                    return
                await self.request("release" if action=="release" else "review", UID=uid, ID=args[0], Approve=action == "accept")
                b.clients_cache = None
                await q.edit_message_reply_markup(reply_markup=None)
                text += " ✓ " + self.pay.text(uid, "delivered" if action=="release" else "paid" if action == "accept" else "rejected")
            elif action in ("cancel", "back"):
                await self.request("manualCancel", UID=uid, ID=args[0])
                if action == "back":
                    return await b.show_renewal(update, int(args[1]))
                if len(args) > 1:
                    return await q.edit_message_text(b.tr(uid, "renew_cancelled"), reply_markup=Keys([
                        [Button(b.tr(uid, "back"), callback_data=f"select_sub_{args[1]}")]]))
                return await q.edit_message_text(text + " · " + b.tr(uid, "cancel"))
            elif action in ("history", "payments", "reminders"):
                u = await self.contact(update, action, args and args[0] == "1" or False)
                for i in await self.request("history", UID=uid) or []:
                    text += f"\n{i['Title']} · {i['Amount']:,} {i['Currency'] or 'TOMAN'} · {i['State']}"
                for key, name, field in (("payments", "messages", "MutePayments"), ("reminders", "mute", "MuteReminders")):
                    rows.append([Button(("○ " if u[field] else "✓ ") + self.text(uid, name), callback_data=f"mp:{key}:{int(not u[field])}")])
            elif action in ("renew", "apps", "wallet"):
                prefix = {"renew": "renew_start_", "apps": "get_sub_links_", "wallet": "my_usage_"}[action]
                for cid in b.telegram_clients.get(uid, []):
                    if b.user_has_client_access(uid, cid):
                        _, c = await b.get_client_usage_record(cid, False, uid)
                        if not c:
                            continue
                        url = c.get("appCenter") if action == "apps" else c.get("portalURL") if action == "wallet" else None
                        rows.append([Button(c["name"], url=url+"#shop" if action=="wallet" else url) if url else Button(c["name"], callback_data=prefix+str(cid))])
            elif action == "menu":
                rows = await self.plans(uid, int(args[0]), int(args[1]) if len(args) > 1 else 0)
            elif action == "go":
                method, cid, idx, revision = args
                data = await self.request("gatewayCreate", Method=method, UID=uid, ClientID=int(cid),
                                          Index=int(idx), Revision=revision, Language=b.user_language(uid))
                inv = data["Pending"]
                if inv["Method"] != method:
                    raise ValueError("Checkout method changed")
                amount = inv["Units"] if method == "kartik" else inv["Amount"]
                text = f"{inv['Title']} · {amount:,} TOMAN"
                back = f"renew_start_{cid}" if int(cid) else "mp:menu:0"
                rows = [[self.gateway_button(uid, inv)], [Button(b.tr(uid, "back"), callback_data=back)]]
                return await q.edit_message_text(text, reply_markup=Keys(rows))
            elif action in ("new", "pending"):
                sale = b.sales_store.open_order(uid)
                if sale and sale[1]["status"] == "receipt":
                    return await q.message.reply_text(b.tr(uid, "renew_submit_failed"))
                data = await self.request("manualCreate", UID=uid, ClientID=int(args[0]), Index=int(args[1]), Revision=args[2], Language=b.user_language(uid)) if action=="new" else await self.request("manualPending", UID=uid)
                i = data["Pending"]
                if i.get("Method", "manual") != "manual":
                    raise ValueError("Expected a manual payment")
                suffix = i["ID"] + (f":{i['ClientID']}" if i["Renew"] else "")
                rows = [[Button(b.tr(uid, "cancel"), callback_data="mp:cancel:" + suffix)]]
                if i["Renew"]:
                    rows.append([Button(b.tr(uid, "back"), callback_data="mp:back:" + suffix)])
                return await q.edit_message_text(self.transfer_message(uid, i), parse_mode="HTML",
                                                 reply_markup=Keys(rows), disable_web_page_preview=True)
        except Exception:
            text = b.tr(uid, "renew_submit_failed")
        await q.message.reply_text(text[:4000], reply_markup=Keys(rows[:95]) if rows else None)
