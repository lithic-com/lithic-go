// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package lithic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"time"

	"github.com/lithic-com/lithic-go/internal/apijson"
	"github.com/lithic-com/lithic-go/internal/apiquery"
	"github.com/lithic-com/lithic-go/internal/param"
	"github.com/lithic-com/lithic-go/internal/requestconfig"
	"github.com/lithic-com/lithic-go/option"
	"github.com/lithic-com/lithic-go/packages/pagination"
	"github.com/tidwall/gjson"
)

// PaymentService contains methods and other services that help with interacting
// with the lithic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPaymentService] method instead.
type PaymentService struct {
	Options []option.RequestOption
}

// NewPaymentService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewPaymentService(opts ...option.RequestOption) (r *PaymentService) {
	r = &PaymentService{}
	r.Options = opts
	return
}

// Initiates an ACH payment between a financial account and an external bank
// account.
//
// This endpoint originates on the ACH rail only. To send a stablecoin payout, use
// the
// [Create stablecoin payment](https://docs.lithic.com/reference/createstablecoinpayment)
// endpoint. Payments on every rail are read back through
// [List payments](https://docs.lithic.com/reference/searchpayments).
func (r *PaymentService) New(ctx context.Context, body PaymentNewParams, opts ...option.RequestOption) (res *PaymentNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/payments"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get the payment by token.
func (r *PaymentService) Get(ctx context.Context, paymentToken string, opts ...option.RequestOption) (res *Payment, err error) {
	opts = slices.Concat(r.Options, opts)
	if paymentToken == "" {
		err = errors.New("missing required payment_token parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/payments/%s", paymentToken)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List all the payments for the provided search criteria.
func (r *PaymentService) List(ctx context.Context, query PaymentListParams, opts ...option.RequestOption) (res *pagination.CursorPage[Payment], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/payments"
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

// List all the payments for the provided search criteria.
func (r *PaymentService) ListAutoPaging(ctx context.Context, query PaymentListParams, opts ...option.RequestOption) *pagination.CursorPageAutoPager[Payment] {
	return pagination.NewCursorPageAutoPager(r.List(ctx, query, opts...))
}

// Initiates a stablecoin payout from a financial account to a registered
// blockchain recipient.
//
// The recipient must have been registered with
// [Create blockchain recipient](https://docs.lithic.com/reference/createblockchainrecipient)
// and have completed address screening — only a recipient in the `ENABLED`
// verification state can receive a payout. The destination address and chain come
// from the recipient, so they are not supplied here.
//
// Only payouts are initiated through this endpoint. Stablecoin pay-ins are
// credited from on-chain deposits to a financial account's deposit address and are
// not created through the API. Funds are placed on hold when the payout is
// initiated, and a payout that fails on chain reverses that hold. A payout cannot
// be cancelled once it has been submitted on chain.
//
// This endpoint is only available to stablecoin-enabled programs. Contact your
// customer success manager to learn more.
func (r *PaymentService) NewStablecoin(ctx context.Context, body PaymentNewStablecoinParams, opts ...option.RequestOption) (res *PaymentNewStablecoinResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/payments/stablecoin"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retry an origination which has been returned.
func (r *PaymentService) Retry(ctx context.Context, paymentToken string, body PaymentRetryParams, opts ...option.RequestOption) (res *PaymentRetryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if paymentToken == "" {
		err = errors.New("missing required payment_token parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/payments/%s/retry", paymentToken)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Return an ACH payment with a specified return reason code. Returns must be
// initiated within the time window specified by NACHA rules for each return code
// (typically 2 banking days for most codes, 60 calendar days for unauthorized
// debits). For a complete list of return codes and their meanings, see the
// [ACH Return Reasons documentation](https://docs.lithic.com/docs/ach-overview#ach-return-reasons).
//
// Note:
//
//   - This endpoint does not modify the state of the financial account associated
//     with the payment. If you would like to change the account state, use the
//     [Update financial account status](https://docs.lithic.com/reference/updatefinancialaccountstatus)
//     endpoint.
//   - By default this endpoint is not enabled for your account. Please contact your
//     implementations manager to enable this feature.
func (r *PaymentService) Return(ctx context.Context, paymentToken string, body PaymentReturnParams, opts ...option.RequestOption) (res *Payment, err error) {
	opts = slices.Concat(r.Options, opts)
	if paymentToken == "" {
		err = errors.New("missing required payment_token parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/payments/%s/return", paymentToken)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Simulate payment lifecycle event
func (r *PaymentService) SimulateAction(ctx context.Context, paymentToken string, body PaymentSimulateActionParams, opts ...option.RequestOption) (res *PaymentSimulateActionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if paymentToken == "" {
		err = errors.New("missing required payment_token parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/simulate/payments/%s/action", paymentToken)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Simulates a receipt of a Payment.
func (r *PaymentService) SimulateReceipt(ctx context.Context, body PaymentSimulateReceiptParams, opts ...option.RequestOption) (res *PaymentSimulateReceiptResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/payments/receipt"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Simulates a release of a Payment.
func (r *PaymentService) SimulateRelease(ctx context.Context, body PaymentSimulateReleaseParams, opts ...option.RequestOption) (res *PaymentSimulateReleaseResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/payments/release"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Simulates a return of a Payment.
func (r *PaymentService) SimulateReturn(ctx context.Context, body PaymentSimulateReturnParams, opts ...option.RequestOption) (res *PaymentSimulateReturnResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/simulate/payments/return"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Payment transaction
type Payment struct {
	// Unique identifier for the transaction
	Token string `json:"token" api:"required" format:"uuid"`
	// Transaction category
	Category PaymentCategory `json:"category" api:"required"`
	// ISO 8601 timestamp of when the transaction was created
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// Transaction descriptor
	Descriptor string `json:"descriptor" api:"required"`
	// Transfer direction
	Direction PaymentDirection `json:"direction" api:"required"`
	// List of transaction events
	Events []PaymentEvent `json:"events" api:"required"`
	// PAYMENT - Payment Transaction
	Family PaymentFamily `json:"family" api:"required"`
	// Financial account token
	FinancialAccountToken string `json:"financial_account_token" api:"required" format:"uuid"`
	// Transfer method
	Method PaymentMethod `json:"method" api:"required"`
	// Method-specific attributes
	MethodAttributes PaymentMethodAttributes `json:"method_attributes" api:"required"`
	// Pending amount in cents
	PendingAmount int64 `json:"pending_amount" api:"required"`
	// Account tokens related to a payment transaction
	RelatedAccountTokens PaymentRelatedAccountTokens `json:"related_account_tokens" api:"required,nullable"`
	// Transaction result
	Result PaymentResult `json:"result" api:"required"`
	// Settled amount in cents
	SettledAmount int64 `json:"settled_amount" api:"required"`
	// Transaction source
	Source PaymentSource `json:"source" api:"required"`
	// The status of the transaction
	Status PaymentStatus `json:"status" api:"required"`
	// ISO 8601 timestamp of when the transaction was last updated
	Updated time.Time `json:"updated" api:"required" format:"date-time"`
	// Token of the blockchain recipient the payout is sent to
	BlockchainRecipientToken string `json:"blockchain_recipient_token" api:"nullable" format:"uuid"`
	// Currency of the transaction in ISO 4217 format
	Currency string `json:"currency"`
	// Expected release date for the transaction
	ExpectedReleaseDate time.Time `json:"expected_release_date" api:"nullable" format:"date"`
	// External bank account token
	ExternalBankAccountToken string `json:"external_bank_account_token" api:"nullable" format:"uuid"`
	// Key-value pairs for tagging resources. Tags allow you to associate arbitrary
	// metadata with a resource for your own purposes. A resource can have at most 50
	// tags, with keys up to 40 characters and values up to 500 characters
	Tags map[string]string `json:"tags"`
	Type PaymentType       `json:"type"`
	// User-defined identifier
	UserDefinedID string      `json:"user_defined_id" api:"nullable"`
	JSON          paymentJSON `json:"-"`
}

// paymentJSON contains the JSON metadata for the struct [Payment]
type paymentJSON struct {
	Token                    apijson.Field
	Category                 apijson.Field
	Created                  apijson.Field
	Descriptor               apijson.Field
	Direction                apijson.Field
	Events                   apijson.Field
	Family                   apijson.Field
	FinancialAccountToken    apijson.Field
	Method                   apijson.Field
	MethodAttributes         apijson.Field
	PendingAmount            apijson.Field
	RelatedAccountTokens     apijson.Field
	Result                   apijson.Field
	SettledAmount            apijson.Field
	Source                   apijson.Field
	Status                   apijson.Field
	Updated                  apijson.Field
	BlockchainRecipientToken apijson.Field
	Currency                 apijson.Field
	ExpectedReleaseDate      apijson.Field
	ExternalBankAccountToken apijson.Field
	Tags                     apijson.Field
	Type                     apijson.Field
	UserDefinedID            apijson.Field
	raw                      string
	ExtraFields              map[string]apijson.Field
}

func (r *Payment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentJSON) RawJSON() string {
	return r.raw
}

func (r Payment) implementsAccountActivityListResponse() {}

func (r Payment) implementsAccountActivityGetTransactionResponse() {}

// Transaction category
type PaymentCategory string

const (
	PaymentCategoryACH                    PaymentCategory = "ACH"
	PaymentCategoryWire                   PaymentCategory = "WIRE"
	PaymentCategoryStablecoin             PaymentCategory = "STABLECOIN"
	PaymentCategoryIntraBank              PaymentCategory = "INTRA_BANK"
	PaymentCategoryBalanceOrFunding       PaymentCategory = "BALANCE_OR_FUNDING"
	PaymentCategoryFee                    PaymentCategory = "FEE"
	PaymentCategoryReward                 PaymentCategory = "REWARD"
	PaymentCategoryAdjustment             PaymentCategory = "ADJUSTMENT"
	PaymentCategoryDerecognition          PaymentCategory = "DERECOGNITION"
	PaymentCategoryDispute                PaymentCategory = "DISPUTE"
	PaymentCategoryCard                   PaymentCategory = "CARD"
	PaymentCategoryExternalACH            PaymentCategory = "EXTERNAL_ACH"
	PaymentCategoryExternalCheck          PaymentCategory = "EXTERNAL_CHECK"
	PaymentCategoryExternalFednow         PaymentCategory = "EXTERNAL_FEDNOW"
	PaymentCategoryExternalRtp            PaymentCategory = "EXTERNAL_RTP"
	PaymentCategoryExternalStablecoin     PaymentCategory = "EXTERNAL_STABLECOIN"
	PaymentCategoryExternalTransfer       PaymentCategory = "EXTERNAL_TRANSFER"
	PaymentCategoryExternalWire           PaymentCategory = "EXTERNAL_WIRE"
	PaymentCategoryManagementAdjustment   PaymentCategory = "MANAGEMENT_ADJUSTMENT"
	PaymentCategoryManagementDispute      PaymentCategory = "MANAGEMENT_DISPUTE"
	PaymentCategoryManagementFee          PaymentCategory = "MANAGEMENT_FEE"
	PaymentCategoryManagementReward       PaymentCategory = "MANAGEMENT_REWARD"
	PaymentCategoryManagementDisbursement PaymentCategory = "MANAGEMENT_DISBURSEMENT"
	PaymentCategoryHold                   PaymentCategory = "HOLD"
	PaymentCategoryProgramFunding         PaymentCategory = "PROGRAM_FUNDING"
	PaymentCategoryProgramTransfer        PaymentCategory = "PROGRAM_TRANSFER"
)

func (r PaymentCategory) IsKnown() bool {
	switch r {
	case PaymentCategoryACH, PaymentCategoryWire, PaymentCategoryStablecoin, PaymentCategoryIntraBank, PaymentCategoryBalanceOrFunding, PaymentCategoryFee, PaymentCategoryReward, PaymentCategoryAdjustment, PaymentCategoryDerecognition, PaymentCategoryDispute, PaymentCategoryCard, PaymentCategoryExternalACH, PaymentCategoryExternalCheck, PaymentCategoryExternalFednow, PaymentCategoryExternalRtp, PaymentCategoryExternalStablecoin, PaymentCategoryExternalTransfer, PaymentCategoryExternalWire, PaymentCategoryManagementAdjustment, PaymentCategoryManagementDispute, PaymentCategoryManagementFee, PaymentCategoryManagementReward, PaymentCategoryManagementDisbursement, PaymentCategoryHold, PaymentCategoryProgramFunding, PaymentCategoryProgramTransfer:
		return true
	}
	return false
}

// Transfer direction
type PaymentDirection string

const (
	PaymentDirectionCredit PaymentDirection = "CREDIT"
	PaymentDirectionDebit  PaymentDirection = "DEBIT"
)

func (r PaymentDirection) IsKnown() bool {
	switch r {
	case PaymentDirectionCredit, PaymentDirectionDebit:
		return true
	}
	return false
}

// Note: Inbound wire transfers are coming soon (availability varies by partner
// bank). Wire-related fields below are a preview. To learn more, contact your
// customer success manager.
//
// Payment Event
type PaymentEvent struct {
	// Globally unique identifier.
	Token string `json:"token" api:"required" format:"uuid"`
	// Amount of the financial event that has been settled in the currency's smallest
	// unit (e.g., cents).
	Amount int64 `json:"amount" api:"required"`
	// Date and time when the financial event occurred. UTC time zone.
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// APPROVED financial events were successful while DECLINED financial events were
	// declined by user, Lithic, or the network.
	Result PaymentEventsResult `json:"result" api:"required"`
	// Note: Inbound wire transfers are coming soon (availability varies by partner
	// bank). Wire-related event types below are a preview. To learn more, contact your
	// customer success manager.
	//
	// Event types:
	//
	// ACH events:
	//
	//   - `ACH_ORIGINATION_INITIATED` - ACH origination received and pending
	//     approval/release from an ACH hold.
	//   - `ACH_ORIGINATION_REVIEWED` - ACH origination has completed the review process.
	//   - `ACH_ORIGINATION_SUBMITTED` - ACH origination file has been submitted and is
	//     awaiting acknowledgement from the Federal Reserve.
	//   - `ACH_ORIGINATION_CANCELLED` - ACH origination has been cancelled.
	//   - `ACH_ORIGINATION_PROCESSED` - ACH origination has been processed and sent to
	//     the Federal Reserve.
	//   - `ACH_ORIGINATION_SETTLED` - ACH origination has settled.
	//   - `ACH_ORIGINATION_RELEASED` - ACH origination released from pending to
	//     available balance.
	//   - `ACH_ORIGINATION_REJECTED` - ACH origination was rejected and will not settle.
	//   - `ACH_RECEIPT_PROCESSED` - ACH receipt pending release from an ACH holder.
	//   - `ACH_RECEIPT_SETTLED` - ACH receipt funds have settled.
	//   - `ACH_RECEIPT_RELEASED` - ACH receipt released from pending to available
	//     balance.
	//   - `ACH_RECEIPT_RELEASED_EARLY` - ACH receipt released early from pending to
	//     available balance.
	//   - `ACH_RETURN_INITIATED` - ACH initiated return for an ACH receipt.
	//   - `ACH_RETURN_PROCESSED` - ACH receipt returned by the Receiving Depository
	//     Financial Institution.
	//   - `ACH_RETURN_SETTLED` - ACH return settled by the Receiving Depository
	//     Financial Institution.
	//   - `ACH_RETURN_REJECTED` - ACH return was rejected by the Receiving Depository
	//     Financial Institution.
	//
	// Wire transfer events:
	//
	//   - `WIRE_TRANSFER_INBOUND_RECEIVED` - Inbound wire transfer received from the
	//     Federal Reserve and pending release to available balance.
	//   - `WIRE_TRANSFER_INBOUND_SETTLED` - Inbound wire transfer funds released from
	//     pending to available balance.
	//   - `WIRE_TRANSFER_INBOUND_BLOCKED` - Inbound wire transfer blocked and funds
	//     frozen for regulatory review.
	//
	// Wire return events:
	//
	//   - `WIRE_RETURN_OUTBOUND_INITIATED` - Outbound wire return initiated to return
	//     funds from an inbound wire transfer.
	//   - `WIRE_RETURN_OUTBOUND_SENT` - Outbound wire return sent to the Federal Reserve
	//     and pending acceptance.
	//   - `WIRE_RETURN_OUTBOUND_SETTLED` - Outbound wire return accepted by the Federal
	//     Reserve and funds returned to sender.
	//   - `WIRE_RETURN_OUTBOUND_REJECTED` - Outbound wire return rejected by the Federal
	//     Reserve.
	//
	// Stablecoin events:
	//
	//   - `STABLECOIN_RECEIVED` - Stablecoin pay-in received on-chain and pending
	//     release to available balance.
	//   - `STABLECOIN_INITIATED` - Stablecoin withdrawal initiated, with the funds
	//     placed on hold.
	//   - `STABLECOIN_REVIEWED` - Stablecoin pay-in or withdrawal has completed the
	//     review process.
	//   - `STABLECOIN_SENT` - Stablecoin withdrawal accepted for on-chain submission to
	//     the destination address, and pending confirmation.
	//   - `STABLECOIN_SETTLED` - Stablecoin pay-in funds released to available balance,
	//     or stablecoin withdrawal confirmed on-chain.
	//   - `STABLECOIN_REJECTED` - Stablecoin withdrawal failed and the hold placed at
	//     initiation has been reversed.
	Type PaymentEventsType `json:"type" api:"required"`
	// More detailed reasons for the event
	DetailedResults []PaymentEventsDetailedResult `json:"detailed_results"`
	// Payment event external ID. For ACH transactions, this is the ACH trace number.
	// For inbound wire transfers, this is the IMAD (Input Message Accountability
	// Data). For stablecoin payments, this is the on-chain transaction hash of the
	// transfer; it is present on events that reflect on-chain activity and null on
	// internal lifecycle events.
	ExternalID string           `json:"external_id" api:"nullable"`
	JSON       paymentEventJSON `json:"-"`
}

// paymentEventJSON contains the JSON metadata for the struct [PaymentEvent]
type paymentEventJSON struct {
	Token           apijson.Field
	Amount          apijson.Field
	Created         apijson.Field
	Result          apijson.Field
	Type            apijson.Field
	DetailedResults apijson.Field
	ExternalID      apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *PaymentEvent) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentEventJSON) RawJSON() string {
	return r.raw
}

// APPROVED financial events were successful while DECLINED financial events were
// declined by user, Lithic, or the network.
type PaymentEventsResult string

const (
	PaymentEventsResultApproved PaymentEventsResult = "APPROVED"
	PaymentEventsResultDeclined PaymentEventsResult = "DECLINED"
)

func (r PaymentEventsResult) IsKnown() bool {
	switch r {
	case PaymentEventsResultApproved, PaymentEventsResultDeclined:
		return true
	}
	return false
}

// Note: Inbound wire transfers are coming soon (availability varies by partner
// bank). Wire-related event types below are a preview. To learn more, contact your
// customer success manager.
//
// Event types:
//
// ACH events:
//
//   - `ACH_ORIGINATION_INITIATED` - ACH origination received and pending
//     approval/release from an ACH hold.
//   - `ACH_ORIGINATION_REVIEWED` - ACH origination has completed the review process.
//   - `ACH_ORIGINATION_SUBMITTED` - ACH origination file has been submitted and is
//     awaiting acknowledgement from the Federal Reserve.
//   - `ACH_ORIGINATION_CANCELLED` - ACH origination has been cancelled.
//   - `ACH_ORIGINATION_PROCESSED` - ACH origination has been processed and sent to
//     the Federal Reserve.
//   - `ACH_ORIGINATION_SETTLED` - ACH origination has settled.
//   - `ACH_ORIGINATION_RELEASED` - ACH origination released from pending to
//     available balance.
//   - `ACH_ORIGINATION_REJECTED` - ACH origination was rejected and will not settle.
//   - `ACH_RECEIPT_PROCESSED` - ACH receipt pending release from an ACH holder.
//   - `ACH_RECEIPT_SETTLED` - ACH receipt funds have settled.
//   - `ACH_RECEIPT_RELEASED` - ACH receipt released from pending to available
//     balance.
//   - `ACH_RECEIPT_RELEASED_EARLY` - ACH receipt released early from pending to
//     available balance.
//   - `ACH_RETURN_INITIATED` - ACH initiated return for an ACH receipt.
//   - `ACH_RETURN_PROCESSED` - ACH receipt returned by the Receiving Depository
//     Financial Institution.
//   - `ACH_RETURN_SETTLED` - ACH return settled by the Receiving Depository
//     Financial Institution.
//   - `ACH_RETURN_REJECTED` - ACH return was rejected by the Receiving Depository
//     Financial Institution.
//
// Wire transfer events:
//
//   - `WIRE_TRANSFER_INBOUND_RECEIVED` - Inbound wire transfer received from the
//     Federal Reserve and pending release to available balance.
//   - `WIRE_TRANSFER_INBOUND_SETTLED` - Inbound wire transfer funds released from
//     pending to available balance.
//   - `WIRE_TRANSFER_INBOUND_BLOCKED` - Inbound wire transfer blocked and funds
//     frozen for regulatory review.
//
// Wire return events:
//
//   - `WIRE_RETURN_OUTBOUND_INITIATED` - Outbound wire return initiated to return
//     funds from an inbound wire transfer.
//   - `WIRE_RETURN_OUTBOUND_SENT` - Outbound wire return sent to the Federal Reserve
//     and pending acceptance.
//   - `WIRE_RETURN_OUTBOUND_SETTLED` - Outbound wire return accepted by the Federal
//     Reserve and funds returned to sender.
//   - `WIRE_RETURN_OUTBOUND_REJECTED` - Outbound wire return rejected by the Federal
//     Reserve.
//
// Stablecoin events:
//
//   - `STABLECOIN_RECEIVED` - Stablecoin pay-in received on-chain and pending
//     release to available balance.
//   - `STABLECOIN_INITIATED` - Stablecoin withdrawal initiated, with the funds
//     placed on hold.
//   - `STABLECOIN_REVIEWED` - Stablecoin pay-in or withdrawal has completed the
//     review process.
//   - `STABLECOIN_SENT` - Stablecoin withdrawal accepted for on-chain submission to
//     the destination address, and pending confirmation.
//   - `STABLECOIN_SETTLED` - Stablecoin pay-in funds released to available balance,
//     or stablecoin withdrawal confirmed on-chain.
//   - `STABLECOIN_REJECTED` - Stablecoin withdrawal failed and the hold placed at
//     initiation has been reversed.
type PaymentEventsType string

const (
	PaymentEventsTypeACHOriginationCancelled     PaymentEventsType = "ACH_ORIGINATION_CANCELLED"
	PaymentEventsTypeACHOriginationInitiated     PaymentEventsType = "ACH_ORIGINATION_INITIATED"
	PaymentEventsTypeACHOriginationProcessed     PaymentEventsType = "ACH_ORIGINATION_PROCESSED"
	PaymentEventsTypeACHOriginationRejected      PaymentEventsType = "ACH_ORIGINATION_REJECTED"
	PaymentEventsTypeACHOriginationReleased      PaymentEventsType = "ACH_ORIGINATION_RELEASED"
	PaymentEventsTypeACHOriginationReviewed      PaymentEventsType = "ACH_ORIGINATION_REVIEWED"
	PaymentEventsTypeACHOriginationSettled       PaymentEventsType = "ACH_ORIGINATION_SETTLED"
	PaymentEventsTypeACHOriginationSubmitted     PaymentEventsType = "ACH_ORIGINATION_SUBMITTED"
	PaymentEventsTypeACHReceiptProcessed         PaymentEventsType = "ACH_RECEIPT_PROCESSED"
	PaymentEventsTypeACHReceiptReleased          PaymentEventsType = "ACH_RECEIPT_RELEASED"
	PaymentEventsTypeACHReceiptReleasedEarly     PaymentEventsType = "ACH_RECEIPT_RELEASED_EARLY"
	PaymentEventsTypeACHReceiptSettled           PaymentEventsType = "ACH_RECEIPT_SETTLED"
	PaymentEventsTypeACHReturnInitiated          PaymentEventsType = "ACH_RETURN_INITIATED"
	PaymentEventsTypeACHReturnProcessed          PaymentEventsType = "ACH_RETURN_PROCESSED"
	PaymentEventsTypeACHReturnRejected           PaymentEventsType = "ACH_RETURN_REJECTED"
	PaymentEventsTypeACHReturnSettled            PaymentEventsType = "ACH_RETURN_SETTLED"
	PaymentEventsTypeWireTransferInboundReceived PaymentEventsType = "WIRE_TRANSFER_INBOUND_RECEIVED"
	PaymentEventsTypeWireTransferInboundSettled  PaymentEventsType = "WIRE_TRANSFER_INBOUND_SETTLED"
	PaymentEventsTypeWireTransferInboundBlocked  PaymentEventsType = "WIRE_TRANSFER_INBOUND_BLOCKED"
	PaymentEventsTypeWireReturnOutboundInitiated PaymentEventsType = "WIRE_RETURN_OUTBOUND_INITIATED"
	PaymentEventsTypeWireReturnOutboundSent      PaymentEventsType = "WIRE_RETURN_OUTBOUND_SENT"
	PaymentEventsTypeWireReturnOutboundSettled   PaymentEventsType = "WIRE_RETURN_OUTBOUND_SETTLED"
	PaymentEventsTypeWireReturnOutboundRejected  PaymentEventsType = "WIRE_RETURN_OUTBOUND_REJECTED"
	PaymentEventsTypeStablecoinReceived          PaymentEventsType = "STABLECOIN_RECEIVED"
	PaymentEventsTypeStablecoinInitiated         PaymentEventsType = "STABLECOIN_INITIATED"
	PaymentEventsTypeStablecoinReviewed          PaymentEventsType = "STABLECOIN_REVIEWED"
	PaymentEventsTypeStablecoinSent              PaymentEventsType = "STABLECOIN_SENT"
	PaymentEventsTypeStablecoinSettled           PaymentEventsType = "STABLECOIN_SETTLED"
	PaymentEventsTypeStablecoinRejected          PaymentEventsType = "STABLECOIN_REJECTED"
)

func (r PaymentEventsType) IsKnown() bool {
	switch r {
	case PaymentEventsTypeACHOriginationCancelled, PaymentEventsTypeACHOriginationInitiated, PaymentEventsTypeACHOriginationProcessed, PaymentEventsTypeACHOriginationRejected, PaymentEventsTypeACHOriginationReleased, PaymentEventsTypeACHOriginationReviewed, PaymentEventsTypeACHOriginationSettled, PaymentEventsTypeACHOriginationSubmitted, PaymentEventsTypeACHReceiptProcessed, PaymentEventsTypeACHReceiptReleased, PaymentEventsTypeACHReceiptReleasedEarly, PaymentEventsTypeACHReceiptSettled, PaymentEventsTypeACHReturnInitiated, PaymentEventsTypeACHReturnProcessed, PaymentEventsTypeACHReturnRejected, PaymentEventsTypeACHReturnSettled, PaymentEventsTypeWireTransferInboundReceived, PaymentEventsTypeWireTransferInboundSettled, PaymentEventsTypeWireTransferInboundBlocked, PaymentEventsTypeWireReturnOutboundInitiated, PaymentEventsTypeWireReturnOutboundSent, PaymentEventsTypeWireReturnOutboundSettled, PaymentEventsTypeWireReturnOutboundRejected, PaymentEventsTypeStablecoinReceived, PaymentEventsTypeStablecoinInitiated, PaymentEventsTypeStablecoinReviewed, PaymentEventsTypeStablecoinSent, PaymentEventsTypeStablecoinSettled, PaymentEventsTypeStablecoinRejected:
		return true
	}
	return false
}

type PaymentEventsDetailedResult string

const (
	PaymentEventsDetailedResultApproved                        PaymentEventsDetailedResult = "APPROVED"
	PaymentEventsDetailedResultDeclined                        PaymentEventsDetailedResult = "DECLINED"
	PaymentEventsDetailedResultFundsInsufficient               PaymentEventsDetailedResult = "FUNDS_INSUFFICIENT"
	PaymentEventsDetailedResultAccountInvalid                  PaymentEventsDetailedResult = "ACCOUNT_INVALID"
	PaymentEventsDetailedResultProgramTransactionLimitExceeded PaymentEventsDetailedResult = "PROGRAM_TRANSACTION_LIMIT_EXCEEDED"
	PaymentEventsDetailedResultProgramDailyLimitExceeded       PaymentEventsDetailedResult = "PROGRAM_DAILY_LIMIT_EXCEEDED"
	PaymentEventsDetailedResultProgramMonthlyLimitExceeded     PaymentEventsDetailedResult = "PROGRAM_MONTHLY_LIMIT_EXCEEDED"
)

func (r PaymentEventsDetailedResult) IsKnown() bool {
	switch r {
	case PaymentEventsDetailedResultApproved, PaymentEventsDetailedResultDeclined, PaymentEventsDetailedResultFundsInsufficient, PaymentEventsDetailedResultAccountInvalid, PaymentEventsDetailedResultProgramTransactionLimitExceeded, PaymentEventsDetailedResultProgramDailyLimitExceeded, PaymentEventsDetailedResultProgramMonthlyLimitExceeded:
		return true
	}
	return false
}

// PAYMENT - Payment Transaction
type PaymentFamily string

const (
	PaymentFamilyPayment PaymentFamily = "PAYMENT"
)

func (r PaymentFamily) IsKnown() bool {
	switch r {
	case PaymentFamilyPayment:
		return true
	}
	return false
}

// Transfer method
type PaymentMethod string

const (
	PaymentMethodACHNextDay PaymentMethod = "ACH_NEXT_DAY"
	PaymentMethodACHSameDay PaymentMethod = "ACH_SAME_DAY"
	PaymentMethodWire       PaymentMethod = "WIRE"
	PaymentMethodStablecoin PaymentMethod = "STABLECOIN"
)

func (r PaymentMethod) IsKnown() bool {
	switch r {
	case PaymentMethodACHNextDay, PaymentMethodACHSameDay, PaymentMethodWire, PaymentMethodStablecoin:
		return true
	}
	return false
}

// Method-specific attributes
type PaymentMethodAttributes struct {
	// Number of days the ACH transaction is on hold
	ACHHoldPeriod int64 `json:"ach_hold_period" api:"nullable"`
	// Addenda information
	Addenda string `json:"addenda" api:"nullable"`
	// Blockchain the stablecoin transfer settled on
	Chain string `json:"chain"`
	// Company ID for the ACH transaction
	CompanyID string           `json:"company_id" api:"nullable"`
	Creditor  WirePartyDetails `json:"creditor"`
	Debtor    WirePartyDetails `json:"debtor"`
	// Point to point reference identifier, as assigned by the instructing party, used
	// for tracking the message through the Fedwire system
	MessageID string `json:"message_id" api:"nullable"`
	// Value to override the configured company name with. Can only be used if allowed
	// to override
	OverrideCompanyName string `json:"override_company_name" api:"nullable"`
	// Receipt routing number
	ReceiptRoutingNumber string `json:"receipt_routing_number" api:"nullable"`
	// Name of the recipient on ACH receipts. Reflects the originating bank's record
	RecipientName string `json:"recipient_name" api:"nullable"`
	// Payment details or invoice reference
	RemittanceInformation string `json:"remittance_information" api:"nullable"`
	// Number of retries attempted
	Retries int64 `json:"retries" api:"nullable"`
	// Return reason code if the transaction was returned
	ReturnReasonCode string `json:"return_reason_code" api:"nullable"`
	// SEC code for ACH transaction
	SecCode PaymentMethodAttributesSecCode `json:"sec_code"`
	// This field can have the runtime type of [[]string].
	TraceNumbers interface{} `json:"trace_numbers"`
	// On-chain transaction hash of the transfer. Null until the transfer has settled
	// on chain
	TransactionHash string `json:"transaction_hash" api:"nullable"`
	// Type of wire message
	WireMessageType string `json:"wire_message_type" api:"nullable"`
	// Type of wire transfer
	WireNetwork PaymentMethodAttributesWireNetwork `json:"wire_network"`
	JSON        paymentMethodAttributesJSON        `json:"-"`
	union       PaymentMethodAttributesUnion
}

// paymentMethodAttributesJSON contains the JSON metadata for the struct
// [PaymentMethodAttributes]
type paymentMethodAttributesJSON struct {
	ACHHoldPeriod         apijson.Field
	Addenda               apijson.Field
	Chain                 apijson.Field
	CompanyID             apijson.Field
	Creditor              apijson.Field
	Debtor                apijson.Field
	MessageID             apijson.Field
	OverrideCompanyName   apijson.Field
	ReceiptRoutingNumber  apijson.Field
	RecipientName         apijson.Field
	RemittanceInformation apijson.Field
	Retries               apijson.Field
	ReturnReasonCode      apijson.Field
	SecCode               apijson.Field
	TraceNumbers          apijson.Field
	TransactionHash       apijson.Field
	WireMessageType       apijson.Field
	WireNetwork           apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r paymentMethodAttributesJSON) RawJSON() string {
	return r.raw
}

func (r *PaymentMethodAttributes) UnmarshalJSON(data []byte) (err error) {
	*r = PaymentMethodAttributes{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [PaymentMethodAttributesUnion] interface which you can cast to
// the specific types for more type safety.
//
// Possible runtime types of the union are
// [PaymentMethodAttributesACHMethodAttributes],
// [PaymentMethodAttributesWireMethodAttributes],
// [PaymentMethodAttributesStablecoinMethodAttributes].
func (r PaymentMethodAttributes) AsUnion() PaymentMethodAttributesUnion {
	return r.union
}

// Method-specific attributes
//
// Union satisfied by [PaymentMethodAttributesACHMethodAttributes],
// [PaymentMethodAttributesWireMethodAttributes] or
// [PaymentMethodAttributesStablecoinMethodAttributes].
type PaymentMethodAttributesUnion interface {
	implementsPaymentMethodAttributes()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*PaymentMethodAttributesUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PaymentMethodAttributesACHMethodAttributes{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PaymentMethodAttributesWireMethodAttributes{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(PaymentMethodAttributesStablecoinMethodAttributes{}),
		},
	)
}

type PaymentMethodAttributesACHMethodAttributes struct {
	// SEC code for ACH transaction
	SecCode PaymentMethodAttributesACHMethodAttributesSecCode `json:"sec_code" api:"required"`
	// Number of days the ACH transaction is on hold
	ACHHoldPeriod int64 `json:"ach_hold_period" api:"nullable"`
	// Addenda information
	Addenda string `json:"addenda" api:"nullable"`
	// Company ID for the ACH transaction
	CompanyID string `json:"company_id" api:"nullable"`
	// Value to override the configured company name with. Can only be used if allowed
	// to override
	OverrideCompanyName string `json:"override_company_name" api:"nullable"`
	// Receipt routing number
	ReceiptRoutingNumber string `json:"receipt_routing_number" api:"nullable"`
	// Name of the recipient on ACH receipts. Reflects the originating bank's record
	RecipientName string `json:"recipient_name" api:"nullable"`
	// Number of retries attempted
	Retries int64 `json:"retries" api:"nullable"`
	// Return reason code if the transaction was returned
	ReturnReasonCode string `json:"return_reason_code" api:"nullable"`
	// Trace numbers for the ACH transaction
	TraceNumbers []string                                       `json:"trace_numbers"`
	JSON         paymentMethodAttributesACHMethodAttributesJSON `json:"-"`
}

// paymentMethodAttributesACHMethodAttributesJSON contains the JSON metadata for
// the struct [PaymentMethodAttributesACHMethodAttributes]
type paymentMethodAttributesACHMethodAttributesJSON struct {
	SecCode              apijson.Field
	ACHHoldPeriod        apijson.Field
	Addenda              apijson.Field
	CompanyID            apijson.Field
	OverrideCompanyName  apijson.Field
	ReceiptRoutingNumber apijson.Field
	RecipientName        apijson.Field
	Retries              apijson.Field
	ReturnReasonCode     apijson.Field
	TraceNumbers         apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *PaymentMethodAttributesACHMethodAttributes) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentMethodAttributesACHMethodAttributesJSON) RawJSON() string {
	return r.raw
}

func (r PaymentMethodAttributesACHMethodAttributes) implementsPaymentMethodAttributes() {}

// SEC code for ACH transaction
type PaymentMethodAttributesACHMethodAttributesSecCode string

const (
	PaymentMethodAttributesACHMethodAttributesSecCodeCcd PaymentMethodAttributesACHMethodAttributesSecCode = "CCD"
	PaymentMethodAttributesACHMethodAttributesSecCodePpd PaymentMethodAttributesACHMethodAttributesSecCode = "PPD"
	PaymentMethodAttributesACHMethodAttributesSecCodeWeb PaymentMethodAttributesACHMethodAttributesSecCode = "WEB"
	PaymentMethodAttributesACHMethodAttributesSecCodeTel PaymentMethodAttributesACHMethodAttributesSecCode = "TEL"
	PaymentMethodAttributesACHMethodAttributesSecCodeCie PaymentMethodAttributesACHMethodAttributesSecCode = "CIE"
	PaymentMethodAttributesACHMethodAttributesSecCodeCtx PaymentMethodAttributesACHMethodAttributesSecCode = "CTX"
)

func (r PaymentMethodAttributesACHMethodAttributesSecCode) IsKnown() bool {
	switch r {
	case PaymentMethodAttributesACHMethodAttributesSecCodeCcd, PaymentMethodAttributesACHMethodAttributesSecCodePpd, PaymentMethodAttributesACHMethodAttributesSecCodeWeb, PaymentMethodAttributesACHMethodAttributesSecCodeTel, PaymentMethodAttributesACHMethodAttributesSecCodeCie, PaymentMethodAttributesACHMethodAttributesSecCodeCtx:
		return true
	}
	return false
}

type PaymentMethodAttributesWireMethodAttributes struct {
	// Type of wire message
	WireMessageType string `json:"wire_message_type" api:"required,nullable"`
	// Type of wire transfer
	WireNetwork PaymentMethodAttributesWireMethodAttributesWireNetwork `json:"wire_network" api:"required"`
	Creditor    WirePartyDetails                                       `json:"creditor"`
	Debtor      WirePartyDetails                                       `json:"debtor"`
	// Point to point reference identifier, as assigned by the instructing party, used
	// for tracking the message through the Fedwire system
	MessageID string `json:"message_id" api:"nullable"`
	// Payment details or invoice reference
	RemittanceInformation string                                          `json:"remittance_information" api:"nullable"`
	JSON                  paymentMethodAttributesWireMethodAttributesJSON `json:"-"`
}

// paymentMethodAttributesWireMethodAttributesJSON contains the JSON metadata for
// the struct [PaymentMethodAttributesWireMethodAttributes]
type paymentMethodAttributesWireMethodAttributesJSON struct {
	WireMessageType       apijson.Field
	WireNetwork           apijson.Field
	Creditor              apijson.Field
	Debtor                apijson.Field
	MessageID             apijson.Field
	RemittanceInformation apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *PaymentMethodAttributesWireMethodAttributes) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentMethodAttributesWireMethodAttributesJSON) RawJSON() string {
	return r.raw
}

func (r PaymentMethodAttributesWireMethodAttributes) implementsPaymentMethodAttributes() {}

// Type of wire transfer
type PaymentMethodAttributesWireMethodAttributesWireNetwork string

const (
	PaymentMethodAttributesWireMethodAttributesWireNetworkFedwire PaymentMethodAttributesWireMethodAttributesWireNetwork = "FEDWIRE"
	PaymentMethodAttributesWireMethodAttributesWireNetworkSwift   PaymentMethodAttributesWireMethodAttributesWireNetwork = "SWIFT"
)

func (r PaymentMethodAttributesWireMethodAttributesWireNetwork) IsKnown() bool {
	switch r {
	case PaymentMethodAttributesWireMethodAttributesWireNetworkFedwire, PaymentMethodAttributesWireMethodAttributesWireNetworkSwift:
		return true
	}
	return false
}

type PaymentMethodAttributesStablecoinMethodAttributes struct {
	// Blockchain the stablecoin transfer settled on
	Chain string `json:"chain" api:"required"`
	// On-chain transaction hash of the transfer. Null until the transfer has settled
	// on chain
	TransactionHash string                                                `json:"transaction_hash" api:"nullable"`
	JSON            paymentMethodAttributesStablecoinMethodAttributesJSON `json:"-"`
}

// paymentMethodAttributesStablecoinMethodAttributesJSON contains the JSON metadata
// for the struct [PaymentMethodAttributesStablecoinMethodAttributes]
type paymentMethodAttributesStablecoinMethodAttributesJSON struct {
	Chain           apijson.Field
	TransactionHash apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *PaymentMethodAttributesStablecoinMethodAttributes) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentMethodAttributesStablecoinMethodAttributesJSON) RawJSON() string {
	return r.raw
}

func (r PaymentMethodAttributesStablecoinMethodAttributes) implementsPaymentMethodAttributes() {}

// SEC code for ACH transaction
type PaymentMethodAttributesSecCode string

const (
	PaymentMethodAttributesSecCodeCcd PaymentMethodAttributesSecCode = "CCD"
	PaymentMethodAttributesSecCodePpd PaymentMethodAttributesSecCode = "PPD"
	PaymentMethodAttributesSecCodeWeb PaymentMethodAttributesSecCode = "WEB"
	PaymentMethodAttributesSecCodeTel PaymentMethodAttributesSecCode = "TEL"
	PaymentMethodAttributesSecCodeCie PaymentMethodAttributesSecCode = "CIE"
	PaymentMethodAttributesSecCodeCtx PaymentMethodAttributesSecCode = "CTX"
)

func (r PaymentMethodAttributesSecCode) IsKnown() bool {
	switch r {
	case PaymentMethodAttributesSecCodeCcd, PaymentMethodAttributesSecCodePpd, PaymentMethodAttributesSecCodeWeb, PaymentMethodAttributesSecCodeTel, PaymentMethodAttributesSecCodeCie, PaymentMethodAttributesSecCodeCtx:
		return true
	}
	return false
}

// Type of wire transfer
type PaymentMethodAttributesWireNetwork string

const (
	PaymentMethodAttributesWireNetworkFedwire PaymentMethodAttributesWireNetwork = "FEDWIRE"
	PaymentMethodAttributesWireNetworkSwift   PaymentMethodAttributesWireNetwork = "SWIFT"
)

func (r PaymentMethodAttributesWireNetwork) IsKnown() bool {
	switch r {
	case PaymentMethodAttributesWireNetworkFedwire, PaymentMethodAttributesWireNetworkSwift:
		return true
	}
	return false
}

// Account tokens related to a payment transaction
type PaymentRelatedAccountTokens struct {
	// Globally unique identifier for the account
	AccountToken string `json:"account_token" api:"required,nullable" format:"uuid"`
	// Globally unique identifier for the business account
	BusinessAccountToken string                          `json:"business_account_token" api:"required,nullable" format:"uuid"`
	JSON                 paymentRelatedAccountTokensJSON `json:"-"`
}

// paymentRelatedAccountTokensJSON contains the JSON metadata for the struct
// [PaymentRelatedAccountTokens]
type paymentRelatedAccountTokensJSON struct {
	AccountToken         apijson.Field
	BusinessAccountToken apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *PaymentRelatedAccountTokens) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentRelatedAccountTokensJSON) RawJSON() string {
	return r.raw
}

// Transaction result
type PaymentResult string

const (
	PaymentResultApproved PaymentResult = "APPROVED"
	PaymentResultDeclined PaymentResult = "DECLINED"
)

func (r PaymentResult) IsKnown() bool {
	switch r {
	case PaymentResultApproved, PaymentResultDeclined:
		return true
	}
	return false
}

// Transaction source
type PaymentSource string

const (
	PaymentSourceLithic   PaymentSource = "LITHIC"
	PaymentSourceExternal PaymentSource = "EXTERNAL"
	PaymentSourceCustomer PaymentSource = "CUSTOMER"
)

func (r PaymentSource) IsKnown() bool {
	switch r {
	case PaymentSourceLithic, PaymentSourceExternal, PaymentSourceCustomer:
		return true
	}
	return false
}

// The status of the transaction
type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "PENDING"
	PaymentStatusSettled  PaymentStatus = "SETTLED"
	PaymentStatusDeclined PaymentStatus = "DECLINED"
	PaymentStatusReversed PaymentStatus = "REVERSED"
	PaymentStatusCanceled PaymentStatus = "CANCELED"
	PaymentStatusReturned PaymentStatus = "RETURNED"
)

func (r PaymentStatus) IsKnown() bool {
	switch r {
	case PaymentStatusPending, PaymentStatusSettled, PaymentStatusDeclined, PaymentStatusReversed, PaymentStatusCanceled, PaymentStatusReturned:
		return true
	}
	return false
}

type PaymentType string

const (
	PaymentTypeOriginationCredit          PaymentType = "ORIGINATION_CREDIT"
	PaymentTypeOriginationDebit           PaymentType = "ORIGINATION_DEBIT"
	PaymentTypeReceiptCredit              PaymentType = "RECEIPT_CREDIT"
	PaymentTypeReceiptDebit               PaymentType = "RECEIPT_DEBIT"
	PaymentTypeWireInboundPayment         PaymentType = "WIRE_INBOUND_PAYMENT"
	PaymentTypeWireInboundAdmin           PaymentType = "WIRE_INBOUND_ADMIN"
	PaymentTypeWireOutboundPayment        PaymentType = "WIRE_OUTBOUND_PAYMENT"
	PaymentTypeWireOutboundAdmin          PaymentType = "WIRE_OUTBOUND_ADMIN"
	PaymentTypeWireInboundDrawdownRequest PaymentType = "WIRE_INBOUND_DRAWDOWN_REQUEST"
	PaymentTypeStablecoinInbound          PaymentType = "STABLECOIN_INBOUND"
	PaymentTypeStablecoinOutbound         PaymentType = "STABLECOIN_OUTBOUND"
)

func (r PaymentType) IsKnown() bool {
	switch r {
	case PaymentTypeOriginationCredit, PaymentTypeOriginationDebit, PaymentTypeReceiptCredit, PaymentTypeReceiptDebit, PaymentTypeWireInboundPayment, PaymentTypeWireInboundAdmin, PaymentTypeWireOutboundPayment, PaymentTypeWireOutboundAdmin, PaymentTypeWireInboundDrawdownRequest, PaymentTypeStablecoinInbound, PaymentTypeStablecoinOutbound:
		return true
	}
	return false
}

// Payment transaction
type PaymentNewResponse struct {
	// Balance
	Balance Balance                `json:"balance"`
	JSON    paymentNewResponseJSON `json:"-"`
	Payment
}

// paymentNewResponseJSON contains the JSON metadata for the struct
// [PaymentNewResponse]
type paymentNewResponseJSON struct {
	Balance     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentNewResponseJSON) RawJSON() string {
	return r.raw
}

// Payment transaction
type PaymentNewStablecoinResponse struct {
	// Balance
	Balance Balance                          `json:"balance"`
	JSON    paymentNewStablecoinResponseJSON `json:"-"`
	Payment
}

// paymentNewStablecoinResponseJSON contains the JSON metadata for the struct
// [PaymentNewStablecoinResponse]
type paymentNewStablecoinResponseJSON struct {
	Balance     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentNewStablecoinResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentNewStablecoinResponseJSON) RawJSON() string {
	return r.raw
}

// Payment transaction
type PaymentRetryResponse struct {
	// Balance
	Balance Balance                  `json:"balance"`
	JSON    paymentRetryResponseJSON `json:"-"`
	Payment
}

// paymentRetryResponseJSON contains the JSON metadata for the struct
// [PaymentRetryResponse]
type paymentRetryResponseJSON struct {
	Balance     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *PaymentRetryResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentRetryResponseJSON) RawJSON() string {
	return r.raw
}

type PaymentSimulateActionResponse struct {
	// Debugging Request Id
	DebuggingRequestID string `json:"debugging_request_id" api:"required" format:"uuid"`
	// Request Result
	Result PaymentSimulateActionResponseResult `json:"result" api:"required"`
	// Transaction Event Token
	TransactionEventToken string                            `json:"transaction_event_token" api:"required" format:"uuid"`
	JSON                  paymentSimulateActionResponseJSON `json:"-"`
}

// paymentSimulateActionResponseJSON contains the JSON metadata for the struct
// [PaymentSimulateActionResponse]
type paymentSimulateActionResponseJSON struct {
	DebuggingRequestID    apijson.Field
	Result                apijson.Field
	TransactionEventToken apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *PaymentSimulateActionResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentSimulateActionResponseJSON) RawJSON() string {
	return r.raw
}

// Request Result
type PaymentSimulateActionResponseResult string

const (
	PaymentSimulateActionResponseResultApproved PaymentSimulateActionResponseResult = "APPROVED"
	PaymentSimulateActionResponseResultDeclined PaymentSimulateActionResponseResult = "DECLINED"
)

func (r PaymentSimulateActionResponseResult) IsKnown() bool {
	switch r {
	case PaymentSimulateActionResponseResultApproved, PaymentSimulateActionResponseResultDeclined:
		return true
	}
	return false
}

type PaymentSimulateReceiptResponse struct {
	// Debugging Request Id
	DebuggingRequestID string `json:"debugging_request_id" api:"required" format:"uuid"`
	// Request Result
	Result PaymentSimulateReceiptResponseResult `json:"result" api:"required"`
	// Transaction Event Token
	TransactionEventToken string                             `json:"transaction_event_token" api:"required" format:"uuid"`
	JSON                  paymentSimulateReceiptResponseJSON `json:"-"`
}

// paymentSimulateReceiptResponseJSON contains the JSON metadata for the struct
// [PaymentSimulateReceiptResponse]
type paymentSimulateReceiptResponseJSON struct {
	DebuggingRequestID    apijson.Field
	Result                apijson.Field
	TransactionEventToken apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *PaymentSimulateReceiptResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentSimulateReceiptResponseJSON) RawJSON() string {
	return r.raw
}

// Request Result
type PaymentSimulateReceiptResponseResult string

const (
	PaymentSimulateReceiptResponseResultApproved PaymentSimulateReceiptResponseResult = "APPROVED"
	PaymentSimulateReceiptResponseResultDeclined PaymentSimulateReceiptResponseResult = "DECLINED"
)

func (r PaymentSimulateReceiptResponseResult) IsKnown() bool {
	switch r {
	case PaymentSimulateReceiptResponseResultApproved, PaymentSimulateReceiptResponseResultDeclined:
		return true
	}
	return false
}

type PaymentSimulateReleaseResponse struct {
	// Debugging Request Id
	DebuggingRequestID string `json:"debugging_request_id" api:"required" format:"uuid"`
	// Request Result
	Result PaymentSimulateReleaseResponseResult `json:"result" api:"required"`
	// Transaction Event Token
	TransactionEventToken string                             `json:"transaction_event_token" api:"required" format:"uuid"`
	JSON                  paymentSimulateReleaseResponseJSON `json:"-"`
}

// paymentSimulateReleaseResponseJSON contains the JSON metadata for the struct
// [PaymentSimulateReleaseResponse]
type paymentSimulateReleaseResponseJSON struct {
	DebuggingRequestID    apijson.Field
	Result                apijson.Field
	TransactionEventToken apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *PaymentSimulateReleaseResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentSimulateReleaseResponseJSON) RawJSON() string {
	return r.raw
}

// Request Result
type PaymentSimulateReleaseResponseResult string

const (
	PaymentSimulateReleaseResponseResultApproved PaymentSimulateReleaseResponseResult = "APPROVED"
	PaymentSimulateReleaseResponseResultDeclined PaymentSimulateReleaseResponseResult = "DECLINED"
)

func (r PaymentSimulateReleaseResponseResult) IsKnown() bool {
	switch r {
	case PaymentSimulateReleaseResponseResultApproved, PaymentSimulateReleaseResponseResultDeclined:
		return true
	}
	return false
}

type PaymentSimulateReturnResponse struct {
	// Debugging Request Id
	DebuggingRequestID string `json:"debugging_request_id" api:"required" format:"uuid"`
	// Request Result
	Result PaymentSimulateReturnResponseResult `json:"result" api:"required"`
	// Transaction Event Token
	TransactionEventToken string                            `json:"transaction_event_token" api:"required" format:"uuid"`
	JSON                  paymentSimulateReturnResponseJSON `json:"-"`
}

// paymentSimulateReturnResponseJSON contains the JSON metadata for the struct
// [PaymentSimulateReturnResponse]
type paymentSimulateReturnResponseJSON struct {
	DebuggingRequestID    apijson.Field
	Result                apijson.Field
	TransactionEventToken apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *PaymentSimulateReturnResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r paymentSimulateReturnResponseJSON) RawJSON() string {
	return r.raw
}

// Request Result
type PaymentSimulateReturnResponseResult string

const (
	PaymentSimulateReturnResponseResultApproved PaymentSimulateReturnResponseResult = "APPROVED"
	PaymentSimulateReturnResponseResultDeclined PaymentSimulateReturnResponseResult = "DECLINED"
)

func (r PaymentSimulateReturnResponseResult) IsKnown() bool {
	switch r {
	case PaymentSimulateReturnResponseResultApproved, PaymentSimulateReturnResponseResultDeclined:
		return true
	}
	return false
}

type PaymentNewParams struct {
	Amount                   param.Field[int64]                            `json:"amount" api:"required"`
	ExternalBankAccountToken param.Field[string]                           `json:"external_bank_account_token" api:"required" format:"uuid"`
	FinancialAccountToken    param.Field[string]                           `json:"financial_account_token" api:"required" format:"uuid"`
	Method                   param.Field[PaymentNewParamsMethod]           `json:"method" api:"required"`
	MethodAttributes         param.Field[PaymentNewParamsMethodAttributes] `json:"method_attributes" api:"required"`
	Type                     param.Field[PaymentNewParamsType]             `json:"type" api:"required"`
	// Customer-provided token that will serve as an idempotency token. This token will
	// become the transaction token.
	Token param.Field[string] `json:"token" format:"uuid"`
	// Optional hold to settle when this payment is initiated.
	Hold          param.Field[PaymentNewParamsHold] `json:"hold"`
	Memo          param.Field[string]               `json:"memo"`
	UserDefinedID param.Field[string]               `json:"user_defined_id"`
}

func (r PaymentNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PaymentNewParamsMethod string

const (
	PaymentNewParamsMethodACHNextDay PaymentNewParamsMethod = "ACH_NEXT_DAY"
	PaymentNewParamsMethodACHSameDay PaymentNewParamsMethod = "ACH_SAME_DAY"
)

func (r PaymentNewParamsMethod) IsKnown() bool {
	switch r {
	case PaymentNewParamsMethodACHNextDay, PaymentNewParamsMethodACHSameDay:
		return true
	}
	return false
}

type PaymentNewParamsMethodAttributes struct {
	SecCode param.Field[PaymentNewParamsMethodAttributesSecCode] `json:"sec_code" api:"required"`
	// Number of days to hold the ACH payment
	ACHHoldPeriod param.Field[int64]  `json:"ach_hold_period"`
	Addenda       param.Field[string] `json:"addenda"`
	// Value to override the configured company name with. Can only be used if allowed
	// to override
	OverrideCompanyName param.Field[string] `json:"override_company_name"`
}

func (r PaymentNewParamsMethodAttributes) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PaymentNewParamsMethodAttributesSecCode string

const (
	PaymentNewParamsMethodAttributesSecCodeCcd PaymentNewParamsMethodAttributesSecCode = "CCD"
	PaymentNewParamsMethodAttributesSecCodePpd PaymentNewParamsMethodAttributesSecCode = "PPD"
	PaymentNewParamsMethodAttributesSecCodeWeb PaymentNewParamsMethodAttributesSecCode = "WEB"
)

func (r PaymentNewParamsMethodAttributesSecCode) IsKnown() bool {
	switch r {
	case PaymentNewParamsMethodAttributesSecCodeCcd, PaymentNewParamsMethodAttributesSecCodePpd, PaymentNewParamsMethodAttributesSecCodeWeb:
		return true
	}
	return false
}

type PaymentNewParamsType string

const (
	PaymentNewParamsTypeCollection PaymentNewParamsType = "COLLECTION"
	PaymentNewParamsTypePayment    PaymentNewParamsType = "PAYMENT"
)

func (r PaymentNewParamsType) IsKnown() bool {
	switch r {
	case PaymentNewParamsTypeCollection, PaymentNewParamsTypePayment:
		return true
	}
	return false
}

// Optional hold to settle when this payment is initiated.
type PaymentNewParamsHold struct {
	// Token of the hold to settle when this payment is initiated.
	Token param.Field[string] `json:"token" api:"required" format:"uuid"`
}

func (r PaymentNewParamsHold) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PaymentListParams struct {
	AccountToken param.Field[string] `query:"account_token" format:"uuid"`
	// Date string in RFC 3339 format. Only entries created on or after the specified
	// time will be included. UTC time zone.
	Begin                param.Field[time.Time]                 `query:"begin" format:"date-time"`
	BusinessAccountToken param.Field[string]                    `query:"business_account_token" format:"uuid"`
	Category             param.Field[PaymentListParamsCategory] `query:"category"`
	// Date string in RFC 3339 format. Only entries created before the specified time
	// will be included. UTC time zone.
	End param.Field[time.Time] `query:"end" format:"date-time"`
	// A cursor representing an item's token before which a page of results should end.
	// Used to retrieve the previous page of results before this item.
	EndingBefore          param.Field[string] `query:"ending_before"`
	FinancialAccountToken param.Field[string] `query:"financial_account_token" format:"uuid"`
	// Page size (for pagination).
	PageSize param.Field[int64]                   `query:"page_size"`
	Result   param.Field[PaymentListParamsResult] `query:"result"`
	// A cursor representing an item's token after which a page of results should
	// begin. Used to retrieve the next page of results after this item.
	StartingAfter param.Field[string]                  `query:"starting_after"`
	Status        param.Field[PaymentListParamsStatus] `query:"status"`
}

// URLQuery serializes [PaymentListParams]'s query parameters as `url.Values`.
func (r PaymentListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type PaymentListParamsCategory string

const (
	PaymentListParamsCategoryACH        PaymentListParamsCategory = "ACH"
	PaymentListParamsCategoryStablecoin PaymentListParamsCategory = "STABLECOIN"
)

func (r PaymentListParamsCategory) IsKnown() bool {
	switch r {
	case PaymentListParamsCategoryACH, PaymentListParamsCategoryStablecoin:
		return true
	}
	return false
}

type PaymentListParamsResult string

const (
	PaymentListParamsResultApproved PaymentListParamsResult = "APPROVED"
	PaymentListParamsResultDeclined PaymentListParamsResult = "DECLINED"
)

func (r PaymentListParamsResult) IsKnown() bool {
	switch r {
	case PaymentListParamsResultApproved, PaymentListParamsResultDeclined:
		return true
	}
	return false
}

type PaymentListParamsStatus string

const (
	PaymentListParamsStatusDeclined PaymentListParamsStatus = "DECLINED"
	PaymentListParamsStatusPending  PaymentListParamsStatus = "PENDING"
	PaymentListParamsStatusReturned PaymentListParamsStatus = "RETURNED"
	PaymentListParamsStatusReversed PaymentListParamsStatus = "REVERSED"
	PaymentListParamsStatusSettled  PaymentListParamsStatus = "SETTLED"
)

func (r PaymentListParamsStatus) IsKnown() bool {
	switch r {
	case PaymentListParamsStatusDeclined, PaymentListParamsStatusPending, PaymentListParamsStatusReturned, PaymentListParamsStatusReversed, PaymentListParamsStatusSettled:
		return true
	}
	return false
}

type PaymentNewStablecoinParams struct {
	// Payout amount in cents
	Amount param.Field[int64] `json:"amount" api:"required"`
	// Token of the blockchain recipient to send the payout to. The recipient must be
	// in the `ENABLED` verification state
	BlockchainRecipientToken param.Field[string] `json:"blockchain_recipient_token" api:"required" format:"uuid"`
	// Token of the financial account the payout is funded from
	FinancialAccountToken param.Field[string] `json:"financial_account_token" api:"required" format:"uuid"`
	// Direction of the payment. Stablecoin supports payouts only
	Type param.Field[PaymentNewStablecoinParamsType] `json:"type" api:"required"`
	// Customer-provided token that will serve as an idempotency token. This token will
	// become the transaction token
	Token param.Field[string] `json:"token" format:"uuid"`
	// Optional hold to settle when this payout is initiated
	Hold param.Field[PaymentNewStablecoinParamsHold] `json:"hold"`
	// Memo recorded on the payout. Defaults to `Stablecoin payout on <chain>` when
	// omitted
	Memo param.Field[string] `json:"memo"`
}

func (r PaymentNewStablecoinParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Direction of the payment. Stablecoin supports payouts only
type PaymentNewStablecoinParamsType string

const (
	PaymentNewStablecoinParamsTypePayment PaymentNewStablecoinParamsType = "PAYMENT"
)

func (r PaymentNewStablecoinParamsType) IsKnown() bool {
	switch r {
	case PaymentNewStablecoinParamsTypePayment:
		return true
	}
	return false
}

// Optional hold to settle when this payout is initiated
type PaymentNewStablecoinParamsHold struct {
	// Token of the hold to settle when this payout is initiated
	Token param.Field[string] `json:"token" api:"required" format:"uuid"`
}

func (r PaymentNewStablecoinParamsHold) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PaymentRetryParams struct {
	// Settlement speed to retry the payment at. Defaults to the original payment's
	// method. An `ACH_SAME_DAY` retry is rejected if the payment is for $1,000,000.00
	// or more, or if it is submitted after the same day ACH cutoff
	Method param.Field[PaymentRetryParamsMethod] `json:"method"`
}

func (r PaymentRetryParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Settlement speed to retry the payment at. Defaults to the original payment's
// method. An `ACH_SAME_DAY` retry is rejected if the payment is for $1,000,000.00
// or more, or if it is submitted after the same day ACH cutoff
type PaymentRetryParamsMethod string

const (
	PaymentRetryParamsMethodACHNextDay PaymentRetryParamsMethod = "ACH_NEXT_DAY"
	PaymentRetryParamsMethodACHSameDay PaymentRetryParamsMethod = "ACH_SAME_DAY"
)

func (r PaymentRetryParamsMethod) IsKnown() bool {
	switch r {
	case PaymentRetryParamsMethodACHNextDay, PaymentRetryParamsMethodACHSameDay:
		return true
	}
	return false
}

type PaymentReturnParams struct {
	// Globally unique identifier for the financial account
	FinancialAccountToken param.Field[string] `json:"financial_account_token" api:"required" format:"uuid"`
	// ACH return reason code indicating the reason for returning the payment.
	// Supported codes include R01-R53 and R80-R85. For a complete list of return codes
	// and their meanings, see
	// [ACH Return Reasons](https://docs.lithic.com/docs/ach-overview#ach-return-reasons)
	ReturnReasonCode param.Field[string] `json:"return_reason_code" api:"required"`
	// Optional additional information about the return. Limited to 44 characters
	Addenda param.Field[string] `json:"addenda"`
	// Date of death in YYYY-MM-DD format. Required when using return codes **R14**
	// (representative payee deceased) or **R15** (beneficiary or account holder
	// deceased)
	DateOfDeath param.Field[time.Time] `json:"date_of_death" format:"date"`
	// Optional memo for the return. Limited to 10 characters
	Memo param.Field[string] `json:"memo"`
}

func (r PaymentReturnParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PaymentSimulateActionParams struct {
	// Event Type
	EventType param.Field[PaymentSimulateActionParamsEventType] `json:"event_type" api:"required"`
	// Date of Death for ACH Return
	DateOfDeath param.Field[time.Time] `json:"date_of_death" format:"date"`
	// Decline reason
	DeclineReason param.Field[PaymentSimulateActionParamsDeclineReason] `json:"decline_reason"`
	// Return Addenda
	ReturnAddenda param.Field[string] `json:"return_addenda"`
	// Return Reason Code
	ReturnReasonCode param.Field[string] `json:"return_reason_code"`
}

func (r PaymentSimulateActionParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Event Type
type PaymentSimulateActionParamsEventType string

const (
	PaymentSimulateActionParamsEventTypeACHOriginationReviewed  PaymentSimulateActionParamsEventType = "ACH_ORIGINATION_REVIEWED"
	PaymentSimulateActionParamsEventTypeACHOriginationSubmitted PaymentSimulateActionParamsEventType = "ACH_ORIGINATION_SUBMITTED"
	PaymentSimulateActionParamsEventTypeACHOriginationReleased  PaymentSimulateActionParamsEventType = "ACH_ORIGINATION_RELEASED"
	PaymentSimulateActionParamsEventTypeACHOriginationProcessed PaymentSimulateActionParamsEventType = "ACH_ORIGINATION_PROCESSED"
	PaymentSimulateActionParamsEventTypeACHOriginationSettled   PaymentSimulateActionParamsEventType = "ACH_ORIGINATION_SETTLED"
	PaymentSimulateActionParamsEventTypeACHReceiptSettled       PaymentSimulateActionParamsEventType = "ACH_RECEIPT_SETTLED"
	PaymentSimulateActionParamsEventTypeACHReceiptReleased      PaymentSimulateActionParamsEventType = "ACH_RECEIPT_RELEASED"
	PaymentSimulateActionParamsEventTypeACHReceiptReleasedEarly PaymentSimulateActionParamsEventType = "ACH_RECEIPT_RELEASED_EARLY"
	PaymentSimulateActionParamsEventTypeACHReturnInitiated      PaymentSimulateActionParamsEventType = "ACH_RETURN_INITIATED"
	PaymentSimulateActionParamsEventTypeACHReturnProcessed      PaymentSimulateActionParamsEventType = "ACH_RETURN_PROCESSED"
	PaymentSimulateActionParamsEventTypeACHReturnSettled        PaymentSimulateActionParamsEventType = "ACH_RETURN_SETTLED"
	PaymentSimulateActionParamsEventTypeStablecoinReviewed      PaymentSimulateActionParamsEventType = "STABLECOIN_REVIEWED"
)

func (r PaymentSimulateActionParamsEventType) IsKnown() bool {
	switch r {
	case PaymentSimulateActionParamsEventTypeACHOriginationReviewed, PaymentSimulateActionParamsEventTypeACHOriginationSubmitted, PaymentSimulateActionParamsEventTypeACHOriginationReleased, PaymentSimulateActionParamsEventTypeACHOriginationProcessed, PaymentSimulateActionParamsEventTypeACHOriginationSettled, PaymentSimulateActionParamsEventTypeACHReceiptSettled, PaymentSimulateActionParamsEventTypeACHReceiptReleased, PaymentSimulateActionParamsEventTypeACHReceiptReleasedEarly, PaymentSimulateActionParamsEventTypeACHReturnInitiated, PaymentSimulateActionParamsEventTypeACHReturnProcessed, PaymentSimulateActionParamsEventTypeACHReturnSettled, PaymentSimulateActionParamsEventTypeStablecoinReviewed:
		return true
	}
	return false
}

// Decline reason
type PaymentSimulateActionParamsDeclineReason string

const (
	PaymentSimulateActionParamsDeclineReasonProgramTransactionLimitExceeded PaymentSimulateActionParamsDeclineReason = "PROGRAM_TRANSACTION_LIMIT_EXCEEDED"
	PaymentSimulateActionParamsDeclineReasonProgramDailyLimitExceeded       PaymentSimulateActionParamsDeclineReason = "PROGRAM_DAILY_LIMIT_EXCEEDED"
	PaymentSimulateActionParamsDeclineReasonProgramMonthlyLimitExceeded     PaymentSimulateActionParamsDeclineReason = "PROGRAM_MONTHLY_LIMIT_EXCEEDED"
)

func (r PaymentSimulateActionParamsDeclineReason) IsKnown() bool {
	switch r {
	case PaymentSimulateActionParamsDeclineReasonProgramTransactionLimitExceeded, PaymentSimulateActionParamsDeclineReasonProgramDailyLimitExceeded, PaymentSimulateActionParamsDeclineReasonProgramMonthlyLimitExceeded:
		return true
	}
	return false
}

type PaymentSimulateReceiptParams struct {
	// Customer-generated payment token used to uniquely identify the simulated payment
	Token param.Field[string] `json:"token" api:"required" format:"uuid"`
	// Amount
	Amount param.Field[int64] `json:"amount" api:"required"`
	// Financial Account Token
	FinancialAccountToken param.Field[string] `json:"financial_account_token" api:"required" format:"uuid"`
	// Receipt Type
	ReceiptType param.Field[PaymentSimulateReceiptParamsReceiptType] `json:"receipt_type" api:"required"`
	// Memo
	Memo param.Field[string] `json:"memo"`
}

func (r PaymentSimulateReceiptParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Receipt Type
type PaymentSimulateReceiptParamsReceiptType string

const (
	PaymentSimulateReceiptParamsReceiptTypeReceiptCredit PaymentSimulateReceiptParamsReceiptType = "RECEIPT_CREDIT"
	PaymentSimulateReceiptParamsReceiptTypeReceiptDebit  PaymentSimulateReceiptParamsReceiptType = "RECEIPT_DEBIT"
)

func (r PaymentSimulateReceiptParamsReceiptType) IsKnown() bool {
	switch r {
	case PaymentSimulateReceiptParamsReceiptTypeReceiptCredit, PaymentSimulateReceiptParamsReceiptTypeReceiptDebit:
		return true
	}
	return false
}

type PaymentSimulateReleaseParams struct {
	// Payment Token
	PaymentToken param.Field[string] `json:"payment_token" api:"required" format:"uuid"`
}

func (r PaymentSimulateReleaseParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type PaymentSimulateReturnParams struct {
	// Payment Token
	PaymentToken param.Field[string] `json:"payment_token" api:"required" format:"uuid"`
	// Return Reason Code
	ReturnReasonCode param.Field[string] `json:"return_reason_code"`
}

func (r PaymentSimulateReturnParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
