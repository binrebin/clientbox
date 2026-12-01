#!/usr/bin/env python3
"""Checks the running Compose stack end to end: a shop made in the CRM appears on
the website, a simulated text call is routed, answered, ticketed and rated, five
callers publish a rating, and the owner's items reach the (fake) sender.
Run it with `make smoke` after `make smoke-up`.

It writes demo records into the stack's database, and it refuses to run unless
the keyword fake rates calls, so it never sends a billed request. Set
COMPOSE_PROJECT_NAME to test a stack other than the default one.
"""

from __future__ import annotations

import json
import re
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timedelta, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
GRPCURL = "github.com/fullstorydev/grpcurl/cmd/grpcurl@v1.9.3"
IST = timezone(timedelta(hours=5, minutes=30))
CALLS = [
    "The staff were very helpful.",
    "आपकी सेवा बहुत अच्छी है।",
    "உங்கள் சேவை ரொம்ப நல்ல.",
    "നിങ്ങളുടെ സേവനം വളരെ നല്ലതാണ്.",
    "The price is too expensive.",
]
EXTRACT = """
import json, sys, grpc, common
from google.protobuf.json_format import MessageToDict
from voicecrm.v1 import nlu_pb2, nlu_pb2_grpc
stub = nlu_pb2_grpc.NluServiceStub(grpc.insecure_channel("127.0.0.1:50051"))
request = nlu_pb2.ExtractFeedbackRequest(transcript=sys.argv[1])
reply = stub.ExtractFeedback(request, timeout=20)
print(json.dumps(MessageToDict(reply, preserving_proto_field_name=True)))
"""


def run(*command: str, check: bool = True) -> subprocess.CompletedProcess:
    done = subprocess.run(
        command, check=False, cwd=ROOT, capture_output=True, text=True, timeout=300
    )
    if check and done.returncode != 0:
        sys.exit(f"FAIL: {' '.join(command[:4])} ...\n{done.stderr.strip()}")
    return done


def address(service: str, port: int) -> str:
    """Where Compose published a port, so changed host ports still work."""
    published = run("docker", "compose", "port", service, str(port)).stdout.strip()
    return published.replace("0.0.0.0", "127.0.0.1")


TOKENS: dict[str, str] = {}


def load_tokens() -> None:
    """The tokens the running stack was configured with."""
    services = json.loads(run("docker", "compose", "config", "--format", "json").stdout)["services"]
    TOKENS["admin"] = services["crm"]["environment"]["TOKEN_ADMIN"]
    for caller in ("orchestrator", "catalog-api"):
        TOKENS[caller] = services[caller]["environment"]["SERVICE_TOKEN"]


def grpc(target: str, proto: str, method: str, body: dict, check: bool = True, caller="admin"):
    auth = ["-H", f"authorization: Bearer {TOKENS[caller]}"] if caller else []
    done = run(
        "go", "run", GRPCURL, "-plaintext", "-import-path", "Backend/proto",
        "-proto", f"voicecrm/v1/{proto}.proto", *auth, "-d", json.dumps(body),
        target, f"voicecrm.v1.{method}",
        check=check,
    )  # fmt: skip
    return json.loads(done.stdout or "{}") if check else done


def expect(ok: bool, what: str, got: object = "") -> None:
    if not ok:
        sys.exit(f"FAIL: {what}: {got}")
    print(f"ok    {what}")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def fetch(url: str):
    try:
        with urllib.request.build_opener(NoRedirect).open(url, timeout=20) as reply:
            return reply.status, reply.headers, reply.read().decode()
    except urllib.error.HTTPError as reply:
        return reply.code, reply.headers, reply.read().decode()


def post(url: str, body: dict):
    request = urllib.request.Request(
        url, data=json.dumps(body).encode(), headers={"Content-Type": "application/json"}
    )
    try:
        with urllib.request.urlopen(request, timeout=60) as reply:
            return reply.status, json.loads(reply.read() or "{}")
    except urllib.error.HTTPError as reply:
        return reply.code, reply.read().decode()


