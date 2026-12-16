// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package lithic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/lithic-com/lithic-go/internal/apijson"
	"github.com/lithic-com/lithic-go/internal/apiquery"
	"github.com/lithic-com/lithic-go/internal/param"
	"github.com/lithic-com/lithic-go/internal/requestconfig"
	"github.com/lithic-com/lithic-go/option"
	"github.com/lithic-com/lithic-go/packages/pagination"
	"github.com/lithic-com/lithic-go/shared"
)

// TransactionService contains methods and other services that help with
// interacting with the lithic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTransactionService] method instead.
type TransactionService struct {
	Options                []option.RequestOption
	EnhancedCommercialData *TransactionEnhancedCommercialDataService
	Events                 *TransactionEventService
}

// NewTransactionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewTransactionService(opts ...option.RequestOption) (r *TransactionService) {
	r = &TransactionService{}
	r.Options = opts
	r.EnhancedCommercialData = NewTransactionEnhancedCommercialDataService(opts...)
	r.Events = NewTransactionEventService(opts...)
	return
}

// Get a specific card transaction. All amounts are in the smallest unit of their
// respective currency (e.g., cents for USD).
func (r *TransactionService) Get(ctx context.Context, transactionToken string, opts ...option.RequestOption) (res *Transaction, err error) {
	opts = slices.Concat(r.Options, opts)
	if transactionToken == "" {
		err = errors.New("missing required transaction_token parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/transactions/%s", transactionToken)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List card transactions. All amounts are in the smallest unit of their respective
// currency (e.g., cents for USD) and inclusive of any acquirer fees.
func (r *TransactionService) List(ctx context.Context, query TransactionListParams, opts ...option.RequestOption) (res *pagination.CursorPage[Transaction], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/transactions"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List card transactions. All amounts are in the smallest unit of their respective
// currency (e.g., cents for USD) and inclusive of any acquirer fees.
func (r *TransactionService) ListAutoPaging(ctx context.Context, query TransactionListParams, opts ...option.RequestOption) *pagination.CursorPageAutoPager[Transaction] {
	return pagination.NewCursorPageAutoPager(r.List(ctx, query, opts...))
}

// Expire authorization
func (r *TransactionService) ExpireAuthorization(ctx context.Context, transactionToken string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if transactionToken == "" {
		err = errors.New("missing required transaction_token parameter")
		return err
	}
	path := fmt.Sprintf("v1/transactions/%s/expire_authorization", transactionToken)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

// Route a card transaction to a financial account. Only available for select use
// cases and programs.
func (r *TransactionService) Route(ctx context.Context, transactionToken string, body TransactionRouteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if transactionToken == "" {
		err = errors.New("missing required transaction_token parameter")
		return err
	}
	path := fmt.Sprintf("v1/transactions/%s/route", transactionToken)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

// Simulates an authorization request from the card network as if it came from a
// merchant acquirer. If you are configured for ASA, simulating authorizations
// requires your ASA client to be set up properly, i.e. be able to respond to the
// ASA request with a valid JSON. For users that are not configured for ASA, a
// daily transaction limit of $5000 USD is applied by default. You can update this
// limit via the
// [update account](https://docs.lithic.com/reference/patchaccountbytoken)
// endpoint.
func (r *TransactionService) SimulateAuthorization(ctx context.Context, body TransactionSimulateAuthorizationParams, opts ...option.RequestOption) (res *TransactionSimulateAuthorizationResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/authorize"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Simulates an authorization advice from the card network as if it came from a
// merchant acquirer. An authorization advice changes the pending amount of the
// transaction.
func (r *TransactionService) SimulateAuthorizationAdvice(ctx context.Context, body TransactionSimulateAuthorizationAdviceParams, opts ...option.RequestOption) (res *TransactionSimulateAuthorizationAdviceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/authorization_advice"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Clears an existing authorization, either debit or credit. After this event, the
// transaction transitions from `PENDING` to `SETTLED` status.
//
// If `amount` is not set, the full amount of the transaction will be cleared. This
// endpoint may be called multiple times against the same authorization to simulate
// a multiple-completion scenario, with each call creating a separate clearing
// event.
func (r *TransactionService) SimulateClearing(ctx context.Context, body TransactionSimulateClearingParams, opts ...option.RequestOption) (res *TransactionSimulateClearingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/clearing"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Simulates a credit authorization advice from the card network. This message
// indicates that the network approved a credit authorization on your behalf.
//
// Deprecated: use `SimulateCreditAuthorizationAdvice` instead
func (r *TransactionService) SimulateCreditAuthorization(ctx context.Context, body TransactionSimulateCreditAuthorizationParams, opts ...option.RequestOption) (res *TransactionSimulateCreditAuthorizationResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/credit_authorization_advice"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Simulates a credit authorization advice from the card network. This message
// indicates that the network approved a credit authorization on your behalf.
func (r *TransactionService) SimulateCreditAuthorizationAdvice(ctx context.Context, body TransactionSimulateCreditAuthorizationAdviceParams, opts ...option.RequestOption) (res *TransactionSimulateCreditAuthorizationAdviceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/credit_authorization_advice"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns, or refunds, an amount back to a card. Returns simulated via this
// endpoint clear immediately, without prior authorization, and result in a
// `SETTLED` transaction status.
func (r *TransactionService) SimulateReturn(ctx context.Context, body TransactionSimulateReturnParams, opts ...option.RequestOption) (res *TransactionSimulateReturnResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/return"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Reverses a return, i.e. a credit transaction with a `SETTLED` status. Returns
// can be financial credit authorizations, or credit authorizations that have
// cleared.
func (r *TransactionService) SimulateReturnReversal(ctx context.Context, body TransactionSimulateReturnReversalParams, opts ...option.RequestOption) (res *TransactionSimulateReturnReversalResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/return_reversal"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Voids a pending authorization. If `amount` is not set, the full amount will be
// voided. Can be used on partially voided transactions but not partially cleared
// transactions. _Simulating an authorization expiry on credit authorizations or
// credit authorization advice is not currently supported but will be added soon._
func (r *TransactionService) SimulateVoid(ctx context.Context, body TransactionSimulateVoidParams, opts ...option.RequestOption) (res *TransactionSimulateVoidResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/void"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type CardholderAuthentication struct {
	// Indicates the method used to authenticate the cardholder.
	AuthenticationMethod CardholderAuthenticationAuthenticationMethod `json:"authentication_method" api:"required"`
	// Indicates the outcome of the 3DS authentication process.
	AuthenticationResult CardholderAuthenticationAuthenticationResult `json:"authentication_result" api:"required"`
	// Indicates which party made the 3DS authentication decision.
	DecisionMadeBy CardholderAuthenticationDecisionMadeBy `json:"decision_made_by" api:"required"`
	// Indicates whether chargeback liability shift applies to the transaction.
	// Possible enum values:
	//
	//   - `3DS_AUTHENTICATED`: The transaction was fully authenticated through a 3-D
	//     Secure flow, chargeback liability shift applies.
	//   - `NONE`: Chargeback liability shift has not shifted to the issuer, i.e. the
	//     merchant is liable.
	//   - `TOKEN_AUTHENTICATED`: The transaction was a tokenized payment with validated
	//     cryptography, possibly recurring. Chargeback liability shift to the issuer
	//     applies.
	LiabilityShift CardholderAuthenticationLiabilityShift `json:"liability_shift" api:"required"`
	// Unique identifier you can use to match a given 3DS authentication (available via
	// the three_ds_authentication.created event webhook) and the transaction. Note
	// that in cases where liability shift does not occur, this token is matched to the
	// transaction on a best-effort basis.
	ThreeDSAuthenticationToken string                       `json:"three_ds_authentication_token" api:"required,nullable" format:"uuid"`
	JSON                       cardholderAuthenticationJSON `json:"-"`
}

// cardholderAuthenticationJSON contains the JSON metadata for the struct
// [CardholderAuthentication]
type cardholderAuthenticationJSON struct {
	AuthenticationMethod       apijson.Field
	AuthenticationResult       apijson.Field
	DecisionMadeBy             apijson.Field
	LiabilityShift             apijson.Field
	ThreeDSAuthenticationToken apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *CardholderAuthentication) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r cardholderAuthenticationJSON) RawJSON() string {
	return r.raw
}

// Indicates the method used to authenticate the cardholder.
type CardholderAuthenticationAuthenticationMethod string

const (
	CardholderAuthenticationAuthenticationMethodFrictionless CardholderAuthenticationAuthenticationMethod = "FRICTIONLESS"
	CardholderAuthenticationAuthenticationMethodChallenge    CardholderAuthenticationAuthenticationMethod = "CHALLENGE"
	CardholderAuthenticationAuthenticationMethodNone         CardholderAuthenticationAuthenticationMethod = "NONE"
)

func (r CardholderAuthenticationAuthenticationMethod) IsKnown() bool {
	switch r {
	case CardholderAuthenticationAuthenticationMethodFrictionless, CardholderAuthenticationAuthenticationMethodChallenge, CardholderAuthenticationAuthenticationMethodNone:
		return true
	}
	return false
}

// Indicates the outcome of the 3DS authentication process.
type CardholderAuthenticationAuthenticationResult string

const (
	CardholderAuthenticationAuthenticationResultAttempts CardholderAuthenticationAuthenticationResult = "ATTEMPTS"
	CardholderAuthenticationAuthenticationResultDecline  CardholderAuthenticationAuthenticationResult = "DECLINE"
	CardholderAuthenticationAuthenticationResultNone     CardholderAuthenticationAuthenticationResult = "NONE"
	CardholderAuthenticationAuthenticationResultSuccess  CardholderAuthenticationAuthenticationResult = "SUCCESS"
)

func (r CardholderAuthenticationAuthenticationResult) IsKnown() bool {
	switch r {
	case CardholderAuthenticationAuthenticationResultAttempts, CardholderAuthenticationAuthenticationResultDecline, CardholderAuthenticationAuthenticationResultNone, CardholderAuthenticationAuthenticationResultSuccess:
		return true
	}
	return false
}

// Indicates which party made the 3DS authentication decision.
type CardholderAuthenticationDecisionMadeBy string

const (
	CardholderAuthenticationDecisionMadeByCustomerRules    CardholderAuthenticationDecisionMadeBy = "CUSTOMER_RULES"
	CardholderAuthenticationDecisionMadeByCustomerEndpoint CardholderAuthenticationDecisionMadeBy = "CUSTOMER_ENDPOINT"
	CardholderAuthenticationDecisionMadeByLithicDefault    CardholderAuthenticationDecisionMadeBy = "LITHIC_DEFAULT"
	CardholderAuthenticationDecisionMadeByLithicRules      CardholderAuthenticationDecisionMadeBy = "LITHIC_RULES"
	CardholderAuthenticationDecisionMadeByNetwork          CardholderAuthenticationDecisionMadeBy = "NETWORK"
	CardholderAuthenticationDecisionMadeByUnknown          CardholderAuthenticationDecisionMadeBy = "UNKNOWN"
)

func (r CardholderAuthenticationDecisionMadeBy) IsKnown() bool {
	switch r {
	case CardholderAuthenticationDecisionMadeByCustomerRules, CardholderAuthenticationDecisionMadeByCustomerEndpoint, CardholderAuthenticationDecisionMadeByLithicDefault, CardholderAuthenticationDecisionMadeByLithicRules, CardholderAuthenticationDecisionMadeByNetwork, CardholderAuthenticationDecisionMadeByUnknown:
		return true
	}
	return false
}

// Indicates whether chargeback liability shift applies to the transaction.
// Possible enum values:
//
//   - `3DS_AUTHENTICATED`: The transaction was fully authenticated through a 3-D
//     Secure flow, chargeback liability shift applies.
//   - `NONE`: Chargeback liability shift has not shifted to the issuer, i.e. the
//     merchant is liable.
//   - `TOKEN_AUTHENTICATED`: The transaction was a tokenized payment with validated
//     cryptography, possibly recurring. Chargeback liability shift to the issuer
//     applies.
type CardholderAuthenticationLiabilityShift string

const (
	CardholderAuthenticationLiabilityShift3DSAuthenticated   CardholderAuthenticationLiabilityShift = "3DS_AUTHENTICATED"
	CardholderAuthenticationLiabilityShiftTokenAuthenticated CardholderAuthenticationLiabilityShift = "TOKEN_AUTHENTICATED"
	CardholderAuthenticationLiabilityShiftNone               CardholderAuthenticationLiabilityShift = "NONE"
)

func (r CardholderAuthenticationLiabilityShift) IsKnown() bool {
	switch r {
	case CardholderAuthenticationLiabilityShift3DSAuthenticated, CardholderAuthenticationLiabilityShiftTokenAuthenticated, CardholderAuthenticationLiabilityShiftNone:
		return true
	}
	return false
}

type TokenInfo struct {
	// The wallet_type field will indicate the source of the token. Possible token
	// sources include digital wallets (Apple, Google, or Samsung Pay), merchant
	// tokenization, and “other” sources like in-flight commerce. Masterpass is not
	// currently supported and is included for future use.
	WalletType TokenInfoWalletType `json:"wallet_type" api:"required"`
	JSON       tokenInfoJSON       `json:"-"`
}

// tokenInfoJSON contains the JSON metadata for the struct [TokenInfo]
type tokenInfoJSON struct {
	WalletType  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TokenInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r tokenInfoJSON) RawJSON() string {
	return r.raw
}

// The wallet_type field will indicate the source of the token. Possible token
// sources include digital wallets (Apple, Google, or Samsung Pay), merchant
// tokenization, and “other” sources like in-flight commerce. Masterpass is not
// currently supported and is included for future use.
type TokenInfoWalletType string

const (
	TokenInfoWalletTypeApplePay   TokenInfoWalletType = "APPLE_PAY"
	TokenInfoWalletTypeGooglePay  TokenInfoWalletType = "GOOGLE_PAY"
	TokenInfoWalletTypeMasterpass TokenInfoWalletType = "MASTERPASS"
	TokenInfoWalletTypeMerchant   TokenInfoWalletType = "MERCHANT"
	TokenInfoWalletTypeOther      TokenInfoWalletType = "OTHER"
	TokenInfoWalletTypeSamsungPay TokenInfoWalletType = "SAMSUNG_PAY"
)

func (r TokenInfoWalletType) IsKnown() bool {
	switch r {
	case TokenInfoWalletTypeApplePay, TokenInfoWalletTypeGooglePay, TokenInfoWalletTypeMasterpass, TokenInfoWalletTypeMerchant, TokenInfoWalletTypeOther, TokenInfoWalletTypeSamsungPay:
		return true
	}
	return false
}

type Transaction struct {
	// Globally unique identifier.
	Token string `json:"token" api:"required" format:"uuid"`
	// The token for the account associated with this transaction.
	AccountToken string `json:"account_token" api:"required" format:"uuid"`
	// Fee assessed by the merchant and paid for by the cardholder in the smallest unit
	// of the currency. Will be zero if no fee is assessed. Rebates may be transmitted
	// as a negative value to indicate credited fees.
	AcquirerFee int64 `json:"acquirer_fee" api:"required,nullable"`
	// Unique identifier assigned to a transaction by the acquirer that can be used in
	// dispute and chargeback filing. This field has been deprecated in favor of the
	// `acquirer_reference_number` that resides in the event-level `network_info`.
	//
	// Deprecated: deprecated
	AcquirerReferenceNumber string `json:"acquirer_reference_number" api:"required,nullable"`
	// When the transaction is pending, this represents the authorization amount of the
	// transaction in the anticipated settlement currency. Once the transaction has
	// settled, this field represents the settled amount in the settlement currency.
	//
	// Deprecated: deprecated
	Amount  int64              `json:"amount" api:"required"`
	Amounts TransactionAmounts `json:"amounts" api:"required"`
	// The authorization amount of the transaction in the anticipated settlement
	// currency.
	//
	// Deprecated: deprecated
	AuthorizationAmount int64 `json:"authorization_amount" api:"required,nullable"`
	// A fixed-width 6-digit numeric identifier that can be used to identify a
	// transaction with networks.
	AuthorizationCode string         `json:"authorization_code" api:"required,nullable"`
	Avs               TransactionAvs `json:"avs" api:"required,nullable"`
	// Token for the card used in this transaction.
	CardToken                string                   `json:"card_token" api:"required" format:"uuid"`
	CardholderAuthentication CardholderAuthentication `json:"cardholder_authentication" api:"required,nullable"`
	// Date and time when the transaction first occurred. UTC time zone.
	Created               time.Time `json:"created" api:"required" format:"date-time"`
	FinancialAccountToken string    `json:"financial_account_token" api:"required,nullable" format:"uuid"`
	// Merchant information including full location details.
	Merchant TransactionMerchant `json:"merchant" api:"required"`
	// Analogous to the 'amount', but in the merchant currency.
	//
	// Deprecated: deprecated
	MerchantAmount int64 `json:"merchant_amount" api:"required,nullable"`
	// Analogous to the 'authorization_amount', but in the merchant currency.
	//
	// Deprecated: deprecated
	MerchantAuthorizationAmount int64 `json:"merchant_authorization_amount" api:"required,nullable"`
	// 3-character alphabetic ISO 4217 code for the local currency of the transaction.
	//
	// Deprecated: deprecated
	MerchantCurrency string `json:"merchant_currency" api:"required"`
	// Card network of the authorization. Value is `UNKNOWN` when Lithic cannot
	// determine the network code from the upstream provider.
	Network TransactionNetwork `json:"network" api:"required,nullable"`
	// Network-provided score assessing risk level associated with a given
	// authorization. Scores are on a range of 0-999, with 0 representing the lowest
	// risk and 999 representing the highest risk. For Visa transactions, where the raw
	// score has a range of 0-99, Lithic will normalize the score by multiplying the
	// raw score by 10x.
	NetworkRiskScore int64 `json:"network_risk_score" api:"required,nullable"`
	// Point of sale data for the transaction. Null when no point of sale data is
	// available, such as clearing-only records that never went through authorization
	Pos    TransactionPos    `json:"pos" api:"required,nullable"`
	Result TransactionResult `json:"result" api:"required"`
	// Where the cardholder received the service, when different from the card acceptor
	// location. This is populated from network data elements such as Mastercard DE-122
	// SE1 SF9-14 and Visa F34 DS02.
	ServiceLocation TransactionServiceLocation `json:"service_location" api:"required,nullable"`
	// The settled amount of the transaction in the settlement currency.
	//
	// Deprecated: deprecated
	SettledAmount int64 `json:"settled_amount" api:"required"`
	// Status of the transaction.
	Status TransactionStatus `json:"status" api:"required"`
	// Key-value pairs for tagging resources. Tags allow you to associate arbitrary
	// metadata with a resource for your own purposes. A resource can have at most 50
	// tags, with keys up to 40 characters and values up to 500 characters
	Tags      map[string]string `json:"tags" api:"required"`
	TokenInfo TokenInfo         `json:"token_info" api:"required,nullable"`
	// Date and time when the transaction last updated. UTC time zone.
	Updated time.Time          `json:"updated" api:"required" format:"date-time"`
	Events  []TransactionEvent `json:"events"`
	JSON    transactionJSON    `json:"-"`
}

// transactionJSON contains the JSON metadata for the struct [Transaction]
type transactionJSON struct {
	Token                       apijson.Field
	AccountToken                apijson.Field
	AcquirerFee                 apijson.Field
	AcquirerReferenceNumber     apijson.Field
	Amount                      apijson.Field
	Amounts                     apijson.Field
	AuthorizationAmount         apijson.Field
	AuthorizationCode           apijson.Field
	Avs                         apijson.Field
	CardToken                   apijson.Field
	CardholderAuthentication    apijson.Field
	Created                     apijson.Field
	FinancialAccountToken       apijson.Field
	Merchant                    apijson.Field
	MerchantAmount              apijson.Field
	MerchantAuthorizationAmount apijson.Field
	MerchantCurrency            apijson.Field
	Network                     apijson.Field
	NetworkRiskScore            apijson.Field
	Pos                         apijson.Field
	Result                      apijson.Field
	ServiceLocation             apijson.Field
	SettledAmount               apijson.Field
	Status                      apijson.Field
	Tags                        apijson.Field
	TokenInfo                   apijson.Field
	Updated                     apijson.Field
	Events                      apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *Transaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionJSON) RawJSON() string {
	return r.raw
}

type TransactionAmounts struct {
	Cardholder TransactionAmountsCardholder `json:"cardholder" api:"required"`
	Hold       TransactionAmountsHold       `json:"hold" api:"required"`
	Merchant   TransactionAmountsMerchant   `json:"merchant" api:"required"`
	Settlement TransactionAmountsSettlement `json:"settlement" api:"required"`
	JSON       transactionAmountsJSON       `json:"-"`
}

// transactionAmountsJSON contains the JSON metadata for the struct
// [TransactionAmounts]
type transactionAmountsJSON struct {
	Cardholder  apijson.Field
	Hold        apijson.Field
	Merchant    apijson.Field
	Settlement  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionAmountsJSON) RawJSON() string {
	return r.raw
}

type TransactionAmountsCardholder struct {
	// The estimated settled amount of the transaction in the cardholder billing
	// currency.
	Amount int64 `json:"amount" api:"required"`
	// The exchange rate used to convert the merchant amount to the cardholder billing
	// amount.
	ConversionRate string `json:"conversion_rate" api:"required"`
	// 3-character alphabetic ISO 4217 currency
	Currency shared.Currency                  `json:"currency" api:"required"`
	JSON     transactionAmountsCardholderJSON `json:"-"`
}

// transactionAmountsCardholderJSON contains the JSON metadata for the struct
// [TransactionAmountsCardholder]
type transactionAmountsCardholderJSON struct {
	Amount         apijson.Field
	ConversionRate apijson.Field
	Currency       apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *TransactionAmountsCardholder) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionAmountsCardholderJSON) RawJSON() string {
	return r.raw
}

type TransactionAmountsHold struct {
	// The pending amount of the transaction in the anticipated settlement currency.
	Amount int64 `json:"amount" api:"required"`
	// 3-character alphabetic ISO 4217 currency
	Currency shared.Currency            `json:"currency" api:"required"`
	JSON     transactionAmountsHoldJSON `json:"-"`
}

// transactionAmountsHoldJSON contains the JSON metadata for the struct
// [TransactionAmountsHold]
type transactionAmountsHoldJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionAmountsHold) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionAmountsHoldJSON) RawJSON() string {
	return r.raw
}

type TransactionAmountsMerchant struct {
	// The settled amount of the transaction in the merchant currency.
	Amount int64 `json:"amount" api:"required"`
	// 3-character alphabetic ISO 4217 currency
	Currency shared.Currency                `json:"currency" api:"required"`
	JSON     transactionAmountsMerchantJSON `json:"-"`
}

// transactionAmountsMerchantJSON contains the JSON metadata for the struct
// [TransactionAmountsMerchant]
type transactionAmountsMerchantJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionAmountsMerchant) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionAmountsMerchantJSON) RawJSON() string {
	return r.raw
}

type TransactionAmountsSettlement struct {
	// The settled amount of the transaction in the settlement currency.
	Amount int64 `json:"amount" api:"required"`
	// 3-character alphabetic ISO 4217 currency
	Currency shared.Currency                  `json:"currency" api:"required"`
	JSON     transactionAmountsSettlementJSON `json:"-"`
}

// transactionAmountsSettlementJSON contains the JSON metadata for the struct
// [TransactionAmountsSettlement]
type transactionAmountsSettlementJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionAmountsSettlement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionAmountsSettlementJSON) RawJSON() string {
	return r.raw
}

type TransactionAvs struct {
	// Cardholder address
	Address string `json:"address" api:"required"`
	// Cardholder ZIP code
	Zipcode string             `json:"zipcode" api:"required"`
	JSON    transactionAvsJSON `json:"-"`
}

// transactionAvsJSON contains the JSON metadata for the struct [TransactionAvs]
type transactionAvsJSON struct {
	Address     apijson.Field
	Zipcode     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionAvs) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionAvsJSON) RawJSON() string {
	return r.raw
}

// Merchant information including full location details.
type TransactionMerchant struct {
	// Phone number of card acceptor.
	PhoneNumber string `json:"phone_number" api:"required,nullable"`
	// Postal code of card acceptor.
	PostalCode string `json:"postal_code" api:"required,nullable"`
	// Street address of card acceptor.
	StreetAddress string                  `json:"street_address" api:"required,nullable"`
	JSON          transactionMerchantJSON `json:"-"`
	shared.Merchant
}

// transactionMerchantJSON contains the JSON metadata for the struct
// [TransactionMerchant]
type transactionMerchantJSON struct {
	PhoneNumber   apijson.Field
	PostalCode    apijson.Field
	StreetAddress apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *TransactionMerchant) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionMerchantJSON) RawJSON() string {
	return r.raw
}

// Card network of the authorization. Value is `UNKNOWN` when Lithic cannot
// determine the network code from the upstream provider.
type TransactionNetwork string

const (
	TransactionNetworkAllpoint   TransactionNetwork = "ALLPOINT"
	TransactionNetworkAmex       TransactionNetwork = "AMEX"
	TransactionNetworkInterlink  TransactionNetwork = "INTERLINK"
	TransactionNetworkMaestro    TransactionNetwork = "MAESTRO"
	TransactionNetworkMastercard TransactionNetwork = "MASTERCARD"
	TransactionNetworkMoneypass  TransactionNetwork = "MONEYPASS"
	TransactionNetworkNyce       TransactionNetwork = "NYCE"
	TransactionNetworkUnknown    TransactionNetwork = "UNKNOWN"
	TransactionNetworkVisa       TransactionNetwork = "VISA"
)

func (r TransactionNetwork) IsKnown() bool {
	switch r {
	case TransactionNetworkAllpoint, TransactionNetworkAmex, TransactionNetworkInterlink, TransactionNetworkMaestro, TransactionNetworkMastercard, TransactionNetworkMoneypass, TransactionNetworkNyce, TransactionNetworkUnknown, TransactionNetworkVisa:
		return true
	}
	return false
}

// Point of sale data for the transaction. Null when no point of sale data is
// available, such as clearing-only records that never went through authorization
type TransactionPos struct {
	EntryMode TransactionPosEntryMode `json:"entry_mode" api:"required"`
	Terminal  TransactionPosTerminal  `json:"terminal" api:"required"`
	JSON      transactionPosJSON      `json:"-"`
}

// transactionPosJSON contains the JSON metadata for the struct [TransactionPos]
type transactionPosJSON struct {
	EntryMode   apijson.Field
	Terminal    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionPos) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionPosJSON) RawJSON() string {
	return r.raw
}

type TransactionPosEntryMode struct {
	// Card presence indicator
	Card TransactionPosEntryModeCard `json:"card" api:"required"`
	// Cardholder presence indicator
	Cardholder TransactionPosEntryModeCardholder `json:"cardholder" api:"required"`
	// Method of entry for the PAN
	Pan TransactionPosEntryModePan `json:"pan" api:"required"`
	// Indicates whether the cardholder entered the PIN. True if the PIN was entered.
	PinEntered bool                        `json:"pin_entered" api:"required"`
	JSON       transactionPosEntryModeJSON `json:"-"`
}

// transactionPosEntryModeJSON contains the JSON metadata for the struct
// [TransactionPosEntryMode]
type transactionPosEntryModeJSON struct {
	Card        apijson.Field
	Cardholder  apijson.Field
	Pan         apijson.Field
	PinEntered  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionPosEntryMode) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionPosEntryModeJSON) RawJSON() string {
	return r.raw
}

// Card presence indicator
type TransactionPosEntryModeCard string

const (
	TransactionPosEntryModeCardNotPresent    TransactionPosEntryModeCard = "NOT_PRESENT"
	TransactionPosEntryModeCardPreauthorized TransactionPosEntryModeCard = "PREAUTHORIZED"
	TransactionPosEntryModeCardPresent       TransactionPosEntryModeCard = "PRESENT"
	TransactionPosEntryModeCardUnknown       TransactionPosEntryModeCard = "UNKNOWN"
)

func (r TransactionPosEntryModeCard) IsKnown() bool {
	switch r {
	case TransactionPosEntryModeCardNotPresent, TransactionPosEntryModeCardPreauthorized, TransactionPosEntryModeCardPresent, TransactionPosEntryModeCardUnknown:
		return true
	}
	return false
}

// Cardholder presence indicator
type TransactionPosEntryModeCardholder string

const (
	TransactionPosEntryModeCardholderDeferredBilling TransactionPosEntryModeCardholder = "DEFERRED_BILLING"
	TransactionPosEntryModeCardholderElectronicOrder TransactionPosEntryModeCardholder = "ELECTRONIC_ORDER"
	TransactionPosEntryModeCardholderInstallment     TransactionPosEntryModeCardholder = "INSTALLMENT"
	TransactionPosEntryModeCardholderMailOrder       TransactionPosEntryModeCardholder = "MAIL_ORDER"
	TransactionPosEntryModeCardholderNotPresent      TransactionPosEntryModeCardholder = "NOT_PRESENT"
	TransactionPosEntryModeCardholderPreauthorized   TransactionPosEntryModeCardholder = "PREAUTHORIZED"
	TransactionPosEntryModeCardholderPresent         TransactionPosEntryModeCardholder = "PRESENT"
	TransactionPosEntryModeCardholderReoccurring     TransactionPosEntryModeCardholder = "REOCCURRING"
	TransactionPosEntryModeCardholderTelephoneOrder  TransactionPosEntryModeCardholder = "TELEPHONE_ORDER"
	TransactionPosEntryModeCardholderUnknown         TransactionPosEntryModeCardholder = "UNKNOWN"
)

func (r TransactionPosEntryModeCardholder) IsKnown() bool {
	switch r {
	case TransactionPosEntryModeCardholderDeferredBilling, TransactionPosEntryModeCardholderElectronicOrder, TransactionPosEntryModeCardholderInstallment, TransactionPosEntryModeCardholderMailOrder, TransactionPosEntryModeCardholderNotPresent, TransactionPosEntryModeCardholderPreauthorized, TransactionPosEntryModeCardholderPresent, TransactionPosEntryModeCardholderReoccurring, TransactionPosEntryModeCardholderTelephoneOrder, TransactionPosEntryModeCardholderUnknown:
		return true
	}
	return false
}

// Method of entry for the PAN
type TransactionPosEntryModePan string

const (
	TransactionPosEntryModePanAutoEntry           TransactionPosEntryModePan = "AUTO_ENTRY"
	TransactionPosEntryModePanBarCode             TransactionPosEntryModePan = "BAR_CODE"
	TransactionPosEntryModePanContactless         TransactionPosEntryModePan = "CONTACTLESS"
	TransactionPosEntryModePanCredentialOnFile    TransactionPosEntryModePan = "CREDENTIAL_ON_FILE"
	TransactionPosEntryModePanEcommerce           TransactionPosEntryModePan = "ECOMMERCE"
	TransactionPosEntryModePanErrorKeyed          TransactionPosEntryModePan = "ERROR_KEYED"
	TransactionPosEntryModePanErrorMagneticStripe TransactionPosEntryModePan = "ERROR_MAGNETIC_STRIPE"
	TransactionPosEntryModePanIcc                 TransactionPosEntryModePan = "ICC"
	TransactionPosEntryModePanKeyEntered          TransactionPosEntryModePan = "KEY_ENTERED"
	TransactionPosEntryModePanMagneticStripe      TransactionPosEntryModePan = "MAGNETIC_STRIPE"
	TransactionPosEntryModePanManual              TransactionPosEntryModePan = "MANUAL"
	TransactionPosEntryModePanOcr                 TransactionPosEntryModePan = "OCR"
	TransactionPosEntryModePanSecureCardless      TransactionPosEntryModePan = "SECURE_CARDLESS"
	TransactionPosEntryModePanUnknown             TransactionPosEntryModePan = "UNKNOWN"
	TransactionPosEntryModePanUnspecified         TransactionPosEntryModePan = "UNSPECIFIED"
)

func (r TransactionPosEntryModePan) IsKnown() bool {
	switch r {
	case TransactionPosEntryModePanAutoEntry, TransactionPosEntryModePanBarCode, TransactionPosEntryModePanContactless, TransactionPosEntryModePanCredentialOnFile, TransactionPosEntryModePanEcommerce, TransactionPosEntryModePanErrorKeyed, TransactionPosEntryModePanErrorMagneticStripe, TransactionPosEntryModePanIcc, TransactionPosEntryModePanKeyEntered, TransactionPosEntryModePanMagneticStripe, TransactionPosEntryModePanManual, TransactionPosEntryModePanOcr, TransactionPosEntryModePanSecureCardless, TransactionPosEntryModePanUnknown, TransactionPosEntryModePanUnspecified:
		return true
	}
	return false
}

type TransactionPosTerminal struct {
	// True if a clerk is present at the sale.
	Attended bool `json:"attended" api:"required"`
	// True if the terminal is capable of retaining the card.
	CardRetentionCapable bool `json:"card_retention_capable" api:"required"`
	// True if the sale was made at the place of business (vs. mobile).
	OnPremise bool `json:"on_premise" api:"required"`
	// The person that is designated to swipe the card
	Operator TransactionPosTerminalOperator `json:"operator" api:"required"`
	// True if the terminal is capable of partial approval. Partial approval is when
	// part of a transaction is approved and another payment must be used for the
	// remainder. Example scenario: A $40 transaction is attempted on a prepaid card
	// with a $25 balance. If partial approval is enabled, $25 can be authorized, at
	// which point the POS will prompt the user for an additional payment of $15.
	PartialApprovalCapable bool `json:"partial_approval_capable" api:"required"`
	// Status of whether the POS is able to accept PINs
	PinCapability TransactionPosTerminalPinCapability `json:"pin_capability" api:"required"`
	// POS Type
	Type TransactionPosTerminalType `json:"type" api:"required"`
	// Uniquely identifies a terminal at the card acceptor location of acquiring
	// institutions or merchant POS Systems
	AcceptorTerminalID string                     `json:"acceptor_terminal_id" api:"nullable"`
	JSON               transactionPosTerminalJSON `json:"-"`
}

// transactionPosTerminalJSON contains the JSON metadata for the struct
// [TransactionPosTerminal]
type transactionPosTerminalJSON struct {
	Attended               apijson.Field
	CardRetentionCapable   apijson.Field
	OnPremise              apijson.Field
	Operator               apijson.Field
	PartialApprovalCapable apijson.Field
	PinCapability          apijson.Field
	Type                   apijson.Field
	AcceptorTerminalID     apijson.Field
	raw                    string
	ExtraFields            map[string]apijson.Field
}

func (r *TransactionPosTerminal) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionPosTerminalJSON) RawJSON() string {
	return r.raw
}

