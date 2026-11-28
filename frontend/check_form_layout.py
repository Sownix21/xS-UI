"""Exercise the compiled panel forms at narrow, short and desktop viewport sizes."""
import argparse
import json
from time import monotonic_ns
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import sync_playwright

from capture_screenshots import CLIENTS, DIST, HOST


def respond(route):
    path = urlsplit(route.request.url).path.removeprefix("/app/")
    if path.startswith("assets/"):
        return route.fulfill(path=DIST / path)
    if not path.startswith("api/"):
        return route.fulfill(path=DIST / "index.html", content_type="text/html")
    data = {}
    if path == "api/clients":
        data = {"clients": [dict(CLIENTS[0], config={"vless": {"uuid": "example", "flow": ""}, "tuic": {"uuid": "example", "password": "example"}})]}
    if path == "api/keypairs":
        data = []
    if path == "api/load":
        data = {"config": {"route": {"rules": [{"action": "sniff"}, {"action": "hijack-dns"}]},
                           "dns": {"servers": [], "rules": []}}}
        data.update(clients=CLIENTS, enableTraffic=True, onlines={"ipRejections": {"Laptop": 1700000000}})
    if path == "api/stats":
        if "mode=speed" in route.request.url:
            tick = monotonic_ns() // 1_000_000
            data = dict(epoch="one", elapsedMs=tick, up=tick*10, down=tick*20)
        else:
            data = dict(stats={"0": [1024, 2048]}, startTime=1700000000, bucketSpan=60, numBuckets=4)
    if path == "api/settings":
        data = dict(subDashboardTheme="glass", webPort="2095", subPort="2096", webPath="/app/", subPath="/sub/",
                    sessionMaxAge="0", trafficAge="30", statsBucketSeconds="60",
                    subUpdates="12", subJsonExt="", subClashExt="")
    if path == "api/telegram":
        data = dict(enabled=False, state="disabled", adminId="", hasToken=False, webPanelUrl="")
    route.fulfill(json={"obj": data, "success": True, "msg": ""})


def check_fields(root):
    issues = root.evaluate("""root => {
      const fields = [...root.querySelectorAll('.v-field')].filter(el => el.offsetWidth && el.offsetHeight);
      const errors = [];
      const rects = fields.map(el => el.getBoundingClientRect());
      for (const [i, a] of rects.entries()) {
        if (a.left < -1 || a.right > innerWidth + 1) errors.push('field outside page');
        for (const b of rects.slice(i + 1)) {
          if (Math.min(a.right,b.right) - Math.max(a.left,b.left) > 1 &&
              Math.min(a.bottom,b.bottom) - Math.max(a.top,b.top) > 1) errors.push('overlapping fields');
        }
      }
      for (const label of root.querySelectorAll('.v-field-label')) {
        if (label.clientWidth && getComputedStyle(label).visibility === 'visible' &&
            label.scrollWidth > label.clientWidth + 2) errors.push('clipped label: ' + label.textContent);
      }
      return errors;
    }""")
    assert not issues, issues


