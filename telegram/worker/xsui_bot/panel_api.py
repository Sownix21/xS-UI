"""Private administrator commands for the panel's API v2."""
import io
import json
import secrets
import tempfile
from pathlib import Path
from time import monotonic

import aiohttp
from telegram import InlineKeyboardButton, InlineKeyboardMarkup

from .backup import stream_response_to_file, validate_sqlite_database

READ = frozenset("load inbounds outbounds endpoints services tls clients config users settings stats status onlines sessions logs changes listenerTrial keypairs getdb checkOutbound".split())
WRITE = frozenset("save confirmListener restartApp restartSb maintenance resetTraffic linkConvert subConvert importdb closeSessions getCertPing".split())
HELP = (
    "/panel ACTION {JSON parameters}\n"
    'Example: /panel sessions {"resource":"user","tag":"laptop"}\n'
    'Example: /panel maintenance {"enable":true}\n'
    'Subscription links: /panel clients {"id":"7","subscription":"1"}\n'
    'New token: /panel save {"object":"clients","action":"rotateLink","data":7}\n'
    'Dashboard: /panel save {"object":"settings","action":"set","data":{"subDashboardTheme":"neon"}}\n'
    "To restore a panel database, reply to its SQLite attachment with /panel importdb.\n\n"
    "Read: " + ", ".join(sorted(READ)) + "\n\nActions: " + ", ".join(sorted(WRITE))
)


def menu():
    return InlineKeyboardMarkup([
        [InlineKeyboardButton(action, callback_data="panel_read_" + action) for action in pair]
        for pair in [("status", "onlines"), ("inbounds", "outbounds"), ("sessions", "changes")]
    ] + [[InlineKeyboardButton("↩", callback_data="main_menu")]])


def parse_command(text):
    parts = text.split(maxsplit=2)
    if len(parts) == 1:
        return None, {}
    action = parts[1]
    if action not in READ | WRITE:
        raise ValueError("Unknown API v2 action.")
    try:
        args = json.loads(parts[2]) if len(parts) == 3 else {}
    except ValueError as exc:
        raise ValueError("Parameters must be a JSON object.") from exc
    if not isinstance(args, dict):
        raise ValueError("Parameters must be a JSON object.")
    return action, {key: value if isinstance(value, str) else json.dumps(value) for key, value in args.items()}


class PanelAPI:
    def __init__(self, bot):
        self.bot = bot

    def allowed(self, update):
        return (update.effective_chat and update.effective_chat.type == "private"
                and update.effective_user and update.effective_user.id == self.bot.ADMIN_TELEGRAM_ID)

    async def command(self, update, context):
        if not self.allowed(update):
            return
        msg = update.effective_message
        try:
            action, args = parse_command(msg.text or "")
        except ValueError as exc:
            await msg.reply_text(str(exc))
            return
        if action is None:
            await msg.reply_text(HELP, reply_markup=menu())
        elif action in READ:
            await self.request(msg, context, action, args)
        else:
            file_id = None
            if action == "importdb":
                doc = msg.reply_to_message.document if msg.reply_to_message else None
                if not doc or not doc.file_size or doc.file_size > min(20 * 1024**2, self.bot.BACKUP_MAX_BYTES):
                    await msg.reply_text("Reply to a SQLite document of up to 20 MB.")
                    return
                file_id = doc.file_id
            nonce = secrets.token_hex(8)
            context.user_data["panel_action"] = (nonce, monotonic() + 120, action, args, file_id)
            await msg.reply_text("Apply " + action + "?", reply_markup=InlineKeyboardMarkup([[
                InlineKeyboardButton("Confirm", callback_data="panel_apply_" + nonce),
                InlineKeyboardButton("Cancel", callback_data="panel_cancel_" + nonce),
            ]]))

    async def callback(self, update, context):
        if not self.allowed(update):
            return
        query = update.callback_query
        data = query.data
        if data == "panel_menu":
            await query.edit_message_text(HELP, reply_markup=menu())
            return
        if data.startswith("panel_read_"):
            action = data.removeprefix("panel_read_")
            if action in READ:
                await self.request(query.message, context, action, {})
            return
        pending = context.user_data.get("panel_action")
        if not pending or data not in {"panel_apply_" + pending[0], "panel_cancel_" + pending[0]}:
            await query.edit_message_text("This request has expired.")
            return
        del context.user_data["panel_action"]
        if data.startswith("panel_cancel_") or monotonic() > pending[1]:
            await query.edit_message_text("Request closed.")
            return
        await query.edit_message_text("Applying " + pending[2])
        await self.request(query.message, context, *pending[2:])

    async def request(self, msg, context, action, args, file_id=None):
        api = self.bot.api_client
        await api.ensure_session()
        url = api.base_url + "/apiv2/" + action
        if action == "status" and not args:
            args = {"r": "cpu,mem,sys,sbd"}
        if action == "getdb":
            with tempfile.TemporaryDirectory() as tmp:
                path = Path(tmp) / "xS-UI.db"
                async with api.session.get(url, params=args, allow_redirects=False) as response:
                    response.raise_for_status()
                    await stream_response_to_file(response, path, self.bot.BACKUP_MAX_BYTES)
                validate_sqlite_database(path)
                with path.open("rb") as document:
                    await msg.reply_document(document, filename=path.name)
            return
        if action == "importdb":
            download = await context.bot.get_file(file_id)
            if not download.file_size or download.file_size > min(20 * 1024**2, self.bot.BACKUP_MAX_BYTES):
                await msg.reply_text("Database exceeds the upload limit.")
                return
            raw = await download.download_as_bytearray()
            if not raw.startswith(b"SQLite format 3\x00"):
                await msg.reply_text("Expected a SQLite database.")
                return
            form = aiohttp.FormData()
            form.add_field("db", bytes(raw), filename="restore.db", content_type="application/octet-stream")
            request = api.session.post(url, data=form, allow_redirects=False)
        elif action in WRITE:
            request = api.session.post(url, data=args, allow_redirects=False)
        else:
            request = api.session.get(url, params=args, allow_redirects=False)
        async with request as response:
            response.raise_for_status()
            result = await api.decode_json_response(response)
        text = json.dumps(result.get("obj"), indent=2, ensure_ascii=False) if result.get("obj") is not None else (result.get("msg") or "Done")
        if len(text.encode("utf-16-le")) <= 7800:
            await msg.reply_text(text, parse_mode=None)
        else:
            await msg.reply_document(io.BytesIO(text.encode()), filename=action + ".json")
