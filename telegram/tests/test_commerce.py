from types import SimpleNamespace
from unittest.mock import AsyncMock

import pytest
from telegram.ext import ApplicationHandlerStop

from xsui_bot.commerce import Commerce
from xsui_bot.localization import translate
from xsui_bot.outgoing_localization import localize_outgoing_text
from xsui_bot.payments import Payments


def worker():
    b = SimpleNamespace(ADMIN_TELEGRAM_ID=123, telegram_clients={7: [9]},
                        sales_store=SimpleNamespace(open_order=lambda _: None),
                        tr=lambda _, key: key, user_language=lambda _: "en",
                        user_has_client_access=lambda uid, cid: uid == 7 and cid == 9,
                        xs_pay_enabled=False)
    p = Payments(b)
    p.request = AsyncMock()
    return Commerce(p)


@pytest.mark.parametrize("uptime", [5, 3600])
async def test_pending_manual_review_survives_context_loss(monkeypatch, uptime):
    # A fresh runner can be younger than the contact cache TTL.
    monkeypatch.setattr("xsui_bot.commerce.time", SimpleNamespace(monotonic=lambda: uptime))
    c = worker()
    message = SimpleNamespace(text="AB123", photo=None, document=None, reply_text=AsyncMock())
    u = SimpleNamespace(effective_user=SimpleNamespace(id=7, username="buyer"),
                        effective_chat=SimpleNamespace(type="private"), message=message, callback_query=None)
    c.request.side_effect = [{}, {"Pending": {"Proof": "reference", "ID": "abc"}}, {}]
    with pytest.raises(ApplicationHandlerStop):
        await c.observe(u, SimpleNamespace(user_data={}))
    c.request.assert_awaited_with("manualSubmit", UID=7, ID="abc", Receipt="", Claim="AB123")


async def test_approval_is_admin_only():
    c = worker()
    q = SimpleNamespace(data="mp:accept:key", answer=AsyncMock(), edit_message_reply_markup=AsyncMock(),
                        message=SimpleNamespace(reply_text=AsyncMock()))
    u = SimpleNamespace(effective_user=SimpleNamespace(id=7),
                        effective_chat=SimpleNamespace(type="private"), callback_query=q)
    await c.callback(u, None)
    c.request.assert_not_awaited()
    u.effective_user.id = 123
    await c.callback(u, None)
    c.request.assert_awaited_once_with("review", UID=123, ID="key", Approve=True)


async def test_reminders_check_link_and_preference():
    c = worker()
    app = SimpleNamespace(bot=SimpleNamespace(send_message=AsyncMock()))
    job = dict(UID=7, ClientID=13, Action="expired", Target="abc")
    await c.execute(app, job)
    job["ClientID"] = 9
    c.request.return_value = {"MuteReminders": True}
    await c.execute(app, job)
    app.bot.send_message.assert_not_awaited()
    c.request.return_value = {"MuteReminders": False}
    await c.execute(app, job)
    app.bot.send_message.assert_awaited_once()


def test_customer_menu_respects_order():
    c = worker()
    c.options = {"Menu": ["support", "history", "devices"], "Support": "https://t.me/support"}
    c.buy = c.active = c.wallet = False
    rows = c.menu(7, [])
    assert [row[0].text for row in rows] == ["Payment support", "Payment history", "Devices"]


async def test_retired_approval_cannot_fall_back():
    c = worker()
    c.request.side_effect = RuntimeError("offline")
    q = SimpleNamespace(data="renew_appr_abc", answer=AsyncMock(side_effect=RuntimeError("expired")))
    u = SimpleNamespace(effective_user=SimpleNamespace(id=123),
                        effective_chat=SimpleNamespace(type="private"), message=None, callback_query=q)
    with pytest.raises(ApplicationHandlerStop):
        await c.observe(u, None)
    c.request.assert_not_awaited()


async def test_plan_navigation_preserves_quote_index():
    c = worker()
    c.request.return_value = {"Revision": "v", "Offers": [
        {"Title": str(i), "Amount": 100, "Currency": "USD"} for i in range(100)]}
    assert (await c.plans(7, 9))[12][0].callback_data == "mp:menu:9:12"
    assert (await c.plans(7, 9, 96))[3][0].callback_data == "mp:new:9:99:v"