def eventually(what: str, check, seconds: int = 60):
    """Caches and the notifier's timers make some results arrive a little later."""
    deadline = time.time() + seconds
    while True:
        got = check()
        if got or time.time() > deadline:
            expect(bool(got), what, got)
            return got
        time.sleep(2)


def require_smoke_mode() -> None:
    for service, name, wanted in (
        ("ml-nlu", "FEEDBACK_BACKEND", "fake"),  # never send billed requests
        ("web-catalog", "CATALOG_API_URL", "http://catalog-api:8085"),
        ("web-catalog", "CALL_POOL_ENABLED", "true"),
    ):
        got = run("docker", "compose", "exec", "-T", service, "printenv", name, check=False)
        if got.stdout.strip() != wanted:
            sys.exit(f"FAIL: {service} needs {name}={wanted}. Run: make smoke-up")


def main() -> None:
    require_smoke_mode()
    catalog = f"http://{address('web-catalog', 3000)}"
    api = f"http://{address('catalog-api', 8085)}"
    calls_api = f"http://{address('orchestrator', 8082)}"
    crm, reviews = address("crm", 9083), address("reviews", 9084)
    owner_site = f"http://{address('web-vendor', 3000)}"
    check_web(catalog, owner_site)
    load_tokens()
    check_callers_are_limited(crm, reviews)
    expect(
        fetch(f"http://{address('crm', 8083)}/v1/owner/tickets")[0] == 401,
        "owner API refuses a request with no session",
    )

    # A shop made in the CRM reaches the public catalog and the website.
    admin = "CrmAdminService"
    name = f"Smoke Shop {int(time.time())}"
    vendor = grpc(crm, "crm", f"{admin}/CreateVendor", {"name": name, "default_lang": "en"})[
        "vendorId"
    ]
    branch = grpc(crm, "crm", f"{admin}/CreateBranch", {"vendor_id": vendor, "name": name})[
        "branchId"
    ]
    grpc(crm, "crm", f"{admin}/CreateFaq", {
        "vendor_id": vendor, "lang": "en",
        "questions": ["What is the price of a mixer?"], "answer": "The mixer is 2500 rupees.",
    })  # fmt: skip
    listing = grpc(crm, "crm", f"{admin}/SetBranchListing", {
        "vendor_id": vendor, "branch_id": branch, "listed": True, "locality": "Kochi",
        "region": "Kerala", "lat": 9.93, "lng": 76.26, "languages": ["ml", "en"],
    })  # fmt: skip
    slug, code = listing["slug"], listing["qrCode"]
    eventually("catalog API lists the new shop", lambda: fetch(f"{api}/v1/qr/{code}")[0] == 200)
    expect(name in fetch(f"{catalog}/en")[2], "website home page shows it")
    status, headers, _ = fetch(f"{catalog}/q/{code}")
    expect(
        status == 307 and headers.get("Location") == f"/en/s/{slug}/call",
        "its QR code opens its call page",
        (status, headers.get("Location")),
    )

    status, _, body = fetch(f"{catalog}/en/s/{slug}/call")
    expect(status == 200 and "<title>" in body, "call page has a title", status)

    # A pool number reserved through the website, then a call made as text.
    pool_number = f"+9199{int(time.time()) % 100_000_000:08d}"
    grpc(crm, "routing", "CallRoutingService/AddPoolNumbers", {"numbers": [pool_number]})
    status, reserved = post(f"{catalog}/api/reserve/{slug}", {})
    expect(status == 201, "call page reserves a pool number", (status, reserved))
    call = {
        "poolNumber": reserved["number"], "callerNumber": "+919800000001", "seconds": 60,
        "turns": [
            "What is the price of a mixer?",
            "My mixer is broken, this is urgent",
            "The staff were very helpful.",
        ],
    }  # fmt: skip
    status, result = post(f"{calls_api}/v1/sim/call", call)
    expect(status == 200 and result.get("routed"), "simulated call reaches the shop", result)
    expect("The mixer is 2500 rupees." in result["said"], "the FAQ is answered word for word")
    ticket = result["tickets"][0]
    expect(ticket["urgent"] and ticket["number"].isdigit(), "urgent complaint gets a ticket")
    expect(result["feedback"] == "counted", "the call's feedback counts", result["feedback"])
    _, again = post(f"{calls_api}/v1/sim/call", call)
    expect(again.get("routed") is False, "a second call on the ended link is rejected", again)

    def delivered(key: str) -> bool:
        logs = run("docker", "compose", "logs", "--no-color", "notifier").stdout
        return any("fake delivery" in line and key in line for line in logs.splitlines())

    eventually("urgent ticket reaches the sender", lambda: delivered(f"ticket:{ticket['id']}"))

    # Five callers on one past day publish a rating and earn a daily summary.
    day = datetime.now(IST).date() - timedelta(days=2)
    at = datetime(day.year, day.month, day.day, 12, tzinfo=IST)
    signal = {}
    for i, words in enumerate(CALLS):
        extracted = json.loads(
            run("docker", "compose", "exec", "-T", "-w", "/app", "ml-nlu",
                "python", "-c", EXTRACT, words).stdout
        )  # fmt: skip
        keep = ("opinions", "rating", "rating_confidence", "rated_by")
        signal = {k: extracted[k] for k in keep if k in extracted}
        signal |= {
            "call_id": f"{branch}-{i}", "branch_id": branch, "caller_hash": f"smoke-caller-{i}",
            "call_seconds": 60, "had_speech": True, "at_ms": int(at.timestamp() * 1000),
        }  # fmt: skip
        reply = grpc(
            reviews, "reviews", "ReviewsService/SubmitSignal", signal, caller="orchestrator"
        )
        expect(reply.get("counted") is True, f"call {i + 1} counts", reply)

    def published():
        shop = json.loads(fetch(f"{api}/v1/shops/{slug}")[2])
        return shop if shop.get("votes") == 6 and shop.get("rating") else None

    shop = eventually("six callers publish a rating in the catalog API", published)
    expect(
        f"{shop['rating']:.1f}" in fetch(f"{catalog}/en/s/{slug}")[2],
        "website shop page shows that rating",
        shop["rating"],
    )
    eventually(
        "daily summary reaches the sender",
        lambda: delivered(f"summary:{branch}:{day.isoformat()}"),
    )

    ghost = signal | {"call_id": f"ghost-{branch}", "branch_id": "no-such-branch"}
    refused = grpc(
        reviews, "reviews", "ReviewsService/SubmitSignal", ghost, check=False, caller="orchestrator"
    )
    expect(
        refused.returncode != 0 and "NotFound" in refused.stderr,
        "a call for an unknown shop is refused",
        refused.stdout or refused.stderr,
    )

    check_owner_site(owner_site, crm, vendor, name, ticket["number"])

    # Stop listing the demo shop, so repeated runs do not fill the website.
    grpc(crm, "crm", f"{admin}/SetBranchListing", {
        "vendor_id": vendor, "branch_id": branch, "listed": False, "locality": "Kochi",
        "lat": 9.93, "lng": 76.26,
    })  # fmt: skip
    print("smoke test passed")