// The person that is designated to swipe the card
type TransactionPosTerminalOperator string

const (
	TransactionPosTerminalOperatorAdministrative TransactionPosTerminalOperator = "ADMINISTRATIVE"
	TransactionPosTerminalOperatorCardholder     TransactionPosTerminalOperator = "CARDHOLDER"
	TransactionPosTerminalOperatorCardAcceptor   TransactionPosTerminalOperator = "CARD_ACCEPTOR"
	TransactionPosTerminalOperatorUnknown        TransactionPosTerminalOperator = "UNKNOWN"
)

func (r TransactionPosTerminalOperator) IsKnown() bool {
	switch r {
	case TransactionPosTerminalOperatorAdministrative, TransactionPosTerminalOperatorCardholder, TransactionPosTerminalOperatorCardAcceptor, TransactionPosTerminalOperatorUnknown:
		return true
	}
	return false
}

// Status of whether the POS is able to accept PINs
type TransactionPosTerminalPinCapability string

const (
	TransactionPosTerminalPinCapabilityCapable     TransactionPosTerminalPinCapability = "CAPABLE"
	TransactionPosTerminalPinCapabilityInoperative TransactionPosTerminalPinCapability = "INOPERATIVE"
	TransactionPosTerminalPinCapabilityNotCapable  TransactionPosTerminalPinCapability = "NOT_CAPABLE"
	TransactionPosTerminalPinCapabilityUnspecified TransactionPosTerminalPinCapability = "UNSPECIFIED"
)

