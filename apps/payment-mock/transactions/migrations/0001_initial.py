import uuid
from django.db import migrations, models


class Migration(migrations.Migration):
    initial = True

    dependencies = []

    operations = [
        migrations.CreateModel(
            name="ChargeSession",
            fields=[
                ("id", models.UUIDField(default=uuid.uuid4, editable=False, primary_key=True, serialize=False)),
                ("provider_ref", models.CharField(max_length=120, unique=True)),
                ("booking_id", models.UUIDField()),
                ("booking_reference", models.CharField(max_length=64)),
                ("amount_minor", models.BigIntegerField()),
                ("currency", models.CharField(default="ETB", max_length=8)),
                ("method", models.CharField(default="online", max_length=16)),
                ("provider", models.CharField(max_length=32)),
                ("payer_phone", models.CharField(blank=True, default="", max_length=40)),
                ("idempotency_key", models.CharField(blank=True, max_length=160, null=True, unique=True)),
                ("status", models.CharField(default="pending", max_length=24)),
                ("failure_code", models.CharField(blank=True, default="", max_length=64)),
                ("failure_reason", models.TextField(blank=True, default="")),
                ("return_url", models.URLField(blank=True, default="", max_length=500)),
                ("created_at", models.DateTimeField(auto_now_add=True)),
                ("updated_at", models.DateTimeField(auto_now=True)),
            ],
            options={"ordering": ["-created_at"]},
        ),
        migrations.CreateModel(
            name="Disbursement",
            fields=[
                ("id", models.UUIDField(default=uuid.uuid4, editable=False, primary_key=True, serialize=False)),
                ("provider_ref", models.CharField(max_length=120, unique=True)),
                ("payout_request_id", models.UUIDField()),
                ("amount_minor", models.BigIntegerField()),
                ("currency", models.CharField(default="ETB", max_length=8)),
                ("provider", models.CharField(default="bank_transfer", max_length=32)),
                ("succeeded", models.BooleanField(default=True)),
                ("failure_reason", models.TextField(blank=True, default="")),
                ("created_at", models.DateTimeField(auto_now_add=True)),
            ],
        ),
    ]
