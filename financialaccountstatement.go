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
)

// FinancialAccountStatementService contains methods and other services that help
// with interacting with the lithic API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewFinancialAccountStatementService] method instead.
type FinancialAccountStatementService struct {
	Options   []option.RequestOption
	LineItems *FinancialAccountStatementLineItemService
}

// NewFinancialAccountStatementService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewFinancialAccountStatementService(opts ...option.RequestOption) (r *FinancialAccountStatementService) {
	r = &FinancialAccountStatementService{}
	r.Options = opts
	r.LineItems = NewFinancialAccountStatementLineItemService(opts...)
	return
}

// Get a specific statement for a given financial account.
func (r *FinancialAccountStatementService) Get(ctx context.Context, financialAccountToken string, statementToken string, opts ...option.RequestOption) (res *Statement, err error) {
	opts = slices.Concat(r.Options, opts)
	if financialAccountToken == "" {
		err = errors.New("missing required financial_account_token parameter")
		return nil, err
	}
	if statementToken == "" {
		err = errors.New("missing required statement_token parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/financial_accounts/%s/statements/%s", financialAccountToken, statementToken)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List the statements for a given financial account.
func (r *FinancialAccountStatementService) List(ctx context.Context, financialAccountToken string, query FinancialAccountStatementListParams, opts ...option.RequestOption) (res *pagination.CursorPage[Statement], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if financialAccountToken == "" {
		err = errors.New("missing required financial_account_token parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/financial_accounts/%s/statements", financialAccountToken)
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

// List the statements for a given financial account.
func (r *FinancialAccountStatementService) ListAutoPaging(ctx context.Context, financialAccountToken string, query FinancialAccountStatementListParams, opts ...option.RequestOption) *pagination.CursorPageAutoPager[Statement] {
	return pagination.NewCursorPageAutoPager(r.List(ctx, financialAccountToken, query, opts...))
}

type Statement struct {
	// Globally unique identifier for a statement
	Token           string                   `json:"token" api:"required"`
	AccountStanding StatementAccountStanding `json:"account_standing" api:"required"`
	AmountDue       StatementAmountDue       `json:"amount_due" api:"required"`
	// Amount of credit available to spend in cents
	AvailableCredit int64 `json:"available_credit" api:"required"`
	// Timestamp of when the statement was created
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// This is the maximum credit balance extended by the lender in cents
	CreditLimit int64 `json:"credit_limit" api:"required"`
	// Globally unique identifier for a credit product
	CreditProductToken string `json:"credit_product_token" api:"required,nullable"`
	// 3-character alphabetic ISO 4217 code for the currency of the statement
	Currency string `json:"currency" api:"required"`
	// Number of days in the billing cycle
	DaysInBillingCycle int64 `json:"days_in_billing_cycle" api:"required"`
	// Balance at the end of the billing period. For charge cards, this should be the
	// same at the statement amount due in cents
	EndingBalance int64 `json:"ending_balance" api:"required"`
	// Globally unique identifier for a financial account
	FinancialAccountToken string `json:"financial_account_token" api:"required" format:"uuid"`
	// Date when the payment is due
	PaymentDueDate time.Time       `json:"payment_due_date" api:"required,nullable" format:"date"`
	PeriodTotals   StatementTotals `json:"period_totals" api:"required"`
	// Balance at the start of the billing period
	StartingBalance int64 `json:"starting_balance" api:"required"`
	// Date when the billing period ended
	StatementEndDate time.Time `json:"statement_end_date" api:"required" format:"date"`
	// Date when the billing period began
	StatementStartDate time.Time              `json:"statement_start_date" api:"required" format:"date"`
	StatementType      StatementStatementType `json:"statement_type" api:"required"`
	// Timestamp of when the statement was updated
	Updated         time.Time                `json:"updated" api:"required" format:"date-time"`
	YtdTotals       StatementTotals          `json:"ytd_totals" api:"required"`
	InterestDetails StatementInterestDetails `json:"interest_details" api:"nullable"`
	// Date when the next payment is due
	NextPaymentDueDate time.Time `json:"next_payment_due_date" api:"nullable" format:"date"`
	// Date when the next billing period will end
	NextStatementEndDate time.Time `json:"next_statement_end_date" api:"nullable" format:"date"`
	// Details on number and size of payments to pay off balance
	PayoffDetails   StatementPayoffDetails `json:"payoff_details" api:"nullable"`
	StatementTotals StatementTotals        `json:"statement_totals"`
	JSON            statementJSON          `json:"-"`
}

// statementJSON contains the JSON metadata for the struct [Statement]
type statementJSON struct {
	Token                 apijson.Field
	AccountStanding       apijson.Field
	AmountDue             apijson.Field
	AvailableCredit       apijson.Field
	Created               apijson.Field
	CreditLimit           apijson.Field
	CreditProductToken    apijson.Field
	Currency              apijson.Field
	DaysInBillingCycle    apijson.Field
	EndingBalance         apijson.Field
	FinancialAccountToken apijson.Field
	PaymentDueDate        apijson.Field
	PeriodTotals          apijson.Field
	StartingBalance       apijson.Field
	StatementEndDate      apijson.Field
	StatementStartDate    apijson.Field
	StatementType         apijson.Field
	Updated               apijson.Field
	YtdTotals             apijson.Field
	InterestDetails       apijson.Field
	NextPaymentDueDate    apijson.Field
	NextStatementEndDate  apijson.Field
	PayoffDetails         apijson.Field
	StatementTotals       apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *Statement) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r statementJSON) RawJSON() string {
	return r.raw
}

type StatementAccountStanding struct {
	// Number of consecutive full payments made
	ConsecutiveFullPaymentsMade int64 `json:"consecutive_full_payments_made" api:"required"`
	// Number of consecutive minimum payments made
	ConsecutiveMinimumPaymentsMade int64 `json:"consecutive_minimum_payments_made" api:"required"`
	// Number of consecutive minimum payments missed
	ConsecutiveMinimumPaymentsMissed int64 `json:"consecutive_minimum_payments_missed" api:"required"`
	// Number of days past due
	DaysPastDue int64 `json:"days_past_due" api:"required"`
	// Information about the financial account state
	FinancialAccountState StatementAccountStandingFinancialAccountState `json:"financial_account_state" api:"required"`
	// Whether the account currently has grace or not
	HasGrace bool `json:"has_grace" api:"required"`
	// Current overall period number
	PeriodNumber int64                               `json:"period_number" api:"required"`
	PeriodState  StatementAccountStandingPeriodState `json:"period_state" api:"required"`
	JSON         statementAccountStandingJSON        `json:"-"`
}

// statementAccountStandingJSON contains the JSON metadata for the struct
// [StatementAccountStanding]
type statementAccountStandingJSON struct {
	ConsecutiveFullPaymentsMade      apijson.Field
	ConsecutiveMinimumPaymentsMade   apijson.Field
	ConsecutiveMinimumPaymentsMissed apijson.Field
	DaysPastDue                      apijson.Field
	FinancialAccountState            apijson.Field
	HasGrace                         apijson.Field
	PeriodNumber                     apijson.Field
	PeriodState                      apijson.Field
	raw                              string
	ExtraFields                      map[string]apijson.Field
}

func (r *StatementAccountStanding) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r statementAccountStandingJSON) RawJSON() string {
	return r.raw
}

// Information about the financial account state
type StatementAccountStandingFinancialAccountState struct {
	// Status of the financial account
	Status StatementAccountStandingFinancialAccountStateStatus `json:"status" api:"required"`
	// Substatus for the financial account
	Substatus StatementAccountStandingFinancialAccountStateSubstatus `json:"substatus" api:"nullable"`
	JSON      statementAccountStandingFinancialAccountStateJSON      `json:"-"`
}

// statementAccountStandingFinancialAccountStateJSON contains the JSON metadata for
// the struct [StatementAccountStandingFinancialAccountState]
type statementAccountStandingFinancialAccountStateJSON struct {
	Status      apijson.Field
	Substatus   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StatementAccountStandingFinancialAccountState) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r statementAccountStandingFinancialAccountStateJSON) RawJSON() string {
	return r.raw
}

// Status of the financial account
type StatementAccountStandingFinancialAccountStateStatus string

const (
	StatementAccountStandingFinancialAccountStateStatusOpen      StatementAccountStandingFinancialAccountStateStatus = "OPEN"
	StatementAccountStandingFinancialAccountStateStatusClosed    StatementAccountStandingFinancialAccountStateStatus = "CLOSED"
	StatementAccountStandingFinancialAccountStateStatusSuspended StatementAccountStandingFinancialAccountStateStatus = "SUSPENDED"
	StatementAccountStandingFinancialAccountStateStatusPending   StatementAccountStandingFinancialAccountStateStatus = "PENDING"
)

func (r StatementAccountStandingFinancialAccountStateStatus) IsKnown() bool {
	switch r {
	case StatementAccountStandingFinancialAccountStateStatusOpen, StatementAccountStandingFinancialAccountStateStatusClosed, StatementAccountStandingFinancialAccountStateStatusSuspended, StatementAccountStandingFinancialAccountStateStatusPending:
		return true
	}
	return false
}

// Substatus for the financial account
type StatementAccountStandingFinancialAccountStateSubstatus string

const (
	StatementAccountStandingFinancialAccountStateSubstatusChargedOffDelinquent  StatementAccountStandingFinancialAccountStateSubstatus = "CHARGED_OFF_DELINQUENT"
	StatementAccountStandingFinancialAccountStateSubstatusChargedOffFraud       StatementAccountStandingFinancialAccountStateSubstatus = "CHARGED_OFF_FRAUD"
	StatementAccountStandingFinancialAccountStateSubstatusEndUserRequest        StatementAccountStandingFinancialAccountStateSubstatus = "END_USER_REQUEST"
	StatementAccountStandingFinancialAccountStateSubstatusBankRequest           StatementAccountStandingFinancialAccountStateSubstatus = "BANK_REQUEST"
	StatementAccountStandingFinancialAccountStateSubstatusDelinquent            StatementAccountStandingFinancialAccountStateSubstatus = "DELINQUENT"
	StatementAccountStandingFinancialAccountStateSubstatusInterestAndFeesPaused StatementAccountStandingFinancialAccountStateSubstatus = "INTEREST_AND_FEES_PAUSED"
)

func (r StatementAccountStandingFinancialAccountStateSubstatus) IsKnown() bool {
	switch r {
	case StatementAccountStandingFinancialAccountStateSubstatusChargedOffDelinquent, StatementAccountStandingFinancialAccountStateSubstatusChargedOffFraud, StatementAccountStandingFinancialAccountStateSubstatusEndUserRequest, StatementAccountStandingFinancialAccountStateSubstatusBankRequest, StatementAccountStandingFinancialAccountStateSubstatusDelinquent, StatementAccountStandingFinancialAccountStateSubstatusInterestAndFeesPaused:
		return true
	}
	return false
}

type StatementAccountStandingPeriodState string

const (
	StatementAccountStandingPeriodStateStandard StatementAccountStandingPeriodState = "STANDARD"
	StatementAccountStandingPeriodStatePromo    StatementAccountStandingPeriodState = "PROMO"
	StatementAccountStandingPeriodStatePenalty  StatementAccountStandingPeriodState = "PENALTY"
)

func (r StatementAccountStandingPeriodState) IsKnown() bool {
	switch r {
	case StatementAccountStandingPeriodStateStandard, StatementAccountStandingPeriodStatePromo, StatementAccountStandingPeriodStatePenalty:
		return true
	}
	return false
}

type StatementAmountDue struct {
	// Payment due at the end of the billing period in cents, excluding any past due
	// amount. A positive amount indicates something is owed. A negative amount
	// indicates a net credit. The minimum payment for the statement is the sum of
	// `amount` and `past_due`. If auto-collections are enabled, this sum is the amount
	// that will be requested on the payment due date
	Amount int64 `json:"amount" api:"required"`
	// Amount past due for statement in cents
	PastDue int64                  `json:"past_due" api:"required"`
	JSON    statementAmountDueJSON `json:"-"`
}

// statementAmountDueJSON contains the JSON metadata for the struct
// [StatementAmountDue]
type statementAmountDueJSON struct {
	Amount      apijson.Field
	PastDue     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *StatementAmountDue) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r statementAmountDueJSON) RawJSON() string {
	return r.raw
}

