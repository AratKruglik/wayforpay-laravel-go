package wayforpay

import (
	"context"
	"regexp"
)

var toDatePattern = regexp.MustCompile(`^\d{2}\.\d{2}\.\d{4}\n?\z`)

// AddPartner registers a marketplace partner.
func AddPartner(ctx context.Context, partner Partner) (map[string]any, error) {
	p := from(ctx)
	if err := partner.Validate(); err != nil {
		return nil, err
	}
	data := arrayOf("merchantAccount", p.cfg.MerchantAccount)
	data.Merge(partner.fields())
	data.Set("merchantSignature", p.signer().forAddPartner(arrayOf(
		"merchantAccount", p.cfg.MerchantAccount,
		"partnerCode", partner.PartnerCode,
		"phone", partner.Phone,
		"email", partner.Email,
	)))
	return p.post(ctx, mmsURL+"addPartner.php", "MMS API", data)
}

// PartnerInfo returns a partner's details.
func PartnerInfo(ctx context.Context, partnerCode string) (map[string]any, error) {
	p := from(ctx)
	data := arrayOf("merchantAccount", p.cfg.MerchantAccount, "partnerCode", partnerCode)
	data.Set("merchantSignature", p.signer().forPartnerInfo(data))
	return p.post(ctx, mmsURL+"partnerInfo.php", "MMS API", data)
}

// UpdatePartner changes the non-empty fields of update.
func UpdatePartner(ctx context.Context, partnerCode string, update PartnerUpdate) (map[string]any, error) {
	p := from(ctx)
	data := update.fields()
	data.Merge(arrayOf("merchantAccount", p.cfg.MerchantAccount, "merchantAccountEdit", partnerCode))
	data.Set("merchantSignature", p.signer().forPartnerInfo(arrayOf(
		"merchantAccount", p.cfg.MerchantAccount,
		"partnerCode", partnerCode,
	)))
	return p.post(ctx, mmsURL+"updatePartner.php", "MMS API", data)
}

// AddMerchant registers a marketplace merchant.
func AddMerchant(ctx context.Context, merchant Merchant) (map[string]any, error) {
	p := from(ctx)
	if err := merchant.Validate(); err != nil {
		return nil, err
	}
	data := arrayOf("merchantAccount", p.cfg.MerchantAccount)
	data.Merge(merchant.fields())
	data.Set("merchantSignature", p.signer().forAddMerchant(arrayOf(
		"merchantAccount", p.cfg.MerchantAccount,
		"site", merchant.Site,
		"phone", merchant.Phone,
		"email", merchant.Email,
	)))
	return p.post(ctx, mmsURL+"addMerchant.php", "MMS API", data)
}

// MerchantInfo returns a merchant's details; WayForPay authenticates it by secretKey, unsigned.
func MerchantInfo(ctx context.Context, merchantAccount, secretKey string) (map[string]any, error) {
	p := from(ctx)
	return p.post(ctx, mmsURL+"merchantInfo.php", "MMS API", arrayOf(
		"merchantAccount", p.cfg.MerchantAccount,
		"merchantAccountInfo", merchantAccount,
		"secretKey", secretKey,
	))
}

// MerchantBalance returns the balance, as of toDate (dd.mm.yyyy) when it is not empty.
func MerchantBalance(ctx context.Context, toDate string) (map[string]any, error) {
	p := from(ctx)
	data := arrayOf("merchantAccount", p.cfg.MerchantAccount)
	data.Set("merchantSignature", p.signer().forMerchantBalance(data))
	if toDate != "" {
		if !toDatePattern.MatchString(toDate) {
			return nil, argumentf("toDate must be in dd.mm.yyyy format")
		}
		data.Set("toDate", toDate)
	}
	return p.post(ctx, mmsURL+"merchantBalance.php", "MMS API", data)
}
