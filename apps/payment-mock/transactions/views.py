import uuid
from django.conf import settings
from django.http import HttpResponseRedirect
from django.shortcuts import get_object_or_404, render
from django.utils import timezone
from rest_framework import status
from rest_framework.decorators import api_view
from rest_framework.response import Response

from transactions.models import ChargeSession, Disbursement
from transactions.webhooks import send_webhook


def _check_api_key(request) -> bool:
    expected = settings.PAYMENT_GATEWAY_API_KEY
    if not expected:
        return True
    auth = request.headers.get("Authorization", "")
    return auth == f"Bearer {expected}"


def _charge_response(session: ChargeSession, checkout_url: str = "") -> dict:
    payload = {
        "status": session.status,
        "provider": session.provider,
        "provider_reference": session.provider_ref,
        "failure_code": session.failure_code,
        "failure_reason": session.failure_reason,
        "processed_at": session.updated_at.isoformat(),
    }
    if checkout_url:
        payload["checkout_url"] = checkout_url
    return payload


@api_view(["GET"])
def healthz(request):
    return Response({"status": "ok", "service": "ticketflow-payment-aggregator"})


@api_view(["POST"])
def create_charge(request):
    if not _check_api_key(request):
        return Response({"error": "unauthorized"}, status=status.HTTP_401_UNAUTHORIZED)

    data = request.data
    idem_key = (
        request.headers.get("Idempotency-Key")
        or data.get("idempotency_key")
        or None
    )
    if idem_key:
        existing = ChargeSession.objects.filter(idempotency_key=idem_key).first()
        if existing:
            checkout_url = (
                f"{settings.GATEWAY_PUBLIC_URL.rstrip('/')}/checkout/{existing.provider_ref}"
                if existing.status == ChargeSession.STATUS_PENDING
                else ""
            )
            return Response(_charge_response(existing, checkout_url), status=status.HTTP_200_OK)

    provider = str(data.get("provider") or "telebirr").lower()
    outcome = str(data.get("simulate_outcome") or "").lower().strip()
    payer_phone = str(data.get("payer_phone") or "")
    method = str(data.get("method") or "online").lower()
    ref = f"{provider}-{uuid.uuid4().hex[:12]}"

    # Cash POS or explicit direct outcomes settle immediately; hosted mode returns checkout_url.
    if method == "cash" or outcome in {"succeed", "declined", "insufficient_funds", "timeout", "network_error"}:
        session_status = ChargeSession.STATUS_SUCCEEDED
        failure_code = ""
        failure_reason = ""
        if outcome == "declined" or payer_phone.endswith("9999"):
            session_status = ChargeSession.STATUS_FAILED
            failure_code = "PAYMENT_DECLINED"
            failure_reason = f"{provider.upper()} declined the transaction"
        elif outcome == "insufficient_funds" or payer_phone.endswith("0000"):
            session_status = ChargeSession.STATUS_FAILED
            failure_code = "INSUFFICIENT_FUNDS"
            failure_reason = f"Insufficient balance in {provider.upper()} account"
        elif outcome == "timeout" or payer_phone.endswith("8888"):
            session_status = ChargeSession.STATUS_FAILED
            failure_code = "GATEWAY_TIMEOUT"
            failure_reason = f"{provider.upper()} timed out waiting for confirmation"
        elif outcome == "network_error":
            session_status = ChargeSession.STATUS_FAILED
            failure_code = "PROVIDER_UNAVAILABLE"
            failure_reason = f"{provider.upper()} gateway is temporarily unavailable"

        session = ChargeSession.objects.create(
            provider_ref=ref,
            booking_id=data["booking_id"],
            booking_reference=data.get("booking_reference", ""),
            amount_minor=int(data["amount_minor"]),
            currency=data.get("currency", "ETB"),
            method=method,
            provider=provider,
            payer_phone=payer_phone,
            idempotency_key=idem_key,
            status=session_status,
            failure_code=failure_code,
            failure_reason=failure_reason,
            return_url=data.get("return_url", ""),
        )
        return Response(_charge_response(session), status=status.HTTP_200_OK)

    # Hosted multi-step aggregator flow
    session = ChargeSession.objects.create(
        provider_ref=ref,
        booking_id=data["booking_id"],
        booking_reference=data.get("booking_reference", ""),
        amount_minor=int(data["amount_minor"]),
        currency=data.get("currency", "ETB"),
        method=method,
        provider=provider,
        payer_phone=payer_phone,
        idempotency_key=idem_key,
        status=ChargeSession.STATUS_PENDING,
        return_url=data.get("return_url", ""),
    )
    checkout_url = f"{settings.GATEWAY_PUBLIC_URL.rstrip('/')}/checkout/{session.provider_ref}"
    return Response(_charge_response(session, checkout_url), status=status.HTTP_200_OK)