@pytest.mark.parametrize("language", ["en", "fa", "ru", "zh"])
async def test_manual_renewal_restores_localized_single_message(language):
    c = worker()
    c.b.user_language = lambda uid: language
    c.b.tr = lambda uid, key, **values: translate(language, key, **values)
    invoice = dict(ID="invoice", ClientID=9, Title="client", Amount=450000,
                   Currency="TOMAN", Days=30, Renew=True, KeepQuota=True, Card="1111-2222-3333-4444",
                   IBAN="", Holder="A & B", Proof="image", Instructions="واریز <تست>")
    c.request.return_value = {"Pending": invoice}
    q = SimpleNamespace(data="mp:new:9:0:v", answer=AsyncMock(), edit_message_text=AsyncMock(),
                        message=SimpleNamespace(reply_text=AsyncMock()))
    u = SimpleNamespace(effective_user=SimpleNamespace(id=7),
                        effective_chat=SimpleNamespace(type="private"), callback_query=q)
    await c.callback(u, None)
    c.request.assert_awaited_once_with("manualCreate", UID=7, ClientID=9, Index=0, Revision="v", Language=language)
    q.message.reply_text.assert_not_awaited()
    q.edit_message_text.assert_awaited_once()
    args, kwargs = q.edit_message_text.await_args
    text = localize_outgoing_text(language, args[0])
    assert kwargs["parse_mode"] == "HTML"
    assert translate(language, "renew_payment") in text
    assert translate(language, "duration_value", months=1) in text
    assert "450,000" in text and "A &amp; B" in text
    assert "واریز &lt;تست&gt;" in text
    assert "\u200e<code>1111-2222-3333-4444</code>\u200e" in text
    label = translate(language, "card_number_value", card_number="").rstrip()
    assert label + " \u200e<code>" in text
    assert translate(language, "payment_instructions") in text
    assert kwargs["reply_markup"].inline_keyboard[1][0].callback_data == "mp:back:invoice:9"


def test_reference_only_payment_does_not_request_a_photo():
    c = worker()
    c.b.tr = lambda uid, key, **values: translate("en", key, **values)
    text = c.transfer_message(7, dict(Title="Add-on", Amount=123, Currency="EUR",
                              Days=7, Renew=False, KeepQuota=False, Card="", IBAN="XX001122",
                              Holder="", Proof="reference", Instructions=""))
    assert "<code>XX001122</code>" in text
    assert "7 days" in text and "123 EUR" in text
    assert "reference" in text and "card" not in text and "image" not in text


async def test_bot_guide_editor_receives_media_without_payment_interception():
    c = worker()
    u = SimpleNamespace(effective_user=SimpleNamespace(id=123, username="admin"),
                        effective_chat=SimpleNamespace(type="private"),
                        callback_query=SimpleNamespace(data="settings_connection_guides"),
                        message=None)
    c.options = {"Revision": "saved"}
    c.request.return_value = {}
    await c.observe(u, SimpleNamespace(user_data={}))
    u.callback_query = None
    u.message = SimpleNamespace(text=None, photo=[object()], document=None)
    await c.observe(u, SimpleNamespace(user_data={"new_connection_guide": {"messages": []}}))
    c.request.assert_awaited_once()
    assert c.request.await_args.args[0] == "contact"


async def test_old_membership_button_cannot_change_panel_preferences():
    c = worker()
    u = SimpleNamespace(effective_user=SimpleNamespace(id=123),
                        effective_chat=SimpleNamespace(type="private"),
                        callback_query=SimpleNamespace(data="membership_toggle", answer=AsyncMock()),
                        message=None)
    with pytest.raises(ApplicationHandlerStop):
        await c.observe(u, SimpleNamespace(user_data={}))
    c.request.assert_not_awaited()


async def test_gateway_button_and_manual_offer_are_distinct():
    c = worker()
    offer = dict(Title="Renew", Currency="TOMAN", Amount=450000)
    c.request.return_value = {"Revision": "v", "Offers": [
        dict(offer, Method="manual"), dict(offer, Method="kartik")]}
    rows = await c.plans(7, 9)
    assert rows[0][0].callback_data == "mp:new:9:0:v"
    assert rows[1][0].text.startswith("Kartik")
    gateway = dict(offer, Method="kartik", Units=450123, PaymentURL="https://panel.kartik.club/p/example")
    c.request.return_value = {"Pending": gateway}
    q = SimpleNamespace(data=rows[1][0].callback_data, answer=AsyncMock(), edit_message_text=AsyncMock())
    await c.callback(SimpleNamespace(effective_user=SimpleNamespace(id=7),
                     effective_chat=SimpleNamespace(type="private"), callback_query=q), None)
    c.request.assert_awaited_with("gatewayCreate", Method="kartik", UID=7, ClientID=9,
                                  Index=1, Revision="v", Language="en")
    call = q.edit_message_text.await_args
    assert "450,123" in call.args[0]
    assert call.kwargs["reply_markup"].inline_keyboard[0][0].url == gateway["PaymentURL"]
    assert (await c.plans(7, 9))[0][0].url == gateway["PaymentURL"]


@pytest.mark.parametrize("lang,fragment", [("en", "15 days"), ("fa", "15 روز"), ("ru", "15 дн."), ("zh", "15 天"), ("zh-TW", "15 天"), ("vi", "15 ngày")])
async def test_archive_notice_checks_assignment_and_uses_customer_language(lang, fragment):
    c = worker()
    c.b.user_language = lambda _: lang
    app = SimpleNamespace(bot=SimpleNamespace(send_message=AsyncMock()))
    job = {"Action": "archiveWarning", "Target": "customer", "ClientID": 9, "UID": 7, "Hours": 360}
    await c.execute(app, job)
    args = app.bot.send_message.await_args
    assert args.args[0] == 7 and fragment in args.args[1] and "customer" in args.args[1]
    assert args.kwargs["reply_markup"].inline_keyboard[0][0].callback_data == "renew_start_9"
    with pytest.raises(ValueError):
        await c.execute(app, dict(job, UID=99))
    app.bot.send_message.assert_awaited_once()