def check_callers_are_limited(crm: str, reviews: str) -> None:
    body = {"name": "Intruder", "default_lang": "en"}
    for caller, code in ((None, "Unauthenticated"), ("catalog-api", "PermissionDenied")):
        got = grpc(crm, "crm", "CrmAdminService/CreateVendor", body, check=False, caller=caller)
        expect(
            got.returncode != 0 and code in got.stderr,
            f"admin call by {caller or 'nobody'} is refused",
            got.stderr or got.stdout,
        )
    for caller, code in ((None, "Unauthenticated"), ("catalog-api", "PermissionDenied")):
        got = grpc(
            reviews, "reviews", "ReviewsService/SubmitSignal", {}, check=False, caller=caller
        )
        expect(
            got.returncode != 0 and code in got.stderr,
            f"a vote from {caller or 'nobody'} is refused",
            got.stderr or got.stdout,
        )


def form(url: str, fields: dict, origin: str, cookie: str = ""):
    """Posts a form as a browser on origin would."""
    headers = {"Origin": origin, "Content-Type": "application/x-www-form-urlencoded"}
    if cookie:
        headers["Cookie"] = cookie
    request = urllib.request.Request(
        url, data=urllib.parse.urlencode(fields).encode(), headers=headers
    )
    try:
        with urllib.request.build_opener(NoRedirect).open(request, timeout=30) as reply:
            return reply.status, reply.headers
    except urllib.error.HTTPError as reply:
        return reply.code, reply.headers


