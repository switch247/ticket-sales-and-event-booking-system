import hashlib
import hmac
import json
import logging

import requests
from django.conf import settings

logger = logging.getLogger(__name__)


def sign_payload(raw_body: bytes) -> str:
    secret = settings.PAYMENT_WEBHOOK_SECRET.encode("utf-8")
    digest = hmac.new(secret, raw_body, hashlib.sha256).hexdigest()
    return f"sha256={digest}"


def send_webhook(path: str, payload: dict) -> bool:
    url = f"{settings.TICKETFLOW_API_URL.rstrip('/')}{path}"
    raw_body = json.dumps(payload, separators=(",", ":")).encode("utf-8")
    headers = {
        "Content-Type": "application/json",
        "X-TicketFlow-Signature": sign_payload(raw_body),
    }
    try:
        resp = requests.post(url, data=raw_body, headers=headers, timeout=5)
        return 200 <= resp.status_code < 300
    except requests.RequestException as exc:
        logger.warning("Failed to deliver webhook to %s: %s", url, exc)
        return False
