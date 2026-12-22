// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package lithic_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/lithic-com/lithic-go"
	"github.com/lithic-com/lithic-go/internal/testutil"
	"github.com/lithic-com/lithic-go/option"
	"github.com/lithic-com/lithic-go/shared"
)

func TestCardNewWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.New(context.TODO(), lithic.CardNewParams{
		Type:             lithic.F(lithic.CardNewParamsTypeVirtual),
		AccountToken:     lithic.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		BulkOrderToken:   lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		CardProgramToken: lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		Carrier: lithic.F(shared.CarrierParam{
			QrCodeURL: lithic.F("qr_code_url"),
		}),
		DigitalCardArtToken:     lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		ExpMonth:                lithic.F("06"),
		ExpYear:                 lithic.F("2027"),
		Memo:                    lithic.F("New Card"),
		Pin:                     lithic.F("pin"),
		ProductID:               lithic.F("1"),
		ReplacementAccountToken: lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		ReplacementComment:      lithic.F("replacement_comment"),
		ReplacementFor:          lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		ReplacementSubstatus:    lithic.F(lithic.CardNewParamsReplacementSubstatusLost),
		ShippingAddress: lithic.F(shared.ShippingAddressParam{
			Address1:    lithic.F("5 Broad Street"),
			City:        lithic.F("NEW YORK"),
			Country:     lithic.F("USA"),
			FirstName:   lithic.F("Michael"),
			LastName:    lithic.F("Bluth"),
			PostalCode:  lithic.F("10001-1809"),
			State:       lithic.F("NY"),
			Address2:    lithic.F("Unit 25A"),
			Email:       lithic.F("johnny@appleseed.com"),
			Line2Text:   lithic.F("The Bluth Company"),
			PhoneNumber: lithic.F("+15555555555"),
		}),
		ShippingMethod:     lithic.F(lithic.CardNewParamsShippingMethod2Day),
		SpendLimit:         lithic.F(int64(1000)),
		SpendLimitDuration: lithic.F(lithic.SpendLimitDurationTransaction),
		State:              lithic.F(lithic.CardNewParamsStateOpen),
		Tags: lithic.F(map[string]string{
			"risk-level": "high",
		}),
	})
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardGet(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.Get(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardUpdateWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.Update(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		lithic.CardUpdateParams{
			Comment:             lithic.F("comment"),
			DigitalCardArtToken: lithic.F("00000000-0000-0000-1000-000000000000"),
			Memo:                lithic.F("Updated Name"),
			NetworkProgramToken: lithic.F("00000000-0000-0000-1000-000000000000"),
			Pin:                 lithic.F("pin"),
			PinStatus:           lithic.F(lithic.CardUpdateParamsPinStatusOk),
			SpendLimit:          lithic.F(int64(100)),
			SpendLimitDuration:  lithic.F(lithic.SpendLimitDurationForever),
			State:               lithic.F(lithic.CardUpdateParamsStateOpen),
			Substatus:           lithic.F(lithic.CardUpdateParamsSubstatusLost),
			Tags: lithic.F(map[string]string{
				"risk-level": "high",
			}),
		},
	)
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardListWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.List(context.TODO(), lithic.CardListParams{
		AccountToken:  lithic.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		Begin:         lithic.F(time.Now()),
		End:           lithic.F(time.Now()),
		EndingBefore:  lithic.F("ending_before"),
		Memo:          lithic.F("memo"),
		PageSize:      lithic.F(int64(1)),
		StartingAfter: lithic.F("starting_after"),
		State:         lithic.F(lithic.CardListParamsStateClosed),
	})
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardConvertPhysicalWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.ConvertPhysical(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		lithic.CardConvertPhysicalParams{
			ShippingAddress: lithic.F(shared.ShippingAddressParam{
				Address1:    lithic.F("5 Broad Street"),
				City:        lithic.F("NEW YORK"),
				Country:     lithic.F("USA"),
				FirstName:   lithic.F("Janet"),
				LastName:    lithic.F("Yellen"),
				PostalCode:  lithic.F("10001"),
				State:       lithic.F("NY"),
				Address2:    lithic.F("Unit 5A"),
				Email:       lithic.F("johnny@appleseed.com"),
				Line2Text:   lithic.F("The Bluth Company"),
				PhoneNumber: lithic.F("+15555555555"),
			}),
			Carrier: lithic.F(shared.CarrierParam{
				QrCodeURL: lithic.F("https://lithic.com/activate-card/1"),
			}),
			ProductID:      lithic.F("100"),
			ShippingMethod: lithic.F(lithic.CardConvertPhysicalParamsShippingMethodStandard),
		},
	)
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardNewWithPanWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.NewWithPan(context.TODO(), lithic.CardNewWithPanParams{
		Type:             lithic.F(lithic.CardNewWithPanParamsTypeMerchantLocked),
		Include:          lithic.F([]lithic.CardNewWithPanParamsInclude{lithic.CardNewWithPanParamsIncludeCvv}),
		AccountToken:     lithic.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		BulkOrderToken:   lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		CardProgramToken: lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		Carrier: lithic.F(shared.CarrierParam{
			QrCodeURL: lithic.F("qr_code_url"),
		}),
		DigitalCardArtToken:     lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		ExpMonth:                lithic.F("06"),
		ExpYear:                 lithic.F("2027"),
		Memo:                    lithic.F("New Card"),
		Pin:                     lithic.F("pin"),
		ProductID:               lithic.F("1"),
		ReplacementAccountToken: lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		ReplacementComment:      lithic.F("replacement_comment"),
		ReplacementFor:          lithic.F("5e9483eb-8103-4e16-9794-2106111b2eca"),
		ReplacementSubstatus:    lithic.F(lithic.CardNewWithPanParamsReplacementSubstatusLost),
		ShippingAddress: lithic.F(shared.ShippingAddressParam{
			Address1:    lithic.F("5 Broad Street"),
			City:        lithic.F("NEW YORK"),
			Country:     lithic.F("USA"),
			FirstName:   lithic.F("Michael"),
			LastName:    lithic.F("Bluth"),
			PostalCode:  lithic.F("10001-1809"),
			State:       lithic.F("NY"),
			Address2:    lithic.F("Unit 25A"),
			Email:       lithic.F("johnny@appleseed.com"),
			Line2Text:   lithic.F("The Bluth Company"),
			PhoneNumber: lithic.F("+15555555555"),
		}),
		ShippingMethod:     lithic.F(lithic.CardNewWithPanParamsShippingMethod2Day),
		SpendLimit:         lithic.F(int64(0)),
		SpendLimitDuration: lithic.F(lithic.SpendLimitDurationAnnually),
		State:              lithic.F(lithic.CardNewWithPanParamsStateOpen),
		Tags: lithic.F(map[string]string{
			"risk-level": "high",
		}),
	})
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardEmbed(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.Embed(context.TODO(), lithic.CardEmbedParams{
		EmbedRequest: lithic.F("embed_request"),
		Hmac:         lithic.F("hmac"),
	})
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardGetEmbedHTMLWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.GetEmbedHTML(context.TODO(), lithic.CardGetEmbedHTMLParams{
		Token:        lithic.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		Css:          lithic.F("string"),
		Expiration:   lithic.F(time.Now()),
		TargetOrigin: lithic.F("string"),
	})
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardGetEmbedURL_URLConstruction(t *testing.T) {
	// Use fixed inputs to verify URL construction and signature
	client := lithic.NewClient(
		option.WithBaseURL("https://sandbox.lithic.com"),
		option.WithAPIKey("test-api-key-12345"),
	)

	expiration, err := time.Parse(time.RFC3339, "2025-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("failed to parse expiration: %s", err.Error())
	}

	url, err := client.Cards.GetEmbedURL(context.TODO(), lithic.CardGetEmbedURLParams{
		Token:        lithic.F("test-card-token-abc123"),
		Css:          lithic.F("https://example.com/style.css"),
		Expiration:   lithic.F(expiration),
		TargetOrigin: lithic.F("https://example.com"),
	})
	if err != nil {
		t.Fatalf("err should be nil: %s", err.Error())
	}

	// Verify URL structure
	if url.Scheme != "https" {
		t.Errorf("expected scheme 'https', got '%s'", url.Scheme)
	}
	if url.Host != "sandbox.lithic.com" {
		t.Errorf("expected host 'sandbox.lithic.com', got '%s'", url.Host)
	}
	if url.Path != "/v1/embed/card" {
		t.Errorf("expected path '/v1/embed/card', got '%s'", url.Path)
	}

	// Verify query params exist
	query := url.Query()
	if query.Get("embed_request") == "" {
		t.Error("expected 'embed_request' query param to be present")
	}
	if query.Get("hmac") == "" {
		t.Error("expected 'hmac' query param to be present")
	}

	// Verify exact values to prevent signature regressions
	expectedEmbedRequest := "eyJjc3MiOiJodHRwczovL2V4YW1wbGUuY29tL3N0eWxlLmNzcyIsImV4cGlyYXRpb24iOiIyMDI1LTAxLTAxVDAwOjAwOjAwWiIsInRhcmdldF9vcmlnaW4iOiJodHRwczovL2V4YW1wbGUuY29tIiwidG9rZW4iOiJ0ZXN0LWNhcmQtdG9rZW4tYWJjMTIzIn0="
	expectedHmac := "tHf1AsLDIO7gHDA+N/3d5RT446tSmorVbjELGXF/UKQ="

	if query.Get("embed_request") != expectedEmbedRequest {
		t.Errorf("embed_request mismatch:\n  got:  %s\n  want: %s", query.Get("embed_request"), expectedEmbedRequest)
	}
	if query.Get("hmac") != expectedHmac {
		t.Errorf("hmac mismatch:\n  got:  %s\n  want: %s", query.Get("hmac"), expectedHmac)
	}
}

func TestCardProvisionWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.Provision(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		lithic.CardProvisionParams{
			Certificate:           lithic.F("U3RhaW5sZXNzIHJvY2tz"),
			ClientDeviceID:        lithic.F("d3538acf-e5df-4446-8ce6-588fa4472ac1"),
			ClientWalletAccountID: lithic.F("d3538acf-e5df-4446-8ce6-588fa4472ac1"),
			DigitalWallet:         lithic.F(lithic.CardProvisionParamsDigitalWalletGooglePay),
			Nonce:                 lithic.F("U3RhaW5sZXNzIHJvY2tz"),
			NonceSignature:        lithic.F("U3RhaW5sZXNzIHJvY2tz"),
		},
	)
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardReassignAccount(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.ReassignAccount(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		lithic.CardReassignAccountParams{
			NewAccountToken: lithic.F("82d7c408-2bbb-4f63-889a-8a2a2b1601af"),
		},
	)
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardReissueWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.Reissue(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		lithic.CardReissueParams{
			Carrier: lithic.F(shared.CarrierParam{
				QrCodeURL: lithic.F("https://lithic.com/activate-card/1"),
			}),
			ProductID: lithic.F("100"),
			ShippingAddress: lithic.F(shared.ShippingAddressParam{
				Address1:    lithic.F("5 Broad Street"),
				City:        lithic.F("NEW YORK"),
				Country:     lithic.F("USA"),
				FirstName:   lithic.F("Janet"),
				LastName:    lithic.F("Yellen"),
				PostalCode:  lithic.F("10001"),
				State:       lithic.F("NY"),
				Address2:    lithic.F("Unit 5A"),
				Email:       lithic.F("johnny@appleseed.com"),
				Line2Text:   lithic.F("The Bluth Company"),
				PhoneNumber: lithic.F("+15555555555"),
			}),
			ShippingMethod: lithic.F(lithic.CardReissueParamsShippingMethodStandard),
		},
	)
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardRenewWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.Renew(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		lithic.CardRenewParams{
			ShippingAddress: lithic.F(shared.ShippingAddressParam{
				Address1:    lithic.F("5 Broad Street"),
				City:        lithic.F("NEW YORK"),
				Country:     lithic.F("USA"),
				FirstName:   lithic.F("Janet"),
				LastName:    lithic.F("Yellen"),
				PostalCode:  lithic.F("10001"),
				State:       lithic.F("NY"),
				Address2:    lithic.F("Unit 5A"),
				Email:       lithic.F("johnny@appleseed.com"),
				Line2Text:   lithic.F("The Bluth Company"),
				PhoneNumber: lithic.F("+15555555555"),
			}),
			Carrier: lithic.F(shared.CarrierParam{
				QrCodeURL: lithic.F("https://lithic.com/activate-card/1"),
			}),
			ExpMonth:       lithic.F("06"),
			ExpYear:        lithic.F("2027"),
			ProductID:      lithic.F("100"),
			ShippingMethod: lithic.F(lithic.CardRenewParamsShippingMethodStandard),
		},
	)
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardGetSignals(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.GetSignals(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardGetSpendLimits(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.GetSpendLimits(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardGetWithPanWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.GetWithPan(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		lithic.CardGetWithPanParams{
			Include: lithic.F([]lithic.CardGetWithPanParamsInclude{lithic.CardGetWithPanParamsIncludeCvv}),
		},
	)
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardSearchByPan(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.SearchByPan(context.TODO(), lithic.CardSearchByPanParams{
		Pan: lithic.F("4111111289144142"),
	})
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestCardWebProvisionWithOptionalParams(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := lithic.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My Lithic API Key"),
	)
	_, err := client.Cards.WebProvision(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		lithic.CardWebProvisionParams{
			ClientDeviceID:        lithic.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			ClientWalletAccountID: lithic.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			DigitalWallet:         lithic.F(lithic.CardWebProvisionParamsDigitalWalletApplePay),
			ServerSessionID:       lithic.F("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		},
	)
	if err != nil {
		var apierr *lithic.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