type StatementStatementType string

const (
	StatementStatementTypeInitial   StatementStatementType = "INITIAL"
	StatementStatementTypePeriodEnd StatementStatementType = "PERIOD_END"
	StatementStatementTypeFinal     StatementStatementType = "FINAL"
)

func (r StatementStatementType) IsKnown() bool {
	switch r {
	case StatementStatementTypeInitial, StatementStatementTypePeriodEnd, StatementStatementTypeFinal:
		return true
	}
	return false
}

type StatementInterestDetails struct {
	ActualInterestCharged     int64                                             `json:"actual_interest_charged" api:"required,nullable"`
	DailyBalanceAmounts       CategoryDetails                                   `json:"daily_balance_amounts" api:"required"`
	EffectiveApr              CategoryDetails                                   `json:"effective_apr" api:"required"`
	InterestCalculationMethod StatementInterestDetailsInterestCalculationMethod `json:"interest_calculation_method" api:"required"`
	InterestForPeriod         CategoryDetails                                   `json:"interest_for_period" api:"required"`
	PrimeRate                 string                                            `json:"prime_rate" api:"required,nullable"`
	MinimumInterestCharged    int64                                             `json:"minimum_interest_charged" api:"nullable"`
	JSON                      statementInterestDetailsJSON                      `json:"-"`
}