func (r TransactionPosTerminalPinCapability) IsKnown() bool {
	switch r {
	case TransactionPosTerminalPinCapabilityCapable, TransactionPosTerminalPinCapabilityInoperative, TransactionPosTerminalPinCapabilityNotCapable, TransactionPosTerminalPinCapabilityUnspecified:
		return true
	}
	return false
}

// POS Type
type TransactionPosTerminalType string

const (
	TransactionPosTerminalTypeAdministrative        TransactionPosTerminalType = "ADMINISTRATIVE"
	TransactionPosTerminalTypeAtm                   TransactionPosTerminalType = "ATM"
	TransactionPosTerminalTypeAuthorization         TransactionPosTerminalType = "AUTHORIZATION"
	TransactionPosTerminalTypeCouponMachine         TransactionPosTerminalType = "COUPON_MACHINE"
	TransactionPosTerminalTypeDialTerminal          TransactionPosTerminalType = "DIAL_TERMINAL"
	TransactionPosTerminalTypeEcommerce             TransactionPosTerminalType = "ECOMMERCE"
	TransactionPosTerminalTypeEcr                   TransactionPosTerminalType = "ECR"
	TransactionPosTerminalTypeFuelMachine           TransactionPosTerminalType = "FUEL_MACHINE"
	TransactionPosTerminalTypeHomeTerminal          TransactionPosTerminalType = "HOME_TERMINAL"
	TransactionPosTerminalTypeMicr                  TransactionPosTerminalType = "MICR"
	TransactionPosTerminalTypeOffPremise            TransactionPosTerminalType = "OFF_PREMISE"
	TransactionPosTerminalTypePayment               TransactionPosTerminalType = "PAYMENT"
	TransactionPosTerminalTypePda                   TransactionPosTerminalType = "PDA"
	TransactionPosTerminalTypePhone                 TransactionPosTerminalType = "PHONE"
	TransactionPosTerminalTypePoint                 TransactionPosTerminalType = "POINT"
	TransactionPosTerminalTypePosTerminal           TransactionPosTerminalType = "POS_TERMINAL"
	TransactionPosTerminalTypePublicUtility         TransactionPosTerminalType = "PUBLIC_UTILITY"
	TransactionPosTerminalTypeSelfService           TransactionPosTerminalType = "SELF_SERVICE"
	TransactionPosTerminalTypeTelevision            TransactionPosTerminalType = "TELEVISION"
	TransactionPosTerminalTypeTeller                TransactionPosTerminalType = "TELLER"
	TransactionPosTerminalTypeTravelersCheckMachine TransactionPosTerminalType = "TRAVELERS_CHECK_MACHINE"
	TransactionPosTerminalTypeVending               TransactionPosTerminalType = "VENDING"
	TransactionPosTerminalTypeVoice                 TransactionPosTerminalType = "VOICE"
	TransactionPosTerminalTypeUnknown               TransactionPosTerminalType = "UNKNOWN"
)

func (r TransactionPosTerminalType) IsKnown() bool {
	switch r {
	case TransactionPosTerminalTypeAdministrative, TransactionPosTerminalTypeAtm, TransactionPosTerminalTypeAuthorization, TransactionPosTerminalTypeCouponMachine, TransactionPosTerminalTypeDialTerminal, TransactionPosTerminalTypeEcommerce, TransactionPosTerminalTypeEcr, TransactionPosTerminalTypeFuelMachine, TransactionPosTerminalTypeHomeTerminal, TransactionPosTerminalTypeMicr, TransactionPosTerminalTypeOffPremise, TransactionPosTerminalTypePayment, TransactionPosTerminalTypePda, TransactionPosTerminalTypePhone, TransactionPosTerminalTypePoint, TransactionPosTerminalTypePosTerminal, TransactionPosTerminalTypePublicUtility, TransactionPosTerminalTypeSelfService, TransactionPosTerminalTypeTelevision, TransactionPosTerminalTypeTeller, TransactionPosTerminalTypeTravelersCheckMachine, TransactionPosTerminalTypeVending, TransactionPosTerminalTypeVoice, TransactionPosTerminalTypeUnknown:
		return true
	}
	return false
}

type TransactionResult string

const (
	TransactionResultAccountPaused               TransactionResult = "ACCOUNT_PAUSED"
	TransactionResultAccountStateReview          TransactionResult = "ACCOUNT_STATE_REVIEW"
	TransactionResultAccountStateTransactionFail TransactionResult = "ACCOUNT_STATE_TRANSACTION_FAIL"
	TransactionResultApproved                    TransactionResult = "APPROVED"
	TransactionResultBankConnectionError         TransactionResult = "BANK_CONNECTION_ERROR"
	TransactionResultBankNotVerified             TransactionResult = "BANK_NOT_VERIFIED"
	TransactionResultCardClosed                  TransactionResult = "CARD_CLOSED"
	TransactionResultCardPaused                  TransactionResult = "CARD_PAUSED"
	TransactionResultDeclined                    TransactionResult = "DECLINED"
	TransactionResultDoNotHonorAdvice            TransactionResult = "DO_NOT_HONOR_ADVICE"
	TransactionResultFraudAdvice                 TransactionResult = "FRAUD_ADVICE"
	TransactionResultIgnoredTtlExpiry            TransactionResult = "IGNORED_TTL_EXPIRY"
	TransactionResultSuspectedFraud              TransactionResult = "SUSPECTED_FRAUD"
	TransactionResultInactiveAccount             TransactionResult = "INACTIVE_ACCOUNT"
	TransactionResultIncorrectPin                TransactionResult = "INCORRECT_PIN"
	TransactionResultInvalidCardDetails          TransactionResult = "INVALID_CARD_DETAILS"
	TransactionResultInsufficientFunds           TransactionResult = "INSUFFICIENT_FUNDS"
	TransactionResultInsufficientFundsPreload    TransactionResult = "INSUFFICIENT_FUNDS_PRELOAD"
	TransactionResultInvalidTransaction          TransactionResult = "INVALID_TRANSACTION"
	TransactionResultMerchantBlacklist           TransactionResult = "MERCHANT_BLACKLIST"
	TransactionResultMerchantInvalidAdvice       TransactionResult = "MERCHANT_INVALID_ADVICE"
	TransactionResultOriginalNotFound            TransactionResult = "ORIGINAL_NOT_FOUND"
	TransactionResultPreviouslyCompleted         TransactionResult = "PREVIOUSLY_COMPLETED"
	TransactionResultSingleUseRecharged          TransactionResult = "SINGLE_USE_RECHARGED"
	TransactionResultSwitchInoperativeAdvice     TransactionResult = "SWITCH_INOPERATIVE_ADVICE"
	TransactionResultUnauthorizedMerchant        TransactionResult = "UNAUTHORIZED_MERCHANT"
	TransactionResultUnknownCarduser             TransactionResult = "UNKNOWN_CARDUSER"
	TransactionResultUnknownHostTimeout          TransactionResult = "UNKNOWN_HOST_TIMEOUT"
	TransactionResultUserTransactionLimit        TransactionResult = "USER_TRANSACTION_LIMIT"
)

func (r TransactionResult) IsKnown() bool {
	switch r {
	case TransactionResultAccountPaused, TransactionResultAccountStateReview, TransactionResultAccountStateTransactionFail, TransactionResultApproved, TransactionResultBankConnectionError, TransactionResultBankNotVerified, TransactionResultCardClosed, TransactionResultCardPaused, TransactionResultDeclined, TransactionResultDoNotHonorAdvice, TransactionResultFraudAdvice, TransactionResultIgnoredTtlExpiry, TransactionResultSuspectedFraud, TransactionResultInactiveAccount, TransactionResultIncorrectPin, TransactionResultInvalidCardDetails, TransactionResultInsufficientFunds, TransactionResultInsufficientFundsPreload, TransactionResultInvalidTransaction, TransactionResultMerchantBlacklist, TransactionResultMerchantInvalidAdvice, TransactionResultOriginalNotFound, TransactionResultPreviouslyCompleted, TransactionResultSingleUseRecharged, TransactionResultSwitchInoperativeAdvice, TransactionResultUnauthorizedMerchant, TransactionResultUnknownCarduser, TransactionResultUnknownHostTimeout, TransactionResultUserTransactionLimit:
		return true
	}
	return false
}

// Where the cardholder received the service, when different from the card acceptor
// location. This is populated from network data elements such as Mastercard DE-122
// SE1 SF9-14 and Visa F34 DS02.
type TransactionServiceLocation struct {
	// City of service location.
	City string `json:"city" api:"required,nullable"`
	// Country code of service location, ISO 3166-1 alpha-3.
	Country string `json:"country" api:"required,nullable"`
	// Postal code of service location.
	PostalCode string `json:"postal_code" api:"required,nullable"`
	// State/province code of service location, ISO 3166-2.
	State string `json:"state" api:"required,nullable"`
	// Street address of service location.
	StreetAddress string                         `json:"street_address" api:"required,nullable"`
	JSON          transactionServiceLocationJSON `json:"-"`
}

// transactionServiceLocationJSON contains the JSON metadata for the struct
// [TransactionServiceLocation]
type transactionServiceLocationJSON struct {
	City          apijson.Field
	Country       apijson.Field
	PostalCode    apijson.Field
	State         apijson.Field
	StreetAddress apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *TransactionServiceLocation) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionServiceLocationJSON) RawJSON() string {
	return r.raw
}

// Status of the transaction.
type TransactionStatus string

const (
	TransactionStatusDeclined TransactionStatus = "DECLINED"
	TransactionStatusExpired  TransactionStatus = "EXPIRED"
	TransactionStatusPending  TransactionStatus = "PENDING"
	TransactionStatusSettled  TransactionStatus = "SETTLED"
	TransactionStatusVoided   TransactionStatus = "VOIDED"
)

