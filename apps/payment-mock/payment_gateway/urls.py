from django.urls import path

from transactions import views

urlpatterns = [
    path("healthz", views.healthz, name="healthz"),
    path("v1/charges", views.create_charge, name="create-charge"),
    path("v1/disbursements", views.create_disbursement, name="create-disbursement"),
    path("checkout/<str:provider_ref>", views.hosted_checkout, name="hosted-checkout"),
    path(
        "checkout/<str:provider_ref>/confirm",
        views.confirm_hosted_checkout,
        name="confirm-hosted-checkout",
    ),
]
