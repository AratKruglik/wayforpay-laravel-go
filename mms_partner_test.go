package wayforpay_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func testPartner() wayforpay.Partner {
	return wayforpay.Partner{PartnerCode: "partner_001", Site: "https://partner.com", Phone: "+380501234567", Email: "partner@example.com"}
}

func TestAddPartnerSendsCorrectRequest(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, httpclienttest.JSON(map[string]any{
		"reason":          "Ok",
		"reasonCode":      1100,
		"merchantAccount": "partner_001",
		"secretKey":       "generated_secret_key",
	}))

	response, err := wayforpay.AddPartner(client.Context(), testPartner())
	if err != nil {
		t.Fatal(err)
	}

	if response["reasonCode"] != int64(1100) || response["merchantAccount"] != "partner_001" || response["secretKey"] != "generated_secret_key" {
		t.Fatalf("response = %#v", response)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return strings.Contains(r.URL, "addPartner.php") &&
			at(body, "merchantAccount") == "test_merch_n1" &&
			at(body, "partnerCode") == "partner_001" &&
			at(body, "phone") == "+380501234567" &&
			at(body, "email") == "partner@example.com" &&
			at(body, "site") == "https://partner.com" &&
			isSet(body, "merchantSignature")
	})
}

func TestAddPartnerSendsCompensationCardData(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, okMMSResponse())
	partner := testPartner()
	partner.CompensationCard = &wayforpay.CompensationCard{Number: "4111111111111111", ExpMonth: "12", ExpYear: "25", CVV: "123", Holder: "John Doe"}

	if _, err := wayforpay.AddPartner(client.Context(), partner); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "compensationCardNumber") == "4111111111111111" &&
			at(body, "compensationCardExpMonth") == "12" &&
			at(body, "compensationCardExpYear") == "25" &&
			at(body, "compensationCardCvv") == "123" &&
			at(body, "compensationCardHolder") == "John Doe"
	})
}

func TestAddPartnerSendsCompensationAccountData(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, okMMSResponse())
	partner := testPartner()
	partner.CompensationAccount = &wayforpay.CompensationAccount{IBAN: "UA213223130000026007233566001", OKPO: "12345678", Name: "Test Company", MFO: "305299"}

	if _, err := wayforpay.AddPartner(client.Context(), partner); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "compensationAccountIban") == "UA213223130000026007233566001" &&
			at(body, "compensationAccountOkpo") == "12345678" &&
			at(body, "compensationAccountName") == "Test Company" &&
			at(body, "compensationAccountMfo") == "305299"
	})
}

func TestPartnerInfoSendsCorrectRequestAndReturnsPartnerData(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, httpclienttest.JSON(map[string]any{
		"reason":          "Ok",
		"reasonCode":      1100,
		"merchantAccount": "partner_001",
		"partnerCode":     "partner_001",
		"partnerStatus":   "Active",
		"site":            "https://partner.com",
		"phone":           "+380501234567",
		"email":           "partner@example.com",
	}))

	response, err := wayforpay.PartnerInfo(client.Context(), "partner_001")
	if err != nil {
		t.Fatal(err)
	}

	if response["partnerStatus"] != "Active" || response["partnerCode"] != "partner_001" {
		t.Fatalf("response = %#v", response)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return strings.Contains(r.URL, "partnerInfo.php") &&
			at(body, "merchantAccount") == "test_merch_n1" &&
			at(body, "partnerCode") == "partner_001" &&
			isSet(body, "merchantSignature")
	})
}

func TestUpdatePartnerMapsPartnerCodeToMerchantAccountEdit(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, httpclienttest.JSON(map[string]any{
		"merchantAccount": "partner_001",
		"reason":          "update",
		"reasonCode":      1100,
	}))

	response, err := wayforpay.UpdatePartner(client.Context(), "partner_001", wayforpay.PartnerUpdate{Phone: "+380509999999", Email: "new@example.com"})
	if err != nil {
		t.Fatal(err)
	}

	if response["reason"] != "update" || response["reasonCode"] != int64(1100) {
		t.Fatalf("response = %#v", response)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return strings.Contains(r.URL, "updatePartner.php") &&
			at(body, "merchantAccount") == "test_merch_n1" &&
			at(body, "merchantAccountEdit") == "partner_001" &&
			at(body, "phone") == "+380509999999" &&
			at(body, "email") == "new@example.com" &&
			isSet(body, "merchantSignature") &&
			!isSet(body, "partnerCode")
	})
}

func TestMMSServiceReturnsErrorOnAPIError(t *testing.T) {
	client, _ := fakeServer(t, nil, mmsPattern, httpclienttest.JSON(map[string]any{
		"reason":     "Signature mismatch",
		"reasonCode": 1124,
	}))

	_, err := wayforpay.PartnerInfo(client.Context(), "partner_001")

	assertAPIError(t, err, "Signature mismatch")
}

func TestMMSServiceReturnsErrorOnHTTPFailure(t *testing.T) {
	client, _ := fakeServer(t, nil, mmsPattern, httpclienttest.Text("Server Error").WithStatus(500))

	_, err := wayforpay.PartnerInfo(client.Context(), "partner_001")

	assertAPIError(t, err, "MMS API request failed")
}

func TestAddPartnerSendsCompensationCardToken(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, okMMSResponse())
	partner := testPartner()
	partner.CompensationCardToken = "tok_abc123"

	if _, err := wayforpay.AddPartner(client.Context(), partner); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return at(sentBody(r), "compensationCardToken") == "tok_abc123"
	})
}