func (r TransactionStatus) IsKnown() bool {
	switch r {
	case TransactionStatusDeclined, TransactionStatusExpired, TransactionStatusPending, TransactionStatusSettled, TransactionStatusVoided:
		return true
	}
	return false
}

type TransactionEvent struct {
	// Transaction event identifier.
	Token string `json:"token" api:"required" format:"uuid"`
	// Amount of the event in the settlement currency.
	//
	// Deprecated: deprecated
	Amount  int64                    `json:"amount" api:"required"`
	Amounts TransactionEventsAmounts `json:"amounts" api:"required"`
	// RFC 3339 date and time this event entered the system. UTC time zone.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Who decided this authorization. Null when the event carries no authorization
	// decision.
	//
	//   - `CUSTOMER_ENDPOINT`: your ASA endpoint. This includes a decline because your
	//     endpoint did not return a decision and ASA fallback rules did not decide.
	//   - `CUSTOMER_RULES`: one of your Auth Rules.
	//   - `LITHIC_RULES`: Lithic, for example an account or card state check, a
	//     Lithic-managed rule, or an approval with no ASA endpoint and no rule that
	//     declined or challenged.
	//   - `ASA_FALLBACK_RULES`: ASA fallback rules, because a decision could not be
	//     obtained from your ASA endpoint. `detailed_results` also includes the ASA
	//     failure that triggered fallback, for example
	//     `["APPROVED", "CUSTOMER_ASA_TIMEOUT"]` or
	//     `["AUTH_RULE", "CUSTOMER_ASA_TIMEOUT"]`.
	DecisionMadeBy  TransactionEventsDecisionMadeBy   `json:"decision_made_by" api:"required,nullable"`
	DetailedResults []TransactionEventsDetailedResult `json:"detailed_results" api:"required"`
	// Indicates whether the transaction event is a credit or debit to the account.
	EffectivePolarity TransactionEventsEffectivePolarity `json:"effective_polarity" api:"required"`
	// Information provided by the card network in each event. This includes common
	// identifiers shared between you, Lithic, the card network and in some cases the
	// acquirer. These identifiers often link together events within the same
	// transaction lifecycle and can be used to locate a particular transaction, such
	// as during processing of disputes. Not all fields are available in all events,
	// and the presence of these fields is dependent on the card network and the event
	// type. If the field is populated by the network, we will pass it through as is
	// unless otherwise specified. Please consult the official network documentation
	// for more details about these fields and how to use them.
	NetworkInfo TransactionEventsNetworkInfo  `json:"network_info" api:"required,nullable"`
	Result      TransactionEventsResult       `json:"result" api:"required"`
	RuleResults []TransactionEventsRuleResult `json:"rule_results" api:"required"`
	// Type of transaction event
	Type                TransactionEventsType                `json:"type" api:"required"`
	AccountType         TransactionEventsAccountType         `json:"account_type"`
	NetworkSpecificData TransactionEventsNetworkSpecificData `json:"network_specific_data" api:"nullable"`
	JSON                transactionEventJSON                 `json:"-"`
}

