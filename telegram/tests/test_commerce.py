from types import SimpleNamespace
from unittest.mock import AsyncMock

import pytest
from telegram.ext import ApplicationHandlerStop

from xsui_bot.commerce import Commerce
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
