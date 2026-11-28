from types import SimpleNamespace
from unittest.mock import AsyncMock

import re
from pathlib import Path

import pytest

from xsui_bot.panel_api import READ, WRITE, PanelAPI, parse_command


def test_actions_match_panel_router():
    source = (Path(__file__).resolve().parents[2] / "api/apiV2Handler.go").read_text(encoding="utf-8")
    for method, actions in (("getHandler", READ), ("postHandler", WRITE)):
        handler = source.split(f"func (a *APIv2Handler) {method}(", 1)[1].split("\n}", 1)[0]
        cases = re.findall(r"^\s*case ([^:]+):", handler, re.MULTILINE)
        assert {name for case in cases for name in re.findall(r'"(\w+)"', case)} == actions


def test_form_encoding_and_allowlist():
    assert parse_command('/panel save {"object":"clients","data":{"id":4}}') == (
        "save", {"object": "clients", "data": '{"id": 4}'})
    with pytest.raises(ValueError):
        parse_command("/panel https://example.org")
    with pytest.raises(ValueError):
        parse_command("/panel status []")


async def test_admin_confirmation_is_single_use():
    api = PanelAPI(SimpleNamespace(ADMIN_TELEGRAM_ID=42))
    msg = SimpleNamespace(text="/panel resetTraffic", reply_text=AsyncMock())
    update = SimpleNamespace(effective_user=SimpleNamespace(id=7), effective_message=msg,
                             effective_chat=SimpleNamespace(type="private"))
    context = SimpleNamespace(user_data={})
    await api.command(update, context)
    msg.reply_text.assert_not_awaited()
    update.effective_user.id = 42
    update.effective_chat.type = "group"
    await api.command(update, context)
    msg.reply_text.assert_not_awaited()
    update.effective_chat.type = "private"
    await api.command(update, context)
    nonce = context.user_data["panel_action"][0]
    update.callback_query = SimpleNamespace(data="panel_apply_" + nonce, message=msg, edit_message_text=AsyncMock())
    api.request = AsyncMock()
    await api.callback(update, context)
    await api.callback(update, context)
    api.request.assert_awaited_once_with(msg, context, "resetTraffic", {}, None)
