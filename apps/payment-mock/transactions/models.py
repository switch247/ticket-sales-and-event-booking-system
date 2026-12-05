import uuid
from django.db import models


class ChargeSession(models.Model):
    STATUS_PENDING = "pending"
    STATUS_SUCCEEDED = "succeeded"
    STATUS_FAILED = "failed"

    id = models.UUIDField(primary_key=True, default=uuid.uuid4, editable=False)
    provider_ref = models.CharField(max_length=120, unique=True)
    booking_id = models.UUIDField()
    booking_reference = models.CharField(max_length=64)
    amount_minor = models.BigIntegerField()
    currency = models.CharField(max_length=8, default="ETB")
    method = models.CharField(max_length=16, default="online")
    provider = models.CharField(max_length=32)
    payer_phone = models.CharField(max_length=40, blank=True, default="")
    idempotency_key = models.CharField(max_length=160, blank=True, null=True, unique=True)
    status = models.CharField(max_length=24, default=STATUS_PENDING)
    failure_code = models.CharField(max_length=64, blank=True, default="")
    failure_reason = models.TextField(blank=True, default="")
    return_url = models.URLField(max_length=500, blank=True, default="")
    created_at = models.DateTimeField(auto_now_add=True)
    updated_at = models.DateTimeField(auto_now=True)

    class Meta:
        ordering = ["-created_at"]


class Disbursement(models.Model):
    id = models.UUIDField(primary_key=True, default=uuid.uuid4, editable=False)
    provider_ref = models.CharField(max_length=120, unique=True)
    payout_request_id = models.UUIDField()
    amount_minor = models.BigIntegerField()
    currency = models.CharField(max_length=8, default="ETB")
    provider = models.CharField(max_length=32, default="bank_transfer")
    succeeded = models.BooleanField(default=True)
    failure_reason = models.TextField(blank=True, default="")
    created_at = models.DateTimeField(auto_now_add=True)