def check(browser, width, height):
    context = browser.new_context(viewport={"width": width, "height": height}, reduced_motion="reduce")
    context.add_init_script("localStorage.setItem('xs-ui-auth','1'); localStorage.setItem('theme','dark')")
    page = context.new_page()
    page.set_default_timeout(6500)
    page.route("**/*", respond)
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    for path, button in [("inbounds","Add"), ("outbounds","Add"), ("endpoints","Add"),
                         ("services","Add"), ("tls","Add"), ("dns","Add Dns Server"), ("rules","Add Rule")]:
        page.goto(f"https://{HOST}/app/{path}")
        page.get_by_role("button", name=button, exact=True).first.click()
        dialog = page.get_by_role("dialog")
        dialog.locator(".v-field").first.wait_for()
        page.evaluate("document.fonts.ready")
        check_fields(dialog)
        box = dialog.bounding_box()
        assert box["y"] >= -1 and box["y"] + box["height"] <= height + 1, (path, box)
        select = dialog.locator(".v-select:visible").first
        if select.count():
            select.click()
            page.locator(".v-menu .v-list:visible").first.wait_for()
            if path == "inbounds":
                page.keyboard.press("Escape")
                select.locator("input[role=combobox]").press_sequentially("Hysteria2")
                dialog.locator(".bandwidth-controls").first.wait_for()
                up = dialog.get_by_label("Upload", exact=True).bounding_box()
                down = dialog.get_by_label("Download", exact=True).bounding_box()
                assert abs(up["y"] - down["y"]) <= 2, (width, up, down)
                check_fields(dialog)
                dialog.get_by_role("button", name="Hysteria2 Options").click()
                menu = page.locator(".v-menu .v-overlay__content:visible").last
                switch = menu.locator(".v-selection-control__input").nth(1)
                switch.hover()
                assert menu.evaluate("el => parseFloat(getComputedStyle(el).borderRadius) >= 12"), menu.evaluate(
                    "el => [el.className, [...el.querySelectorAll(':scope > *, :scope > .v-card > *')].map(x => x.className)]")
                assert switch.evaluate("""el => {
                    const r = el.getBoundingClientRect();
                    for (let p = el.parentElement; p; p = p.parentElement) {
                        if (!/(hidden|auto|scroll|clip)/.test(getComputedStyle(p).overflowX)) continue;
                        const b = p.getBoundingClientRect();
                        if (b.left > r.left + 1 || b.right < r.right - 1) return false;
                    }
                    return true;
                }"""), ("clipped switch halo", width)
                page.keyboard.press("Escape")
            else:
                page.keyboard.press("Escape")
        dialog.get_by_role("button", name="Close", exact=True).last.click()
        if path == "rules":
            cards = page.locator(".record-grid .v-card").all()
            assert len(cards) >= 2
            assert all(card.evaluate("el => getComputedStyle(el).backgroundImage !== 'none'") for card in cards)
            boxes = [card.bounding_box() for card in cards]
            for i, a in enumerate(boxes):
                for b in boxes[i + 1:]:
                    assert (a["x"] + a["width"] <= b["x"] + 1 or
                            a["y"] + a["height"] <= b["y"] + 1 or
                            b["x"] + b["width"] <= a["x"] + 1 or
                            b["y"] + b["height"] <= a["y"] + 1), (width, boxes)
            check_fields(page.locator(".page-content"))
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), (path, width)
    page.goto(f"https://{HOST}/app/clients")
    page.locator(".limit-indicator--lit").first.wait_for()
    assert page.locator(".limit-indicator--lit").count() == 1
    page.locator(".client-actions").first.wait_for()
    assert page.locator(".client-name").first.evaluate("el => getComputedStyle(el).whiteSpace === 'nowrap'")
    assert page.locator(".clients-table .v-table__wrapper").evaluate(
        "el => el.scrollWidth <= el.clientWidth + 1"), ("client table overflows", width)
    actions = page.locator(".client-actions").first.locator(":scope > .v-icon").all()
    assert len(actions) == 4
    assert max(el.bounding_box()["y"] for el in actions) - min(el.bounding_box()["y"] for el in actions) < 2
    page.get_by_label("Filter", exact=True).click()
    menu = page.locator(".client-filter")
    check_fields(menu)
    bounds = menu.bounding_box()
    assert bounds["x"] >= 0 and bounds["x"] + bounds["width"] <= width + 1
    page.keyboard.press("Escape")
    page.get_by_role("button", name="Laptop", exact=True).click()
    editor = page.get_by_role("dialog")
    editor.get_by_role("tab", name="Config").click()
    editor.get_by_label("Flow", exact=True).wait_for()
    for fields in editor.locator(".credential-fields").all():
        boxes = [field.bounding_box() for field in fields.locator(".v-field:visible").all()]
        for first, second in zip(boxes, boxes[1:]):
            assert second["y"] - first["y"] - first["height"] >= 8, (width, boxes)
    editor.get_by_role("button", name="Close", exact=True).click()
    page.get_by_label("Stats", exact=True).first.click()
    stats = page.get_by_role("dialog")
    stats.locator("canvas").wait_for()
    stats.get_by_role("button", name="Live speed").click()
    stats.locator(".live-speed canvas").wait_for(timeout=12000)
    rates = stats.locator(".stats-readouts strong").all_text_contents()
    assert rates == ["9.77 KB/s", "19.53 KB/s"], rates
    stats.get_by_role("button", name="Traffic usage").click()
    stats.locator("canvas").wait_for()
    page.goto(f"https://{HOST}/app/settings")
    stop = page.get_by_role("button", name="Stop Core")
    page.on("dialog", lambda dialog: dialog.accept())
    page.route("**/api/maintenance", lambda route: route.abort(), times=1)
    with page.expect_event("requestfailed", predicate=lambda request: request.url.endswith("/api/maintenance")):
        stop.click()
    stop.click()
    page.get_by_role("button", name="Start Core").wait_for()
    for name in ["Interface", "Subscription", "JSON Subscription", "Clash Subscription", "Bot & Sub Dashboard"]:
        page.get_by_role("tab", name=name, exact=True).click()
        panel = page.locator(".v-window-item--active")
        panel.locator(".v-field:visible, .v-switch:visible, .v-btn:visible").first.wait_for()
        # Measure the settled panel after the incoming Vuetify slide completes.
        panel.evaluate("""async el => {
          await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
          await Promise.allSettled(el.getAnimations().map(animation => animation.finished));
        }""")
        try:
            check_fields(panel)
        except AssertionError as exc:
            raise AssertionError((name, width, str(exc))) from exc
        if name == "Bot & Sub Dashboard":
            assert panel.get_by_role("radio", name="Glass", exact=True).is_checked()
            panel.get_by_role("radio", name="Neon", exact=True).check()
            with page.expect_request("**/api/save") as sent:
                panel.get_by_role("button", name="Apply preset").click()
            payload = parse_qs(sent.value.post_data)
            assert json.loads(payload["data"][0]) == {"subDashboardTheme":"neon"}
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), (name, width)
    page.goto(f"https://{HOST}/app/")
    for name in ("Backup & Restore", "Usage & Counts"):
        page.get_by_role("button", name=name, exact=True).click()
        dialog = page.get_by_role("dialog")
        if name.startswith("Backup"):
            buttons = dialog.locator(".backup-actions").bounding_box()
            divider = dialog.locator(".backup-controls .v-divider").bounding_box()
            assert divider["y"] >= buttons["y"] + buttons["height"] + 8
            options = dialog.locator(".backup-options .v-checkbox").all()
            if width >= 500:
                assert abs(options[0].bounding_box()["y"] - options[1].bounding_box()["y"]) <= 1
        else:
            title = dialog.locator(".v-card-title .v-col").first
            assert title.evaluate("""el => {const r=document.createRange();r.selectNodeContents(el);
                return r.getClientRects().length === 1}"""), ("wrapped usage title",width)
        dialog.get_by_label("Close", exact=True).click()
    assert not errors, errors
    context.close()
    print(f"Forms passed at {width} x {height}", flush=True)


