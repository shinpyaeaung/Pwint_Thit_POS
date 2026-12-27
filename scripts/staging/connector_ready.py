"""Require a healthy foreground cloudflared connector before public probes."""
import json
import sys
import time
import urllib.error
import urllib.request


URL = "http://127.0.0.1:20241/ready"


def main() -> None:
    deadline = time.monotonic() + 45
    last = "unavailable"
    while time.monotonic() < deadline:
        try:
            with urllib.request.urlopen(URL, timeout=3) as response:
                last = response.read().decode()
            payload = json.loads(last)
            if payload.get("status") == 200 and int(payload.get("readyConnections", 0)) >= 4:
                print(json.dumps({
                    "status": payload["status"],
                    "readyConnections": payload["readyConnections"],
                    "connectorId": payload.get("connectorId"),
                }, sort_keys=True))
                return
        except (OSError, ValueError, urllib.error.URLError) as error:
            last = str(error)
        time.sleep(1)
    raise SystemExit(f"connector readiness failed: {last}")


if __name__ == "__main__":
    main()