@api_view(["POST"])
def create_disbursement(request):
    if not _check_api_key(request):
        return Response({"error": "unauthorized"}, status=status.HTTP_401_UNAUTHORIZED)

    data = request.data
    provider = str(data.get("provider") or "bank_transfer").lower()
    outcome = str(data.get("simulate_outcome") or "succeed").lower().strip()
    ref = f"payout-{uuid.uuid4().hex[:12]}"

    succeeded = outcome in {"", "succeed"}
    failure_reason = ""
    if outcome == "bank_timeout":
        failure_reason = "Simulated bank/wallet transfer timed out"
    elif outcome == "account_mismatch":
        failure_reason = "Destination account name mismatch reported by bank"
    elif not succeeded:
        failure_reason = "Simulated payout disbursement failed"

    disb = Disbursement.objects.create(
        provider_ref=ref,
        payout_request_id=data["payout_request_id"],
        amount_minor=int(data["amount_minor"]),
        currency=data.get("currency", "ETB"),
        provider=provider,
        succeeded=succeeded,
        failure_reason=failure_reason,
    )
    return Response(
        {
            "succeeded": disb.succeeded,
            "provider_reference": disb.provider_ref,
            "failure_reason": disb.failure_reason,
            "processed_at": timezone.now().isoformat(),
        },
        status=status.HTTP_200_OK,
    )


def hosted_checkout(request, provider_ref: str):
    session = get_object_or_404(ChargeSession, provider_ref=provider_ref)
    amount_major = f"{session.amount_minor / 100:,.2f}"
    return render(
        request,
        "transactions/checkout.html",
        {
            "session": session,
            "amount_major": amount_major,
        },
    )


def confirm_hosted_checkout(request, provider_ref: str):
    if request.method != "POST":
        return HttpResponseRedirect(f"/checkout/{provider_ref}")

    session = get_object_or_404(ChargeSession, provider_ref=provider_ref)
    action = request.POST.get("action", "succeed")

    if action == "succeed":
        session.status = ChargeSession.STATUS_SUCCEEDED
        session.failure_code = ""
        session.failure_reason = ""
    elif action == "insufficient_funds":
        session.status = ChargeSession.STATUS_FAILED
        session.failure_code = "INSUFFICIENT_FUNDS"
        session.failure_reason = f"Insufficient balance in {session.provider.upper()} account"
    else:
        session.status = ChargeSession.STATUS_FAILED
        session.failure_code = "PAYMENT_DECLINED"
        session.failure_reason = f"{session.provider.upper()} authorization cancelled or declined"

    session.save()

    send_webhook(
        "/api/v1/webhooks/payments",
        {
            "booking_id": str(session.booking_id),
            "provider_reference": session.provider_ref,
            "provider": session.provider,
            "status": session.status,
            "failure_code": session.failure_code,
            "failure_reason": session.failure_reason,
            "processed_at": timezone.now().isoformat(),
        },
    )

    redirect_target = session.return_url or (
        f"{settings.FRONTEND_URL.rstrip('/')}/bookings/{session.booking_id}"
    )
    sep = "&" if "?" in redirect_target else "?"
    return HttpResponseRedirect(f"{redirect_target}{sep}payment=returned&status={session.status}")
