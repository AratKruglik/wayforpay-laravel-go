package wayforpay_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"

	wayforpay "github.com/AratKruglik/wayforpay-laravel-go"
)

func testMerchant() wayforpay.Merchant {
	return wayforpay.Merchant{Site: "https://shop.com", Phone: "+380501234567", Email: "shop@example.com"}
}

func TestAddMerchantSendsCorrectRequest(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, httpclienttest.JSON(map[string]any{
		"reason":          "Ok",
		"reasonCode":      1100,
		"merchantAccount": "new_shop_account",
		"secretKey":       "new_shop_secret",
	}))
	merchant := testMerchant()
	merchant.Description = "My shop"

	response, err := wayforpay.AddMerchant(client.Context(), merchant)
	if err != nil {
		t.Fatal(err)
	}

	if response["merchantAccount"] != "new_shop_account" || response["secretKey"] != "new_shop_secret" || response["reasonCode"] != int64(1100) {
		t.Fatalf("response = %#v", response)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return strings.Contains(r.URL, "addMerchant.php") &&
			at(body, "merchantAccount") == "test_merch_n1" &&
			at(body, "site") == "https://shop.com" &&
			at(body, "phone") == "+380501234567" &&
			at(body, "email") == "shop@example.com" &&
			at(body, "description") == "My shop" &&
			isSet(body, "merchantSignature")
	})
}

func TestAddMerchantSendsCompensationCardToken(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, okMMSResponse())
	merchant := testMerchant()
	merchant.CompensationCardToken = "tok_abc123"

	if _, err := wayforpay.AddMerchant(client.Context(), merchant); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return at(sentBody(r), "compensationCardToken") == "tok_abc123"
	})
}

func TestMerchantInfoSendsSecretKeyDirectlyWithoutHMAC(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, httpclienttest.JSON(map[string]any{
		"reason":          "Ok",
		"reasonCode":      1100,
		"merchantAccount": "sub_merchant_001",
		"site":            "https://sub-shop.com",
		"status":          "Active",
	}))

	response, err := wayforpay.MerchantInfo(client.Context(), "sub_merchant_001", "sub_merchant_secret_key")
	if err != nil {
		t.Fatal(err)
	}

	if response["merchantAccount"] != "sub_merchant_001" || response["status"] != "Active" {
		t.Fatalf("response = %#v", response)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return strings.Contains(r.URL, "merchantInfo.php") &&
			at(body, "merchantAccount") == "test_merch_n1" &&
			at(body, "merchantAccountInfo") == "sub_merchant_001" &&
			at(body, "secretKey") == "sub_merchant_secret_key" &&
			!isSet(body, "merchantSignature")
	})
}

func TestMerchantBalanceSendsCorrectRequest(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, httpclienttest.JSON(map[string]any{
		"reason":          "Ok",
		"reasonCode":      1100,
		"merchantAccount": "test_merch_n1",
		"balance_UAH":     15000.50,
	}))

	response, err := wayforpay.MerchantBalance(client.Context(), "")
	if err != nil {
		t.Fatal(err)
	}

	if response["balance_UAH"] != 15000.50 || response["reasonCode"] != int64(1100) {
		t.Fatalf("response = %#v", response)
	}
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return strings.Contains(r.URL, "merchantBalance.php") &&
			at(body, "merchantAccount") == "test_merch_n1" &&
			isSet(body, "merchantSignature") &&
			!isSet(body, "toDate")
	})
}

func TestMerchantBalanceSendsToDateWhenProvided(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, httpclienttest.JSON(map[string]any{
		"reasonCode":  1100,
		"balance_UAH": 10000.00,
	}))

	if _, err := wayforpay.MerchantBalance(client.Context(), "05.04.2018"); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return at(sentBody(r), "toDate") == "05.04.2018"
	})
}

func TestAddMerchantWithCompensationAccount(t *testing.T) {
	client, fake := fakeServer(t, nil, mmsPattern, okMMSResponse())
	merchant := testMerchant()
	merchant.CompensationAccount = &wayforpay.CompensationAccount{IBAN: "UA213223130000026007233566001", OKPO: "12345678", Name: "Test Company"}

	if _, err := wayforpay.AddMerchant(client.Context(), merchant); err != nil {
		t.Fatal(err)
	}

	fake.AssertSent(func(r *httpclienttest.Request) bool {
		body := sentBody(r)
		return at(body, "compensationAccountIban") == "UA213223130000026007233566001" &&
			at(body, "compensationAccountOkpo") == "12345678" &&
			at(body, "compensationAccountName") == "Test Company"
	})
}