// transactionEventJSON contains the JSON metadata for the struct
// [TransactionEvent]
type transactionEventJSON struct {
	Token               apijson.Field
	Amount              apijson.Field
	Amounts             apijson.Field
	Created             apijson.Field
	DecisionMadeBy      apijson.Field
	DetailedResults     apijson.Field
	EffectivePolarity   apijson.Field
	NetworkInfo         apijson.Field
	Result              apijson.Field
	RuleResults         apijson.Field
	Type                apijson.Field
	AccountType         apijson.Field
	NetworkSpecificData apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *TransactionEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsAmounts struct {
	Cardholder TransactionEventsAmountsCardholder `json:"cardholder" api:"required"`
	Merchant   TransactionEventsAmountsMerchant   `json:"merchant" api:"required"`
	Settlement TransactionEventsAmountsSettlement `json:"settlement" api:"required,nullable"`
	JSON       transactionEventsAmountsJSON       `json:"-"`
}

// transactionEventsAmountsJSON contains the JSON metadata for the struct
// [TransactionEventsAmounts]
type transactionEventsAmountsJSON struct {
	Cardholder  apijson.Field
	Merchant    apijson.Field
	Settlement  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionEventsAmounts) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsAmountsJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsAmountsCardholder struct {
	// Amount of the event in the cardholder billing currency.
	Amount int64 `json:"amount" api:"required"`
	// Exchange rate used to convert the merchant amount to the cardholder billing
	// amount.
	ConversionRate string `json:"conversion_rate" api:"required"`
	// 3-character alphabetic ISO 4217 currency
	Currency shared.Currency                        `json:"currency" api:"required"`
	JSON     transactionEventsAmountsCardholderJSON `json:"-"`
}

// transactionEventsAmountsCardholderJSON contains the JSON metadata for the struct
// [TransactionEventsAmountsCardholder]
type transactionEventsAmountsCardholderJSON struct {
	Amount         apijson.Field
	ConversionRate apijson.Field
	Currency       apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *TransactionEventsAmountsCardholder) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsAmountsCardholderJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsAmountsMerchant struct {
	// Amount of the event in the merchant currency.
	Amount int64 `json:"amount" api:"required"`
	// 3-character alphabetic ISO 4217 currency
	Currency shared.Currency                      `json:"currency" api:"required"`
	JSON     transactionEventsAmountsMerchantJSON `json:"-"`
}

// transactionEventsAmountsMerchantJSON contains the JSON metadata for the struct
// [TransactionEventsAmountsMerchant]
type transactionEventsAmountsMerchantJSON struct {
	Amount      apijson.Field
	Currency    apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionEventsAmountsMerchant) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsAmountsMerchantJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsAmountsSettlement struct {
	// Amount of the event, if it is financial, in the settlement currency.
	// Non-financial events do not contain this amount because they do not move funds.
	Amount int64 `json:"amount" api:"required"`
	// Exchange rate used to convert the merchant amount to the settlement amount.
	ConversionRate string `json:"conversion_rate" api:"required"`
	// 3-character alphabetic ISO 4217 currency
	Currency shared.Currency                        `json:"currency" api:"required"`
	JSON     transactionEventsAmountsSettlementJSON `json:"-"`
}

// transactionEventsAmountsSettlementJSON contains the JSON metadata for the struct
// [TransactionEventsAmountsSettlement]
type transactionEventsAmountsSettlementJSON struct {
	Amount         apijson.Field
	ConversionRate apijson.Field
	Currency       apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *TransactionEventsAmountsSettlement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsAmountsSettlementJSON) RawJSON() string {
	return r.raw
}

// Who decided this authorization. Null when the event carries no authorization
// decision.
//
//   - `CUSTOMER_ENDPOINT`: your ASA endpoint. This includes a decline because your
//     endpoint did not return a decision and ASA fallback rules did not decide.
//   - `CUSTOMER_RULES`: one of your Auth Rules.
//   - `LITHIC_RULES`: Lithic, for example an account or card state check, a
//     Lithic-managed rule, or an approval with no ASA endpoint and no rule that
//     declined or challenged.
//   - `ASA_FALLBACK_RULES`: ASA fallback rules, because a decision could not be
//     obtained from your ASA endpoint. `detailed_results` also includes the ASA
//     failure that triggered fallback, for example
//     `["APPROVED", "CUSTOMER_ASA_TIMEOUT"]` or
//     `["AUTH_RULE", "CUSTOMER_ASA_TIMEOUT"]`.
type TransactionEventsDecisionMadeBy string

const (
	TransactionEventsDecisionMadeByCustomerEndpoint TransactionEventsDecisionMadeBy = "CUSTOMER_ENDPOINT"
	TransactionEventsDecisionMadeByCustomerRules    TransactionEventsDecisionMadeBy = "CUSTOMER_RULES"
	TransactionEventsDecisionMadeByLithicRules      TransactionEventsDecisionMadeBy = "LITHIC_RULES"
	TransactionEventsDecisionMadeByAsaFallbackRules TransactionEventsDecisionMadeBy = "ASA_FALLBACK_RULES"
)

func (r TransactionEventsDecisionMadeBy) IsKnown() bool {
	switch r {
	case TransactionEventsDecisionMadeByCustomerEndpoint, TransactionEventsDecisionMadeByCustomerRules, TransactionEventsDecisionMadeByLithicRules, TransactionEventsDecisionMadeByAsaFallbackRules:
		return true
	}
	return false
}

type TransactionEventsDetailedResult string

const (
	TransactionEventsDetailedResultAccountDailySpendLimitExceeded              TransactionEventsDetailedResult = "ACCOUNT_DAILY_SPEND_LIMIT_EXCEEDED"
	TransactionEventsDetailedResultAccountDelinquent                           TransactionEventsDetailedResult = "ACCOUNT_DELINQUENT"
	TransactionEventsDetailedResultAccountInactive                             TransactionEventsDetailedResult = "ACCOUNT_INACTIVE"
	TransactionEventsDetailedResultAccountLifetimeSpendLimitExceeded           TransactionEventsDetailedResult = "ACCOUNT_LIFETIME_SPEND_LIMIT_EXCEEDED"
	TransactionEventsDetailedResultAccountMonthlySpendLimitExceeded            TransactionEventsDetailedResult = "ACCOUNT_MONTHLY_SPEND_LIMIT_EXCEEDED"
	TransactionEventsDetailedResultAccountPaused                               TransactionEventsDetailedResult = "ACCOUNT_PAUSED"
	TransactionEventsDetailedResultAccountUnderReview                          TransactionEventsDetailedResult = "ACCOUNT_UNDER_REVIEW"
	TransactionEventsDetailedResultAddressIncorrect                            TransactionEventsDetailedResult = "ADDRESS_INCORRECT"
	TransactionEventsDetailedResultApproved                                    TransactionEventsDetailedResult = "APPROVED"
	TransactionEventsDetailedResultAuthRuleAllowedCountry                      TransactionEventsDetailedResult = "AUTH_RULE_ALLOWED_COUNTRY"
	TransactionEventsDetailedResultAuthRuleAllowedMcc                          TransactionEventsDetailedResult = "AUTH_RULE_ALLOWED_MCC"
	TransactionEventsDetailedResultAuthRuleBlockedCountry                      TransactionEventsDetailedResult = "AUTH_RULE_BLOCKED_COUNTRY"
	TransactionEventsDetailedResultAuthRuleBlockedMcc                          TransactionEventsDetailedResult = "AUTH_RULE_BLOCKED_MCC"
	TransactionEventsDetailedResultAuthRule                                    TransactionEventsDetailedResult = "AUTH_RULE"
	TransactionEventsDetailedResultCardClosed                                  TransactionEventsDetailedResult = "CARD_CLOSED"
	TransactionEventsDetailedResultCardCryptogramValidationFailure             TransactionEventsDetailedResult = "CARD_CRYPTOGRAM_VALIDATION_FAILURE"
	TransactionEventsDetailedResultCardExpired                                 TransactionEventsDetailedResult = "CARD_EXPIRED"
	TransactionEventsDetailedResultCardExpiryDateIncorrect                     TransactionEventsDetailedResult = "CARD_EXPIRY_DATE_INCORRECT"
	TransactionEventsDetailedResultCardInvalid                                 TransactionEventsDetailedResult = "CARD_INVALID"
	TransactionEventsDetailedResultCardNotActivated                            TransactionEventsDetailedResult = "CARD_NOT_ACTIVATED"
	TransactionEventsDetailedResultCardPaused                                  TransactionEventsDetailedResult = "CARD_PAUSED"
	TransactionEventsDetailedResultCardPinIncorrect                            TransactionEventsDetailedResult = "CARD_PIN_INCORRECT"
	TransactionEventsDetailedResultCardRestricted                              TransactionEventsDetailedResult = "CARD_RESTRICTED"
	TransactionEventsDetailedResultCardSecurityCodeIncorrect                   TransactionEventsDetailedResult = "CARD_SECURITY_CODE_INCORRECT"
	TransactionEventsDetailedResultCardSpendLimitExceeded                      TransactionEventsDetailedResult = "CARD_SPEND_LIMIT_EXCEEDED"
	TransactionEventsDetailedResultContactCardIssuer                           TransactionEventsDetailedResult = "CONTACT_CARD_ISSUER"
	TransactionEventsDetailedResultCustomerAsaTimeout                          TransactionEventsDetailedResult = "CUSTOMER_ASA_TIMEOUT"
	TransactionEventsDetailedResultCustomAsaResult                             TransactionEventsDetailedResult = "CUSTOM_ASA_RESULT"
	TransactionEventsDetailedResultDeclined                                    TransactionEventsDetailedResult = "DECLINED"
	TransactionEventsDetailedResultDoNotHonor                                  TransactionEventsDetailedResult = "DO_NOT_HONOR"
	TransactionEventsDetailedResultDriverNumberInvalid                         TransactionEventsDetailedResult = "DRIVER_NUMBER_INVALID"
	TransactionEventsDetailedResultFormatError                                 TransactionEventsDetailedResult = "FORMAT_ERROR"
	TransactionEventsDetailedResultInsufficientFundingSourceBalance            TransactionEventsDetailedResult = "INSUFFICIENT_FUNDING_SOURCE_BALANCE"
	TransactionEventsDetailedResultInsufficientFunds                           TransactionEventsDetailedResult = "INSUFFICIENT_FUNDS"
	TransactionEventsDetailedResultLithicSystemError                           TransactionEventsDetailedResult = "LITHIC_SYSTEM_ERROR"
	TransactionEventsDetailedResultLithicSystemRateLimit                       TransactionEventsDetailedResult = "LITHIC_SYSTEM_RATE_LIMIT"
	TransactionEventsDetailedResultMalformedAsaResponse                        TransactionEventsDetailedResult = "MALFORMED_ASA_RESPONSE"
	TransactionEventsDetailedResultMerchantInvalid                             TransactionEventsDetailedResult = "MERCHANT_INVALID"
	TransactionEventsDetailedResultMerchantLockedCardAttemptedElsewhere        TransactionEventsDetailedResult = "MERCHANT_LOCKED_CARD_ATTEMPTED_ELSEWHERE"
	TransactionEventsDetailedResultMerchantNotPermitted                        TransactionEventsDetailedResult = "MERCHANT_NOT_PERMITTED"
	TransactionEventsDetailedResultOverReversalAttempted                       TransactionEventsDetailedResult = "OVER_REVERSAL_ATTEMPTED"
	TransactionEventsDetailedResultPinBlocked                                  TransactionEventsDetailedResult = "PIN_BLOCKED"
	TransactionEventsDetailedResultProgramCardSpendLimitExceeded               TransactionEventsDetailedResult = "PROGRAM_CARD_SPEND_LIMIT_EXCEEDED"
	TransactionEventsDetailedResultProgramSuspended                            TransactionEventsDetailedResult = "PROGRAM_SUSPENDED"
	TransactionEventsDetailedResultProgramUsageRestriction                     TransactionEventsDetailedResult = "PROGRAM_USAGE_RESTRICTION"
	TransactionEventsDetailedResultReversalUnmatched                           TransactionEventsDetailedResult = "REVERSAL_UNMATCHED"
	TransactionEventsDetailedResultScaRequired                                 TransactionEventsDetailedResult = "SCA_REQUIRED"
	TransactionEventsDetailedResultSecurityViolation                           TransactionEventsDetailedResult = "SECURITY_VIOLATION"
	TransactionEventsDetailedResultSingleUseCardReattempted                    TransactionEventsDetailedResult = "SINGLE_USE_CARD_REATTEMPTED"
	TransactionEventsDetailedResultSuspectedFraud                              TransactionEventsDetailedResult = "SUSPECTED_FRAUD"
	TransactionEventsDetailedResultTransactionInvalid                          TransactionEventsDetailedResult = "TRANSACTION_INVALID"
	TransactionEventsDetailedResultTransactionNotPermittedToAcquirerOrTerminal TransactionEventsDetailedResult = "TRANSACTION_NOT_PERMITTED_TO_ACQUIRER_OR_TERMINAL"
	TransactionEventsDetailedResultTransactionNotPermittedToIssuerOrCardholder TransactionEventsDetailedResult = "TRANSACTION_NOT_PERMITTED_TO_ISSUER_OR_CARDHOLDER"
	TransactionEventsDetailedResultTransactionPreviouslyCompleted              TransactionEventsDetailedResult = "TRANSACTION_PREVIOUSLY_COMPLETED"
	TransactionEventsDetailedResultUnauthorizedMerchant                        TransactionEventsDetailedResult = "UNAUTHORIZED_MERCHANT"
	TransactionEventsDetailedResultVehicleNumberInvalid                        TransactionEventsDetailedResult = "VEHICLE_NUMBER_INVALID"
	TransactionEventsDetailedResultCardholderChallenged                        TransactionEventsDetailedResult = "CARDHOLDER_CHALLENGED"
	TransactionEventsDetailedResultCardholderChallengeFailed                   TransactionEventsDetailedResult = "CARDHOLDER_CHALLENGE_FAILED"
)

func (r TransactionEventsDetailedResult) IsKnown() bool {
	switch r {
	case TransactionEventsDetailedResultAccountDailySpendLimitExceeded, TransactionEventsDetailedResultAccountDelinquent, TransactionEventsDetailedResultAccountInactive, TransactionEventsDetailedResultAccountLifetimeSpendLimitExceeded, TransactionEventsDetailedResultAccountMonthlySpendLimitExceeded, TransactionEventsDetailedResultAccountPaused, TransactionEventsDetailedResultAccountUnderReview, TransactionEventsDetailedResultAddressIncorrect, TransactionEventsDetailedResultApproved, TransactionEventsDetailedResultAuthRuleAllowedCountry, TransactionEventsDetailedResultAuthRuleAllowedMcc, TransactionEventsDetailedResultAuthRuleBlockedCountry, TransactionEventsDetailedResultAuthRuleBlockedMcc, TransactionEventsDetailedResultAuthRule, TransactionEventsDetailedResultCardClosed, TransactionEventsDetailedResultCardCryptogramValidationFailure, TransactionEventsDetailedResultCardExpired, TransactionEventsDetailedResultCardExpiryDateIncorrect, TransactionEventsDetailedResultCardInvalid, TransactionEventsDetailedResultCardNotActivated, TransactionEventsDetailedResultCardPaused, TransactionEventsDetailedResultCardPinIncorrect, TransactionEventsDetailedResultCardRestricted, TransactionEventsDetailedResultCardSecurityCodeIncorrect, TransactionEventsDetailedResultCardSpendLimitExceeded, TransactionEventsDetailedResultContactCardIssuer, TransactionEventsDetailedResultCustomerAsaTimeout, TransactionEventsDetailedResultCustomAsaResult, TransactionEventsDetailedResultDeclined, TransactionEventsDetailedResultDoNotHonor, TransactionEventsDetailedResultDriverNumberInvalid, TransactionEventsDetailedResultFormatError, TransactionEventsDetailedResultInsufficientFundingSourceBalance, TransactionEventsDetailedResultInsufficientFunds, TransactionEventsDetailedResultLithicSystemError, TransactionEventsDetailedResultLithicSystemRateLimit, TransactionEventsDetailedResultMalformedAsaResponse, TransactionEventsDetailedResultMerchantInvalid, TransactionEventsDetailedResultMerchantLockedCardAttemptedElsewhere, TransactionEventsDetailedResultMerchantNotPermitted, TransactionEventsDetailedResultOverReversalAttempted, TransactionEventsDetailedResultPinBlocked, TransactionEventsDetailedResultProgramCardSpendLimitExceeded, TransactionEventsDetailedResultProgramSuspended, TransactionEventsDetailedResultProgramUsageRestriction, TransactionEventsDetailedResultReversalUnmatched, TransactionEventsDetailedResultScaRequired, TransactionEventsDetailedResultSecurityViolation, TransactionEventsDetailedResultSingleUseCardReattempted, TransactionEventsDetailedResultSuspectedFraud, TransactionEventsDetailedResultTransactionInvalid, TransactionEventsDetailedResultTransactionNotPermittedToAcquirerOrTerminal, TransactionEventsDetailedResultTransactionNotPermittedToIssuerOrCardholder, TransactionEventsDetailedResultTransactionPreviouslyCompleted, TransactionEventsDetailedResultUnauthorizedMerchant, TransactionEventsDetailedResultVehicleNumberInvalid, TransactionEventsDetailedResultCardholderChallenged, TransactionEventsDetailedResultCardholderChallengeFailed:
		return true
	}
	return false
}

// Indicates whether the transaction event is a credit or debit to the account.
type TransactionEventsEffectivePolarity string

const (
	TransactionEventsEffectivePolarityCredit TransactionEventsEffectivePolarity = "CREDIT"
	TransactionEventsEffectivePolarityDebit  TransactionEventsEffectivePolarity = "DEBIT"
)

func (r TransactionEventsEffectivePolarity) IsKnown() bool {
	switch r {
	case TransactionEventsEffectivePolarityCredit, TransactionEventsEffectivePolarityDebit:
		return true
	}
	return false
}

// Information provided by the card network in each event. This includes common
// identifiers shared between you, Lithic, the card network and in some cases the
// acquirer. These identifiers often link together events within the same
// transaction lifecycle and can be used to locate a particular transaction, such
// as during processing of disputes. Not all fields are available in all events,
// and the presence of these fields is dependent on the card network and the event
// type. If the field is populated by the network, we will pass it through as is
// unless otherwise specified. Please consult the official network documentation
// for more details about these fields and how to use them.
type TransactionEventsNetworkInfo struct {
	Acquirer   TransactionEventsNetworkInfoAcquirer   `json:"acquirer" api:"required,nullable"`
	Amex       TransactionEventsNetworkInfoAmex       `json:"amex" api:"required,nullable"`
	Mastercard TransactionEventsNetworkInfoMastercard `json:"mastercard" api:"required,nullable"`
	Visa       TransactionEventsNetworkInfoVisa       `json:"visa" api:"required,nullable"`
	JSON       transactionEventsNetworkInfoJSON       `json:"-"`
}

// transactionEventsNetworkInfoJSON contains the JSON metadata for the struct
// [TransactionEventsNetworkInfo]
type transactionEventsNetworkInfoJSON struct {
	Acquirer    apijson.Field
	Amex        apijson.Field
	Mastercard  apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionEventsNetworkInfo) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsNetworkInfoJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsNetworkInfoAcquirer struct {
	// Identifier assigned by the acquirer, applicable to dual-message transactions
	// only. The acquirer reference number (ARN) is only populated once a transaction
	// has been cleared, and it is not available in all transactions (such as automated
	// fuel dispenser transactions). A single transaction can contain multiple ARNs if
	// the merchant sends multiple clearings.
	AcquirerReferenceNumber string `json:"acquirer_reference_number" api:"required,nullable"`
	// Identifier assigned by the acquirer.
	RetrievalReferenceNumber string                                   `json:"retrieval_reference_number" api:"required,nullable"`
	JSON                     transactionEventsNetworkInfoAcquirerJSON `json:"-"`
}

// transactionEventsNetworkInfoAcquirerJSON contains the JSON metadata for the
// struct [TransactionEventsNetworkInfoAcquirer]
type transactionEventsNetworkInfoAcquirerJSON struct {
	AcquirerReferenceNumber  apijson.Field
	RetrievalReferenceNumber apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *TransactionEventsNetworkInfoAcquirer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsNetworkInfoAcquirerJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsNetworkInfoAmex struct {
	// Identifier assigned by American Express. Matches the `transaction_id` of a prior
	// related event. May be populated in incremental authorizations (authorization
	// requests that augment a previously authorized amount), authorization advices,
	// financial authorizations, and clearings.
	OriginalTransactionID string `json:"original_transaction_id" api:"required,nullable"`
	// Identifier assigned by American Express to link original messages to subsequent
	// messages. Guaranteed by American Express to be unique for each original
	// authorization and financial authorization.
	TransactionID string                               `json:"transaction_id" api:"required,nullable"`
	JSON          transactionEventsNetworkInfoAmexJSON `json:"-"`
}

// transactionEventsNetworkInfoAmexJSON contains the JSON metadata for the struct
// [TransactionEventsNetworkInfoAmex]
type transactionEventsNetworkInfoAmexJSON struct {
	OriginalTransactionID apijson.Field
	TransactionID         apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *TransactionEventsNetworkInfoAmex) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsNetworkInfoAmexJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsNetworkInfoMastercard struct {
	// Identifier assigned by Mastercard. Guaranteed by Mastercard to be unique for any
	// transaction within a specific financial network on any processing day.
	BanknetReferenceNumber string `json:"banknet_reference_number" api:"required,nullable"`
	// Identifier assigned by Mastercard. Matches the `banknet_reference_number` of a
	// prior related event. May be populated in authorization reversals, incremental
	// authorizations (authorization requests that augment a previously authorized
	// amount), automated fuel dispenser authorization advices and clearings, and
	// financial authorizations. If the original banknet reference number contains all
	// zeroes, then no actual reference number could be found by the network or
	// acquirer. If Mastercard converts a transaction from dual-message to
	// single-message, such as for certain ATM transactions, it will populate the
	// original banknet reference number in the resulting financial authorization with
	// the banknet reference number of the initial authorization, which Lithic does not
	// receive.
	OriginalBanknetReferenceNumber string `json:"original_banknet_reference_number" api:"required,nullable"`
	// Identifier assigned by Mastercard. Matches the `switch_serial_number` of a prior
	// related event. May be populated in returns and return reversals. Applicable to
	// single-message transactions only.
	OriginalSwitchSerialNumber string `json:"original_switch_serial_number" api:"required,nullable"`
	// Identifier assigned by Mastercard, applicable to single-message transactions
	// only.
	SwitchSerialNumber string                                     `json:"switch_serial_number" api:"required,nullable"`
	JSON               transactionEventsNetworkInfoMastercardJSON `json:"-"`
}

// transactionEventsNetworkInfoMastercardJSON contains the JSON metadata for the
// struct [TransactionEventsNetworkInfoMastercard]
type transactionEventsNetworkInfoMastercardJSON struct {
	BanknetReferenceNumber         apijson.Field
	OriginalBanknetReferenceNumber apijson.Field
	OriginalSwitchSerialNumber     apijson.Field
	SwitchSerialNumber             apijson.Field
	raw                            string
	ExtraFields                    map[string]apijson.Field
}

func (r *TransactionEventsNetworkInfoMastercard) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsNetworkInfoMastercardJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsNetworkInfoVisa struct {
	// Identifier assigned by Visa. Matches the `transaction_id` of a prior related
	// event. May be populated in incremental authorizations (authorization requests
	// that augment a previously authorized amount), authorization advices, financial
	// authorizations, and clearings.
	OriginalTransactionID string `json:"original_transaction_id" api:"required,nullable"`
	// Identifier assigned by Visa to link original messages to subsequent messages.
	// Guaranteed by Visa to be unique for each original authorization and financial
	// authorization.
	TransactionID string                               `json:"transaction_id" api:"required,nullable"`
	JSON          transactionEventsNetworkInfoVisaJSON `json:"-"`
}

// transactionEventsNetworkInfoVisaJSON contains the JSON metadata for the struct
// [TransactionEventsNetworkInfoVisa]
type transactionEventsNetworkInfoVisaJSON struct {
	OriginalTransactionID apijson.Field
	TransactionID         apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *TransactionEventsNetworkInfoVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsNetworkInfoVisaJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsResult string

const (
	TransactionEventsResultAccountPaused               TransactionEventsResult = "ACCOUNT_PAUSED"
	TransactionEventsResultAccountStateReview          TransactionEventsResult = "ACCOUNT_STATE_REVIEW"
	TransactionEventsResultAccountStateTransactionFail TransactionEventsResult = "ACCOUNT_STATE_TRANSACTION_FAIL"
	TransactionEventsResultApproved                    TransactionEventsResult = "APPROVED"
	TransactionEventsResultBankConnectionError         TransactionEventsResult = "BANK_CONNECTION_ERROR"
	TransactionEventsResultBankNotVerified             TransactionEventsResult = "BANK_NOT_VERIFIED"
	TransactionEventsResultCardClosed                  TransactionEventsResult = "CARD_CLOSED"
	TransactionEventsResultCardPaused                  TransactionEventsResult = "CARD_PAUSED"
	TransactionEventsResultDeclined                    TransactionEventsResult = "DECLINED"
	TransactionEventsResultDoNotHonorAdvice            TransactionEventsResult = "DO_NOT_HONOR_ADVICE"
	TransactionEventsResultFraudAdvice                 TransactionEventsResult = "FRAUD_ADVICE"
	TransactionEventsResultIgnoredTtlExpiry            TransactionEventsResult = "IGNORED_TTL_EXPIRY"
	TransactionEventsResultSuspectedFraud              TransactionEventsResult = "SUSPECTED_FRAUD"
	TransactionEventsResultInactiveAccount             TransactionEventsResult = "INACTIVE_ACCOUNT"
	TransactionEventsResultIncorrectPin                TransactionEventsResult = "INCORRECT_PIN"
	TransactionEventsResultInvalidCardDetails          TransactionEventsResult = "INVALID_CARD_DETAILS"
	TransactionEventsResultInsufficientFunds           TransactionEventsResult = "INSUFFICIENT_FUNDS"
	TransactionEventsResultInsufficientFundsPreload    TransactionEventsResult = "INSUFFICIENT_FUNDS_PRELOAD"
	TransactionEventsResultInvalidTransaction          TransactionEventsResult = "INVALID_TRANSACTION"
	TransactionEventsResultMerchantBlacklist           TransactionEventsResult = "MERCHANT_BLACKLIST"
	TransactionEventsResultMerchantInvalidAdvice       TransactionEventsResult = "MERCHANT_INVALID_ADVICE"
	TransactionEventsResultOriginalNotFound            TransactionEventsResult = "ORIGINAL_NOT_FOUND"
	TransactionEventsResultPreviouslyCompleted         TransactionEventsResult = "PREVIOUSLY_COMPLETED"
	TransactionEventsResultSingleUseRecharged          TransactionEventsResult = "SINGLE_USE_RECHARGED"
	TransactionEventsResultSwitchInoperativeAdvice     TransactionEventsResult = "SWITCH_INOPERATIVE_ADVICE"
	TransactionEventsResultUnauthorizedMerchant        TransactionEventsResult = "UNAUTHORIZED_MERCHANT"
	TransactionEventsResultUnknownCarduser             TransactionEventsResult = "UNKNOWN_CARDUSER"
	TransactionEventsResultUnknownHostTimeout          TransactionEventsResult = "UNKNOWN_HOST_TIMEOUT"
	TransactionEventsResultUserTransactionLimit        TransactionEventsResult = "USER_TRANSACTION_LIMIT"
)

func (r TransactionEventsResult) IsKnown() bool {
	switch r {
	case TransactionEventsResultAccountPaused, TransactionEventsResultAccountStateReview, TransactionEventsResultAccountStateTransactionFail, TransactionEventsResultApproved, TransactionEventsResultBankConnectionError, TransactionEventsResultBankNotVerified, TransactionEventsResultCardClosed, TransactionEventsResultCardPaused, TransactionEventsResultDeclined, TransactionEventsResultDoNotHonorAdvice, TransactionEventsResultFraudAdvice, TransactionEventsResultIgnoredTtlExpiry, TransactionEventsResultSuspectedFraud, TransactionEventsResultInactiveAccount, TransactionEventsResultIncorrectPin, TransactionEventsResultInvalidCardDetails, TransactionEventsResultInsufficientFunds, TransactionEventsResultInsufficientFundsPreload, TransactionEventsResultInvalidTransaction, TransactionEventsResultMerchantBlacklist, TransactionEventsResultMerchantInvalidAdvice, TransactionEventsResultOriginalNotFound, TransactionEventsResultPreviouslyCompleted, TransactionEventsResultSingleUseRecharged, TransactionEventsResultSwitchInoperativeAdvice, TransactionEventsResultUnauthorizedMerchant, TransactionEventsResultUnknownCarduser, TransactionEventsResultUnknownHostTimeout, TransactionEventsResultUserTransactionLimit:
		return true
	}
	return false
}

type TransactionEventsRuleResult struct {
	// The Auth Rule Token associated with the rule. If this is set to null, then the
	// result was not associated with a customer-configured Auth Rule. This may happen
	// in cases where a transaction is declined due to a Lithic-configured security or
	// compliance rule, for example.
	AuthRuleToken string `json:"auth_rule_token" api:"required,nullable" format:"uuid"`
	// A human-readable explanation of the rule's result, if the rule provided one.
	Explanation string `json:"explanation" api:"required,nullable"`
	// The name for the rule, if any was configured.
	Name string `json:"name" api:"required,nullable"`
	// The rule's outcome. `APPROVED` when the rule approved, `PARTIALLY_APPROVED` when
	// it approved part of the amount, `HOLD_ADJUSTED` when it adjusted the hold, and
	// otherwise the detailed_result of its challenge or decline. `PARTIALLY_APPROVED`
	// and `HOLD_ADJUSTED` only appear here; the event itself reports `APPROVED`.
	Result TransactionEventsRuleResultsResult `json:"result" api:"required"`
	JSON   transactionEventsRuleResultJSON    `json:"-"`
}

// transactionEventsRuleResultJSON contains the JSON metadata for the struct
// [TransactionEventsRuleResult]
type transactionEventsRuleResultJSON struct {
	AuthRuleToken apijson.Field
	Explanation   apijson.Field
	Name          apijson.Field
	Result        apijson.Field
	raw           string
	ExtraFields   map[string]apijson.Field
}

func (r *TransactionEventsRuleResult) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsRuleResultJSON) RawJSON() string {
	return r.raw
}

// The rule's outcome. `APPROVED` when the rule approved, `PARTIALLY_APPROVED` when
// it approved part of the amount, `HOLD_ADJUSTED` when it adjusted the hold, and
// otherwise the detailed_result of its challenge or decline. `PARTIALLY_APPROVED`
// and `HOLD_ADJUSTED` only appear here; the event itself reports `APPROVED`.
type TransactionEventsRuleResultsResult string

const (
	TransactionEventsRuleResultsResultAccountDailySpendLimitExceeded              TransactionEventsRuleResultsResult = "ACCOUNT_DAILY_SPEND_LIMIT_EXCEEDED"
	TransactionEventsRuleResultsResultAccountDelinquent                           TransactionEventsRuleResultsResult = "ACCOUNT_DELINQUENT"
	TransactionEventsRuleResultsResultAccountInactive                             TransactionEventsRuleResultsResult = "ACCOUNT_INACTIVE"
	TransactionEventsRuleResultsResultAccountLifetimeSpendLimitExceeded           TransactionEventsRuleResultsResult = "ACCOUNT_LIFETIME_SPEND_LIMIT_EXCEEDED"
	TransactionEventsRuleResultsResultAccountMonthlySpendLimitExceeded            TransactionEventsRuleResultsResult = "ACCOUNT_MONTHLY_SPEND_LIMIT_EXCEEDED"
	TransactionEventsRuleResultsResultAccountPaused                               TransactionEventsRuleResultsResult = "ACCOUNT_PAUSED"
	TransactionEventsRuleResultsResultAccountUnderReview                          TransactionEventsRuleResultsResult = "ACCOUNT_UNDER_REVIEW"
	TransactionEventsRuleResultsResultAddressIncorrect                            TransactionEventsRuleResultsResult = "ADDRESS_INCORRECT"
	TransactionEventsRuleResultsResultApproved                                    TransactionEventsRuleResultsResult = "APPROVED"
	TransactionEventsRuleResultsResultAuthRuleAllowedCountry                      TransactionEventsRuleResultsResult = "AUTH_RULE_ALLOWED_COUNTRY"
	TransactionEventsRuleResultsResultAuthRuleAllowedMcc                          TransactionEventsRuleResultsResult = "AUTH_RULE_ALLOWED_MCC"
	TransactionEventsRuleResultsResultAuthRuleBlockedCountry                      TransactionEventsRuleResultsResult = "AUTH_RULE_BLOCKED_COUNTRY"
	TransactionEventsRuleResultsResultAuthRuleBlockedMcc                          TransactionEventsRuleResultsResult = "AUTH_RULE_BLOCKED_MCC"
	TransactionEventsRuleResultsResultAuthRule                                    TransactionEventsRuleResultsResult = "AUTH_RULE"
	TransactionEventsRuleResultsResultCardClosed                                  TransactionEventsRuleResultsResult = "CARD_CLOSED"
	TransactionEventsRuleResultsResultCardCryptogramValidationFailure             TransactionEventsRuleResultsResult = "CARD_CRYPTOGRAM_VALIDATION_FAILURE"
	TransactionEventsRuleResultsResultCardExpired                                 TransactionEventsRuleResultsResult = "CARD_EXPIRED"
	TransactionEventsRuleResultsResultCardExpiryDateIncorrect                     TransactionEventsRuleResultsResult = "CARD_EXPIRY_DATE_INCORRECT"
	TransactionEventsRuleResultsResultCardInvalid                                 TransactionEventsRuleResultsResult = "CARD_INVALID"
	TransactionEventsRuleResultsResultCardNotActivated                            TransactionEventsRuleResultsResult = "CARD_NOT_ACTIVATED"
	TransactionEventsRuleResultsResultCardPaused                                  TransactionEventsRuleResultsResult = "CARD_PAUSED"
	TransactionEventsRuleResultsResultCardPinIncorrect                            TransactionEventsRuleResultsResult = "CARD_PIN_INCORRECT"
	TransactionEventsRuleResultsResultCardRestricted                              TransactionEventsRuleResultsResult = "CARD_RESTRICTED"
	TransactionEventsRuleResultsResultCardSecurityCodeIncorrect                   TransactionEventsRuleResultsResult = "CARD_SECURITY_CODE_INCORRECT"
	TransactionEventsRuleResultsResultCardSpendLimitExceeded                      TransactionEventsRuleResultsResult = "CARD_SPEND_LIMIT_EXCEEDED"
	TransactionEventsRuleResultsResultContactCardIssuer                           TransactionEventsRuleResultsResult = "CONTACT_CARD_ISSUER"
	TransactionEventsRuleResultsResultCustomerAsaTimeout                          TransactionEventsRuleResultsResult = "CUSTOMER_ASA_TIMEOUT"
	TransactionEventsRuleResultsResultCustomAsaResult                             TransactionEventsRuleResultsResult = "CUSTOM_ASA_RESULT"
	TransactionEventsRuleResultsResultDeclined                                    TransactionEventsRuleResultsResult = "DECLINED"
	TransactionEventsRuleResultsResultDoNotHonor                                  TransactionEventsRuleResultsResult = "DO_NOT_HONOR"
	TransactionEventsRuleResultsResultDriverNumberInvalid                         TransactionEventsRuleResultsResult = "DRIVER_NUMBER_INVALID"
	TransactionEventsRuleResultsResultFormatError                                 TransactionEventsRuleResultsResult = "FORMAT_ERROR"
	TransactionEventsRuleResultsResultInsufficientFundingSourceBalance            TransactionEventsRuleResultsResult = "INSUFFICIENT_FUNDING_SOURCE_BALANCE"
	TransactionEventsRuleResultsResultInsufficientFunds                           TransactionEventsRuleResultsResult = "INSUFFICIENT_FUNDS"
	TransactionEventsRuleResultsResultLithicSystemError                           TransactionEventsRuleResultsResult = "LITHIC_SYSTEM_ERROR"
	TransactionEventsRuleResultsResultLithicSystemRateLimit                       TransactionEventsRuleResultsResult = "LITHIC_SYSTEM_RATE_LIMIT"
	TransactionEventsRuleResultsResultMalformedAsaResponse                        TransactionEventsRuleResultsResult = "MALFORMED_ASA_RESPONSE"
	TransactionEventsRuleResultsResultMerchantInvalid                             TransactionEventsRuleResultsResult = "MERCHANT_INVALID"
	TransactionEventsRuleResultsResultMerchantLockedCardAttemptedElsewhere        TransactionEventsRuleResultsResult = "MERCHANT_LOCKED_CARD_ATTEMPTED_ELSEWHERE"
	TransactionEventsRuleResultsResultMerchantNotPermitted                        TransactionEventsRuleResultsResult = "MERCHANT_NOT_PERMITTED"
	TransactionEventsRuleResultsResultOverReversalAttempted                       TransactionEventsRuleResultsResult = "OVER_REVERSAL_ATTEMPTED"
	TransactionEventsRuleResultsResultPinBlocked                                  TransactionEventsRuleResultsResult = "PIN_BLOCKED"
	TransactionEventsRuleResultsResultProgramCardSpendLimitExceeded               TransactionEventsRuleResultsResult = "PROGRAM_CARD_SPEND_LIMIT_EXCEEDED"
	TransactionEventsRuleResultsResultProgramSuspended                            TransactionEventsRuleResultsResult = "PROGRAM_SUSPENDED"
	TransactionEventsRuleResultsResultProgramUsageRestriction                     TransactionEventsRuleResultsResult = "PROGRAM_USAGE_RESTRICTION"
	TransactionEventsRuleResultsResultReversalUnmatched                           TransactionEventsRuleResultsResult = "REVERSAL_UNMATCHED"
	TransactionEventsRuleResultsResultScaRequired                                 TransactionEventsRuleResultsResult = "SCA_REQUIRED"
	TransactionEventsRuleResultsResultSecurityViolation                           TransactionEventsRuleResultsResult = "SECURITY_VIOLATION"
	TransactionEventsRuleResultsResultSingleUseCardReattempted                    TransactionEventsRuleResultsResult = "SINGLE_USE_CARD_REATTEMPTED"
	TransactionEventsRuleResultsResultSuspectedFraud                              TransactionEventsRuleResultsResult = "SUSPECTED_FRAUD"
	TransactionEventsRuleResultsResultTransactionInvalid                          TransactionEventsRuleResultsResult = "TRANSACTION_INVALID"
	TransactionEventsRuleResultsResultTransactionNotPermittedToAcquirerOrTerminal TransactionEventsRuleResultsResult = "TRANSACTION_NOT_PERMITTED_TO_ACQUIRER_OR_TERMINAL"
	TransactionEventsRuleResultsResultTransactionNotPermittedToIssuerOrCardholder TransactionEventsRuleResultsResult = "TRANSACTION_NOT_PERMITTED_TO_ISSUER_OR_CARDHOLDER"
	TransactionEventsRuleResultsResultTransactionPreviouslyCompleted              TransactionEventsRuleResultsResult = "TRANSACTION_PREVIOUSLY_COMPLETED"
	TransactionEventsRuleResultsResultUnauthorizedMerchant                        TransactionEventsRuleResultsResult = "UNAUTHORIZED_MERCHANT"
	TransactionEventsRuleResultsResultVehicleNumberInvalid                        TransactionEventsRuleResultsResult = "VEHICLE_NUMBER_INVALID"
	TransactionEventsRuleResultsResultCardholderChallenged                        TransactionEventsRuleResultsResult = "CARDHOLDER_CHALLENGED"
	TransactionEventsRuleResultsResultCardholderChallengeFailed                   TransactionEventsRuleResultsResult = "CARDHOLDER_CHALLENGE_FAILED"
	TransactionEventsRuleResultsResultPartiallyApproved                           TransactionEventsRuleResultsResult = "PARTIALLY_APPROVED"
	TransactionEventsRuleResultsResultHoldAdjusted                                TransactionEventsRuleResultsResult = "HOLD_ADJUSTED"
)

func (r TransactionEventsRuleResultsResult) IsKnown() bool {
	switch r {
	case TransactionEventsRuleResultsResultAccountDailySpendLimitExceeded, TransactionEventsRuleResultsResultAccountDelinquent, TransactionEventsRuleResultsResultAccountInactive, TransactionEventsRuleResultsResultAccountLifetimeSpendLimitExceeded, TransactionEventsRuleResultsResultAccountMonthlySpendLimitExceeded, TransactionEventsRuleResultsResultAccountPaused, TransactionEventsRuleResultsResultAccountUnderReview, TransactionEventsRuleResultsResultAddressIncorrect, TransactionEventsRuleResultsResultApproved, TransactionEventsRuleResultsResultAuthRuleAllowedCountry, TransactionEventsRuleResultsResultAuthRuleAllowedMcc, TransactionEventsRuleResultsResultAuthRuleBlockedCountry, TransactionEventsRuleResultsResultAuthRuleBlockedMcc, TransactionEventsRuleResultsResultAuthRule, TransactionEventsRuleResultsResultCardClosed, TransactionEventsRuleResultsResultCardCryptogramValidationFailure, TransactionEventsRuleResultsResultCardExpired, TransactionEventsRuleResultsResultCardExpiryDateIncorrect, TransactionEventsRuleResultsResultCardInvalid, TransactionEventsRuleResultsResultCardNotActivated, TransactionEventsRuleResultsResultCardPaused, TransactionEventsRuleResultsResultCardPinIncorrect, TransactionEventsRuleResultsResultCardRestricted, TransactionEventsRuleResultsResultCardSecurityCodeIncorrect, TransactionEventsRuleResultsResultCardSpendLimitExceeded, TransactionEventsRuleResultsResultContactCardIssuer, TransactionEventsRuleResultsResultCustomerAsaTimeout, TransactionEventsRuleResultsResultCustomAsaResult, TransactionEventsRuleResultsResultDeclined, TransactionEventsRuleResultsResultDoNotHonor, TransactionEventsRuleResultsResultDriverNumberInvalid, TransactionEventsRuleResultsResultFormatError, TransactionEventsRuleResultsResultInsufficientFundingSourceBalance, TransactionEventsRuleResultsResultInsufficientFunds, TransactionEventsRuleResultsResultLithicSystemError, TransactionEventsRuleResultsResultLithicSystemRateLimit, TransactionEventsRuleResultsResultMalformedAsaResponse, TransactionEventsRuleResultsResultMerchantInvalid, TransactionEventsRuleResultsResultMerchantLockedCardAttemptedElsewhere, TransactionEventsRuleResultsResultMerchantNotPermitted, TransactionEventsRuleResultsResultOverReversalAttempted, TransactionEventsRuleResultsResultPinBlocked, TransactionEventsRuleResultsResultProgramCardSpendLimitExceeded, TransactionEventsRuleResultsResultProgramSuspended, TransactionEventsRuleResultsResultProgramUsageRestriction, TransactionEventsRuleResultsResultReversalUnmatched, TransactionEventsRuleResultsResultScaRequired, TransactionEventsRuleResultsResultSecurityViolation, TransactionEventsRuleResultsResultSingleUseCardReattempted, TransactionEventsRuleResultsResultSuspectedFraud, TransactionEventsRuleResultsResultTransactionInvalid, TransactionEventsRuleResultsResultTransactionNotPermittedToAcquirerOrTerminal, TransactionEventsRuleResultsResultTransactionNotPermittedToIssuerOrCardholder, TransactionEventsRuleResultsResultTransactionPreviouslyCompleted, TransactionEventsRuleResultsResultUnauthorizedMerchant, TransactionEventsRuleResultsResultVehicleNumberInvalid, TransactionEventsRuleResultsResultCardholderChallenged, TransactionEventsRuleResultsResultCardholderChallengeFailed, TransactionEventsRuleResultsResultPartiallyApproved, TransactionEventsRuleResultsResultHoldAdjusted:
		return true
	}
	return false
}

// Type of transaction event
type TransactionEventsType string

const (
	TransactionEventsTypeAuthorization                TransactionEventsType = "AUTHORIZATION"
	TransactionEventsTypeAuthorizationAdvice          TransactionEventsType = "AUTHORIZATION_ADVICE"
	TransactionEventsTypeAuthorizationExpiry          TransactionEventsType = "AUTHORIZATION_EXPIRY"
	TransactionEventsTypeAuthorizationReversal        TransactionEventsType = "AUTHORIZATION_REVERSAL"
	TransactionEventsTypeBalanceInquiry               TransactionEventsType = "BALANCE_INQUIRY"
	TransactionEventsTypeClearing                     TransactionEventsType = "CLEARING"
	TransactionEventsTypeCorrectionCredit             TransactionEventsType = "CORRECTION_CREDIT"
	TransactionEventsTypeCorrectionDebit              TransactionEventsType = "CORRECTION_DEBIT"
	TransactionEventsTypeCreditAuthorization          TransactionEventsType = "CREDIT_AUTHORIZATION"
	TransactionEventsTypeCreditAuthorizationAdvice    TransactionEventsType = "CREDIT_AUTHORIZATION_ADVICE"
	TransactionEventsTypeFinancialAuthorization       TransactionEventsType = "FINANCIAL_AUTHORIZATION"
	TransactionEventsTypeFinancialCreditAuthorization TransactionEventsType = "FINANCIAL_CREDIT_AUTHORIZATION"
	TransactionEventsTypeReturn                       TransactionEventsType = "RETURN"
	TransactionEventsTypeReturnReversal               TransactionEventsType = "RETURN_REVERSAL"
)

func (r TransactionEventsType) IsKnown() bool {
	switch r {
	case TransactionEventsTypeAuthorization, TransactionEventsTypeAuthorizationAdvice, TransactionEventsTypeAuthorizationExpiry, TransactionEventsTypeAuthorizationReversal, TransactionEventsTypeBalanceInquiry, TransactionEventsTypeClearing, TransactionEventsTypeCorrectionCredit, TransactionEventsTypeCorrectionDebit, TransactionEventsTypeCreditAuthorization, TransactionEventsTypeCreditAuthorizationAdvice, TransactionEventsTypeFinancialAuthorization, TransactionEventsTypeFinancialCreditAuthorization, TransactionEventsTypeReturn, TransactionEventsTypeReturnReversal:
		return true
	}
	return false
}

type TransactionEventsAccountType string

const (
	TransactionEventsAccountTypeChecking TransactionEventsAccountType = "CHECKING"
	TransactionEventsAccountTypeSavings  TransactionEventsAccountType = "SAVINGS"
)

func (r TransactionEventsAccountType) IsKnown() bool {
	switch r {
	case TransactionEventsAccountTypeChecking, TransactionEventsAccountTypeSavings:
		return true
	}
	return false
}

type TransactionEventsNetworkSpecificData struct {
	Mastercard TransactionEventsNetworkSpecificDataMastercard `json:"mastercard" api:"required"`
	Visa       TransactionEventsNetworkSpecificDataVisa       `json:"visa" api:"required"`
	JSON       transactionEventsNetworkSpecificDataJSON       `json:"-"`
}

// transactionEventsNetworkSpecificDataJSON contains the JSON metadata for the
// struct [TransactionEventsNetworkSpecificData]
type transactionEventsNetworkSpecificDataJSON struct {
	Mastercard  apijson.Field
	Visa        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionEventsNetworkSpecificData) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsNetworkSpecificDataJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsNetworkSpecificDataMastercard struct {
	// Indicates the electronic commerce security level and UCAF collection.
	EcommerceSecurityLevelIndicator string `json:"ecommerce_security_level_indicator" api:"required,nullable"`
	// The On-behalf Service performed on the transaction and the results. Contains all
	// applicable, on-behalf service results that were performed on a given
	// transaction.
	OnBehalfServiceResult []TransactionEventsNetworkSpecificDataMastercardOnBehalfServiceResult `json:"on_behalf_service_result" api:"required,nullable"`
	// Indicates the type of additional transaction purpose.
	TransactionTypeIdentifier string                                             `json:"transaction_type_identifier" api:"required,nullable"`
	JSON                      transactionEventsNetworkSpecificDataMastercardJSON `json:"-"`
}

// transactionEventsNetworkSpecificDataMastercardJSON contains the JSON metadata
// for the struct [TransactionEventsNetworkSpecificDataMastercard]
type transactionEventsNetworkSpecificDataMastercardJSON struct {
	EcommerceSecurityLevelIndicator apijson.Field
	OnBehalfServiceResult           apijson.Field
	TransactionTypeIdentifier       apijson.Field
	raw                             string
	ExtraFields                     map[string]apijson.Field
}

func (r *TransactionEventsNetworkSpecificDataMastercard) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsNetworkSpecificDataMastercardJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsNetworkSpecificDataMastercardOnBehalfServiceResult struct {
	// Indicates the results of the service processing.
	Result1 string `json:"result_1" api:"required"`
	// Identifies the results of the service processing.
	Result2 string `json:"result_2" api:"required"`
	// Indicates the service performed on the transaction.
	Service string                                                                  `json:"service" api:"required"`
	JSON    transactionEventsNetworkSpecificDataMastercardOnBehalfServiceResultJSON `json:"-"`
}

// transactionEventsNetworkSpecificDataMastercardOnBehalfServiceResultJSON contains
// the JSON metadata for the struct
// [TransactionEventsNetworkSpecificDataMastercardOnBehalfServiceResult]
type transactionEventsNetworkSpecificDataMastercardOnBehalfServiceResultJSON struct {
	Result1     apijson.Field
	Result2     apijson.Field
	Service     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *TransactionEventsNetworkSpecificDataMastercardOnBehalfServiceResult) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsNetworkSpecificDataMastercardOnBehalfServiceResultJSON) RawJSON() string {
	return r.raw
}

type TransactionEventsNetworkSpecificDataVisa struct {
	// Identifies the purpose or category of a transaction, used to classify and
	// process transactions according to Visa’s rules.
	BusinessApplicationIdentifier string                                       `json:"business_application_identifier" api:"required,nullable"`
	JSON                          transactionEventsNetworkSpecificDataVisaJSON `json:"-"`
}

// transactionEventsNetworkSpecificDataVisaJSON contains the JSON metadata for the
// struct [TransactionEventsNetworkSpecificDataVisa]
type transactionEventsNetworkSpecificDataVisaJSON struct {
	BusinessApplicationIdentifier apijson.Field
	raw                           string
	ExtraFields                   map[string]apijson.Field
}

func (r *TransactionEventsNetworkSpecificDataVisa) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionEventsNetworkSpecificDataVisaJSON) RawJSON() string {
	return r.raw
}

