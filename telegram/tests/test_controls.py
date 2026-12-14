from types import SimpleNamespace
from unittest.mock import AsyncMock
import pytest
from xsui_bot import controls
from xsui_bot.payments import Payments


@pytest.mark.parametrize("language", ["en","fa","ru","zh"])
def test_shortcuts_by_role(language):
    def actions(admin):
        markup = controls.keyboard(language, admin=admin, assigned=True, stars=True, guides=True, sales=True)
        assert markup.is_persistent
        assert all(len(row) <= 2 for row in markup.keyboard)
        return {controls.SHORTCUTS[b.text] for row in markup.keyboard for b in row}
    assert actions(False) == {"usage","home","language","pay","guides","shop"}
    assert actions(True) - actions(False) == {"clients","settings","ops"}


async def test_stars_menu_scoped_and_paginated():
    bot = SimpleNamespace(telegram_clients={11:[4,5]}, user_has_client_access=lambda uid,cid:cid==4,
                          tr=lambda uid, key, **kw:key, user_language=lambda uid:"fa",
                          get_client_map=AsyncMock(return_value={4:dict(name="A"),5:dict(name="B")}))
    worker = Payments(bot)
    worker.request = AsyncMock(return_value=dict(Name="A", Revision="a"*16,
        Offers=[dict(Title="Offer",Index=i,Stars=10) for i in range(100)]))
    reply = AsyncMock()
    update = SimpleNamespace(effective_chat=SimpleNamespace(type="private"),effective_user=SimpleNamespace(id=11),
                             callback_query=None,effective_message=SimpleNamespace(reply_text=reply))
    await worker.menu(update,None,client=5)
    worker.request.assert_not_awaited()
    await worker.menu(update,None)
    def buttons():
        return [b.callback_data for row in reply.await_args.kwargs["reply_markup"].inline_keyboard for b in row]
    assert "xsp:client:4" in buttons() and "xsp:client:5" not in buttons()
    await worker.menu(update,None,client=4)
    assert "xsp:client:4:8" in buttons()
    assert sum(key.startswith("xsp:buy:") for key in buttons()) == 8
    assert all(len(key.encode()) <= 64 for key in buttons())