def page(url: str, cookie: str) -> str:
    request = urllib.request.Request(url, headers={"Cookie": cookie} if cookie else {})
    with urllib.request.urlopen(request, timeout=30) as reply:
        return reply.read().decode()


def check_owner_site(site: str, crm: str, vendor: str, name: str, ticket: str) -> None:
    def owner(vendor_id: str, username: str) -> str:
        password = grpc(
            crm, "crm", "CrmAdminService/SetOwnerAccess",
            {"vendor_id": vendor_id, "username": username},
        )["password"]  # fmt: skip
        status, headers = form(
            f"{site}/api/login", {"username": username, "password": password}, site
        )
        cookie = headers.get("Set-Cookie", "")
        expect(
            status == 303 and all(a in cookie for a in ("HttpOnly", "SameSite=Strict", "Secure")),
            f"{username} signs in and gets a protected cookie",
            status,
        )
        return cookie.split(";")[0]

    expect("Sign in" in page(site, "") and name not in page(site, ""), "owner site asks to sign in")
    stamp = int(time.time())
    cookie = owner(vendor, f"smoke-a-{stamp}")
    home = page(site, cookie)
    expect(name in home and ticket in home, "the owner sees their shop and ticket")
    expect(
        f"ticket {ticket}." in home and "Feedback calls on" in home,
        "the inbox holds the urgent alert and the daily summary",
    )
    expect(
        "this is urgent" not in home and "9800000001" not in home,
        "nothing the caller said or their number is shown",
    )

    other = grpc(
        crm, "crm", "CrmAdminService/CreateVendor", {"name": f"Other {stamp}", "default_lang": "en"}
    )["vendorId"]
    theirs = page(site, owner(other, f"smoke-b-{stamp}"))
    expect(name not in theirs and ticket not in theirs, "another owner sees none of it")

    evil = "http://evil.example"
    close = {"number": ticket, "status": "closed"}
    expect(
        form(f"{site}/api/ticket", close, evil, cookie)[0] == 403,
        "a form from another site is refused",
    )
    form(f"{site}/api/ticket", close, site, cookie)
    expect(">Closed<" in page(site, cookie), "the owner closes the ticket")
    item = re.search(r'name="id" value="(\d+)"', page(site, cookie))
    expect(item is not None, "an unread item can be marked")
    # Count the forms: Next.js repeats visible text in its page data.

    def unread() -> int:
        return page(site, cookie).count('action="/api/heard"')

    before = unread()
    form(f"{site}/api/heard", {"id": item[1]}, site, cookie)
    expect(unread() == before - 1, "the item is marked as read", (before, unread()))
    form(f"{site}/api/logout", {}, site, cookie)
    expect(name not in page(site, cookie), "after sign-out the old cookie shows nothing")


def check_web(catalog: str, vendor: str) -> None:
    # The map's worker file is copied in at build time. The version is the locked one.
    lock = json.loads((ROOT / "WebFrontend/package-lock.json").read_text())
    version = lock["packages"]["node_modules/maplibre-gl"]["version"]
    status, headers, _ = fetch(f"{catalog}/maplibre/{version}/maplibre-gl-worker.mjs")
    expect(
        status == 200 and "javascript" in headers.get("Content-Type", ""),
        "map worker is served as a script",
        (status, headers.get("Content-Type")),
    )
    for name, url in (("public site", f"{catalog}/en"), ("owner site", f"{vendor}/")):
        status, headers, _ = fetch(url)
        wanted = (
            "Content-Security-Policy",
            "Strict-Transport-Security",
            "X-Frame-Options",
            "X-Content-Type-Options",
            "Referrer-Policy",
        )
        missing = [h for h in wanted if not headers.get(h)]
        expect(status == 200 and not missing, f"{name} sends security headers", missing or status)


if __name__ == "__main__":
    main()
