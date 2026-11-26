"""Exercise the compiled panel forms at narrow, short and desktop viewport sizes."""
import argparse
from urllib.parse import urlsplit

from playwright.sync_api import sync_playwright

from capture_screenshots import DIST, HOST


def respond(route):
    path = urlsplit(route.request.url).path.removeprefix("/app/")
    if path.startswith("assets/"):
        return route.fulfill(path=DIST / path)
    if not path.startswith("api/"):
        return route.fulfill(path=DIST / "index.html", content_type="text/html")
    data = {}
    if path == "api/keypairs":
        data = []
    if path == "api/load":
        data = {"config": {"route": {"rules": [{"action": "sniff"}, {"action": "hijack-dns"}]},
                           "dns": {"servers": [], "rules": []}}}
    if path == "api/settings":
        data = dict(webPort="2095", subPort="2096", webPath="/app/", subPath="/sub/",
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
            page.keyboard.press("Escape")
        dialog.get_by_role("button", name="Close", exact=True).last.click()
        if path == "rules":
            cards = page.locator(".record-grid .v-card").all()
            assert len(cards) >= 2
            boxes = [card.bounding_box() for card in cards]
            for i, a in enumerate(boxes):
                for b in boxes[i + 1:]:
                    assert (a["x"] + a["width"] <= b["x"] + 1 or
                            a["y"] + a["height"] <= b["y"] + 1 or
                            b["x"] + b["width"] <= a["x"] + 1 or
                            b["y"] + b["height"] <= a["y"] + 1), (width, boxes)
            check_fields(page.locator(".page-content"))
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), (path, width)
    page.goto(f"https://{HOST}/app/settings")
    stop = page.get_by_role("button", name="Stop Core")
    page.on("dialog", lambda dialog: dialog.accept())
    page.route("**/api/maintenance", lambda route: route.abort(), times=1)
    with page.expect_event("requestfailed", predicate=lambda request: request.url.endswith("/api/maintenance")):
        stop.click()
    stop.click()
    page.get_by_role("button", name="Start Core").wait_for()
    for name in ["Interface", "Subscription", "JSON Subscription", "Clash Subscription", "Telegram"]:
        page.get_by_role("tab", name=name, exact=True).click()
        panel = page.locator(".v-window-item--active")
        panel.locator(".v-field:visible, .v-switch:visible, .v-btn:visible").first.wait_for()
        check_fields(panel)
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), (name, width)
    assert not errors, errors
    context.close()
    print(f"Forms passed at {width} x {height}", flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--channel")
    args = parser.parse_args()
    with sync_playwright() as runner:
        browser = runner.chromium.launch(channel=args.channel)
        for size in [(1366, 620), (812, 375), (320, 568)]:
            check(browser, *size)
        browser.close()