// statementInterestDetailsJSON contains the JSON metadata for the struct
// [StatementInterestDetails]
type statementInterestDetailsJSON struct {
	ActualInterestCharged     apijson.Field
	DailyBalanceAmounts       apijson.Field
	EffectiveApr              apijson.Field
	InterestCalculationMethod apijson.Field
	InterestForPeriod         apijson.Field
	PrimeRate                 apijson.Field
	MinimumInterestCharged    apijson.Field
	raw                       string
	ExtraFields               map[string]apijson.Field
}

func (r *StatementInterestDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r statementInterestDetailsJSON) RawJSON() string {
	return r.raw
}

type StatementInterestDetailsInterestCalculationMethod string

const (
	StatementInterestDetailsInterestCalculationMethodDaily        StatementInterestDetailsInterestCalculationMethod = "DAILY"
	StatementInterestDetailsInterestCalculationMethodAverageDaily StatementInterestDetailsInterestCalculationMethod = "AVERAGE_DAILY"
)

func (r StatementInterestDetailsInterestCalculationMethod) IsKnown() bool {
	switch r {
	case StatementInterestDetailsInterestCalculationMethodDaily, StatementInterestDetailsInterestCalculationMethodAverageDaily:
		return true
	}
	return false
}

// Details on number and size of payments to pay off balance
type StatementPayoffDetails struct {
	// The number of months it would take to pay off the balance in full by only paying
	// the minimum payment. "NA" will signal negative or zero amortization
	MinimumPaymentMonths string `json:"minimum_payment_months" api:"required"`
	// The sum of all interest and principal paid, in cents, when only paying minimum
	// monthly payment. "NA" will signal negative or zero amortization
	MinimumPaymentTotal string `json:"minimum_payment_total" api:"required"`
	// Number of months to full pay off
	PayoffPeriodLengthMonths int64 `json:"payoff_period_length_months" api:"required,nullable"`
	// The amount needed to be paid, in cents, each month in order to pay off current
	// balance in the payoff period
	PayoffPeriodMonthlyPaymentAmount int64 `json:"payoff_period_monthly_payment_amount" api:"required,nullable"`
	// The sum of all interest and principal paid, in cents, when paying off in the
	// payoff period
	PayoffPeriodPaymentTotal int64                      `json:"payoff_period_payment_total" api:"required,nullable"`
	JSON                     statementPayoffDetailsJSON `json:"-"`
}

