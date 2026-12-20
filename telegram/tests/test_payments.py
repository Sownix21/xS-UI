import asyncio
from types import SimpleNamespace
from unittest.mock import AsyncMock

import pytest
from telegram.error import Forbidden
from telegram.ext import ApplicationHandlerStop
from xsui_bot.payments import Payments, web_renewal


def test_web_renewal_requires_eligible_gateway_and_private_dashboard():
    portal = "https://shop.example/sub/p/test"
    assert web_renewal("en", {"portalURL": portal}) == ("", None)
    assert web_renewal("en", {"renewalMethods": ["kartik"]}) == ("", None)
    text, url = web_renewal("fa", {"portalURL": portal, "renewalMethods": ["kartik", "trx"]})
    assert "Kartik" in text and "TRX" in text and "Zibal" not in text
    assert url == portal + "#shop"


async def test_stars_ownership_and_amount():
    worker = Payments(SimpleNamespace(user_has_client_access=lambda user, client: client == 18))
    worker.request = AsyncMock(return_value=True)
    q = SimpleNamespace(invoice_payload="xsp:99:ref", from_user=SimpleNamespace(id=12),
                        total_amount=50, currency="XTR", answer=AsyncMock())
    with pytest.raises(ApplicationHandlerStop):
        await worker.precheckout(SimpleNamespace(pre_checkout_query=q), None)
    worker.request.assert_not_awaited()
    assert q.answer.await_args.kwargs["ok"] is False
    q.invoice_payload = "xsp:18:ref"
    with pytest.raises(ApplicationHandlerStop):
        await worker.precheckout(SimpleNamespace(pre_checkout_query=q), None)
    worker.request.assert_awaited_once_with("check", UID=12, ClientID=18, ID="ref", Currency="XTR", Stars=50)
    assert q.answer.await_args.kwargs["ok"] is True


async def test_stars_success_event_forwards_charge():
    worker = Payments(None)
    worker.request = AsyncMock(return_value=True)
    payment = SimpleNamespace(invoice_payload="xsp:18:ref", total_amount=50, currency="XTR",
                              telegram_payment_charge_id="charge")
    update = SimpleNamespace(message=SimpleNamespace(successful_payment=payment), effective_user=SimpleNamespace(id=12))
    with pytest.raises(ApplicationHandlerStop):
        await worker.success(update, None)
    worker.request.assert_awaited_once_with("paid", UID=12, ID="ref", Currency="XTR", Stars=50, Charge="charge")


async def test_blocked_buyer_does_not_block_admin_notification(monkeypatch):
    worker = Payments(SimpleNamespace(ADMIN_TELEGRAM_ID=88))
    event = dict(ID="one", Name="test", TelegramID=12, State="delivered", IssuedID=0,
                 Title="Plan", Amount=500, Method="stars")
    worker.request = AsyncMock(side_effect=[True, [event], True])
    send = AsyncMock(side_effect=[Forbidden("blocked"), None])
    monkeypatch.setattr("xsui_bot.payments.asyncio.sleep", AsyncMock(side_effect=asyncio.CancelledError))
    with pytest.raises(asyncio.CancelledError):
        await worker.notifications(SimpleNamespace(bot=SimpleNamespace(send_message=send)))
    assert send.await_args.args[0] == 88
    worker.request.assert_awaited_with("ack", ID="one", Revision="delivered")


async def test_reminders_check_access_and_ack_only_after_delivery():
    worker = Payments(SimpleNamespace(telegram_clients={17: [2], 18: 2, 19: [3]},
                                      user_has_client_access=lambda uid, cid: uid == 17))
    event = dict(ClientID=2, Born=123, Status="Insufficient wallet funds", Name="test")
    worker.request = AsyncMock(side_effect=[[event], True])
    send = AsyncMock()
    await worker.reminders(SimpleNamespace(bot=SimpleNamespace(send_message=send)))
    send.assert_awaited_once()
    assert send.await_args.args[0] == 17
    worker.request.assert_awaited_with("reminded", ClientID=2, Born=123, Revision=event["Status"])
