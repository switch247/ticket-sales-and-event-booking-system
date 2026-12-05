import uuid
from unittest.mock import patch

from django.test import TestCase
from rest_framework.test import APIClient

from transactions.models import ChargeSession


class PaymentAggregatorTests(TestCase):
    def setUp(self):
        self.client = APIClient()

    def test_create_hosted_charge_and_idempotency(self):
        payload = {
            "booking_id": str(uuid.uuid4()),
            "booking_reference": "TF123456",
            "amount_minor": 150000,
            "currency": "ETB",
            "method": "online",
            "provider": "telebirr",
            "idempotency_key": "idem-hosted-1",
        }
        r1 = self.client.post("/v1/charges", payload, format="json")
        self.assertEqual(r1.status_code, 200)
        self.assertEqual(r1.data["status"], "pending")
        self.assertIn("/checkout/", r1.data["checkout_url"])

        r2 = self.client.post("/v1/charges", payload, format="json")
        self.assertEqual(r2.status_code, 200)
        self.assertEqual(r1.data["provider_reference"], r2.data["provider_reference"])
        self.assertEqual(ChargeSession.objects.count(), 1)

    def test_direct_simulated_decline(self):
        payload = {
            "booking_id": str(uuid.uuid4()),
            "booking_reference": "TF654321",
            "amount_minor": 5000,
            "currency": "USD",
            "method": "online",
            "provider": "card",
            "simulate_outcome": "declined",
        }
        r = self.client.post("/v1/charges", payload, format="json")
        self.assertEqual(r.status_code, 200)
        self.assertEqual(r.data["status"], "failed")
        self.assertEqual(r.data["failure_code"], "PAYMENT_DECLINED")

    @patch("transactions.views.send_webhook", return_value=True)
    def test_hosted_checkout_confirm_sends_webhook_and_redirects(self, mock_hook):
        booking_id = str(uuid.uuid4())
        r = self.client.post(
            "/v1/charges",
            {
                "booking_id": booking_id,
                "booking_reference": "TF888888",
                "amount_minor": 2500,
                "currency": "USD",
                "method": "online",
                "provider": "card",
            },
            format="json",
        )
        ref = r.data["provider_reference"]
        resp = self.client.post(f"/checkout/{ref}/confirm", {"action": "succeed"})
        self.assertEqual(resp.status_code, 302)
        self.assertIn("payment=returned", resp["Location"])
        mock_hook.assert_called_once()
        session = ChargeSession.objects.get(provider_ref=ref)
        self.assertEqual(session.status, ChargeSession.STATUS_SUCCEEDED)
