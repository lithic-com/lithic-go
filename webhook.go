// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package lithic

import (
	"errors"
	"net/http"
	"reflect"
	"slices"
	"time"

	"github.com/lithic-com/lithic-go/internal/apijson"
	"github.com/lithic-com/lithic-go/internal/requestconfig"
	"github.com/lithic-com/lithic-go/option"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/tidwall/gjson"
)

// WebhookService contains methods and other services that help with interacting
// with the lithic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWebhookService] method instead.
type WebhookService struct {
	Options []option.RequestOption
}

// NewWebhookService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewWebhookService(opts ...option.RequestOption) (r *WebhookService) {
	r = &WebhookService{}
	r.Options = opts
	return
}

// Validates whether or not the webhook payload was sent by Lithic.
//
// An error will be raised if the webhook payload was not sent by Lithic.
func (r *WebhookService) VerifySignature(payload []byte, headers http.Header, secret string, now time.Time) (err error) {
	wh, err := standardwebhooks.NewWebhook(secret)
	if err != nil {
		return err
	}
	return wh.Verify(payload, headers)
}

func (r *WebhookService) Parse(payload []byte, headers http.Header, opts ...option.RequestOption) (*ParsedWebhookEvent, error) {
	opts = slices.Concat(r.Options, opts)
	cfg, err := requestconfig.PreRequestOptions(opts...)
	if err != nil {
		return nil, err
	}
	secret := cfg.WebhookSecret
	if secret == "" {
		return nil, errors.New("The WebhookSecret option must be set in order to verify webhook headers")
	}
	err = r.VerifySignature(payload, headers, secret, time.Now())
	if err != nil {
		return nil, err
	}
	res := &ParsedWebhookEvent{}
	err = res.UnmarshalJSON(payload)
	if err != nil {
		return res, err
	}
	return res, nil
}

func (r *WebhookService) ParseUnsafe(payload []byte) (*ParsedWebhookEvent, error) {
	res := &ParsedWebhookEvent{}
	err := res.UnmarshalJSON(payload)
	if err != nil {
		return res, err
	}
	return res, nil
}

type AccountHolderCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType AccountHolderCreatedWebhookEventEventType `json:"event_type" api:"required"`
	// The token of the account_holder that was created.
	Token string `json:"token" format:"uuid"`
	// The token of the account that was created.
	AccountToken string `json:"account_token" format:"uuid"`
	// When the account_holder was created
	Created           time.Time          `json:"created" format:"date-time"`
	RequiredDocuments []RequiredDocument `json:"required_documents"`
	// The status of the account_holder that was created.
	Status       AccountHolderCreatedWebhookEventStatus `json:"status"`
	StatusReason []string                               `json:"status_reason"`
	JSON         accountHolderCreatedWebhookEventJSON   `json:"-"`
}

// accountHolderCreatedWebhookEventJSON contains the JSON metadata for the struct
// [AccountHolderCreatedWebhookEvent]
type accountHolderCreatedWebhookEventJSON struct {
	EventType         apijson.Field
	Token             apijson.Field
	AccountToken      apijson.Field
	Created           apijson.Field
	RequiredDocuments apijson.Field
	Status            apijson.Field
	StatusReason      apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *AccountHolderCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r AccountHolderCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type AccountHolderCreatedWebhookEventEventType string

const (
	AccountHolderCreatedWebhookEventEventTypeAccountHolderCreated AccountHolderCreatedWebhookEventEventType = "account_holder.created"
)

func (r AccountHolderCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case AccountHolderCreatedWebhookEventEventTypeAccountHolderCreated:
		return true
	}
	return false
}

// The status of the account_holder that was created.
type AccountHolderCreatedWebhookEventStatus string

const (
	AccountHolderCreatedWebhookEventStatusAccepted      AccountHolderCreatedWebhookEventStatus = "ACCEPTED"
	AccountHolderCreatedWebhookEventStatusPendingReview AccountHolderCreatedWebhookEventStatus = "PENDING_REVIEW"
)

func (r AccountHolderCreatedWebhookEventStatus) IsKnown() bool {
	switch r {
	case AccountHolderCreatedWebhookEventStatusAccepted, AccountHolderCreatedWebhookEventStatusPendingReview:
		return true
	}
	return false
}

// KYB payload for an updated account holder.
type AccountHolderUpdatedWebhookEvent struct {
	// The token of the account_holder that was created.
	Token string `json:"token" api:"required" format:"uuid"`
	// If applicable, represents the business account token associated with the
	// account_holder.
	BusinessAccountToken string `json:"business_account_token" api:"nullable" format:"uuid"`
	// When the account_holder updated event was created
	Created time.Time `json:"created" format:"date-time"`
	// If updated, the newly updated email associated with the account_holder otherwise
	// the existing email is provided.
	Email string `json:"email"`
	// The type of event that occurred.
	EventType AccountHolderUpdatedWebhookEventEventType `json:"event_type"`
	// A user provided id that can be used to link an account holder with an external
	// system
	ExternalID string `json:"external_id" api:"nullable"`
	// If applicable, represents the account_holder's first name.
	FirstName string `json:"first_name"`
	// If applicable, represents the account_holder's last name.
	LastName string `json:"last_name"`
	// If applicable, represents the account_holder's business name.
	LegalBusinessName string `json:"legal_business_name"`
	// 6-digit North American Industry Classification System (NAICS) code for the
	// business. Only present if naics_code was included in the update request.
	NaicsCode string `json:"naics_code"`
	// Short description of the company's line of business (i.e., what does the company
	// do?). Values longer than 255 characters will be truncated before KYB
	// verification
	NatureOfBusiness string `json:"nature_of_business"`
	// If updated, the newly updated phone_number associated with the account_holder
	// otherwise the existing phone_number is provided.
	PhoneNumber string `json:"phone_number"`
	// This field can have the runtime type of
	// [AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequest],
	// [AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequest].
	UpdateRequest interface{} `json:"update_request"`
	// Company website URL.
	WebsiteURL string                               `json:"website_url"`
	JSON       accountHolderUpdatedWebhookEventJSON `json:"-"`
	union      AccountHolderUpdatedWebhookEventUnion
}

// accountHolderUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [AccountHolderUpdatedWebhookEvent]
type accountHolderUpdatedWebhookEventJSON struct {
	Token                apijson.Field
	BusinessAccountToken apijson.Field
	Created              apijson.Field
	Email                apijson.Field
	EventType            apijson.Field
	ExternalID           apijson.Field
	FirstName            apijson.Field
	LastName             apijson.Field
	LegalBusinessName    apijson.Field
	NaicsCode            apijson.Field
	NatureOfBusiness     apijson.Field
	PhoneNumber          apijson.Field
	UpdateRequest        apijson.Field
	WebsiteURL           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r accountHolderUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r *AccountHolderUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	*r = AccountHolderUpdatedWebhookEvent{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [AccountHolderUpdatedWebhookEventUnion] interface which you
// can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [AccountHolderUpdatedWebhookEventKYBPayload],
// [AccountHolderUpdatedWebhookEventKYCPayload],
// [AccountHolderUpdatedWebhookEventLegacyPayload].
func (r AccountHolderUpdatedWebhookEvent) AsUnion() AccountHolderUpdatedWebhookEventUnion {
	return r.union
}

// KYB payload for an updated account holder.
//
// Union satisfied by [AccountHolderUpdatedWebhookEventKYBPayload],
// [AccountHolderUpdatedWebhookEventKYCPayload] or
// [AccountHolderUpdatedWebhookEventLegacyPayload].
type AccountHolderUpdatedWebhookEventUnion interface {
	implementsAccountHolderUpdatedWebhookEvent()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*AccountHolderUpdatedWebhookEventUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AccountHolderUpdatedWebhookEventKYBPayload{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AccountHolderUpdatedWebhookEventKYCPayload{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AccountHolderUpdatedWebhookEventLegacyPayload{}),
		},
	)
}

// KYB payload for an updated account holder.
type AccountHolderUpdatedWebhookEventKYBPayload struct {
	// The token of the account_holder that was created.
	Token string `json:"token" api:"required" format:"uuid"`
	// Original request to update the account holder.
	UpdateRequest AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequest `json:"update_request" api:"required"`
	// The type of event that occurred.
	EventType AccountHolderUpdatedWebhookEventKYBPayloadEventType `json:"event_type"`
	// A user provided id that can be used to link an account holder with an external
	// system
	ExternalID string `json:"external_id"`
	// 6-digit North American Industry Classification System (NAICS) code for the
	// business. Only present if naics_code was included in the update request.
	NaicsCode string `json:"naics_code"`
	// Short description of the company's line of business (i.e., what does the company
	// do?). Values longer than 255 characters will be truncated before KYB
	// verification
	NatureOfBusiness string `json:"nature_of_business"`
	// Company website URL.
	WebsiteURL string                                         `json:"website_url"`
	JSON       accountHolderUpdatedWebhookEventKYBPayloadJSON `json:"-"`
}

// accountHolderUpdatedWebhookEventKYBPayloadJSON contains the JSON metadata for
// the struct [AccountHolderUpdatedWebhookEventKYBPayload]
type accountHolderUpdatedWebhookEventKYBPayloadJSON struct {
	Token            apijson.Field
	UpdateRequest    apijson.Field
	EventType        apijson.Field
	ExternalID       apijson.Field
	NaicsCode        apijson.Field
	NatureOfBusiness apijson.Field
	WebsiteURL       apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYBPayload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYBPayloadJSON) RawJSON() string {
	return r.raw
}

func (r AccountHolderUpdatedWebhookEventKYBPayload) implementsAccountHolderUpdatedWebhookEvent() {}

// Original request to update the account holder.
type AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequest struct {
	// You must submit a list of all direct and indirect individuals with 25% or more
	// ownership in the company. A maximum of 4 beneficial owners can be submitted. If
	// no individual owns 25% of the company you do not need to send beneficial owner
	// information. See
	// [FinCEN requirements](https://www.fincen.gov/sites/default/files/shared/CDD_Rev6.7_Sept_2017_Certificate.pdf)
	// (Section I) for more background on individuals that should be included.
	BeneficialOwnerIndividuals []AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividual `json:"beneficial_owner_individuals"`
	// Information for business for which the account is being opened and KYB is being
	// run.
	BusinessEntity KYBBusinessEntity `json:"business_entity"`
	// An individual with significant responsibility for managing the legal entity
	// (e.g., a Chief Executive Officer, Chief Financial Officer, Chief Operating
	// Officer, Managing Member, General Partner, President, Vice President, or
	// Treasurer). This can be an executive, or someone who will have program-wide
	// access to the cards that Lithic will provide. In some cases, this individual
	// could also be a beneficial owner listed above. See
	// [FinCEN requirements](https://www.fincen.gov/sites/default/files/shared/CDD_Rev6.7_Sept_2017_Certificate.pdf)
	// (Section II) for more background.
	ControlPerson AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPerson `json:"control_person"`
	JSON          accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestJSON          `json:"-"`
}

// accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestJSON contains the JSON
// metadata for the struct
// [AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequest]
type accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestJSON struct {
	BeneficialOwnerIndividuals apijson.Field
	BusinessEntity             apijson.Field
	ControlPerson              apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequest) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestJSON) RawJSON() string {
	return r.raw
}

type AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividual struct {
	// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
	// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
	// and KYC workflows.
	Address AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddress `json:"address"`
	// Individual's date of birth, as an RFC 3339 date.
	Dob string `json:"dob"`
	// Individual's email address. If utilizing Lithic for chargeback processing, this
	// customer email address may be used to communicate dispute status and resolution.
	Email string `json:"email"`
	// Individual's first name, as it appears on government-issued identity documents.
	FirstName string `json:"first_name"`
	// Individual's last name, as it appears on government-issued identity documents.
	LastName string `json:"last_name"`
	// Individual's phone number, entered in E.164 format.
	PhoneNumber string                                                                               `json:"phone_number"`
	JSON        accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualJSON `json:"-"`
}

// accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualJSON
// contains the JSON metadata for the struct
// [AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividual]
type accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualJSON struct {
	Address     apijson.Field
	Dob         apijson.Field
	Email       apijson.Field
	FirstName   apijson.Field
	LastName    apijson.Field
	PhoneNumber apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividual) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualJSON) RawJSON() string {
	return r.raw
}

// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
// and KYC workflows.
type AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddress struct {
	// Valid deliverable address (no PO boxes).
	Address1 string `json:"address1" api:"required"`
	// Name of city.
	City string `json:"city" api:"required"`
	// Valid country code, entered in uppercase ISO 3166-1 alpha-3 three-character
	// format. Supported countries depend on the onboarding workflow used for the
	// account holder.
	Country string `json:"country" api:"required"`
	// Unit or apartment number (if applicable).
	Address2 string `json:"address2"`
	// Valid postal code. For USA addresses, enter either a five-digit postal code or a
	// nine-digit postal code (ZIP+4) using the format 12345-1234. Required for all
	// countries except the following, which do not use postal codes: ABW, AGO, ARE,
	// ATG, BDI, BEN, BFA, BHS, BLZ, BOL, BWA, CIV, CMR, COD, COG, COK, COM, DJI, DMA,
	// ERI, FJI, GAB, GMB, GNQ, GRD, GUY, HKG, KIR, MAC, MLI, MRT, NIU, NRU, QAT, RWA,
	// SLB, SLE, SSD, SUR, SXM, SYC, TGO, TKL, TLS, TON, TUV, UGA, VUT, YEM, ZWE
	PostalCode string `json:"postal_code" api:"nullable"`
	// Valid state, province, or subdivision code, entered as the uppercase ISO 3166-2
	// code for the country without the country prefix. For example, `CA` for
	// California. Optional unless the address is in one of the following countries,
	// where it is required:
	//
	// - `USA`
	// - `CAN`
	// - `AUS`
	// - `CHN`
	// - `KOR`
	// - `MEX`
	// - `MYS`
	// - `NZL`
	State string                                                                                       `json:"state" api:"nullable"`
	JSON  accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddressJSON `json:"-"`
}

// accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddressJSON
// contains the JSON metadata for the struct
// [AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddress]
type accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddressJSON struct {
	Address1    apijson.Field
	City        apijson.Field
	Country     apijson.Field
	Address2    apijson.Field
	PostalCode  apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddressJSON) RawJSON() string {
	return r.raw
}

// An individual with significant responsibility for managing the legal entity
// (e.g., a Chief Executive Officer, Chief Financial Officer, Chief Operating
// Officer, Managing Member, General Partner, President, Vice President, or
// Treasurer). This can be an executive, or someone who will have program-wide
// access to the cards that Lithic will provide. In some cases, this individual
// could also be a beneficial owner listed above. See
// [FinCEN requirements](https://www.fincen.gov/sites/default/files/shared/CDD_Rev6.7_Sept_2017_Certificate.pdf)
// (Section II) for more background.
type AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPerson struct {
	// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
	// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
	// and KYC workflows.
	Address AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonAddress `json:"address"`
	// Individual's date of birth, as an RFC 3339 date.
	Dob string `json:"dob"`
	// Individual's email address. If utilizing Lithic for chargeback processing, this
	// customer email address may be used to communicate dispute status and resolution.
	Email string `json:"email"`
	// Individual's first name, as it appears on government-issued identity documents.
	FirstName string `json:"first_name"`
	// Individual's last name, as it appears on government-issued identity documents.
	LastName string `json:"last_name"`
	// Individual's phone number, entered in E.164 format.
	PhoneNumber string                                                                   `json:"phone_number"`
	JSON        accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonJSON `json:"-"`
}

// accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonJSON
// contains the JSON metadata for the struct
// [AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPerson]
type accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonJSON struct {
	Address     apijson.Field
	Dob         apijson.Field
	Email       apijson.Field
	FirstName   apijson.Field
	LastName    apijson.Field
	PhoneNumber apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPerson) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonJSON) RawJSON() string {
	return r.raw
}

// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
// and KYC workflows.
type AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonAddress struct {
	// Valid deliverable address (no PO boxes).
	Address1 string `json:"address1" api:"required"`
	// Name of city.
	City string `json:"city" api:"required"`
	// Valid country code, entered in uppercase ISO 3166-1 alpha-3 three-character
	// format. Supported countries depend on the onboarding workflow used for the
	// account holder.
	Country string `json:"country" api:"required"`
	// Unit or apartment number (if applicable).
	Address2 string `json:"address2"`
	// Valid postal code. For USA addresses, enter either a five-digit postal code or a
	// nine-digit postal code (ZIP+4) using the format 12345-1234. Required for all
	// countries except the following, which do not use postal codes: ABW, AGO, ARE,
	// ATG, BDI, BEN, BFA, BHS, BLZ, BOL, BWA, CIV, CMR, COD, COG, COK, COM, DJI, DMA,
	// ERI, FJI, GAB, GMB, GNQ, GRD, GUY, HKG, KIR, MAC, MLI, MRT, NIU, NRU, QAT, RWA,
	// SLB, SLE, SSD, SUR, SXM, SYC, TGO, TKL, TLS, TON, TUV, UGA, VUT, YEM, ZWE
	PostalCode string `json:"postal_code" api:"nullable"`
	// Valid state, province, or subdivision code, entered as the uppercase ISO 3166-2
	// code for the country without the country prefix. For example, `CA` for
	// California. Optional unless the address is in one of the following countries,
	// where it is required:
	//
	// - `USA`
	// - `CAN`
	// - `AUS`
	// - `CHN`
	// - `KOR`
	// - `MEX`
	// - `MYS`
	// - `NZL`
	State string                                                                          `json:"state" api:"nullable"`
	JSON  accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonAddressJSON `json:"-"`
}

// accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonAddressJSON
// contains the JSON metadata for the struct
// [AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonAddress]
type accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonAddressJSON struct {
	Address1    apijson.Field
	City        apijson.Field
	Country     apijson.Field
	Address2    apijson.Field
	PostalCode  apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYBPayloadUpdateRequestControlPersonAddressJSON) RawJSON() string {
	return r.raw
}

// The type of event that occurred.
type AccountHolderUpdatedWebhookEventKYBPayloadEventType string

const (
	AccountHolderUpdatedWebhookEventKYBPayloadEventTypeAccountHolderUpdated AccountHolderUpdatedWebhookEventKYBPayloadEventType = "account_holder.updated"
)

func (r AccountHolderUpdatedWebhookEventKYBPayloadEventType) IsKnown() bool {
	switch r {
	case AccountHolderUpdatedWebhookEventKYBPayloadEventTypeAccountHolderUpdated:
		return true
	}
	return false
}

// KYC payload for an updated account holder.
type AccountHolderUpdatedWebhookEventKYCPayload struct {
	// The token of the account_holder that was created.
	Token string `json:"token" api:"required" format:"uuid"`
	// Original request to update the account holder.
	UpdateRequest AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequest `json:"update_request" api:"required"`
	// The type of event that occurred.
	EventType AccountHolderUpdatedWebhookEventKYCPayloadEventType `json:"event_type"`
	// A user provided id that can be used to link an account holder with an external
	// system
	ExternalID string                                         `json:"external_id"`
	JSON       accountHolderUpdatedWebhookEventKYCPayloadJSON `json:"-"`
}

// accountHolderUpdatedWebhookEventKYCPayloadJSON contains the JSON metadata for
// the struct [AccountHolderUpdatedWebhookEventKYCPayload]
type accountHolderUpdatedWebhookEventKYCPayloadJSON struct {
	Token         apijson.Field
	UpdateRequest apijson.Field
	EventType     apijson.Field
	ExternalID    apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYCPayload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYCPayloadJSON) RawJSON() string {
	return r.raw
}

func (r AccountHolderUpdatedWebhookEventKYCPayload) implementsAccountHolderUpdatedWebhookEvent() {}

// Original request to update the account holder.
type AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequest struct {
	// Information on the individual for whom the account is being opened and KYC is
	// being run.
	Individual AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividual `json:"individual"`
	JSON       accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestJSON       `json:"-"`
}

// accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestJSON contains the JSON
// metadata for the struct
// [AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequest]
type accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestJSON struct {
	Individual  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequest) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestJSON) RawJSON() string {
	return r.raw
}

// Information on the individual for whom the account is being opened and KYC is
// being run.
type AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividual struct {
	// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
	// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
	// and KYC workflows.
	Address AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualAddress `json:"address"`
	// Individual's date of birth, as an RFC 3339 date.
	Dob string `json:"dob"`
	// Individual's email address. If utilizing Lithic for chargeback processing, this
	// customer email address may be used to communicate dispute status and resolution.
	Email string `json:"email"`
	// Individual's first name, as it appears on government-issued identity documents.
	FirstName string `json:"first_name"`
	// Individual's last name, as it appears on government-issued identity documents.
	LastName string `json:"last_name"`
	// Individual's phone number, entered in E.164 format.
	PhoneNumber string                                                                `json:"phone_number"`
	JSON        accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualJSON `json:"-"`
}

// accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualJSON contains
// the JSON metadata for the struct
// [AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividual]
type accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualJSON struct {
	Address     apijson.Field
	Dob         apijson.Field
	Email       apijson.Field
	FirstName   apijson.Field
	LastName    apijson.Field
	PhoneNumber apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividual) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualJSON) RawJSON() string {
	return r.raw
}

// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
// and KYC workflows.
type AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualAddress struct {
	// Valid deliverable address (no PO boxes).
	Address1 string `json:"address1" api:"required"`
	// Name of city.
	City string `json:"city" api:"required"`
	// Valid country code, entered in uppercase ISO 3166-1 alpha-3 three-character
	// format. Supported countries depend on the onboarding workflow used for the
	// account holder.
	Country string `json:"country" api:"required"`
	// Unit or apartment number (if applicable).
	Address2 string `json:"address2"`
	// Valid postal code. For USA addresses, enter either a five-digit postal code or a
	// nine-digit postal code (ZIP+4) using the format 12345-1234. Required for all
	// countries except the following, which do not use postal codes: ABW, AGO, ARE,
	// ATG, BDI, BEN, BFA, BHS, BLZ, BOL, BWA, CIV, CMR, COD, COG, COK, COM, DJI, DMA,
	// ERI, FJI, GAB, GMB, GNQ, GRD, GUY, HKG, KIR, MAC, MLI, MRT, NIU, NRU, QAT, RWA,
	// SLB, SLE, SSD, SUR, SXM, SYC, TGO, TKL, TLS, TON, TUV, UGA, VUT, YEM, ZWE
	PostalCode string `json:"postal_code" api:"nullable"`
	// Valid state, province, or subdivision code, entered as the uppercase ISO 3166-2
	// code for the country without the country prefix. For example, `CA` for
	// California. Optional unless the address is in one of the following countries,
	// where it is required:
	//
	// - `USA`
	// - `CAN`
	// - `AUS`
	// - `CHN`
	// - `KOR`
	// - `MEX`
	// - `MYS`
	// - `NZL`
	State string                                                                       `json:"state" api:"nullable"`
	JSON  accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualAddressJSON `json:"-"`
}

// accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualAddressJSON
// contains the JSON metadata for the struct
// [AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualAddress]
type accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualAddressJSON struct {
	Address1    apijson.Field
	City        apijson.Field
	Country     apijson.Field
	Address2    apijson.Field
	PostalCode  apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventKYCPayloadUpdateRequestIndividualAddressJSON) RawJSON() string {
	return r.raw
}

// The type of event that occurred.
type AccountHolderUpdatedWebhookEventKYCPayloadEventType string

const (
	AccountHolderUpdatedWebhookEventKYCPayloadEventTypeAccountHolderUpdated AccountHolderUpdatedWebhookEventKYCPayloadEventType = "account_holder.updated"
)

func (r AccountHolderUpdatedWebhookEventKYCPayloadEventType) IsKnown() bool {
	switch r {
	case AccountHolderUpdatedWebhookEventKYCPayloadEventTypeAccountHolderUpdated:
		return true
	}
	return false
}

// Legacy payload for an updated account holder.
type AccountHolderUpdatedWebhookEventLegacyPayload struct {
	// The token of the account_holder that was created.
	Token string `json:"token" api:"required" format:"uuid"`
	// If applicable, represents the business account token associated with the
	// account_holder.
	BusinessAccountToken string `json:"business_account_token" api:"nullable" format:"uuid"`
	// When the account_holder updated event was created
	Created time.Time `json:"created" format:"date-time"`
	// If updated, the newly updated email associated with the account_holder otherwise
	// the existing email is provided.
	Email string `json:"email"`
	// The type of event that occurred.
	EventType AccountHolderUpdatedWebhookEventLegacyPayloadEventType `json:"event_type"`
	// If applicable, represents the external_id associated with the account_holder.
	ExternalID string `json:"external_id" api:"nullable"`
	// If applicable, represents the account_holder's first name.
	FirstName string `json:"first_name"`
	// If applicable, represents the account_holder's last name.
	LastName string `json:"last_name"`
	// If applicable, represents the account_holder's business name.
	LegalBusinessName string `json:"legal_business_name"`
	// If updated, the newly updated phone_number associated with the account_holder
	// otherwise the existing phone_number is provided.
	PhoneNumber string                                            `json:"phone_number"`
	JSON        accountHolderUpdatedWebhookEventLegacyPayloadJSON `json:"-"`
}

// accountHolderUpdatedWebhookEventLegacyPayloadJSON contains the JSON metadata for
// the struct [AccountHolderUpdatedWebhookEventLegacyPayload]
type accountHolderUpdatedWebhookEventLegacyPayloadJSON struct {
	Token                apijson.Field
	BusinessAccountToken apijson.Field
	Created              apijson.Field
	Email                apijson.Field
	EventType            apijson.Field
	ExternalID           apijson.Field
	FirstName            apijson.Field
	LastName             apijson.Field
	LegalBusinessName    apijson.Field
	PhoneNumber          apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *AccountHolderUpdatedWebhookEventLegacyPayload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderUpdatedWebhookEventLegacyPayloadJSON) RawJSON() string {
	return r.raw
}

func (r AccountHolderUpdatedWebhookEventLegacyPayload) implementsAccountHolderUpdatedWebhookEvent() {}

// The type of event that occurred.
type AccountHolderUpdatedWebhookEventLegacyPayloadEventType string

const (
	AccountHolderUpdatedWebhookEventLegacyPayloadEventTypeAccountHolderUpdated AccountHolderUpdatedWebhookEventLegacyPayloadEventType = "account_holder.updated"
)

func (r AccountHolderUpdatedWebhookEventLegacyPayloadEventType) IsKnown() bool {
	switch r {
	case AccountHolderUpdatedWebhookEventLegacyPayloadEventTypeAccountHolderUpdated:
		return true
	}
	return false
}

// The type of event that occurred.
type AccountHolderUpdatedWebhookEventEventType string

const (
	AccountHolderUpdatedWebhookEventEventTypeAccountHolderUpdated AccountHolderUpdatedWebhookEventEventType = "account_holder.updated"
)

func (r AccountHolderUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case AccountHolderUpdatedWebhookEventEventTypeAccountHolderUpdated:
		return true
	}
	return false
}

type AccountHolderVerificationWebhookEvent struct {
	// The type of event that occurred.
	EventType AccountHolderVerificationWebhookEventEventType `json:"event_type" api:"required"`
	// The token of the account_holder being verified.
	Token string `json:"token" format:"uuid"`
	// The token of the account being verified.
	AccountToken string `json:"account_token" format:"uuid"`
	// When the account_holder verification status was updated
	Created time.Time `json:"created" format:"date-time"`
	// The status of the account_holder that was created
	Status        AccountHolderVerificationWebhookEventStatus `json:"status"`
	StatusReasons []string                                    `json:"status_reasons"`
	JSON          accountHolderVerificationWebhookEventJSON   `json:"-"`
}

// accountHolderVerificationWebhookEventJSON contains the JSON metadata for the
// struct [AccountHolderVerificationWebhookEvent]
type accountHolderVerificationWebhookEventJSON struct {
	EventType     apijson.Field
	Token         apijson.Field
	AccountToken  apijson.Field
	Created       apijson.Field
	Status        apijson.Field
	StatusReasons apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *AccountHolderVerificationWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderVerificationWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r AccountHolderVerificationWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type AccountHolderVerificationWebhookEventEventType string

const (
	AccountHolderVerificationWebhookEventEventTypeAccountHolderVerification AccountHolderVerificationWebhookEventEventType = "account_holder.verification"
)

func (r AccountHolderVerificationWebhookEventEventType) IsKnown() bool {
	switch r {
	case AccountHolderVerificationWebhookEventEventTypeAccountHolderVerification:
		return true
	}
	return false
}

// The status of the account_holder that was created
type AccountHolderVerificationWebhookEventStatus string

const (
	AccountHolderVerificationWebhookEventStatusAccepted      AccountHolderVerificationWebhookEventStatus = "ACCEPTED"
	AccountHolderVerificationWebhookEventStatusPendingReview AccountHolderVerificationWebhookEventStatus = "PENDING_REVIEW"
	AccountHolderVerificationWebhookEventStatusRejected      AccountHolderVerificationWebhookEventStatus = "REJECTED"
)

func (r AccountHolderVerificationWebhookEventStatus) IsKnown() bool {
	switch r {
	case AccountHolderVerificationWebhookEventStatusAccepted, AccountHolderVerificationWebhookEventStatusPendingReview, AccountHolderVerificationWebhookEventStatusRejected:
		return true
	}
	return false
}

type AccountHolderDocumentUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType AccountHolderDocumentUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	// The token of the account holder document
	Token string `json:"token" format:"uuid"`
	// The token of the account_holder that the document belongs to
	AccountHolderToken string `json:"account_holder_token" format:"uuid"`
	// When the account_holder was created
	Created time.Time `json:"created" format:"date-time"`
	// Type of documentation to be submitted for verification of an account holder
	DocumentType AccountHolderDocumentUpdatedWebhookEventDocumentType `json:"document_type"`
	// The token of the entity that the document belongs to
	EntityToken             string                                                           `json:"entity_token" format:"uuid"`
	RequiredDocumentUploads []AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUpload `json:"required_document_uploads"`
	JSON                    accountHolderDocumentUpdatedWebhookEventJSON                     `json:"-"`
}

// accountHolderDocumentUpdatedWebhookEventJSON contains the JSON metadata for the
// struct [AccountHolderDocumentUpdatedWebhookEvent]
type accountHolderDocumentUpdatedWebhookEventJSON struct {
	EventType               apijson.Field
	Token                   apijson.Field
	AccountHolderToken      apijson.Field
	Created                 apijson.Field
	DocumentType            apijson.Field
	EntityToken             apijson.Field
	RequiredDocumentUploads apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *AccountHolderDocumentUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderDocumentUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r AccountHolderDocumentUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type AccountHolderDocumentUpdatedWebhookEventEventType string

const (
	AccountHolderDocumentUpdatedWebhookEventEventTypeAccountHolderDocumentUpdated AccountHolderDocumentUpdatedWebhookEventEventType = "account_holder_document.updated"
)

func (r AccountHolderDocumentUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case AccountHolderDocumentUpdatedWebhookEventEventTypeAccountHolderDocumentUpdated:
		return true
	}
	return false
}

// Type of documentation to be submitted for verification of an account holder
type AccountHolderDocumentUpdatedWebhookEventDocumentType string

const (
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeDriversLicense            AccountHolderDocumentUpdatedWebhookEventDocumentType = "DRIVERS_LICENSE"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypePassport                  AccountHolderDocumentUpdatedWebhookEventDocumentType = "PASSPORT"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypePassportCard              AccountHolderDocumentUpdatedWebhookEventDocumentType = "PASSPORT_CARD"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeEinLetter                 AccountHolderDocumentUpdatedWebhookEventDocumentType = "EIN_LETTER"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeTaxReturn                 AccountHolderDocumentUpdatedWebhookEventDocumentType = "TAX_RETURN"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeOperatingAgreement        AccountHolderDocumentUpdatedWebhookEventDocumentType = "OPERATING_AGREEMENT"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeCertificateOfFormation    AccountHolderDocumentUpdatedWebhookEventDocumentType = "CERTIFICATE_OF_FORMATION"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeCertificateOfGoodStanding AccountHolderDocumentUpdatedWebhookEventDocumentType = "CERTIFICATE_OF_GOOD_STANDING"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeArticlesOfIncorporation   AccountHolderDocumentUpdatedWebhookEventDocumentType = "ARTICLES_OF_INCORPORATION"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeArticlesOfOrganization    AccountHolderDocumentUpdatedWebhookEventDocumentType = "ARTICLES_OF_ORGANIZATION"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeBylaws                    AccountHolderDocumentUpdatedWebhookEventDocumentType = "BYLAWS"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeGovernmentBusinessLicense AccountHolderDocumentUpdatedWebhookEventDocumentType = "GOVERNMENT_BUSINESS_LICENSE"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypePartnershipAgreement      AccountHolderDocumentUpdatedWebhookEventDocumentType = "PARTNERSHIP_AGREEMENT"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeSs4Form                   AccountHolderDocumentUpdatedWebhookEventDocumentType = "SS4_FORM"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeBankStatement             AccountHolderDocumentUpdatedWebhookEventDocumentType = "BANK_STATEMENT"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeUtilityBillStatement      AccountHolderDocumentUpdatedWebhookEventDocumentType = "UTILITY_BILL_STATEMENT"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeSsnCard                   AccountHolderDocumentUpdatedWebhookEventDocumentType = "SSN_CARD"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeItinLetter                AccountHolderDocumentUpdatedWebhookEventDocumentType = "ITIN_LETTER"
	AccountHolderDocumentUpdatedWebhookEventDocumentTypeFincenBoiReport           AccountHolderDocumentUpdatedWebhookEventDocumentType = "FINCEN_BOI_REPORT"
)

func (r AccountHolderDocumentUpdatedWebhookEventDocumentType) IsKnown() bool {
	switch r {
	case AccountHolderDocumentUpdatedWebhookEventDocumentTypeDriversLicense, AccountHolderDocumentUpdatedWebhookEventDocumentTypePassport, AccountHolderDocumentUpdatedWebhookEventDocumentTypePassportCard, AccountHolderDocumentUpdatedWebhookEventDocumentTypeEinLetter, AccountHolderDocumentUpdatedWebhookEventDocumentTypeTaxReturn, AccountHolderDocumentUpdatedWebhookEventDocumentTypeOperatingAgreement, AccountHolderDocumentUpdatedWebhookEventDocumentTypeCertificateOfFormation, AccountHolderDocumentUpdatedWebhookEventDocumentTypeCertificateOfGoodStanding, AccountHolderDocumentUpdatedWebhookEventDocumentTypeArticlesOfIncorporation, AccountHolderDocumentUpdatedWebhookEventDocumentTypeArticlesOfOrganization, AccountHolderDocumentUpdatedWebhookEventDocumentTypeBylaws, AccountHolderDocumentUpdatedWebhookEventDocumentTypeGovernmentBusinessLicense, AccountHolderDocumentUpdatedWebhookEventDocumentTypePartnershipAgreement, AccountHolderDocumentUpdatedWebhookEventDocumentTypeSs4Form, AccountHolderDocumentUpdatedWebhookEventDocumentTypeBankStatement, AccountHolderDocumentUpdatedWebhookEventDocumentTypeUtilityBillStatement, AccountHolderDocumentUpdatedWebhookEventDocumentTypeSsnCard, AccountHolderDocumentUpdatedWebhookEventDocumentTypeItinLetter, AccountHolderDocumentUpdatedWebhookEventDocumentTypeFincenBoiReport:
		return true
	}
	return false
}

// A document upload that belongs to the overall account holder document
type AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUpload struct {
	// The token of the document upload
	Token                       string   `json:"token" format:"uuid"`
	AcceptedEntityStatusReasons []string `json:"accepted_entity_status_reasons"`
	// When the document upload was created
	Created time.Time `json:"created" format:"date-time"`
	// The type of image that was uploaded
	ImageType                   AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsImageType `json:"image_type"`
	RejectedEntityStatusReasons []string                                                                 `json:"rejected_entity_status_reasons"`
	// The status of the document upload
	Status        AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatus `json:"status"`
	StatusReasons []string                                                              `json:"status_reasons"`
	// When the document upload was last updated
	Updated time.Time                                                          `json:"updated" format:"date-time"`
	JSON    accountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadJSON `json:"-"`
}

// accountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadJSON contains the
// JSON metadata for the struct
// [AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUpload]
type accountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadJSON struct {
	Token                       apijson.Field
	AcceptedEntityStatusReasons apijson.Field
	Created                     apijson.Field
	ImageType                   apijson.Field
	RejectedEntityStatusReasons apijson.Field
	Status                      apijson.Field
	StatusReasons               apijson.Field
	Updated                     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUpload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r accountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadJSON) RawJSON() string {
	return r.raw
}

// The type of image that was uploaded
type AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsImageType string

const (
	AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsImageTypeFront AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsImageType = "FRONT"
	AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsImageTypeBack  AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsImageType = "BACK"
)

func (r AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsImageType) IsKnown() bool {
	switch r {
	case AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsImageTypeFront, AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsImageTypeBack:
		return true
	}
	return false
}

// The status of the document upload
type AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatus string

const (
	AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusAccepted        AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatus = "ACCEPTED"
	AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusRejected        AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatus = "REJECTED"
	AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusPendingUpload   AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatus = "PENDING_UPLOAD"
	AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusUploaded        AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatus = "UPLOADED"
	AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusPartialApproval AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatus = "PARTIAL_APPROVAL"
)

func (r AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatus) IsKnown() bool {
	switch r {
	case AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusAccepted, AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusRejected, AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusPendingUpload, AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusUploaded, AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUploadsStatusPartialApproval:
		return true
	}
	return false
}

// The Auth Stream Access request payload that was sent to the ASA responder.
type CardAuthorizationApprovalRequestWebhookEvent struct {
	EventType CardAuthorizationApprovalRequestWebhookEventEventType `json:"event_type" api:"required"`
	JSON      cardAuthorizationApprovalRequestWebhookEventJSON      `json:"-"`
	CardAuthorization
}

// cardAuthorizationApprovalRequestWebhookEventJSON contains the JSON metadata for
// the struct [CardAuthorizationApprovalRequestWebhookEvent]
type cardAuthorizationApprovalRequestWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationApprovalRequestWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationApprovalRequestWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardAuthorizationApprovalRequestWebhookEvent) implementsParsedWebhookEvent() {}

type CardAuthorizationApprovalRequestWebhookEventEventType string

const (
	CardAuthorizationApprovalRequestWebhookEventEventTypeCardAuthorizationApprovalRequest CardAuthorizationApprovalRequestWebhookEventEventType = "card_authorization.approval_request"
)

func (r CardAuthorizationApprovalRequestWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardAuthorizationApprovalRequestWebhookEventEventTypeCardAuthorizationApprovalRequest:
		return true
	}
	return false
}

type CardAuthorizationChallengeWebhookEvent struct {
	// The authorization that triggered the challenge
	Authorization CardAuthorization `json:"authorization" api:"required"`
	// Details of the Authorization Challenge issued during card authorization
	Challenge CardAuthorizationChallengeWebhookEventChallenge `json:"challenge" api:"required"`
	// The type of event that occurred.
	EventType CardAuthorizationChallengeWebhookEventEventType `json:"event_type" api:"required"`
	JSON      cardAuthorizationChallengeWebhookEventJSON      `json:"-"`
}

// cardAuthorizationChallengeWebhookEventJSON contains the JSON metadata for the
// struct [CardAuthorizationChallengeWebhookEvent]
type cardAuthorizationChallengeWebhookEventJSON struct {
	Authorization apijson.Field
	Challenge     apijson.Field
	EventType     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *CardAuthorizationChallengeWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationChallengeWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardAuthorizationChallengeWebhookEvent) implementsParsedWebhookEvent() {}

// Details of the Authorization Challenge issued during card authorization
type CardAuthorizationChallengeWebhookEventChallenge struct {
	// Globally unique identifier for the event that triggered the challenge. Use this
	// token when calling the challenge response endpoint
	EventToken string `json:"event_token" api:"required" format:"uuid"`
	// ISO-8601 time at which the challenge expires
	ExpiryTime time.Time `json:"expiry_time" api:"required" format:"date-time"`
	// ISO-8601 time at which the challenge was issued
	StartTime time.Time                                           `json:"start_time" api:"required" format:"date-time"`
	JSON      cardAuthorizationChallengeWebhookEventChallengeJSON `json:"-"`
}

// cardAuthorizationChallengeWebhookEventChallengeJSON contains the JSON metadata
// for the struct [CardAuthorizationChallengeWebhookEventChallenge]
type cardAuthorizationChallengeWebhookEventChallengeJSON struct {
	EventToken  apijson.Field
	ExpiryTime  apijson.Field
	StartTime   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardAuthorizationChallengeWebhookEventChallenge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationChallengeWebhookEventChallengeJSON) RawJSON() string {
	return r.raw
}

// The type of event that occurred.
type CardAuthorizationChallengeWebhookEventEventType string

const (
	CardAuthorizationChallengeWebhookEventEventTypeCardAuthorizationChallenge CardAuthorizationChallengeWebhookEventEventType = "card_authorization.challenge"
)

func (r CardAuthorizationChallengeWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardAuthorizationChallengeWebhookEventEventTypeCardAuthorizationChallenge:
		return true
	}
	return false
}

type CardAuthorizationChallengeResponseWebhookEvent struct {
	// The token of the card associated with the challenge
	CardToken string `json:"card_token" api:"required,nullable" format:"uuid"`
	// The method used to deliver the challenge to the cardholder
	ChallengeMethod CardAuthorizationChallengeResponseWebhookEventChallengeMethod `json:"challenge_method" api:"required"`
	// The timestamp of when the challenge was completed
	Completed time.Time `json:"completed" api:"required,nullable" format:"date-time"`
	// The timestamp of when the challenge was created
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Globally unique identifier for the event
	EventToken string `json:"event_token" api:"required" format:"uuid"`
	// Event type
	EventType CardAuthorizationChallengeResponseWebhookEventEventType `json:"event_type" api:"required"`
	// The cardholder's response to the challenge
	Response CardAuthorizationChallengeResponseWebhookEventResponse `json:"response" api:"required"`
	// The token of the transaction associated with the authorization event being
	// challenged
	TransactionToken string                                             `json:"transaction_token" api:"required,nullable" format:"uuid"`
	JSON             cardAuthorizationChallengeResponseWebhookEventJSON `json:"-"`
}

// cardAuthorizationChallengeResponseWebhookEventJSON contains the JSON metadata
// for the struct [CardAuthorizationChallengeResponseWebhookEvent]
type cardAuthorizationChallengeResponseWebhookEventJSON struct {
	CardToken        apijson.Field
	ChallengeMethod  apijson.Field
	Completed        apijson.Field
	Created          apijson.Field
	EventToken       apijson.Field
	EventType        apijson.Field
	Response         apijson.Field
	TransactionToken apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *CardAuthorizationChallengeResponseWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardAuthorizationChallengeResponseWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardAuthorizationChallengeResponseWebhookEvent) implementsParsedWebhookEvent() {}

// The method used to deliver the challenge to the cardholder
type CardAuthorizationChallengeResponseWebhookEventChallengeMethod string

const (
	CardAuthorizationChallengeResponseWebhookEventChallengeMethodSMS       CardAuthorizationChallengeResponseWebhookEventChallengeMethod = "SMS"
	CardAuthorizationChallengeResponseWebhookEventChallengeMethodOutOfBand CardAuthorizationChallengeResponseWebhookEventChallengeMethod = "OUT_OF_BAND"
)

func (r CardAuthorizationChallengeResponseWebhookEventChallengeMethod) IsKnown() bool {
	switch r {
	case CardAuthorizationChallengeResponseWebhookEventChallengeMethodSMS, CardAuthorizationChallengeResponseWebhookEventChallengeMethodOutOfBand:
		return true
	}
	return false
}

// Event type
type CardAuthorizationChallengeResponseWebhookEventEventType string

const (
	CardAuthorizationChallengeResponseWebhookEventEventTypeCardAuthorizationChallengeResponse CardAuthorizationChallengeResponseWebhookEventEventType = "card_authorization.challenge_response"
)

func (r CardAuthorizationChallengeResponseWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardAuthorizationChallengeResponseWebhookEventEventTypeCardAuthorizationChallengeResponse:
		return true
	}
	return false
}

// The cardholder's response to the challenge
type CardAuthorizationChallengeResponseWebhookEventResponse string

const (
	CardAuthorizationChallengeResponseWebhookEventResponseApprove CardAuthorizationChallengeResponseWebhookEventResponse = "APPROVE"
	CardAuthorizationChallengeResponseWebhookEventResponseDecline CardAuthorizationChallengeResponseWebhookEventResponse = "DECLINE"
)

func (r CardAuthorizationChallengeResponseWebhookEventResponse) IsKnown() bool {
	switch r {
	case CardAuthorizationChallengeResponseWebhookEventResponseApprove, CardAuthorizationChallengeResponseWebhookEventResponseDecline:
		return true
	}
	return false
}

type AuthRulesBacktestReportCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType AuthRulesBacktestReportCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      authRulesBacktestReportCreatedWebhookEventJSON      `json:"-"`
	BacktestResults
}

// authRulesBacktestReportCreatedWebhookEventJSON contains the JSON metadata for
// the struct [AuthRulesBacktestReportCreatedWebhookEvent]
type authRulesBacktestReportCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AuthRulesBacktestReportCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r authRulesBacktestReportCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r AuthRulesBacktestReportCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type AuthRulesBacktestReportCreatedWebhookEventEventType string

const (
	AuthRulesBacktestReportCreatedWebhookEventEventTypeAuthRulesBacktestReportCreated AuthRulesBacktestReportCreatedWebhookEventEventType = "auth_rules.backtest_report.created"
)

func (r AuthRulesBacktestReportCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case AuthRulesBacktestReportCreatedWebhookEventEventTypeAuthRulesBacktestReportCreated:
		return true
	}
	return false
}

type BalanceUpdatedWebhookEvent struct {
	Data []FinancialAccountBalance `json:"data" api:"required"`
	// The type of event that occurred.
	EventType BalanceUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      balanceUpdatedWebhookEventJSON      `json:"-"`
}

// balanceUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [BalanceUpdatedWebhookEvent]
type balanceUpdatedWebhookEventJSON struct {
	Data        apijson.Field
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BalanceUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r balanceUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r BalanceUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type BalanceUpdatedWebhookEventEventType string

const (
	BalanceUpdatedWebhookEventEventTypeBalanceUpdated BalanceUpdatedWebhookEventEventType = "balance.updated"
)

func (r BalanceUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case BalanceUpdatedWebhookEventEventTypeBalanceUpdated:
		return true
	}
	return false
}

// Book transfer transaction
type BookTransferTransactionCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType BookTransferTransactionCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      bookTransferTransactionCreatedWebhookEventJSON      `json:"-"`
	BookTransferResponse
}

// bookTransferTransactionCreatedWebhookEventJSON contains the JSON metadata for
// the struct [BookTransferTransactionCreatedWebhookEvent]
type bookTransferTransactionCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BookTransferTransactionCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r bookTransferTransactionCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r BookTransferTransactionCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type BookTransferTransactionCreatedWebhookEventEventType string

const (
	BookTransferTransactionCreatedWebhookEventEventTypeBookTransferTransactionCreated BookTransferTransactionCreatedWebhookEventEventType = "book_transfer_transaction.created"
)

func (r BookTransferTransactionCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case BookTransferTransactionCreatedWebhookEventEventTypeBookTransferTransactionCreated:
		return true
	}
	return false
}

// Book transfer transaction
type BookTransferTransactionUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType BookTransferTransactionUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      bookTransferTransactionUpdatedWebhookEventJSON      `json:"-"`
	BookTransferResponse
}

// bookTransferTransactionUpdatedWebhookEventJSON contains the JSON metadata for
// the struct [BookTransferTransactionUpdatedWebhookEvent]
type bookTransferTransactionUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *BookTransferTransactionUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r bookTransferTransactionUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r BookTransferTransactionUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type BookTransferTransactionUpdatedWebhookEventEventType string

const (
	BookTransferTransactionUpdatedWebhookEventEventTypeBookTransferTransactionUpdated BookTransferTransactionUpdatedWebhookEventEventType = "book_transfer_transaction.updated"
)

func (r BookTransferTransactionUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case BookTransferTransactionUpdatedWebhookEventEventTypeBookTransferTransactionUpdated:
		return true
	}
	return false
}

type CardCreatedWebhookEvent struct {
	// The token of the card that was created.
	CardToken string `json:"card_token" api:"required" format:"uuid"`
	// The type of event that occurred.
	EventType CardCreatedWebhookEventEventType `json:"event_type" api:"required"`
	// The token of the card that was replaced, if the new card is a replacement card.
	ReplacementFor string                      `json:"replacement_for" api:"nullable" format:"uuid"`
	JSON           cardCreatedWebhookEventJSON `json:"-"`
}

// cardCreatedWebhookEventJSON contains the JSON metadata for the struct
// [CardCreatedWebhookEvent]
type cardCreatedWebhookEventJSON struct {
	CardToken      apijson.Field
	EventType      apijson.Field
	ReplacementFor apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardCreatedWebhookEventEventType string

const (
	CardCreatedWebhookEventEventTypeCardCreated CardCreatedWebhookEventEventType = "card.created"
)

func (r CardCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardCreatedWebhookEventEventTypeCardCreated:
		return true
	}
	return false
}

type CardConvertedWebhookEvent struct {
	// The token of the card that was created.
	CardToken string `json:"card_token" api:"required" format:"uuid"`
	// The type of event that occurred.
	EventType CardConvertedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      cardConvertedWebhookEventJSON      `json:"-"`
}

// cardConvertedWebhookEventJSON contains the JSON metadata for the struct
// [CardConvertedWebhookEvent]
type cardConvertedWebhookEventJSON struct {
	CardToken   apijson.Field
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardConvertedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardConvertedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardConvertedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardConvertedWebhookEventEventType string

const (
	CardConvertedWebhookEventEventTypeCardConverted CardConvertedWebhookEventEventType = "card.converted"
)

func (r CardConvertedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardConvertedWebhookEventEventTypeCardConverted:
		return true
	}
	return false
}

type CardPinUpdatedWebhookEvent struct {
	// The token of the card whose PIN or PIN status was updated
	CardToken string `json:"card_token" api:"required" format:"uuid"`
	// The type of event that occurred.
	EventType CardPinUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	// The card's PIN status after the update
	PinStatus CardPinUpdatedWebhookEventPinStatus `json:"pin_status" api:"required"`
	// The reason for the PIN update:
	//
	//   - `PIN_SET` - The PIN was set for the first time; `pin_status` is `OK`
	//   - `PIN_CHANGED` - The PIN was changed, including when changing a blocked PIN;
	//     `pin_status` is `OK`
	//   - `PIN_UNBLOCKED` - The PIN was unblocked without changing it; `pin_status` is
	//     `OK`
	//   - `EXCESSIVE_PIN_ATTEMPTS` - The PIN was blocked due to excessive incorrect PIN
	//     attempts; `pin_status` is `BLOCKED`
	StatusReason CardPinUpdatedWebhookEventStatusReason `json:"status_reason" api:"required"`
	JSON         cardPinUpdatedWebhookEventJSON         `json:"-"`
}

// cardPinUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [CardPinUpdatedWebhookEvent]
type cardPinUpdatedWebhookEventJSON struct {
	CardToken    apijson.Field
	EventType    apijson.Field
	PinStatus    apijson.Field
	StatusReason apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *CardPinUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardPinUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardPinUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardPinUpdatedWebhookEventEventType string

const (
	CardPinUpdatedWebhookEventEventTypeCardPinUpdated CardPinUpdatedWebhookEventEventType = "card.pin_updated"
)

func (r CardPinUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardPinUpdatedWebhookEventEventTypeCardPinUpdated:
		return true
	}
	return false
}

// The card's PIN status after the update
type CardPinUpdatedWebhookEventPinStatus string

const (
	CardPinUpdatedWebhookEventPinStatusOk      CardPinUpdatedWebhookEventPinStatus = "OK"
	CardPinUpdatedWebhookEventPinStatusBlocked CardPinUpdatedWebhookEventPinStatus = "BLOCKED"
)

func (r CardPinUpdatedWebhookEventPinStatus) IsKnown() bool {
	switch r {
	case CardPinUpdatedWebhookEventPinStatusOk, CardPinUpdatedWebhookEventPinStatusBlocked:
		return true
	}
	return false
}

// The reason for the PIN update:
//
//   - `PIN_SET` - The PIN was set for the first time; `pin_status` is `OK`
//   - `PIN_CHANGED` - The PIN was changed, including when changing a blocked PIN;
//     `pin_status` is `OK`
//   - `PIN_UNBLOCKED` - The PIN was unblocked without changing it; `pin_status` is
//     `OK`
//   - `EXCESSIVE_PIN_ATTEMPTS` - The PIN was blocked due to excessive incorrect PIN
//     attempts; `pin_status` is `BLOCKED`
type CardPinUpdatedWebhookEventStatusReason string

const (
	CardPinUpdatedWebhookEventStatusReasonPinSet               CardPinUpdatedWebhookEventStatusReason = "PIN_SET"
	CardPinUpdatedWebhookEventStatusReasonPinChanged           CardPinUpdatedWebhookEventStatusReason = "PIN_CHANGED"
	CardPinUpdatedWebhookEventStatusReasonPinUnblocked         CardPinUpdatedWebhookEventStatusReason = "PIN_UNBLOCKED"
	CardPinUpdatedWebhookEventStatusReasonExcessivePinAttempts CardPinUpdatedWebhookEventStatusReason = "EXCESSIVE_PIN_ATTEMPTS"
)

func (r CardPinUpdatedWebhookEventStatusReason) IsKnown() bool {
	switch r {
	case CardPinUpdatedWebhookEventStatusReasonPinSet, CardPinUpdatedWebhookEventStatusReasonPinChanged, CardPinUpdatedWebhookEventStatusReasonPinUnblocked, CardPinUpdatedWebhookEventStatusReasonExcessivePinAttempts:
		return true
	}
	return false
}

type CardRenewedWebhookEvent struct {
	// The type of event that occurred.
	EventType CardRenewedWebhookEventEventType `json:"event_type" api:"required"`
	// The token of the card that was renewed.
	CardToken string `json:"card_token" format:"uuid"`
	// The new expiration month of the card.
	ExpMonth string `json:"exp_month"`
	// The new expiration year of the card.
	ExpYear string `json:"exp_year"`
	// The previous expiration month of the card.
	PreviousExpMonth string `json:"previous_exp_month"`
	// The previous expiration year of the card.
	PreviousExpYear string                      `json:"previous_exp_year"`
	JSON            cardRenewedWebhookEventJSON `json:"-"`
}

// cardRenewedWebhookEventJSON contains the JSON metadata for the struct
// [CardRenewedWebhookEvent]
type cardRenewedWebhookEventJSON struct {
	EventType        apijson.Field
	CardToken        apijson.Field
	ExpMonth         apijson.Field
	ExpYear          apijson.Field
	PreviousExpMonth apijson.Field
	PreviousExpYear  apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *CardRenewedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardRenewedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardRenewedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardRenewedWebhookEventEventType string

const (
	CardRenewedWebhookEventEventTypeCardRenewed CardRenewedWebhookEventEventType = "card.renewed"
)

func (r CardRenewedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardRenewedWebhookEventEventTypeCardRenewed:
		return true
	}
	return false
}

type CardReissuedWebhookEvent struct {
	// The type of event that occurred.
	EventType CardReissuedWebhookEventEventType `json:"event_type" api:"required"`
	// The token of the card that was reissued.
	CardToken string                       `json:"card_token" format:"uuid"`
	JSON      cardReissuedWebhookEventJSON `json:"-"`
}

// cardReissuedWebhookEventJSON contains the JSON metadata for the struct
// [CardReissuedWebhookEvent]
type cardReissuedWebhookEventJSON struct {
	EventType   apijson.Field
	CardToken   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardReissuedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardReissuedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardReissuedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardReissuedWebhookEventEventType string

const (
	CardReissuedWebhookEventEventTypeCardReissued CardReissuedWebhookEventEventType = "card.reissued"
)

func (r CardReissuedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardReissuedWebhookEventEventTypeCardReissued:
		return true
	}
	return false
}

type CardShippedWebhookEvent struct {
	// The token of the bulk order associated with this card shipment, if applicable.
	BulkOrderToken string `json:"bulk_order_token" api:"required,nullable" format:"uuid"`
	// The token of the card that was shipped.
	CardToken string `json:"card_token" api:"required" format:"uuid"`
	// The type of event that occurred.
	EventType CardShippedWebhookEventEventType `json:"event_type" api:"required"`
	// The specific shipping method used to ship the card.
	ShippingMethod CardShippedWebhookEventShippingMethod `json:"shipping_method" api:"required"`
	// The tracking number of the shipment.
	TrackingNumber string                      `json:"tracking_number" api:"required,nullable"`
	JSON           cardShippedWebhookEventJSON `json:"-"`
}

// cardShippedWebhookEventJSON contains the JSON metadata for the struct
// [CardShippedWebhookEvent]
type cardShippedWebhookEventJSON struct {
	BulkOrderToken apijson.Field
	CardToken      apijson.Field
	EventType      apijson.Field
	ShippingMethod apijson.Field
	TrackingNumber apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardShippedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardShippedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardShippedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardShippedWebhookEventEventType string

const (
	CardShippedWebhookEventEventTypeCardShipped CardShippedWebhookEventEventType = "card.shipped"
)

func (r CardShippedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardShippedWebhookEventEventTypeCardShipped:
		return true
	}
	return false
}

// The specific shipping method used to ship the card.
type CardShippedWebhookEventShippingMethod string

const (
	CardShippedWebhookEventShippingMethodExUsExpeditedWithTracking             CardShippedWebhookEventShippingMethod = "Ex-US expedited with tracking"
	CardShippedWebhookEventShippingMethodExUsStandardWithTracking              CardShippedWebhookEventShippingMethod = "Ex-US standard with tracking"
	CardShippedWebhookEventShippingMethodExUsStandardWithoutTracking           CardShippedWebhookEventShippingMethod = "Ex-US standard without tracking"
	CardShippedWebhookEventShippingMethodFedEx2Days                            CardShippedWebhookEventShippingMethod = "FedEx 2 days"
	CardShippedWebhookEventShippingMethodFedExExpress                          CardShippedWebhookEventShippingMethod = "FedEx express"
	CardShippedWebhookEventShippingMethodFedExOvernight                        CardShippedWebhookEventShippingMethod = "FedEx overnight"
	CardShippedWebhookEventShippingMethodUspsPriority                          CardShippedWebhookEventShippingMethod = "USPS priority"
	CardShippedWebhookEventShippingMethodUspsWithTracking                      CardShippedWebhookEventShippingMethod = "USPS with tracking"
	CardShippedWebhookEventShippingMethodUspsWithoutTrackingEnvelope           CardShippedWebhookEventShippingMethod = "USPS without tracking envelope"
	CardShippedWebhookEventShippingMethodUspsWithoutTrackingEnvelopeNonMachine CardShippedWebhookEventShippingMethod = "USPS without tracking envelope non-machine"
	CardShippedWebhookEventShippingMethodUspsWithoutTrackingFlat               CardShippedWebhookEventShippingMethod = "USPS without tracking flat"
)

func (r CardShippedWebhookEventShippingMethod) IsKnown() bool {
	switch r {
	case CardShippedWebhookEventShippingMethodExUsExpeditedWithTracking, CardShippedWebhookEventShippingMethodExUsStandardWithTracking, CardShippedWebhookEventShippingMethodExUsStandardWithoutTracking, CardShippedWebhookEventShippingMethodFedEx2Days, CardShippedWebhookEventShippingMethodFedExExpress, CardShippedWebhookEventShippingMethodFedExOvernight, CardShippedWebhookEventShippingMethodUspsPriority, CardShippedWebhookEventShippingMethodUspsWithTracking, CardShippedWebhookEventShippingMethodUspsWithoutTrackingEnvelope, CardShippedWebhookEventShippingMethodUspsWithoutTrackingEnvelopeNonMachine, CardShippedWebhookEventShippingMethodUspsWithoutTrackingFlat:
		return true
	}
	return false
}

type CardUpdatedWebhookEvent struct {
	// The token of the card that was updated.
	CardToken string `json:"card_token" api:"required" format:"uuid"`
	// The type of event that occurred.
	EventType CardUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	// The previous values of the fields that were updated.
	PreviousFields interface{} `json:"previous_fields" api:"required"`
	// The current state of the card.
	State string                      `json:"state" api:"required"`
	JSON  cardUpdatedWebhookEventJSON `json:"-"`
}

// cardUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [CardUpdatedWebhookEvent]
type cardUpdatedWebhookEventJSON struct {
	CardToken      apijson.Field
	EventType      apijson.Field
	PreviousFields apijson.Field
	State          apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *CardUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardUpdatedWebhookEventEventType string

const (
	CardUpdatedWebhookEventEventTypeCardUpdated CardUpdatedWebhookEventEventType = "card.updated"
)

func (r CardUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardUpdatedWebhookEventEventTypeCardUpdated:
		return true
	}
	return false
}

type CardTransactionUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType CardTransactionUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      cardTransactionUpdatedWebhookEventJSON      `json:"-"`
	Transaction
}

// cardTransactionUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [CardTransactionUpdatedWebhookEvent]
type cardTransactionUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardTransactionUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardTransactionUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardTransactionUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardTransactionUpdatedWebhookEventEventType string

const (
	CardTransactionUpdatedWebhookEventEventTypeCardTransactionUpdated CardTransactionUpdatedWebhookEventEventType = "card_transaction.updated"
)

func (r CardTransactionUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardTransactionUpdatedWebhookEventEventTypeCardTransactionUpdated:
		return true
	}
	return false
}

type CardTransactionEnhancedDataCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType CardTransactionEnhancedDataCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      cardTransactionEnhancedDataCreatedWebhookEventJSON      `json:"-"`
	EnhancedData
}

// cardTransactionEnhancedDataCreatedWebhookEventJSON contains the JSON metadata
// for the struct [CardTransactionEnhancedDataCreatedWebhookEvent]
type cardTransactionEnhancedDataCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardTransactionEnhancedDataCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardTransactionEnhancedDataCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardTransactionEnhancedDataCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardTransactionEnhancedDataCreatedWebhookEventEventType string

const (
	CardTransactionEnhancedDataCreatedWebhookEventEventTypeCardTransactionEnhancedDataCreated CardTransactionEnhancedDataCreatedWebhookEventEventType = "card_transaction.enhanced_data.created"
)

func (r CardTransactionEnhancedDataCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardTransactionEnhancedDataCreatedWebhookEventEventTypeCardTransactionEnhancedDataCreated:
		return true
	}
	return false
}

type CardTransactionEnhancedDataUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType CardTransactionEnhancedDataUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      cardTransactionEnhancedDataUpdatedWebhookEventJSON      `json:"-"`
	EnhancedData
}

// cardTransactionEnhancedDataUpdatedWebhookEventJSON contains the JSON metadata
// for the struct [CardTransactionEnhancedDataUpdatedWebhookEvent]
type cardTransactionEnhancedDataUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CardTransactionEnhancedDataUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardTransactionEnhancedDataUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r CardTransactionEnhancedDataUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type CardTransactionEnhancedDataUpdatedWebhookEventEventType string

const (
	CardTransactionEnhancedDataUpdatedWebhookEventEventTypeCardTransactionEnhancedDataUpdated CardTransactionEnhancedDataUpdatedWebhookEventEventType = "card_transaction.enhanced_data.updated"
)

func (r CardTransactionEnhancedDataUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case CardTransactionEnhancedDataUpdatedWebhookEventEventTypeCardTransactionEnhancedDataUpdated:
		return true
	}
	return false
}

type ClaimCreatedWebhookEvent struct {
	// Unique identifier for the claim, in UUID format
	Token string `json:"token" api:"required" format:"uuid"`
	// Token for the account holder that filed the claim
	AccountHolderToken string `json:"account_holder_token" api:"required,nullable" format:"uuid"`
	// Token for the account associated with the claim
	AccountToken string `json:"account_token" api:"required,nullable" format:"uuid"`
	// Tokens for the cards associated with the disputed transactions
	CardTokens []string `json:"card_tokens" api:"required" format:"uuid"`
	// When the claim was created
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Transactions included in this claim
	DisputedTransactions []ClaimCreatedWebhookEventDisputedTransaction `json:"disputed_transactions" api:"required"`
	// The type of event that occurred.
	EventType ClaimCreatedWebhookEventEventType `json:"event_type" api:"required"`
	// What the client still needs to provide for the claim. The claim can be submitted
	// once `QUESTIONNAIRE` is no longer in the array. `DOCUMENTS` stays in the array,
	// before and after submission, while any required document is still outstanding
	OutstandingRequirements []ClaimCreatedWebhookEventOutstandingRequirement `json:"outstanding_requirements" api:"required"`
	// Dispute reason code provided when creating the claim
	Reason ClaimCreatedWebhookEventReason `json:"reason" api:"required"`
	// Identifier for the claim as displayed in the Lithic dashboard. Populated
	// depending on your program's setup, null otherwise. Use it to match claims
	// received through the API and webhooks to the dashboard. This is not the claim
	// `token`, which is the identifier to use in API requests
	ReferenceID string `json:"reference_id" api:"required,nullable"`
	// Current lifecycle status of the claim
	Status ClaimCreatedWebhookEventStatus `json:"status" api:"required"`
	// When the claim was submitted. Null until the claim reaches `SUBMITTED` status
	Submitted time.Time `json:"submitted" api:"required,nullable" format:"date-time"`
	// When the claim was last updated
	Updated time.Time                    `json:"updated" api:"required" format:"date-time"`
	JSON    claimCreatedWebhookEventJSON `json:"-"`
}

// claimCreatedWebhookEventJSON contains the JSON metadata for the struct
// [ClaimCreatedWebhookEvent]
type claimCreatedWebhookEventJSON struct {
	Token                   apijson.Field
	AccountHolderToken      apijson.Field
	AccountToken            apijson.Field
	CardTokens              apijson.Field
	Created                 apijson.Field
	DisputedTransactions    apijson.Field
	EventType               apijson.Field
	OutstandingRequirements apijson.Field
	Reason                  apijson.Field
	ReferenceID             apijson.Field
	Status                  apijson.Field
	Submitted               apijson.Field
	Updated                 apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *ClaimCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ClaimCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// A transaction included in a claim, along with the specific events being
// disputed.
type ClaimCreatedWebhookEventDisputedTransaction struct {
	// Tokens for the specific events within the transaction being disputed. Lithic
	// creates one dispute per event token
	EventTokens []string `json:"event_tokens" api:"required" format:"uuid"`
	// Token for the transaction being disputed, in UUID format
	TransactionToken string                                          `json:"transaction_token" api:"required" format:"uuid"`
	JSON             claimCreatedWebhookEventDisputedTransactionJSON `json:"-"`
}

// claimCreatedWebhookEventDisputedTransactionJSON contains the JSON metadata for
// the struct [ClaimCreatedWebhookEventDisputedTransaction]
type claimCreatedWebhookEventDisputedTransactionJSON struct {
	EventTokens      apijson.Field
	TransactionToken apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ClaimCreatedWebhookEventDisputedTransaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimCreatedWebhookEventDisputedTransactionJSON) RawJSON() string {
	return r.raw
}

// The type of event that occurred.
type ClaimCreatedWebhookEventEventType string

const (
	ClaimCreatedWebhookEventEventTypeClaimCreated ClaimCreatedWebhookEventEventType = "claim.created"
)

func (r ClaimCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ClaimCreatedWebhookEventEventTypeClaimCreated:
		return true
	}
	return false
}

type ClaimCreatedWebhookEventOutstandingRequirement string

const (
	ClaimCreatedWebhookEventOutstandingRequirementQuestionnaire ClaimCreatedWebhookEventOutstandingRequirement = "QUESTIONNAIRE"
	ClaimCreatedWebhookEventOutstandingRequirementDocuments     ClaimCreatedWebhookEventOutstandingRequirement = "DOCUMENTS"
)

func (r ClaimCreatedWebhookEventOutstandingRequirement) IsKnown() bool {
	switch r {
	case ClaimCreatedWebhookEventOutstandingRequirementQuestionnaire, ClaimCreatedWebhookEventOutstandingRequirementDocuments:
		return true
	}
	return false
}

// Dispute reason code provided when creating the claim
type ClaimCreatedWebhookEventReason string

const (
	ClaimCreatedWebhookEventReasonCardNotPresent           ClaimCreatedWebhookEventReason = "CARD_NOT_PRESENT"
	ClaimCreatedWebhookEventReasonCardLost                 ClaimCreatedWebhookEventReason = "CARD_LOST"
	ClaimCreatedWebhookEventReasonCardStolen               ClaimCreatedWebhookEventReason = "CARD_STOLEN"
	ClaimCreatedWebhookEventReasonCardNeverReceived        ClaimCreatedWebhookEventReason = "CARD_NEVER_RECEIVED"
	ClaimCreatedWebhookEventReasonCounterfeit              ClaimCreatedWebhookEventReason = "COUNTERFEIT"
	ClaimCreatedWebhookEventReasonAccountTakeover          ClaimCreatedWebhookEventReason = "ACCOUNT_TAKEOVER"
	ClaimCreatedWebhookEventReasonProductNotReceived       ClaimCreatedWebhookEventReason = "PRODUCT_NOT_RECEIVED"
	ClaimCreatedWebhookEventReasonNotAsDescribed           ClaimCreatedWebhookEventReason = "NOT_AS_DESCRIBED"
	ClaimCreatedWebhookEventReasonCreditNotProcessed       ClaimCreatedWebhookEventReason = "CREDIT_NOT_PROCESSED"
	ClaimCreatedWebhookEventReasonCancelledRecurring       ClaimCreatedWebhookEventReason = "CANCELLED_RECURRING"
	ClaimCreatedWebhookEventReasonPaidByOtherMeans         ClaimCreatedWebhookEventReason = "PAID_BY_OTHER_MEANS"
	ClaimCreatedWebhookEventReasonDuplicateCharge          ClaimCreatedWebhookEventReason = "DUPLICATE_CHARGE"
	ClaimCreatedWebhookEventReasonLatePresentment          ClaimCreatedWebhookEventReason = "LATE_PRESENTMENT"
	ClaimCreatedWebhookEventReasonIncorrectTransactionCode ClaimCreatedWebhookEventReason = "INCORRECT_TRANSACTION_CODE"
	ClaimCreatedWebhookEventReasonNoAuthorization          ClaimCreatedWebhookEventReason = "NO_AUTHORIZATION"
	ClaimCreatedWebhookEventReasonDeclined                 ClaimCreatedWebhookEventReason = "DECLINED"
	ClaimCreatedWebhookEventReasonIncorrectAmount          ClaimCreatedWebhookEventReason = "INCORRECT_AMOUNT"
	ClaimCreatedWebhookEventReasonAtmCashNotDispensed      ClaimCreatedWebhookEventReason = "ATM_CASH_NOT_DISPENSED"
	ClaimCreatedWebhookEventReasonAtmDepositWrongAmount    ClaimCreatedWebhookEventReason = "ATM_DEPOSIT_WRONG_AMOUNT"
	ClaimCreatedWebhookEventReasonAtmDepositMissing        ClaimCreatedWebhookEventReason = "ATM_DEPOSIT_MISSING"
)

func (r ClaimCreatedWebhookEventReason) IsKnown() bool {
	switch r {
	case ClaimCreatedWebhookEventReasonCardNotPresent, ClaimCreatedWebhookEventReasonCardLost, ClaimCreatedWebhookEventReasonCardStolen, ClaimCreatedWebhookEventReasonCardNeverReceived, ClaimCreatedWebhookEventReasonCounterfeit, ClaimCreatedWebhookEventReasonAccountTakeover, ClaimCreatedWebhookEventReasonProductNotReceived, ClaimCreatedWebhookEventReasonNotAsDescribed, ClaimCreatedWebhookEventReasonCreditNotProcessed, ClaimCreatedWebhookEventReasonCancelledRecurring, ClaimCreatedWebhookEventReasonPaidByOtherMeans, ClaimCreatedWebhookEventReasonDuplicateCharge, ClaimCreatedWebhookEventReasonLatePresentment, ClaimCreatedWebhookEventReasonIncorrectTransactionCode, ClaimCreatedWebhookEventReasonNoAuthorization, ClaimCreatedWebhookEventReasonDeclined, ClaimCreatedWebhookEventReasonIncorrectAmount, ClaimCreatedWebhookEventReasonAtmCashNotDispensed, ClaimCreatedWebhookEventReasonAtmDepositWrongAmount, ClaimCreatedWebhookEventReasonAtmDepositMissing:
		return true
	}
	return false
}

// Current lifecycle status of the claim
type ClaimCreatedWebhookEventStatus string

const (
	ClaimCreatedWebhookEventStatusInitializing ClaimCreatedWebhookEventStatus = "INITIALIZING"
	ClaimCreatedWebhookEventStatusAwaitingInfo ClaimCreatedWebhookEventStatus = "AWAITING_INFO"
	ClaimCreatedWebhookEventStatusSubmitted    ClaimCreatedWebhookEventStatus = "SUBMITTED"
	ClaimCreatedWebhookEventStatusResolved     ClaimCreatedWebhookEventStatus = "RESOLVED"
	ClaimCreatedWebhookEventStatusAbandoned    ClaimCreatedWebhookEventStatus = "ABANDONED"
)

func (r ClaimCreatedWebhookEventStatus) IsKnown() bool {
	switch r {
	case ClaimCreatedWebhookEventStatusInitializing, ClaimCreatedWebhookEventStatusAwaitingInfo, ClaimCreatedWebhookEventStatusSubmitted, ClaimCreatedWebhookEventStatusResolved, ClaimCreatedWebhookEventStatusAbandoned:
		return true
	}
	return false
}

type ClaimUpdatedWebhookEvent struct {
	// Unique identifier for the claim, in UUID format
	Token string `json:"token" api:"required" format:"uuid"`
	// Token for the account holder that filed the claim
	AccountHolderToken string `json:"account_holder_token" api:"required,nullable" format:"uuid"`
	// Token for the account associated with the claim
	AccountToken string `json:"account_token" api:"required,nullable" format:"uuid"`
	// Tokens for the cards associated with the disputed transactions
	CardTokens []string `json:"card_tokens" api:"required" format:"uuid"`
	// When the claim was created
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Transactions included in this claim
	DisputedTransactions []ClaimUpdatedWebhookEventDisputedTransaction `json:"disputed_transactions" api:"required"`
	// The type of event that occurred.
	EventType ClaimUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	// What the client still needs to provide for the claim. The claim can be submitted
	// once `QUESTIONNAIRE` is no longer in the array. `DOCUMENTS` stays in the array,
	// before and after submission, while any required document is still outstanding
	OutstandingRequirements []ClaimUpdatedWebhookEventOutstandingRequirement `json:"outstanding_requirements" api:"required"`
	// Dispute reason code provided when creating the claim
	Reason ClaimUpdatedWebhookEventReason `json:"reason" api:"required"`
	// Identifier for the claim as displayed in the Lithic dashboard. Populated
	// depending on your program's setup, null otherwise. Use it to match claims
	// received through the API and webhooks to the dashboard. This is not the claim
	// `token`, which is the identifier to use in API requests
	ReferenceID string `json:"reference_id" api:"required,nullable"`
	// Current lifecycle status of the claim
	Status ClaimUpdatedWebhookEventStatus `json:"status" api:"required"`
	// When the claim was submitted. Null until the claim reaches `SUBMITTED` status
	Submitted time.Time `json:"submitted" api:"required,nullable" format:"date-time"`
	// When the claim was last updated
	Updated time.Time                    `json:"updated" api:"required" format:"date-time"`
	JSON    claimUpdatedWebhookEventJSON `json:"-"`
}

// claimUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [ClaimUpdatedWebhookEvent]
type claimUpdatedWebhookEventJSON struct {
	Token                   apijson.Field
	AccountHolderToken      apijson.Field
	AccountToken            apijson.Field
	CardTokens              apijson.Field
	Created                 apijson.Field
	DisputedTransactions    apijson.Field
	EventType               apijson.Field
	OutstandingRequirements apijson.Field
	Reason                  apijson.Field
	ReferenceID             apijson.Field
	Status                  apijson.Field
	Submitted               apijson.Field
	Updated                 apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *ClaimUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ClaimUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// A transaction included in a claim, along with the specific events being
// disputed.
type ClaimUpdatedWebhookEventDisputedTransaction struct {
	// Tokens for the specific events within the transaction being disputed. Lithic
	// creates one dispute per event token
	EventTokens []string `json:"event_tokens" api:"required" format:"uuid"`
	// Token for the transaction being disputed, in UUID format
	TransactionToken string                                          `json:"transaction_token" api:"required" format:"uuid"`
	JSON             claimUpdatedWebhookEventDisputedTransactionJSON `json:"-"`
}

// claimUpdatedWebhookEventDisputedTransactionJSON contains the JSON metadata for
// the struct [ClaimUpdatedWebhookEventDisputedTransaction]
type claimUpdatedWebhookEventDisputedTransactionJSON struct {
	EventTokens      apijson.Field
	TransactionToken apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ClaimUpdatedWebhookEventDisputedTransaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimUpdatedWebhookEventDisputedTransactionJSON) RawJSON() string {
	return r.raw
}

// The type of event that occurred.
type ClaimUpdatedWebhookEventEventType string

const (
	ClaimUpdatedWebhookEventEventTypeClaimUpdated ClaimUpdatedWebhookEventEventType = "claim.updated"
)

func (r ClaimUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ClaimUpdatedWebhookEventEventTypeClaimUpdated:
		return true
	}
	return false
}

type ClaimUpdatedWebhookEventOutstandingRequirement string

const (
	ClaimUpdatedWebhookEventOutstandingRequirementQuestionnaire ClaimUpdatedWebhookEventOutstandingRequirement = "QUESTIONNAIRE"
	ClaimUpdatedWebhookEventOutstandingRequirementDocuments     ClaimUpdatedWebhookEventOutstandingRequirement = "DOCUMENTS"
)

func (r ClaimUpdatedWebhookEventOutstandingRequirement) IsKnown() bool {
	switch r {
	case ClaimUpdatedWebhookEventOutstandingRequirementQuestionnaire, ClaimUpdatedWebhookEventOutstandingRequirementDocuments:
		return true
	}
	return false
}

// Dispute reason code provided when creating the claim
type ClaimUpdatedWebhookEventReason string

const (
	ClaimUpdatedWebhookEventReasonCardNotPresent           ClaimUpdatedWebhookEventReason = "CARD_NOT_PRESENT"
	ClaimUpdatedWebhookEventReasonCardLost                 ClaimUpdatedWebhookEventReason = "CARD_LOST"
	ClaimUpdatedWebhookEventReasonCardStolen               ClaimUpdatedWebhookEventReason = "CARD_STOLEN"
	ClaimUpdatedWebhookEventReasonCardNeverReceived        ClaimUpdatedWebhookEventReason = "CARD_NEVER_RECEIVED"
	ClaimUpdatedWebhookEventReasonCounterfeit              ClaimUpdatedWebhookEventReason = "COUNTERFEIT"
	ClaimUpdatedWebhookEventReasonAccountTakeover          ClaimUpdatedWebhookEventReason = "ACCOUNT_TAKEOVER"
	ClaimUpdatedWebhookEventReasonProductNotReceived       ClaimUpdatedWebhookEventReason = "PRODUCT_NOT_RECEIVED"
	ClaimUpdatedWebhookEventReasonNotAsDescribed           ClaimUpdatedWebhookEventReason = "NOT_AS_DESCRIBED"
	ClaimUpdatedWebhookEventReasonCreditNotProcessed       ClaimUpdatedWebhookEventReason = "CREDIT_NOT_PROCESSED"
	ClaimUpdatedWebhookEventReasonCancelledRecurring       ClaimUpdatedWebhookEventReason = "CANCELLED_RECURRING"
	ClaimUpdatedWebhookEventReasonPaidByOtherMeans         ClaimUpdatedWebhookEventReason = "PAID_BY_OTHER_MEANS"
	ClaimUpdatedWebhookEventReasonDuplicateCharge          ClaimUpdatedWebhookEventReason = "DUPLICATE_CHARGE"
	ClaimUpdatedWebhookEventReasonLatePresentment          ClaimUpdatedWebhookEventReason = "LATE_PRESENTMENT"
	ClaimUpdatedWebhookEventReasonIncorrectTransactionCode ClaimUpdatedWebhookEventReason = "INCORRECT_TRANSACTION_CODE"
	ClaimUpdatedWebhookEventReasonNoAuthorization          ClaimUpdatedWebhookEventReason = "NO_AUTHORIZATION"
	ClaimUpdatedWebhookEventReasonDeclined                 ClaimUpdatedWebhookEventReason = "DECLINED"
	ClaimUpdatedWebhookEventReasonIncorrectAmount          ClaimUpdatedWebhookEventReason = "INCORRECT_AMOUNT"
	ClaimUpdatedWebhookEventReasonAtmCashNotDispensed      ClaimUpdatedWebhookEventReason = "ATM_CASH_NOT_DISPENSED"
	ClaimUpdatedWebhookEventReasonAtmDepositWrongAmount    ClaimUpdatedWebhookEventReason = "ATM_DEPOSIT_WRONG_AMOUNT"
	ClaimUpdatedWebhookEventReasonAtmDepositMissing        ClaimUpdatedWebhookEventReason = "ATM_DEPOSIT_MISSING"
)

func (r ClaimUpdatedWebhookEventReason) IsKnown() bool {
	switch r {
	case ClaimUpdatedWebhookEventReasonCardNotPresent, ClaimUpdatedWebhookEventReasonCardLost, ClaimUpdatedWebhookEventReasonCardStolen, ClaimUpdatedWebhookEventReasonCardNeverReceived, ClaimUpdatedWebhookEventReasonCounterfeit, ClaimUpdatedWebhookEventReasonAccountTakeover, ClaimUpdatedWebhookEventReasonProductNotReceived, ClaimUpdatedWebhookEventReasonNotAsDescribed, ClaimUpdatedWebhookEventReasonCreditNotProcessed, ClaimUpdatedWebhookEventReasonCancelledRecurring, ClaimUpdatedWebhookEventReasonPaidByOtherMeans, ClaimUpdatedWebhookEventReasonDuplicateCharge, ClaimUpdatedWebhookEventReasonLatePresentment, ClaimUpdatedWebhookEventReasonIncorrectTransactionCode, ClaimUpdatedWebhookEventReasonNoAuthorization, ClaimUpdatedWebhookEventReasonDeclined, ClaimUpdatedWebhookEventReasonIncorrectAmount, ClaimUpdatedWebhookEventReasonAtmCashNotDispensed, ClaimUpdatedWebhookEventReasonAtmDepositWrongAmount, ClaimUpdatedWebhookEventReasonAtmDepositMissing:
		return true
	}
	return false
}

// Current lifecycle status of the claim
type ClaimUpdatedWebhookEventStatus string

const (
	ClaimUpdatedWebhookEventStatusInitializing ClaimUpdatedWebhookEventStatus = "INITIALIZING"
	ClaimUpdatedWebhookEventStatusAwaitingInfo ClaimUpdatedWebhookEventStatus = "AWAITING_INFO"
	ClaimUpdatedWebhookEventStatusSubmitted    ClaimUpdatedWebhookEventStatus = "SUBMITTED"
	ClaimUpdatedWebhookEventStatusResolved     ClaimUpdatedWebhookEventStatus = "RESOLVED"
	ClaimUpdatedWebhookEventStatusAbandoned    ClaimUpdatedWebhookEventStatus = "ABANDONED"
)

func (r ClaimUpdatedWebhookEventStatus) IsKnown() bool {
	switch r {
	case ClaimUpdatedWebhookEventStatusInitializing, ClaimUpdatedWebhookEventStatusAwaitingInfo, ClaimUpdatedWebhookEventStatusSubmitted, ClaimUpdatedWebhookEventStatusResolved, ClaimUpdatedWebhookEventStatusAbandoned:
		return true
	}
	return false
}

type ClaimDocumentUploadedWebhookEvent struct {
	// Unique identifier for the document, in UUID format
	Token string `json:"token" api:"required" format:"uuid"`
	// When the document was created
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Presigned URL for downloading the uploaded document. Available once the document
	// is being validated or has been accepted (`VALIDATING` or `ACCEPTED`)
	DownloadURL string `json:"download_url" api:"required,nullable"`
	// When the download URL expires
	DownloadURLExpiresAt time.Time `json:"download_url_expires_at" api:"required,nullable" format:"date-time"`
	// The type of event that occurred.
	EventType ClaimDocumentUploadedWebhookEventEventType `json:"event_type" api:"required"`
	// Reason the document failed validation. Null unless `status` is `REJECTED`
	FailureReason ClaimDocumentUploadedWebhookEventFailureReason `json:"failure_reason" api:"required,nullable"`
	// Name provided when the upload intent was created
	Name string `json:"name" api:"required"`
	// Identifier of the document requirement this document satisfies. Null for
	// supplemental documents not tied to a specific requirement
	RequirementID string `json:"requirement_id" api:"required,nullable"`
	// Current validation status of the document
	Status ClaimDocumentUploadedWebhookEventStatus `json:"status" api:"required"`
	// When the document was last updated
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Constraints that an uploaded file must satisfy.
	UploadConstraints ClaimDocumentUploadedWebhookEventUploadConstraints `json:"upload_constraints" api:"required,nullable"`
	// Presigned URL for uploading the file via HTTP PUT. Null after the upload window
	// expires or after the document has been validated
	UploadURL string `json:"upload_url" api:"required,nullable"`
	// When the upload URL expires
	UploadURLExpiresAt time.Time                             `json:"upload_url_expires_at" api:"required,nullable" format:"date-time"`
	JSON               claimDocumentUploadedWebhookEventJSON `json:"-"`
}

// claimDocumentUploadedWebhookEventJSON contains the JSON metadata for the struct
// [ClaimDocumentUploadedWebhookEvent]
type claimDocumentUploadedWebhookEventJSON struct {
	Token                apijson.Field
	Created              apijson.Field
	DownloadURL          apijson.Field
	DownloadURLExpiresAt apijson.Field
	EventType            apijson.Field
	FailureReason        apijson.Field
	Name                 apijson.Field
	RequirementID        apijson.Field
	Status               apijson.Field
	Updated              apijson.Field
	UploadConstraints    apijson.Field
	UploadURL            apijson.Field
	UploadURLExpiresAt   apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *ClaimDocumentUploadedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimDocumentUploadedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ClaimDocumentUploadedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ClaimDocumentUploadedWebhookEventEventType string

const (
	ClaimDocumentUploadedWebhookEventEventTypeClaimDocumentUploaded ClaimDocumentUploadedWebhookEventEventType = "claim_document.uploaded"
)

func (r ClaimDocumentUploadedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ClaimDocumentUploadedWebhookEventEventTypeClaimDocumentUploaded:
		return true
	}
	return false
}

// Reason the document failed validation. Null unless `status` is `REJECTED`
type ClaimDocumentUploadedWebhookEventFailureReason string

const (
	ClaimDocumentUploadedWebhookEventFailureReasonInvalidMimeType ClaimDocumentUploadedWebhookEventFailureReason = "INVALID_MIME_TYPE"
	ClaimDocumentUploadedWebhookEventFailureReasonFileTooLarge    ClaimDocumentUploadedWebhookEventFailureReason = "FILE_TOO_LARGE"
	ClaimDocumentUploadedWebhookEventFailureReasonFileEmpty       ClaimDocumentUploadedWebhookEventFailureReason = "FILE_EMPTY"
	ClaimDocumentUploadedWebhookEventFailureReasonCorruptFile     ClaimDocumentUploadedWebhookEventFailureReason = "CORRUPT_FILE"
	ClaimDocumentUploadedWebhookEventFailureReasonOther           ClaimDocumentUploadedWebhookEventFailureReason = "OTHER"
)

func (r ClaimDocumentUploadedWebhookEventFailureReason) IsKnown() bool {
	switch r {
	case ClaimDocumentUploadedWebhookEventFailureReasonInvalidMimeType, ClaimDocumentUploadedWebhookEventFailureReasonFileTooLarge, ClaimDocumentUploadedWebhookEventFailureReasonFileEmpty, ClaimDocumentUploadedWebhookEventFailureReasonCorruptFile, ClaimDocumentUploadedWebhookEventFailureReasonOther:
		return true
	}
	return false
}

// Current validation status of the document
type ClaimDocumentUploadedWebhookEventStatus string

const (
	ClaimDocumentUploadedWebhookEventStatusPending    ClaimDocumentUploadedWebhookEventStatus = "PENDING"
	ClaimDocumentUploadedWebhookEventStatusValidating ClaimDocumentUploadedWebhookEventStatus = "VALIDATING"
	ClaimDocumentUploadedWebhookEventStatusAccepted   ClaimDocumentUploadedWebhookEventStatus = "ACCEPTED"
	ClaimDocumentUploadedWebhookEventStatusRejected   ClaimDocumentUploadedWebhookEventStatus = "REJECTED"
)

func (r ClaimDocumentUploadedWebhookEventStatus) IsKnown() bool {
	switch r {
	case ClaimDocumentUploadedWebhookEventStatusPending, ClaimDocumentUploadedWebhookEventStatusValidating, ClaimDocumentUploadedWebhookEventStatusAccepted, ClaimDocumentUploadedWebhookEventStatusRejected:
		return true
	}
	return false
}

// Constraints that an uploaded file must satisfy.
type ClaimDocumentUploadedWebhookEventUploadConstraints struct {
	// MIME types accepted for upload
	AcceptedMimeTypes []string `json:"accepted_mime_types" api:"required"`
	// Maximum file size in bytes. Null if there is no enforced size limit
	MaxSizeBytes int64                                                  `json:"max_size_bytes" api:"required,nullable"`
	JSON         claimDocumentUploadedWebhookEventUploadConstraintsJSON `json:"-"`
}

// claimDocumentUploadedWebhookEventUploadConstraintsJSON contains the JSON
// metadata for the struct [ClaimDocumentUploadedWebhookEventUploadConstraints]
type claimDocumentUploadedWebhookEventUploadConstraintsJSON struct {
	AcceptedMimeTypes apijson.Field
	MaxSizeBytes      apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *ClaimDocumentUploadedWebhookEventUploadConstraints) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimDocumentUploadedWebhookEventUploadConstraintsJSON) RawJSON() string {
	return r.raw
}

type ClaimDocumentAcceptedWebhookEvent struct {
	// Unique identifier for the document, in UUID format
	Token string `json:"token" api:"required" format:"uuid"`
	// When the document was created
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Presigned URL for downloading the uploaded document. Available once the document
	// is being validated or has been accepted (`VALIDATING` or `ACCEPTED`)
	DownloadURL string `json:"download_url" api:"required,nullable"`
	// When the download URL expires
	DownloadURLExpiresAt time.Time `json:"download_url_expires_at" api:"required,nullable" format:"date-time"`
	// The type of event that occurred.
	EventType ClaimDocumentAcceptedWebhookEventEventType `json:"event_type" api:"required"`
	// Reason the document failed validation. Null unless `status` is `REJECTED`
	FailureReason ClaimDocumentAcceptedWebhookEventFailureReason `json:"failure_reason" api:"required,nullable"`
	// Name provided when the upload intent was created
	Name string `json:"name" api:"required"`
	// Identifier of the document requirement this document satisfies. Null for
	// supplemental documents not tied to a specific requirement
	RequirementID string `json:"requirement_id" api:"required,nullable"`
	// Current validation status of the document
	Status ClaimDocumentAcceptedWebhookEventStatus `json:"status" api:"required"`
	// When the document was last updated
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Constraints that an uploaded file must satisfy.
	UploadConstraints ClaimDocumentAcceptedWebhookEventUploadConstraints `json:"upload_constraints" api:"required,nullable"`
	// Presigned URL for uploading the file via HTTP PUT. Null after the upload window
	// expires or after the document has been validated
	UploadURL string `json:"upload_url" api:"required,nullable"`
	// When the upload URL expires
	UploadURLExpiresAt time.Time                             `json:"upload_url_expires_at" api:"required,nullable" format:"date-time"`
	JSON               claimDocumentAcceptedWebhookEventJSON `json:"-"`
}

// claimDocumentAcceptedWebhookEventJSON contains the JSON metadata for the struct
// [ClaimDocumentAcceptedWebhookEvent]
type claimDocumentAcceptedWebhookEventJSON struct {
	Token                apijson.Field
	Created              apijson.Field
	DownloadURL          apijson.Field
	DownloadURLExpiresAt apijson.Field
	EventType            apijson.Field
	FailureReason        apijson.Field
	Name                 apijson.Field
	RequirementID        apijson.Field
	Status               apijson.Field
	Updated              apijson.Field
	UploadConstraints    apijson.Field
	UploadURL            apijson.Field
	UploadURLExpiresAt   apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *ClaimDocumentAcceptedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimDocumentAcceptedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ClaimDocumentAcceptedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ClaimDocumentAcceptedWebhookEventEventType string

const (
	ClaimDocumentAcceptedWebhookEventEventTypeClaimDocumentAccepted ClaimDocumentAcceptedWebhookEventEventType = "claim_document.accepted"
)

func (r ClaimDocumentAcceptedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ClaimDocumentAcceptedWebhookEventEventTypeClaimDocumentAccepted:
		return true
	}
	return false
}

// Reason the document failed validation. Null unless `status` is `REJECTED`
type ClaimDocumentAcceptedWebhookEventFailureReason string

const (
	ClaimDocumentAcceptedWebhookEventFailureReasonInvalidMimeType ClaimDocumentAcceptedWebhookEventFailureReason = "INVALID_MIME_TYPE"
	ClaimDocumentAcceptedWebhookEventFailureReasonFileTooLarge    ClaimDocumentAcceptedWebhookEventFailureReason = "FILE_TOO_LARGE"
	ClaimDocumentAcceptedWebhookEventFailureReasonFileEmpty       ClaimDocumentAcceptedWebhookEventFailureReason = "FILE_EMPTY"
	ClaimDocumentAcceptedWebhookEventFailureReasonCorruptFile     ClaimDocumentAcceptedWebhookEventFailureReason = "CORRUPT_FILE"
	ClaimDocumentAcceptedWebhookEventFailureReasonOther           ClaimDocumentAcceptedWebhookEventFailureReason = "OTHER"
)

func (r ClaimDocumentAcceptedWebhookEventFailureReason) IsKnown() bool {
	switch r {
	case ClaimDocumentAcceptedWebhookEventFailureReasonInvalidMimeType, ClaimDocumentAcceptedWebhookEventFailureReasonFileTooLarge, ClaimDocumentAcceptedWebhookEventFailureReasonFileEmpty, ClaimDocumentAcceptedWebhookEventFailureReasonCorruptFile, ClaimDocumentAcceptedWebhookEventFailureReasonOther:
		return true
	}
	return false
}

// Current validation status of the document
type ClaimDocumentAcceptedWebhookEventStatus string

const (
	ClaimDocumentAcceptedWebhookEventStatusPending    ClaimDocumentAcceptedWebhookEventStatus = "PENDING"
	ClaimDocumentAcceptedWebhookEventStatusValidating ClaimDocumentAcceptedWebhookEventStatus = "VALIDATING"
	ClaimDocumentAcceptedWebhookEventStatusAccepted   ClaimDocumentAcceptedWebhookEventStatus = "ACCEPTED"
	ClaimDocumentAcceptedWebhookEventStatusRejected   ClaimDocumentAcceptedWebhookEventStatus = "REJECTED"
)

func (r ClaimDocumentAcceptedWebhookEventStatus) IsKnown() bool {
	switch r {
	case ClaimDocumentAcceptedWebhookEventStatusPending, ClaimDocumentAcceptedWebhookEventStatusValidating, ClaimDocumentAcceptedWebhookEventStatusAccepted, ClaimDocumentAcceptedWebhookEventStatusRejected:
		return true
	}
	return false
}

// Constraints that an uploaded file must satisfy.
type ClaimDocumentAcceptedWebhookEventUploadConstraints struct {
	// MIME types accepted for upload
	AcceptedMimeTypes []string `json:"accepted_mime_types" api:"required"`
	// Maximum file size in bytes. Null if there is no enforced size limit
	MaxSizeBytes int64                                                  `json:"max_size_bytes" api:"required,nullable"`
	JSON         claimDocumentAcceptedWebhookEventUploadConstraintsJSON `json:"-"`
}

// claimDocumentAcceptedWebhookEventUploadConstraintsJSON contains the JSON
// metadata for the struct [ClaimDocumentAcceptedWebhookEventUploadConstraints]
type claimDocumentAcceptedWebhookEventUploadConstraintsJSON struct {
	AcceptedMimeTypes apijson.Field
	MaxSizeBytes      apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *ClaimDocumentAcceptedWebhookEventUploadConstraints) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimDocumentAcceptedWebhookEventUploadConstraintsJSON) RawJSON() string {
	return r.raw
}

type ClaimDocumentRejectedWebhookEvent struct {
	// Unique identifier for the document, in UUID format
	Token string `json:"token" api:"required" format:"uuid"`
	// When the document was created
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Presigned URL for downloading the uploaded document. Available once the document
	// is being validated or has been accepted (`VALIDATING` or `ACCEPTED`)
	DownloadURL string `json:"download_url" api:"required,nullable"`
	// When the download URL expires
	DownloadURLExpiresAt time.Time `json:"download_url_expires_at" api:"required,nullable" format:"date-time"`
	// The type of event that occurred.
	EventType ClaimDocumentRejectedWebhookEventEventType `json:"event_type" api:"required"`
	// Reason the document failed validation. Null unless `status` is `REJECTED`
	FailureReason ClaimDocumentRejectedWebhookEventFailureReason `json:"failure_reason" api:"required,nullable"`
	// Name provided when the upload intent was created
	Name string `json:"name" api:"required"`
	// Identifier of the document requirement this document satisfies. Null for
	// supplemental documents not tied to a specific requirement
	RequirementID string `json:"requirement_id" api:"required,nullable"`
	// Current validation status of the document
	Status ClaimDocumentRejectedWebhookEventStatus `json:"status" api:"required"`
	// When the document was last updated
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Constraints that an uploaded file must satisfy.
	UploadConstraints ClaimDocumentRejectedWebhookEventUploadConstraints `json:"upload_constraints" api:"required,nullable"`
	// Presigned URL for uploading the file via HTTP PUT. Null after the upload window
	// expires or after the document has been validated
	UploadURL string `json:"upload_url" api:"required,nullable"`
	// When the upload URL expires
	UploadURLExpiresAt time.Time                             `json:"upload_url_expires_at" api:"required,nullable" format:"date-time"`
	JSON               claimDocumentRejectedWebhookEventJSON `json:"-"`
}

// claimDocumentRejectedWebhookEventJSON contains the JSON metadata for the struct
// [ClaimDocumentRejectedWebhookEvent]
type claimDocumentRejectedWebhookEventJSON struct {
	Token                apijson.Field
	Created              apijson.Field
	DownloadURL          apijson.Field
	DownloadURLExpiresAt apijson.Field
	EventType            apijson.Field
	FailureReason        apijson.Field
	Name                 apijson.Field
	RequirementID        apijson.Field
	Status               apijson.Field
	Updated              apijson.Field
	UploadConstraints    apijson.Field
	UploadURL            apijson.Field
	UploadURLExpiresAt   apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *ClaimDocumentRejectedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimDocumentRejectedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ClaimDocumentRejectedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ClaimDocumentRejectedWebhookEventEventType string

const (
	ClaimDocumentRejectedWebhookEventEventTypeClaimDocumentRejected ClaimDocumentRejectedWebhookEventEventType = "claim_document.rejected"
)

func (r ClaimDocumentRejectedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ClaimDocumentRejectedWebhookEventEventTypeClaimDocumentRejected:
		return true
	}
	return false
}

// Reason the document failed validation. Null unless `status` is `REJECTED`
type ClaimDocumentRejectedWebhookEventFailureReason string

const (
	ClaimDocumentRejectedWebhookEventFailureReasonInvalidMimeType ClaimDocumentRejectedWebhookEventFailureReason = "INVALID_MIME_TYPE"
	ClaimDocumentRejectedWebhookEventFailureReasonFileTooLarge    ClaimDocumentRejectedWebhookEventFailureReason = "FILE_TOO_LARGE"
	ClaimDocumentRejectedWebhookEventFailureReasonFileEmpty       ClaimDocumentRejectedWebhookEventFailureReason = "FILE_EMPTY"
	ClaimDocumentRejectedWebhookEventFailureReasonCorruptFile     ClaimDocumentRejectedWebhookEventFailureReason = "CORRUPT_FILE"
	ClaimDocumentRejectedWebhookEventFailureReasonOther           ClaimDocumentRejectedWebhookEventFailureReason = "OTHER"
)

func (r ClaimDocumentRejectedWebhookEventFailureReason) IsKnown() bool {
	switch r {
	case ClaimDocumentRejectedWebhookEventFailureReasonInvalidMimeType, ClaimDocumentRejectedWebhookEventFailureReasonFileTooLarge, ClaimDocumentRejectedWebhookEventFailureReasonFileEmpty, ClaimDocumentRejectedWebhookEventFailureReasonCorruptFile, ClaimDocumentRejectedWebhookEventFailureReasonOther:
		return true
	}
	return false
}

// Current validation status of the document
type ClaimDocumentRejectedWebhookEventStatus string

const (
	ClaimDocumentRejectedWebhookEventStatusPending    ClaimDocumentRejectedWebhookEventStatus = "PENDING"
	ClaimDocumentRejectedWebhookEventStatusValidating ClaimDocumentRejectedWebhookEventStatus = "VALIDATING"
	ClaimDocumentRejectedWebhookEventStatusAccepted   ClaimDocumentRejectedWebhookEventStatus = "ACCEPTED"
	ClaimDocumentRejectedWebhookEventStatusRejected   ClaimDocumentRejectedWebhookEventStatus = "REJECTED"
)

func (r ClaimDocumentRejectedWebhookEventStatus) IsKnown() bool {
	switch r {
	case ClaimDocumentRejectedWebhookEventStatusPending, ClaimDocumentRejectedWebhookEventStatusValidating, ClaimDocumentRejectedWebhookEventStatusAccepted, ClaimDocumentRejectedWebhookEventStatusRejected:
		return true
	}
	return false
}

// Constraints that an uploaded file must satisfy.
type ClaimDocumentRejectedWebhookEventUploadConstraints struct {
	// MIME types accepted for upload
	AcceptedMimeTypes []string `json:"accepted_mime_types" api:"required"`
	// Maximum file size in bytes. Null if there is no enforced size limit
	MaxSizeBytes int64                                                  `json:"max_size_bytes" api:"required,nullable"`
	JSON         claimDocumentRejectedWebhookEventUploadConstraintsJSON `json:"-"`
}

// claimDocumentRejectedWebhookEventUploadConstraintsJSON contains the JSON
// metadata for the struct [ClaimDocumentRejectedWebhookEventUploadConstraints]
type claimDocumentRejectedWebhookEventUploadConstraintsJSON struct {
	AcceptedMimeTypes apijson.Field
	MaxSizeBytes      apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *ClaimDocumentRejectedWebhookEventUploadConstraints) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r claimDocumentRejectedWebhookEventUploadConstraintsJSON) RawJSON() string {
	return r.raw
}

// Payload for digital wallet tokenization approval requests. Used for both the
// decisioning responder request (sent to the customer's endpoint for a real-time
// decision) and the subsequent webhook event (sent after the decision is made).
// Fields like customer_tokenization_decision, tokenization_decline_reasons,
// tokenization_tfa_reasons, and rule_results are only populated in the webhook
// event, not in the initial decisioning request.
type DigitalWalletTokenizationApprovalRequestWebhookEvent struct {
	// Unique identifier for the user tokenizing a card
	AccountToken string `json:"account_token" api:"required"`
	// Unique identifier for the card being tokenized
	CardToken string `json:"card_token" api:"required"`
	// Indicate when the request was received from Mastercard or Visa
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Contains the metadata for the digital wallet being tokenized.
	DigitalWalletTokenMetadata TokenMetadata `json:"digital_wallet_token_metadata" api:"required"`
	// The name of this event
	EventType DigitalWalletTokenizationApprovalRequestWebhookEventEventType `json:"event_type" api:"required"`
	// Whether Lithic decisioned on the token, and if so, what the decision was.
	// APPROVED/VERIFICATION_REQUIRED/DENIED.
	IssuerDecision DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecision `json:"issuer_decision" api:"required"`
	// The channel through which the tokenization was made.
	TokenizationChannel DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationChannel `json:"tokenization_channel" api:"required"`
	// Unique identifier for the digital wallet token attempt
	TokenizationToken     string                `json:"tokenization_token" api:"required"`
	WalletDecisioningInfo WalletDecisioningInfo `json:"wallet_decisioning_info" api:"required"`
	// Contains the metadata for the customer tokenization decision.
	CustomerTokenizationDecision DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecision `json:"customer_tokenization_decision" api:"nullable"`
	Device                       Device                                                                           `json:"device"`
	// Results from rules that were evaluated for this tokenization. Only populated in
	// webhook events, not in the initial decisioning request
	RuleResults []TokenizationRuleResult `json:"rule_results"`
	// List of reasons why the tokenization was declined. Only populated in webhook
	// events, not in the initial decisioning request
	TokenizationDeclineReasons []TokenizationDeclineReason `json:"tokenization_decline_reasons"`
	// The source of the tokenization.
	TokenizationSource DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSource `json:"tokenization_source"`
	// List of reasons why two-factor authentication was required. Only populated in
	// webhook events, not in the initial decisioning request
	TokenizationTfaReasons []TokenizationTfaReason                                  `json:"tokenization_tfa_reasons"`
	JSON                   digitalWalletTokenizationApprovalRequestWebhookEventJSON `json:"-"`
}

// digitalWalletTokenizationApprovalRequestWebhookEventJSON contains the JSON
// metadata for the struct [DigitalWalletTokenizationApprovalRequestWebhookEvent]
type digitalWalletTokenizationApprovalRequestWebhookEventJSON struct {
	AccountToken                 apijson.Field
	CardToken                    apijson.Field
	Created                      apijson.Field
	DigitalWalletTokenMetadata   apijson.Field
	EventType                    apijson.Field
	IssuerDecision               apijson.Field
	TokenizationChannel          apijson.Field
	TokenizationToken            apijson.Field
	WalletDecisioningInfo        apijson.Field
	CustomerTokenizationDecision apijson.Field
	Device                       apijson.Field
	RuleResults                  apijson.Field
	TokenizationDeclineReasons   apijson.Field
	TokenizationSource           apijson.Field
	TokenizationTfaReasons       apijson.Field
	raw                          string
	ExtraFields                  map[string]apijson.Field
}

func (r *DigitalWalletTokenizationApprovalRequestWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalWalletTokenizationApprovalRequestWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DigitalWalletTokenizationApprovalRequestWebhookEvent) implementsParsedWebhookEvent() {}

// The name of this event
type DigitalWalletTokenizationApprovalRequestWebhookEventEventType string

const (
	DigitalWalletTokenizationApprovalRequestWebhookEventEventTypeDigitalWalletTokenizationApprovalRequest DigitalWalletTokenizationApprovalRequestWebhookEventEventType = "digital_wallet.tokenization_approval_request"
)

func (r DigitalWalletTokenizationApprovalRequestWebhookEventEventType) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationApprovalRequestWebhookEventEventTypeDigitalWalletTokenizationApprovalRequest:
		return true
	}
	return false
}

// Whether Lithic decisioned on the token, and if so, what the decision was.
// APPROVED/VERIFICATION_REQUIRED/DENIED.
type DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecision string

const (
	DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecisionApproved             DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecision = "APPROVED"
	DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecisionDenied               DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecision = "DENIED"
	DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecisionVerificationRequired DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecision = "VERIFICATION_REQUIRED"
)

func (r DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecision) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecisionApproved, DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecisionDenied, DigitalWalletTokenizationApprovalRequestWebhookEventIssuerDecisionVerificationRequired:
		return true
	}
	return false
}

// The channel through which the tokenization was made.
type DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationChannel string

const (
	DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationChannelDigitalWallet DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationChannel = "DIGITAL_WALLET"
	DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationChannelMerchant      DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationChannel = "MERCHANT"
)

func (r DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationChannel) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationChannelDigitalWallet, DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationChannelMerchant:
		return true
	}
	return false
}

// Contains the metadata for the customer tokenization decision.
type DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecision struct {
	// The outcome of the customer's decision
	Outcome DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome `json:"outcome" api:"required"`
	// The customer's subscribed URL
	ResponderURL string `json:"responder_url" api:"required"`
	// Time in ms it took for the customer's URL to respond
	Latency string `json:"latency"`
	// The response code that the customer provided
	ResponseCode string                                                                               `json:"response_code"`
	JSON         digitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionJSON `json:"-"`
}

// digitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionJSON
// contains the JSON metadata for the struct
// [DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecision]
type digitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionJSON struct {
	Outcome      apijson.Field
	ResponderURL apijson.Field
	Latency      apijson.Field
	ResponseCode apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionJSON) RawJSON() string {
	return r.raw
}

// The outcome of the customer's decision
type DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome string

const (
	DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeApproved                        DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "APPROVED"
	DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeDeclined                        DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "DECLINED"
	DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeError                           DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "ERROR"
	DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeInvalidResponse                 DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "INVALID_RESPONSE"
	DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeRequireAdditionalAuthentication DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "REQUIRE_ADDITIONAL_AUTHENTICATION"
	DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeTimeout                         DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "TIMEOUT"
)

func (r DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeApproved, DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeDeclined, DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeError, DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeInvalidResponse, DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeRequireAdditionalAuthentication, DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeTimeout:
		return true
	}
	return false
}

// The source of the tokenization.
type DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSource string

const (
	DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceAccountOnFile   DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSource = "ACCOUNT_ON_FILE"
	DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceContactlessTap  DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSource = "CONTACTLESS_TAP"
	DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceManualProvision DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSource = "MANUAL_PROVISION"
	DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourcePushProvision   DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSource = "PUSH_PROVISION"
	DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceToken           DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSource = "TOKEN"
	DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceUnknown         DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSource = "UNKNOWN"
)

func (r DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSource) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceAccountOnFile, DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceContactlessTap, DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceManualProvision, DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourcePushProvision, DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceToken, DigitalWalletTokenizationApprovalRequestWebhookEventTokenizationSourceUnknown:
		return true
	}
	return false
}

type DigitalWalletTokenizationResultWebhookEvent struct {
	// Account token
	AccountToken string `json:"account_token" api:"required"`
	// Card token
	CardToken string `json:"card_token" api:"required"`
	// Created date
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// The type of event that occurred.
	EventType DigitalWalletTokenizationResultWebhookEventEventType `json:"event_type" api:"required"`
	// The result of the tokenization request.
	TokenizationResultDetails DigitalWalletTokenizationResultWebhookEventTokenizationResultDetails `json:"tokenization_result_details" api:"required"`
	// Tokenization token
	TokenizationToken string                                          `json:"tokenization_token" api:"required"`
	JSON              digitalWalletTokenizationResultWebhookEventJSON `json:"-"`
}

// digitalWalletTokenizationResultWebhookEventJSON contains the JSON metadata for
// the struct [DigitalWalletTokenizationResultWebhookEvent]
type digitalWalletTokenizationResultWebhookEventJSON struct {
	AccountToken              apijson.Field
	CardToken                 apijson.Field
	Created                   apijson.Field
	EventType                 apijson.Field
	TokenizationResultDetails apijson.Field
	TokenizationToken         apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *DigitalWalletTokenizationResultWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalWalletTokenizationResultWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DigitalWalletTokenizationResultWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type DigitalWalletTokenizationResultWebhookEventEventType string

const (
	DigitalWalletTokenizationResultWebhookEventEventTypeDigitalWalletTokenizationResult DigitalWalletTokenizationResultWebhookEventEventType = "digital_wallet.tokenization_result"
)

func (r DigitalWalletTokenizationResultWebhookEventEventType) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationResultWebhookEventEventTypeDigitalWalletTokenizationResult:
		return true
	}
	return false
}

// The result of the tokenization request.
type DigitalWalletTokenizationResultWebhookEventTokenizationResultDetails struct {
	// Lithic's tokenization decision.
	IssuerDecision string `json:"issuer_decision" api:"required"`
	// List of reasons why the tokenization was declined
	TokenizationDeclineReasons []DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason `json:"tokenization_decline_reasons" api:"required"`
	// The customer's tokenization decision if applicable.
	CustomerDecision string `json:"customer_decision" api:"nullable"`
	// Results from rules that were evaluated for this tokenization
	RuleResults []TokenizationRuleResult `json:"rule_results"`
	// An RFC 3339 timestamp indicating when the tokenization succeeded.
	TokenActivatedDateTime time.Time `json:"token_activated_date_time" api:"nullable" format:"date-time"`
	// List of reasons why two-factor authentication was required
	TokenizationTfaReasons []TokenizationTfaReason `json:"tokenization_tfa_reasons"`
	// The wallet's recommended decision.
	WalletDecision string                                                                   `json:"wallet_decision" api:"nullable"`
	JSON           digitalWalletTokenizationResultWebhookEventTokenizationResultDetailsJSON `json:"-"`
}

// digitalWalletTokenizationResultWebhookEventTokenizationResultDetailsJSON
// contains the JSON metadata for the struct
// [DigitalWalletTokenizationResultWebhookEventTokenizationResultDetails]
type digitalWalletTokenizationResultWebhookEventTokenizationResultDetailsJSON struct {
	IssuerDecision             apijson.Field
	TokenizationDeclineReasons apijson.Field
	CustomerDecision           apijson.Field
	RuleResults                apijson.Field
	TokenActivatedDateTime     apijson.Field
	TokenizationTfaReasons     apijson.Field
	WalletDecision             apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *DigitalWalletTokenizationResultWebhookEventTokenizationResultDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalWalletTokenizationResultWebhookEventTokenizationResultDetailsJSON) RawJSON() string {
	return r.raw
}

type DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason string

const (
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonAccountScore1                  DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "ACCOUNT_SCORE_1"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonAllWalletDeclineReasonsPresent DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "ALL_WALLET_DECLINE_REASONS_PRESENT"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardExpiryMonthMismatch        DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CARD_EXPIRY_MONTH_MISMATCH"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardExpiryYearMismatch         DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CARD_EXPIRY_YEAR_MISMATCH"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardInvalidState               DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CARD_INVALID_STATE"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCustomerRedPath                DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CUSTOMER_RED_PATH"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCvcMismatch                    DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CVC_MISMATCH"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonDeviceScore1                   DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "DEVICE_SCORE_1"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonGenericDecline                 DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "GENERIC_DECLINE"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonInvalidCustomerResponse        DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "INVALID_CUSTOMER_RESPONSE"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonNetworkFailure                 DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "NETWORK_FAILURE"
	DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonWalletRecommendedDecisionRed   DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "WALLET_RECOMMENDED_DECISION_RED"
)

func (r DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonAccountScore1, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonAllWalletDeclineReasonsPresent, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardExpiryMonthMismatch, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardExpiryYearMismatch, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardInvalidState, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCustomerRedPath, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCvcMismatch, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonDeviceScore1, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonGenericDecline, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonInvalidCustomerResponse, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonNetworkFailure, DigitalWalletTokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonWalletRecommendedDecisionRed:
		return true
	}
	return false
}

type DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEvent struct {
	// Unique identifier for the user tokenizing a card
	AccountToken     string                                                                           `json:"account_token" api:"required"`
	ActivationMethod DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod `json:"activation_method" api:"required"`
	// Authentication code to provide to the user tokenizing a card.
	AuthenticationCode string `json:"authentication_code" api:"required"`
	// Unique identifier for the card being tokenized
	CardToken string `json:"card_token" api:"required"`
	// Indicate when the request was received from Mastercard or Visa
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// The type of event that occurred.
	EventType DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventEventType `json:"event_type" api:"required"`
	// Unique identifier for the tokenization
	TokenizationToken string                                                               `json:"tokenization_token" api:"required"`
	JSON              digitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventJSON `json:"-"`
}

// digitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventJSON contains
// the JSON metadata for the struct
// [DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEvent]
type digitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventJSON struct {
	AccountToken       apijson.Field
	ActivationMethod   apijson.Field
	AuthenticationCode apijson.Field
	CardToken          apijson.Field
	Created            apijson.Field
	EventType          apijson.Field
	TokenizationToken  apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEvent) implementsParsedWebhookEvent() {
}

type DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod struct {
	// The communication method that the user has selected to use to receive the
	// authentication code. Supported Values: Sms = "TEXT_TO_CARDHOLDER_NUMBER". Email
	// = "EMAIL_TO_CARDHOLDER_ADDRESS"
	Type DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType `json:"type" api:"required"`
	// The location where the user wants to receive the authentication code. The format
	// depends on the ActivationMethod.Type field. If Type is Email, the Value will be
	// the email address. If the Type is Sms, the Value will be the phone number.
	Value string                                                                               `json:"value" api:"required"`
	JSON  digitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodJSON `json:"-"`
}

// digitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodJSON
// contains the JSON metadata for the struct
// [DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod]
type digitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodJSON struct {
	Type        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodJSON) RawJSON() string {
	return r.raw
}

// The communication method that the user has selected to use to receive the
// authentication code. Supported Values: Sms = "TEXT_TO_CARDHOLDER_NUMBER". Email
// = "EMAIL_TO_CARDHOLDER_ADDRESS"
type DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType string

const (
	DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodTypeEmailToCardholderAddress DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType = "EMAIL_TO_CARDHOLDER_ADDRESS"
	DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodTypeTextToCardholderNumber   DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType = "TEXT_TO_CARDHOLDER_NUMBER"
)

func (r DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodTypeEmailToCardholderAddress, DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodTypeTextToCardholderNumber:
		return true
	}
	return false
}

// The type of event that occurred.
type DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventEventType string

const (
	DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventEventTypeDigitalWalletTokenizationTwoFactorAuthenticationCode DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventEventType = "digital_wallet.tokenization_two_factor_authentication_code"
)

func (r DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventEventType) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventEventTypeDigitalWalletTokenizationTwoFactorAuthenticationCode:
		return true
	}
	return false
}

type DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEvent struct {
	// Unique identifier for the user tokenizing a card
	AccountToken     string                                                                               `json:"account_token" api:"required"`
	ActivationMethod DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod `json:"activation_method" api:"required"`
	// Unique identifier for the card being tokenized
	CardToken string `json:"card_token" api:"required"`
	// Indicate when the request was received from Mastercard or Visa
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// The type of event that occurred.
	EventType DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventEventType `json:"event_type" api:"required"`
	// Unique identifier for the tokenization
	TokenizationToken string                                                                   `json:"tokenization_token" api:"required"`
	JSON              digitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventJSON `json:"-"`
}

// digitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventJSON
// contains the JSON metadata for the struct
// [DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEvent]
type digitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventJSON struct {
	AccountToken      apijson.Field
	ActivationMethod  apijson.Field
	CardToken         apijson.Field
	Created           apijson.Field
	EventType         apijson.Field
	TokenizationToken apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEvent) implementsParsedWebhookEvent() {
}

type DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod struct {
	// The communication method that the user has selected to use to receive the
	// authentication code. Supported Values: Sms = "TEXT_TO_CARDHOLDER_NUMBER". Email
	// = "EMAIL_TO_CARDHOLDER_ADDRESS"
	Type DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType `json:"type" api:"required"`
	// The location to which the authentication code was sent. The format depends on
	// the ActivationMethod.Type field. If Type is Email, the Value will be the email
	// address. If the Type is Sms, the Value will be the phone number.
	Value string                                                                                   `json:"value" api:"required"`
	JSON  digitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodJSON `json:"-"`
}

// digitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodJSON
// contains the JSON metadata for the struct
// [DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod]
type digitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodJSON struct {
	Type        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodJSON) RawJSON() string {
	return r.raw
}

// The communication method that the user has selected to use to receive the
// authentication code. Supported Values: Sms = "TEXT_TO_CARDHOLDER_NUMBER". Email
// = "EMAIL_TO_CARDHOLDER_ADDRESS"
type DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType string

const (
	DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodTypeEmailToCardholderAddress DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType = "EMAIL_TO_CARDHOLDER_ADDRESS"
	DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodTypeTextToCardholderNumber   DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType = "TEXT_TO_CARDHOLDER_NUMBER"
)

func (r DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodTypeEmailToCardholderAddress, DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodTypeTextToCardholderNumber:
		return true
	}
	return false
}

// The type of event that occurred.
type DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventEventType string

const (
	DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventEventTypeDigitalWalletTokenizationTwoFactorAuthenticationCodeSent DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventEventType = "digital_wallet.tokenization_two_factor_authentication_code_sent"
)

func (r DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventEventType) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventEventTypeDigitalWalletTokenizationTwoFactorAuthenticationCodeSent:
		return true
	}
	return false
}

type DigitalWalletTokenizationUpdatedWebhookEvent struct {
	// Account token
	AccountToken string `json:"account_token" api:"required"`
	// Card token
	CardToken string `json:"card_token" api:"required"`
	// Created date
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// The type of event that occurred.
	EventType    DigitalWalletTokenizationUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	Tokenization Tokenization                                          `json:"tokenization" api:"required"`
	JSON         digitalWalletTokenizationUpdatedWebhookEventJSON      `json:"-"`
}

// digitalWalletTokenizationUpdatedWebhookEventJSON contains the JSON metadata for
// the struct [DigitalWalletTokenizationUpdatedWebhookEvent]
type digitalWalletTokenizationUpdatedWebhookEventJSON struct {
	AccountToken apijson.Field
	CardToken    apijson.Field
	Created      apijson.Field
	EventType    apijson.Field
	Tokenization apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *DigitalWalletTokenizationUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r digitalWalletTokenizationUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DigitalWalletTokenizationUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type DigitalWalletTokenizationUpdatedWebhookEventEventType string

const (
	DigitalWalletTokenizationUpdatedWebhookEventEventTypeDigitalWalletTokenizationUpdated DigitalWalletTokenizationUpdatedWebhookEventEventType = "digital_wallet.tokenization_updated"
)

func (r DigitalWalletTokenizationUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case DigitalWalletTokenizationUpdatedWebhookEventEventTypeDigitalWalletTokenizationUpdated:
		return true
	}
	return false
}

// Dispute.
type DisputeUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType DisputeUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      disputeUpdatedWebhookEventJSON      `json:"-"`
	Dispute
}

// disputeUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [DisputeUpdatedWebhookEvent]
type disputeUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type DisputeUpdatedWebhookEventEventType string

const (
	DisputeUpdatedWebhookEventEventTypeDisputeUpdated DisputeUpdatedWebhookEventEventType = "dispute.updated"
)

func (r DisputeUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case DisputeUpdatedWebhookEventEventTypeDisputeUpdated:
		return true
	}
	return false
}

// Dispute evidence.
type DisputeEvidenceUploadFailedWebhookEvent struct {
	// The type of event that occurred.
	EventType DisputeEvidenceUploadFailedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      disputeEvidenceUploadFailedWebhookEventJSON      `json:"-"`
	DisputeEvidence
}

// disputeEvidenceUploadFailedWebhookEventJSON contains the JSON metadata for the
// struct [DisputeEvidenceUploadFailedWebhookEvent]
type disputeEvidenceUploadFailedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeEvidenceUploadFailedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeEvidenceUploadFailedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeEvidenceUploadFailedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type DisputeEvidenceUploadFailedWebhookEventEventType string

const (
	DisputeEvidenceUploadFailedWebhookEventEventTypeDisputeEvidenceUploadFailed DisputeEvidenceUploadFailedWebhookEventEventType = "dispute_evidence.upload_failed"
)

func (r DisputeEvidenceUploadFailedWebhookEventEventType) IsKnown() bool {
	switch r {
	case DisputeEvidenceUploadFailedWebhookEventEventTypeDisputeEvidenceUploadFailed:
		return true
	}
	return false
}

type EmbedSessionGeneratedWebhookEvent struct {
	// The token of the account associated with the card
	AccountToken string `json:"account_token" api:"required" format:"uuid"`
	// The token of the card associated with the embed session
	CardToken string `json:"card_token" api:"required" format:"uuid"`
	// Details about the request that generated the embed session
	DeviceDetails EmbedSessionGeneratedWebhookEventDeviceDetails `json:"device_details" api:"required"`
	// The type of event
	EventType EmbedSessionGeneratedWebhookEventEventType `json:"event_type" api:"required"`
	// The identifier shared by webhook events for the same embed session.
	SessionID string `json:"session_id" api:"required" format:"uuid"`
	// The type of embed session that was generated
	SessionType EmbedSessionGeneratedWebhookEventSessionType `json:"session_type" api:"required"`
	JSON        embedSessionGeneratedWebhookEventJSON        `json:"-"`
}

// embedSessionGeneratedWebhookEventJSON contains the JSON metadata for the struct
// [EmbedSessionGeneratedWebhookEvent]
type embedSessionGeneratedWebhookEventJSON struct {
	AccountToken  apijson.Field
	CardToken     apijson.Field
	DeviceDetails apijson.Field
	EventType     apijson.Field
	SessionID     apijson.Field
	SessionType   apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *EmbedSessionGeneratedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r embedSessionGeneratedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r EmbedSessionGeneratedWebhookEvent) implementsParsedWebhookEvent() {}

// Details about the request that generated the embed session
type EmbedSessionGeneratedWebhookEventDeviceDetails struct {
	// The IP address recorded for the request that generated the event
	IPAddress string                                             `json:"ip_address" api:"required"`
	JSON      embedSessionGeneratedWebhookEventDeviceDetailsJSON `json:"-"`
}

// embedSessionGeneratedWebhookEventDeviceDetailsJSON contains the JSON metadata
// for the struct [EmbedSessionGeneratedWebhookEventDeviceDetails]
type embedSessionGeneratedWebhookEventDeviceDetailsJSON struct {
	IPAddress   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EmbedSessionGeneratedWebhookEventDeviceDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r embedSessionGeneratedWebhookEventDeviceDetailsJSON) RawJSON() string {
	return r.raw
}

// The type of event
type EmbedSessionGeneratedWebhookEventEventType string

const (
	EmbedSessionGeneratedWebhookEventEventTypeEmbedSessionGenerated EmbedSessionGeneratedWebhookEventEventType = "embed.session_generated"
)

func (r EmbedSessionGeneratedWebhookEventEventType) IsKnown() bool {
	switch r {
	case EmbedSessionGeneratedWebhookEventEventTypeEmbedSessionGenerated:
		return true
	}
	return false
}

// The type of embed session that was generated
type EmbedSessionGeneratedWebhookEventSessionType string

const (
	EmbedSessionGeneratedWebhookEventSessionTypeCardEmbed       EmbedSessionGeneratedWebhookEventSessionType = "CARD_EMBED"
	EmbedSessionGeneratedWebhookEventSessionTypePinSettingEmbed EmbedSessionGeneratedWebhookEventSessionType = "PIN_SETTING_EMBED"
)

func (r EmbedSessionGeneratedWebhookEventSessionType) IsKnown() bool {
	switch r {
	case EmbedSessionGeneratedWebhookEventSessionTypeCardEmbed, EmbedSessionGeneratedWebhookEventSessionTypePinSettingEmbed:
		return true
	}
	return false
}

type EmbedViewedWebhookEvent struct {
	// The token of the account associated with the card
	AccountToken string `json:"account_token" api:"required" format:"uuid"`
	// The token of the card whose details were revealed
	CardToken string `json:"card_token" api:"required" format:"uuid"`
	// Details about the request that revealed the card detail
	DeviceDetails EmbedViewedWebhookEventDeviceDetails `json:"device_details" api:"required"`
	// The type of card detail that was revealed
	EmbedType EmbedViewedWebhookEventEmbedType `json:"embed_type" api:"required"`
	// The type of event
	EventType EmbedViewedWebhookEventEventType `json:"event_type" api:"required"`
	// The identifier shared by webhook events for the same embed session.
	SessionID string                      `json:"session_id" api:"required" format:"uuid"`
	JSON      embedViewedWebhookEventJSON `json:"-"`
}

// embedViewedWebhookEventJSON contains the JSON metadata for the struct
// [EmbedViewedWebhookEvent]
type embedViewedWebhookEventJSON struct {
	AccountToken  apijson.Field
	CardToken     apijson.Field
	DeviceDetails apijson.Field
	EmbedType     apijson.Field
	EventType     apijson.Field
	SessionID     apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *EmbedViewedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r embedViewedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r EmbedViewedWebhookEvent) implementsParsedWebhookEvent() {}

// Details about the request that revealed the card detail
type EmbedViewedWebhookEventDeviceDetails struct {
	// The IP address recorded for the request that generated the event
	IPAddress string                                   `json:"ip_address" api:"required"`
	JSON      embedViewedWebhookEventDeviceDetailsJSON `json:"-"`
}

// embedViewedWebhookEventDeviceDetailsJSON contains the JSON metadata for the
// struct [EmbedViewedWebhookEventDeviceDetails]
type embedViewedWebhookEventDeviceDetailsJSON struct {
	IPAddress   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *EmbedViewedWebhookEventDeviceDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r embedViewedWebhookEventDeviceDetailsJSON) RawJSON() string {
	return r.raw
}

// The type of card detail that was revealed
type EmbedViewedWebhookEventEmbedType string

const (
	EmbedViewedWebhookEventEmbedTypePan      EmbedViewedWebhookEventEmbedType = "PAN"
	EmbedViewedWebhookEventEmbedTypeCvv      EmbedViewedWebhookEventEmbedType = "CVV"
	EmbedViewedWebhookEventEmbedTypeExpMonth EmbedViewedWebhookEventEmbedType = "EXP_MONTH"
	EmbedViewedWebhookEventEmbedTypeExpYear  EmbedViewedWebhookEventEmbedType = "EXP_YEAR"
)

func (r EmbedViewedWebhookEventEmbedType) IsKnown() bool {
	switch r {
	case EmbedViewedWebhookEventEmbedTypePan, EmbedViewedWebhookEventEmbedTypeCvv, EmbedViewedWebhookEventEmbedTypeExpMonth, EmbedViewedWebhookEventEmbedTypeExpYear:
		return true
	}
	return false
}

// The type of event
type EmbedViewedWebhookEventEventType string

const (
	EmbedViewedWebhookEventEventTypeEmbedViewed EmbedViewedWebhookEventEventType = "embed.viewed"
)

func (r EmbedViewedWebhookEventEventType) IsKnown() bool {
	switch r {
	case EmbedViewedWebhookEventEventTypeEmbedViewed:
		return true
	}
	return false
}

type ExternalBankAccountCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType ExternalBankAccountCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      externalBankAccountCreatedWebhookEventJSON      `json:"-"`
	ExternalBankAccount
}

// externalBankAccountCreatedWebhookEventJSON contains the JSON metadata for the
// struct [ExternalBankAccountCreatedWebhookEvent]
type externalBankAccountCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ExternalBankAccountCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r externalBankAccountCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ExternalBankAccountCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ExternalBankAccountCreatedWebhookEventEventType string

const (
	ExternalBankAccountCreatedWebhookEventEventTypeExternalBankAccountCreated ExternalBankAccountCreatedWebhookEventEventType = "external_bank_account.created"
)

func (r ExternalBankAccountCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ExternalBankAccountCreatedWebhookEventEventTypeExternalBankAccountCreated:
		return true
	}
	return false
}

type ExternalBankAccountUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType ExternalBankAccountUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      externalBankAccountUpdatedWebhookEventJSON      `json:"-"`
	ExternalBankAccount
}

// externalBankAccountUpdatedWebhookEventJSON contains the JSON metadata for the
// struct [ExternalBankAccountUpdatedWebhookEvent]
type externalBankAccountUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ExternalBankAccountUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r externalBankAccountUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ExternalBankAccountUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ExternalBankAccountUpdatedWebhookEventEventType string

const (
	ExternalBankAccountUpdatedWebhookEventEventTypeExternalBankAccountUpdated ExternalBankAccountUpdatedWebhookEventEventType = "external_bank_account.updated"
)

func (r ExternalBankAccountUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ExternalBankAccountUpdatedWebhookEventEventTypeExternalBankAccountUpdated:
		return true
	}
	return false
}

type ExternalPaymentCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType ExternalPaymentCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      externalPaymentCreatedWebhookEventJSON      `json:"-"`
	ExternalPayment
}

// externalPaymentCreatedWebhookEventJSON contains the JSON metadata for the struct
// [ExternalPaymentCreatedWebhookEvent]
type externalPaymentCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ExternalPaymentCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r externalPaymentCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ExternalPaymentCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ExternalPaymentCreatedWebhookEventEventType string

const (
	ExternalPaymentCreatedWebhookEventEventTypeExternalPaymentCreated ExternalPaymentCreatedWebhookEventEventType = "external_payment.created"
)

func (r ExternalPaymentCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ExternalPaymentCreatedWebhookEventEventTypeExternalPaymentCreated:
		return true
	}
	return false
}

type ExternalPaymentUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType ExternalPaymentUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      externalPaymentUpdatedWebhookEventJSON      `json:"-"`
	ExternalPayment
}

// externalPaymentUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [ExternalPaymentUpdatedWebhookEvent]
type externalPaymentUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ExternalPaymentUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r externalPaymentUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ExternalPaymentUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ExternalPaymentUpdatedWebhookEventEventType string

const (
	ExternalPaymentUpdatedWebhookEventEventTypeExternalPaymentUpdated ExternalPaymentUpdatedWebhookEventEventType = "external_payment.updated"
)

func (r ExternalPaymentUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ExternalPaymentUpdatedWebhookEventEventTypeExternalPaymentUpdated:
		return true
	}
	return false
}

type FinancialAccountCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType FinancialAccountCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      financialAccountCreatedWebhookEventJSON      `json:"-"`
	FinancialAccount
}

// financialAccountCreatedWebhookEventJSON contains the JSON metadata for the
// struct [FinancialAccountCreatedWebhookEvent]
type financialAccountCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *FinancialAccountCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r financialAccountCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r FinancialAccountCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type FinancialAccountCreatedWebhookEventEventType string

const (
	FinancialAccountCreatedWebhookEventEventTypeFinancialAccountCreated FinancialAccountCreatedWebhookEventEventType = "financial_account.created"
)

func (r FinancialAccountCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case FinancialAccountCreatedWebhookEventEventTypeFinancialAccountCreated:
		return true
	}
	return false
}

type FinancialAccountUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType FinancialAccountUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      financialAccountUpdatedWebhookEventJSON      `json:"-"`
	FinancialAccount
}

// financialAccountUpdatedWebhookEventJSON contains the JSON metadata for the
// struct [FinancialAccountUpdatedWebhookEvent]
type financialAccountUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *FinancialAccountUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r financialAccountUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r FinancialAccountUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type FinancialAccountUpdatedWebhookEventEventType string

const (
	FinancialAccountUpdatedWebhookEventEventTypeFinancialAccountUpdated FinancialAccountUpdatedWebhookEventEventType = "financial_account.updated"
)

func (r FinancialAccountUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case FinancialAccountUpdatedWebhookEventEventTypeFinancialAccountUpdated:
		return true
	}
	return false
}

type FundingEventCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType FundingEventCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      fundingEventCreatedWebhookEventJSON      `json:"-"`
	FundingEvent
}

// fundingEventCreatedWebhookEventJSON contains the JSON metadata for the struct
// [FundingEventCreatedWebhookEvent]
type fundingEventCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *FundingEventCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r fundingEventCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r FundingEventCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type FundingEventCreatedWebhookEventEventType string

const (
	FundingEventCreatedWebhookEventEventTypeFundingEventCreated FundingEventCreatedWebhookEventEventType = "funding_event.created"
)

func (r FundingEventCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case FundingEventCreatedWebhookEventEventTypeFundingEventCreated:
		return true
	}
	return false
}

type LoanTapeCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType LoanTapeCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      loanTapeCreatedWebhookEventJSON      `json:"-"`
	LoanTape
}

// loanTapeCreatedWebhookEventJSON contains the JSON metadata for the struct
// [LoanTapeCreatedWebhookEvent]
type loanTapeCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *LoanTapeCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r loanTapeCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r LoanTapeCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type LoanTapeCreatedWebhookEventEventType string

const (
	LoanTapeCreatedWebhookEventEventTypeLoanTapeCreated LoanTapeCreatedWebhookEventEventType = "loan_tape.created"
)

func (r LoanTapeCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case LoanTapeCreatedWebhookEventEventTypeLoanTapeCreated:
		return true
	}
	return false
}

type LoanTapeUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType LoanTapeUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      loanTapeUpdatedWebhookEventJSON      `json:"-"`
	LoanTape
}

// loanTapeUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [LoanTapeUpdatedWebhookEvent]
type loanTapeUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *LoanTapeUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r loanTapeUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r LoanTapeUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type LoanTapeUpdatedWebhookEventEventType string

const (
	LoanTapeUpdatedWebhookEventEventTypeLoanTapeUpdated LoanTapeUpdatedWebhookEventEventType = "loan_tape.updated"
)

func (r LoanTapeUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case LoanTapeUpdatedWebhookEventEventTypeLoanTapeUpdated:
		return true
	}
	return false
}

type ManagementOperationCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType ManagementOperationCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      managementOperationCreatedWebhookEventJSON      `json:"-"`
	ManagementOperationTransaction
}

// managementOperationCreatedWebhookEventJSON contains the JSON metadata for the
// struct [ManagementOperationCreatedWebhookEvent]
type managementOperationCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ManagementOperationCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r managementOperationCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ManagementOperationCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ManagementOperationCreatedWebhookEventEventType string

const (
	ManagementOperationCreatedWebhookEventEventTypeManagementOperationCreated ManagementOperationCreatedWebhookEventEventType = "management_operation.created"
)

func (r ManagementOperationCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ManagementOperationCreatedWebhookEventEventTypeManagementOperationCreated:
		return true
	}
	return false
}

type ManagementOperationUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType ManagementOperationUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      managementOperationUpdatedWebhookEventJSON      `json:"-"`
	ManagementOperationTransaction
}

// managementOperationUpdatedWebhookEventJSON contains the JSON metadata for the
// struct [ManagementOperationUpdatedWebhookEvent]
type managementOperationUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ManagementOperationUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r managementOperationUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ManagementOperationUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ManagementOperationUpdatedWebhookEventEventType string

const (
	ManagementOperationUpdatedWebhookEventEventTypeManagementOperationUpdated ManagementOperationUpdatedWebhookEventEventType = "management_operation.updated"
)

func (r ManagementOperationUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ManagementOperationUpdatedWebhookEventEventTypeManagementOperationUpdated:
		return true
	}
	return false
}

type InternalTransactionCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType InternalTransactionCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      internalTransactionCreatedWebhookEventJSON      `json:"-"`
	InternalTransaction
}

// internalTransactionCreatedWebhookEventJSON contains the JSON metadata for the
// struct [InternalTransactionCreatedWebhookEvent]
type internalTransactionCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InternalTransactionCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r internalTransactionCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InternalTransactionCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type InternalTransactionCreatedWebhookEventEventType string

const (
	InternalTransactionCreatedWebhookEventEventTypeInternalTransactionCreated InternalTransactionCreatedWebhookEventEventType = "internal_transaction.created"
)

func (r InternalTransactionCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case InternalTransactionCreatedWebhookEventEventTypeInternalTransactionCreated:
		return true
	}
	return false
}

type InternalTransactionUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType InternalTransactionUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      internalTransactionUpdatedWebhookEventJSON      `json:"-"`
	InternalTransaction
}

// internalTransactionUpdatedWebhookEventJSON contains the JSON metadata for the
// struct [InternalTransactionUpdatedWebhookEvent]
type internalTransactionUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InternalTransactionUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r internalTransactionUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r InternalTransactionUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type InternalTransactionUpdatedWebhookEventEventType string

const (
	InternalTransactionUpdatedWebhookEventEventTypeInternalTransactionUpdated InternalTransactionUpdatedWebhookEventEventType = "internal_transaction.updated"
)

func (r InternalTransactionUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case InternalTransactionUpdatedWebhookEventEventTypeInternalTransactionUpdated:
		return true
	}
	return false
}

type NetworkTotalCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType NetworkTotalCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      networkTotalCreatedWebhookEventJSON      `json:"-"`
	NetworkTotal
}

// networkTotalCreatedWebhookEventJSON contains the JSON metadata for the struct
// [NetworkTotalCreatedWebhookEvent]
type networkTotalCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *NetworkTotalCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r networkTotalCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r NetworkTotalCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type NetworkTotalCreatedWebhookEventEventType string

const (
	NetworkTotalCreatedWebhookEventEventTypeNetworkTotalCreated NetworkTotalCreatedWebhookEventEventType = "network_total.created"
)

func (r NetworkTotalCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case NetworkTotalCreatedWebhookEventEventTypeNetworkTotalCreated:
		return true
	}
	return false
}

type NetworkTotalUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType NetworkTotalUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      networkTotalUpdatedWebhookEventJSON      `json:"-"`
	NetworkTotal
}

// networkTotalUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [NetworkTotalUpdatedWebhookEvent]
type networkTotalUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *NetworkTotalUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r networkTotalUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r NetworkTotalUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type NetworkTotalUpdatedWebhookEventEventType string

const (
	NetworkTotalUpdatedWebhookEventEventTypeNetworkTotalUpdated NetworkTotalUpdatedWebhookEventEventType = "network_total.updated"
)

func (r NetworkTotalUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case NetworkTotalUpdatedWebhookEventEventTypeNetworkTotalUpdated:
		return true
	}
	return false
}

// Payment transaction
type PaymentTransactionCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType PaymentTransactionCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      paymentTransactionCreatedWebhookEventJSON      `json:"-"`
	Payment
}

// paymentTransactionCreatedWebhookEventJSON contains the JSON metadata for the
// struct [PaymentTransactionCreatedWebhookEvent]
type paymentTransactionCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentTransactionCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentTransactionCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PaymentTransactionCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type PaymentTransactionCreatedWebhookEventEventType string

const (
	PaymentTransactionCreatedWebhookEventEventTypePaymentTransactionCreated PaymentTransactionCreatedWebhookEventEventType = "payment_transaction.created"
)

func (r PaymentTransactionCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case PaymentTransactionCreatedWebhookEventEventTypePaymentTransactionCreated:
		return true
	}
	return false
}

// Payment transaction
type PaymentTransactionUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType PaymentTransactionUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      paymentTransactionUpdatedWebhookEventJSON      `json:"-"`
	Payment
}

// paymentTransactionUpdatedWebhookEventJSON contains the JSON metadata for the
// struct [PaymentTransactionUpdatedWebhookEvent]
type paymentTransactionUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentTransactionUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentTransactionUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r PaymentTransactionUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type PaymentTransactionUpdatedWebhookEventEventType string

const (
	PaymentTransactionUpdatedWebhookEventEventTypePaymentTransactionUpdated PaymentTransactionUpdatedWebhookEventEventType = "payment_transaction.updated"
)

func (r PaymentTransactionUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case PaymentTransactionUpdatedWebhookEventEventTypePaymentTransactionUpdated:
		return true
	}
	return false
}

type SettlementReportUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType SettlementReportUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      settlementReportUpdatedWebhookEventJSON      `json:"-"`
	SettlementReport
}

// settlementReportUpdatedWebhookEventJSON contains the JSON metadata for the
// struct [SettlementReportUpdatedWebhookEvent]
type settlementReportUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *SettlementReportUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r settlementReportUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r SettlementReportUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type SettlementReportUpdatedWebhookEventEventType string

const (
	SettlementReportUpdatedWebhookEventEventTypeSettlementReportUpdated SettlementReportUpdatedWebhookEventEventType = "settlement_report.updated"
)

func (r SettlementReportUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case SettlementReportUpdatedWebhookEventEventTypeSettlementReportUpdated:
		return true
	}
	return false
}

type StatementsCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType StatementsCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      statementsCreatedWebhookEventJSON      `json:"-"`
	Statement
}

// statementsCreatedWebhookEventJSON contains the JSON metadata for the struct
// [StatementsCreatedWebhookEvent]
type statementsCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StatementsCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r statementsCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r StatementsCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type StatementsCreatedWebhookEventEventType string

const (
	StatementsCreatedWebhookEventEventTypeStatementsCreated StatementsCreatedWebhookEventEventType = "statements.created"
)

func (r StatementsCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case StatementsCreatedWebhookEventEventTypeStatementsCreated:
		return true
	}
	return false
}

// Represents a 3DS authentication
type ThreeDSAuthenticationCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType ThreeDSAuthenticationCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      threeDSAuthenticationCreatedWebhookEventJSON      `json:"-"`
	ThreeDSAuthentication
}

// threeDSAuthenticationCreatedWebhookEventJSON contains the JSON metadata for the
// struct [ThreeDSAuthenticationCreatedWebhookEvent]
type threeDSAuthenticationCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreeDSAuthenticationCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threeDSAuthenticationCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ThreeDSAuthenticationCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ThreeDSAuthenticationCreatedWebhookEventEventType string

const (
	ThreeDSAuthenticationCreatedWebhookEventEventTypeThreeDSAuthenticationCreated ThreeDSAuthenticationCreatedWebhookEventEventType = "three_ds_authentication.created"
)

func (r ThreeDSAuthenticationCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ThreeDSAuthenticationCreatedWebhookEventEventTypeThreeDSAuthenticationCreated:
		return true
	}
	return false
}

// Represents a 3DS authentication
type ThreeDSAuthenticationUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType ThreeDSAuthenticationUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      threeDSAuthenticationUpdatedWebhookEventJSON      `json:"-"`
	ThreeDSAuthentication
}

// threeDSAuthenticationUpdatedWebhookEventJSON contains the JSON metadata for the
// struct [ThreeDSAuthenticationUpdatedWebhookEvent]
type threeDSAuthenticationUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreeDSAuthenticationUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threeDSAuthenticationUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ThreeDSAuthenticationUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ThreeDSAuthenticationUpdatedWebhookEventEventType string

const (
	ThreeDSAuthenticationUpdatedWebhookEventEventTypeThreeDSAuthenticationUpdated ThreeDSAuthenticationUpdatedWebhookEventEventType = "three_ds_authentication.updated"
)

func (r ThreeDSAuthenticationUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ThreeDSAuthenticationUpdatedWebhookEventEventTypeThreeDSAuthenticationUpdated:
		return true
	}
	return false
}

type ThreeDSAuthenticationChallengeWebhookEvent struct {
	// Represents a 3DS authentication
	AuthenticationObject ThreeDSAuthentication `json:"authentication_object" api:"required"`
	// Represents a challenge object for 3DS authentication
	Challenge ThreeDSAuthenticationChallengeWebhookEventChallenge `json:"challenge" api:"required"`
	// Date and time when the challenge event was emitted. Permitted values: Date
	// string in the ISO 8601 format yyyy-MM-dd'T'hh:mm:ssZ.
	Created   time.Time                                           `json:"created" api:"required" format:"date-time"`
	EventType ThreeDSAuthenticationChallengeWebhookEventEventType `json:"event_type" api:"required"`
	JSON      threeDSAuthenticationChallengeWebhookEventJSON      `json:"-"`
}

// threeDSAuthenticationChallengeWebhookEventJSON contains the JSON metadata for
// the struct [ThreeDSAuthenticationChallengeWebhookEvent]
type threeDSAuthenticationChallengeWebhookEventJSON struct {
	AuthenticationObject apijson.Field
	Challenge            apijson.Field
	Created              apijson.Field
	EventType            apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *ThreeDSAuthenticationChallengeWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threeDSAuthenticationChallengeWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ThreeDSAuthenticationChallengeWebhookEvent) implementsParsedWebhookEvent() {}

// Represents a challenge object for 3DS authentication
type ThreeDSAuthenticationChallengeWebhookEventChallenge struct {
	// The type of challenge method issued to the cardholder
	ChallengeMethodType ThreeDSAuthenticationChallengeWebhookEventChallengeChallengeMethodType `json:"challenge_method_type" api:"required"`
	// ISO-8601 time at which the challenge expires
	ExpiryTime time.Time `json:"expiry_time" api:"required" format:"date-time"`
	// ISO-8601 time at which the challenge has started
	StartTime time.Time `json:"start_time" api:"required" format:"date-time"`
	// Fully qualified app URL of the merchant app. This should be used to redirect the
	// cardholder back to the merchant app after completing an app-based challenge.
	// This URL will only be populated if the 3DS Requestor App is provided to the 3DS
	// SDK.
	AppRequestorURL string                                                  `json:"app_requestor_url" api:"nullable" format:"uri"`
	JSON            threeDSAuthenticationChallengeWebhookEventChallengeJSON `json:"-"`
}

// threeDSAuthenticationChallengeWebhookEventChallengeJSON contains the JSON
// metadata for the struct [ThreeDSAuthenticationChallengeWebhookEventChallenge]
type threeDSAuthenticationChallengeWebhookEventChallengeJSON struct {
	ChallengeMethodType apijson.Field
	ExpiryTime          apijson.Field
	StartTime           apijson.Field
	AppRequestorURL     apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *ThreeDSAuthenticationChallengeWebhookEventChallenge) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threeDSAuthenticationChallengeWebhookEventChallengeJSON) RawJSON() string {
	return r.raw
}

// The type of challenge method issued to the cardholder
type ThreeDSAuthenticationChallengeWebhookEventChallengeChallengeMethodType string

const (
	ThreeDSAuthenticationChallengeWebhookEventChallengeChallengeMethodTypeOutOfBand ThreeDSAuthenticationChallengeWebhookEventChallengeChallengeMethodType = "OUT_OF_BAND"
)

func (r ThreeDSAuthenticationChallengeWebhookEventChallengeChallengeMethodType) IsKnown() bool {
	switch r {
	case ThreeDSAuthenticationChallengeWebhookEventChallengeChallengeMethodTypeOutOfBand:
		return true
	}
	return false
}

type ThreeDSAuthenticationChallengeWebhookEventEventType string

const (
	ThreeDSAuthenticationChallengeWebhookEventEventTypeThreeDSAuthenticationChallenge ThreeDSAuthenticationChallengeWebhookEventEventType = "three_ds_authentication.challenge"
)

func (r ThreeDSAuthenticationChallengeWebhookEventEventType) IsKnown() bool {
	switch r {
	case ThreeDSAuthenticationChallengeWebhookEventEventTypeThreeDSAuthenticationChallenge:
		return true
	}
	return false
}

type TokenizationApprovalRequestWebhookEvent struct {
	// Unique identifier for the user tokenizing a card
	AccountToken string `json:"account_token" api:"required"`
	// Unique identifier for the card being tokenized
	CardToken string `json:"card_token" api:"required"`
	// Indicate when the request was received from Mastercard or Visa
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Contains the metadata for the customer tokenization decision.
	CustomerTokenizationDecision TokenizationApprovalRequestWebhookEventCustomerTokenizationDecision `json:"customer_tokenization_decision" api:"required,nullable"`
	// The name of this event
	EventType TokenizationApprovalRequestWebhookEventEventType `json:"event_type" api:"required"`
	// Whether Lithic decisioned on the token, and if so, what the decision was.
	// APPROVED/VERIFICATION_REQUIRED/DENIED.
	IssuerDecision TokenizationApprovalRequestWebhookEventIssuerDecision `json:"issuer_decision" api:"required"`
	// Contains the metadata for the digital wallet being tokenized.
	TokenMetadata TokenMetadata `json:"token_metadata" api:"required"`
	// The channel through which the tokenization was made.
	TokenizationChannel TokenizationApprovalRequestWebhookEventTokenizationChannel `json:"tokenization_channel" api:"required"`
	// Unique identifier for the digital wallet token attempt
	TokenizationToken     string                `json:"tokenization_token" api:"required"`
	WalletDecisioningInfo WalletDecisioningInfo `json:"wallet_decisioning_info" api:"required"`
	Device                Device                `json:"device"`
	// Results from rules that were evaluated for this tokenization
	RuleResults []TokenizationRuleResult `json:"rule_results"`
	// List of reasons why the tokenization was declined
	TokenizationDeclineReasons []TokenizationDeclineReason `json:"tokenization_decline_reasons"`
	// The source of the tokenization.
	TokenizationSource TokenizationApprovalRequestWebhookEventTokenizationSource `json:"tokenization_source"`
	// List of reasons why two-factor authentication was required
	TokenizationTfaReasons []TokenizationTfaReason                     `json:"tokenization_tfa_reasons"`
	JSON                   tokenizationApprovalRequestWebhookEventJSON `json:"-"`
}

// tokenizationApprovalRequestWebhookEventJSON contains the JSON metadata for the
// struct [TokenizationApprovalRequestWebhookEvent]
type tokenizationApprovalRequestWebhookEventJSON struct {
	AccountToken                 apijson.Field
	CardToken                    apijson.Field
	Created                      apijson.Field
	CustomerTokenizationDecision apijson.Field
	EventType                    apijson.Field
	IssuerDecision               apijson.Field
	TokenMetadata                apijson.Field
	TokenizationChannel          apijson.Field
	TokenizationToken            apijson.Field
	WalletDecisioningInfo        apijson.Field
	Device                       apijson.Field
	RuleResults                  apijson.Field
	TokenizationDeclineReasons   apijson.Field
	TokenizationSource           apijson.Field
	TokenizationTfaReasons       apijson.Field
	raw                          string
	ExtraFields                  map[string]apijson.Field
}

func (r *TokenizationApprovalRequestWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenizationApprovalRequestWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r TokenizationApprovalRequestWebhookEvent) implementsParsedWebhookEvent() {}

// Contains the metadata for the customer tokenization decision.
type TokenizationApprovalRequestWebhookEventCustomerTokenizationDecision struct {
	// The outcome of the customer's decision
	Outcome TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome `json:"outcome" api:"required"`
	// The customer's subscribed URL
	ResponderURL string `json:"responder_url" api:"required"`
	// Time in ms it took for the customer's URL to respond
	Latency string `json:"latency"`
	// The response code that the customer provided
	ResponseCode string                                                                  `json:"response_code"`
	JSON         tokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionJSON `json:"-"`
}

// tokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionJSON contains
// the JSON metadata for the struct
// [TokenizationApprovalRequestWebhookEventCustomerTokenizationDecision]
type tokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionJSON struct {
	Outcome      apijson.Field
	ResponderURL apijson.Field
	Latency      apijson.Field
	ResponseCode apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *TokenizationApprovalRequestWebhookEventCustomerTokenizationDecision) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionJSON) RawJSON() string {
	return r.raw
}

// The outcome of the customer's decision
type TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome string

const (
	TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeApproved                        TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "APPROVED"
	TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeDeclined                        TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "DECLINED"
	TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeError                           TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "ERROR"
	TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeInvalidResponse                 TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "INVALID_RESPONSE"
	TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeRequireAdditionalAuthentication TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "REQUIRE_ADDITIONAL_AUTHENTICATION"
	TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeTimeout                         TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome = "TIMEOUT"
)

func (r TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcome) IsKnown() bool {
	switch r {
	case TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeApproved, TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeDeclined, TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeError, TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeInvalidResponse, TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeRequireAdditionalAuthentication, TokenizationApprovalRequestWebhookEventCustomerTokenizationDecisionOutcomeTimeout:
		return true
	}
	return false
}

// The name of this event
type TokenizationApprovalRequestWebhookEventEventType string

const (
	TokenizationApprovalRequestWebhookEventEventTypeTokenizationApprovalRequest TokenizationApprovalRequestWebhookEventEventType = "tokenization.approval_request"
)

func (r TokenizationApprovalRequestWebhookEventEventType) IsKnown() bool {
	switch r {
	case TokenizationApprovalRequestWebhookEventEventTypeTokenizationApprovalRequest:
		return true
	}
	return false
}

// Whether Lithic decisioned on the token, and if so, what the decision was.
// APPROVED/VERIFICATION_REQUIRED/DENIED.
type TokenizationApprovalRequestWebhookEventIssuerDecision string

const (
	TokenizationApprovalRequestWebhookEventIssuerDecisionApproved             TokenizationApprovalRequestWebhookEventIssuerDecision = "APPROVED"
	TokenizationApprovalRequestWebhookEventIssuerDecisionDenied               TokenizationApprovalRequestWebhookEventIssuerDecision = "DENIED"
	TokenizationApprovalRequestWebhookEventIssuerDecisionVerificationRequired TokenizationApprovalRequestWebhookEventIssuerDecision = "VERIFICATION_REQUIRED"
)

func (r TokenizationApprovalRequestWebhookEventIssuerDecision) IsKnown() bool {
	switch r {
	case TokenizationApprovalRequestWebhookEventIssuerDecisionApproved, TokenizationApprovalRequestWebhookEventIssuerDecisionDenied, TokenizationApprovalRequestWebhookEventIssuerDecisionVerificationRequired:
		return true
	}
	return false
}

// The channel through which the tokenization was made.
type TokenizationApprovalRequestWebhookEventTokenizationChannel string

const (
	TokenizationApprovalRequestWebhookEventTokenizationChannelDigitalWallet TokenizationApprovalRequestWebhookEventTokenizationChannel = "DIGITAL_WALLET"
	TokenizationApprovalRequestWebhookEventTokenizationChannelMerchant      TokenizationApprovalRequestWebhookEventTokenizationChannel = "MERCHANT"
)

func (r TokenizationApprovalRequestWebhookEventTokenizationChannel) IsKnown() bool {
	switch r {
	case TokenizationApprovalRequestWebhookEventTokenizationChannelDigitalWallet, TokenizationApprovalRequestWebhookEventTokenizationChannelMerchant:
		return true
	}
	return false
}

// The source of the tokenization.
type TokenizationApprovalRequestWebhookEventTokenizationSource string

const (
	TokenizationApprovalRequestWebhookEventTokenizationSourceAccountOnFile   TokenizationApprovalRequestWebhookEventTokenizationSource = "ACCOUNT_ON_FILE"
	TokenizationApprovalRequestWebhookEventTokenizationSourceContactlessTap  TokenizationApprovalRequestWebhookEventTokenizationSource = "CONTACTLESS_TAP"
	TokenizationApprovalRequestWebhookEventTokenizationSourceManualProvision TokenizationApprovalRequestWebhookEventTokenizationSource = "MANUAL_PROVISION"
	TokenizationApprovalRequestWebhookEventTokenizationSourcePushProvision   TokenizationApprovalRequestWebhookEventTokenizationSource = "PUSH_PROVISION"
	TokenizationApprovalRequestWebhookEventTokenizationSourceToken           TokenizationApprovalRequestWebhookEventTokenizationSource = "TOKEN"
	TokenizationApprovalRequestWebhookEventTokenizationSourceUnknown         TokenizationApprovalRequestWebhookEventTokenizationSource = "UNKNOWN"
)

func (r TokenizationApprovalRequestWebhookEventTokenizationSource) IsKnown() bool {
	switch r {
	case TokenizationApprovalRequestWebhookEventTokenizationSourceAccountOnFile, TokenizationApprovalRequestWebhookEventTokenizationSourceContactlessTap, TokenizationApprovalRequestWebhookEventTokenizationSourceManualProvision, TokenizationApprovalRequestWebhookEventTokenizationSourcePushProvision, TokenizationApprovalRequestWebhookEventTokenizationSourceToken, TokenizationApprovalRequestWebhookEventTokenizationSourceUnknown:
		return true
	}
	return false
}

type TokenizationResultWebhookEvent struct {
	// Account token
	AccountToken string `json:"account_token" api:"required"`
	// Card token
	CardToken string `json:"card_token" api:"required"`
	// Created date
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// The type of event that occurred.
	EventType TokenizationResultWebhookEventEventType `json:"event_type" api:"required"`
	// The result of the tokenization request.
	TokenizationResultDetails TokenizationResultWebhookEventTokenizationResultDetails `json:"tokenization_result_details" api:"required"`
	// Tokenization token
	TokenizationToken string                             `json:"tokenization_token" api:"required"`
	JSON              tokenizationResultWebhookEventJSON `json:"-"`
}

// tokenizationResultWebhookEventJSON contains the JSON metadata for the struct
// [TokenizationResultWebhookEvent]
type tokenizationResultWebhookEventJSON struct {
	AccountToken              apijson.Field
	CardToken                 apijson.Field
	Created                   apijson.Field
	EventType                 apijson.Field
	TokenizationResultDetails apijson.Field
	TokenizationToken         apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *TokenizationResultWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenizationResultWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r TokenizationResultWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type TokenizationResultWebhookEventEventType string

const (
	TokenizationResultWebhookEventEventTypeTokenizationResult TokenizationResultWebhookEventEventType = "tokenization.result"
)

func (r TokenizationResultWebhookEventEventType) IsKnown() bool {
	switch r {
	case TokenizationResultWebhookEventEventTypeTokenizationResult:
		return true
	}
	return false
}

// The result of the tokenization request.
type TokenizationResultWebhookEventTokenizationResultDetails struct {
	// Lithic's tokenization decision.
	IssuerDecision string `json:"issuer_decision" api:"required"`
	// List of reasons why the tokenization was declined
	TokenizationDeclineReasons []TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason `json:"tokenization_decline_reasons" api:"required"`
	// The customer's tokenization decision if applicable.
	CustomerDecision string `json:"customer_decision" api:"nullable"`
	// Results from rules that were evaluated for this tokenization
	RuleResults []TokenizationRuleResult `json:"rule_results"`
	// An RFC 3339 timestamp indicating when the tokenization succeeded.
	TokenActivatedDateTime time.Time `json:"token_activated_date_time" api:"nullable" format:"date-time"`
	// List of reasons why two-factor authentication was required
	TokenizationTfaReasons []TokenizationTfaReason `json:"tokenization_tfa_reasons"`
	// The wallet's recommended decision.
	WalletDecision string                                                      `json:"wallet_decision" api:"nullable"`
	JSON           tokenizationResultWebhookEventTokenizationResultDetailsJSON `json:"-"`
}

// tokenizationResultWebhookEventTokenizationResultDetailsJSON contains the JSON
// metadata for the struct
// [TokenizationResultWebhookEventTokenizationResultDetails]
type tokenizationResultWebhookEventTokenizationResultDetailsJSON struct {
	IssuerDecision             apijson.Field
	TokenizationDeclineReasons apijson.Field
	CustomerDecision           apijson.Field
	RuleResults                apijson.Field
	TokenActivatedDateTime     apijson.Field
	TokenizationTfaReasons     apijson.Field
	WalletDecision             apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *TokenizationResultWebhookEventTokenizationResultDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenizationResultWebhookEventTokenizationResultDetailsJSON) RawJSON() string {
	return r.raw
}

type TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason string

const (
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonAccountScore1                  TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "ACCOUNT_SCORE_1"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonAllWalletDeclineReasonsPresent TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "ALL_WALLET_DECLINE_REASONS_PRESENT"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardExpiryMonthMismatch        TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CARD_EXPIRY_MONTH_MISMATCH"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardExpiryYearMismatch         TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CARD_EXPIRY_YEAR_MISMATCH"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardInvalidState               TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CARD_INVALID_STATE"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCustomerRedPath                TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CUSTOMER_RED_PATH"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCvcMismatch                    TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "CVC_MISMATCH"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonDeviceScore1                   TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "DEVICE_SCORE_1"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonGenericDecline                 TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "GENERIC_DECLINE"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonInvalidCustomerResponse        TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "INVALID_CUSTOMER_RESPONSE"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonNetworkFailure                 TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "NETWORK_FAILURE"
	TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonWalletRecommendedDecisionRed   TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason = "WALLET_RECOMMENDED_DECISION_RED"
)

func (r TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReason) IsKnown() bool {
	switch r {
	case TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonAccountScore1, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonAllWalletDeclineReasonsPresent, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardExpiryMonthMismatch, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardExpiryYearMismatch, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCardInvalidState, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCustomerRedPath, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonCvcMismatch, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonDeviceScore1, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonGenericDecline, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonInvalidCustomerResponse, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonNetworkFailure, TokenizationResultWebhookEventTokenizationResultDetailsTokenizationDeclineReasonWalletRecommendedDecisionRed:
		return true
	}
	return false
}

type TokenizationTwoFactorAuthenticationCodeWebhookEvent struct {
	// Unique identifier for the user tokenizing a card
	AccountToken     string                                                              `json:"account_token" api:"required"`
	ActivationMethod TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod `json:"activation_method" api:"required"`
	// Authentication code to provide to the user tokenizing a card.
	AuthenticationCode string `json:"authentication_code" api:"required"`
	// Unique identifier for the card being tokenized
	CardToken string `json:"card_token" api:"required"`
	// Indicate when the request was received from Mastercard or Visa
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// The type of event that occurred.
	EventType TokenizationTwoFactorAuthenticationCodeWebhookEventEventType `json:"event_type" api:"required"`
	// Unique identifier for the tokenization
	TokenizationToken string                                                  `json:"tokenization_token" api:"required"`
	JSON              tokenizationTwoFactorAuthenticationCodeWebhookEventJSON `json:"-"`
}

// tokenizationTwoFactorAuthenticationCodeWebhookEventJSON contains the JSON
// metadata for the struct [TokenizationTwoFactorAuthenticationCodeWebhookEvent]
type tokenizationTwoFactorAuthenticationCodeWebhookEventJSON struct {
	AccountToken       apijson.Field
	ActivationMethod   apijson.Field
	AuthenticationCode apijson.Field
	CardToken          apijson.Field
	Created            apijson.Field
	EventType          apijson.Field
	TokenizationToken  apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TokenizationTwoFactorAuthenticationCodeWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenizationTwoFactorAuthenticationCodeWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r TokenizationTwoFactorAuthenticationCodeWebhookEvent) implementsParsedWebhookEvent() {}

type TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod struct {
	// The communication method that the user has selected to use to receive the
	// authentication code. Supported Values: Sms = "TEXT_TO_CARDHOLDER_NUMBER". Email
	// = "EMAIL_TO_CARDHOLDER_ADDRESS"
	Type TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType `json:"type" api:"required"`
	// The location where the user wants to receive the authentication code. The format
	// depends on the ActivationMethod.Type field. If Type is Email, the Value will be
	// the email address. If the Type is Sms, the Value will be the phone number.
	Value string                                                                  `json:"value" api:"required"`
	JSON  tokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodJSON `json:"-"`
}

// tokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodJSON contains
// the JSON metadata for the struct
// [TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod]
type tokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodJSON struct {
	Type        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodJSON) RawJSON() string {
	return r.raw
}

// The communication method that the user has selected to use to receive the
// authentication code. Supported Values: Sms = "TEXT_TO_CARDHOLDER_NUMBER". Email
// = "EMAIL_TO_CARDHOLDER_ADDRESS"
type TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType string

const (
	TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodTypeEmailToCardholderAddress TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType = "EMAIL_TO_CARDHOLDER_ADDRESS"
	TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodTypeTextToCardholderNumber   TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType = "TEXT_TO_CARDHOLDER_NUMBER"
)

func (r TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodType) IsKnown() bool {
	switch r {
	case TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodTypeEmailToCardholderAddress, TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethodTypeTextToCardholderNumber:
		return true
	}
	return false
}

// The type of event that occurred.
type TokenizationTwoFactorAuthenticationCodeWebhookEventEventType string

const (
	TokenizationTwoFactorAuthenticationCodeWebhookEventEventTypeTokenizationTwoFactorAuthenticationCode TokenizationTwoFactorAuthenticationCodeWebhookEventEventType = "tokenization.two_factor_authentication_code"
)

func (r TokenizationTwoFactorAuthenticationCodeWebhookEventEventType) IsKnown() bool {
	switch r {
	case TokenizationTwoFactorAuthenticationCodeWebhookEventEventTypeTokenizationTwoFactorAuthenticationCode:
		return true
	}
	return false
}

type TokenizationTwoFactorAuthenticationCodeSentWebhookEvent struct {
	// Unique identifier for the user tokenizing a card
	AccountToken     string                                                                  `json:"account_token" api:"required"`
	ActivationMethod TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod `json:"activation_method" api:"required"`
	// Unique identifier for the card being tokenized
	CardToken string `json:"card_token" api:"required"`
	// Indicate when the request was received from Mastercard or Visa
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// The type of event that occurred.
	EventType TokenizationTwoFactorAuthenticationCodeSentWebhookEventEventType `json:"event_type" api:"required"`
	// Unique identifier for the tokenization
	TokenizationToken string                                                      `json:"tokenization_token" api:"required"`
	JSON              tokenizationTwoFactorAuthenticationCodeSentWebhookEventJSON `json:"-"`
}

// tokenizationTwoFactorAuthenticationCodeSentWebhookEventJSON contains the JSON
// metadata for the struct
// [TokenizationTwoFactorAuthenticationCodeSentWebhookEvent]
type tokenizationTwoFactorAuthenticationCodeSentWebhookEventJSON struct {
	AccountToken      apijson.Field
	ActivationMethod  apijson.Field
	CardToken         apijson.Field
	Created           apijson.Field
	EventType         apijson.Field
	TokenizationToken apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *TokenizationTwoFactorAuthenticationCodeSentWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenizationTwoFactorAuthenticationCodeSentWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r TokenizationTwoFactorAuthenticationCodeSentWebhookEvent) implementsParsedWebhookEvent() {}

type TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod struct {
	// The communication method that the user has selected to use to receive the
	// authentication code. Supported Values: Sms = "TEXT_TO_CARDHOLDER_NUMBER". Email
	// = "EMAIL_TO_CARDHOLDER_ADDRESS"
	Type TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType `json:"type" api:"required"`
	// The location to which the authentication code was sent. The format depends on
	// the ActivationMethod.Type field. If Type is Email, the Value will be the email
	// address. If the Type is Sms, the Value will be the phone number.
	Value string                                                                      `json:"value" api:"required"`
	JSON  tokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodJSON `json:"-"`
}

// tokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodJSON
// contains the JSON metadata for the struct
// [TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod]
type tokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodJSON struct {
	Type        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodJSON) RawJSON() string {
	return r.raw
}

// The communication method that the user has selected to use to receive the
// authentication code. Supported Values: Sms = "TEXT_TO_CARDHOLDER_NUMBER". Email
// = "EMAIL_TO_CARDHOLDER_ADDRESS"
type TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType string

const (
	TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodTypeEmailToCardholderAddress TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType = "EMAIL_TO_CARDHOLDER_ADDRESS"
	TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodTypeTextToCardholderNumber   TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType = "TEXT_TO_CARDHOLDER_NUMBER"
)

func (r TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodType) IsKnown() bool {
	switch r {
	case TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodTypeEmailToCardholderAddress, TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethodTypeTextToCardholderNumber:
		return true
	}
	return false
}

// The type of event that occurred.
type TokenizationTwoFactorAuthenticationCodeSentWebhookEventEventType string

const (
	TokenizationTwoFactorAuthenticationCodeSentWebhookEventEventTypeTokenizationTwoFactorAuthenticationCodeSent TokenizationTwoFactorAuthenticationCodeSentWebhookEventEventType = "tokenization.two_factor_authentication_code_sent"
)

func (r TokenizationTwoFactorAuthenticationCodeSentWebhookEventEventType) IsKnown() bool {
	switch r {
	case TokenizationTwoFactorAuthenticationCodeSentWebhookEventEventTypeTokenizationTwoFactorAuthenticationCodeSent:
		return true
	}
	return false
}

type TokenizationUpdatedWebhookEvent struct {
	// Account token
	AccountToken string `json:"account_token" api:"required"`
	// Card token
	CardToken string `json:"card_token" api:"required"`
	// Created date
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// The type of event that occurred.
	EventType    TokenizationUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	Tokenization Tokenization                             `json:"tokenization" api:"required"`
	JSON         tokenizationUpdatedWebhookEventJSON      `json:"-"`
}

// tokenizationUpdatedWebhookEventJSON contains the JSON metadata for the struct
// [TokenizationUpdatedWebhookEvent]
type tokenizationUpdatedWebhookEventJSON struct {
	AccountToken apijson.Field
	CardToken    apijson.Field
	Created      apijson.Field
	EventType    apijson.Field
	Tokenization apijson.Field
	raw          string
	ExtraFields  map[string]apijson.Field
}

func (r *TokenizationUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenizationUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r TokenizationUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type TokenizationUpdatedWebhookEventEventType string

const (
	TokenizationUpdatedWebhookEventEventTypeTokenizationUpdated TokenizationUpdatedWebhookEventEventType = "tokenization.updated"
)

func (r TokenizationUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case TokenizationUpdatedWebhookEventEventTypeTokenizationUpdated:
		return true
	}
	return false
}

// Represents a 3DS authentication
type ThreeDSAuthenticationApprovalRequestWebhookEvent struct {
	EventType ThreeDSAuthenticationApprovalRequestWebhookEventEventType `json:"event_type" api:"required"`
	JSON      threeDSAuthenticationApprovalRequestWebhookEventJSON      `json:"-"`
	ThreeDSAuthentication
}

// threeDSAuthenticationApprovalRequestWebhookEventJSON contains the JSON metadata
// for the struct [ThreeDSAuthenticationApprovalRequestWebhookEvent]
type threeDSAuthenticationApprovalRequestWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ThreeDSAuthenticationApprovalRequestWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r threeDSAuthenticationApprovalRequestWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r ThreeDSAuthenticationApprovalRequestWebhookEvent) implementsParsedWebhookEvent() {}

type ThreeDSAuthenticationApprovalRequestWebhookEventEventType string

const (
	ThreeDSAuthenticationApprovalRequestWebhookEventEventTypeThreeDSAuthenticationApprovalRequest ThreeDSAuthenticationApprovalRequestWebhookEventEventType = "three_ds_authentication.approval_request"
)

func (r ThreeDSAuthenticationApprovalRequestWebhookEventEventType) IsKnown() bool {
	switch r {
	case ThreeDSAuthenticationApprovalRequestWebhookEventEventTypeThreeDSAuthenticationApprovalRequest:
		return true
	}
	return false
}

// The Dispute object tracks the progression of a dispute throughout its lifecycle.
type DisputeTransactionCreatedWebhookEvent struct {
	// The type of event that occurred.
	EventType DisputeTransactionCreatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      disputeTransactionCreatedWebhookEventJSON      `json:"-"`
	DisputeV2
}

// disputeTransactionCreatedWebhookEventJSON contains the JSON metadata for the
// struct [DisputeTransactionCreatedWebhookEvent]
type disputeTransactionCreatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeTransactionCreatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeTransactionCreatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeTransactionCreatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type DisputeTransactionCreatedWebhookEventEventType string

const (
	DisputeTransactionCreatedWebhookEventEventTypeDisputeTransactionCreated DisputeTransactionCreatedWebhookEventEventType = "dispute_transaction.created"
)

func (r DisputeTransactionCreatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case DisputeTransactionCreatedWebhookEventEventTypeDisputeTransactionCreated:
		return true
	}
	return false
}

// The Dispute object tracks the progression of a dispute throughout its lifecycle.
type DisputeTransactionUpdatedWebhookEvent struct {
	// The type of event that occurred.
	EventType DisputeTransactionUpdatedWebhookEventEventType `json:"event_type" api:"required"`
	JSON      disputeTransactionUpdatedWebhookEventJSON      `json:"-"`
	DisputeV2
}

// disputeTransactionUpdatedWebhookEventJSON contains the JSON metadata for the
// struct [DisputeTransactionUpdatedWebhookEvent]
type disputeTransactionUpdatedWebhookEventJSON struct {
	EventType   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DisputeTransactionUpdatedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r disputeTransactionUpdatedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r DisputeTransactionUpdatedWebhookEvent) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type DisputeTransactionUpdatedWebhookEventEventType string

const (
	DisputeTransactionUpdatedWebhookEventEventTypeDisputeTransactionUpdated DisputeTransactionUpdatedWebhookEventEventType = "dispute_transaction.updated"
)

func (r DisputeTransactionUpdatedWebhookEventEventType) IsKnown() bool {
	switch r {
	case DisputeTransactionUpdatedWebhookEventEventTypeDisputeTransactionUpdated:
		return true
	}
	return false
}

// KYB payload for an updated account holder.
type ParsedWebhookEvent struct {
	// The token of the account_holder that was created.
	Token string `json:"token" format:"uuid"`
	// The token of the account_holder that the document belongs to
	AccountHolderToken string `json:"account_holder_token" api:"nullable" format:"uuid"`
	AccountNumber      string `json:"account_number" api:"nullable"`
	// This field can have the runtime type of [LoanTapeAccountStanding],
	// [StatementAccountStanding].
	AccountStanding interface{} `json:"account_standing"`
	// The token of the account that was created.
	AccountToken string                        `json:"account_token" api:"nullable" format:"uuid"`
	AccountType  ParsedWebhookEventAccountType `json:"account_type" api:"nullable"`
	// Fee (in cents) assessed by the merchant and paid for by the cardholder. Will be
	// zero if no fee is assessed. Rebates may be transmitted as a negative value to
	// indicate credited fees.
	AcquirerFee int64 `json:"acquirer_fee" api:"nullable"`
	// Unique identifier assigned to a transaction by the acquirer that can be used in
	// dispute and chargeback filing. This field has been deprecated in favor of the
	// `acquirer_reference_number` that resides in the event-level `network_info`.
	//
	// Deprecated: deprecated
	AcquirerReferenceNumber string `json:"acquirer_reference_number" api:"nullable"`
	// This field can have the runtime type of
	// [DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod],
	// [DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod],
	// [TokenizationTwoFactorAuthenticationCodeWebhookEventActivationMethod],
	// [TokenizationTwoFactorAuthenticationCodeSentWebhookEventActivationMethod].
	ActivationMethod interface{} `json:"activation_method"`
	// This field can have the runtime type of [ThreeDSAuthenticationAdditionalData].
	AdditionalData interface{} `json:"additional_data"`
	// Address
	Address ExternalBankAccountAddress `json:"address" api:"nullable"`
	// Deprecated, use `amounts`. Authorization amount of the transaction (in cents),
	// including any acquirer fees. The contents of this field are identical to
	// `authorization_amount`.
	//
	// Deprecated: deprecated
	Amount int64 `json:"amount"`
	// This field can have the runtime type of [StatementAmountDue].
	AmountDue interface{} `json:"amount_due"`
	// This field can have the runtime type of [CardAuthorizationAmounts],
	// [TransactionAmounts], [NetworkTotalAmounts].
	Amounts interface{} `json:"amounts"`
	// This field can have the runtime type of [ThreeDSAuthenticationApp].
	App interface{} `json:"app"`
	// Date dispute entered arbitration.
	ArbitrationDate time.Time `json:"arbitration_date" api:"nullable" format:"date-time"`
	// Authentication code to provide to the user tokenizing a card.
	AuthenticationCode string `json:"authentication_code"`
	// Represents a 3DS authentication
	AuthenticationObject ThreeDSAuthentication `json:"authentication_object"`
	// Type of authentication request - i.e., the type of transaction or interaction is
	// causing the merchant to request an authentication. Maps to EMV 3DS field
	// `threeDSRequestorAuthenticationInd`.
	AuthenticationRequestType ParsedWebhookEventAuthenticationRequestType `json:"authentication_request_type" api:"nullable"`
	// Indicates the outcome of the 3DS authentication process.
	AuthenticationResult ParsedWebhookEventAuthenticationResult `json:"authentication_result"`
	// The authorization that triggered the challenge
	Authorization CardAuthorization `json:"authorization"`
	// Deprecated, use `amounts`. The base transaction amount (in cents) plus the
	// acquirer fee field. This is the amount the issuer should authorize against
	// unless the issuer is paying the acquirer fee on behalf of the cardholder.
	//
	// Deprecated: deprecated
	AuthorizationAmount int64 `json:"authorization_amount" api:"nullable"`
	// A fixed-width 6-digit numeric identifier that can be used to identify a
	// transaction with networks.
	AuthorizationCode string `json:"authorization_code" api:"nullable"`
	// Amount of credit available to spend in cents
	AvailableCredit int64 `json:"available_credit"`
	// This field can have the runtime type of [CardAuthorizationAvs],
	// [TransactionAvs].
	Avs interface{} `json:"avs"`
	// Auth Rule Backtest Token
	BacktestToken string `json:"backtest_token" format:"uuid"`
	// This field can have the runtime type of [LoanTapeBalances].
	Balances interface{} `json:"balances"`
	// This field can have the runtime type of [map[string]string].
	BlockchainAddresses interface{} `json:"blockchain_addresses"`
	// Token of the blockchain recipient the payout is sent to
	BlockchainRecipientToken string `json:"blockchain_recipient_token" api:"nullable" format:"uuid"`
	// This field can have the runtime type of [ThreeDSAuthenticationBrowser].
	Browser interface{} `json:"browser"`
	// The token of the bulk order associated with this card shipment, if applicable.
	BulkOrderToken string `json:"bulk_order_token" api:"nullable" format:"uuid"`
	// If applicable, represents the business account token associated with the
	// account_holder.
	BusinessAccountToken string `json:"business_account_token" api:"nullable" format:"uuid"`
	// This field can have the runtime type of [CardAuthorizationCard].
	Card interface{} `json:"card"`
	// Indicates whether the expiration date provided by the cardholder during checkout
	// matches Lithic's record of the card's expiration date.
	CardExpiryCheck ParsedWebhookEventCardExpiryCheck `json:"card_expiry_check"`
	// The token of the card associated with the challenge
	CardToken string `json:"card_token" api:"nullable" format:"uuid"`
	// This field can have the runtime type of [[]string].
	CardTokens interface{} `json:"card_tokens"`
	// This field can have the runtime type of [ThreeDSAuthenticationCardholder].
	Cardholder               interface{}              `json:"cardholder"`
	CardholderAuthentication CardholderAuthentication `json:"cardholder_authentication" api:"nullable"`
	// Deprecated, use `amounts`. 3-character alphabetic ISO 4217 code for cardholder's
	// billing currency.
	//
	// Deprecated: deprecated
	CardholderCurrency string `json:"cardholder_currency"`
	// Identifier assigned by the network for this dispute.
	CaseID string `json:"case_id" api:"nullable"`
	// The amount of cash requested by the cardholder, in the cardholder billing
	// currency's smallest unit. For purchase-with-cashback transactions this is the
	// cashback portion only; for ATM transactions this is the full amount. This amount
	// includes all acquirer fees.
	//
	// If no cash was requested, the value of this field will be 0, and the field will
	// always be present.
	CashAmount int64 `json:"cash_amount"`
	// Deprecated, use `cash_amount`.
	Cashback int64                      `json:"cashback"`
	Category ParsedWebhookEventCategory `json:"category"`
	// This field can have the runtime type of
	// [CardAuthorizationChallengeWebhookEventChallenge],
	// [ThreeDSAuthenticationChallengeWebhookEventChallenge].
	Challenge interface{} `json:"challenge"`
	// This field can have the runtime type of
	// [ThreeDSAuthenticationChallengeMetadata].
	ChallengeMetadata interface{} `json:"challenge_metadata"`
	// The method used to deliver the challenge to the cardholder
	ChallengeMethod ParsedWebhookEventChallengeMethod `json:"challenge_method"`
	// Entity that orchestrates the challenge. This won't be set for authentications
	// for which a decision has not yet been made (e.g. in-flight customer decisioning
	// request).
	ChallengeOrchestratedBy ParsedWebhookEventChallengeOrchestratedBy `json:"challenge_orchestrated_by" api:"nullable"`
	// Channel in which the authentication occurs. Maps to EMV 3DS field
	// `deviceChannel`.
	Channel ParsedWebhookEventChannel `json:"channel"`
	// Token for the claim this dispute was filed under, in UUID format. Null for
	// disputes not initiated through the Dispute Intake API.
	ClaimToken string `json:"claim_token" api:"nullable" format:"uuid"`
	// Collection resource type
	CollectionResourceType ParsedWebhookEventCollectionResourceType `json:"collection_resource_type"`
	// This field can have the runtime type of [[]string].
	CollectionTokens interface{} `json:"collection_tokens"`
	// This field can have the runtime type of [EnhancedDataCommon].
	Common interface{} `json:"common"`
	// Optional field that helps identify bank accounts in receipts
	CompanyID string `json:"company_id" api:"nullable"`
	// The timestamp of when the challenge was completed
	Completed time.Time `json:"completed" api:"nullable" format:"date-time"`
	// Deprecated, use `amounts`. If the transaction was requested in a currency other
	// than the settlement currency, this field will be populated to indicate the rate
	// used to translate the merchant_amount to the amount (i.e., `merchant_amount` x
	// `conversion_rate` = `amount`). Note that the `merchant_amount` is in the local
	// currency and the amount is in the settlement currency.
	//
	// Deprecated: deprecated
	ConversionRate float64 `json:"conversion_rate"`
	// The country that the bank account is located in using ISO 3166-1. We will only
	// accept USA bank accounts e.g., USA
	Country string `json:"country"`
	// When the account_holder was created
	Created time.Time `json:"created" format:"date-time"`
	// This field can have the runtime type of [FinancialAccountCreditConfiguration].
	CreditConfiguration interface{} `json:"credit_configuration"`
	// For prepay accounts, this is the minimum prepay balance that must be maintained.
	// For charge card accounts, this is the maximum credit balance extended by a
	// lender
	CreditLimit int64 `json:"credit_limit"`
	// Globally unique identifier for a credit product
	CreditProductToken string `json:"credit_product_token" api:"nullable"`
	// 3-character alphabetic ISO 4217 code for the settling currency of the
	// transaction
	Currency string `json:"currency"`
	// Date that the dispute was filed by the customer making the dispute.
	CustomerFiledDate time.Time `json:"customer_filed_date" api:"nullable" format:"date-time"`
	// End customer description of the reason for the dispute.
	CustomerNote string `json:"customer_note" api:"nullable"`
	// This field can have the runtime type of
	// [DigitalWalletTokenizationApprovalRequestWebhookEventCustomerTokenizationDecision],
	// [TokenizationApprovalRequestWebhookEventCustomerTokenizationDecision].
	CustomerTokenizationDecision interface{} `json:"customer_tokenization_decision"`
	// The clearing cycle that the network total record applies to. Mastercard only.
	Cycle int64 `json:"cycle"`
	// This field can have the runtime type of [[]FinancialAccountBalance].
	Data interface{} `json:"data"`
	// Date of transactions that this loan tape covers
	Date time.Time `json:"date" format:"date"`
	// Day of the billing period that this loan tape covers, starting at 1
	DayOfPeriod int64           `json:"day_of_period" api:"nullable"`
	DayTotals   StatementTotals `json:"day_totals"`
	// Number of days in the billing cycle
	DaysInBillingCycle int64 `json:"days_in_billing_cycle"`
	// Entity that made the authentication decision. This won't be set for
	// authentications for which a decision has not yet been made (e.g. in-flight
	// customer decisioning request).
	DecisionMadeBy ParsedWebhookEventDecisionMadeBy `json:"decision_made_by" api:"nullable"`
	Descriptor     string                           `json:"descriptor"`
	// This field can have the runtime type of [[]SettlementSummaryDetails].
	Details interface{} `json:"details"`
	Device  Device      `json:"device"`
	// This field can have the runtime type of
	// [EmbedSessionGeneratedWebhookEventDeviceDetails],
	// [EmbedViewedWebhookEventDeviceDetails].
	DeviceDetails interface{} `json:"device_details"`
	// Contains the metadata for the digital wallet being tokenized.
	DigitalWalletTokenMetadata TokenMetadata               `json:"digital_wallet_token_metadata"`
	Direction                  ParsedWebhookEventDirection `json:"direction"`
	// Dispute resolution outcome
	Disposition ParsedWebhookEventDisposition `json:"disposition" api:"nullable"`
	// Dispute token evidence is attached to.
	DisputeToken string `json:"dispute_token" format:"uuid"`
	// This field can have the runtime type of
	// [[]ClaimCreatedWebhookEventDisputedTransaction],
	// [[]ClaimUpdatedWebhookEventDisputedTransaction].
	DisputedTransactions interface{} `json:"disputed_transactions"`
	// The total gross amount of disputes settlements. (This field is deprecated and
	// will be removed in a future version of the API. To compute total amounts, Lithic
	// recommends that customers sum the relevant settlement amounts found within
	// `details`.)
	//
	// Deprecated: deprecated
	DisputesGrossAmount int64 `json:"disputes_gross_amount"`
	// Date of Birth of the Individual that owns the external bank account
	Dob time.Time `json:"dob" api:"nullable" format:"date"`
	// Type of documentation to be submitted for verification of an account holder
	DocumentType ParsedWebhookEventDocumentType `json:"document_type"`
	// Doing Business As
	DoingBusinessAs string `json:"doing_business_as" api:"nullable"`
	// Presigned URL for downloading the uploaded document. Available once the document
	// is being validated or has been accepted (`VALIDATING` or `ACCEPTED`)
	DownloadURL string `json:"download_url" api:"nullable"`
	// When the download URL expires
	DownloadURLExpiresAt time.Time `json:"download_url_expires_at" api:"nullable" format:"date-time"`
	// If updated, the newly updated email associated with the account_holder otherwise
	// the existing email is provided.
	Email string `json:"email"`
	// The type of card detail that was revealed
	EmbedType ParsedWebhookEventEmbedType `json:"embed_type"`
	// Balance at the end of the day
	EndingBalance int64 `json:"ending_balance"`
	// The token of the entity that the document belongs to
	EntityToken string `json:"entity_token" format:"uuid"`
	// The event token associated with the authorization. This field is only set for
	// programs enrolled into the beta.
	EventToken string `json:"event_token" format:"uuid"`
	// The type of event that occurred.
	EventType ParsedWebhookEventEventType `json:"event_type"`
	// This field can have the runtime type of [[]BookTransferResponseEvent],
	// [[]TransactionEvent], [[]ExternalPaymentEvent],
	// [[]ManagementOperationTransactionEvent], [[]InternalTransactionEvent],
	// [[]PaymentEvent], [[]DisputeV2Event].
	Events interface{} `json:"events"`
	// Excess credits in the form of provisional credits, payments, or purchase
	// refunds. If positive, the account is in net credit state with no outstanding
	// balances. An overpayment could land an account in this state
	ExcessCredits int64 `json:"excess_credits"`
	// The new expiration month of the card.
	ExpMonth string `json:"exp_month"`
	// The new expiration year of the card.
	ExpYear string `json:"exp_year"`
	// Expected release date for the transaction
	ExpectedReleaseDate time.Time `json:"expected_release_date" api:"nullable" format:"date"`
	// Date the funds are expected to be transferred. YYYY-MM-DD format.
	ExpectedValueDate time.Time `json:"expected_value_date" format:"date"`
	// External bank account token
	ExternalBankAccountToken string `json:"external_bank_account_token" api:"nullable" format:"uuid"`
	// A user provided id that can be used to link an account holder with an external
	// system
	ExternalID string `json:"external_id" api:"nullable"`
	// External resource associated with the management operation
	ExternalResource ExternalResource `json:"external_resource" api:"nullable"`
	// Reason the document failed validation. Null unless `status` is `REJECTED`
	FailureReason ParsedWebhookEventFailureReason `json:"failure_reason" api:"nullable"`
	// TRANSFER - Book Transfer Transaction
	Family ParsedWebhookEventFamily `json:"family"`
	// File name of evidence. Recommended to give the dispute evidence a human-readable
	// identifier.
	Filename              string `json:"filename"`
	FinancialAccountToken string `json:"financial_account_token" api:"nullable" format:"uuid"`
	// If applicable, represents the account_holder's first name.
	FirstName string `json:"first_name"`
	// This field can have the runtime type of [[]EnhancedDataFleet].
	Fleet interface{} `json:"fleet"`
	// This field can have the runtime type of [CardAuthorizationFleetInfo].
	FleetInfo interface{} `json:"fleet_info"`
	// Globally unique identifier for the financial account or card that will send the
	// funds. Accepted type dependent on the program's use case
	FromFinancialAccountToken string `json:"from_financial_account_token" format:"uuid"`
	// Time of the high watermark
	HighWatermark time.Time `json:"high_watermark" format:"date-time"`
	// The institution that activity occurred on. For Mastercard: ICA (Interbank Card
	// Association). For Maestro: institution ID. For Visa: lowest level SRE
	// (Settlement Reporting Entity).
	InstitutionID string `json:"institution_id"`
	// The total amount of interchange. (This field is deprecated and will be removed
	// in a future version of the API. To compute total amounts, Lithic recommends that
	// customers sum the relevant settlement amounts found within `details`.)
	//
	// Deprecated: deprecated
	InterchangeGrossAmount int64 `json:"interchange_gross_amount"`
	// This field can have the runtime type of [LoanTapeInterestDetails],
	// [StatementInterestDetails].
	InterestDetails interface{} `json:"interest_details"`
	// Indicates that all settlement records related to this Network Total are
	// available in the details endpoint.
	IsComplete bool `json:"is_complete"`
	// Whether financial account is for the benefit of another entity
	IsForBenefitOf bool `json:"is_for_benefit_of"`
	// Whether Lithic decisioned on the token, and if so, what the decision was.
	// APPROVED/VERIFICATION_REQUIRED/DENIED.
	IssuerDecision ParsedWebhookEventIssuerDecision `json:"issuer_decision"`
	// The last 4 digits of the bank account. Derived by Lithic from the account number
	// passed
	LastFour string `json:"last_four"`
	// If applicable, represents the account_holder's last name.
	LastName string `json:"last_name"`
	// This field can have the runtime type of [CardAuthorizationLatestChallenge].
	LatestChallenge interface{} `json:"latest_challenge"`
	// If applicable, represents the account_holder's business name.
	LegalBusinessName string `json:"legal_business_name"`
	// This field can have the runtime type of [DisputeV2LiabilityAllocation].
	LiabilityAllocation interface{} `json:"liability_allocation"`
	// Date the network total is reported on in the Settlement Summary and Details.
	// YYYY-MM-DD format.
	LithicReportDate time.Time `json:"lithic_report_date" format:"date"`
	// This field can have the runtime type of [CardAuthorizationMerchant],
	// [TransactionMerchant], [ThreeDSAuthenticationMerchant], [shared.Merchant].
	Merchant interface{} `json:"merchant"`
	// Deprecated, use `amounts`. The amount that the merchant will receive,
	// denominated in `merchant_currency` and in the smallest currency unit. Note the
	// amount includes `acquirer_fee`, similar to `authorization_amount`. It will be
	// different from `authorization_amount` if the merchant is taking payment in a
	// different currency.
	//
	// Deprecated: deprecated
	MerchantAmount int64 `json:"merchant_amount" api:"nullable"`
	// Analogous to the 'authorization_amount', but in the merchant currency.
	//
	// Deprecated: deprecated
	MerchantAuthorizationAmount int64 `json:"merchant_authorization_amount" api:"nullable"`
	// 3-character alphabetic ISO 4217 code for the local currency of the transaction.
	//
	// Deprecated: deprecated
	MerchantCurrency string `json:"merchant_currency"`
	// Either PAYMENT_AUTHENTICATION or NON_PAYMENT_AUTHENTICATION. For
	// NON_PAYMENT_AUTHENTICATION, additional_data and transaction fields are not
	// populated.
	MessageCategory ParsedWebhookEventMessageCategory `json:"message_category"`
	// Transfer method
	Method ParsedWebhookEventMethod `json:"method"`
	// This field can have the runtime type of [PaymentMethodAttributes].
	MethodAttributes interface{} `json:"method_attributes"`
	// This field can have the runtime type of [LoanTapeMinimumPaymentBalance].
	MinimumPaymentBalance interface{} `json:"minimum_payment_balance"`
	// 6-digit North American Industry Classification System (NAICS) code for the
	// business. Only present if naics_code was included in the update request.
	NaicsCode string `json:"naics_code"`
	// Name provided when the upload intent was created
	Name string `json:"name" api:"nullable"`
	// This field can have the runtime type of [CardAuthorizationNameValidation].
	NameValidation interface{} `json:"name_validation"`
	// Short description of the company's line of business (i.e., what does the company
	// do?). Values longer than 255 characters will be truncated before KYB
	// verification
	NatureOfBusiness string `json:"nature_of_business"`
	// Card network of the authorization.
	Network ParsedWebhookEventNetwork `json:"network" api:"nullable"`
	// This field can have the runtime type of [[]string].
	NetworkClaimIDs interface{} `json:"network_claim_ids"`
	// Date that the dispute was submitted to the network.
	NetworkFiledDate time.Time `json:"network_filed_date" api:"nullable" format:"date-time"`
	// Network reason code used to file the dispute.
	NetworkReasonCode string `json:"network_reason_code" api:"nullable"`
	// Date the network uses for activity during authorization and in reporting.
	// YYYY-MM-DD format.
	NetworkReportDate time.Time `json:"network_report_date" format:"date"`
	// Network-provided score assessing risk level associated with a given
	// authorization. Scores are on a range of 0-999, with 0 representing the lowest
	// risk and 999 representing the highest risk. For Visa transactions, where the raw
	// score has a range of 0-99, Lithic will normalize the score by multiplying the
	// raw score by 10x.
	NetworkRiskScore int64 `json:"network_risk_score" api:"nullable"`
	// This field can have the runtime type of
	// [[]FundingEventNetworkSettlementSummary].
	NetworkSettlementSummary interface{} `json:"network_settlement_summary"`
	// This field can have the runtime type of [CardAuthorizationNetworkSpecificData].
	NetworkSpecificData interface{} `json:"network_specific_data"`
	// Date when the next payment is due
	NextPaymentDueDate time.Time `json:"next_payment_due_date" api:"nullable" format:"date"`
	// Date when the next billing period will end
	NextStatementEndDate time.Time `json:"next_statement_end_date" api:"nullable" format:"date"`
	Nickname             string    `json:"nickname" api:"nullable"`
	// Total amount of gross other fees outside of interchange. (This field is
	// deprecated and will be removed in a future version of the API. To compute total
	// amounts, Lithic recommends that customers sum the relevant settlement amounts
	// found within `details`.)
	//
	// Deprecated: deprecated
	OtherFeesGrossAmount int64 `json:"other_fees_gross_amount"`
	// This field can have the runtime type of
	// [[]ClaimCreatedWebhookEventOutstandingRequirement],
	// [[]ClaimUpdatedWebhookEventOutstandingRequirement].
	OutstandingRequirements interface{} `json:"outstanding_requirements"`
	// Legal Name of the business or individual who owns the external account. This
	// will appear in statements
	Owner string `json:"owner"`
	// Owner Type
	OwnerType OwnerType `json:"owner_type"`
	// This field can have the runtime type of [LoanTapePaymentAllocation].
	PaymentAllocation interface{} `json:"payment_allocation"`
	// Date when the payment is due
	PaymentDueDate time.Time `json:"payment_due_date" api:"nullable" format:"date"`
	// This field can have the runtime type of [LoanTapePaymentOnlyAllocation].
	PaymentOnlyAllocation interface{}                   `json:"payment_only_allocation"`
	PaymentType           ParsedWebhookEventPaymentType `json:"payment_type"`
	// This field can have the runtime type of [StatementPayoffDetails].
	PayoffDetails interface{} `json:"payoff_details"`
	// Pending amount of the transaction in the currency's smallest unit (e.g., cents),
	// including any acquirer fees.
	//
	// The value of this field will go to zero over time once the financial transaction
	// is settled.
	PendingAmount int64           `json:"pending_amount"`
	PeriodTotals  StatementTotals `json:"period_totals"`
	// If updated, the newly updated phone_number associated with the account_holder
	// otherwise the existing phone_number is provided.
	PhoneNumber string `json:"phone_number"`
	// The card's PIN status after the update
	PinStatus ParsedWebhookEventPinStatus `json:"pin_status"`
	// This field can have the runtime type of [CardAuthorizationPos],
	// [TransactionPos].
	Pos interface{} `json:"pos"`
	// Date dispute entered pre-arbitration.
	PrearbitrationDate time.Time `json:"prearbitration_date" api:"nullable" format:"date-time"`
	// The previous expiration month of the card.
	PreviousExpMonth string `json:"previous_exp_month"`
	// The previous expiration year of the card.
	PreviousExpYear string `json:"previous_exp_year"`
	// This field can have the runtime type of [interface{}].
	PreviousFields interface{} `json:"previous_fields"`
	// Time of the previous high watermark
	PreviousHighWatermark time.Time `json:"previous_high_watermark" format:"date-time"`
	// This field can have the runtime type of [LoanTapePreviousStatementBalance].
	PreviousStatementBalance interface{} `json:"previous_statement_balance"`
	// Unique identifier for the dispute from the network. If there are multiple, this
	// will be the first claim id set by the network
	PrimaryClaimID string `json:"primary_claim_id" api:"nullable"`
	// This field can have the runtime type of [ThreeDSAuthenticationPsd2Context].
	Psd2Context interface{} `json:"psd2_context"`
	// Dispute reason code provided when creating the claim
	Reason ParsedWebhookEventReason `json:"reason"`
	// Identifier for the claim as displayed in the Lithic dashboard. Populated
	// depending on your program's setup, null otherwise. Use it to match claims
	// received through the API and webhooks to the dashboard. This is not the claim
	// `token`, which is the identifier to use in API requests
	ReferenceID string `json:"reference_id" api:"nullable"`
	// This field can have the runtime type of [PaymentRelatedAccountTokens].
	RelatedAccountTokens interface{} `json:"related_account_tokens"`
	// The token of the card that was replaced, if the new card is a replacement card.
	ReplacementFor string `json:"replacement_for" api:"nullable" format:"uuid"`
	// This field can have the runtime type of [time.Time], [string].
	ReportDate interface{} `json:"report_date"`
	// Date the representment was received.
	RepresentmentDate time.Time `json:"representment_date" api:"nullable" format:"date-time"`
	// This field can have the runtime type of
	// [[]AccountHolderDocumentUpdatedWebhookEventRequiredDocumentUpload].
	RequiredDocumentUploads interface{} `json:"required_document_uploads"`
	// This field can have the runtime type of [[]RequiredDocument].
	RequiredDocuments interface{} `json:"required_documents"`
	// Identifier of the document requirement this document satisfies. Null for
	// supplemental documents not tied to a specific requirement
	RequirementID string `json:"requirement_id" api:"nullable"`
	// Date that the dispute was resolved.
	ResolutionDate time.Time `json:"resolution_date" api:"nullable" format:"date-time"`
	// Note by Dispute team on the case resolution.
	ResolutionNote string `json:"resolution_note" api:"nullable"`
	// Reason for the dispute resolution:
	//
	// - `CASE_LOST`: This case was lost at final arbitration.
	// - `NETWORK_REJECTED`: Network rejected.
	// - `NO_DISPUTE_RIGHTS_3DS`: No dispute rights, 3DS.
	// - `NO_DISPUTE_RIGHTS_BELOW_THRESHOLD`: No dispute rights, below threshold.
	// - `NO_DISPUTE_RIGHTS_CONTACTLESS`: No dispute rights, contactless.
	// - `NO_DISPUTE_RIGHTS_HYBRID`: No dispute rights, hybrid.
	// - `NO_DISPUTE_RIGHTS_MAX_CHARGEBACKS`: No dispute rights, max chargebacks.
	// - `NO_DISPUTE_RIGHTS_OTHER`: No dispute rights, other.
	// - `PAST_FILING_DATE`: Past filing date.
	// - `PREARBITRATION_REJECTED`: Prearbitration rejected.
	// - `PROCESSOR_REJECTED_OTHER`: Processor rejected, other.
	// - `REFUNDED`: Refunded.
	// - `REFUNDED_AFTER_CHARGEBACK`: Refunded after chargeback.
	// - `WITHDRAWN`: Withdrawn.
	// - `WON_ARBITRATION`: Won arbitration.
	// - `WON_FIRST_CHARGEBACK`: Won first chargeback.
	// - `WON_PREARBITRATION`: Won prearbitration.
	ResolutionReason ParsedWebhookEventResolutionReason `json:"resolution_reason" api:"nullable"`
	// The cardholder's response to the challenge
	Response ParsedWebhookEventResponse `json:"response"`
	Result   ParsedWebhookEventResult   `json:"result"`
	// This field can have the runtime type of [BacktestResultsResults].
	Results interface{} `json:"results"`
	// Routing Number
	RoutingNumber string `json:"routing_number" api:"nullable"`
	// This field can have the runtime type of [[]TokenizationRuleResult].
	RuleResults interface{} `json:"rule_results"`
	// This field can have the runtime type of [CardAuthorizationServiceLocation],
	// [TransactionServiceLocation].
	ServiceLocation interface{} `json:"service_location"`
	// The identifier shared by webhook events for the same embed session.
	SessionID string `json:"session_id" format:"uuid"`
	// The type of embed session that was generated
	SessionType ParsedWebhookEventSessionType `json:"session_type"`
	// Deprecated, use `amounts`. Amount (in cents) of the transaction that has been
	// settled, including any acquirer fees.
	//
	// Deprecated: deprecated
	SettledAmount int64 `json:"settled_amount"`
	// The total net amount of cash moved. (net value of settled_gross_amount,
	// interchange, fees). (This field is deprecated and will be removed in a future
	// version of the API. To compute total amounts, Lithic recommends that customers
	// sum the relevant settlement amounts found within `details`.)
	//
	// Deprecated: deprecated
	SettledNetAmount int64 `json:"settled_net_amount"`
	// The institution responsible for settlement. For Mastercard: same as
	// `institution_id`. For Maestro: billing ICA. For Visa: Funds Transfer SRE
	// (FTSRE).
	SettlementInstitutionID string `json:"settlement_institution_id"`
	// Settlement service.
	SettlementService string `json:"settlement_service"`
	// The specific shipping method used to ship the card.
	ShippingMethod ParsedWebhookEventShippingMethod `json:"shipping_method"`
	// This field can have the runtime type of [BacktestResultsSimulationParameters].
	SimulationParameters interface{} `json:"simulation_parameters"`
	// Transaction source
	Source ParsedWebhookEventSource `json:"source"`
	// Balance at the start of the day
	StartingBalance int64 `json:"starting_balance"`
	// The current state of the card.
	State string `json:"state"`
	// Date when the billing period ended
	StatementEndDate time.Time `json:"statement_end_date" format:"date"`
	// Date when the billing period began
	StatementStartDate time.Time                       `json:"statement_start_date" format:"date"`
	StatementTotals    StatementTotals                 `json:"statement_totals"`
	StatementType      ParsedWebhookEventStatementType `json:"statement_type"`
	// The status of the account_holder that was created.
	Status ParsedWebhookEventStatus `json:"status" api:"nullable"`
	// This field can have the runtime type of [[]string],
	// [CardPinUpdatedWebhookEventStatusReason].
	StatusReason interface{} `json:"status_reason"`
	// This field can have the runtime type of [[]string].
	StatusReasons interface{} `json:"status_reasons"`
	// When the claim was submitted. Null until the claim reaches `SUBMITTED` status
	Submitted time.Time `json:"submitted" api:"nullable" format:"date-time"`
	// Substatus for the financial account
	Substatus ParsedWebhookEventSubstatus `json:"substatus" api:"nullable"`
	// This field can have the runtime type of [map[string]string].
	Tags interface{} `json:"tags"`
	// Indicates whether a challenge is requested for this transaction
	//
	//   - `NO_PREFERENCE` - No Preference
	//   - `NO_CHALLENGE_REQUESTED` - No Challenge Requested
	//   - `CHALLENGE_PREFERENCE` - Challenge requested (3DS Requestor preference)
	//   - `CHALLENGE_MANDATE` - Challenge requested (Mandate)
	//   - `NO_CHALLENGE_RISK_ALREADY_ASSESSED` - No Challenge requested (Transactional
	//     risk analysis is already performed)
	//   - `DATA_SHARE_ONLY` - No Challenge requested (Data Share Only)
	//   - `OTHER` - Other indicators not captured by above. These are rarely used
	ThreeDSRequestorChallengeIndicator ParsedWebhookEventThreeDSRequestorChallengeIndicator `json:"three_ds_requestor_challenge_indicator"`
	// Type of 3DS Requestor Initiated (3RI) request — i.e., a 3DS authentication that
	// takes place at the initiation of the merchant rather than the cardholder. The
	// most common example of this is where a merchant is authenticating before billing
	// for a recurring transaction such as a pay TV subscription or a utility bill.
	// Maps to EMV 3DS field `threeRIInd`.
	ThreeRiRequestType ParsedWebhookEventThreeRiRequestType `json:"three_ri_request_type" api:"nullable"`
	// Interest tier to which this account belongs to
	Tier string `json:"tier" api:"nullable"`
	// Globally unique identifier for the financial account or card that will receive
	// the funds. Accepted type dependent on the program's use case
	ToFinancialAccountToken string    `json:"to_financial_account_token" format:"uuid"`
	TokenInfo               TokenInfo `json:"token_info" api:"nullable"`
	// Contains the metadata for the digital wallet being tokenized.
	TokenMetadata TokenMetadata `json:"token_metadata"`
	Tokenization  Tokenization  `json:"tokenization"`
	// The channel through which the tokenization was made.
	TokenizationChannel ParsedWebhookEventTokenizationChannel `json:"tokenization_channel"`
	// This field can have the runtime type of [[]TokenizationDeclineReason].
	TokenizationDeclineReasons interface{} `json:"tokenization_decline_reasons"`
	// This field can have the runtime type of
	// [DigitalWalletTokenizationResultWebhookEventTokenizationResultDetails],
	// [TokenizationResultWebhookEventTokenizationResultDetails].
	TokenizationResultDetails interface{} `json:"tokenization_result_details"`
	// The source of the tokenization.
	TokenizationSource ParsedWebhookEventTokenizationSource `json:"tokenization_source"`
	// This field can have the runtime type of [[]TokenizationTfaReason].
	TokenizationTfaReasons interface{} `json:"tokenization_tfa_reasons"`
	// Unique identifier for the digital wallet token attempt
	TokenizationToken string `json:"tokenization_token"`
	// The tracking number of the shipment.
	TrackingNumber string `json:"tracking_number" api:"nullable"`
	// This field can have the runtime type of [ThreeDSAuthenticationTransaction].
	Transaction interface{} `json:"transaction"`
	// The entity that initiated the transaction.
	TransactionInitiator ParsedWebhookEventTransactionInitiator `json:"transaction_initiator"`
	// This field can have the runtime type of [BookTransferResponseTransactionSeries],
	// [ManagementOperationTransactionTransactionSeries], [DisputeV2TransactionSeries].
	TransactionSeries interface{} `json:"transaction_series"`
	// The token of the transaction associated with the authorization event being
	// challenged
	TransactionToken string `json:"transaction_token" api:"nullable" format:"uuid"`
	// The total amount of settlement impacting transactions (excluding interchange,
	// fees, and disputes). (This field is deprecated and will be removed in a future
	// version of the API. To compute total amounts, Lithic recommends that customers
	// sum the relevant settlement amounts found within `details`.)
	//
	// Deprecated: deprecated
	TransactionsGrossAmount int64 `json:"transactions_gross_amount"`
	// Deprecated: approximate time-to-live for the authorization.
	Ttl time.Time `json:"ttl" format:"date-time"`
	// Account Type
	Type ParsedWebhookEventType `json:"type"`
	// This field can have the runtime type of
	// [ParsedWebhookEventKYBPayloadUpdateRequest],
	// [ParsedWebhookEventKYCPayloadUpdateRequest].
	UpdateRequest interface{} `json:"update_request"`
	// ISO 8601 timestamp of when the transaction was last updated
	Updated time.Time `json:"updated" format:"date-time"`
	// This field can have the runtime type of
	// [ClaimDocumentUploadedWebhookEventUploadConstraints],
	// [ClaimDocumentAcceptedWebhookEventUploadConstraints],
	// [ClaimDocumentRejectedWebhookEventUploadConstraints].
	UploadConstraints interface{} `json:"upload_constraints"`
	// Upload status types:
	//
	// - `DELETED` - Evidence was deleted.
	// - `ERROR` - Evidence upload failed.
	// - `PENDING` - Evidence is pending upload.
	// - `REJECTED` - Evidence was rejected.
	// - `UPLOADED` - Evidence was uploaded.
	UploadStatus ParsedWebhookEventUploadStatus `json:"upload_status"`
	// Presigned URL for uploading the file via HTTP PUT. Null after the upload window
	// expires or after the document has been validated
	UploadURL string `json:"upload_url" api:"nullable"`
	// When the upload URL expires
	UploadURLExpiresAt time.Time `json:"upload_url_expires_at" api:"nullable" format:"date-time"`
	// User Defined ID
	UserDefinedID string `json:"user_defined_id" api:"nullable"`
	// User-defined status for the financial account
	UserDefinedStatus string `json:"user_defined_status" api:"nullable"`
	// The number of attempts at verification
	VerificationAttempts int64 `json:"verification_attempts"`
	// Optional free text description of the reason for the failed verification. For
	// ACH micro-deposits returned, this field will display the reason return code sent
	// by the ACH network
	VerificationFailedReason string `json:"verification_failed_reason" api:"nullable"`
	// Verification Method
	VerificationMethod VerificationMethod `json:"verification_method"`
	// Verification State
	VerificationState ParsedWebhookEventVerificationState `json:"verification_state"`
	// Version number of the loan tape. This starts at 1
	Version               int64                 `json:"version"`
	WalletDecisioningInfo WalletDecisioningInfo `json:"wallet_decisioning_info"`
	// Company website URL.
	WebsiteURL string                 `json:"website_url"`
	YtdTotals  StatementTotals        `json:"ytd_totals"`
	JSON       parsedWebhookEventJSON `json:"-"`
	union      ParsedWebhookEventUnion
}

// parsedWebhookEventJSON contains the JSON metadata for the struct
// [ParsedWebhookEvent]
type parsedWebhookEventJSON struct {
	Token                              apijson.Field
	AccountHolderToken                 apijson.Field
	AccountNumber                      apijson.Field
	AccountStanding                    apijson.Field
	AccountToken                       apijson.Field
	AccountType                        apijson.Field
	AcquirerFee                        apijson.Field
	AcquirerReferenceNumber            apijson.Field
	ActivationMethod                   apijson.Field
	AdditionalData                     apijson.Field
	Address                            apijson.Field
	Amount                             apijson.Field
	AmountDue                          apijson.Field
	Amounts                            apijson.Field
	App                                apijson.Field
	ArbitrationDate                    apijson.Field
	AuthenticationCode                 apijson.Field
	AuthenticationObject               apijson.Field
	AuthenticationRequestType          apijson.Field
	AuthenticationResult               apijson.Field
	Authorization                      apijson.Field
	AuthorizationAmount                apijson.Field
	AuthorizationCode                  apijson.Field
	AvailableCredit                    apijson.Field
	Avs                                apijson.Field
	BacktestToken                      apijson.Field
	Balances                           apijson.Field
	BlockchainAddresses                apijson.Field
	BlockchainRecipientToken           apijson.Field
	Browser                            apijson.Field
	BulkOrderToken                     apijson.Field
	BusinessAccountToken               apijson.Field
	Card                               apijson.Field
	CardExpiryCheck                    apijson.Field
	CardToken                          apijson.Field
	CardTokens                         apijson.Field
	Cardholder                         apijson.Field
	CardholderAuthentication           apijson.Field
	CardholderCurrency                 apijson.Field
	CaseID                             apijson.Field
	CashAmount                         apijson.Field
	Cashback                           apijson.Field
	Category                           apijson.Field
	Challenge                          apijson.Field
	ChallengeMetadata                  apijson.Field
	ChallengeMethod                    apijson.Field
	ChallengeOrchestratedBy            apijson.Field
	Channel                            apijson.Field
	ClaimToken                         apijson.Field
	CollectionResourceType             apijson.Field
	CollectionTokens                   apijson.Field
	Common                             apijson.Field
	CompanyID                          apijson.Field
	Completed                          apijson.Field
	ConversionRate                     apijson.Field
	Country                            apijson.Field
	Created                            apijson.Field
	CreditConfiguration                apijson.Field
	CreditLimit                        apijson.Field
	CreditProductToken                 apijson.Field
	Currency                           apijson.Field
	CustomerFiledDate                  apijson.Field
	CustomerNote                       apijson.Field
	CustomerTokenizationDecision       apijson.Field
	Cycle                              apijson.Field
	Data                               apijson.Field
	Date                               apijson.Field
	DayOfPeriod                        apijson.Field
	DayTotals                          apijson.Field
	DaysInBillingCycle                 apijson.Field
	DecisionMadeBy                     apijson.Field
	Descriptor                         apijson.Field
	Details                            apijson.Field
	Device                             apijson.Field
	DeviceDetails                      apijson.Field
	DigitalWalletTokenMetadata         apijson.Field
	Direction                          apijson.Field
	Disposition                        apijson.Field
	DisputeToken                       apijson.Field
	DisputedTransactions               apijson.Field
	DisputesGrossAmount                apijson.Field
	Dob                                apijson.Field
	DocumentType                       apijson.Field
	DoingBusinessAs                    apijson.Field
	DownloadURL                        apijson.Field
	DownloadURLExpiresAt               apijson.Field
	Email                              apijson.Field
	EmbedType                          apijson.Field
	EndingBalance                      apijson.Field
	EntityToken                        apijson.Field
	EventToken                         apijson.Field
	EventType                          apijson.Field
	Events                             apijson.Field
	ExcessCredits                      apijson.Field
	ExpMonth                           apijson.Field
	ExpYear                            apijson.Field
	ExpectedReleaseDate                apijson.Field
	ExpectedValueDate                  apijson.Field
	ExternalBankAccountToken           apijson.Field
	ExternalID                         apijson.Field
	ExternalResource                   apijson.Field
	FailureReason                      apijson.Field
	Family                             apijson.Field
	Filename                           apijson.Field
	FinancialAccountToken              apijson.Field
	FirstName                          apijson.Field
	Fleet                              apijson.Field
	FleetInfo                          apijson.Field
	FromFinancialAccountToken          apijson.Field
	HighWatermark                      apijson.Field
	InstitutionID                      apijson.Field
	InterchangeGrossAmount             apijson.Field
	InterestDetails                    apijson.Field
	IsComplete                         apijson.Field
	IsForBenefitOf                     apijson.Field
	IssuerDecision                     apijson.Field
	LastFour                           apijson.Field
	LastName                           apijson.Field
	LatestChallenge                    apijson.Field
	LegalBusinessName                  apijson.Field
	LiabilityAllocation                apijson.Field
	LithicReportDate                   apijson.Field
	Merchant                           apijson.Field
	MerchantAmount                     apijson.Field
	MerchantAuthorizationAmount        apijson.Field
	MerchantCurrency                   apijson.Field
	MessageCategory                    apijson.Field
	Method                             apijson.Field
	MethodAttributes                   apijson.Field
	MinimumPaymentBalance              apijson.Field
	NaicsCode                          apijson.Field
	Name                               apijson.Field
	NameValidation                     apijson.Field
	NatureOfBusiness                   apijson.Field
	Network                            apijson.Field
	NetworkClaimIDs                    apijson.Field
	NetworkFiledDate                   apijson.Field
	NetworkReasonCode                  apijson.Field
	NetworkReportDate                  apijson.Field
	NetworkRiskScore                   apijson.Field
	NetworkSettlementSummary           apijson.Field
	NetworkSpecificData                apijson.Field
	NextPaymentDueDate                 apijson.Field
	NextStatementEndDate               apijson.Field
	Nickname                           apijson.Field
	OtherFeesGrossAmount               apijson.Field
	OutstandingRequirements            apijson.Field
	Owner                              apijson.Field
	OwnerType                          apijson.Field
	PaymentAllocation                  apijson.Field
	PaymentDueDate                     apijson.Field
	PaymentOnlyAllocation              apijson.Field
	PaymentType                        apijson.Field
	PayoffDetails                      apijson.Field
	PendingAmount                      apijson.Field
	PeriodTotals                       apijson.Field
	PhoneNumber                        apijson.Field
	PinStatus                          apijson.Field
	Pos                                apijson.Field
	PrearbitrationDate                 apijson.Field
	PreviousExpMonth                   apijson.Field
	PreviousExpYear                    apijson.Field
	PreviousFields                     apijson.Field
	PreviousHighWatermark              apijson.Field
	PreviousStatementBalance           apijson.Field
	PrimaryClaimID                     apijson.Field
	Psd2Context                        apijson.Field
	Reason                             apijson.Field
	ReferenceID                        apijson.Field
	RelatedAccountTokens               apijson.Field
	ReplacementFor                     apijson.Field
	ReportDate                         apijson.Field
	RepresentmentDate                  apijson.Field
	RequiredDocumentUploads            apijson.Field
	RequiredDocuments                  apijson.Field
	RequirementID                      apijson.Field
	ResolutionDate                     apijson.Field
	ResolutionNote                     apijson.Field
	ResolutionReason                   apijson.Field
	Response                           apijson.Field
	Result                             apijson.Field
	Results                            apijson.Field
	RoutingNumber                      apijson.Field
	RuleResults                        apijson.Field
	ServiceLocation                    apijson.Field
	SessionID                          apijson.Field
	SessionType                        apijson.Field
	SettledAmount                      apijson.Field
	SettledNetAmount                   apijson.Field
	SettlementInstitutionID            apijson.Field
	SettlementService                  apijson.Field
	ShippingMethod                     apijson.Field
	SimulationParameters               apijson.Field
	Source                             apijson.Field
	StartingBalance                    apijson.Field
	State                              apijson.Field
	StatementEndDate                   apijson.Field
	StatementStartDate                 apijson.Field
	StatementTotals                    apijson.Field
	StatementType                      apijson.Field
	Status                             apijson.Field
	StatusReason                       apijson.Field
	StatusReasons                      apijson.Field
	Submitted                          apijson.Field
	Substatus                          apijson.Field
	Tags                               apijson.Field
	ThreeDSRequestorChallengeIndicator apijson.Field
	ThreeRiRequestType                 apijson.Field
	Tier                               apijson.Field
	ToFinancialAccountToken            apijson.Field
	TokenInfo                          apijson.Field
	TokenMetadata                      apijson.Field
	Tokenization                       apijson.Field
	TokenizationChannel                apijson.Field
	TokenizationDeclineReasons         apijson.Field
	TokenizationResultDetails          apijson.Field
	TokenizationSource                 apijson.Field
	TokenizationTfaReasons             apijson.Field
	TokenizationToken                  apijson.Field
	TrackingNumber                     apijson.Field
	Transaction                        apijson.Field
	TransactionInitiator               apijson.Field
	TransactionSeries                  apijson.Field
	TransactionToken                   apijson.Field
	TransactionsGrossAmount            apijson.Field
	Ttl                                apijson.Field
	Type                               apijson.Field
	UpdateRequest                      apijson.Field
	Updated                            apijson.Field
	UploadConstraints                  apijson.Field
	UploadStatus                       apijson.Field
	UploadURL                          apijson.Field
	UploadURLExpiresAt                 apijson.Field
	UserDefinedID                      apijson.Field
	UserDefinedStatus                  apijson.Field
	VerificationAttempts               apijson.Field
	VerificationFailedReason           apijson.Field
	VerificationMethod                 apijson.Field
	VerificationState                  apijson.Field
	Version                            apijson.Field
	WalletDecisioningInfo              apijson.Field
	WebsiteURL                         apijson.Field
	YtdTotals                          apijson.Field
	raw                                string
	ExtraFields                        map[string]apijson.Field
}

func (r parsedWebhookEventJSON) RawJSON() string {
	return r.raw
}

func (r *ParsedWebhookEvent) UnmarshalJSON(data []byte) (err error) {
	*r = ParsedWebhookEvent{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [ParsedWebhookEventUnion] interface which you can cast to the
// specific types for more type safety.
//
// Possible runtime types of the union are [AccountHolderCreatedWebhookEvent],
// [ParsedWebhookEventKYBPayload], [ParsedWebhookEventKYCPayload],
// [ParsedWebhookEventLegacyPayload], [AccountHolderVerificationWebhookEvent],
// [AccountHolderDocumentUpdatedWebhookEvent],
// [CardAuthorizationApprovalRequestWebhookEvent],
// [CardAuthorizationChallengeWebhookEvent],
// [CardAuthorizationChallengeResponseWebhookEvent],
// [AuthRulesBacktestReportCreatedWebhookEvent], [BalanceUpdatedWebhookEvent],
// [BookTransferTransactionCreatedWebhookEvent],
// [BookTransferTransactionUpdatedWebhookEvent], [CardCreatedWebhookEvent],
// [CardConvertedWebhookEvent], [CardPinUpdatedWebhookEvent],
// [CardRenewedWebhookEvent], [CardReissuedWebhookEvent],
// [CardShippedWebhookEvent], [CardUpdatedWebhookEvent],
// [CardTransactionUpdatedWebhookEvent],
// [CardTransactionEnhancedDataCreatedWebhookEvent],
// [CardTransactionEnhancedDataUpdatedWebhookEvent], [ClaimCreatedWebhookEvent],
// [ClaimUpdatedWebhookEvent], [ClaimDocumentUploadedWebhookEvent],
// [ClaimDocumentAcceptedWebhookEvent], [ClaimDocumentRejectedWebhookEvent],
// [DigitalWalletTokenizationApprovalRequestWebhookEvent],
// [DigitalWalletTokenizationResultWebhookEvent],
// [DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEvent],
// [DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEvent],
// [DigitalWalletTokenizationUpdatedWebhookEvent], [DisputeUpdatedWebhookEvent],
// [DisputeEvidenceUploadFailedWebhookEvent], [EmbedSessionGeneratedWebhookEvent],
// [EmbedViewedWebhookEvent], [ExternalBankAccountCreatedWebhookEvent],
// [ExternalBankAccountUpdatedWebhookEvent], [ExternalPaymentCreatedWebhookEvent],
// [ExternalPaymentUpdatedWebhookEvent], [FinancialAccountCreatedWebhookEvent],
// [FinancialAccountUpdatedWebhookEvent], [FundingEventCreatedWebhookEvent],
// [LoanTapeCreatedWebhookEvent], [LoanTapeUpdatedWebhookEvent],
// [ManagementOperationCreatedWebhookEvent],
// [ManagementOperationUpdatedWebhookEvent],
// [InternalTransactionCreatedWebhookEvent],
// [InternalTransactionUpdatedWebhookEvent], [NetworkTotalCreatedWebhookEvent],
// [NetworkTotalUpdatedWebhookEvent], [PaymentTransactionCreatedWebhookEvent],
// [PaymentTransactionUpdatedWebhookEvent], [SettlementReportUpdatedWebhookEvent],
// [StatementsCreatedWebhookEvent], [ThreeDSAuthenticationCreatedWebhookEvent],
// [ThreeDSAuthenticationUpdatedWebhookEvent],
// [ThreeDSAuthenticationChallengeWebhookEvent],
// [TokenizationApprovalRequestWebhookEvent], [TokenizationResultWebhookEvent],
// [TokenizationTwoFactorAuthenticationCodeWebhookEvent],
// [TokenizationTwoFactorAuthenticationCodeSentWebhookEvent],
// [TokenizationUpdatedWebhookEvent],
// [ThreeDSAuthenticationApprovalRequestWebhookEvent],
// [DisputeTransactionCreatedWebhookEvent],
// [DisputeTransactionUpdatedWebhookEvent].
func (r ParsedWebhookEvent) AsUnion() ParsedWebhookEventUnion {
	return r.union
}

// KYB payload for an updated account holder.
//
// Union satisfied by [AccountHolderCreatedWebhookEvent],
// [ParsedWebhookEventKYBPayload], [ParsedWebhookEventKYCPayload],
// [ParsedWebhookEventLegacyPayload], [AccountHolderVerificationWebhookEvent],
// [AccountHolderDocumentUpdatedWebhookEvent],
// [CardAuthorizationApprovalRequestWebhookEvent],
// [CardAuthorizationChallengeWebhookEvent],
// [CardAuthorizationChallengeResponseWebhookEvent],
// [AuthRulesBacktestReportCreatedWebhookEvent], [BalanceUpdatedWebhookEvent],
// [BookTransferTransactionCreatedWebhookEvent],
// [BookTransferTransactionUpdatedWebhookEvent], [CardCreatedWebhookEvent],
// [CardConvertedWebhookEvent], [CardPinUpdatedWebhookEvent],
// [CardRenewedWebhookEvent], [CardReissuedWebhookEvent],
// [CardShippedWebhookEvent], [CardUpdatedWebhookEvent],
// [CardTransactionUpdatedWebhookEvent],
// [CardTransactionEnhancedDataCreatedWebhookEvent],
// [CardTransactionEnhancedDataUpdatedWebhookEvent], [ClaimCreatedWebhookEvent],
// [ClaimUpdatedWebhookEvent], [ClaimDocumentUploadedWebhookEvent],
// [ClaimDocumentAcceptedWebhookEvent], [ClaimDocumentRejectedWebhookEvent],
// [DigitalWalletTokenizationApprovalRequestWebhookEvent],
// [DigitalWalletTokenizationResultWebhookEvent],
// [DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEvent],
// [DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEvent],
// [DigitalWalletTokenizationUpdatedWebhookEvent], [DisputeUpdatedWebhookEvent],
// [DisputeEvidenceUploadFailedWebhookEvent], [EmbedSessionGeneratedWebhookEvent],
// [EmbedViewedWebhookEvent], [ExternalBankAccountCreatedWebhookEvent],
// [ExternalBankAccountUpdatedWebhookEvent], [ExternalPaymentCreatedWebhookEvent],
// [ExternalPaymentUpdatedWebhookEvent], [FinancialAccountCreatedWebhookEvent],
// [FinancialAccountUpdatedWebhookEvent], [FundingEventCreatedWebhookEvent],
// [LoanTapeCreatedWebhookEvent], [LoanTapeUpdatedWebhookEvent],
// [ManagementOperationCreatedWebhookEvent],
// [ManagementOperationUpdatedWebhookEvent],
// [InternalTransactionCreatedWebhookEvent],
// [InternalTransactionUpdatedWebhookEvent], [NetworkTotalCreatedWebhookEvent],
// [NetworkTotalUpdatedWebhookEvent], [PaymentTransactionCreatedWebhookEvent],
// [PaymentTransactionUpdatedWebhookEvent], [SettlementReportUpdatedWebhookEvent],
// [StatementsCreatedWebhookEvent], [ThreeDSAuthenticationCreatedWebhookEvent],
// [ThreeDSAuthenticationUpdatedWebhookEvent],
// [ThreeDSAuthenticationChallengeWebhookEvent],
// [TokenizationApprovalRequestWebhookEvent], [TokenizationResultWebhookEvent],
// [TokenizationTwoFactorAuthenticationCodeWebhookEvent],
// [TokenizationTwoFactorAuthenticationCodeSentWebhookEvent],
// [TokenizationUpdatedWebhookEvent],
// [ThreeDSAuthenticationApprovalRequestWebhookEvent],
// [DisputeTransactionCreatedWebhookEvent] or
// [DisputeTransactionUpdatedWebhookEvent].
type ParsedWebhookEventUnion interface {
	implementsParsedWebhookEvent()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*ParsedWebhookEventUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AccountHolderCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ParsedWebhookEventKYBPayload{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ParsedWebhookEventKYCPayload{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ParsedWebhookEventLegacyPayload{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AccountHolderVerificationWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AccountHolderDocumentUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardAuthorizationApprovalRequestWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardAuthorizationChallengeWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardAuthorizationChallengeResponseWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AuthRulesBacktestReportCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(BalanceUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(BookTransferTransactionCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(BookTransferTransactionUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardConvertedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardPinUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardRenewedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardReissuedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardShippedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardTransactionUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardTransactionEnhancedDataCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CardTransactionEnhancedDataUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ClaimCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ClaimUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ClaimDocumentUploadedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ClaimDocumentAcceptedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ClaimDocumentRejectedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DigitalWalletTokenizationApprovalRequestWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DigitalWalletTokenizationResultWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DigitalWalletTokenizationTwoFactorAuthenticationCodeWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DigitalWalletTokenizationTwoFactorAuthenticationCodeSentWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DigitalWalletTokenizationUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DisputeUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DisputeEvidenceUploadFailedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(EmbedSessionGeneratedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(EmbedViewedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ExternalBankAccountCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ExternalBankAccountUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ExternalPaymentCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ExternalPaymentUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(FinancialAccountCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(FinancialAccountUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(FundingEventCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(LoanTapeCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(LoanTapeUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ManagementOperationCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ManagementOperationUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(InternalTransactionCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(InternalTransactionUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(NetworkTotalCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(NetworkTotalUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PaymentTransactionCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PaymentTransactionUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(SettlementReportUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(StatementsCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ThreeDSAuthenticationCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ThreeDSAuthenticationUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ThreeDSAuthenticationChallengeWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(TokenizationApprovalRequestWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(TokenizationResultWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(TokenizationTwoFactorAuthenticationCodeWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(TokenizationTwoFactorAuthenticationCodeSentWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(TokenizationUpdatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ThreeDSAuthenticationApprovalRequestWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DisputeTransactionCreatedWebhookEvent{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DisputeTransactionUpdatedWebhookEvent{}),
		},
	)
}

// KYB payload for an updated account holder.
type ParsedWebhookEventKYBPayload struct {
	// The token of the account_holder that was created.
	Token string `json:"token" api:"required" format:"uuid"`
	// Original request to update the account holder.
	UpdateRequest ParsedWebhookEventKYBPayloadUpdateRequest `json:"update_request" api:"required"`
	// The type of event that occurred.
	EventType ParsedWebhookEventKYBPayloadEventType `json:"event_type"`
	// A user provided id that can be used to link an account holder with an external
	// system
	ExternalID string `json:"external_id"`
	// 6-digit North American Industry Classification System (NAICS) code for the
	// business. Only present if naics_code was included in the update request.
	NaicsCode string `json:"naics_code"`
	// Short description of the company's line of business (i.e., what does the company
	// do?). Values longer than 255 characters will be truncated before KYB
	// verification
	NatureOfBusiness string `json:"nature_of_business"`
	// Company website URL.
	WebsiteURL string                           `json:"website_url"`
	JSON       parsedWebhookEventKYBPayloadJSON `json:"-"`
}

// parsedWebhookEventKYBPayloadJSON contains the JSON metadata for the struct
// [ParsedWebhookEventKYBPayload]
type parsedWebhookEventKYBPayloadJSON struct {
	Token            apijson.Field
	UpdateRequest    apijson.Field
	EventType        apijson.Field
	ExternalID       apijson.Field
	NaicsCode        apijson.Field
	NatureOfBusiness apijson.Field
	WebsiteURL       apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *ParsedWebhookEventKYBPayload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYBPayloadJSON) RawJSON() string {
	return r.raw
}

func (r ParsedWebhookEventKYBPayload) implementsParsedWebhookEvent() {}

// Original request to update the account holder.
type ParsedWebhookEventKYBPayloadUpdateRequest struct {
	// You must submit a list of all direct and indirect individuals with 25% or more
	// ownership in the company. A maximum of 4 beneficial owners can be submitted. If
	// no individual owns 25% of the company you do not need to send beneficial owner
	// information. See
	// [FinCEN requirements](https://www.fincen.gov/sites/default/files/shared/CDD_Rev6.7_Sept_2017_Certificate.pdf)
	// (Section I) for more background on individuals that should be included.
	BeneficialOwnerIndividuals []ParsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividual `json:"beneficial_owner_individuals"`
	// Information for business for which the account is being opened and KYB is being
	// run.
	BusinessEntity KYBBusinessEntity `json:"business_entity"`
	// An individual with significant responsibility for managing the legal entity
	// (e.g., a Chief Executive Officer, Chief Financial Officer, Chief Operating
	// Officer, Managing Member, General Partner, President, Vice President, or
	// Treasurer). This can be an executive, or someone who will have program-wide
	// access to the cards that Lithic will provide. In some cases, this individual
	// could also be a beneficial owner listed above. See
	// [FinCEN requirements](https://www.fincen.gov/sites/default/files/shared/CDD_Rev6.7_Sept_2017_Certificate.pdf)
	// (Section II) for more background.
	ControlPerson ParsedWebhookEventKYBPayloadUpdateRequestControlPerson `json:"control_person"`
	JSON          parsedWebhookEventKYBPayloadUpdateRequestJSON          `json:"-"`
}

// parsedWebhookEventKYBPayloadUpdateRequestJSON contains the JSON metadata for the
// struct [ParsedWebhookEventKYBPayloadUpdateRequest]
type parsedWebhookEventKYBPayloadUpdateRequestJSON struct {
	BeneficialOwnerIndividuals apijson.Field
	BusinessEntity             apijson.Field
	ControlPerson              apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *ParsedWebhookEventKYBPayloadUpdateRequest) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYBPayloadUpdateRequestJSON) RawJSON() string {
	return r.raw
}

type ParsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividual struct {
	// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
	// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
	// and KYC workflows.
	Address ParsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddress `json:"address"`
	// Individual's date of birth, as an RFC 3339 date.
	Dob string `json:"dob"`
	// Individual's email address. If utilizing Lithic for chargeback processing, this
	// customer email address may be used to communicate dispute status and resolution.
	Email string `json:"email"`
	// Individual's first name, as it appears on government-issued identity documents.
	FirstName string `json:"first_name"`
	// Individual's last name, as it appears on government-issued identity documents.
	LastName string `json:"last_name"`
	// Individual's phone number, entered in E.164 format.
	PhoneNumber string                                                                 `json:"phone_number"`
	JSON        parsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualJSON `json:"-"`
}

// parsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualJSON contains
// the JSON metadata for the struct
// [ParsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividual]
type parsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualJSON struct {
	Address     apijson.Field
	Dob         apijson.Field
	Email       apijson.Field
	FirstName   apijson.Field
	LastName    apijson.Field
	PhoneNumber apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ParsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividual) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualJSON) RawJSON() string {
	return r.raw
}

// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
// and KYC workflows.
type ParsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddress struct {
	// Valid deliverable address (no PO boxes).
	Address1 string `json:"address1" api:"required"`
	// Name of city.
	City string `json:"city" api:"required"`
	// Valid country code, entered in uppercase ISO 3166-1 alpha-3 three-character
	// format. Supported countries depend on the onboarding workflow used for the
	// account holder.
	Country string `json:"country" api:"required"`
	// Unit or apartment number (if applicable).
	Address2 string `json:"address2"`
	// Valid postal code. For USA addresses, enter either a five-digit postal code or a
	// nine-digit postal code (ZIP+4) using the format 12345-1234. Required for all
	// countries except the following, which do not use postal codes: ABW, AGO, ARE,
	// ATG, BDI, BEN, BFA, BHS, BLZ, BOL, BWA, CIV, CMR, COD, COG, COK, COM, DJI, DMA,
	// ERI, FJI, GAB, GMB, GNQ, GRD, GUY, HKG, KIR, MAC, MLI, MRT, NIU, NRU, QAT, RWA,
	// SLB, SLE, SSD, SUR, SXM, SYC, TGO, TKL, TLS, TON, TUV, UGA, VUT, YEM, ZWE
	PostalCode string `json:"postal_code" api:"nullable"`
	// Valid state, province, or subdivision code, entered as the uppercase ISO 3166-2
	// code for the country without the country prefix. For example, `CA` for
	// California. Optional unless the address is in one of the following countries,
	// where it is required:
	//
	// - `USA`
	// - `CAN`
	// - `AUS`
	// - `CHN`
	// - `KOR`
	// - `MEX`
	// - `MYS`
	// - `NZL`
	State string                                                                         `json:"state" api:"nullable"`
	JSON  parsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddressJSON `json:"-"`
}

// parsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddressJSON
// contains the JSON metadata for the struct
// [ParsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddress]
type parsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddressJSON struct {
	Address1    apijson.Field
	City        apijson.Field
	Country     apijson.Field
	Address2    apijson.Field
	PostalCode  apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ParsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYBPayloadUpdateRequestBeneficialOwnerIndividualsAddressJSON) RawJSON() string {
	return r.raw
}

// An individual with significant responsibility for managing the legal entity
// (e.g., a Chief Executive Officer, Chief Financial Officer, Chief Operating
// Officer, Managing Member, General Partner, President, Vice President, or
// Treasurer). This can be an executive, or someone who will have program-wide
// access to the cards that Lithic will provide. In some cases, this individual
// could also be a beneficial owner listed above. See
// [FinCEN requirements](https://www.fincen.gov/sites/default/files/shared/CDD_Rev6.7_Sept_2017_Certificate.pdf)
// (Section II) for more background.
type ParsedWebhookEventKYBPayloadUpdateRequestControlPerson struct {
	// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
	// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
	// and KYC workflows.
	Address ParsedWebhookEventKYBPayloadUpdateRequestControlPersonAddress `json:"address"`
	// Individual's date of birth, as an RFC 3339 date.
	Dob string `json:"dob"`
	// Individual's email address. If utilizing Lithic for chargeback processing, this
	// customer email address may be used to communicate dispute status and resolution.
	Email string `json:"email"`
	// Individual's first name, as it appears on government-issued identity documents.
	FirstName string `json:"first_name"`
	// Individual's last name, as it appears on government-issued identity documents.
	LastName string `json:"last_name"`
	// Individual's phone number, entered in E.164 format.
	PhoneNumber string                                                     `json:"phone_number"`
	JSON        parsedWebhookEventKYBPayloadUpdateRequestControlPersonJSON `json:"-"`
}

// parsedWebhookEventKYBPayloadUpdateRequestControlPersonJSON contains the JSON
// metadata for the struct [ParsedWebhookEventKYBPayloadUpdateRequestControlPerson]
type parsedWebhookEventKYBPayloadUpdateRequestControlPersonJSON struct {
	Address     apijson.Field
	Dob         apijson.Field
	Email       apijson.Field
	FirstName   apijson.Field
	LastName    apijson.Field
	PhoneNumber apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ParsedWebhookEventKYBPayloadUpdateRequestControlPerson) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYBPayloadUpdateRequestControlPersonJSON) RawJSON() string {
	return r.raw
}

// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
// and KYC workflows.
type ParsedWebhookEventKYBPayloadUpdateRequestControlPersonAddress struct {
	// Valid deliverable address (no PO boxes).
	Address1 string `json:"address1" api:"required"`
	// Name of city.
	City string `json:"city" api:"required"`
	// Valid country code, entered in uppercase ISO 3166-1 alpha-3 three-character
	// format. Supported countries depend on the onboarding workflow used for the
	// account holder.
	Country string `json:"country" api:"required"`
	// Unit or apartment number (if applicable).
	Address2 string `json:"address2"`
	// Valid postal code. For USA addresses, enter either a five-digit postal code or a
	// nine-digit postal code (ZIP+4) using the format 12345-1234. Required for all
	// countries except the following, which do not use postal codes: ABW, AGO, ARE,
	// ATG, BDI, BEN, BFA, BHS, BLZ, BOL, BWA, CIV, CMR, COD, COG, COK, COM, DJI, DMA,
	// ERI, FJI, GAB, GMB, GNQ, GRD, GUY, HKG, KIR, MAC, MLI, MRT, NIU, NRU, QAT, RWA,
	// SLB, SLE, SSD, SUR, SXM, SYC, TGO, TKL, TLS, TON, TUV, UGA, VUT, YEM, ZWE
	PostalCode string `json:"postal_code" api:"nullable"`
	// Valid state, province, or subdivision code, entered as the uppercase ISO 3166-2
	// code for the country without the country prefix. For example, `CA` for
	// California. Optional unless the address is in one of the following countries,
	// where it is required:
	//
	// - `USA`
	// - `CAN`
	// - `AUS`
	// - `CHN`
	// - `KOR`
	// - `MEX`
	// - `MYS`
	// - `NZL`
	State string                                                            `json:"state" api:"nullable"`
	JSON  parsedWebhookEventKYBPayloadUpdateRequestControlPersonAddressJSON `json:"-"`
}

// parsedWebhookEventKYBPayloadUpdateRequestControlPersonAddressJSON contains the
// JSON metadata for the struct
// [ParsedWebhookEventKYBPayloadUpdateRequestControlPersonAddress]
type parsedWebhookEventKYBPayloadUpdateRequestControlPersonAddressJSON struct {
	Address1    apijson.Field
	City        apijson.Field
	Country     apijson.Field
	Address2    apijson.Field
	PostalCode  apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ParsedWebhookEventKYBPayloadUpdateRequestControlPersonAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYBPayloadUpdateRequestControlPersonAddressJSON) RawJSON() string {
	return r.raw
}

// The type of event that occurred.
type ParsedWebhookEventKYBPayloadEventType string

const (
	ParsedWebhookEventKYBPayloadEventTypeAccountHolderUpdated ParsedWebhookEventKYBPayloadEventType = "account_holder.updated"
)

func (r ParsedWebhookEventKYBPayloadEventType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventKYBPayloadEventTypeAccountHolderUpdated:
		return true
	}
	return false
}

// KYC payload for an updated account holder.
type ParsedWebhookEventKYCPayload struct {
	// The token of the account_holder that was created.
	Token string `json:"token" api:"required" format:"uuid"`
	// Original request to update the account holder.
	UpdateRequest ParsedWebhookEventKYCPayloadUpdateRequest `json:"update_request" api:"required"`
	// The type of event that occurred.
	EventType ParsedWebhookEventKYCPayloadEventType `json:"event_type"`
	// A user provided id that can be used to link an account holder with an external
	// system
	ExternalID string                           `json:"external_id"`
	JSON       parsedWebhookEventKYCPayloadJSON `json:"-"`
}

// parsedWebhookEventKYCPayloadJSON contains the JSON metadata for the struct
// [ParsedWebhookEventKYCPayload]
type parsedWebhookEventKYCPayloadJSON struct {
	Token         apijson.Field
	UpdateRequest apijson.Field
	EventType     apijson.Field
	ExternalID    apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *ParsedWebhookEventKYCPayload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYCPayloadJSON) RawJSON() string {
	return r.raw
}

func (r ParsedWebhookEventKYCPayload) implementsParsedWebhookEvent() {}

// Original request to update the account holder.
type ParsedWebhookEventKYCPayloadUpdateRequest struct {
	// Information on the individual for whom the account is being opened and KYC is
	// being run.
	Individual ParsedWebhookEventKYCPayloadUpdateRequestIndividual `json:"individual"`
	JSON       parsedWebhookEventKYCPayloadUpdateRequestJSON       `json:"-"`
}

// parsedWebhookEventKYCPayloadUpdateRequestJSON contains the JSON metadata for the
// struct [ParsedWebhookEventKYCPayloadUpdateRequest]
type parsedWebhookEventKYCPayloadUpdateRequestJSON struct {
	Individual  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ParsedWebhookEventKYCPayloadUpdateRequest) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYCPayloadUpdateRequestJSON) RawJSON() string {
	return r.raw
}

// Information on the individual for whom the account is being opened and KYC is
// being run.
type ParsedWebhookEventKYCPayloadUpdateRequestIndividual struct {
	// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
	// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
	// and KYC workflows.
	Address ParsedWebhookEventKYCPayloadUpdateRequestIndividualAddress `json:"address"`
	// Individual's date of birth, as an RFC 3339 date.
	Dob string `json:"dob"`
	// Individual's email address. If utilizing Lithic for chargeback processing, this
	// customer email address may be used to communicate dispute status and resolution.
	Email string `json:"email"`
	// Individual's first name, as it appears on government-issued identity documents.
	FirstName string `json:"first_name"`
	// Individual's last name, as it appears on government-issued identity documents.
	LastName string `json:"last_name"`
	// Individual's phone number, entered in E.164 format.
	PhoneNumber string                                                  `json:"phone_number"`
	JSON        parsedWebhookEventKYCPayloadUpdateRequestIndividualJSON `json:"-"`
}

// parsedWebhookEventKYCPayloadUpdateRequestIndividualJSON contains the JSON
// metadata for the struct [ParsedWebhookEventKYCPayloadUpdateRequestIndividual]
type parsedWebhookEventKYCPayloadUpdateRequestIndividualJSON struct {
	Address     apijson.Field
	Dob         apijson.Field
	Email       apijson.Field
	FirstName   apijson.Field
	LastName    apijson.Field
	PhoneNumber apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ParsedWebhookEventKYCPayloadUpdateRequestIndividual) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYCPayloadUpdateRequestIndividualJSON) RawJSON() string {
	return r.raw
}

// Individual's current address - PO boxes, UPS drops, and FedEx drops are not
// acceptable; APO/FPO are acceptable. Only USA addresses are supported for the KYB
// and KYC workflows.
type ParsedWebhookEventKYCPayloadUpdateRequestIndividualAddress struct {
	// Valid deliverable address (no PO boxes).
	Address1 string `json:"address1" api:"required"`
	// Name of city.
	City string `json:"city" api:"required"`
	// Valid country code, entered in uppercase ISO 3166-1 alpha-3 three-character
	// format. Supported countries depend on the onboarding workflow used for the
	// account holder.
	Country string `json:"country" api:"required"`
	// Unit or apartment number (if applicable).
	Address2 string `json:"address2"`
	// Valid postal code. For USA addresses, enter either a five-digit postal code or a
	// nine-digit postal code (ZIP+4) using the format 12345-1234. Required for all
	// countries except the following, which do not use postal codes: ABW, AGO, ARE,
	// ATG, BDI, BEN, BFA, BHS, BLZ, BOL, BWA, CIV, CMR, COD, COG, COK, COM, DJI, DMA,
	// ERI, FJI, GAB, GMB, GNQ, GRD, GUY, HKG, KIR, MAC, MLI, MRT, NIU, NRU, QAT, RWA,
	// SLB, SLE, SSD, SUR, SXM, SYC, TGO, TKL, TLS, TON, TUV, UGA, VUT, YEM, ZWE
	PostalCode string `json:"postal_code" api:"nullable"`
	// Valid state, province, or subdivision code, entered as the uppercase ISO 3166-2
	// code for the country without the country prefix. For example, `CA` for
	// California. Optional unless the address is in one of the following countries,
	// where it is required:
	//
	// - `USA`
	// - `CAN`
	// - `AUS`
	// - `CHN`
	// - `KOR`
	// - `MEX`
	// - `MYS`
	// - `NZL`
	State string                                                         `json:"state" api:"nullable"`
	JSON  parsedWebhookEventKYCPayloadUpdateRequestIndividualAddressJSON `json:"-"`
}

// parsedWebhookEventKYCPayloadUpdateRequestIndividualAddressJSON contains the JSON
// metadata for the struct
// [ParsedWebhookEventKYCPayloadUpdateRequestIndividualAddress]
type parsedWebhookEventKYCPayloadUpdateRequestIndividualAddressJSON struct {
	Address1    apijson.Field
	City        apijson.Field
	Country     apijson.Field
	Address2    apijson.Field
	PostalCode  apijson.Field
	State       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ParsedWebhookEventKYCPayloadUpdateRequestIndividualAddress) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventKYCPayloadUpdateRequestIndividualAddressJSON) RawJSON() string {
	return r.raw
}

// The type of event that occurred.
type ParsedWebhookEventKYCPayloadEventType string

const (
	ParsedWebhookEventKYCPayloadEventTypeAccountHolderUpdated ParsedWebhookEventKYCPayloadEventType = "account_holder.updated"
)

func (r ParsedWebhookEventKYCPayloadEventType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventKYCPayloadEventTypeAccountHolderUpdated:
		return true
	}
	return false
}

// Legacy payload for an updated account holder.
type ParsedWebhookEventLegacyPayload struct {
	// The token of the account_holder that was created.
	Token string `json:"token" api:"required" format:"uuid"`
	// If applicable, represents the business account token associated with the
	// account_holder.
	BusinessAccountToken string `json:"business_account_token" api:"nullable" format:"uuid"`
	// When the account_holder updated event was created
	Created time.Time `json:"created" format:"date-time"`
	// If updated, the newly updated email associated with the account_holder otherwise
	// the existing email is provided.
	Email string `json:"email"`
	// The type of event that occurred.
	EventType ParsedWebhookEventLegacyPayloadEventType `json:"event_type"`
	// If applicable, represents the external_id associated with the account_holder.
	ExternalID string `json:"external_id" api:"nullable"`
	// If applicable, represents the account_holder's first name.
	FirstName string `json:"first_name"`
	// If applicable, represents the account_holder's last name.
	LastName string `json:"last_name"`
	// If applicable, represents the account_holder's business name.
	LegalBusinessName string `json:"legal_business_name"`
	// If updated, the newly updated phone_number associated with the account_holder
	// otherwise the existing phone_number is provided.
	PhoneNumber string                              `json:"phone_number"`
	JSON        parsedWebhookEventLegacyPayloadJSON `json:"-"`
}

// parsedWebhookEventLegacyPayloadJSON contains the JSON metadata for the struct
// [ParsedWebhookEventLegacyPayload]
type parsedWebhookEventLegacyPayloadJSON struct {
	Token                apijson.Field
	BusinessAccountToken apijson.Field
	Created              apijson.Field
	Email                apijson.Field
	EventType            apijson.Field
	ExternalID           apijson.Field
	FirstName            apijson.Field
	LastName             apijson.Field
	LegalBusinessName    apijson.Field
	PhoneNumber          apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *ParsedWebhookEventLegacyPayload) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r parsedWebhookEventLegacyPayloadJSON) RawJSON() string {
	return r.raw
}

func (r ParsedWebhookEventLegacyPayload) implementsParsedWebhookEvent() {}

// The type of event that occurred.
type ParsedWebhookEventLegacyPayloadEventType string

const (
	ParsedWebhookEventLegacyPayloadEventTypeAccountHolderUpdated ParsedWebhookEventLegacyPayloadEventType = "account_holder.updated"
)

func (r ParsedWebhookEventLegacyPayloadEventType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventLegacyPayloadEventTypeAccountHolderUpdated:
		return true
	}
	return false
}

type ParsedWebhookEventAccountType string

const (
	ParsedWebhookEventAccountTypeChecking      ParsedWebhookEventAccountType = "CHECKING"
	ParsedWebhookEventAccountTypeSavings       ParsedWebhookEventAccountType = "SAVINGS"
	ParsedWebhookEventAccountTypeCredit        ParsedWebhookEventAccountType = "CREDIT"
	ParsedWebhookEventAccountTypeDebit         ParsedWebhookEventAccountType = "DEBIT"
	ParsedWebhookEventAccountTypeNotApplicable ParsedWebhookEventAccountType = "NOT_APPLICABLE"
)

func (r ParsedWebhookEventAccountType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventAccountTypeChecking, ParsedWebhookEventAccountTypeSavings, ParsedWebhookEventAccountTypeCredit, ParsedWebhookEventAccountTypeDebit, ParsedWebhookEventAccountTypeNotApplicable:
		return true
	}
	return false
}

// Type of authentication request - i.e., the type of transaction or interaction is
// causing the merchant to request an authentication. Maps to EMV 3DS field
// `threeDSRequestorAuthenticationInd`.
type ParsedWebhookEventAuthenticationRequestType string

const (
	ParsedWebhookEventAuthenticationRequestTypeAddCard                        ParsedWebhookEventAuthenticationRequestType = "ADD_CARD"
	ParsedWebhookEventAuthenticationRequestTypeBillingAgreement               ParsedWebhookEventAuthenticationRequestType = "BILLING_AGREEMENT"
	ParsedWebhookEventAuthenticationRequestTypeDelayedShipment                ParsedWebhookEventAuthenticationRequestType = "DELAYED_SHIPMENT"
	ParsedWebhookEventAuthenticationRequestTypeEmvTokenCardholderVerification ParsedWebhookEventAuthenticationRequestType = "EMV_TOKEN_CARDHOLDER_VERIFICATION"
	ParsedWebhookEventAuthenticationRequestTypeInstallmentTransaction         ParsedWebhookEventAuthenticationRequestType = "INSTALLMENT_TRANSACTION"
	ParsedWebhookEventAuthenticationRequestTypeMaintainCard                   ParsedWebhookEventAuthenticationRequestType = "MAINTAIN_CARD"
	ParsedWebhookEventAuthenticationRequestTypePaymentTransaction             ParsedWebhookEventAuthenticationRequestType = "PAYMENT_TRANSACTION"
	ParsedWebhookEventAuthenticationRequestTypeRecurringTransaction           ParsedWebhookEventAuthenticationRequestType = "RECURRING_TRANSACTION"
	ParsedWebhookEventAuthenticationRequestTypeSplitPayment                   ParsedWebhookEventAuthenticationRequestType = "SPLIT_PAYMENT"
	ParsedWebhookEventAuthenticationRequestTypeSplitShipment                  ParsedWebhookEventAuthenticationRequestType = "SPLIT_SHIPMENT"
)

func (r ParsedWebhookEventAuthenticationRequestType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventAuthenticationRequestTypeAddCard, ParsedWebhookEventAuthenticationRequestTypeBillingAgreement, ParsedWebhookEventAuthenticationRequestTypeDelayedShipment, ParsedWebhookEventAuthenticationRequestTypeEmvTokenCardholderVerification, ParsedWebhookEventAuthenticationRequestTypeInstallmentTransaction, ParsedWebhookEventAuthenticationRequestTypeMaintainCard, ParsedWebhookEventAuthenticationRequestTypePaymentTransaction, ParsedWebhookEventAuthenticationRequestTypeRecurringTransaction, ParsedWebhookEventAuthenticationRequestTypeSplitPayment, ParsedWebhookEventAuthenticationRequestTypeSplitShipment:
		return true
	}
	return false
}

// Indicates the outcome of the 3DS authentication process.
type ParsedWebhookEventAuthenticationResult string

const (
	ParsedWebhookEventAuthenticationResultDecline          ParsedWebhookEventAuthenticationResult = "DECLINE"
	ParsedWebhookEventAuthenticationResultSuccess          ParsedWebhookEventAuthenticationResult = "SUCCESS"
	ParsedWebhookEventAuthenticationResultPendingChallenge ParsedWebhookEventAuthenticationResult = "PENDING_CHALLENGE"
	ParsedWebhookEventAuthenticationResultPendingDecision  ParsedWebhookEventAuthenticationResult = "PENDING_DECISION"
)

func (r ParsedWebhookEventAuthenticationResult) IsKnown() bool {
	switch r {
	case ParsedWebhookEventAuthenticationResultDecline, ParsedWebhookEventAuthenticationResultSuccess, ParsedWebhookEventAuthenticationResultPendingChallenge, ParsedWebhookEventAuthenticationResultPendingDecision:
		return true
	}
	return false
}

// Indicates whether the expiration date provided by the cardholder during checkout
// matches Lithic's record of the card's expiration date.
type ParsedWebhookEventCardExpiryCheck string

const (
	ParsedWebhookEventCardExpiryCheckMatch      ParsedWebhookEventCardExpiryCheck = "MATCH"
	ParsedWebhookEventCardExpiryCheckMismatch   ParsedWebhookEventCardExpiryCheck = "MISMATCH"
	ParsedWebhookEventCardExpiryCheckNotPresent ParsedWebhookEventCardExpiryCheck = "NOT_PRESENT"
)

func (r ParsedWebhookEventCardExpiryCheck) IsKnown() bool {
	switch r {
	case ParsedWebhookEventCardExpiryCheckMatch, ParsedWebhookEventCardExpiryCheckMismatch, ParsedWebhookEventCardExpiryCheckNotPresent:
		return true
	}
	return false
}

type ParsedWebhookEventCategory string

const (
	ParsedWebhookEventCategoryAdjustment             ParsedWebhookEventCategory = "ADJUSTMENT"
	ParsedWebhookEventCategoryBalanceOrFunding       ParsedWebhookEventCategory = "BALANCE_OR_FUNDING"
	ParsedWebhookEventCategoryDerecognition          ParsedWebhookEventCategory = "DERECOGNITION"
	ParsedWebhookEventCategoryDispute                ParsedWebhookEventCategory = "DISPUTE"
	ParsedWebhookEventCategoryFee                    ParsedWebhookEventCategory = "FEE"
	ParsedWebhookEventCategoryInternal               ParsedWebhookEventCategory = "INTERNAL"
	ParsedWebhookEventCategoryReward                 ParsedWebhookEventCategory = "REWARD"
	ParsedWebhookEventCategoryProgramFunding         ParsedWebhookEventCategory = "PROGRAM_FUNDING"
	ParsedWebhookEventCategoryProgramTransfer        ParsedWebhookEventCategory = "PROGRAM_TRANSFER"
	ParsedWebhookEventCategoryTransfer               ParsedWebhookEventCategory = "TRANSFER"
	ParsedWebhookEventCategoryExternalWire           ParsedWebhookEventCategory = "EXTERNAL_WIRE"
	ParsedWebhookEventCategoryExternalACH            ParsedWebhookEventCategory = "EXTERNAL_ACH"
	ParsedWebhookEventCategoryExternalCheck          ParsedWebhookEventCategory = "EXTERNAL_CHECK"
	ParsedWebhookEventCategoryExternalFednow         ParsedWebhookEventCategory = "EXTERNAL_FEDNOW"
	ParsedWebhookEventCategoryExternalRtp            ParsedWebhookEventCategory = "EXTERNAL_RTP"
	ParsedWebhookEventCategoryExternalStablecoin     ParsedWebhookEventCategory = "EXTERNAL_STABLECOIN"
	ParsedWebhookEventCategoryExternalTransfer       ParsedWebhookEventCategory = "EXTERNAL_TRANSFER"
	ParsedWebhookEventCategoryManagementFee          ParsedWebhookEventCategory = "MANAGEMENT_FEE"
	ParsedWebhookEventCategoryManagementDispute      ParsedWebhookEventCategory = "MANAGEMENT_DISPUTE"
	ParsedWebhookEventCategoryManagementReward       ParsedWebhookEventCategory = "MANAGEMENT_REWARD"
	ParsedWebhookEventCategoryManagementAdjustment   ParsedWebhookEventCategory = "MANAGEMENT_ADJUSTMENT"
	ParsedWebhookEventCategoryManagementDisbursement ParsedWebhookEventCategory = "MANAGEMENT_DISBURSEMENT"
	ParsedWebhookEventCategoryACH                    ParsedWebhookEventCategory = "ACH"
	ParsedWebhookEventCategoryWire                   ParsedWebhookEventCategory = "WIRE"
	ParsedWebhookEventCategoryStablecoin             ParsedWebhookEventCategory = "STABLECOIN"
	ParsedWebhookEventCategoryIntraBank              ParsedWebhookEventCategory = "INTRA_BANK"
	ParsedWebhookEventCategoryCard                   ParsedWebhookEventCategory = "CARD"
	ParsedWebhookEventCategoryHold                   ParsedWebhookEventCategory = "HOLD"
)

func (r ParsedWebhookEventCategory) IsKnown() bool {
	switch r {
	case ParsedWebhookEventCategoryAdjustment, ParsedWebhookEventCategoryBalanceOrFunding, ParsedWebhookEventCategoryDerecognition, ParsedWebhookEventCategoryDispute, ParsedWebhookEventCategoryFee, ParsedWebhookEventCategoryInternal, ParsedWebhookEventCategoryReward, ParsedWebhookEventCategoryProgramFunding, ParsedWebhookEventCategoryProgramTransfer, ParsedWebhookEventCategoryTransfer, ParsedWebhookEventCategoryExternalWire, ParsedWebhookEventCategoryExternalACH, ParsedWebhookEventCategoryExternalCheck, ParsedWebhookEventCategoryExternalFednow, ParsedWebhookEventCategoryExternalRtp, ParsedWebhookEventCategoryExternalStablecoin, ParsedWebhookEventCategoryExternalTransfer, ParsedWebhookEventCategoryManagementFee, ParsedWebhookEventCategoryManagementDispute, ParsedWebhookEventCategoryManagementReward, ParsedWebhookEventCategoryManagementAdjustment, ParsedWebhookEventCategoryManagementDisbursement, ParsedWebhookEventCategoryACH, ParsedWebhookEventCategoryWire, ParsedWebhookEventCategoryStablecoin, ParsedWebhookEventCategoryIntraBank, ParsedWebhookEventCategoryCard, ParsedWebhookEventCategoryHold:
		return true
	}
	return false
}

// The method used to deliver the challenge to the cardholder
type ParsedWebhookEventChallengeMethod string

const (
	ParsedWebhookEventChallengeMethodSMS       ParsedWebhookEventChallengeMethod = "SMS"
	ParsedWebhookEventChallengeMethodOutOfBand ParsedWebhookEventChallengeMethod = "OUT_OF_BAND"
)

func (r ParsedWebhookEventChallengeMethod) IsKnown() bool {
	switch r {
	case ParsedWebhookEventChallengeMethodSMS, ParsedWebhookEventChallengeMethodOutOfBand:
		return true
	}
	return false
}

// Entity that orchestrates the challenge. This won't be set for authentications
// for which a decision has not yet been made (e.g. in-flight customer decisioning
// request).
type ParsedWebhookEventChallengeOrchestratedBy string

const (
	ParsedWebhookEventChallengeOrchestratedByLithic      ParsedWebhookEventChallengeOrchestratedBy = "LITHIC"
	ParsedWebhookEventChallengeOrchestratedByCustomer    ParsedWebhookEventChallengeOrchestratedBy = "CUSTOMER"
	ParsedWebhookEventChallengeOrchestratedByNoChallenge ParsedWebhookEventChallengeOrchestratedBy = "NO_CHALLENGE"
)

func (r ParsedWebhookEventChallengeOrchestratedBy) IsKnown() bool {
	switch r {
	case ParsedWebhookEventChallengeOrchestratedByLithic, ParsedWebhookEventChallengeOrchestratedByCustomer, ParsedWebhookEventChallengeOrchestratedByNoChallenge:
		return true
	}
	return false
}

// Channel in which the authentication occurs. Maps to EMV 3DS field
// `deviceChannel`.
type ParsedWebhookEventChannel string

const (
	ParsedWebhookEventChannelAppBased                  ParsedWebhookEventChannel = "APP_BASED"
	ParsedWebhookEventChannelBrowser                   ParsedWebhookEventChannel = "BROWSER"
	ParsedWebhookEventChannelThreeDSRequestorInitiated ParsedWebhookEventChannel = "THREE_DS_REQUESTOR_INITIATED"
)

func (r ParsedWebhookEventChannel) IsKnown() bool {
	switch r {
	case ParsedWebhookEventChannelAppBased, ParsedWebhookEventChannelBrowser, ParsedWebhookEventChannelThreeDSRequestorInitiated:
		return true
	}
	return false
}

// Collection resource type
type ParsedWebhookEventCollectionResourceType string

const (
	ParsedWebhookEventCollectionResourceTypeBookTransfer ParsedWebhookEventCollectionResourceType = "BOOK_TRANSFER"
	ParsedWebhookEventCollectionResourceTypePayment      ParsedWebhookEventCollectionResourceType = "PAYMENT"
)

func (r ParsedWebhookEventCollectionResourceType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventCollectionResourceTypeBookTransfer, ParsedWebhookEventCollectionResourceTypePayment:
		return true
	}
	return false
}

// Entity that made the authentication decision. This won't be set for
// authentications for which a decision has not yet been made (e.g. in-flight
// customer decisioning request).
type ParsedWebhookEventDecisionMadeBy string

const (
	ParsedWebhookEventDecisionMadeByLithicRules      ParsedWebhookEventDecisionMadeBy = "LITHIC_RULES"
	ParsedWebhookEventDecisionMadeByLithicDefault    ParsedWebhookEventDecisionMadeBy = "LITHIC_DEFAULT"
	ParsedWebhookEventDecisionMadeByCustomerRules    ParsedWebhookEventDecisionMadeBy = "CUSTOMER_RULES"
	ParsedWebhookEventDecisionMadeByCustomerEndpoint ParsedWebhookEventDecisionMadeBy = "CUSTOMER_ENDPOINT"
	ParsedWebhookEventDecisionMadeByNetwork          ParsedWebhookEventDecisionMadeBy = "NETWORK"
	ParsedWebhookEventDecisionMadeByUnknown          ParsedWebhookEventDecisionMadeBy = "UNKNOWN"
)

func (r ParsedWebhookEventDecisionMadeBy) IsKnown() bool {
	switch r {
	case ParsedWebhookEventDecisionMadeByLithicRules, ParsedWebhookEventDecisionMadeByLithicDefault, ParsedWebhookEventDecisionMadeByCustomerRules, ParsedWebhookEventDecisionMadeByCustomerEndpoint, ParsedWebhookEventDecisionMadeByNetwork, ParsedWebhookEventDecisionMadeByUnknown:
		return true
	}
	return false
}

type ParsedWebhookEventDirection string

const (
	ParsedWebhookEventDirectionCredit ParsedWebhookEventDirection = "CREDIT"
	ParsedWebhookEventDirectionDebit  ParsedWebhookEventDirection = "DEBIT"
)

func (r ParsedWebhookEventDirection) IsKnown() bool {
	switch r {
	case ParsedWebhookEventDirectionCredit, ParsedWebhookEventDirectionDebit:
		return true
	}
	return false
}

// Dispute resolution outcome
type ParsedWebhookEventDisposition string

const (
	ParsedWebhookEventDispositionWon          ParsedWebhookEventDisposition = "WON"
	ParsedWebhookEventDispositionLost         ParsedWebhookEventDisposition = "LOST"
	ParsedWebhookEventDispositionPartiallyWon ParsedWebhookEventDisposition = "PARTIALLY_WON"
	ParsedWebhookEventDispositionWithdrawn    ParsedWebhookEventDisposition = "WITHDRAWN"
	ParsedWebhookEventDispositionDenied       ParsedWebhookEventDisposition = "DENIED"
)

func (r ParsedWebhookEventDisposition) IsKnown() bool {
	switch r {
	case ParsedWebhookEventDispositionWon, ParsedWebhookEventDispositionLost, ParsedWebhookEventDispositionPartiallyWon, ParsedWebhookEventDispositionWithdrawn, ParsedWebhookEventDispositionDenied:
		return true
	}
	return false
}

// Type of documentation to be submitted for verification of an account holder
type ParsedWebhookEventDocumentType string

const (
	ParsedWebhookEventDocumentTypeDriversLicense            ParsedWebhookEventDocumentType = "DRIVERS_LICENSE"
	ParsedWebhookEventDocumentTypePassport                  ParsedWebhookEventDocumentType = "PASSPORT"
	ParsedWebhookEventDocumentTypePassportCard              ParsedWebhookEventDocumentType = "PASSPORT_CARD"
	ParsedWebhookEventDocumentTypeEinLetter                 ParsedWebhookEventDocumentType = "EIN_LETTER"
	ParsedWebhookEventDocumentTypeTaxReturn                 ParsedWebhookEventDocumentType = "TAX_RETURN"
	ParsedWebhookEventDocumentTypeOperatingAgreement        ParsedWebhookEventDocumentType = "OPERATING_AGREEMENT"
	ParsedWebhookEventDocumentTypeCertificateOfFormation    ParsedWebhookEventDocumentType = "CERTIFICATE_OF_FORMATION"
	ParsedWebhookEventDocumentTypeCertificateOfGoodStanding ParsedWebhookEventDocumentType = "CERTIFICATE_OF_GOOD_STANDING"
	ParsedWebhookEventDocumentTypeArticlesOfIncorporation   ParsedWebhookEventDocumentType = "ARTICLES_OF_INCORPORATION"
	ParsedWebhookEventDocumentTypeArticlesOfOrganization    ParsedWebhookEventDocumentType = "ARTICLES_OF_ORGANIZATION"
	ParsedWebhookEventDocumentTypeBylaws                    ParsedWebhookEventDocumentType = "BYLAWS"
	ParsedWebhookEventDocumentTypeGovernmentBusinessLicense ParsedWebhookEventDocumentType = "GOVERNMENT_BUSINESS_LICENSE"
	ParsedWebhookEventDocumentTypePartnershipAgreement      ParsedWebhookEventDocumentType = "PARTNERSHIP_AGREEMENT"
	ParsedWebhookEventDocumentTypeSs4Form                   ParsedWebhookEventDocumentType = "SS4_FORM"
	ParsedWebhookEventDocumentTypeBankStatement             ParsedWebhookEventDocumentType = "BANK_STATEMENT"
	ParsedWebhookEventDocumentTypeUtilityBillStatement      ParsedWebhookEventDocumentType = "UTILITY_BILL_STATEMENT"
	ParsedWebhookEventDocumentTypeSsnCard                   ParsedWebhookEventDocumentType = "SSN_CARD"
	ParsedWebhookEventDocumentTypeItinLetter                ParsedWebhookEventDocumentType = "ITIN_LETTER"
	ParsedWebhookEventDocumentTypeFincenBoiReport           ParsedWebhookEventDocumentType = "FINCEN_BOI_REPORT"
)

func (r ParsedWebhookEventDocumentType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventDocumentTypeDriversLicense, ParsedWebhookEventDocumentTypePassport, ParsedWebhookEventDocumentTypePassportCard, ParsedWebhookEventDocumentTypeEinLetter, ParsedWebhookEventDocumentTypeTaxReturn, ParsedWebhookEventDocumentTypeOperatingAgreement, ParsedWebhookEventDocumentTypeCertificateOfFormation, ParsedWebhookEventDocumentTypeCertificateOfGoodStanding, ParsedWebhookEventDocumentTypeArticlesOfIncorporation, ParsedWebhookEventDocumentTypeArticlesOfOrganization, ParsedWebhookEventDocumentTypeBylaws, ParsedWebhookEventDocumentTypeGovernmentBusinessLicense, ParsedWebhookEventDocumentTypePartnershipAgreement, ParsedWebhookEventDocumentTypeSs4Form, ParsedWebhookEventDocumentTypeBankStatement, ParsedWebhookEventDocumentTypeUtilityBillStatement, ParsedWebhookEventDocumentTypeSsnCard, ParsedWebhookEventDocumentTypeItinLetter, ParsedWebhookEventDocumentTypeFincenBoiReport:
		return true
	}
	return false
}

// The type of card detail that was revealed
type ParsedWebhookEventEmbedType string

const (
	ParsedWebhookEventEmbedTypePan      ParsedWebhookEventEmbedType = "PAN"
	ParsedWebhookEventEmbedTypeCvv      ParsedWebhookEventEmbedType = "CVV"
	ParsedWebhookEventEmbedTypeExpMonth ParsedWebhookEventEmbedType = "EXP_MONTH"
	ParsedWebhookEventEmbedTypeExpYear  ParsedWebhookEventEmbedType = "EXP_YEAR"
)

func (r ParsedWebhookEventEmbedType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventEmbedTypePan, ParsedWebhookEventEmbedTypeCvv, ParsedWebhookEventEmbedTypeExpMonth, ParsedWebhookEventEmbedTypeExpYear:
		return true
	}
	return false
}

// The type of event that occurred.
type ParsedWebhookEventEventType string

const (
	ParsedWebhookEventEventTypeAccountHolderCreated                                     ParsedWebhookEventEventType = "account_holder.created"
	ParsedWebhookEventEventTypeAccountHolderUpdated                                     ParsedWebhookEventEventType = "account_holder.updated"
	ParsedWebhookEventEventTypeAccountHolderVerification                                ParsedWebhookEventEventType = "account_holder.verification"
	ParsedWebhookEventEventTypeAccountHolderDocumentUpdated                             ParsedWebhookEventEventType = "account_holder_document.updated"
	ParsedWebhookEventEventTypeCardAuthorizationApprovalRequest                         ParsedWebhookEventEventType = "card_authorization.approval_request"
	ParsedWebhookEventEventTypeCardAuthorizationChallenge                               ParsedWebhookEventEventType = "card_authorization.challenge"
	ParsedWebhookEventEventTypeCardAuthorizationChallengeResponse                       ParsedWebhookEventEventType = "card_authorization.challenge_response"
	ParsedWebhookEventEventTypeAuthRulesBacktestReportCreated                           ParsedWebhookEventEventType = "auth_rules.backtest_report.created"
	ParsedWebhookEventEventTypeBalanceUpdated                                           ParsedWebhookEventEventType = "balance.updated"
	ParsedWebhookEventEventTypeBookTransferTransactionCreated                           ParsedWebhookEventEventType = "book_transfer_transaction.created"
	ParsedWebhookEventEventTypeBookTransferTransactionUpdated                           ParsedWebhookEventEventType = "book_transfer_transaction.updated"
	ParsedWebhookEventEventTypeCardCreated                                              ParsedWebhookEventEventType = "card.created"
	ParsedWebhookEventEventTypeCardConverted                                            ParsedWebhookEventEventType = "card.converted"
	ParsedWebhookEventEventTypeCardPinUpdated                                           ParsedWebhookEventEventType = "card.pin_updated"
	ParsedWebhookEventEventTypeCardRenewed                                              ParsedWebhookEventEventType = "card.renewed"
	ParsedWebhookEventEventTypeCardReissued                                             ParsedWebhookEventEventType = "card.reissued"
	ParsedWebhookEventEventTypeCardShipped                                              ParsedWebhookEventEventType = "card.shipped"
	ParsedWebhookEventEventTypeCardUpdated                                              ParsedWebhookEventEventType = "card.updated"
	ParsedWebhookEventEventTypeCardTransactionUpdated                                   ParsedWebhookEventEventType = "card_transaction.updated"
	ParsedWebhookEventEventTypeCardTransactionEnhancedDataCreated                       ParsedWebhookEventEventType = "card_transaction.enhanced_data.created"
	ParsedWebhookEventEventTypeCardTransactionEnhancedDataUpdated                       ParsedWebhookEventEventType = "card_transaction.enhanced_data.updated"
	ParsedWebhookEventEventTypeClaimCreated                                             ParsedWebhookEventEventType = "claim.created"
	ParsedWebhookEventEventTypeClaimUpdated                                             ParsedWebhookEventEventType = "claim.updated"
	ParsedWebhookEventEventTypeClaimDocumentUploaded                                    ParsedWebhookEventEventType = "claim_document.uploaded"
	ParsedWebhookEventEventTypeClaimDocumentAccepted                                    ParsedWebhookEventEventType = "claim_document.accepted"
	ParsedWebhookEventEventTypeClaimDocumentRejected                                    ParsedWebhookEventEventType = "claim_document.rejected"
	ParsedWebhookEventEventTypeDigitalWalletTokenizationApprovalRequest                 ParsedWebhookEventEventType = "digital_wallet.tokenization_approval_request"
	ParsedWebhookEventEventTypeDigitalWalletTokenizationResult                          ParsedWebhookEventEventType = "digital_wallet.tokenization_result"
	ParsedWebhookEventEventTypeDigitalWalletTokenizationTwoFactorAuthenticationCode     ParsedWebhookEventEventType = "digital_wallet.tokenization_two_factor_authentication_code"
	ParsedWebhookEventEventTypeDigitalWalletTokenizationTwoFactorAuthenticationCodeSent ParsedWebhookEventEventType = "digital_wallet.tokenization_two_factor_authentication_code_sent"
	ParsedWebhookEventEventTypeDigitalWalletTokenizationUpdated                         ParsedWebhookEventEventType = "digital_wallet.tokenization_updated"
	ParsedWebhookEventEventTypeDisputeUpdated                                           ParsedWebhookEventEventType = "dispute.updated"
	ParsedWebhookEventEventTypeDisputeEvidenceUploadFailed                              ParsedWebhookEventEventType = "dispute_evidence.upload_failed"
	ParsedWebhookEventEventTypeEmbedSessionGenerated                                    ParsedWebhookEventEventType = "embed.session_generated"
	ParsedWebhookEventEventTypeEmbedViewed                                              ParsedWebhookEventEventType = "embed.viewed"
	ParsedWebhookEventEventTypeExternalBankAccountCreated                               ParsedWebhookEventEventType = "external_bank_account.created"
	ParsedWebhookEventEventTypeExternalBankAccountUpdated                               ParsedWebhookEventEventType = "external_bank_account.updated"
	ParsedWebhookEventEventTypeExternalPaymentCreated                                   ParsedWebhookEventEventType = "external_payment.created"
	ParsedWebhookEventEventTypeExternalPaymentUpdated                                   ParsedWebhookEventEventType = "external_payment.updated"
	ParsedWebhookEventEventTypeFinancialAccountCreated                                  ParsedWebhookEventEventType = "financial_account.created"
	ParsedWebhookEventEventTypeFinancialAccountUpdated                                  ParsedWebhookEventEventType = "financial_account.updated"
	ParsedWebhookEventEventTypeFundingEventCreated                                      ParsedWebhookEventEventType = "funding_event.created"
	ParsedWebhookEventEventTypeLoanTapeCreated                                          ParsedWebhookEventEventType = "loan_tape.created"
	ParsedWebhookEventEventTypeLoanTapeUpdated                                          ParsedWebhookEventEventType = "loan_tape.updated"
	ParsedWebhookEventEventTypeManagementOperationCreated                               ParsedWebhookEventEventType = "management_operation.created"
	ParsedWebhookEventEventTypeManagementOperationUpdated                               ParsedWebhookEventEventType = "management_operation.updated"
	ParsedWebhookEventEventTypeInternalTransactionCreated                               ParsedWebhookEventEventType = "internal_transaction.created"
	ParsedWebhookEventEventTypeInternalTransactionUpdated                               ParsedWebhookEventEventType = "internal_transaction.updated"
	ParsedWebhookEventEventTypeNetworkTotalCreated                                      ParsedWebhookEventEventType = "network_total.created"
	ParsedWebhookEventEventTypeNetworkTotalUpdated                                      ParsedWebhookEventEventType = "network_total.updated"
	ParsedWebhookEventEventTypePaymentTransactionCreated                                ParsedWebhookEventEventType = "payment_transaction.created"
	ParsedWebhookEventEventTypePaymentTransactionUpdated                                ParsedWebhookEventEventType = "payment_transaction.updated"
	ParsedWebhookEventEventTypeSettlementReportUpdated                                  ParsedWebhookEventEventType = "settlement_report.updated"
	ParsedWebhookEventEventTypeStatementsCreated                                        ParsedWebhookEventEventType = "statements.created"
	ParsedWebhookEventEventTypeThreeDSAuthenticationCreated                             ParsedWebhookEventEventType = "three_ds_authentication.created"
	ParsedWebhookEventEventTypeThreeDSAuthenticationUpdated                             ParsedWebhookEventEventType = "three_ds_authentication.updated"
	ParsedWebhookEventEventTypeThreeDSAuthenticationChallenge                           ParsedWebhookEventEventType = "three_ds_authentication.challenge"
	ParsedWebhookEventEventTypeTokenizationApprovalRequest                              ParsedWebhookEventEventType = "tokenization.approval_request"
	ParsedWebhookEventEventTypeTokenizationResult                                       ParsedWebhookEventEventType = "tokenization.result"
	ParsedWebhookEventEventTypeTokenizationTwoFactorAuthenticationCode                  ParsedWebhookEventEventType = "tokenization.two_factor_authentication_code"
	ParsedWebhookEventEventTypeTokenizationTwoFactorAuthenticationCodeSent              ParsedWebhookEventEventType = "tokenization.two_factor_authentication_code_sent"
	ParsedWebhookEventEventTypeTokenizationUpdated                                      ParsedWebhookEventEventType = "tokenization.updated"
	ParsedWebhookEventEventTypeThreeDSAuthenticationApprovalRequest                     ParsedWebhookEventEventType = "three_ds_authentication.approval_request"
	ParsedWebhookEventEventTypeDisputeTransactionCreated                                ParsedWebhookEventEventType = "dispute_transaction.created"
	ParsedWebhookEventEventTypeDisputeTransactionUpdated                                ParsedWebhookEventEventType = "dispute_transaction.updated"
)

func (r ParsedWebhookEventEventType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventEventTypeAccountHolderCreated, ParsedWebhookEventEventTypeAccountHolderUpdated, ParsedWebhookEventEventTypeAccountHolderVerification, ParsedWebhookEventEventTypeAccountHolderDocumentUpdated, ParsedWebhookEventEventTypeCardAuthorizationApprovalRequest, ParsedWebhookEventEventTypeCardAuthorizationChallenge, ParsedWebhookEventEventTypeCardAuthorizationChallengeResponse, ParsedWebhookEventEventTypeAuthRulesBacktestReportCreated, ParsedWebhookEventEventTypeBalanceUpdated, ParsedWebhookEventEventTypeBookTransferTransactionCreated, ParsedWebhookEventEventTypeBookTransferTransactionUpdated, ParsedWebhookEventEventTypeCardCreated, ParsedWebhookEventEventTypeCardConverted, ParsedWebhookEventEventTypeCardPinUpdated, ParsedWebhookEventEventTypeCardRenewed, ParsedWebhookEventEventTypeCardReissued, ParsedWebhookEventEventTypeCardShipped, ParsedWebhookEventEventTypeCardUpdated, ParsedWebhookEventEventTypeCardTransactionUpdated, ParsedWebhookEventEventTypeCardTransactionEnhancedDataCreated, ParsedWebhookEventEventTypeCardTransactionEnhancedDataUpdated, ParsedWebhookEventEventTypeClaimCreated, ParsedWebhookEventEventTypeClaimUpdated, ParsedWebhookEventEventTypeClaimDocumentUploaded, ParsedWebhookEventEventTypeClaimDocumentAccepted, ParsedWebhookEventEventTypeClaimDocumentRejected, ParsedWebhookEventEventTypeDigitalWalletTokenizationApprovalRequest, ParsedWebhookEventEventTypeDigitalWalletTokenizationResult, ParsedWebhookEventEventTypeDigitalWalletTokenizationTwoFactorAuthenticationCode, ParsedWebhookEventEventTypeDigitalWalletTokenizationTwoFactorAuthenticationCodeSent, ParsedWebhookEventEventTypeDigitalWalletTokenizationUpdated, ParsedWebhookEventEventTypeDisputeUpdated, ParsedWebhookEventEventTypeDisputeEvidenceUploadFailed, ParsedWebhookEventEventTypeEmbedSessionGenerated, ParsedWebhookEventEventTypeEmbedViewed, ParsedWebhookEventEventTypeExternalBankAccountCreated, ParsedWebhookEventEventTypeExternalBankAccountUpdated, ParsedWebhookEventEventTypeExternalPaymentCreated, ParsedWebhookEventEventTypeExternalPaymentUpdated, ParsedWebhookEventEventTypeFinancialAccountCreated, ParsedWebhookEventEventTypeFinancialAccountUpdated, ParsedWebhookEventEventTypeFundingEventCreated, ParsedWebhookEventEventTypeLoanTapeCreated, ParsedWebhookEventEventTypeLoanTapeUpdated, ParsedWebhookEventEventTypeManagementOperationCreated, ParsedWebhookEventEventTypeManagementOperationUpdated, ParsedWebhookEventEventTypeInternalTransactionCreated, ParsedWebhookEventEventTypeInternalTransactionUpdated, ParsedWebhookEventEventTypeNetworkTotalCreated, ParsedWebhookEventEventTypeNetworkTotalUpdated, ParsedWebhookEventEventTypePaymentTransactionCreated, ParsedWebhookEventEventTypePaymentTransactionUpdated, ParsedWebhookEventEventTypeSettlementReportUpdated, ParsedWebhookEventEventTypeStatementsCreated, ParsedWebhookEventEventTypeThreeDSAuthenticationCreated, ParsedWebhookEventEventTypeThreeDSAuthenticationUpdated, ParsedWebhookEventEventTypeThreeDSAuthenticationChallenge, ParsedWebhookEventEventTypeTokenizationApprovalRequest, ParsedWebhookEventEventTypeTokenizationResult, ParsedWebhookEventEventTypeTokenizationTwoFactorAuthenticationCode, ParsedWebhookEventEventTypeTokenizationTwoFactorAuthenticationCodeSent, ParsedWebhookEventEventTypeTokenizationUpdated, ParsedWebhookEventEventTypeThreeDSAuthenticationApprovalRequest, ParsedWebhookEventEventTypeDisputeTransactionCreated, ParsedWebhookEventEventTypeDisputeTransactionUpdated:
		return true
	}
	return false
}

// Reason the document failed validation. Null unless `status` is `REJECTED`
type ParsedWebhookEventFailureReason string

const (
	ParsedWebhookEventFailureReasonInvalidMimeType ParsedWebhookEventFailureReason = "INVALID_MIME_TYPE"
	ParsedWebhookEventFailureReasonFileTooLarge    ParsedWebhookEventFailureReason = "FILE_TOO_LARGE"
	ParsedWebhookEventFailureReasonFileEmpty       ParsedWebhookEventFailureReason = "FILE_EMPTY"
	ParsedWebhookEventFailureReasonCorruptFile     ParsedWebhookEventFailureReason = "CORRUPT_FILE"
	ParsedWebhookEventFailureReasonOther           ParsedWebhookEventFailureReason = "OTHER"
)

func (r ParsedWebhookEventFailureReason) IsKnown() bool {
	switch r {
	case ParsedWebhookEventFailureReasonInvalidMimeType, ParsedWebhookEventFailureReasonFileTooLarge, ParsedWebhookEventFailureReasonFileEmpty, ParsedWebhookEventFailureReasonCorruptFile, ParsedWebhookEventFailureReasonOther:
		return true
	}
	return false
}

// TRANSFER - Book Transfer Transaction
type ParsedWebhookEventFamily string

const (
	ParsedWebhookEventFamilyTransfer            ParsedWebhookEventFamily = "TRANSFER"
	ParsedWebhookEventFamilyExternalPayment     ParsedWebhookEventFamily = "EXTERNAL_PAYMENT"
	ParsedWebhookEventFamilyManagementOperation ParsedWebhookEventFamily = "MANAGEMENT_OPERATION"
	ParsedWebhookEventFamilyPayment             ParsedWebhookEventFamily = "PAYMENT"
)

func (r ParsedWebhookEventFamily) IsKnown() bool {
	switch r {
	case ParsedWebhookEventFamilyTransfer, ParsedWebhookEventFamilyExternalPayment, ParsedWebhookEventFamilyManagementOperation, ParsedWebhookEventFamilyPayment:
		return true
	}
	return false
}

// Whether Lithic decisioned on the token, and if so, what the decision was.
// APPROVED/VERIFICATION_REQUIRED/DENIED.
type ParsedWebhookEventIssuerDecision string

const (
	ParsedWebhookEventIssuerDecisionApproved             ParsedWebhookEventIssuerDecision = "APPROVED"
	ParsedWebhookEventIssuerDecisionDenied               ParsedWebhookEventIssuerDecision = "DENIED"
	ParsedWebhookEventIssuerDecisionVerificationRequired ParsedWebhookEventIssuerDecision = "VERIFICATION_REQUIRED"
)

func (r ParsedWebhookEventIssuerDecision) IsKnown() bool {
	switch r {
	case ParsedWebhookEventIssuerDecisionApproved, ParsedWebhookEventIssuerDecisionDenied, ParsedWebhookEventIssuerDecisionVerificationRequired:
		return true
	}
	return false
}

// Either PAYMENT_AUTHENTICATION or NON_PAYMENT_AUTHENTICATION. For
// NON_PAYMENT_AUTHENTICATION, additional_data and transaction fields are not
// populated.
type ParsedWebhookEventMessageCategory string

const (
	ParsedWebhookEventMessageCategoryNonPaymentAuthentication ParsedWebhookEventMessageCategory = "NON_PAYMENT_AUTHENTICATION"
	ParsedWebhookEventMessageCategoryPaymentAuthentication    ParsedWebhookEventMessageCategory = "PAYMENT_AUTHENTICATION"
)

func (r ParsedWebhookEventMessageCategory) IsKnown() bool {
	switch r {
	case ParsedWebhookEventMessageCategoryNonPaymentAuthentication, ParsedWebhookEventMessageCategoryPaymentAuthentication:
		return true
	}
	return false
}

// Transfer method
type ParsedWebhookEventMethod string

const (
	ParsedWebhookEventMethodACHNextDay ParsedWebhookEventMethod = "ACH_NEXT_DAY"
	ParsedWebhookEventMethodACHSameDay ParsedWebhookEventMethod = "ACH_SAME_DAY"
	ParsedWebhookEventMethodWire       ParsedWebhookEventMethod = "WIRE"
	ParsedWebhookEventMethodStablecoin ParsedWebhookEventMethod = "STABLECOIN"
)

func (r ParsedWebhookEventMethod) IsKnown() bool {
	switch r {
	case ParsedWebhookEventMethodACHNextDay, ParsedWebhookEventMethodACHSameDay, ParsedWebhookEventMethodWire, ParsedWebhookEventMethodStablecoin:
		return true
	}
	return false
}

// Card network of the authorization.
type ParsedWebhookEventNetwork string

const (
	ParsedWebhookEventNetworkAllpoint   ParsedWebhookEventNetwork = "ALLPOINT"
	ParsedWebhookEventNetworkAmex       ParsedWebhookEventNetwork = "AMEX"
	ParsedWebhookEventNetworkInterlink  ParsedWebhookEventNetwork = "INTERLINK"
	ParsedWebhookEventNetworkMaestro    ParsedWebhookEventNetwork = "MAESTRO"
	ParsedWebhookEventNetworkMastercard ParsedWebhookEventNetwork = "MASTERCARD"
	ParsedWebhookEventNetworkMoneypass  ParsedWebhookEventNetwork = "MONEYPASS"
	ParsedWebhookEventNetworkNyce       ParsedWebhookEventNetwork = "NYCE"
	ParsedWebhookEventNetworkUnknown    ParsedWebhookEventNetwork = "UNKNOWN"
	ParsedWebhookEventNetworkVisa       ParsedWebhookEventNetwork = "VISA"
)

func (r ParsedWebhookEventNetwork) IsKnown() bool {
	switch r {
	case ParsedWebhookEventNetworkAllpoint, ParsedWebhookEventNetworkAmex, ParsedWebhookEventNetworkInterlink, ParsedWebhookEventNetworkMaestro, ParsedWebhookEventNetworkMastercard, ParsedWebhookEventNetworkMoneypass, ParsedWebhookEventNetworkNyce, ParsedWebhookEventNetworkUnknown, ParsedWebhookEventNetworkVisa:
		return true
	}
	return false
}

type ParsedWebhookEventPaymentType string

const (
	ParsedWebhookEventPaymentTypeDeposit    ParsedWebhookEventPaymentType = "DEPOSIT"
	ParsedWebhookEventPaymentTypeWithdrawal ParsedWebhookEventPaymentType = "WITHDRAWAL"
)

func (r ParsedWebhookEventPaymentType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventPaymentTypeDeposit, ParsedWebhookEventPaymentTypeWithdrawal:
		return true
	}
	return false
}

// The card's PIN status after the update
type ParsedWebhookEventPinStatus string

const (
	ParsedWebhookEventPinStatusOk      ParsedWebhookEventPinStatus = "OK"
	ParsedWebhookEventPinStatusBlocked ParsedWebhookEventPinStatus = "BLOCKED"
)

func (r ParsedWebhookEventPinStatus) IsKnown() bool {
	switch r {
	case ParsedWebhookEventPinStatusOk, ParsedWebhookEventPinStatusBlocked:
		return true
	}
	return false
}

// Dispute reason code provided when creating the claim
type ParsedWebhookEventReason string

const (
	ParsedWebhookEventReasonCardNotPresent                   ParsedWebhookEventReason = "CARD_NOT_PRESENT"
	ParsedWebhookEventReasonCardLost                         ParsedWebhookEventReason = "CARD_LOST"
	ParsedWebhookEventReasonCardStolen                       ParsedWebhookEventReason = "CARD_STOLEN"
	ParsedWebhookEventReasonCardNeverReceived                ParsedWebhookEventReason = "CARD_NEVER_RECEIVED"
	ParsedWebhookEventReasonCounterfeit                      ParsedWebhookEventReason = "COUNTERFEIT"
	ParsedWebhookEventReasonAccountTakeover                  ParsedWebhookEventReason = "ACCOUNT_TAKEOVER"
	ParsedWebhookEventReasonProductNotReceived               ParsedWebhookEventReason = "PRODUCT_NOT_RECEIVED"
	ParsedWebhookEventReasonNotAsDescribed                   ParsedWebhookEventReason = "NOT_AS_DESCRIBED"
	ParsedWebhookEventReasonCreditNotProcessed               ParsedWebhookEventReason = "CREDIT_NOT_PROCESSED"
	ParsedWebhookEventReasonCancelledRecurring               ParsedWebhookEventReason = "CANCELLED_RECURRING"
	ParsedWebhookEventReasonPaidByOtherMeans                 ParsedWebhookEventReason = "PAID_BY_OTHER_MEANS"
	ParsedWebhookEventReasonDuplicateCharge                  ParsedWebhookEventReason = "DUPLICATE_CHARGE"
	ParsedWebhookEventReasonLatePresentment                  ParsedWebhookEventReason = "LATE_PRESENTMENT"
	ParsedWebhookEventReasonIncorrectTransactionCode         ParsedWebhookEventReason = "INCORRECT_TRANSACTION_CODE"
	ParsedWebhookEventReasonNoAuthorization                  ParsedWebhookEventReason = "NO_AUTHORIZATION"
	ParsedWebhookEventReasonDeclined                         ParsedWebhookEventReason = "DECLINED"
	ParsedWebhookEventReasonIncorrectAmount                  ParsedWebhookEventReason = "INCORRECT_AMOUNT"
	ParsedWebhookEventReasonAtmCashNotDispensed              ParsedWebhookEventReason = "ATM_CASH_NOT_DISPENSED"
	ParsedWebhookEventReasonAtmDepositWrongAmount            ParsedWebhookEventReason = "ATM_DEPOSIT_WRONG_AMOUNT"
	ParsedWebhookEventReasonAtmDepositMissing                ParsedWebhookEventReason = "ATM_DEPOSIT_MISSING"
	ParsedWebhookEventReasonAtmCashMisdispense               ParsedWebhookEventReason = "ATM_CASH_MISDISPENSE"
	ParsedWebhookEventReasonCancelled                        ParsedWebhookEventReason = "CANCELLED"
	ParsedWebhookEventReasonDuplicated                       ParsedWebhookEventReason = "DUPLICATED"
	ParsedWebhookEventReasonFraudCardNotPresent              ParsedWebhookEventReason = "FRAUD_CARD_NOT_PRESENT"
	ParsedWebhookEventReasonFraudCardPresent                 ParsedWebhookEventReason = "FRAUD_CARD_PRESENT"
	ParsedWebhookEventReasonFraudOther                       ParsedWebhookEventReason = "FRAUD_OTHER"
	ParsedWebhookEventReasonGoodsServicesNotAsDescribed      ParsedWebhookEventReason = "GOODS_SERVICES_NOT_AS_DESCRIBED"
	ParsedWebhookEventReasonGoodsServicesNotReceived         ParsedWebhookEventReason = "GOODS_SERVICES_NOT_RECEIVED"
	ParsedWebhookEventReasonMissingAuth                      ParsedWebhookEventReason = "MISSING_AUTH"
	ParsedWebhookEventReasonOther                            ParsedWebhookEventReason = "OTHER"
	ParsedWebhookEventReasonProcessingError                  ParsedWebhookEventReason = "PROCESSING_ERROR"
	ParsedWebhookEventReasonRecurringTransactionNotCancelled ParsedWebhookEventReason = "RECURRING_TRANSACTION_NOT_CANCELLED"
	ParsedWebhookEventReasonRefundNotProcessed               ParsedWebhookEventReason = "REFUND_NOT_PROCESSED"
)

func (r ParsedWebhookEventReason) IsKnown() bool {
	switch r {
	case ParsedWebhookEventReasonCardNotPresent, ParsedWebhookEventReasonCardLost, ParsedWebhookEventReasonCardStolen, ParsedWebhookEventReasonCardNeverReceived, ParsedWebhookEventReasonCounterfeit, ParsedWebhookEventReasonAccountTakeover, ParsedWebhookEventReasonProductNotReceived, ParsedWebhookEventReasonNotAsDescribed, ParsedWebhookEventReasonCreditNotProcessed, ParsedWebhookEventReasonCancelledRecurring, ParsedWebhookEventReasonPaidByOtherMeans, ParsedWebhookEventReasonDuplicateCharge, ParsedWebhookEventReasonLatePresentment, ParsedWebhookEventReasonIncorrectTransactionCode, ParsedWebhookEventReasonNoAuthorization, ParsedWebhookEventReasonDeclined, ParsedWebhookEventReasonIncorrectAmount, ParsedWebhookEventReasonAtmCashNotDispensed, ParsedWebhookEventReasonAtmDepositWrongAmount, ParsedWebhookEventReasonAtmDepositMissing, ParsedWebhookEventReasonAtmCashMisdispense, ParsedWebhookEventReasonCancelled, ParsedWebhookEventReasonDuplicated, ParsedWebhookEventReasonFraudCardNotPresent, ParsedWebhookEventReasonFraudCardPresent, ParsedWebhookEventReasonFraudOther, ParsedWebhookEventReasonGoodsServicesNotAsDescribed, ParsedWebhookEventReasonGoodsServicesNotReceived, ParsedWebhookEventReasonMissingAuth, ParsedWebhookEventReasonOther, ParsedWebhookEventReasonProcessingError, ParsedWebhookEventReasonRecurringTransactionNotCancelled, ParsedWebhookEventReasonRefundNotProcessed:
		return true
	}
	return false
}

// Reason for the dispute resolution:
//
// - `CASE_LOST`: This case was lost at final arbitration.
// - `NETWORK_REJECTED`: Network rejected.
// - `NO_DISPUTE_RIGHTS_3DS`: No dispute rights, 3DS.
// - `NO_DISPUTE_RIGHTS_BELOW_THRESHOLD`: No dispute rights, below threshold.
// - `NO_DISPUTE_RIGHTS_CONTACTLESS`: No dispute rights, contactless.
// - `NO_DISPUTE_RIGHTS_HYBRID`: No dispute rights, hybrid.
// - `NO_DISPUTE_RIGHTS_MAX_CHARGEBACKS`: No dispute rights, max chargebacks.
// - `NO_DISPUTE_RIGHTS_OTHER`: No dispute rights, other.
// - `PAST_FILING_DATE`: Past filing date.
// - `PREARBITRATION_REJECTED`: Prearbitration rejected.
// - `PROCESSOR_REJECTED_OTHER`: Processor rejected, other.
// - `REFUNDED`: Refunded.
// - `REFUNDED_AFTER_CHARGEBACK`: Refunded after chargeback.
// - `WITHDRAWN`: Withdrawn.
// - `WON_ARBITRATION`: Won arbitration.
// - `WON_FIRST_CHARGEBACK`: Won first chargeback.
// - `WON_PREARBITRATION`: Won prearbitration.
type ParsedWebhookEventResolutionReason string

const (
	ParsedWebhookEventResolutionReasonCaseLost                      ParsedWebhookEventResolutionReason = "CASE_LOST"
	ParsedWebhookEventResolutionReasonNetworkRejected               ParsedWebhookEventResolutionReason = "NETWORK_REJECTED"
	ParsedWebhookEventResolutionReasonNoDisputeRights3DS            ParsedWebhookEventResolutionReason = "NO_DISPUTE_RIGHTS_3DS"
	ParsedWebhookEventResolutionReasonNoDisputeRightsBelowThreshold ParsedWebhookEventResolutionReason = "NO_DISPUTE_RIGHTS_BELOW_THRESHOLD"
	ParsedWebhookEventResolutionReasonNoDisputeRightsContactless    ParsedWebhookEventResolutionReason = "NO_DISPUTE_RIGHTS_CONTACTLESS"
	ParsedWebhookEventResolutionReasonNoDisputeRightsHybrid         ParsedWebhookEventResolutionReason = "NO_DISPUTE_RIGHTS_HYBRID"
	ParsedWebhookEventResolutionReasonNoDisputeRightsMaxChargebacks ParsedWebhookEventResolutionReason = "NO_DISPUTE_RIGHTS_MAX_CHARGEBACKS"
	ParsedWebhookEventResolutionReasonNoDisputeRightsOther          ParsedWebhookEventResolutionReason = "NO_DISPUTE_RIGHTS_OTHER"
	ParsedWebhookEventResolutionReasonPastFilingDate                ParsedWebhookEventResolutionReason = "PAST_FILING_DATE"
	ParsedWebhookEventResolutionReasonPrearbitrationRejected        ParsedWebhookEventResolutionReason = "PREARBITRATION_REJECTED"
	ParsedWebhookEventResolutionReasonProcessorRejectedOther        ParsedWebhookEventResolutionReason = "PROCESSOR_REJECTED_OTHER"
	ParsedWebhookEventResolutionReasonRefunded                      ParsedWebhookEventResolutionReason = "REFUNDED"
	ParsedWebhookEventResolutionReasonRefundedAfterChargeback       ParsedWebhookEventResolutionReason = "REFUNDED_AFTER_CHARGEBACK"
	ParsedWebhookEventResolutionReasonWithdrawn                     ParsedWebhookEventResolutionReason = "WITHDRAWN"
	ParsedWebhookEventResolutionReasonWonArbitration                ParsedWebhookEventResolutionReason = "WON_ARBITRATION"
	ParsedWebhookEventResolutionReasonWonFirstChargeback            ParsedWebhookEventResolutionReason = "WON_FIRST_CHARGEBACK"
	ParsedWebhookEventResolutionReasonWonPrearbitration             ParsedWebhookEventResolutionReason = "WON_PREARBITRATION"
)

func (r ParsedWebhookEventResolutionReason) IsKnown() bool {
	switch r {
	case ParsedWebhookEventResolutionReasonCaseLost, ParsedWebhookEventResolutionReasonNetworkRejected, ParsedWebhookEventResolutionReasonNoDisputeRights3DS, ParsedWebhookEventResolutionReasonNoDisputeRightsBelowThreshold, ParsedWebhookEventResolutionReasonNoDisputeRightsContactless, ParsedWebhookEventResolutionReasonNoDisputeRightsHybrid, ParsedWebhookEventResolutionReasonNoDisputeRightsMaxChargebacks, ParsedWebhookEventResolutionReasonNoDisputeRightsOther, ParsedWebhookEventResolutionReasonPastFilingDate, ParsedWebhookEventResolutionReasonPrearbitrationRejected, ParsedWebhookEventResolutionReasonProcessorRejectedOther, ParsedWebhookEventResolutionReasonRefunded, ParsedWebhookEventResolutionReasonRefundedAfterChargeback, ParsedWebhookEventResolutionReasonWithdrawn, ParsedWebhookEventResolutionReasonWonArbitration, ParsedWebhookEventResolutionReasonWonFirstChargeback, ParsedWebhookEventResolutionReasonWonPrearbitration:
		return true
	}
	return false
}

// The cardholder's response to the challenge
type ParsedWebhookEventResponse string

const (
	ParsedWebhookEventResponseApprove ParsedWebhookEventResponse = "APPROVE"
	ParsedWebhookEventResponseDecline ParsedWebhookEventResponse = "DECLINE"
)

func (r ParsedWebhookEventResponse) IsKnown() bool {
	switch r {
	case ParsedWebhookEventResponseApprove, ParsedWebhookEventResponseDecline:
		return true
	}
	return false
}

type ParsedWebhookEventResult string

const (
	ParsedWebhookEventResultApproved                    ParsedWebhookEventResult = "APPROVED"
	ParsedWebhookEventResultDeclined                    ParsedWebhookEventResult = "DECLINED"
	ParsedWebhookEventResultAccountPaused               ParsedWebhookEventResult = "ACCOUNT_PAUSED"
	ParsedWebhookEventResultAccountStateReview          ParsedWebhookEventResult = "ACCOUNT_STATE_REVIEW"
	ParsedWebhookEventResultAccountStateTransactionFail ParsedWebhookEventResult = "ACCOUNT_STATE_TRANSACTION_FAIL"
	ParsedWebhookEventResultBankConnectionError         ParsedWebhookEventResult = "BANK_CONNECTION_ERROR"
	ParsedWebhookEventResultBankNotVerified             ParsedWebhookEventResult = "BANK_NOT_VERIFIED"
	ParsedWebhookEventResultCardClosed                  ParsedWebhookEventResult = "CARD_CLOSED"
	ParsedWebhookEventResultCardPaused                  ParsedWebhookEventResult = "CARD_PAUSED"
	ParsedWebhookEventResultDoNotHonorAdvice            ParsedWebhookEventResult = "DO_NOT_HONOR_ADVICE"
	ParsedWebhookEventResultFraudAdvice                 ParsedWebhookEventResult = "FRAUD_ADVICE"
	ParsedWebhookEventResultIgnoredTtlExpiry            ParsedWebhookEventResult = "IGNORED_TTL_EXPIRY"
	ParsedWebhookEventResultSuspectedFraud              ParsedWebhookEventResult = "SUSPECTED_FRAUD"
	ParsedWebhookEventResultInactiveAccount             ParsedWebhookEventResult = "INACTIVE_ACCOUNT"
	ParsedWebhookEventResultIncorrectPin                ParsedWebhookEventResult = "INCORRECT_PIN"
	ParsedWebhookEventResultInvalidCardDetails          ParsedWebhookEventResult = "INVALID_CARD_DETAILS"
	ParsedWebhookEventResultInsufficientFunds           ParsedWebhookEventResult = "INSUFFICIENT_FUNDS"
	ParsedWebhookEventResultInsufficientFundsPreload    ParsedWebhookEventResult = "INSUFFICIENT_FUNDS_PRELOAD"
	ParsedWebhookEventResultInvalidTransaction          ParsedWebhookEventResult = "INVALID_TRANSACTION"
	ParsedWebhookEventResultMerchantBlacklist           ParsedWebhookEventResult = "MERCHANT_BLACKLIST"
	ParsedWebhookEventResultMerchantInvalidAdvice       ParsedWebhookEventResult = "MERCHANT_INVALID_ADVICE"
	ParsedWebhookEventResultOriginalNotFound            ParsedWebhookEventResult = "ORIGINAL_NOT_FOUND"
	ParsedWebhookEventResultPreviouslyCompleted         ParsedWebhookEventResult = "PREVIOUSLY_COMPLETED"
	ParsedWebhookEventResultSingleUseRecharged          ParsedWebhookEventResult = "SINGLE_USE_RECHARGED"
	ParsedWebhookEventResultSwitchInoperativeAdvice     ParsedWebhookEventResult = "SWITCH_INOPERATIVE_ADVICE"
	ParsedWebhookEventResultUnauthorizedMerchant        ParsedWebhookEventResult = "UNAUTHORIZED_MERCHANT"
	ParsedWebhookEventResultUnknownCarduser             ParsedWebhookEventResult = "UNKNOWN_CARDUSER"
	ParsedWebhookEventResultUnknownHostTimeout          ParsedWebhookEventResult = "UNKNOWN_HOST_TIMEOUT"
	ParsedWebhookEventResultUserTransactionLimit        ParsedWebhookEventResult = "USER_TRANSACTION_LIMIT"
)

func (r ParsedWebhookEventResult) IsKnown() bool {
	switch r {
	case ParsedWebhookEventResultApproved, ParsedWebhookEventResultDeclined, ParsedWebhookEventResultAccountPaused, ParsedWebhookEventResultAccountStateReview, ParsedWebhookEventResultAccountStateTransactionFail, ParsedWebhookEventResultBankConnectionError, ParsedWebhookEventResultBankNotVerified, ParsedWebhookEventResultCardClosed, ParsedWebhookEventResultCardPaused, ParsedWebhookEventResultDoNotHonorAdvice, ParsedWebhookEventResultFraudAdvice, ParsedWebhookEventResultIgnoredTtlExpiry, ParsedWebhookEventResultSuspectedFraud, ParsedWebhookEventResultInactiveAccount, ParsedWebhookEventResultIncorrectPin, ParsedWebhookEventResultInvalidCardDetails, ParsedWebhookEventResultInsufficientFunds, ParsedWebhookEventResultInsufficientFundsPreload, ParsedWebhookEventResultInvalidTransaction, ParsedWebhookEventResultMerchantBlacklist, ParsedWebhookEventResultMerchantInvalidAdvice, ParsedWebhookEventResultOriginalNotFound, ParsedWebhookEventResultPreviouslyCompleted, ParsedWebhookEventResultSingleUseRecharged, ParsedWebhookEventResultSwitchInoperativeAdvice, ParsedWebhookEventResultUnauthorizedMerchant, ParsedWebhookEventResultUnknownCarduser, ParsedWebhookEventResultUnknownHostTimeout, ParsedWebhookEventResultUserTransactionLimit:
		return true
	}
	return false
}

// The type of embed session that was generated
type ParsedWebhookEventSessionType string

const (
	ParsedWebhookEventSessionTypeCardEmbed       ParsedWebhookEventSessionType = "CARD_EMBED"
	ParsedWebhookEventSessionTypePinSettingEmbed ParsedWebhookEventSessionType = "PIN_SETTING_EMBED"
)

func (r ParsedWebhookEventSessionType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventSessionTypeCardEmbed, ParsedWebhookEventSessionTypePinSettingEmbed:
		return true
	}
	return false
}

// The specific shipping method used to ship the card.
type ParsedWebhookEventShippingMethod string

const (
	ParsedWebhookEventShippingMethodExUsExpeditedWithTracking             ParsedWebhookEventShippingMethod = "Ex-US expedited with tracking"
	ParsedWebhookEventShippingMethodExUsStandardWithTracking              ParsedWebhookEventShippingMethod = "Ex-US standard with tracking"
	ParsedWebhookEventShippingMethodExUsStandardWithoutTracking           ParsedWebhookEventShippingMethod = "Ex-US standard without tracking"
	ParsedWebhookEventShippingMethodFedEx2Days                            ParsedWebhookEventShippingMethod = "FedEx 2 days"
	ParsedWebhookEventShippingMethodFedExExpress                          ParsedWebhookEventShippingMethod = "FedEx express"
	ParsedWebhookEventShippingMethodFedExOvernight                        ParsedWebhookEventShippingMethod = "FedEx overnight"
	ParsedWebhookEventShippingMethodUspsPriority                          ParsedWebhookEventShippingMethod = "USPS priority"
	ParsedWebhookEventShippingMethodUspsWithTracking                      ParsedWebhookEventShippingMethod = "USPS with tracking"
	ParsedWebhookEventShippingMethodUspsWithoutTrackingEnvelope           ParsedWebhookEventShippingMethod = "USPS without tracking envelope"
	ParsedWebhookEventShippingMethodUspsWithoutTrackingEnvelopeNonMachine ParsedWebhookEventShippingMethod = "USPS without tracking envelope non-machine"
	ParsedWebhookEventShippingMethodUspsWithoutTrackingFlat               ParsedWebhookEventShippingMethod = "USPS without tracking flat"
)

func (r ParsedWebhookEventShippingMethod) IsKnown() bool {
	switch r {
	case ParsedWebhookEventShippingMethodExUsExpeditedWithTracking, ParsedWebhookEventShippingMethodExUsStandardWithTracking, ParsedWebhookEventShippingMethodExUsStandardWithoutTracking, ParsedWebhookEventShippingMethodFedEx2Days, ParsedWebhookEventShippingMethodFedExExpress, ParsedWebhookEventShippingMethodFedExOvernight, ParsedWebhookEventShippingMethodUspsPriority, ParsedWebhookEventShippingMethodUspsWithTracking, ParsedWebhookEventShippingMethodUspsWithoutTrackingEnvelope, ParsedWebhookEventShippingMethodUspsWithoutTrackingEnvelopeNonMachine, ParsedWebhookEventShippingMethodUspsWithoutTrackingFlat:
		return true
	}
	return false
}

// Transaction source
type ParsedWebhookEventSource string

const (
	ParsedWebhookEventSourceLithic   ParsedWebhookEventSource = "LITHIC"
	ParsedWebhookEventSourceExternal ParsedWebhookEventSource = "EXTERNAL"
	ParsedWebhookEventSourceCustomer ParsedWebhookEventSource = "CUSTOMER"
)

func (r ParsedWebhookEventSource) IsKnown() bool {
	switch r {
	case ParsedWebhookEventSourceLithic, ParsedWebhookEventSourceExternal, ParsedWebhookEventSourceCustomer:
		return true
	}
	return false
}

type ParsedWebhookEventStatementType string

const (
	ParsedWebhookEventStatementTypeInitial   ParsedWebhookEventStatementType = "INITIAL"
	ParsedWebhookEventStatementTypePeriodEnd ParsedWebhookEventStatementType = "PERIOD_END"
	ParsedWebhookEventStatementTypeFinal     ParsedWebhookEventStatementType = "FINAL"
)

func (r ParsedWebhookEventStatementType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventStatementTypeInitial, ParsedWebhookEventStatementTypePeriodEnd, ParsedWebhookEventStatementTypeFinal:
		return true
	}
	return false
}

// The status of the account_holder that was created.
type ParsedWebhookEventStatus string

const (
	ParsedWebhookEventStatusAccepted                     ParsedWebhookEventStatus = "ACCEPTED"
	ParsedWebhookEventStatusPendingReview                ParsedWebhookEventStatus = "PENDING_REVIEW"
	ParsedWebhookEventStatusRejected                     ParsedWebhookEventStatus = "REJECTED"
	ParsedWebhookEventStatusAuthorization                ParsedWebhookEventStatus = "AUTHORIZATION"
	ParsedWebhookEventStatusCreditAuthorization          ParsedWebhookEventStatus = "CREDIT_AUTHORIZATION"
	ParsedWebhookEventStatusFinancialAuthorization       ParsedWebhookEventStatus = "FINANCIAL_AUTHORIZATION"
	ParsedWebhookEventStatusFinancialCreditAuthorization ParsedWebhookEventStatus = "FINANCIAL_CREDIT_AUTHORIZATION"
	ParsedWebhookEventStatusBalanceInquiry               ParsedWebhookEventStatus = "BALANCE_INQUIRY"
	ParsedWebhookEventStatusPending                      ParsedWebhookEventStatus = "PENDING"
	ParsedWebhookEventStatusSettled                      ParsedWebhookEventStatus = "SETTLED"
	ParsedWebhookEventStatusDeclined                     ParsedWebhookEventStatus = "DECLINED"
	ParsedWebhookEventStatusReversed                     ParsedWebhookEventStatus = "REVERSED"
	ParsedWebhookEventStatusCanceled                     ParsedWebhookEventStatus = "CANCELED"
	ParsedWebhookEventStatusReturned                     ParsedWebhookEventStatus = "RETURNED"
	ParsedWebhookEventStatusExpired                      ParsedWebhookEventStatus = "EXPIRED"
	ParsedWebhookEventStatusVoided                       ParsedWebhookEventStatus = "VOIDED"
	ParsedWebhookEventStatusInitializing                 ParsedWebhookEventStatus = "INITIALIZING"
	ParsedWebhookEventStatusAwaitingInfo                 ParsedWebhookEventStatus = "AWAITING_INFO"
	ParsedWebhookEventStatusSubmitted                    ParsedWebhookEventStatus = "SUBMITTED"
	ParsedWebhookEventStatusResolved                     ParsedWebhookEventStatus = "RESOLVED"
	ParsedWebhookEventStatusAbandoned                    ParsedWebhookEventStatus = "ABANDONED"
	ParsedWebhookEventStatusValidating                   ParsedWebhookEventStatus = "VALIDATING"
	ParsedWebhookEventStatusArbitration                  ParsedWebhookEventStatus = "ARBITRATION"
	ParsedWebhookEventStatusCaseClosed                   ParsedWebhookEventStatus = "CASE_CLOSED"
	ParsedWebhookEventStatusCaseWon                      ParsedWebhookEventStatus = "CASE_WON"
	ParsedWebhookEventStatusNew                          ParsedWebhookEventStatus = "NEW"
	ParsedWebhookEventStatusPendingCustomer              ParsedWebhookEventStatus = "PENDING_CUSTOMER"
	ParsedWebhookEventStatusPrearbitration               ParsedWebhookEventStatus = "PREARBITRATION"
	ParsedWebhookEventStatusRepresentment                ParsedWebhookEventStatus = "REPRESENTMENT"
	ParsedWebhookEventStatusOpen                         ParsedWebhookEventStatus = "OPEN"
	ParsedWebhookEventStatusClosed                       ParsedWebhookEventStatus = "CLOSED"
	ParsedWebhookEventStatusSuspended                    ParsedWebhookEventStatus = "SUSPENDED"
)

func (r ParsedWebhookEventStatus) IsKnown() bool {
	switch r {
	case ParsedWebhookEventStatusAccepted, ParsedWebhookEventStatusPendingReview, ParsedWebhookEventStatusRejected, ParsedWebhookEventStatusAuthorization, ParsedWebhookEventStatusCreditAuthorization, ParsedWebhookEventStatusFinancialAuthorization, ParsedWebhookEventStatusFinancialCreditAuthorization, ParsedWebhookEventStatusBalanceInquiry, ParsedWebhookEventStatusPending, ParsedWebhookEventStatusSettled, ParsedWebhookEventStatusDeclined, ParsedWebhookEventStatusReversed, ParsedWebhookEventStatusCanceled, ParsedWebhookEventStatusReturned, ParsedWebhookEventStatusExpired, ParsedWebhookEventStatusVoided, ParsedWebhookEventStatusInitializing, ParsedWebhookEventStatusAwaitingInfo, ParsedWebhookEventStatusSubmitted, ParsedWebhookEventStatusResolved, ParsedWebhookEventStatusAbandoned, ParsedWebhookEventStatusValidating, ParsedWebhookEventStatusArbitration, ParsedWebhookEventStatusCaseClosed, ParsedWebhookEventStatusCaseWon, ParsedWebhookEventStatusNew, ParsedWebhookEventStatusPendingCustomer, ParsedWebhookEventStatusPrearbitration, ParsedWebhookEventStatusRepresentment, ParsedWebhookEventStatusOpen, ParsedWebhookEventStatusClosed, ParsedWebhookEventStatusSuspended:
		return true
	}
	return false
}

// Substatus for the financial account
type ParsedWebhookEventSubstatus string

const (
	ParsedWebhookEventSubstatusChargedOffDelinquent  ParsedWebhookEventSubstatus = "CHARGED_OFF_DELINQUENT"
	ParsedWebhookEventSubstatusChargedOffFraud       ParsedWebhookEventSubstatus = "CHARGED_OFF_FRAUD"
	ParsedWebhookEventSubstatusEndUserRequest        ParsedWebhookEventSubstatus = "END_USER_REQUEST"
	ParsedWebhookEventSubstatusBankRequest           ParsedWebhookEventSubstatus = "BANK_REQUEST"
	ParsedWebhookEventSubstatusDelinquent            ParsedWebhookEventSubstatus = "DELINQUENT"
	ParsedWebhookEventSubstatusInterestAndFeesPaused ParsedWebhookEventSubstatus = "INTEREST_AND_FEES_PAUSED"
)

func (r ParsedWebhookEventSubstatus) IsKnown() bool {
	switch r {
	case ParsedWebhookEventSubstatusChargedOffDelinquent, ParsedWebhookEventSubstatusChargedOffFraud, ParsedWebhookEventSubstatusEndUserRequest, ParsedWebhookEventSubstatusBankRequest, ParsedWebhookEventSubstatusDelinquent, ParsedWebhookEventSubstatusInterestAndFeesPaused:
		return true
	}
	return false
}

// Indicates whether a challenge is requested for this transaction
//
//   - `NO_PREFERENCE` - No Preference
//   - `NO_CHALLENGE_REQUESTED` - No Challenge Requested
//   - `CHALLENGE_PREFERENCE` - Challenge requested (3DS Requestor preference)
//   - `CHALLENGE_MANDATE` - Challenge requested (Mandate)
//   - `NO_CHALLENGE_RISK_ALREADY_ASSESSED` - No Challenge requested (Transactional
//     risk analysis is already performed)
//   - `DATA_SHARE_ONLY` - No Challenge requested (Data Share Only)
//   - `OTHER` - Other indicators not captured by above. These are rarely used
type ParsedWebhookEventThreeDSRequestorChallengeIndicator string

const (
	ParsedWebhookEventThreeDSRequestorChallengeIndicatorNoPreference                   ParsedWebhookEventThreeDSRequestorChallengeIndicator = "NO_PREFERENCE"
	ParsedWebhookEventThreeDSRequestorChallengeIndicatorNoChallengeRequested           ParsedWebhookEventThreeDSRequestorChallengeIndicator = "NO_CHALLENGE_REQUESTED"
	ParsedWebhookEventThreeDSRequestorChallengeIndicatorChallengePreference            ParsedWebhookEventThreeDSRequestorChallengeIndicator = "CHALLENGE_PREFERENCE"
	ParsedWebhookEventThreeDSRequestorChallengeIndicatorChallengeMandate               ParsedWebhookEventThreeDSRequestorChallengeIndicator = "CHALLENGE_MANDATE"
	ParsedWebhookEventThreeDSRequestorChallengeIndicatorNoChallengeRiskAlreadyAssessed ParsedWebhookEventThreeDSRequestorChallengeIndicator = "NO_CHALLENGE_RISK_ALREADY_ASSESSED"
	ParsedWebhookEventThreeDSRequestorChallengeIndicatorDataShareOnly                  ParsedWebhookEventThreeDSRequestorChallengeIndicator = "DATA_SHARE_ONLY"
	ParsedWebhookEventThreeDSRequestorChallengeIndicatorOther                          ParsedWebhookEventThreeDSRequestorChallengeIndicator = "OTHER"
)

func (r ParsedWebhookEventThreeDSRequestorChallengeIndicator) IsKnown() bool {
	switch r {
	case ParsedWebhookEventThreeDSRequestorChallengeIndicatorNoPreference, ParsedWebhookEventThreeDSRequestorChallengeIndicatorNoChallengeRequested, ParsedWebhookEventThreeDSRequestorChallengeIndicatorChallengePreference, ParsedWebhookEventThreeDSRequestorChallengeIndicatorChallengeMandate, ParsedWebhookEventThreeDSRequestorChallengeIndicatorNoChallengeRiskAlreadyAssessed, ParsedWebhookEventThreeDSRequestorChallengeIndicatorDataShareOnly, ParsedWebhookEventThreeDSRequestorChallengeIndicatorOther:
		return true
	}
	return false
}

// Type of 3DS Requestor Initiated (3RI) request — i.e., a 3DS authentication that
// takes place at the initiation of the merchant rather than the cardholder. The
// most common example of this is where a merchant is authenticating before billing
// for a recurring transaction such as a pay TV subscription or a utility bill.
// Maps to EMV 3DS field `threeRIInd`.
type ParsedWebhookEventThreeRiRequestType string

const (
	ParsedWebhookEventThreeRiRequestTypeAccountVerification         ParsedWebhookEventThreeRiRequestType = "ACCOUNT_VERIFICATION"
	ParsedWebhookEventThreeRiRequestTypeAddCard                     ParsedWebhookEventThreeRiRequestType = "ADD_CARD"
	ParsedWebhookEventThreeRiRequestTypeBillingAgreement            ParsedWebhookEventThreeRiRequestType = "BILLING_AGREEMENT"
	ParsedWebhookEventThreeRiRequestTypeCardSecurityCodeStatusCheck ParsedWebhookEventThreeRiRequestType = "CARD_SECURITY_CODE_STATUS_CHECK"
	ParsedWebhookEventThreeRiRequestTypeDelayedShipment             ParsedWebhookEventThreeRiRequestType = "DELAYED_SHIPMENT"
	ParsedWebhookEventThreeRiRequestTypeDeviceBindingStatusCheck    ParsedWebhookEventThreeRiRequestType = "DEVICE_BINDING_STATUS_CHECK"
	ParsedWebhookEventThreeRiRequestTypeInstallmentTransaction      ParsedWebhookEventThreeRiRequestType = "INSTALLMENT_TRANSACTION"
	ParsedWebhookEventThreeRiRequestTypeMailOrder                   ParsedWebhookEventThreeRiRequestType = "MAIL_ORDER"
	ParsedWebhookEventThreeRiRequestTypeMaintainCardInfo            ParsedWebhookEventThreeRiRequestType = "MAINTAIN_CARD_INFO"
	ParsedWebhookEventThreeRiRequestTypeOtherPayment                ParsedWebhookEventThreeRiRequestType = "OTHER_PAYMENT"
	ParsedWebhookEventThreeRiRequestTypeRecurringTransaction        ParsedWebhookEventThreeRiRequestType = "RECURRING_TRANSACTION"
	ParsedWebhookEventThreeRiRequestTypeSplitPayment                ParsedWebhookEventThreeRiRequestType = "SPLIT_PAYMENT"
	ParsedWebhookEventThreeRiRequestTypeSplitShipment               ParsedWebhookEventThreeRiRequestType = "SPLIT_SHIPMENT"
	ParsedWebhookEventThreeRiRequestTypeTelephoneOrder              ParsedWebhookEventThreeRiRequestType = "TELEPHONE_ORDER"
	ParsedWebhookEventThreeRiRequestTypeTopUp                       ParsedWebhookEventThreeRiRequestType = "TOP_UP"
	ParsedWebhookEventThreeRiRequestTypeTrustListStatusCheck        ParsedWebhookEventThreeRiRequestType = "TRUST_LIST_STATUS_CHECK"
)

func (r ParsedWebhookEventThreeRiRequestType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventThreeRiRequestTypeAccountVerification, ParsedWebhookEventThreeRiRequestTypeAddCard, ParsedWebhookEventThreeRiRequestTypeBillingAgreement, ParsedWebhookEventThreeRiRequestTypeCardSecurityCodeStatusCheck, ParsedWebhookEventThreeRiRequestTypeDelayedShipment, ParsedWebhookEventThreeRiRequestTypeDeviceBindingStatusCheck, ParsedWebhookEventThreeRiRequestTypeInstallmentTransaction, ParsedWebhookEventThreeRiRequestTypeMailOrder, ParsedWebhookEventThreeRiRequestTypeMaintainCardInfo, ParsedWebhookEventThreeRiRequestTypeOtherPayment, ParsedWebhookEventThreeRiRequestTypeRecurringTransaction, ParsedWebhookEventThreeRiRequestTypeSplitPayment, ParsedWebhookEventThreeRiRequestTypeSplitShipment, ParsedWebhookEventThreeRiRequestTypeTelephoneOrder, ParsedWebhookEventThreeRiRequestTypeTopUp, ParsedWebhookEventThreeRiRequestTypeTrustListStatusCheck:
		return true
	}
	return false
}

// The channel through which the tokenization was made.
type ParsedWebhookEventTokenizationChannel string

const (
	ParsedWebhookEventTokenizationChannelDigitalWallet ParsedWebhookEventTokenizationChannel = "DIGITAL_WALLET"
	ParsedWebhookEventTokenizationChannelMerchant      ParsedWebhookEventTokenizationChannel = "MERCHANT"
)

func (r ParsedWebhookEventTokenizationChannel) IsKnown() bool {
	switch r {
	case ParsedWebhookEventTokenizationChannelDigitalWallet, ParsedWebhookEventTokenizationChannelMerchant:
		return true
	}
	return false
}

// The source of the tokenization.
type ParsedWebhookEventTokenizationSource string

const (
	ParsedWebhookEventTokenizationSourceAccountOnFile   ParsedWebhookEventTokenizationSource = "ACCOUNT_ON_FILE"
	ParsedWebhookEventTokenizationSourceContactlessTap  ParsedWebhookEventTokenizationSource = "CONTACTLESS_TAP"
	ParsedWebhookEventTokenizationSourceManualProvision ParsedWebhookEventTokenizationSource = "MANUAL_PROVISION"
	ParsedWebhookEventTokenizationSourcePushProvision   ParsedWebhookEventTokenizationSource = "PUSH_PROVISION"
	ParsedWebhookEventTokenizationSourceToken           ParsedWebhookEventTokenizationSource = "TOKEN"
	ParsedWebhookEventTokenizationSourceUnknown         ParsedWebhookEventTokenizationSource = "UNKNOWN"
)

func (r ParsedWebhookEventTokenizationSource) IsKnown() bool {
	switch r {
	case ParsedWebhookEventTokenizationSourceAccountOnFile, ParsedWebhookEventTokenizationSourceContactlessTap, ParsedWebhookEventTokenizationSourceManualProvision, ParsedWebhookEventTokenizationSourcePushProvision, ParsedWebhookEventTokenizationSourceToken, ParsedWebhookEventTokenizationSourceUnknown:
		return true
	}
	return false
}

// The entity that initiated the transaction.
type ParsedWebhookEventTransactionInitiator string

const (
	ParsedWebhookEventTransactionInitiatorCardholder ParsedWebhookEventTransactionInitiator = "CARDHOLDER"
	ParsedWebhookEventTransactionInitiatorMerchant   ParsedWebhookEventTransactionInitiator = "MERCHANT"
	ParsedWebhookEventTransactionInitiatorUnknown    ParsedWebhookEventTransactionInitiator = "UNKNOWN"
)

func (r ParsedWebhookEventTransactionInitiator) IsKnown() bool {
	switch r {
	case ParsedWebhookEventTransactionInitiatorCardholder, ParsedWebhookEventTransactionInitiatorMerchant, ParsedWebhookEventTransactionInitiatorUnknown:
		return true
	}
	return false
}

// Account Type
type ParsedWebhookEventType string

const (
	ParsedWebhookEventTypeChecking                   ParsedWebhookEventType = "CHECKING"
	ParsedWebhookEventTypeSavings                    ParsedWebhookEventType = "SAVINGS"
	ParsedWebhookEventTypeIssuing                    ParsedWebhookEventType = "ISSUING"
	ParsedWebhookEventTypeReserve                    ParsedWebhookEventType = "RESERVE"
	ParsedWebhookEventTypeOperating                  ParsedWebhookEventType = "OPERATING"
	ParsedWebhookEventTypeChargedOffFees             ParsedWebhookEventType = "CHARGED_OFF_FEES"
	ParsedWebhookEventTypeChargedOffInterest         ParsedWebhookEventType = "CHARGED_OFF_INTEREST"
	ParsedWebhookEventTypeChargedOffPrincipal        ParsedWebhookEventType = "CHARGED_OFF_PRINCIPAL"
	ParsedWebhookEventTypeSecurity                   ParsedWebhookEventType = "SECURITY"
	ParsedWebhookEventTypeProgramReceivables         ParsedWebhookEventType = "PROGRAM_RECEIVABLES"
	ParsedWebhookEventTypeCollection                 ParsedWebhookEventType = "COLLECTION"
	ParsedWebhookEventTypeProgramBankAccountsPayable ParsedWebhookEventType = "PROGRAM_BANK_ACCOUNTS_PAYABLE"
	ParsedWebhookEventTypeEarlyDirectDepositFloat    ParsedWebhookEventType = "EARLY_DIRECT_DEPOSIT_FLOAT"
	ParsedWebhookEventTypeProvisionalCreditAccount   ParsedWebhookEventType = "PROVISIONAL_CREDIT_ACCOUNT"
	ParsedWebhookEventTypeOriginationCredit          ParsedWebhookEventType = "ORIGINATION_CREDIT"
	ParsedWebhookEventTypeOriginationDebit           ParsedWebhookEventType = "ORIGINATION_DEBIT"
	ParsedWebhookEventTypeReceiptCredit              ParsedWebhookEventType = "RECEIPT_CREDIT"
	ParsedWebhookEventTypeReceiptDebit               ParsedWebhookEventType = "RECEIPT_DEBIT"
	ParsedWebhookEventTypeWireInboundPayment         ParsedWebhookEventType = "WIRE_INBOUND_PAYMENT"
	ParsedWebhookEventTypeWireInboundAdmin           ParsedWebhookEventType = "WIRE_INBOUND_ADMIN"
	ParsedWebhookEventTypeWireOutboundPayment        ParsedWebhookEventType = "WIRE_OUTBOUND_PAYMENT"
	ParsedWebhookEventTypeWireOutboundAdmin          ParsedWebhookEventType = "WIRE_OUTBOUND_ADMIN"
	ParsedWebhookEventTypeWireInboundDrawdownRequest ParsedWebhookEventType = "WIRE_INBOUND_DRAWDOWN_REQUEST"
	ParsedWebhookEventTypeStablecoinInbound          ParsedWebhookEventType = "STABLECOIN_INBOUND"
	ParsedWebhookEventTypeStablecoinOutbound         ParsedWebhookEventType = "STABLECOIN_OUTBOUND"
)

func (r ParsedWebhookEventType) IsKnown() bool {
	switch r {
	case ParsedWebhookEventTypeChecking, ParsedWebhookEventTypeSavings, ParsedWebhookEventTypeIssuing, ParsedWebhookEventTypeReserve, ParsedWebhookEventTypeOperating, ParsedWebhookEventTypeChargedOffFees, ParsedWebhookEventTypeChargedOffInterest, ParsedWebhookEventTypeChargedOffPrincipal, ParsedWebhookEventTypeSecurity, ParsedWebhookEventTypeProgramReceivables, ParsedWebhookEventTypeCollection, ParsedWebhookEventTypeProgramBankAccountsPayable, ParsedWebhookEventTypeEarlyDirectDepositFloat, ParsedWebhookEventTypeProvisionalCreditAccount, ParsedWebhookEventTypeOriginationCredit, ParsedWebhookEventTypeOriginationDebit, ParsedWebhookEventTypeReceiptCredit, ParsedWebhookEventTypeReceiptDebit, ParsedWebhookEventTypeWireInboundPayment, ParsedWebhookEventTypeWireInboundAdmin, ParsedWebhookEventTypeWireOutboundPayment, ParsedWebhookEventTypeWireOutboundAdmin, ParsedWebhookEventTypeWireInboundDrawdownRequest, ParsedWebhookEventTypeStablecoinInbound, ParsedWebhookEventTypeStablecoinOutbound:
		return true
	}
	return false
}

// Upload status types:
//
// - `DELETED` - Evidence was deleted.
// - `ERROR` - Evidence upload failed.
// - `PENDING` - Evidence is pending upload.
// - `REJECTED` - Evidence was rejected.
// - `UPLOADED` - Evidence was uploaded.
type ParsedWebhookEventUploadStatus string

const (
	ParsedWebhookEventUploadStatusDeleted  ParsedWebhookEventUploadStatus = "DELETED"
	ParsedWebhookEventUploadStatusError    ParsedWebhookEventUploadStatus = "ERROR"
	ParsedWebhookEventUploadStatusPending  ParsedWebhookEventUploadStatus = "PENDING"
	ParsedWebhookEventUploadStatusRejected ParsedWebhookEventUploadStatus = "REJECTED"
	ParsedWebhookEventUploadStatusUploaded ParsedWebhookEventUploadStatus = "UPLOADED"
)

func (r ParsedWebhookEventUploadStatus) IsKnown() bool {
	switch r {
	case ParsedWebhookEventUploadStatusDeleted, ParsedWebhookEventUploadStatusError, ParsedWebhookEventUploadStatusPending, ParsedWebhookEventUploadStatusRejected, ParsedWebhookEventUploadStatusUploaded:
		return true
	}
	return false
}

// Verification State
type ParsedWebhookEventVerificationState string

const (
	ParsedWebhookEventVerificationStatePending            ParsedWebhookEventVerificationState = "PENDING"
	ParsedWebhookEventVerificationStateEnabled            ParsedWebhookEventVerificationState = "ENABLED"
	ParsedWebhookEventVerificationStateFailedVerification ParsedWebhookEventVerificationState = "FAILED_VERIFICATION"
	ParsedWebhookEventVerificationStateInsufficientFunds  ParsedWebhookEventVerificationState = "INSUFFICIENT_FUNDS"
)

func (r ParsedWebhookEventVerificationState) IsKnown() bool {
	switch r {
	case ParsedWebhookEventVerificationStatePending, ParsedWebhookEventVerificationStateEnabled, ParsedWebhookEventVerificationStateFailedVerification, ParsedWebhookEventVerificationStateInsufficientFunds:
		return true
	}
	return false
}