type TransactionSimulateAuthorizationResponse struct {
	// A unique token to reference this transaction with later calls to void or clear
	// the authorization.
	Token string `json:"token" format:"uuid"`
	// Debugging request ID to share with Lithic Support team.
	DebuggingRequestID string                                       `json:"debugging_request_id" format:"uuid"`
	JSON               transactionSimulateAuthorizationResponseJSON `json:"-"`
}

// transactionSimulateAuthorizationResponseJSON contains the JSON metadata for the
// struct [TransactionSimulateAuthorizationResponse]
type transactionSimulateAuthorizationResponseJSON struct {
	Token              apijson.Field
	DebuggingRequestID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSimulateAuthorizationResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSimulateAuthorizationResponseJSON) RawJSON() string {
	return r.raw
}

type TransactionSimulateAuthorizationAdviceResponse struct {
	// A unique token to reference this transaction.
	Token string `json:"token" format:"uuid"`
	// Debugging request ID to share with Lithic Support team.
	DebuggingRequestID string                                             `json:"debugging_request_id" format:"uuid"`
	JSON               transactionSimulateAuthorizationAdviceResponseJSON `json:"-"`
}

// transactionSimulateAuthorizationAdviceResponseJSON contains the JSON metadata
// for the struct [TransactionSimulateAuthorizationAdviceResponse]
type transactionSimulateAuthorizationAdviceResponseJSON struct {
	Token              apijson.Field
	DebuggingRequestID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSimulateAuthorizationAdviceResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSimulateAuthorizationAdviceResponseJSON) RawJSON() string {
	return r.raw
}