// statementPayoffDetailsJSON contains the JSON metadata for the struct
// [StatementPayoffDetails]
type statementPayoffDetailsJSON struct {
	MinimumPaymentMonths             apijson.Field
	MinimumPaymentTotal              apijson.Field
	PayoffPeriodLengthMonths         apijson.Field
	PayoffPeriodMonthlyPaymentAmount apijson.Field
	PayoffPeriodPaymentTotal         apijson.Field
	raw                              string
	ExtraFields                      map[string]apijson.Field
}

func (r *StatementPayoffDetails) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r statementPayoffDetailsJSON) RawJSON() string {
	return r.raw
}

type Statements struct {
	Data    []Statement    `json:"data" api:"required"`
	HasMore bool           `json:"has_more" api:"required"`
	JSON    statementsJSON `json:"-"`
}

// statementsJSON contains the JSON metadata for the struct [Statements]
type statementsJSON struct {
	Data        apijson.Field
	HasMore     apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *Statements) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r statementsJSON) RawJSON() string {
	return r.raw
}

type FinancialAccountStatementListParams struct {
	// Date string in RFC 3339 format. Only entries created on or after the specified
	// date will be included.
	Begin param.Field[time.Time] `query:"begin" format:"date"`
	// Date string in RFC 3339 format. Only entries created before the specified date
	// will be included.
	End param.Field[time.Time] `query:"end" format:"date"`
	// A cursor representing an item's token before which a page of results should end.
	// Used to retrieve the previous page of results before this item.
	EndingBefore param.Field[string] `query:"ending_before"`
	// Whether to include the initial statement. It is not included by default.
	IncludeInitialStatements param.Field[bool] `query:"include_initial_statements"`
	// Page size (for pagination).
	PageSize param.Field[int64] `query:"page_size"`
	// A cursor representing an item's token after which a page of results should
	// begin. Used to retrieve the next page of results after this item.
	StartingAfter param.Field[string] `query:"starting_after"`
}

// URLQuery serializes [FinancialAccountStatementListParams]'s query parameters as
// `url.Values`.
func (r FinancialAccountStatementListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
