"""Capture the production bundle with synthetic API responses and no external requests."""
import argparse
import math
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright


FRONTEND = Path(__file__).resolve().parent
DIST = FRONTEND / "dist"
MEDIA = FRONTEND / "media"
HOST = "panel.example"
CLIENTS = [
    dict(id=i, name=name, enable=True, inbounds=[], config={}, links=[], volume=0,
         expiry=0, up=0, down=0, desc="", group="Team", ipLimit=2, connectionLimit=8)
    for i, name in enumerate(["Laptop", "Phone"], start=1)
]


def capture(browser, width, height, mobile=False, appearance="classic", path=""):
    context = browser.new_context(viewport={"width": width, "height": height},
                                  device_scale_factor=2 if mobile else 1,
                                  is_mobile=mobile, has_touch=mobile, service_workers="block",
                                  reduced_motion="no-preference" if appearance == "liquid" else "reduce")
    locale, theme = ("fa", "dark") if mobile else ("en", "light")
    if path or appearance == "liquid":
        locale, theme = "en", "dark"
    context.add_init_script(f"""
        if ('{path}' !== 'login') localStorage.setItem('xs-ui-auth', '1');
        localStorage.setItem('xs-ui-appearance', '{appearance}');
        if ('{appearance}' === 'liquid' && !'{path}') localStorage.setItem('reloadItems', 'g-cpu,g-mem,g-dsk,g-swp,h-net,i-sbd,i-sys');
        localStorage.setItem('locale', '{locale}');
        localStorage.setItem('theme', '{theme}');
    """)
    page = context.new_page()
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    if not path:
        page.clock.install(time=datetime(2026, 1, 1, 12, tzinfo=timezone.utc))
    tick = sent = recv = 0

    def respond(route):
        nonlocal tick, sent, recv
        url = urlsplit(route.request.url)
        if url.hostname != HOST:
            return route.abort()
        resource = url.path.removeprefix("/app/")
        if resource.startswith("assets/"):
            asset = DIST / resource
            if asset.is_file() and DIST in asset.resolve().parents:
                return route.fulfill(path=asset)
        elif resource == "api/status":
            tick += 1
            sent += int(1.1e6 + 4e5 * math.sin(tick * .62))
            recv += int(2.5e6 + 8e5 * math.cos(tick * .43))
            payload = dict(sys={"hostName": HOST, "cpuCount": 4, "ipv4": ["192.0.2.10"],
                                "appVersion": "1.2.0", "bootTime": 1767175200}, cpu=18,
                           mem={"current": 3 * 2**30, "total": 8 * 2**30},
                           dsk={"current": 32 * 2**30, "total": 128 * 2**30},
                           swp={"current": 0, "total": 2**30},
                           net={"sent": sent, "recv": recv},
                           sbd={"running": True, "stats": {"Alloc": 46 * 2**20,
                                "NumGoroutine": 38, "Uptime": 93600}})
        elif resource == "api/load":
            payload = dict(config={}, clients=CLIENTS, enableTraffic=True, onlines={"user": ["Laptop", "Phone"]})
        elif resource == "api/checkUpdate":
            payload = {"hasUpdate": False}
        elif resource == "api/clients":
            payload = {"clients": CLIENTS}
        elif resource in ("", "clients", "login"):
            return route.fulfill(path=DIST / "index.html", content_type="text/html")
        else:
            return route.abort()
        route.fulfill(json={"success": True, "msg": "", "obj": payload})

    page.route("**/*", respond)
    page.goto(f"https://{HOST}/app/{path}")
    if path:
        page.locator(".login-brand img" if path == "login" else ".clients-table .v-switch__thumb").first.wait_for()
        page.evaluate("document.fonts.ready")
        page.wait_for_timeout(900)
        if path == "clients":
            thumb = page.locator(".clients-table .v-switch__thumb").first.bounding_box()
            track = page.locator(".clients-table .v-switch__track").first.bounding_box()
            assert thumb["width"] >= 16 and abs(thumb["width"] - thumb["height"]) < 1
            assert track["x"] <= thumb["x"] + thumb["width"]/2 <= track["x"] + track["width"]
            field = page.locator(".v-data-table__td-sort-select .v-field").first
            label = field.locator(".v-field-label:visible").first.bounding_box()
            box = field.bounding_box()
            assert abs(label["y"] + label["height"]/2 - box["y"] - box["height"]/2) < 2, (label, box)
            arrow = field.locator(".v-field__append-inner .v-icon").first.bounding_box()
            assert abs(arrow["y"] + arrow["height"]/2 - box["y"] - box["height"]/2) < 2, (arrow, box)
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        if appearance == "liquid":
            page.screenshot(path=MEDIA / f"liquid-{path}.png")
        assert not errors, errors
        context.close()
        return
    page.get_by_role("heading", name=HOST).wait_for()
    for _ in range(20):
        with page.expect_response(lambda r: "/api/status?" in r.url):
            page.clock.fast_forward(2200)
    page.locator(".metric-card canvas").first.wait_for()
    page.evaluate("document.fonts.ready")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    cards = page.locator(".metric-card").all()
    assert len(cards) == (7 if appearance == "liquid" else 6)
    boxes = [c.bounding_box() for c in cards]
    for i, a in enumerate(boxes):
        for b in boxes[i+1:]:
            assert (a["x"] + a["width"] <= b["x"] + 1 or b["x"] + b["width"] <= a["x"] + 1
                    or a["y"] + a["height"] <= b["y"] + 1 or b["y"] + b["height"] <= a["y"] + 1)
    if appearance == "liquid":
        page.clock.resume()
        page.wait_for_timeout(1100)
        page.screenshot(path=MEDIA / "liquid-overview.png")
        assert not errors, errors
        context.close()
        return
    if mobile:
        # Chromium resizes during a full-page screenshot. Let the responsive
        # canvas finish that resize before taking the image.
        height = page.evaluate("document.documentElement.scrollHeight")
        page.set_viewport_size({"width": width, "height": height})
    page.clock.run_for(500)
    page.wait_for_function("""() => {
        const canvas = document.querySelector('canvas');
        const pixels = canvas.getContext('2d').getImageData(0, 0, canvas.width, canvas.height).data;
        return pixels.some((value, index) => index % 4 === 3 && value > 0);
    }""")
    page.screenshot(path=MEDIA / ("mobile.png" if mobile else "overview.png"))
    if not mobile:
        # Exercise the full monitor layout as well as the default dashboard above.
        page.evaluate("""localStorage.setItem('reloadItems', 'h-net,i-sbd,i-sys,h-cpu,h-mem,hp-net,h-dio')""")
        page.reload()
        page.locator(".monitor-cluster").wait_for()
        page.evaluate("document.fonts.ready")
        def box(tile):
            return page.locator(f'[data-metric="{tile}"]').bounding_box()

        core, system, ram = (box(tile) for tile in ("i-sbd", "i-sys", "h-mem"))
        packets, disk = box("hp-net"), box("h-dio")
        assert abs(core["height"] - system["height"]) < 1 and core["height"] >= 218
        assert 0 < ram["y"] - (system["y"] + system["height"]) <= 16
        assert ram["y"] < box("h-cpu")["y"]
        assert abs(packets["y"] - disk["y"]) < 1 and abs(packets["width"] - disk["width"]) < 1
        assert abs(packets["height"] - disk["height"]) < 1
        assert abs(disk["x"] + disk["width"] - ram["x"] - ram["width"]) < 1
        page.goto(f"https://{HOST}/app/clients")
        page.get_by_role("button", name="Laptop", exact=True).click()
        dialog = page.get_by_role("dialog")
        expect(dialog.get_by_label("Active IP limit")).to_have_value("2")
        expect(dialog.get_by_label("Connection limit")).to_have_value("8")
        tabs = dialog.locator(".v-tabs").bounding_box()
        first_row = dialog.locator(".client-form-row").first.bounding_box()
        assert tabs["y"] + tabs["height"] < first_row["y"]
        assert dialog.get_by_role("button", name="Save", exact=True).is_visible()
        page.mouse.move(0, 0)
        page.screenshot(path=MEDIA / "client-limits.png")
    assert not errors, errors
    context.close()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--channel", help="Installed Chromium channel, for example chrome")
    parser.add_argument("--liquid-only", action="store_true")
    args = parser.parse_args()
    with sync_playwright() as runner:
        browser = runner.chromium.launch(channel=args.channel, args=["--use-angle=swiftshader", "--enable-unsafe-swiftshader"])
        if not args.liquid_only:
            capture(browser, 1440, 960)
            capture(browser, 390, 844, mobile=True)
        for appearance in ("classic", "liquid"):
            capture(browser, 390, 844, mobile=True, appearance=appearance, path="clients")
        capture(browser, 390, 844, mobile=True, appearance="liquid", path="login")
        capture(browser, 1440, 900, appearance="liquid")
        browser.close()