type TransactionSimulateClearingResponse struct {
	// Debugging request ID to share with Lithic Support team.
	DebuggingRequestID string                                  `json:"debugging_request_id" format:"uuid"`
	JSON               transactionSimulateClearingResponseJSON `json:"-"`
}

// transactionSimulateClearingResponseJSON contains the JSON metadata for the
// struct [TransactionSimulateClearingResponse]
type transactionSimulateClearingResponseJSON struct {
	DebuggingRequestID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSimulateClearingResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSimulateClearingResponseJSON) RawJSON() string {
	return r.raw
}

type TransactionSimulateCreditAuthorizationResponse struct {
	// A unique token to reference this transaction.
	Token string `json:"token" format:"uuid"`
	// Debugging request ID to share with Lithic Support team.
	DebuggingRequestID string                                             `json:"debugging_request_id" format:"uuid"`
	JSON               transactionSimulateCreditAuthorizationResponseJSON `json:"-"`
}

// transactionSimulateCreditAuthorizationResponseJSON contains the JSON metadata
// for the struct [TransactionSimulateCreditAuthorizationResponse]
type transactionSimulateCreditAuthorizationResponseJSON struct {
	Token              apijson.Field
	DebuggingRequestID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSimulateCreditAuthorizationResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSimulateCreditAuthorizationResponseJSON) RawJSON() string {
	return r.raw
}

type TransactionSimulateCreditAuthorizationAdviceResponse struct {
	// A unique token to reference this transaction.
	Token string `json:"token" format:"uuid"`
	// Debugging request ID to share with Lithic Support team.
	DebuggingRequestID string                                                   `json:"debugging_request_id" format:"uuid"`
	JSON               transactionSimulateCreditAuthorizationAdviceResponseJSON `json:"-"`
}

// transactionSimulateCreditAuthorizationAdviceResponseJSON contains the JSON
// metadata for the struct [TransactionSimulateCreditAuthorizationAdviceResponse]
type transactionSimulateCreditAuthorizationAdviceResponseJSON struct {
	Token              apijson.Field
	DebuggingRequestID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSimulateCreditAuthorizationAdviceResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSimulateCreditAuthorizationAdviceResponseJSON) RawJSON() string {
	return r.raw
}

type TransactionSimulateReturnResponse struct {
	// A unique token to reference this transaction.
	Token string `json:"token" format:"uuid"`
	// Debugging request ID to share with Lithic Support team.
	DebuggingRequestID string                                `json:"debugging_request_id" format:"uuid"`
	JSON               transactionSimulateReturnResponseJSON `json:"-"`
}

// transactionSimulateReturnResponseJSON contains the JSON metadata for the struct
// [TransactionSimulateReturnResponse]
type transactionSimulateReturnResponseJSON struct {
	Token              apijson.Field
	DebuggingRequestID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSimulateReturnResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSimulateReturnResponseJSON) RawJSON() string {
	return r.raw
}

type TransactionSimulateReturnReversalResponse struct {
	// Debugging request ID to share with Lithic Support team.
	DebuggingRequestID string                                        `json:"debugging_request_id" format:"uuid"`
	JSON               transactionSimulateReturnReversalResponseJSON `json:"-"`
}

// transactionSimulateReturnReversalResponseJSON contains the JSON metadata for the
// struct [TransactionSimulateReturnReversalResponse]
type transactionSimulateReturnReversalResponseJSON struct {
	DebuggingRequestID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSimulateReturnReversalResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSimulateReturnReversalResponseJSON) RawJSON() string {
	return r.raw
}

type TransactionSimulateVoidResponse struct {
	// Debugging request ID to share with Lithic Support team.
	DebuggingRequestID string                              `json:"debugging_request_id" format:"uuid"`
	JSON               transactionSimulateVoidResponseJSON `json:"-"`
}

// transactionSimulateVoidResponseJSON contains the JSON metadata for the struct
// [TransactionSimulateVoidResponse]
type transactionSimulateVoidResponseJSON struct {
	DebuggingRequestID apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *TransactionSimulateVoidResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r transactionSimulateVoidResponseJSON) RawJSON() string {
	return r.raw
}

type TransactionListParams struct {
	// Filters for transactions associated with a specific account.
	AccountToken param.Field[string] `query:"account_token" format:"uuid"`
	// Date string in RFC 3339 format. Only entries created on or after the specified
	// time will be included. UTC time zone.
	Begin param.Field[time.Time] `query:"begin" format:"date-time"`
	// Filters for transactions associated with a specific card.
	CardToken param.Field[string] `query:"card_token" format:"uuid"`
	// Date string in RFC 3339 format. Only entries created before the specified time
	// will be included. UTC time zone.
	End param.Field[time.Time] `query:"end" format:"date-time"`
	// A cursor representing an item's token before which a page of results should end.
	// Used to retrieve the previous page of results before this item.
	EndingBefore param.Field[string] `query:"ending_before"`
	// Page size (for pagination).
	PageSize param.Field[int64] `query:"page_size"`
	// Filters for transactions using transaction result field. Can filter by
	// `APPROVED`, and `DECLINED`.
	Result param.Field[TransactionListParamsResult] `query:"result"`
	// A cursor representing an item's token after which a page of results should
	// begin. Used to retrieve the next page of results after this item.
	StartingAfter param.Field[string] `query:"starting_after"`
	// Filters for transactions using transaction status field.
	Status param.Field[TransactionListParamsStatus] `query:"status"`
}