def check_protocols(browser):
    context = browser.new_context(viewport={"width": 1366, "height": 768}, reduced_motion="reduce")
    context.add_init_script("localStorage.setItem('xs-ui-auth','1')")
    page = context.new_page()
    page.set_default_timeout(10000)
    page.route("**/*", respond)
    errors = []
    findings = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    for path, button in [("inbounds", "Add"), ("outbounds", "Add"), ("endpoints", "Add"),
                         ("services", "Add"), ("dns", "Add Dns Server"), ("rules", "Add Rule"),
                         ("dns", "Add Dns Rule")]:
        page.goto(f"https://{HOST}/app/{path}")
        page.get_by_role("button", name=button, exact=True).first.click()
        dialog = page.get_by_role("dialog")
        is_rule = button in {"Add Rule", "Add Dns Rule"}
        selects = dialog.locator(".v-select:visible")
        selector = (selects.filter(has=page.get_by_role("combobox", name="Action", exact=True))
                    if is_rule else selects.first)
        selector.click()
        menu = page.locator(".v-menu .v-list:visible").first
        count = int(menu.get_by_role("option").first.get_attribute("aria-setsize"))
        for i in range(count):
            if i:
                selector.click()
            menu.evaluate("(el, i) => {el.scrollTop = Math.max(0, el.scrollHeight * i / " + str(count) + " - el.clientHeight / 2)}", i)
            option = menu.locator(f'[role="option"][aria-posinset="{i+1}"]')
            title = option.inner_text()
            option.click()
            try:
                dialog.get_by_role("button", name="Save", exact=True).last.wait_for()
                check_fields(dialog)
                assert not errors, errors
            except AssertionError as exc:
                findings.append(f"{path} / {title}: {exc}")
                errors.clear()
        print(f"{button} ({path}): checked {count} options", flush=True)
    context.close()
    assert not findings, findings


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--channel")
    parser.add_argument("--protocols", action="store_true", help="Check each protocol editor on desktop")
    args = parser.parse_args()
    with sync_playwright() as runner:
        browser = runner.chromium.launch(channel=args.channel)
        if args.protocols:
            check_protocols(browser)
        else:
            for size in [(1366, 620), (812, 375), (320, 568)]:
                check(browser, *size)
        browser.close()