// URLQuery serializes [TransactionListParams]'s query parameters as `url.Values`.
func (r TransactionListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filters for transactions using transaction result field. Can filter by
// `APPROVED`, and `DECLINED`.
type TransactionListParamsResult string

const (
	TransactionListParamsResultApproved TransactionListParamsResult = "APPROVED"
	TransactionListParamsResultDeclined TransactionListParamsResult = "DECLINED"
)

func (r TransactionListParamsResult) IsKnown() bool {
	switch r {
	case TransactionListParamsResultApproved, TransactionListParamsResultDeclined:
		return true
	}
	return false
}

// Filters for transactions using transaction status field.
type TransactionListParamsStatus string

const (
	TransactionListParamsStatusPending  TransactionListParamsStatus = "PENDING"
	TransactionListParamsStatusVoided   TransactionListParamsStatus = "VOIDED"
	TransactionListParamsStatusSettled  TransactionListParamsStatus = "SETTLED"
	TransactionListParamsStatusDeclined TransactionListParamsStatus = "DECLINED"
	TransactionListParamsStatusExpired  TransactionListParamsStatus = "EXPIRED"
)

func (r TransactionListParamsStatus) IsKnown() bool {
	switch r {
	case TransactionListParamsStatusPending, TransactionListParamsStatusVoided, TransactionListParamsStatusSettled, TransactionListParamsStatusDeclined, TransactionListParamsStatusExpired:
		return true
	}
	return false
}

type TransactionRouteParams struct {
	// The token of the financial account to route the transaction to.
	FinancialAccountToken param.Field[string] `json:"financial_account_token" api:"required" format:"uuid"`
}

func (r TransactionRouteParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type TransactionSimulateAuthorizationParams struct {
	// Amount (in cents) to authorize. For credit authorizations and financial credit
	// authorizations, any value entered will be converted into a negative amount in
	// the simulated transaction. For example, entering 100 in this field will result
	// in a -100 amount in the transaction. For balance inquiries, this field must be
	// set to 0.
	Amount param.Field[int64] `json:"amount" api:"required"`
	// Merchant descriptor.
	Descriptor param.Field[string] `json:"descriptor" api:"required"`
	// Sixteen digit card number.
	Pan param.Field[string] `json:"pan" api:"required"`
	// 3-character alphabetic ISO 4217 currency code for the cardholder billing amount.
	// Permitted values are USD, GBP, EUR and CAD, and any other ISO 4217 code returns
	// a 422. Defaults to USD
	BillingCurrency param.Field[string] `json:"billing_currency"`
	// Merchant category code for the transaction to be simulated. A four-digit number
	// listed in ISO 18245. Supported merchant category codes can be found
	// [here](https://docs.lithic.com/docs/transactions#merchant-category-codes-mccs).
	Mcc param.Field[string] `json:"mcc"`
	// Merchant acceptor city
	MerchantAcceptorCity param.Field[string] `json:"merchant_acceptor_city"`
	// Merchant acceptor country code (ISO 3166-1 alpha-3)
	MerchantAcceptorCountry param.Field[string] `json:"merchant_acceptor_country"`
	// Unique identifier to identify the payment card acceptor.
	MerchantAcceptorID param.Field[string] `json:"merchant_acceptor_id"`
	// Merchant acceptor state/province (ISO 3166-2 subdivision code)
	MerchantAcceptorState param.Field[string] `json:"merchant_acceptor_state"`
	// Amount of the transaction to be simulated in currency specified in
	// merchant_currency, including any acquirer fees.
	MerchantAmount param.Field[int64] `json:"merchant_amount"`
	// 3-character alphabetic ISO 4217 currency code for the merchant amount. Only used
	// when merchant_amount is set, and defaults to GBP in that case. Without
	// merchant_amount, the merchant amount uses the billing currency. Permitted values
	// are USD, GBP, EUR and CAD, and any other ISO 4217 code returns a 422
	MerchantCurrency param.Field[string] `json:"merchant_currency"`
	// Set to true if the terminal is capable of partial approval otherwise false.
	// Partial approval is when part of a transaction is approved and another payment
	// must be used for the remainder.
	PartialApprovalCapable param.Field[bool] `json:"partial_approval_capable"`
	// Simulate entering a PIN. If omitted, PIN check will not be performed.
	Pin param.Field[string] `json:"pin"`
	// 3-character alphabetic ISO 4217 currency code for the settlement amount.
	// Permitted values are USD, GBP, EUR and CAD, and any other ISO 4217 code returns
	// a 422. Defaults to the value of billing_currency. Only single message
	// (financial) authorizations carry a settlement amount, and the value is ignored
	// for dual message authorizations
	SettlementCurrency param.Field[string] `json:"settlement_currency"`
	// Type of event to simulate.
	//
	//   - `AUTHORIZATION` is a dual message purchase authorization, meaning a subsequent
	//     clearing step is required to settle the transaction.
	//   - `BALANCE_INQUIRY` is a $0 authorization requesting the balance held on the
	//     card, and is most often observed when a cardholder requests to view a card's
	//     balance at an ATM.
	//   - `CREDIT_AUTHORIZATION` is a dual message request from a merchant to authorize
	//     a refund, meaning a subsequent clearing step is required to settle the
	//     transaction.
	//   - `FINANCIAL_AUTHORIZATION` is a single message request from a merchant to debit
	//     funds immediately (such as an ATM withdrawal), and no subsequent clearing is
	//     required to settle the transaction.
	//   - `FINANCIAL_CREDIT_AUTHORIZATION` is a single message request from a merchant
	//     to credit funds immediately, and no subsequent clearing is required to settle
	//     the transaction.
	Status param.Field[TransactionSimulateAuthorizationParamsStatus] `json:"status"`
}

func (r TransactionSimulateAuthorizationParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Type of event to simulate.
//
//   - `AUTHORIZATION` is a dual message purchase authorization, meaning a subsequent
//     clearing step is required to settle the transaction.
//   - `BALANCE_INQUIRY` is a $0 authorization requesting the balance held on the
//     card, and is most often observed when a cardholder requests to view a card's
//     balance at an ATM.
//   - `CREDIT_AUTHORIZATION` is a dual message request from a merchant to authorize
//     a refund, meaning a subsequent clearing step is required to settle the
//     transaction.
//   - `FINANCIAL_AUTHORIZATION` is a single message request from a merchant to debit
//     funds immediately (such as an ATM withdrawal), and no subsequent clearing is
//     required to settle the transaction.
//   - `FINANCIAL_CREDIT_AUTHORIZATION` is a single message request from a merchant
//     to credit funds immediately, and no subsequent clearing is required to settle
//     the transaction.
type TransactionSimulateAuthorizationParamsStatus string

const (
	TransactionSimulateAuthorizationParamsStatusAuthorization                TransactionSimulateAuthorizationParamsStatus = "AUTHORIZATION"
	TransactionSimulateAuthorizationParamsStatusBalanceInquiry               TransactionSimulateAuthorizationParamsStatus = "BALANCE_INQUIRY"
	TransactionSimulateAuthorizationParamsStatusCreditAuthorization          TransactionSimulateAuthorizationParamsStatus = "CREDIT_AUTHORIZATION"
	TransactionSimulateAuthorizationParamsStatusFinancialAuthorization       TransactionSimulateAuthorizationParamsStatus = "FINANCIAL_AUTHORIZATION"
	TransactionSimulateAuthorizationParamsStatusFinancialCreditAuthorization TransactionSimulateAuthorizationParamsStatus = "FINANCIAL_CREDIT_AUTHORIZATION"
)

func (r TransactionSimulateAuthorizationParamsStatus) IsKnown() bool {
	switch r {
	case TransactionSimulateAuthorizationParamsStatusAuthorization, TransactionSimulateAuthorizationParamsStatusBalanceInquiry, TransactionSimulateAuthorizationParamsStatusCreditAuthorization, TransactionSimulateAuthorizationParamsStatusFinancialAuthorization, TransactionSimulateAuthorizationParamsStatusFinancialCreditAuthorization:
		return true
	}
	return false
}

type TransactionSimulateAuthorizationAdviceParams struct {
	// The transaction token returned from the /v1/simulate/authorize. response.
	Token param.Field[string] `json:"token" api:"required" format:"uuid"`
	// Amount (in cents) to authorize. This amount will override the transaction's
	// amount that was originally set by /v1/simulate/authorize.
	Amount param.Field[int64] `json:"amount" api:"required"`
}

func (r TransactionSimulateAuthorizationAdviceParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type TransactionSimulateClearingParams struct {
	// The transaction token returned from the /v1/simulate/authorize response.
	Token param.Field[string] `json:"token" api:"required" format:"uuid"`
	// Amount (in cents) to clear. Typically this will match the amount in the original
	// authorization, but can be higher or lower. The sign of this amount will
	// automatically match the sign of the original authorization's amount. For
	// example, entering 100 in this field will result in a -100 amount in the
	// transaction, if the original authorization is a credit authorization.
	//
	// If `amount` is not set, the full amount of the transaction will be cleared. This
	// endpoint may be called multiple times against the same authorization to simulate
	// a multiple-completion scenario, with each call creating a separate clearing
	// event.
	Amount param.Field[int64] `json:"amount"`
}

func (r TransactionSimulateClearingParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type TransactionSimulateCreditAuthorizationParams struct {
	// Amount (in cents). Any value entered will be converted into a negative amount in
	// the simulated transaction. For example, entering 100 in this field will appear
	// as a -100 amount in the transaction.
	Amount param.Field[int64] `json:"amount" api:"required"`
	// Merchant descriptor.
	Descriptor param.Field[string] `json:"descriptor" api:"required"`
	// Sixteen digit card number.
	Pan param.Field[string] `json:"pan" api:"required"`
	// 3-character alphabetic ISO 4217 currency code for the cardholder billing amount.
	// Permitted values are USD, GBP, EUR and CAD, and any other ISO 4217 code returns
	// a 422. Defaults to USD
	BillingCurrency param.Field[string] `json:"billing_currency"`
	// Merchant category code for the transaction to be simulated. A four-digit number
	// listed in ISO 18245. Supported merchant category codes can be found
	// [here](https://docs.lithic.com/docs/transactions#merchant-category-codes-mccs).
	Mcc param.Field[string] `json:"mcc"`
	// Merchant acceptor city
	MerchantAcceptorCity param.Field[string] `json:"merchant_acceptor_city"`
	// Merchant acceptor country code (ISO 3166-1 alpha-3)
	MerchantAcceptorCountry param.Field[string] `json:"merchant_acceptor_country"`
	// Unique identifier to identify the payment card acceptor.
	MerchantAcceptorID param.Field[string] `json:"merchant_acceptor_id"`
	// Merchant acceptor state/province (ISO 3166-2 subdivision code)
	MerchantAcceptorState param.Field[string] `json:"merchant_acceptor_state"`
}

func (r TransactionSimulateCreditAuthorizationParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type TransactionSimulateCreditAuthorizationAdviceParams struct {
	// Amount (in cents). Any value entered will be converted into a negative amount in
	// the simulated transaction. For example, entering 100 in this field will appear
	// as a -100 amount in the transaction.
	Amount param.Field[int64] `json:"amount" api:"required"`
	// Merchant descriptor.
	Descriptor param.Field[string] `json:"descriptor" api:"required"`
	// Sixteen digit card number.
	Pan param.Field[string] `json:"pan" api:"required"`
	// 3-character alphabetic ISO 4217 currency code for the cardholder billing amount.
	// Permitted values are USD, GBP, EUR and CAD, and any other ISO 4217 code returns
	// a 422. Defaults to USD
	BillingCurrency param.Field[string] `json:"billing_currency"`
	// Merchant category code for the transaction to be simulated. A four-digit number
	// listed in ISO 18245. Supported merchant category codes can be found
	// [here](https://docs.lithic.com/docs/transactions#merchant-category-codes-mccs).
	Mcc param.Field[string] `json:"mcc"`
	// Merchant acceptor city
	MerchantAcceptorCity param.Field[string] `json:"merchant_acceptor_city"`
	// Merchant acceptor country code (ISO 3166-1 alpha-3)
	MerchantAcceptorCountry param.Field[string] `json:"merchant_acceptor_country"`
	// Unique identifier to identify the payment card acceptor.
	MerchantAcceptorID param.Field[string] `json:"merchant_acceptor_id"`
	// Merchant acceptor state/province (ISO 3166-2 subdivision code)
	MerchantAcceptorState param.Field[string] `json:"merchant_acceptor_state"`
}

func (r TransactionSimulateCreditAuthorizationAdviceParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type TransactionSimulateReturnParams struct {
	// Amount (in cents) to authorize.
	Amount param.Field[int64] `json:"amount" api:"required"`
	// Merchant descriptor.
	Descriptor param.Field[string] `json:"descriptor" api:"required"`
	// Sixteen digit card number.
	Pan param.Field[string] `json:"pan" api:"required"`
	// 3-character alphabetic ISO 4217 currency code for the cardholder billing amount.
	// Permitted values are USD, GBP, EUR and CAD, and any other ISO 4217 code returns
	// a 422. Defaults to USD
	BillingCurrency param.Field[string] `json:"billing_currency"`
	// 3-character alphabetic ISO 4217 currency code for the settlement amount.
	// Permitted values are USD, GBP, EUR and CAD, and any other ISO 4217 code returns
	// a 422. Defaults to the value of billing_currency
	SettlementCurrency param.Field[string] `json:"settlement_currency"`
}

func (r TransactionSimulateReturnParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type TransactionSimulateReturnReversalParams struct {
	// The transaction token returned from the /v1/simulate/authorize response.
	Token param.Field[string] `json:"token" api:"required" format:"uuid"`
}

func (r TransactionSimulateReturnReversalParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type TransactionSimulateVoidParams struct {
	// The transaction token returned from the /v1/simulate/authorize response.
	Token param.Field[string] `json:"token" api:"required" format:"uuid"`
	// Amount (in cents) to void. Typically this will match the amount in the original
	// authorization, but can be less. Applies to authorization reversals only. An
	// authorization expiry will always apply to the full pending amount.
	Amount param.Field[int64] `json:"amount"`
	// Type of event to simulate. Defaults to `AUTHORIZATION_REVERSAL`.
	//
	//   - `AUTHORIZATION_EXPIRY` indicates authorization has expired and been reversed
	//     by Lithic.
	//   - `AUTHORIZATION_REVERSAL` indicates authorization was reversed by the merchant.
	Type param.Field[TransactionSimulateVoidParamsType] `json:"type"`
}

func (r TransactionSimulateVoidParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Type of event to simulate. Defaults to `AUTHORIZATION_REVERSAL`.
//
//   - `AUTHORIZATION_EXPIRY` indicates authorization has expired and been reversed
//     by Lithic.
//   - `AUTHORIZATION_REVERSAL` indicates authorization was reversed by the merchant.
type TransactionSimulateVoidParamsType string

const (
	TransactionSimulateVoidParamsTypeAuthorizationExpiry   TransactionSimulateVoidParamsType = "AUTHORIZATION_EXPIRY"
	TransactionSimulateVoidParamsTypeAuthorizationReversal TransactionSimulateVoidParamsType = "AUTHORIZATION_REVERSAL"
)

func (r TransactionSimulateVoidParamsType) IsKnown() bool {
	switch r {
	case TransactionSimulateVoidParamsTypeAuthorizationExpiry, TransactionSimulateVoidParamsTypeAuthorizationReversal:
		return true
	}
	return false
}
