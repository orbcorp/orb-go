// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package orb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"time"

	"github.com/orbcorp/orb-go/internal/apijson"
	"github.com/orbcorp/orb-go/internal/apiquery"
	"github.com/orbcorp/orb-go/internal/param"
	"github.com/orbcorp/orb-go/internal/requestconfig"
	"github.com/orbcorp/orb-go/option"
	"github.com/orbcorp/orb-go/packages/pagination"
	"github.com/orbcorp/orb-go/shared"
	"github.com/tidwall/gjson"
)

// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
// credits within Orb.
//
// CustomerCreditLedgerService contains methods and other services that help with
// interacting with the orb API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCustomerCreditLedgerService] method instead.
type CustomerCreditLedgerService struct {
	Options []option.RequestOption
}

// NewCustomerCreditLedgerService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewCustomerCreditLedgerService(opts ...option.RequestOption) (r *CustomerCreditLedgerService) {
	r = &CustomerCreditLedgerService{}
	r.Options = opts
	return
}

// The credits ledger provides _auditing_ functionality over Orb's credits system
// with a list of actions that have taken place to modify a customer's credit
// balance. This [paginated endpoint](/api-reference/pagination) lists these
// entries, starting from the most recent ledger entry.
//
// More details on using Orb's real-time credit feature are
// [here](/product-catalog/prepurchase).
//
// There are four major types of modifications to credit balance, detailed below.
//
// ## Increment
//
// Credits (which optionally expire on a future date) can be added via the API
// ([Add Ledger Entry](create-ledger-entry)). The ledger entry for such an action
// will always contain the total eligible starting and ending balance for the
// customer at the time the entry was added to the ledger.
//
// ## Decrement
//
// Deductions can occur as a result of an API call to create a ledger entry (see
// [Add Ledger Entry](create-ledger-entry)), or automatically as a result of
// incurring usage. Both ledger entries present the `decrement` entry type.
//
// As usage for a customer is reported into Orb, credits may be deducted according
// to the customer's plan configuration. An automated deduction of this type will
// result in a ledger entry, also with a starting and ending balance. Each day's
// usage for a particular price, invoice, and block will be grouped into a single
// entry.
//
// By default, Orb uses an algorithm that automatically deducts from the _soonest
// expiring credit block_ first in order to ensure that all credits are utilized
// appropriately. As an example, if trial credits with an expiration date of 2
// weeks from now are present for a customer, they will be used before any
// deductions take place from a non-expiring credit block.
//
// If there are multiple blocks with the same expiration date, Orb will deduct from
// the block with the _lower cost basis_ first (e.g. trial credits with a \$0 cost
// basis before paid credits with a \$5.00 cost basis).
//
// It's also possible for a single usage event's deduction to _span_ credit blocks.
// In this case, Orb will deduct from the next block, ending at the credit block
// which consists of unexpiring credits. Each of these deductions will lead to a
// _separate_ ledger entry, one per credit block that is deducted from. By default,
// the customer's total credit balance in Orb can be negative as a result of a
// decrement.
//
// ## Expiration change
//
// The expiry of credits can be changed as a result of the API (See
// [Add Ledger Entry](create-ledger-entry)). This will create a ledger entry that
// specifies the balance as well as the initial and target expiry dates.
//
// Note that for this entry type, `starting_balance` will equal `ending_balance`,
// and the `amount` represents the balance transferred. The credit block linked to
// the ledger entry is the source credit block from which there was an expiration
// change.
//
// ## Credits expiry
//
// When a set of credits expire on pre-set expiration date, the customer's balance
// automatically reflects this change and adds an entry to the ledger indicating
// this event. Note that credit expiry should always happen close to a date
// boundary in the customer's timezone.
//
// ## Void initiated
//
// Credit blocks can be voided via the API. The `amount` on this entry corresponds
// to the number of credits that were remaining in the block at time of void.
// `void_reason` will be populated if the void is created with a reason.
//
// ## Void
//
// When a set of credits is voided, the customer's balance automatically reflects
// this change and adds an entry to the ledger indicating this event.
//
// ## Amendment
//
// When credits are added to a customer's balance as a result of a correction, this
// entry will be added to the ledger to indicate the adjustment of credits.
func (r *CustomerCreditLedgerService) List(ctx context.Context, customerID string, query CustomerCreditLedgerListParams, opts ...option.RequestOption) (res *pagination.Page[CustomerCreditLedgerListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/%s/credits/ledger", requestconfig.EscapePathParam(customerID))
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

// The credits ledger provides _auditing_ functionality over Orb's credits system
// with a list of actions that have taken place to modify a customer's credit
// balance. This [paginated endpoint](/api-reference/pagination) lists these
// entries, starting from the most recent ledger entry.
//
// More details on using Orb's real-time credit feature are
// [here](/product-catalog/prepurchase).
//
// There are four major types of modifications to credit balance, detailed below.
//
// ## Increment
//
// Credits (which optionally expire on a future date) can be added via the API
// ([Add Ledger Entry](create-ledger-entry)). The ledger entry for such an action
// will always contain the total eligible starting and ending balance for the
// customer at the time the entry was added to the ledger.
//
// ## Decrement
//
// Deductions can occur as a result of an API call to create a ledger entry (see
// [Add Ledger Entry](create-ledger-entry)), or automatically as a result of
// incurring usage. Both ledger entries present the `decrement` entry type.
//
// As usage for a customer is reported into Orb, credits may be deducted according
// to the customer's plan configuration. An automated deduction of this type will
// result in a ledger entry, also with a starting and ending balance. Each day's
// usage for a particular price, invoice, and block will be grouped into a single
// entry.
//
// By default, Orb uses an algorithm that automatically deducts from the _soonest
// expiring credit block_ first in order to ensure that all credits are utilized
// appropriately. As an example, if trial credits with an expiration date of 2
// weeks from now are present for a customer, they will be used before any
// deductions take place from a non-expiring credit block.
//
// If there are multiple blocks with the same expiration date, Orb will deduct from
// the block with the _lower cost basis_ first (e.g. trial credits with a \$0 cost
// basis before paid credits with a \$5.00 cost basis).
//
// It's also possible for a single usage event's deduction to _span_ credit blocks.
// In this case, Orb will deduct from the next block, ending at the credit block
// which consists of unexpiring credits. Each of these deductions will lead to a
// _separate_ ledger entry, one per credit block that is deducted from. By default,
// the customer's total credit balance in Orb can be negative as a result of a
// decrement.
//
// ## Expiration change
//
// The expiry of credits can be changed as a result of the API (See
// [Add Ledger Entry](create-ledger-entry)). This will create a ledger entry that
// specifies the balance as well as the initial and target expiry dates.
//
// Note that for this entry type, `starting_balance` will equal `ending_balance`,
// and the `amount` represents the balance transferred. The credit block linked to
// the ledger entry is the source credit block from which there was an expiration
// change.
//
// ## Credits expiry
//
// When a set of credits expire on pre-set expiration date, the customer's balance
// automatically reflects this change and adds an entry to the ledger indicating
// this event. Note that credit expiry should always happen close to a date
// boundary in the customer's timezone.
//
// ## Void initiated
//
// Credit blocks can be voided via the API. The `amount` on this entry corresponds
// to the number of credits that were remaining in the block at time of void.
// `void_reason` will be populated if the void is created with a reason.
//
// ## Void
//
// When a set of credits is voided, the customer's balance automatically reflects
// this change and adds an entry to the ledger indicating this event.
//
// ## Amendment
//
// When credits are added to a customer's balance as a result of a correction, this
// entry will be added to the ledger to indicate the adjustment of credits.
func (r *CustomerCreditLedgerService) ListAutoPaging(ctx context.Context, customerID string, query CustomerCreditLedgerListParams, opts ...option.RequestOption) *pagination.PageAutoPager[CustomerCreditLedgerListResponse] {
	return pagination.NewPageAutoPager(r.List(ctx, customerID, query, opts...))
}

// This endpoint allows you to create a new ledger entry for a specified customer's
// balance. This can be used to increment balance, deduct credits, and change the
// expiry date of existing credits.
//
// ## Effects of adding a ledger entry
//
//  1. After calling this endpoint, [Fetch Credit Balance](fetch-customer-credits)
//     will return a credit block that represents the changes (i.e. balance changes
//     or transfers).
//  2. A ledger entry will be added to the credits ledger for this customer, and
//     therefore returned in the
//     [View Credits Ledger](fetch-customer-credits-ledger) response as well as
//     serialized in the response to this request. In the case of deductions without
//     a specified block, multiple ledger entries may be created if the deduction
//     spans credit blocks.
//  3. If `invoice_settings` is specified, an invoice will be created that reflects
//     the cost of the credits (based on `amount` and `per_unit_cost_basis`).
//
// ## Currency
//
// `currency` sets which currency or custom pricing unit ledger the entry applies
// to. It is optional: if it is omitted, Orb uses the customer's default ledger
// pricing unit, which may not be the one you intend. We recommend passing
// `currency` explicitly on every ledger entry.
//
// For entries that act on an existing block (`void`, `amendment`, and
// `expiration_change`), `currency` must match the block's pricing unit. Otherwise
// the request fails with a currency mismatch error.
//
// ## Adding credits
//
// Adding credits is done by creating an entry of type `increment`. This requires
// the caller to specify a number of credits as well as an optional expiry date in
// `YYYY-MM-DD` format. Orb also recommends specifying a description to assist with
// auditing. When adding credits, the caller can also specify a cost basis
// per-credit, to indicate how much in USD a customer paid for a single credit in a
// block. This can later be used for revenue recognition.
//
// The following snippet illustrates a sample request body to increment credits
// which will expire in January of 2022.
//
// ```json
//
//	{
//	  "entry_type": "increment",
//	  "amount": 100,
//	  "expiry_date": "2022-12-28",
//	  "per_unit_cost_basis": "0.20",
//	  "description": "Purchased 100 credits"
//	}
//
// ```
//
// Note that an `increment` entry always creates a new credit block (defined by the
// optional `effective_date` and `expiry_date`); it never modifies an existing
// block.
//
// ### Invoicing for credits
//
// By default, Orb manipulates the credit ledger but does not charge for credits.
// However, if you pass `invoice_settings` in the body of this request, Orb will
// also generate a one-off invoice for the customer for the credits pre-purchase.
// Note that you _must_ provide the `per_unit_cost_basis`, since the total charges
// on the invoice are calculated by multiplying the cost basis with the number of
// credit units added. If you invoice or handle payment of credits outside of Orb
// (i.e. marketplace customers), set `mark_as_paid` in the `invoice_settings` to
// `true` to prevent duplicate invoicing effects.
//
//   - if `per_unit_cost_basis` is greater than zero, an invoice will be generated
//     and `invoice_settings` must be included
//   - if `invoice_settings` is passed, one of either `custom_due_date` or
//     `net_terms` is required to determine the due date
//
// ## Deducting Credits
//
// Orb allows you to deduct credits from a customer by creating an entry of type
// `decrement`. A `decrement` entry records credits as usage and immediately
// recognizes revenue at the block's `per_unit_cost_basis`.
//
// For most credit removals, use `void` (no revenue impact) or `expiration_change`
// (revenue recognized on expiration) instead. Only use `decrement` when credits
// were genuinely consumed outside of normal event ingestion.
//
// Orb matches the algorithm for automatic deductions for determining which credit
// blocks to decrement from. In the case that the deduction leads to multiple
// ledger entries, the response from this endpoint will be the final deduction. Orb
// also optionally allows specifying a description to assist with auditing.
//
// The following snippet illustrates a sample request body to decrement credits.
//
// ```json
//
//	{
//	  "entry_type": "decrement",
//	  "amount": 20,
//	  "description": "Removing excess credits"
//	}
//
// ```
//
// ## Changing credits expiry
//
// If you'd like to change when existing credits expire, you should create a ledger
// entry of type `expiration_change`. For this entry, the required parameter
// `expiry_date` identifies the _originating_ block, and the required parameter
// `target_expiry_date` identifies when the transferred credits should now expire.
// A new credit block will be created with expiry date `target_expiry_date`, with
// the same cost basis data as the original credit block, if present.
//
// Note that the balance of the block with the given `expiry_date` must be at least
// equal to the desired transfer amount determined by the `amount` parameter.
//
// The following snippet illustrates a sample request body to extend the expiration
// date of credits by one year:
//
// ```json
//
//	{
//	  "entry_type": "expiration_change",
//	  "amount": 10,
//	  "expiry_date": "2022-12-28",
//	  "block_id": "UiUhFWeLHPrBY4Ad",
//	  "target_expiry_date": "2023-12-28",
//	  "description": "Extending credit validity"
//	}
//
// ```
//
// ## Voiding credits
//
// If you'd like to void a credit block, create a ledger entry of type `void`. For
// this entry, `block_id` is required to identify the block, and `amount` indicates
// how many credits to void, up to the block's initial balance. Pass in a
// `void_reason` of `refund` if the void is due to a refund.
//
// Pass `currency` set to the block's currency or custom pricing unit. If it is
// omitted and the block is not in the customer's default ledger pricing unit, the
// request fails with a currency mismatch error.
//
// The following snippet illustrates a sample request body to void 50 credits from
// a block that uses a custom pricing unit named `tokens`:
//
// ```json
//
//	{
//	  "entry_type": "void",
//	  "block_id": "UiUhFWeLHPrBY4Ad",
//	  "amount": 50,
//	  "currency": "tokens",
//	  "void_reason": "refund"
//	}
//
// ```
//
// ## Amendment
//
// If you'd like to undo a decrement on a credit block, create a ledger entry of
// type `amendment`. For this entry, `block_id` is required to identify the block
// that was originally decremented from, and `amount` indicates how many credits to
// return to the customer, up to the block's initial balance.
func (r *CustomerCreditLedgerService) NewEntry(ctx context.Context, customerID string, body CustomerCreditLedgerNewEntryParams, opts ...option.RequestOption) (res *CustomerCreditLedgerNewEntryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/%s/credits/ledger_entry", requestconfig.EscapePathParam(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint allows you to create a new ledger entry for a specified customer's
// balance. This can be used to increment balance, deduct credits, and change the
// expiry date of existing credits.
//
// ## Effects of adding a ledger entry
//
//  1. After calling this endpoint, [Fetch Credit Balance](fetch-customer-credits)
//     will return a credit block that represents the changes (i.e. balance changes
//     or transfers).
//  2. A ledger entry will be added to the credits ledger for this customer, and
//     therefore returned in the
//     [View Credits Ledger](fetch-customer-credits-ledger) response as well as
//     serialized in the response to this request. In the case of deductions without
//     a specified block, multiple ledger entries may be created if the deduction
//     spans credit blocks.
//  3. If `invoice_settings` is specified, an invoice will be created that reflects
//     the cost of the credits (based on `amount` and `per_unit_cost_basis`).
//
// ## Currency
//
// `currency` sets which currency or custom pricing unit ledger the entry applies
// to. It is optional: if it is omitted, Orb uses the customer's default ledger
// pricing unit, which may not be the one you intend. We recommend passing
// `currency` explicitly on every ledger entry.
//
// For entries that act on an existing block (`void`, `amendment`, and
// `expiration_change`), `currency` must match the block's pricing unit. Otherwise
// the request fails with a currency mismatch error.
//
// ## Adding credits
//
// Adding credits is done by creating an entry of type `increment`. This requires
// the caller to specify a number of credits as well as an optional expiry date in
// `YYYY-MM-DD` format. Orb also recommends specifying a description to assist with
// auditing. When adding credits, the caller can also specify a cost basis
// per-credit, to indicate how much in USD a customer paid for a single credit in a
// block. This can later be used for revenue recognition.
//
// The following snippet illustrates a sample request body to increment credits
// which will expire in January of 2022.
//
// ```json
//
//	{
//	  "entry_type": "increment",
//	  "amount": 100,
//	  "expiry_date": "2022-12-28",
//	  "per_unit_cost_basis": "0.20",
//	  "description": "Purchased 100 credits"
//	}
//
// ```
//
// Note that an `increment` entry always creates a new credit block (defined by the
// optional `effective_date` and `expiry_date`); it never modifies an existing
// block.
//
// ### Invoicing for credits
//
// By default, Orb manipulates the credit ledger but does not charge for credits.
// However, if you pass `invoice_settings` in the body of this request, Orb will
// also generate a one-off invoice for the customer for the credits pre-purchase.
// Note that you _must_ provide the `per_unit_cost_basis`, since the total charges
// on the invoice are calculated by multiplying the cost basis with the number of
// credit units added. If you invoice or handle payment of credits outside of Orb
// (i.e. marketplace customers), set `mark_as_paid` in the `invoice_settings` to
// `true` to prevent duplicate invoicing effects.
//
//   - if `per_unit_cost_basis` is greater than zero, an invoice will be generated
//     and `invoice_settings` must be included
//   - if `invoice_settings` is passed, one of either `custom_due_date` or
//     `net_terms` is required to determine the due date
//
// ## Deducting Credits
//
// Orb allows you to deduct credits from a customer by creating an entry of type
// `decrement`. A `decrement` entry records credits as usage and immediately
// recognizes revenue at the block's `per_unit_cost_basis`.
//
// For most credit removals, use `void` (no revenue impact) or `expiration_change`
// (revenue recognized on expiration) instead. Only use `decrement` when credits
// were genuinely consumed outside of normal event ingestion.
//
// Orb matches the algorithm for automatic deductions for determining which credit
// blocks to decrement from. In the case that the deduction leads to multiple
// ledger entries, the response from this endpoint will be the final deduction. Orb
// also optionally allows specifying a description to assist with auditing.
//
// The following snippet illustrates a sample request body to decrement credits.
//
// ```json
//
//	{
//	  "entry_type": "decrement",
//	  "amount": 20,
//	  "description": "Removing excess credits"
//	}
//
// ```
//
// ## Changing credits expiry
//
// If you'd like to change when existing credits expire, you should create a ledger
// entry of type `expiration_change`. For this entry, the required parameter
// `expiry_date` identifies the _originating_ block, and the required parameter
// `target_expiry_date` identifies when the transferred credits should now expire.
// A new credit block will be created with expiry date `target_expiry_date`, with
// the same cost basis data as the original credit block, if present.
//
// Note that the balance of the block with the given `expiry_date` must be at least
// equal to the desired transfer amount determined by the `amount` parameter.
//
// The following snippet illustrates a sample request body to extend the expiration
// date of credits by one year:
//
// ```json
//
//	{
//	  "entry_type": "expiration_change",
//	  "amount": 10,
//	  "expiry_date": "2022-12-28",
//	  "block_id": "UiUhFWeLHPrBY4Ad",
//	  "target_expiry_date": "2023-12-28",
//	  "description": "Extending credit validity"
//	}
//
// ```
//
// ## Voiding credits
//
// If you'd like to void a credit block, create a ledger entry of type `void`. For
// this entry, `block_id` is required to identify the block, and `amount` indicates
// how many credits to void, up to the block's initial balance. Pass in a
// `void_reason` of `refund` if the void is due to a refund.
//
// Pass `currency` set to the block's currency or custom pricing unit. If it is
// omitted and the block is not in the customer's default ledger pricing unit, the
// request fails with a currency mismatch error.
//
// The following snippet illustrates a sample request body to void 50 credits from
// a block that uses a custom pricing unit named `tokens`:
//
// ```json
//
//	{
//	  "entry_type": "void",
//	  "block_id": "UiUhFWeLHPrBY4Ad",
//	  "amount": 50,
//	  "currency": "tokens",
//	  "void_reason": "refund"
//	}
//
// ```
//
// ## Amendment
//
// If you'd like to undo a decrement on a credit block, create a ledger entry of
// type `amendment`. For this entry, `block_id` is required to identify the block
// that was originally decremented from, and `amount` indicates how many credits to
// return to the customer, up to the block's initial balance.
func (r *CustomerCreditLedgerService) NewEntryByExternalID(ctx context.Context, externalCustomerID string, body CustomerCreditLedgerNewEntryByExternalIDParams, opts ...option.RequestOption) (res *CustomerCreditLedgerNewEntryByExternalIDResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if externalCustomerID == "" {
		err = errors.New("missing required external_customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/external_customer_id/%s/credits/ledger_entry", requestconfig.EscapePathParam(externalCustomerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// The credits ledger provides _auditing_ functionality over Orb's credits system
// with a list of actions that have taken place to modify a customer's credit
// balance. This [paginated endpoint](/api-reference/pagination) lists these
// entries, starting from the most recent ledger entry.
//
// More details on using Orb's real-time credit feature are
// [here](/product-catalog/prepurchase).
//
// There are four major types of modifications to credit balance, detailed below.
//
// ## Increment
//
// Credits (which optionally expire on a future date) can be added via the API
// ([Add Ledger Entry](create-ledger-entry)). The ledger entry for such an action
// will always contain the total eligible starting and ending balance for the
// customer at the time the entry was added to the ledger.
//
// ## Decrement
//
// Deductions can occur as a result of an API call to create a ledger entry (see
// [Add Ledger Entry](create-ledger-entry)), or automatically as a result of
// incurring usage. Both ledger entries present the `decrement` entry type.
//
// As usage for a customer is reported into Orb, credits may be deducted according
// to the customer's plan configuration. An automated deduction of this type will
// result in a ledger entry, also with a starting and ending balance. Each day's
// usage for a particular price, invoice, and block will be grouped into a single
// entry.
//
// By default, Orb uses an algorithm that automatically deducts from the _soonest
// expiring credit block_ first in order to ensure that all credits are utilized
// appropriately. As an example, if trial credits with an expiration date of 2
// weeks from now are present for a customer, they will be used before any
// deductions take place from a non-expiring credit block.
//
// If there are multiple blocks with the same expiration date, Orb will deduct from
// the block with the _lower cost basis_ first (e.g. trial credits with a \$0 cost
// basis before paid credits with a \$5.00 cost basis).
//
// It's also possible for a single usage event's deduction to _span_ credit blocks.
// In this case, Orb will deduct from the next block, ending at the credit block
// which consists of unexpiring credits. Each of these deductions will lead to a
// _separate_ ledger entry, one per credit block that is deducted from. By default,
// the customer's total credit balance in Orb can be negative as a result of a
// decrement.
//
// ## Expiration change
//
// The expiry of credits can be changed as a result of the API (See
// [Add Ledger Entry](create-ledger-entry)). This will create a ledger entry that
// specifies the balance as well as the initial and target expiry dates.
//
// Note that for this entry type, `starting_balance` will equal `ending_balance`,
// and the `amount` represents the balance transferred. The credit block linked to
// the ledger entry is the source credit block from which there was an expiration
// change.
//
// ## Credits expiry
//
// When a set of credits expire on pre-set expiration date, the customer's balance
// automatically reflects this change and adds an entry to the ledger indicating
// this event. Note that credit expiry should always happen close to a date
// boundary in the customer's timezone.
//
// ## Void initiated
//
// Credit blocks can be voided via the API. The `amount` on this entry corresponds
// to the number of credits that were remaining in the block at time of void.
// `void_reason` will be populated if the void is created with a reason.
//
// ## Void
//
// When a set of credits is voided, the customer's balance automatically reflects
// this change and adds an entry to the ledger indicating this event.
//
// ## Amendment
//
// When credits are added to a customer's balance as a result of a correction, this
// entry will be added to the ledger to indicate the adjustment of credits.
func (r *CustomerCreditLedgerService) ListByExternalID(ctx context.Context, externalCustomerID string, query CustomerCreditLedgerListByExternalIDParams, opts ...option.RequestOption) (res *pagination.Page[CustomerCreditLedgerListByExternalIDResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if externalCustomerID == "" {
		err = errors.New("missing required external_customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/external_customer_id/%s/credits/ledger", requestconfig.EscapePathParam(externalCustomerID))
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

// The credits ledger provides _auditing_ functionality over Orb's credits system
// with a list of actions that have taken place to modify a customer's credit
// balance. This [paginated endpoint](/api-reference/pagination) lists these
// entries, starting from the most recent ledger entry.
//
// More details on using Orb's real-time credit feature are
// [here](/product-catalog/prepurchase).
//
// There are four major types of modifications to credit balance, detailed below.
//
// ## Increment
//
// Credits (which optionally expire on a future date) can be added via the API
// ([Add Ledger Entry](create-ledger-entry)). The ledger entry for such an action
// will always contain the total eligible starting and ending balance for the
// customer at the time the entry was added to the ledger.
//
// ## Decrement
//
// Deductions can occur as a result of an API call to create a ledger entry (see
// [Add Ledger Entry](create-ledger-entry)), or automatically as a result of
// incurring usage. Both ledger entries present the `decrement` entry type.
//
// As usage for a customer is reported into Orb, credits may be deducted according
// to the customer's plan configuration. An automated deduction of this type will
// result in a ledger entry, also with a starting and ending balance. Each day's
// usage for a particular price, invoice, and block will be grouped into a single
// entry.
//
// By default, Orb uses an algorithm that automatically deducts from the _soonest
// expiring credit block_ first in order to ensure that all credits are utilized
// appropriately. As an example, if trial credits with an expiration date of 2
// weeks from now are present for a customer, they will be used before any
// deductions take place from a non-expiring credit block.
//
// If there are multiple blocks with the same expiration date, Orb will deduct from
// the block with the _lower cost basis_ first (e.g. trial credits with a \$0 cost
// basis before paid credits with a \$5.00 cost basis).
//
// It's also possible for a single usage event's deduction to _span_ credit blocks.
// In this case, Orb will deduct from the next block, ending at the credit block
// which consists of unexpiring credits. Each of these deductions will lead to a
// _separate_ ledger entry, one per credit block that is deducted from. By default,
// the customer's total credit balance in Orb can be negative as a result of a
// decrement.
//
// ## Expiration change
//
// The expiry of credits can be changed as a result of the API (See
// [Add Ledger Entry](create-ledger-entry)). This will create a ledger entry that
// specifies the balance as well as the initial and target expiry dates.
//
// Note that for this entry type, `starting_balance` will equal `ending_balance`,
// and the `amount` represents the balance transferred. The credit block linked to
// the ledger entry is the source credit block from which there was an expiration
// change.
//
// ## Credits expiry
//
// When a set of credits expire on pre-set expiration date, the customer's balance
// automatically reflects this change and adds an entry to the ledger indicating
// this event. Note that credit expiry should always happen close to a date
// boundary in the customer's timezone.
//
// ## Void initiated
//
// Credit blocks can be voided via the API. The `amount` on this entry corresponds
// to the number of credits that were remaining in the block at time of void.
// `void_reason` will be populated if the void is created with a reason.
//
// ## Void
//
// When a set of credits is voided, the customer's balance automatically reflects
// this change and adds an entry to the ledger indicating this event.
//
// ## Amendment
//
// When credits are added to a customer's balance as a result of a correction, this
// entry will be added to the ledger to indicate the adjustment of credits.
func (r *CustomerCreditLedgerService) ListByExternalIDAutoPaging(ctx context.Context, externalCustomerID string, query CustomerCreditLedgerListByExternalIDParams, opts ...option.RequestOption) *pagination.PageAutoPager[CustomerCreditLedgerListByExternalIDResponse] {
	return pagination.NewPageAutoPager(r.ListByExternalID(ctx, externalCustomerID, query, opts...))
}

type AffectedBlock struct {
	ID               string                `json:"id" api:"required"`
	ExpiryDate       time.Time             `json:"expiry_date" api:"required,nullable" format:"date-time"`
	Filters          []AffectedBlockFilter `json:"filters" api:"required"`
	PerUnitCostBasis string                `json:"per_unit_cost_basis" api:"required,nullable"`
	JSON             affectedBlockJSON     `json:"-"`
}

// affectedBlockJSON contains the JSON metadata for the struct [AffectedBlock]
type affectedBlockJSON struct {
	ID               apijson.Field
	ExpiryDate       apijson.Field
	Filters          apijson.Field
	PerUnitCostBasis apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *AffectedBlock) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r affectedBlockJSON) RawJSON() string {
	return r.raw
}

type AffectedBlockFilter struct {
	// The property of the price to filter on.
	Field AffectedBlockFiltersField `json:"field" api:"required"`
	// Should prices that match the filter be included or excluded.
	Operator AffectedBlockFiltersOperator `json:"operator" api:"required"`
	// The IDs or values that match this filter.
	Values []string                `json:"values" api:"required"`
	JSON   affectedBlockFilterJSON `json:"-"`
}

// affectedBlockFilterJSON contains the JSON metadata for the struct
// [AffectedBlockFilter]
type affectedBlockFilterJSON struct {
	Field       apijson.Field
	Operator    apijson.Field
	Values      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AffectedBlockFilter) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r affectedBlockFilterJSON) RawJSON() string {
	return r.raw
}

// The property of the price to filter on.
type AffectedBlockFiltersField string

const (
	AffectedBlockFiltersFieldPriceID       AffectedBlockFiltersField = "price_id"
	AffectedBlockFiltersFieldItemID        AffectedBlockFiltersField = "item_id"
	AffectedBlockFiltersFieldPriceType     AffectedBlockFiltersField = "price_type"
	AffectedBlockFiltersFieldCurrency      AffectedBlockFiltersField = "currency"
	AffectedBlockFiltersFieldPricingUnitID AffectedBlockFiltersField = "pricing_unit_id"
)

func (r AffectedBlockFiltersField) IsKnown() bool {
	switch r {
	case AffectedBlockFiltersFieldPriceID, AffectedBlockFiltersFieldItemID, AffectedBlockFiltersFieldPriceType, AffectedBlockFiltersFieldCurrency, AffectedBlockFiltersFieldPricingUnitID:
		return true
	}
	return false
}

// Should prices that match the filter be included or excluded.
type AffectedBlockFiltersOperator string

const (
	AffectedBlockFiltersOperatorIncludes AffectedBlockFiltersOperator = "includes"
	AffectedBlockFiltersOperatorExcludes AffectedBlockFiltersOperator = "excludes"
)

func (r AffectedBlockFiltersOperator) IsKnown() bool {
	switch r {
	case AffectedBlockFiltersOperatorIncludes, AffectedBlockFiltersOperatorExcludes:
		return true
	}
	return false
}

type AmendmentLedgerEntry struct {
	ID string `json:"id" api:"required"`
	// The dashboard user or API key that performed the ledger operation, discriminated
	// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
	// usage deduction, expiration, top-up, or commitment true-up.
	Actor                AmendmentLedgerEntryActor       `json:"actor" api:"required,nullable"`
	Amount               float64                         `json:"amount" api:"required"`
	CreatedAt            time.Time                       `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                   `json:"credit_block" api:"required"`
	Currency             string                          `json:"currency" api:"required"`
	Customer             shared.CustomerMinified         `json:"customer" api:"required"`
	Description          string                          `json:"description" api:"required,nullable"`
	EndingBalance        float64                         `json:"ending_balance" api:"required"`
	EntryStatus          AmendmentLedgerEntryEntryStatus `json:"entry_status" api:"required"`
	EntryType            AmendmentLedgerEntryEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                           `json:"ledger_sequence_number" api:"required"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata        map[string]string        `json:"metadata" api:"required"`
	StartingBalance float64                  `json:"starting_balance" api:"required"`
	JSON            amendmentLedgerEntryJSON `json:"-"`
}

// amendmentLedgerEntryJSON contains the JSON metadata for the struct
// [AmendmentLedgerEntry]
type amendmentLedgerEntryJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	StartingBalance      apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *AmendmentLedgerEntry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r amendmentLedgerEntryJSON) RawJSON() string {
	return r.raw
}

func (r AmendmentLedgerEntry) implementsCustomerCreditLedgerListResponse() {}

func (r AmendmentLedgerEntry) implementsCustomerCreditLedgerNewEntryResponse() {}

func (r AmendmentLedgerEntry) implementsCustomerCreditLedgerNewEntryByExternalIDResponse() {}

func (r AmendmentLedgerEntry) implementsCustomerCreditLedgerListByExternalIDResponse() {}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
type AmendmentLedgerEntryActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                        `json:"name" api:"required,nullable"`
	Type AmendmentLedgerEntryActorType `json:"type" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string                        `json:"email" api:"nullable"`
	JSON  amendmentLedgerEntryActorJSON `json:"-"`
	union AmendmentLedgerEntryActorUnion
}

// amendmentLedgerEntryActorJSON contains the JSON metadata for the struct
// [AmendmentLedgerEntryActor]
type amendmentLedgerEntryActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Email       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r amendmentLedgerEntryActorJSON) RawJSON() string {
	return r.raw
}

func (r *AmendmentLedgerEntryActor) UnmarshalJSON(data []byte) (err error) {
	*r = AmendmentLedgerEntryActor{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [AmendmentLedgerEntryActorUnion] interface which you can cast
// to the specific types for more type safety.
//
// Possible runtime types of the union are
// [AmendmentLedgerEntryActorLedgerEntryUserActor],
// [AmendmentLedgerEntryActorLedgerEntryAPIKeyActor].
func (r AmendmentLedgerEntryActor) AsUnion() AmendmentLedgerEntryActorUnion {
	return r.union
}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
//
// Union satisfied by [AmendmentLedgerEntryActorLedgerEntryUserActor] or
// [AmendmentLedgerEntryActorLedgerEntryAPIKeyActor].
type AmendmentLedgerEntryActorUnion interface {
	implementsAmendmentLedgerEntryActor()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*AmendmentLedgerEntryActorUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AmendmentLedgerEntryActorLedgerEntryUserActor{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(AmendmentLedgerEntryActorLedgerEntryAPIKeyActor{}),
		},
	)
}

type AmendmentLedgerEntryActorLedgerEntryUserActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string `json:"email" api:"required,nullable"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                                            `json:"name" api:"required,nullable"`
	Type AmendmentLedgerEntryActorLedgerEntryUserActorType `json:"type" api:"required"`
	JSON amendmentLedgerEntryActorLedgerEntryUserActorJSON `json:"-"`
}

// amendmentLedgerEntryActorLedgerEntryUserActorJSON contains the JSON metadata for
// the struct [AmendmentLedgerEntryActorLedgerEntryUserActor]
type amendmentLedgerEntryActorLedgerEntryUserActorJSON struct {
	ID          apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AmendmentLedgerEntryActorLedgerEntryUserActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r amendmentLedgerEntryActorLedgerEntryUserActorJSON) RawJSON() string {
	return r.raw
}

func (r AmendmentLedgerEntryActorLedgerEntryUserActor) implementsAmendmentLedgerEntryActor() {}

type AmendmentLedgerEntryActorLedgerEntryUserActorType string

const (
	AmendmentLedgerEntryActorLedgerEntryUserActorTypeUser AmendmentLedgerEntryActorLedgerEntryUserActorType = "user"
)

func (r AmendmentLedgerEntryActorLedgerEntryUserActorType) IsKnown() bool {
	switch r {
	case AmendmentLedgerEntryActorLedgerEntryUserActorTypeUser:
		return true
	}
	return false
}

type AmendmentLedgerEntryActorLedgerEntryAPIKeyActor struct {
	// The ID of the API key.
	ID string `json:"id" api:"required"`
	// The name given to the API key. Unchanged if the key has since been revoked.
	Name string                                              `json:"name" api:"required,nullable"`
	Type AmendmentLedgerEntryActorLedgerEntryAPIKeyActorType `json:"type" api:"required"`
	JSON amendmentLedgerEntryActorLedgerEntryAPIKeyActorJSON `json:"-"`
}

// amendmentLedgerEntryActorLedgerEntryAPIKeyActorJSON contains the JSON metadata
// for the struct [AmendmentLedgerEntryActorLedgerEntryAPIKeyActor]
type amendmentLedgerEntryActorLedgerEntryAPIKeyActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AmendmentLedgerEntryActorLedgerEntryAPIKeyActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r amendmentLedgerEntryActorLedgerEntryAPIKeyActorJSON) RawJSON() string {
	return r.raw
}

func (r AmendmentLedgerEntryActorLedgerEntryAPIKeyActor) implementsAmendmentLedgerEntryActor() {}

type AmendmentLedgerEntryActorLedgerEntryAPIKeyActorType string

const (
	AmendmentLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey AmendmentLedgerEntryActorLedgerEntryAPIKeyActorType = "api_key"
)

func (r AmendmentLedgerEntryActorLedgerEntryAPIKeyActorType) IsKnown() bool {
	switch r {
	case AmendmentLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey:
		return true
	}
	return false
}

type AmendmentLedgerEntryActorType string

const (
	AmendmentLedgerEntryActorTypeUser   AmendmentLedgerEntryActorType = "user"
	AmendmentLedgerEntryActorTypeAPIKey AmendmentLedgerEntryActorType = "api_key"
)

func (r AmendmentLedgerEntryActorType) IsKnown() bool {
	switch r {
	case AmendmentLedgerEntryActorTypeUser, AmendmentLedgerEntryActorTypeAPIKey:
		return true
	}
	return false
}

type AmendmentLedgerEntryEntryStatus string

const (
	AmendmentLedgerEntryEntryStatusCommitted AmendmentLedgerEntryEntryStatus = "committed"
	AmendmentLedgerEntryEntryStatusPending   AmendmentLedgerEntryEntryStatus = "pending"
)

func (r AmendmentLedgerEntryEntryStatus) IsKnown() bool {
	switch r {
	case AmendmentLedgerEntryEntryStatusCommitted, AmendmentLedgerEntryEntryStatusPending:
		return true
	}
	return false
}

type AmendmentLedgerEntryEntryType string

const (
	AmendmentLedgerEntryEntryTypeAmendment AmendmentLedgerEntryEntryType = "amendment"
)

func (r AmendmentLedgerEntryEntryType) IsKnown() bool {
	switch r {
	case AmendmentLedgerEntryEntryTypeAmendment:
		return true
	}
	return false
}

type CreditBlockExpiryLedgerEntry struct {
	ID string `json:"id" api:"required"`
	// The dashboard user or API key that performed the ledger operation, discriminated
	// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
	// usage deduction, expiration, top-up, or commitment true-up.
	Actor                CreditBlockExpiryLedgerEntryActor       `json:"actor" api:"required,nullable"`
	Amount               float64                                 `json:"amount" api:"required"`
	CreatedAt            time.Time                               `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                           `json:"credit_block" api:"required"`
	Currency             string                                  `json:"currency" api:"required"`
	Customer             shared.CustomerMinified                 `json:"customer" api:"required"`
	Description          string                                  `json:"description" api:"required,nullable"`
	EndingBalance        float64                                 `json:"ending_balance" api:"required"`
	EntryStatus          CreditBlockExpiryLedgerEntryEntryStatus `json:"entry_status" api:"required"`
	EntryType            CreditBlockExpiryLedgerEntryEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                                   `json:"ledger_sequence_number" api:"required"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata        map[string]string                `json:"metadata" api:"required"`
	StartingBalance float64                          `json:"starting_balance" api:"required"`
	JSON            creditBlockExpiryLedgerEntryJSON `json:"-"`
}

// creditBlockExpiryLedgerEntryJSON contains the JSON metadata for the struct
// [CreditBlockExpiryLedgerEntry]
type creditBlockExpiryLedgerEntryJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	StartingBalance      apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *CreditBlockExpiryLedgerEntry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditBlockExpiryLedgerEntryJSON) RawJSON() string {
	return r.raw
}

func (r CreditBlockExpiryLedgerEntry) implementsCustomerCreditLedgerListResponse() {}

func (r CreditBlockExpiryLedgerEntry) implementsCustomerCreditLedgerNewEntryResponse() {}

func (r CreditBlockExpiryLedgerEntry) implementsCustomerCreditLedgerNewEntryByExternalIDResponse() {}

func (r CreditBlockExpiryLedgerEntry) implementsCustomerCreditLedgerListByExternalIDResponse() {}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
type CreditBlockExpiryLedgerEntryActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                                `json:"name" api:"required,nullable"`
	Type CreditBlockExpiryLedgerEntryActorType `json:"type" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string                                `json:"email" api:"nullable"`
	JSON  creditBlockExpiryLedgerEntryActorJSON `json:"-"`
	union CreditBlockExpiryLedgerEntryActorUnion
}

// creditBlockExpiryLedgerEntryActorJSON contains the JSON metadata for the struct
// [CreditBlockExpiryLedgerEntryActor]
type creditBlockExpiryLedgerEntryActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Email       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r creditBlockExpiryLedgerEntryActorJSON) RawJSON() string {
	return r.raw
}

func (r *CreditBlockExpiryLedgerEntryActor) UnmarshalJSON(data []byte) (err error) {
	*r = CreditBlockExpiryLedgerEntryActor{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [CreditBlockExpiryLedgerEntryActorUnion] interface which you
// can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [CreditBlockExpiryLedgerEntryActorLedgerEntryUserActor],
// [CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActor].
func (r CreditBlockExpiryLedgerEntryActor) AsUnion() CreditBlockExpiryLedgerEntryActorUnion {
	return r.union
}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
//
// Union satisfied by [CreditBlockExpiryLedgerEntryActorLedgerEntryUserActor] or
// [CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActor].
type CreditBlockExpiryLedgerEntryActorUnion interface {
	implementsCreditBlockExpiryLedgerEntryActor()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*CreditBlockExpiryLedgerEntryActorUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CreditBlockExpiryLedgerEntryActorLedgerEntryUserActor{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActor{}),
		},
	)
}

type CreditBlockExpiryLedgerEntryActorLedgerEntryUserActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string `json:"email" api:"required,nullable"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                                                    `json:"name" api:"required,nullable"`
	Type CreditBlockExpiryLedgerEntryActorLedgerEntryUserActorType `json:"type" api:"required"`
	JSON creditBlockExpiryLedgerEntryActorLedgerEntryUserActorJSON `json:"-"`
}

// creditBlockExpiryLedgerEntryActorLedgerEntryUserActorJSON contains the JSON
// metadata for the struct [CreditBlockExpiryLedgerEntryActorLedgerEntryUserActor]
type creditBlockExpiryLedgerEntryActorLedgerEntryUserActorJSON struct {
	ID          apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditBlockExpiryLedgerEntryActorLedgerEntryUserActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditBlockExpiryLedgerEntryActorLedgerEntryUserActorJSON) RawJSON() string {
	return r.raw
}

func (r CreditBlockExpiryLedgerEntryActorLedgerEntryUserActor) implementsCreditBlockExpiryLedgerEntryActor() {
}

type CreditBlockExpiryLedgerEntryActorLedgerEntryUserActorType string

const (
	CreditBlockExpiryLedgerEntryActorLedgerEntryUserActorTypeUser CreditBlockExpiryLedgerEntryActorLedgerEntryUserActorType = "user"
)

func (r CreditBlockExpiryLedgerEntryActorLedgerEntryUserActorType) IsKnown() bool {
	switch r {
	case CreditBlockExpiryLedgerEntryActorLedgerEntryUserActorTypeUser:
		return true
	}
	return false
}

type CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActor struct {
	// The ID of the API key.
	ID string `json:"id" api:"required"`
	// The name given to the API key. Unchanged if the key has since been revoked.
	Name string                                                      `json:"name" api:"required,nullable"`
	Type CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorType `json:"type" api:"required"`
	JSON creditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorJSON `json:"-"`
}

// creditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorJSON contains the JSON
// metadata for the struct
// [CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActor]
type creditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r creditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorJSON) RawJSON() string {
	return r.raw
}

func (r CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActor) implementsCreditBlockExpiryLedgerEntryActor() {
}

type CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorType string

const (
	CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorType = "api_key"
)

func (r CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorType) IsKnown() bool {
	switch r {
	case CreditBlockExpiryLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey:
		return true
	}
	return false
}

type CreditBlockExpiryLedgerEntryActorType string

const (
	CreditBlockExpiryLedgerEntryActorTypeUser   CreditBlockExpiryLedgerEntryActorType = "user"
	CreditBlockExpiryLedgerEntryActorTypeAPIKey CreditBlockExpiryLedgerEntryActorType = "api_key"
)

func (r CreditBlockExpiryLedgerEntryActorType) IsKnown() bool {
	switch r {
	case CreditBlockExpiryLedgerEntryActorTypeUser, CreditBlockExpiryLedgerEntryActorTypeAPIKey:
		return true
	}
	return false
}

type CreditBlockExpiryLedgerEntryEntryStatus string

const (
	CreditBlockExpiryLedgerEntryEntryStatusCommitted CreditBlockExpiryLedgerEntryEntryStatus = "committed"
	CreditBlockExpiryLedgerEntryEntryStatusPending   CreditBlockExpiryLedgerEntryEntryStatus = "pending"
)

func (r CreditBlockExpiryLedgerEntryEntryStatus) IsKnown() bool {
	switch r {
	case CreditBlockExpiryLedgerEntryEntryStatusCommitted, CreditBlockExpiryLedgerEntryEntryStatusPending:
		return true
	}
	return false
}

type CreditBlockExpiryLedgerEntryEntryType string

const (
	CreditBlockExpiryLedgerEntryEntryTypeCreditBlockExpiry CreditBlockExpiryLedgerEntryEntryType = "credit_block_expiry"
)

func (r CreditBlockExpiryLedgerEntryEntryType) IsKnown() bool {
	switch r {
	case CreditBlockExpiryLedgerEntryEntryTypeCreditBlockExpiry:
		return true
	}
	return false
}

type DecrementLedgerEntry struct {
	ID string `json:"id" api:"required"`
	// The dashboard user or API key that performed the ledger operation, discriminated
	// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
	// usage deduction, expiration, top-up, or commitment true-up.
	Actor                DecrementLedgerEntryActor       `json:"actor" api:"required,nullable"`
	Amount               float64                         `json:"amount" api:"required"`
	CreatedAt            time.Time                       `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                   `json:"credit_block" api:"required"`
	Currency             string                          `json:"currency" api:"required"`
	Customer             shared.CustomerMinified         `json:"customer" api:"required"`
	Description          string                          `json:"description" api:"required,nullable"`
	EndingBalance        float64                         `json:"ending_balance" api:"required"`
	EntryStatus          DecrementLedgerEntryEntryStatus `json:"entry_status" api:"required"`
	EntryType            DecrementLedgerEntryEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                           `json:"ledger_sequence_number" api:"required"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata        map[string]string `json:"metadata" api:"required"`
	StartingBalance float64           `json:"starting_balance" api:"required"`
	// This field is deprecated and will always be null. Decrements are not associated
	// with individual events.
	//
	// Deprecated: deprecated
	EventID   string                   `json:"event_id" api:"nullable"`
	InvoiceID string                   `json:"invoice_id" api:"nullable"`
	PriceID   string                   `json:"price_id" api:"nullable"`
	JSON      decrementLedgerEntryJSON `json:"-"`
}

// decrementLedgerEntryJSON contains the JSON metadata for the struct
// [DecrementLedgerEntry]
type decrementLedgerEntryJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	StartingBalance      apijson.Field
	EventID              apijson.Field
	InvoiceID            apijson.Field
	PriceID              apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *DecrementLedgerEntry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r decrementLedgerEntryJSON) RawJSON() string {
	return r.raw
}

func (r DecrementLedgerEntry) implementsCustomerCreditLedgerListResponse() {}

func (r DecrementLedgerEntry) implementsCustomerCreditLedgerNewEntryResponse() {}

func (r DecrementLedgerEntry) implementsCustomerCreditLedgerNewEntryByExternalIDResponse() {}

func (r DecrementLedgerEntry) implementsCustomerCreditLedgerListByExternalIDResponse() {}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
type DecrementLedgerEntryActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                        `json:"name" api:"required,nullable"`
	Type DecrementLedgerEntryActorType `json:"type" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string                        `json:"email" api:"nullable"`
	JSON  decrementLedgerEntryActorJSON `json:"-"`
	union DecrementLedgerEntryActorUnion
}

// decrementLedgerEntryActorJSON contains the JSON metadata for the struct
// [DecrementLedgerEntryActor]
type decrementLedgerEntryActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Email       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r decrementLedgerEntryActorJSON) RawJSON() string {
	return r.raw
}

func (r *DecrementLedgerEntryActor) UnmarshalJSON(data []byte) (err error) {
	*r = DecrementLedgerEntryActor{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [DecrementLedgerEntryActorUnion] interface which you can cast
// to the specific types for more type safety.
//
// Possible runtime types of the union are
// [DecrementLedgerEntryActorLedgerEntryUserActor],
// [DecrementLedgerEntryActorLedgerEntryAPIKeyActor].
func (r DecrementLedgerEntryActor) AsUnion() DecrementLedgerEntryActorUnion {
	return r.union
}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
//
// Union satisfied by [DecrementLedgerEntryActorLedgerEntryUserActor] or
// [DecrementLedgerEntryActorLedgerEntryAPIKeyActor].
type DecrementLedgerEntryActorUnion interface {
	implementsDecrementLedgerEntryActor()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*DecrementLedgerEntryActorUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DecrementLedgerEntryActorLedgerEntryUserActor{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(DecrementLedgerEntryActorLedgerEntryAPIKeyActor{}),
		},
	)
}

type DecrementLedgerEntryActorLedgerEntryUserActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string `json:"email" api:"required,nullable"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                                            `json:"name" api:"required,nullable"`
	Type DecrementLedgerEntryActorLedgerEntryUserActorType `json:"type" api:"required"`
	JSON decrementLedgerEntryActorLedgerEntryUserActorJSON `json:"-"`
}

// decrementLedgerEntryActorLedgerEntryUserActorJSON contains the JSON metadata for
// the struct [DecrementLedgerEntryActorLedgerEntryUserActor]
type decrementLedgerEntryActorLedgerEntryUserActorJSON struct {
	ID          apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DecrementLedgerEntryActorLedgerEntryUserActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r decrementLedgerEntryActorLedgerEntryUserActorJSON) RawJSON() string {
	return r.raw
}

func (r DecrementLedgerEntryActorLedgerEntryUserActor) implementsDecrementLedgerEntryActor() {}

type DecrementLedgerEntryActorLedgerEntryUserActorType string

const (
	DecrementLedgerEntryActorLedgerEntryUserActorTypeUser DecrementLedgerEntryActorLedgerEntryUserActorType = "user"
)

func (r DecrementLedgerEntryActorLedgerEntryUserActorType) IsKnown() bool {
	switch r {
	case DecrementLedgerEntryActorLedgerEntryUserActorTypeUser:
		return true
	}
	return false
}

type DecrementLedgerEntryActorLedgerEntryAPIKeyActor struct {
	// The ID of the API key.
	ID string `json:"id" api:"required"`
	// The name given to the API key. Unchanged if the key has since been revoked.
	Name string                                              `json:"name" api:"required,nullable"`
	Type DecrementLedgerEntryActorLedgerEntryAPIKeyActorType `json:"type" api:"required"`
	JSON decrementLedgerEntryActorLedgerEntryAPIKeyActorJSON `json:"-"`
}

// decrementLedgerEntryActorLedgerEntryAPIKeyActorJSON contains the JSON metadata
// for the struct [DecrementLedgerEntryActorLedgerEntryAPIKeyActor]
type decrementLedgerEntryActorLedgerEntryAPIKeyActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *DecrementLedgerEntryActorLedgerEntryAPIKeyActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r decrementLedgerEntryActorLedgerEntryAPIKeyActorJSON) RawJSON() string {
	return r.raw
}

func (r DecrementLedgerEntryActorLedgerEntryAPIKeyActor) implementsDecrementLedgerEntryActor() {}

type DecrementLedgerEntryActorLedgerEntryAPIKeyActorType string

const (
	DecrementLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey DecrementLedgerEntryActorLedgerEntryAPIKeyActorType = "api_key"
)

func (r DecrementLedgerEntryActorLedgerEntryAPIKeyActorType) IsKnown() bool {
	switch r {
	case DecrementLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey:
		return true
	}
	return false
}

type DecrementLedgerEntryActorType string

const (
	DecrementLedgerEntryActorTypeUser   DecrementLedgerEntryActorType = "user"
	DecrementLedgerEntryActorTypeAPIKey DecrementLedgerEntryActorType = "api_key"
)

func (r DecrementLedgerEntryActorType) IsKnown() bool {
	switch r {
	case DecrementLedgerEntryActorTypeUser, DecrementLedgerEntryActorTypeAPIKey:
		return true
	}
	return false
}

type DecrementLedgerEntryEntryStatus string

const (
	DecrementLedgerEntryEntryStatusCommitted DecrementLedgerEntryEntryStatus = "committed"
	DecrementLedgerEntryEntryStatusPending   DecrementLedgerEntryEntryStatus = "pending"
)

func (r DecrementLedgerEntryEntryStatus) IsKnown() bool {
	switch r {
	case DecrementLedgerEntryEntryStatusCommitted, DecrementLedgerEntryEntryStatusPending:
		return true
	}
	return false
}

type DecrementLedgerEntryEntryType string

const (
	DecrementLedgerEntryEntryTypeDecrement DecrementLedgerEntryEntryType = "decrement"
)

func (r DecrementLedgerEntryEntryType) IsKnown() bool {
	switch r {
	case DecrementLedgerEntryEntryTypeDecrement:
		return true
	}
	return false
}

type ExpirationChangeLedgerEntry struct {
	ID string `json:"id" api:"required"`
	// The dashboard user or API key that performed the ledger operation, discriminated
	// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
	// usage deduction, expiration, top-up, or commitment true-up.
	Actor                ExpirationChangeLedgerEntryActor       `json:"actor" api:"required,nullable"`
	Amount               float64                                `json:"amount" api:"required"`
	CreatedAt            time.Time                              `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                          `json:"credit_block" api:"required"`
	Currency             string                                 `json:"currency" api:"required"`
	Customer             shared.CustomerMinified                `json:"customer" api:"required"`
	Description          string                                 `json:"description" api:"required,nullable"`
	EndingBalance        float64                                `json:"ending_balance" api:"required"`
	EntryStatus          ExpirationChangeLedgerEntryEntryStatus `json:"entry_status" api:"required"`
	EntryType            ExpirationChangeLedgerEntryEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                                  `json:"ledger_sequence_number" api:"required"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata           map[string]string               `json:"metadata" api:"required"`
	NewBlockExpiryDate time.Time                       `json:"new_block_expiry_date" api:"required,nullable" format:"date-time"`
	StartingBalance    float64                         `json:"starting_balance" api:"required"`
	JSON               expirationChangeLedgerEntryJSON `json:"-"`
}

// expirationChangeLedgerEntryJSON contains the JSON metadata for the struct
// [ExpirationChangeLedgerEntry]
type expirationChangeLedgerEntryJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	NewBlockExpiryDate   apijson.Field
	StartingBalance      apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *ExpirationChangeLedgerEntry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r expirationChangeLedgerEntryJSON) RawJSON() string {
	return r.raw
}

func (r ExpirationChangeLedgerEntry) implementsCustomerCreditLedgerListResponse() {}

func (r ExpirationChangeLedgerEntry) implementsCustomerCreditLedgerNewEntryResponse() {}

func (r ExpirationChangeLedgerEntry) implementsCustomerCreditLedgerNewEntryByExternalIDResponse() {}

func (r ExpirationChangeLedgerEntry) implementsCustomerCreditLedgerListByExternalIDResponse() {}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
type ExpirationChangeLedgerEntryActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                               `json:"name" api:"required,nullable"`
	Type ExpirationChangeLedgerEntryActorType `json:"type" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string                               `json:"email" api:"nullable"`
	JSON  expirationChangeLedgerEntryActorJSON `json:"-"`
	union ExpirationChangeLedgerEntryActorUnion
}

// expirationChangeLedgerEntryActorJSON contains the JSON metadata for the struct
// [ExpirationChangeLedgerEntryActor]
type expirationChangeLedgerEntryActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Email       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r expirationChangeLedgerEntryActorJSON) RawJSON() string {
	return r.raw
}

func (r *ExpirationChangeLedgerEntryActor) UnmarshalJSON(data []byte) (err error) {
	*r = ExpirationChangeLedgerEntryActor{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [ExpirationChangeLedgerEntryActorUnion] interface which you
// can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [ExpirationChangeLedgerEntryActorLedgerEntryUserActor],
// [ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActor].
func (r ExpirationChangeLedgerEntryActor) AsUnion() ExpirationChangeLedgerEntryActorUnion {
	return r.union
}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
//
// Union satisfied by [ExpirationChangeLedgerEntryActorLedgerEntryUserActor] or
// [ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActor].
type ExpirationChangeLedgerEntryActorUnion interface {
	implementsExpirationChangeLedgerEntryActor()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*ExpirationChangeLedgerEntryActorUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ExpirationChangeLedgerEntryActorLedgerEntryUserActor{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActor{}),
		},
	)
}

type ExpirationChangeLedgerEntryActorLedgerEntryUserActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string `json:"email" api:"required,nullable"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                                                   `json:"name" api:"required,nullable"`
	Type ExpirationChangeLedgerEntryActorLedgerEntryUserActorType `json:"type" api:"required"`
	JSON expirationChangeLedgerEntryActorLedgerEntryUserActorJSON `json:"-"`
}

// expirationChangeLedgerEntryActorLedgerEntryUserActorJSON contains the JSON
// metadata for the struct [ExpirationChangeLedgerEntryActorLedgerEntryUserActor]
type expirationChangeLedgerEntryActorLedgerEntryUserActorJSON struct {
	ID          apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ExpirationChangeLedgerEntryActorLedgerEntryUserActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r expirationChangeLedgerEntryActorLedgerEntryUserActorJSON) RawJSON() string {
	return r.raw
}

func (r ExpirationChangeLedgerEntryActorLedgerEntryUserActor) implementsExpirationChangeLedgerEntryActor() {
}

type ExpirationChangeLedgerEntryActorLedgerEntryUserActorType string

const (
	ExpirationChangeLedgerEntryActorLedgerEntryUserActorTypeUser ExpirationChangeLedgerEntryActorLedgerEntryUserActorType = "user"
)

func (r ExpirationChangeLedgerEntryActorLedgerEntryUserActorType) IsKnown() bool {
	switch r {
	case ExpirationChangeLedgerEntryActorLedgerEntryUserActorTypeUser:
		return true
	}
	return false
}

type ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActor struct {
	// The ID of the API key.
	ID string `json:"id" api:"required"`
	// The name given to the API key. Unchanged if the key has since been revoked.
	Name string                                                     `json:"name" api:"required,nullable"`
	Type ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActorType `json:"type" api:"required"`
	JSON expirationChangeLedgerEntryActorLedgerEntryAPIKeyActorJSON `json:"-"`
}

// expirationChangeLedgerEntryActorLedgerEntryAPIKeyActorJSON contains the JSON
// metadata for the struct [ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActor]
type expirationChangeLedgerEntryActorLedgerEntryAPIKeyActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r expirationChangeLedgerEntryActorLedgerEntryAPIKeyActorJSON) RawJSON() string {
	return r.raw
}

func (r ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActor) implementsExpirationChangeLedgerEntryActor() {
}

type ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActorType string

const (
	ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActorType = "api_key"
)

func (r ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActorType) IsKnown() bool {
	switch r {
	case ExpirationChangeLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey:
		return true
	}
	return false
}

type ExpirationChangeLedgerEntryActorType string

const (
	ExpirationChangeLedgerEntryActorTypeUser   ExpirationChangeLedgerEntryActorType = "user"
	ExpirationChangeLedgerEntryActorTypeAPIKey ExpirationChangeLedgerEntryActorType = "api_key"
)

func (r ExpirationChangeLedgerEntryActorType) IsKnown() bool {
	switch r {
	case ExpirationChangeLedgerEntryActorTypeUser, ExpirationChangeLedgerEntryActorTypeAPIKey:
		return true
	}
	return false
}

type ExpirationChangeLedgerEntryEntryStatus string

const (
	ExpirationChangeLedgerEntryEntryStatusCommitted ExpirationChangeLedgerEntryEntryStatus = "committed"
	ExpirationChangeLedgerEntryEntryStatusPending   ExpirationChangeLedgerEntryEntryStatus = "pending"
)

func (r ExpirationChangeLedgerEntryEntryStatus) IsKnown() bool {
	switch r {
	case ExpirationChangeLedgerEntryEntryStatusCommitted, ExpirationChangeLedgerEntryEntryStatusPending:
		return true
	}
	return false
}

type ExpirationChangeLedgerEntryEntryType string

const (
	ExpirationChangeLedgerEntryEntryTypeExpirationChange ExpirationChangeLedgerEntryEntryType = "expiration_change"
)

func (r ExpirationChangeLedgerEntryEntryType) IsKnown() bool {
	switch r {
	case ExpirationChangeLedgerEntryEntryTypeExpirationChange:
		return true
	}
	return false
}

type IncrementLedgerEntry struct {
	ID string `json:"id" api:"required"`
	// The dashboard user or API key that performed the ledger operation, discriminated
	// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
	// usage deduction, expiration, top-up, or commitment true-up.
	Actor                IncrementLedgerEntryActor       `json:"actor" api:"required,nullable"`
	Amount               float64                         `json:"amount" api:"required"`
	CreatedAt            time.Time                       `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                   `json:"credit_block" api:"required"`
	Currency             string                          `json:"currency" api:"required"`
	Customer             shared.CustomerMinified         `json:"customer" api:"required"`
	Description          string                          `json:"description" api:"required,nullable"`
	EndingBalance        float64                         `json:"ending_balance" api:"required"`
	EntryStatus          IncrementLedgerEntryEntryStatus `json:"entry_status" api:"required"`
	EntryType            IncrementLedgerEntryEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                           `json:"ledger_sequence_number" api:"required"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata        map[string]string `json:"metadata" api:"required"`
	StartingBalance float64           `json:"starting_balance" api:"required"`
	// If the increment resulted in invoice creation, the list of created invoices
	CreatedInvoices []shared.Invoice         `json:"created_invoices" api:"nullable"`
	JSON            incrementLedgerEntryJSON `json:"-"`
}

// incrementLedgerEntryJSON contains the JSON metadata for the struct
// [IncrementLedgerEntry]
type incrementLedgerEntryJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	StartingBalance      apijson.Field
	CreatedInvoices      apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *IncrementLedgerEntry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r incrementLedgerEntryJSON) RawJSON() string {
	return r.raw
}

func (r IncrementLedgerEntry) implementsCustomerCreditLedgerListResponse() {}

func (r IncrementLedgerEntry) implementsCustomerCreditLedgerNewEntryResponse() {}

func (r IncrementLedgerEntry) implementsCustomerCreditLedgerNewEntryByExternalIDResponse() {}

func (r IncrementLedgerEntry) implementsCustomerCreditLedgerListByExternalIDResponse() {}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
type IncrementLedgerEntryActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                        `json:"name" api:"required,nullable"`
	Type IncrementLedgerEntryActorType `json:"type" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string                        `json:"email" api:"nullable"`
	JSON  incrementLedgerEntryActorJSON `json:"-"`
	union IncrementLedgerEntryActorUnion
}

// incrementLedgerEntryActorJSON contains the JSON metadata for the struct
// [IncrementLedgerEntryActor]
type incrementLedgerEntryActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Email       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r incrementLedgerEntryActorJSON) RawJSON() string {
	return r.raw
}

func (r *IncrementLedgerEntryActor) UnmarshalJSON(data []byte) (err error) {
	*r = IncrementLedgerEntryActor{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [IncrementLedgerEntryActorUnion] interface which you can cast
// to the specific types for more type safety.
//
// Possible runtime types of the union are
// [IncrementLedgerEntryActorLedgerEntryUserActor],
// [IncrementLedgerEntryActorLedgerEntryAPIKeyActor].
func (r IncrementLedgerEntryActor) AsUnion() IncrementLedgerEntryActorUnion {
	return r.union
}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
//
// Union satisfied by [IncrementLedgerEntryActorLedgerEntryUserActor] or
// [IncrementLedgerEntryActorLedgerEntryAPIKeyActor].
type IncrementLedgerEntryActorUnion interface {
	implementsIncrementLedgerEntryActor()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*IncrementLedgerEntryActorUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IncrementLedgerEntryActorLedgerEntryUserActor{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(IncrementLedgerEntryActorLedgerEntryAPIKeyActor{}),
		},
	)
}

type IncrementLedgerEntryActorLedgerEntryUserActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string `json:"email" api:"required,nullable"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                                            `json:"name" api:"required,nullable"`
	Type IncrementLedgerEntryActorLedgerEntryUserActorType `json:"type" api:"required"`
	JSON incrementLedgerEntryActorLedgerEntryUserActorJSON `json:"-"`
}

// incrementLedgerEntryActorLedgerEntryUserActorJSON contains the JSON metadata for
// the struct [IncrementLedgerEntryActorLedgerEntryUserActor]
type incrementLedgerEntryActorLedgerEntryUserActorJSON struct {
	ID          apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IncrementLedgerEntryActorLedgerEntryUserActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r incrementLedgerEntryActorLedgerEntryUserActorJSON) RawJSON() string {
	return r.raw
}

func (r IncrementLedgerEntryActorLedgerEntryUserActor) implementsIncrementLedgerEntryActor() {}

type IncrementLedgerEntryActorLedgerEntryUserActorType string

const (
	IncrementLedgerEntryActorLedgerEntryUserActorTypeUser IncrementLedgerEntryActorLedgerEntryUserActorType = "user"
)

func (r IncrementLedgerEntryActorLedgerEntryUserActorType) IsKnown() bool {
	switch r {
	case IncrementLedgerEntryActorLedgerEntryUserActorTypeUser:
		return true
	}
	return false
}

type IncrementLedgerEntryActorLedgerEntryAPIKeyActor struct {
	// The ID of the API key.
	ID string `json:"id" api:"required"`
	// The name given to the API key. Unchanged if the key has since been revoked.
	Name string                                              `json:"name" api:"required,nullable"`
	Type IncrementLedgerEntryActorLedgerEntryAPIKeyActorType `json:"type" api:"required"`
	JSON incrementLedgerEntryActorLedgerEntryAPIKeyActorJSON `json:"-"`
}

// incrementLedgerEntryActorLedgerEntryAPIKeyActorJSON contains the JSON metadata
// for the struct [IncrementLedgerEntryActorLedgerEntryAPIKeyActor]
type incrementLedgerEntryActorLedgerEntryAPIKeyActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *IncrementLedgerEntryActorLedgerEntryAPIKeyActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r incrementLedgerEntryActorLedgerEntryAPIKeyActorJSON) RawJSON() string {
	return r.raw
}

func (r IncrementLedgerEntryActorLedgerEntryAPIKeyActor) implementsIncrementLedgerEntryActor() {}

type IncrementLedgerEntryActorLedgerEntryAPIKeyActorType string

const (
	IncrementLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey IncrementLedgerEntryActorLedgerEntryAPIKeyActorType = "api_key"
)

func (r IncrementLedgerEntryActorLedgerEntryAPIKeyActorType) IsKnown() bool {
	switch r {
	case IncrementLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey:
		return true
	}
	return false
}

type IncrementLedgerEntryActorType string

const (
	IncrementLedgerEntryActorTypeUser   IncrementLedgerEntryActorType = "user"
	IncrementLedgerEntryActorTypeAPIKey IncrementLedgerEntryActorType = "api_key"
)

func (r IncrementLedgerEntryActorType) IsKnown() bool {
	switch r {
	case IncrementLedgerEntryActorTypeUser, IncrementLedgerEntryActorTypeAPIKey:
		return true
	}
	return false
}

type IncrementLedgerEntryEntryStatus string

const (
	IncrementLedgerEntryEntryStatusCommitted IncrementLedgerEntryEntryStatus = "committed"
	IncrementLedgerEntryEntryStatusPending   IncrementLedgerEntryEntryStatus = "pending"
)

func (r IncrementLedgerEntryEntryStatus) IsKnown() bool {
	switch r {
	case IncrementLedgerEntryEntryStatusCommitted, IncrementLedgerEntryEntryStatusPending:
		return true
	}
	return false
}

type IncrementLedgerEntryEntryType string

const (
	IncrementLedgerEntryEntryTypeIncrement IncrementLedgerEntryEntryType = "increment"
)

func (r IncrementLedgerEntryEntryType) IsKnown() bool {
	switch r {
	case IncrementLedgerEntryEntryTypeIncrement:
		return true
	}
	return false
}

type VoidInitiatedLedgerEntry struct {
	ID string `json:"id" api:"required"`
	// The dashboard user or API key that performed the ledger operation, discriminated
	// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
	// usage deduction, expiration, top-up, or commitment true-up.
	Actor                VoidInitiatedLedgerEntryActor       `json:"actor" api:"required,nullable"`
	Amount               float64                             `json:"amount" api:"required"`
	CreatedAt            time.Time                           `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                       `json:"credit_block" api:"required"`
	Currency             string                              `json:"currency" api:"required"`
	Customer             shared.CustomerMinified             `json:"customer" api:"required"`
	Description          string                              `json:"description" api:"required,nullable"`
	EndingBalance        float64                             `json:"ending_balance" api:"required"`
	EntryStatus          VoidInitiatedLedgerEntryEntryStatus `json:"entry_status" api:"required"`
	EntryType            VoidInitiatedLedgerEntryEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                               `json:"ledger_sequence_number" api:"required"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata           map[string]string            `json:"metadata" api:"required"`
	NewBlockExpiryDate time.Time                    `json:"new_block_expiry_date" api:"required" format:"date-time"`
	StartingBalance    float64                      `json:"starting_balance" api:"required"`
	VoidAmount         float64                      `json:"void_amount" api:"required"`
	VoidReason         string                       `json:"void_reason" api:"required,nullable"`
	JSON               voidInitiatedLedgerEntryJSON `json:"-"`
}

// voidInitiatedLedgerEntryJSON contains the JSON metadata for the struct
// [VoidInitiatedLedgerEntry]
type voidInitiatedLedgerEntryJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	NewBlockExpiryDate   apijson.Field
	StartingBalance      apijson.Field
	VoidAmount           apijson.Field
	VoidReason           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *VoidInitiatedLedgerEntry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r voidInitiatedLedgerEntryJSON) RawJSON() string {
	return r.raw
}

func (r VoidInitiatedLedgerEntry) implementsCustomerCreditLedgerListResponse() {}

func (r VoidInitiatedLedgerEntry) implementsCustomerCreditLedgerNewEntryResponse() {}

func (r VoidInitiatedLedgerEntry) implementsCustomerCreditLedgerNewEntryByExternalIDResponse() {}

func (r VoidInitiatedLedgerEntry) implementsCustomerCreditLedgerListByExternalIDResponse() {}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
type VoidInitiatedLedgerEntryActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                            `json:"name" api:"required,nullable"`
	Type VoidInitiatedLedgerEntryActorType `json:"type" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string                            `json:"email" api:"nullable"`
	JSON  voidInitiatedLedgerEntryActorJSON `json:"-"`
	union VoidInitiatedLedgerEntryActorUnion
}

// voidInitiatedLedgerEntryActorJSON contains the JSON metadata for the struct
// [VoidInitiatedLedgerEntryActor]
type voidInitiatedLedgerEntryActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Email       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r voidInitiatedLedgerEntryActorJSON) RawJSON() string {
	return r.raw
}

func (r *VoidInitiatedLedgerEntryActor) UnmarshalJSON(data []byte) (err error) {
	*r = VoidInitiatedLedgerEntryActor{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [VoidInitiatedLedgerEntryActorUnion] interface which you can
// cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [VoidInitiatedLedgerEntryActorLedgerEntryUserActor],
// [VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActor].
func (r VoidInitiatedLedgerEntryActor) AsUnion() VoidInitiatedLedgerEntryActorUnion {
	return r.union
}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
//
// Union satisfied by [VoidInitiatedLedgerEntryActorLedgerEntryUserActor] or
// [VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActor].
type VoidInitiatedLedgerEntryActorUnion interface {
	implementsVoidInitiatedLedgerEntryActor()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*VoidInitiatedLedgerEntryActorUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(VoidInitiatedLedgerEntryActorLedgerEntryUserActor{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActor{}),
		},
	)
}

type VoidInitiatedLedgerEntryActorLedgerEntryUserActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string `json:"email" api:"required,nullable"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                                                `json:"name" api:"required,nullable"`
	Type VoidInitiatedLedgerEntryActorLedgerEntryUserActorType `json:"type" api:"required"`
	JSON voidInitiatedLedgerEntryActorLedgerEntryUserActorJSON `json:"-"`
}

// voidInitiatedLedgerEntryActorLedgerEntryUserActorJSON contains the JSON metadata
// for the struct [VoidInitiatedLedgerEntryActorLedgerEntryUserActor]
type voidInitiatedLedgerEntryActorLedgerEntryUserActorJSON struct {
	ID          apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VoidInitiatedLedgerEntryActorLedgerEntryUserActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r voidInitiatedLedgerEntryActorLedgerEntryUserActorJSON) RawJSON() string {
	return r.raw
}

func (r VoidInitiatedLedgerEntryActorLedgerEntryUserActor) implementsVoidInitiatedLedgerEntryActor() {
}

type VoidInitiatedLedgerEntryActorLedgerEntryUserActorType string

const (
	VoidInitiatedLedgerEntryActorLedgerEntryUserActorTypeUser VoidInitiatedLedgerEntryActorLedgerEntryUserActorType = "user"
)

func (r VoidInitiatedLedgerEntryActorLedgerEntryUserActorType) IsKnown() bool {
	switch r {
	case VoidInitiatedLedgerEntryActorLedgerEntryUserActorTypeUser:
		return true
	}
	return false
}

type VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActor struct {
	// The ID of the API key.
	ID string `json:"id" api:"required"`
	// The name given to the API key. Unchanged if the key has since been revoked.
	Name string                                                  `json:"name" api:"required,nullable"`
	Type VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorType `json:"type" api:"required"`
	JSON voidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorJSON `json:"-"`
}

// voidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorJSON contains the JSON
// metadata for the struct [VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActor]
type voidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r voidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorJSON) RawJSON() string {
	return r.raw
}

func (r VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActor) implementsVoidInitiatedLedgerEntryActor() {
}

type VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorType string

const (
	VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorType = "api_key"
)

func (r VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorType) IsKnown() bool {
	switch r {
	case VoidInitiatedLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey:
		return true
	}
	return false
}

type VoidInitiatedLedgerEntryActorType string

const (
	VoidInitiatedLedgerEntryActorTypeUser   VoidInitiatedLedgerEntryActorType = "user"
	VoidInitiatedLedgerEntryActorTypeAPIKey VoidInitiatedLedgerEntryActorType = "api_key"
)

func (r VoidInitiatedLedgerEntryActorType) IsKnown() bool {
	switch r {
	case VoidInitiatedLedgerEntryActorTypeUser, VoidInitiatedLedgerEntryActorTypeAPIKey:
		return true
	}
	return false
}

type VoidInitiatedLedgerEntryEntryStatus string

const (
	VoidInitiatedLedgerEntryEntryStatusCommitted VoidInitiatedLedgerEntryEntryStatus = "committed"
	VoidInitiatedLedgerEntryEntryStatusPending   VoidInitiatedLedgerEntryEntryStatus = "pending"
)

func (r VoidInitiatedLedgerEntryEntryStatus) IsKnown() bool {
	switch r {
	case VoidInitiatedLedgerEntryEntryStatusCommitted, VoidInitiatedLedgerEntryEntryStatusPending:
		return true
	}
	return false
}

type VoidInitiatedLedgerEntryEntryType string

const (
	VoidInitiatedLedgerEntryEntryTypeVoidInitiated VoidInitiatedLedgerEntryEntryType = "void_initiated"
)

func (r VoidInitiatedLedgerEntryEntryType) IsKnown() bool {
	switch r {
	case VoidInitiatedLedgerEntryEntryTypeVoidInitiated:
		return true
	}
	return false
}

type VoidLedgerEntry struct {
	ID string `json:"id" api:"required"`
	// The dashboard user or API key that performed the ledger operation, discriminated
	// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
	// usage deduction, expiration, top-up, or commitment true-up.
	Actor                VoidLedgerEntryActor       `json:"actor" api:"required,nullable"`
	Amount               float64                    `json:"amount" api:"required"`
	CreatedAt            time.Time                  `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock              `json:"credit_block" api:"required"`
	Currency             string                     `json:"currency" api:"required"`
	Customer             shared.CustomerMinified    `json:"customer" api:"required"`
	Description          string                     `json:"description" api:"required,nullable"`
	EndingBalance        float64                    `json:"ending_balance" api:"required"`
	EntryStatus          VoidLedgerEntryEntryStatus `json:"entry_status" api:"required"`
	EntryType            VoidLedgerEntryEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                      `json:"ledger_sequence_number" api:"required"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata        map[string]string   `json:"metadata" api:"required"`
	StartingBalance float64             `json:"starting_balance" api:"required"`
	VoidAmount      float64             `json:"void_amount" api:"required"`
	VoidReason      string              `json:"void_reason" api:"required,nullable"`
	JSON            voidLedgerEntryJSON `json:"-"`
}

// voidLedgerEntryJSON contains the JSON metadata for the struct [VoidLedgerEntry]
type voidLedgerEntryJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	StartingBalance      apijson.Field
	VoidAmount           apijson.Field
	VoidReason           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *VoidLedgerEntry) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r voidLedgerEntryJSON) RawJSON() string {
	return r.raw
}

func (r VoidLedgerEntry) implementsCustomerCreditLedgerListResponse() {}

func (r VoidLedgerEntry) implementsCustomerCreditLedgerNewEntryResponse() {}

func (r VoidLedgerEntry) implementsCustomerCreditLedgerNewEntryByExternalIDResponse() {}

func (r VoidLedgerEntry) implementsCustomerCreditLedgerListByExternalIDResponse() {}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
type VoidLedgerEntryActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                   `json:"name" api:"required,nullable"`
	Type VoidLedgerEntryActorType `json:"type" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string                   `json:"email" api:"nullable"`
	JSON  voidLedgerEntryActorJSON `json:"-"`
	union VoidLedgerEntryActorUnion
}

// voidLedgerEntryActorJSON contains the JSON metadata for the struct
// [VoidLedgerEntryActor]
type voidLedgerEntryActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	Email       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r voidLedgerEntryActorJSON) RawJSON() string {
	return r.raw
}

func (r *VoidLedgerEntryActor) UnmarshalJSON(data []byte) (err error) {
	*r = VoidLedgerEntryActor{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [VoidLedgerEntryActorUnion] interface which you can cast to
// the specific types for more type safety.
//
// Possible runtime types of the union are
// [VoidLedgerEntryActorLedgerEntryUserActor],
// [VoidLedgerEntryActorLedgerEntryAPIKeyActor].
func (r VoidLedgerEntryActor) AsUnion() VoidLedgerEntryActorUnion {
	return r.union
}

// The dashboard user or API key that performed the ledger operation, discriminated
// by `type`. Null when Orb performed it, such as a scheduled credit allocation,
// usage deduction, expiration, top-up, or commitment true-up.
//
// Union satisfied by [VoidLedgerEntryActorLedgerEntryUserActor] or
// [VoidLedgerEntryActorLedgerEntryAPIKeyActor].
type VoidLedgerEntryActorUnion interface {
	implementsVoidLedgerEntryActor()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*VoidLedgerEntryActorUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(VoidLedgerEntryActorLedgerEntryUserActor{}),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.JSON,
			Type:       reflect.TypeOf(VoidLedgerEntryActorLedgerEntryAPIKeyActor{}),
		},
	)
}

type VoidLedgerEntryActorLedgerEntryUserActor struct {
	// The ID of the dashboard user.
	ID string `json:"id" api:"required"`
	// The user's email address. Null when the action was taken by Orb support or no
	// email is on record.
	Email string `json:"email" api:"required,nullable"`
	// The user's name, or `Orb Support` when the action was taken by Orb support.
	Name string                                       `json:"name" api:"required,nullable"`
	Type VoidLedgerEntryActorLedgerEntryUserActorType `json:"type" api:"required"`
	JSON voidLedgerEntryActorLedgerEntryUserActorJSON `json:"-"`
}

// voidLedgerEntryActorLedgerEntryUserActorJSON contains the JSON metadata for the
// struct [VoidLedgerEntryActorLedgerEntryUserActor]
type voidLedgerEntryActorLedgerEntryUserActorJSON struct {
	ID          apijson.Field
	Email       apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VoidLedgerEntryActorLedgerEntryUserActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r voidLedgerEntryActorLedgerEntryUserActorJSON) RawJSON() string {
	return r.raw
}

func (r VoidLedgerEntryActorLedgerEntryUserActor) implementsVoidLedgerEntryActor() {}

type VoidLedgerEntryActorLedgerEntryUserActorType string

const (
	VoidLedgerEntryActorLedgerEntryUserActorTypeUser VoidLedgerEntryActorLedgerEntryUserActorType = "user"
)

func (r VoidLedgerEntryActorLedgerEntryUserActorType) IsKnown() bool {
	switch r {
	case VoidLedgerEntryActorLedgerEntryUserActorTypeUser:
		return true
	}
	return false
}

type VoidLedgerEntryActorLedgerEntryAPIKeyActor struct {
	// The ID of the API key.
	ID string `json:"id" api:"required"`
	// The name given to the API key. Unchanged if the key has since been revoked.
	Name string                                         `json:"name" api:"required,nullable"`
	Type VoidLedgerEntryActorLedgerEntryAPIKeyActorType `json:"type" api:"required"`
	JSON voidLedgerEntryActorLedgerEntryAPIKeyActorJSON `json:"-"`
}

// voidLedgerEntryActorLedgerEntryAPIKeyActorJSON contains the JSON metadata for
// the struct [VoidLedgerEntryActorLedgerEntryAPIKeyActor]
type voidLedgerEntryActorLedgerEntryAPIKeyActorJSON struct {
	ID          apijson.Field
	Name        apijson.Field
	Type        apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *VoidLedgerEntryActorLedgerEntryAPIKeyActor) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r voidLedgerEntryActorLedgerEntryAPIKeyActorJSON) RawJSON() string {
	return r.raw
}

func (r VoidLedgerEntryActorLedgerEntryAPIKeyActor) implementsVoidLedgerEntryActor() {}

type VoidLedgerEntryActorLedgerEntryAPIKeyActorType string

const (
	VoidLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey VoidLedgerEntryActorLedgerEntryAPIKeyActorType = "api_key"
)

func (r VoidLedgerEntryActorLedgerEntryAPIKeyActorType) IsKnown() bool {
	switch r {
	case VoidLedgerEntryActorLedgerEntryAPIKeyActorTypeAPIKey:
		return true
	}
	return false
}

type VoidLedgerEntryActorType string

const (
	VoidLedgerEntryActorTypeUser   VoidLedgerEntryActorType = "user"
	VoidLedgerEntryActorTypeAPIKey VoidLedgerEntryActorType = "api_key"
)

func (r VoidLedgerEntryActorType) IsKnown() bool {
	switch r {
	case VoidLedgerEntryActorTypeUser, VoidLedgerEntryActorTypeAPIKey:
		return true
	}
	return false
}

type VoidLedgerEntryEntryStatus string

const (
	VoidLedgerEntryEntryStatusCommitted VoidLedgerEntryEntryStatus = "committed"
	VoidLedgerEntryEntryStatusPending   VoidLedgerEntryEntryStatus = "pending"
)

func (r VoidLedgerEntryEntryStatus) IsKnown() bool {
	switch r {
	case VoidLedgerEntryEntryStatusCommitted, VoidLedgerEntryEntryStatusPending:
		return true
	}
	return false
}

type VoidLedgerEntryEntryType string

const (
	VoidLedgerEntryEntryTypeVoid VoidLedgerEntryEntryType = "void"
)

func (r VoidLedgerEntryEntryType) IsKnown() bool {
	switch r {
	case VoidLedgerEntryEntryTypeVoid:
		return true
	}
	return false
}

// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
// credits within Orb.
type CustomerCreditLedgerListResponse struct {
	ID string `json:"id" api:"required"`
	// This field can have the runtime type of [IncrementLedgerEntryActor],
	// [DecrementLedgerEntryActor], [ExpirationChangeLedgerEntryActor],
	// [CreditBlockExpiryLedgerEntryActor], [VoidLedgerEntryActor],
	// [VoidInitiatedLedgerEntryActor], [AmendmentLedgerEntryActor].
	Actor                interface{}                                 `json:"actor" api:"required"`
	Amount               float64                                     `json:"amount" api:"required"`
	CreatedAt            time.Time                                   `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                               `json:"credit_block" api:"required"`
	Currency             string                                      `json:"currency" api:"required"`
	Customer             shared.CustomerMinified                     `json:"customer" api:"required"`
	Description          string                                      `json:"description" api:"required,nullable"`
	EndingBalance        float64                                     `json:"ending_balance" api:"required"`
	EntryStatus          CustomerCreditLedgerListResponseEntryStatus `json:"entry_status" api:"required"`
	EntryType            CustomerCreditLedgerListResponseEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                                       `json:"ledger_sequence_number" api:"required"`
	// This field can have the runtime type of [map[string]string].
	Metadata        interface{} `json:"metadata" api:"required"`
	StartingBalance float64     `json:"starting_balance" api:"required"`
	// This field can have the runtime type of [[]shared.Invoice].
	CreatedInvoices interface{} `json:"created_invoices"`
	// This field is deprecated and will always be null. Decrements are not associated
	// with individual events.
	//
	// Deprecated: deprecated
	EventID            string                               `json:"event_id" api:"nullable"`
	InvoiceID          string                               `json:"invoice_id" api:"nullable"`
	NewBlockExpiryDate time.Time                            `json:"new_block_expiry_date" api:"nullable" format:"date-time"`
	PriceID            string                               `json:"price_id" api:"nullable"`
	VoidAmount         float64                              `json:"void_amount"`
	VoidReason         string                               `json:"void_reason" api:"nullable"`
	JSON               customerCreditLedgerListResponseJSON `json:"-"`
	union              CustomerCreditLedgerListResponseUnion
}

// customerCreditLedgerListResponseJSON contains the JSON metadata for the struct
// [CustomerCreditLedgerListResponse]
type customerCreditLedgerListResponseJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	StartingBalance      apijson.Field
	CreatedInvoices      apijson.Field
	EventID              apijson.Field
	InvoiceID            apijson.Field
	NewBlockExpiryDate   apijson.Field
	PriceID              apijson.Field
	VoidAmount           apijson.Field
	VoidReason           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r customerCreditLedgerListResponseJSON) RawJSON() string {
	return r.raw
}

func (r *CustomerCreditLedgerListResponse) UnmarshalJSON(data []byte) (err error) {
	*r = CustomerCreditLedgerListResponse{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [CustomerCreditLedgerListResponseUnion] interface which you
// can cast to the specific types for more type safety.
//
// Possible runtime types of the union are [IncrementLedgerEntry],
// [DecrementLedgerEntry], [ExpirationChangeLedgerEntry],
// [CreditBlockExpiryLedgerEntry], [VoidLedgerEntry], [VoidInitiatedLedgerEntry],
// [AmendmentLedgerEntry].
func (r CustomerCreditLedgerListResponse) AsUnion() CustomerCreditLedgerListResponseUnion {
	return r.union
}

// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
// credits within Orb.
//
// Union satisfied by [IncrementLedgerEntry], [DecrementLedgerEntry],
// [ExpirationChangeLedgerEntry], [CreditBlockExpiryLedgerEntry],
// [VoidLedgerEntry], [VoidInitiatedLedgerEntry] or [AmendmentLedgerEntry].
type CustomerCreditLedgerListResponseUnion interface {
	implementsCustomerCreditLedgerListResponse()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*CustomerCreditLedgerListResponseUnion)(nil)).Elem(),
		"entry_type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(IncrementLedgerEntry{}),
			DiscriminatorValue: "increment",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DecrementLedgerEntry{}),
			DiscriminatorValue: "decrement",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ExpirationChangeLedgerEntry{}),
			DiscriminatorValue: "expiration_change",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditBlockExpiryLedgerEntry{}),
			DiscriminatorValue: "credit_block_expiry",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(VoidLedgerEntry{}),
			DiscriminatorValue: "void",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(VoidInitiatedLedgerEntry{}),
			DiscriminatorValue: "void_initiated",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(AmendmentLedgerEntry{}),
			DiscriminatorValue: "amendment",
		},
	)
}

type CustomerCreditLedgerListResponseEntryStatus string

const (
	CustomerCreditLedgerListResponseEntryStatusCommitted CustomerCreditLedgerListResponseEntryStatus = "committed"
	CustomerCreditLedgerListResponseEntryStatusPending   CustomerCreditLedgerListResponseEntryStatus = "pending"
)

func (r CustomerCreditLedgerListResponseEntryStatus) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerListResponseEntryStatusCommitted, CustomerCreditLedgerListResponseEntryStatusPending:
		return true
	}
	return false
}

type CustomerCreditLedgerListResponseEntryType string

const (
	CustomerCreditLedgerListResponseEntryTypeIncrement         CustomerCreditLedgerListResponseEntryType = "increment"
	CustomerCreditLedgerListResponseEntryTypeDecrement         CustomerCreditLedgerListResponseEntryType = "decrement"
	CustomerCreditLedgerListResponseEntryTypeExpirationChange  CustomerCreditLedgerListResponseEntryType = "expiration_change"
	CustomerCreditLedgerListResponseEntryTypeCreditBlockExpiry CustomerCreditLedgerListResponseEntryType = "credit_block_expiry"
	CustomerCreditLedgerListResponseEntryTypeVoid              CustomerCreditLedgerListResponseEntryType = "void"
	CustomerCreditLedgerListResponseEntryTypeVoidInitiated     CustomerCreditLedgerListResponseEntryType = "void_initiated"
	CustomerCreditLedgerListResponseEntryTypeAmendment         CustomerCreditLedgerListResponseEntryType = "amendment"
)

func (r CustomerCreditLedgerListResponseEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerListResponseEntryTypeIncrement, CustomerCreditLedgerListResponseEntryTypeDecrement, CustomerCreditLedgerListResponseEntryTypeExpirationChange, CustomerCreditLedgerListResponseEntryTypeCreditBlockExpiry, CustomerCreditLedgerListResponseEntryTypeVoid, CustomerCreditLedgerListResponseEntryTypeVoidInitiated, CustomerCreditLedgerListResponseEntryTypeAmendment:
		return true
	}
	return false
}

// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
// credits within Orb.
type CustomerCreditLedgerNewEntryResponse struct {
	ID string `json:"id" api:"required"`
	// This field can have the runtime type of [IncrementLedgerEntryActor],
	// [DecrementLedgerEntryActor], [ExpirationChangeLedgerEntryActor],
	// [CreditBlockExpiryLedgerEntryActor], [VoidLedgerEntryActor],
	// [VoidInitiatedLedgerEntryActor], [AmendmentLedgerEntryActor].
	Actor                interface{}                                     `json:"actor" api:"required"`
	Amount               float64                                         `json:"amount" api:"required"`
	CreatedAt            time.Time                                       `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                                   `json:"credit_block" api:"required"`
	Currency             string                                          `json:"currency" api:"required"`
	Customer             shared.CustomerMinified                         `json:"customer" api:"required"`
	Description          string                                          `json:"description" api:"required,nullable"`
	EndingBalance        float64                                         `json:"ending_balance" api:"required"`
	EntryStatus          CustomerCreditLedgerNewEntryResponseEntryStatus `json:"entry_status" api:"required"`
	EntryType            CustomerCreditLedgerNewEntryResponseEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                                           `json:"ledger_sequence_number" api:"required"`
	// This field can have the runtime type of [map[string]string].
	Metadata        interface{} `json:"metadata" api:"required"`
	StartingBalance float64     `json:"starting_balance" api:"required"`
	// This field can have the runtime type of [[]shared.Invoice].
	CreatedInvoices interface{} `json:"created_invoices"`
	// This field is deprecated and will always be null. Decrements are not associated
	// with individual events.
	//
	// Deprecated: deprecated
	EventID            string                                   `json:"event_id" api:"nullable"`
	InvoiceID          string                                   `json:"invoice_id" api:"nullable"`
	NewBlockExpiryDate time.Time                                `json:"new_block_expiry_date" api:"nullable" format:"date-time"`
	PriceID            string                                   `json:"price_id" api:"nullable"`
	VoidAmount         float64                                  `json:"void_amount"`
	VoidReason         string                                   `json:"void_reason" api:"nullable"`
	JSON               customerCreditLedgerNewEntryResponseJSON `json:"-"`
	union              CustomerCreditLedgerNewEntryResponseUnion
}

// customerCreditLedgerNewEntryResponseJSON contains the JSON metadata for the
// struct [CustomerCreditLedgerNewEntryResponse]
type customerCreditLedgerNewEntryResponseJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	StartingBalance      apijson.Field
	CreatedInvoices      apijson.Field
	EventID              apijson.Field
	InvoiceID            apijson.Field
	NewBlockExpiryDate   apijson.Field
	PriceID              apijson.Field
	VoidAmount           apijson.Field
	VoidReason           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r customerCreditLedgerNewEntryResponseJSON) RawJSON() string {
	return r.raw
}

func (r *CustomerCreditLedgerNewEntryResponse) UnmarshalJSON(data []byte) (err error) {
	*r = CustomerCreditLedgerNewEntryResponse{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [CustomerCreditLedgerNewEntryResponseUnion] interface which
// you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are [IncrementLedgerEntry],
// [DecrementLedgerEntry], [ExpirationChangeLedgerEntry],
// [CreditBlockExpiryLedgerEntry], [VoidLedgerEntry], [VoidInitiatedLedgerEntry],
// [AmendmentLedgerEntry].
func (r CustomerCreditLedgerNewEntryResponse) AsUnion() CustomerCreditLedgerNewEntryResponseUnion {
	return r.union
}

// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
// credits within Orb.
//
// Union satisfied by [IncrementLedgerEntry], [DecrementLedgerEntry],
// [ExpirationChangeLedgerEntry], [CreditBlockExpiryLedgerEntry],
// [VoidLedgerEntry], [VoidInitiatedLedgerEntry] or [AmendmentLedgerEntry].
type CustomerCreditLedgerNewEntryResponseUnion interface {
	implementsCustomerCreditLedgerNewEntryResponse()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*CustomerCreditLedgerNewEntryResponseUnion)(nil)).Elem(),
		"entry_type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(IncrementLedgerEntry{}),
			DiscriminatorValue: "increment",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DecrementLedgerEntry{}),
			DiscriminatorValue: "decrement",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ExpirationChangeLedgerEntry{}),
			DiscriminatorValue: "expiration_change",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditBlockExpiryLedgerEntry{}),
			DiscriminatorValue: "credit_block_expiry",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(VoidLedgerEntry{}),
			DiscriminatorValue: "void",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(VoidInitiatedLedgerEntry{}),
			DiscriminatorValue: "void_initiated",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(AmendmentLedgerEntry{}),
			DiscriminatorValue: "amendment",
		},
	)
}

type CustomerCreditLedgerNewEntryResponseEntryStatus string

const (
	CustomerCreditLedgerNewEntryResponseEntryStatusCommitted CustomerCreditLedgerNewEntryResponseEntryStatus = "committed"
	CustomerCreditLedgerNewEntryResponseEntryStatusPending   CustomerCreditLedgerNewEntryResponseEntryStatus = "pending"
)

func (r CustomerCreditLedgerNewEntryResponseEntryStatus) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryResponseEntryStatusCommitted, CustomerCreditLedgerNewEntryResponseEntryStatusPending:
		return true
	}
	return false
}

type CustomerCreditLedgerNewEntryResponseEntryType string

const (
	CustomerCreditLedgerNewEntryResponseEntryTypeIncrement         CustomerCreditLedgerNewEntryResponseEntryType = "increment"
	CustomerCreditLedgerNewEntryResponseEntryTypeDecrement         CustomerCreditLedgerNewEntryResponseEntryType = "decrement"
	CustomerCreditLedgerNewEntryResponseEntryTypeExpirationChange  CustomerCreditLedgerNewEntryResponseEntryType = "expiration_change"
	CustomerCreditLedgerNewEntryResponseEntryTypeCreditBlockExpiry CustomerCreditLedgerNewEntryResponseEntryType = "credit_block_expiry"
	CustomerCreditLedgerNewEntryResponseEntryTypeVoid              CustomerCreditLedgerNewEntryResponseEntryType = "void"
	CustomerCreditLedgerNewEntryResponseEntryTypeVoidInitiated     CustomerCreditLedgerNewEntryResponseEntryType = "void_initiated"
	CustomerCreditLedgerNewEntryResponseEntryTypeAmendment         CustomerCreditLedgerNewEntryResponseEntryType = "amendment"
)

func (r CustomerCreditLedgerNewEntryResponseEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryResponseEntryTypeIncrement, CustomerCreditLedgerNewEntryResponseEntryTypeDecrement, CustomerCreditLedgerNewEntryResponseEntryTypeExpirationChange, CustomerCreditLedgerNewEntryResponseEntryTypeCreditBlockExpiry, CustomerCreditLedgerNewEntryResponseEntryTypeVoid, CustomerCreditLedgerNewEntryResponseEntryTypeVoidInitiated, CustomerCreditLedgerNewEntryResponseEntryTypeAmendment:
		return true
	}
	return false
}

// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
// credits within Orb.
type CustomerCreditLedgerNewEntryByExternalIDResponse struct {
	ID string `json:"id" api:"required"`
	// This field can have the runtime type of [IncrementLedgerEntryActor],
	// [DecrementLedgerEntryActor], [ExpirationChangeLedgerEntryActor],
	// [CreditBlockExpiryLedgerEntryActor], [VoidLedgerEntryActor],
	// [VoidInitiatedLedgerEntryActor], [AmendmentLedgerEntryActor].
	Actor                interface{}                                                 `json:"actor" api:"required"`
	Amount               float64                                                     `json:"amount" api:"required"`
	CreatedAt            time.Time                                                   `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                                               `json:"credit_block" api:"required"`
	Currency             string                                                      `json:"currency" api:"required"`
	Customer             shared.CustomerMinified                                     `json:"customer" api:"required"`
	Description          string                                                      `json:"description" api:"required,nullable"`
	EndingBalance        float64                                                     `json:"ending_balance" api:"required"`
	EntryStatus          CustomerCreditLedgerNewEntryByExternalIDResponseEntryStatus `json:"entry_status" api:"required"`
	EntryType            CustomerCreditLedgerNewEntryByExternalIDResponseEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                                                       `json:"ledger_sequence_number" api:"required"`
	// This field can have the runtime type of [map[string]string].
	Metadata        interface{} `json:"metadata" api:"required"`
	StartingBalance float64     `json:"starting_balance" api:"required"`
	// This field can have the runtime type of [[]shared.Invoice].
	CreatedInvoices interface{} `json:"created_invoices"`
	// This field is deprecated and will always be null. Decrements are not associated
	// with individual events.
	//
	// Deprecated: deprecated
	EventID            string                                               `json:"event_id" api:"nullable"`
	InvoiceID          string                                               `json:"invoice_id" api:"nullable"`
	NewBlockExpiryDate time.Time                                            `json:"new_block_expiry_date" api:"nullable" format:"date-time"`
	PriceID            string                                               `json:"price_id" api:"nullable"`
	VoidAmount         float64                                              `json:"void_amount"`
	VoidReason         string                                               `json:"void_reason" api:"nullable"`
	JSON               customerCreditLedgerNewEntryByExternalIDResponseJSON `json:"-"`
	union              CustomerCreditLedgerNewEntryByExternalIDResponseUnion
}

// customerCreditLedgerNewEntryByExternalIDResponseJSON contains the JSON metadata
// for the struct [CustomerCreditLedgerNewEntryByExternalIDResponse]
type customerCreditLedgerNewEntryByExternalIDResponseJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	StartingBalance      apijson.Field
	CreatedInvoices      apijson.Field
	EventID              apijson.Field
	InvoiceID            apijson.Field
	NewBlockExpiryDate   apijson.Field
	PriceID              apijson.Field
	VoidAmount           apijson.Field
	VoidReason           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r customerCreditLedgerNewEntryByExternalIDResponseJSON) RawJSON() string {
	return r.raw
}

func (r *CustomerCreditLedgerNewEntryByExternalIDResponse) UnmarshalJSON(data []byte) (err error) {
	*r = CustomerCreditLedgerNewEntryByExternalIDResponse{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [CustomerCreditLedgerNewEntryByExternalIDResponseUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are [IncrementLedgerEntry],
// [DecrementLedgerEntry], [ExpirationChangeLedgerEntry],
// [CreditBlockExpiryLedgerEntry], [VoidLedgerEntry], [VoidInitiatedLedgerEntry],
// [AmendmentLedgerEntry].
func (r CustomerCreditLedgerNewEntryByExternalIDResponse) AsUnion() CustomerCreditLedgerNewEntryByExternalIDResponseUnion {
	return r.union
}

// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
// credits within Orb.
//
// Union satisfied by [IncrementLedgerEntry], [DecrementLedgerEntry],
// [ExpirationChangeLedgerEntry], [CreditBlockExpiryLedgerEntry],
// [VoidLedgerEntry], [VoidInitiatedLedgerEntry] or [AmendmentLedgerEntry].
type CustomerCreditLedgerNewEntryByExternalIDResponseUnion interface {
	implementsCustomerCreditLedgerNewEntryByExternalIDResponse()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*CustomerCreditLedgerNewEntryByExternalIDResponseUnion)(nil)).Elem(),
		"entry_type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(IncrementLedgerEntry{}),
			DiscriminatorValue: "increment",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DecrementLedgerEntry{}),
			DiscriminatorValue: "decrement",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ExpirationChangeLedgerEntry{}),
			DiscriminatorValue: "expiration_change",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditBlockExpiryLedgerEntry{}),
			DiscriminatorValue: "credit_block_expiry",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(VoidLedgerEntry{}),
			DiscriminatorValue: "void",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(VoidInitiatedLedgerEntry{}),
			DiscriminatorValue: "void_initiated",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(AmendmentLedgerEntry{}),
			DiscriminatorValue: "amendment",
		},
	)
}

type CustomerCreditLedgerNewEntryByExternalIDResponseEntryStatus string

const (
	CustomerCreditLedgerNewEntryByExternalIDResponseEntryStatusCommitted CustomerCreditLedgerNewEntryByExternalIDResponseEntryStatus = "committed"
	CustomerCreditLedgerNewEntryByExternalIDResponseEntryStatusPending   CustomerCreditLedgerNewEntryByExternalIDResponseEntryStatus = "pending"
)

func (r CustomerCreditLedgerNewEntryByExternalIDResponseEntryStatus) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDResponseEntryStatusCommitted, CustomerCreditLedgerNewEntryByExternalIDResponseEntryStatusPending:
		return true
	}
	return false
}

type CustomerCreditLedgerNewEntryByExternalIDResponseEntryType string

const (
	CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeIncrement         CustomerCreditLedgerNewEntryByExternalIDResponseEntryType = "increment"
	CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeDecrement         CustomerCreditLedgerNewEntryByExternalIDResponseEntryType = "decrement"
	CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeExpirationChange  CustomerCreditLedgerNewEntryByExternalIDResponseEntryType = "expiration_change"
	CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeCreditBlockExpiry CustomerCreditLedgerNewEntryByExternalIDResponseEntryType = "credit_block_expiry"
	CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeVoid              CustomerCreditLedgerNewEntryByExternalIDResponseEntryType = "void"
	CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeVoidInitiated     CustomerCreditLedgerNewEntryByExternalIDResponseEntryType = "void_initiated"
	CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeAmendment         CustomerCreditLedgerNewEntryByExternalIDResponseEntryType = "amendment"
)

func (r CustomerCreditLedgerNewEntryByExternalIDResponseEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeIncrement, CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeDecrement, CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeExpirationChange, CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeCreditBlockExpiry, CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeVoid, CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeVoidInitiated, CustomerCreditLedgerNewEntryByExternalIDResponseEntryTypeAmendment:
		return true
	}
	return false
}

// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
// credits within Orb.
type CustomerCreditLedgerListByExternalIDResponse struct {
	ID string `json:"id" api:"required"`
	// This field can have the runtime type of [IncrementLedgerEntryActor],
	// [DecrementLedgerEntryActor], [ExpirationChangeLedgerEntryActor],
	// [CreditBlockExpiryLedgerEntryActor], [VoidLedgerEntryActor],
	// [VoidInitiatedLedgerEntryActor], [AmendmentLedgerEntryActor].
	Actor                interface{}                                             `json:"actor" api:"required"`
	Amount               float64                                                 `json:"amount" api:"required"`
	CreatedAt            time.Time                                               `json:"created_at" api:"required" format:"date-time"`
	CreditBlock          AffectedBlock                                           `json:"credit_block" api:"required"`
	Currency             string                                                  `json:"currency" api:"required"`
	Customer             shared.CustomerMinified                                 `json:"customer" api:"required"`
	Description          string                                                  `json:"description" api:"required,nullable"`
	EndingBalance        float64                                                 `json:"ending_balance" api:"required"`
	EntryStatus          CustomerCreditLedgerListByExternalIDResponseEntryStatus `json:"entry_status" api:"required"`
	EntryType            CustomerCreditLedgerListByExternalIDResponseEntryType   `json:"entry_type" api:"required"`
	LedgerSequenceNumber int64                                                   `json:"ledger_sequence_number" api:"required"`
	// This field can have the runtime type of [map[string]string].
	Metadata        interface{} `json:"metadata" api:"required"`
	StartingBalance float64     `json:"starting_balance" api:"required"`
	// This field can have the runtime type of [[]shared.Invoice].
	CreatedInvoices interface{} `json:"created_invoices"`
	// This field is deprecated and will always be null. Decrements are not associated
	// with individual events.
	//
	// Deprecated: deprecated
	EventID            string                                           `json:"event_id" api:"nullable"`
	InvoiceID          string                                           `json:"invoice_id" api:"nullable"`
	NewBlockExpiryDate time.Time                                        `json:"new_block_expiry_date" api:"nullable" format:"date-time"`
	PriceID            string                                           `json:"price_id" api:"nullable"`
	VoidAmount         float64                                          `json:"void_amount"`
	VoidReason         string                                           `json:"void_reason" api:"nullable"`
	JSON               customerCreditLedgerListByExternalIDResponseJSON `json:"-"`
	union              CustomerCreditLedgerListByExternalIDResponseUnion
}

// customerCreditLedgerListByExternalIDResponseJSON contains the JSON metadata for
// the struct [CustomerCreditLedgerListByExternalIDResponse]
type customerCreditLedgerListByExternalIDResponseJSON struct {
	ID                   apijson.Field
	Actor                apijson.Field
	Amount               apijson.Field
	CreatedAt            apijson.Field
	CreditBlock          apijson.Field
	Currency             apijson.Field
	Customer             apijson.Field
	Description          apijson.Field
	EndingBalance        apijson.Field
	EntryStatus          apijson.Field
	EntryType            apijson.Field
	LedgerSequenceNumber apijson.Field
	Metadata             apijson.Field
	StartingBalance      apijson.Field
	CreatedInvoices      apijson.Field
	EventID              apijson.Field
	InvoiceID            apijson.Field
	NewBlockExpiryDate   apijson.Field
	PriceID              apijson.Field
	VoidAmount           apijson.Field
	VoidReason           apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r customerCreditLedgerListByExternalIDResponseJSON) RawJSON() string {
	return r.raw
}

func (r *CustomerCreditLedgerListByExternalIDResponse) UnmarshalJSON(data []byte) (err error) {
	*r = CustomerCreditLedgerListByExternalIDResponse{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [CustomerCreditLedgerListByExternalIDResponseUnion] interface
// which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are [IncrementLedgerEntry],
// [DecrementLedgerEntry], [ExpirationChangeLedgerEntry],
// [CreditBlockExpiryLedgerEntry], [VoidLedgerEntry], [VoidInitiatedLedgerEntry],
// [AmendmentLedgerEntry].
func (r CustomerCreditLedgerListByExternalIDResponse) AsUnion() CustomerCreditLedgerListByExternalIDResponseUnion {
	return r.union
}

// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
// credits within Orb.
//
// Union satisfied by [IncrementLedgerEntry], [DecrementLedgerEntry],
// [ExpirationChangeLedgerEntry], [CreditBlockExpiryLedgerEntry],
// [VoidLedgerEntry], [VoidInitiatedLedgerEntry] or [AmendmentLedgerEntry].
type CustomerCreditLedgerListByExternalIDResponseUnion interface {
	implementsCustomerCreditLedgerListByExternalIDResponse()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*CustomerCreditLedgerListByExternalIDResponseUnion)(nil)).Elem(),
		"entry_type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(IncrementLedgerEntry{}),
			DiscriminatorValue: "increment",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(DecrementLedgerEntry{}),
			DiscriminatorValue: "decrement",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(ExpirationChangeLedgerEntry{}),
			DiscriminatorValue: "expiration_change",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(CreditBlockExpiryLedgerEntry{}),
			DiscriminatorValue: "credit_block_expiry",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(VoidLedgerEntry{}),
			DiscriminatorValue: "void",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(VoidInitiatedLedgerEntry{}),
			DiscriminatorValue: "void_initiated",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(AmendmentLedgerEntry{}),
			DiscriminatorValue: "amendment",
		},
	)
}

type CustomerCreditLedgerListByExternalIDResponseEntryStatus string

const (
	CustomerCreditLedgerListByExternalIDResponseEntryStatusCommitted CustomerCreditLedgerListByExternalIDResponseEntryStatus = "committed"
	CustomerCreditLedgerListByExternalIDResponseEntryStatusPending   CustomerCreditLedgerListByExternalIDResponseEntryStatus = "pending"
)

func (r CustomerCreditLedgerListByExternalIDResponseEntryStatus) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerListByExternalIDResponseEntryStatusCommitted, CustomerCreditLedgerListByExternalIDResponseEntryStatusPending:
		return true
	}
	return false
}

type CustomerCreditLedgerListByExternalIDResponseEntryType string

const (
	CustomerCreditLedgerListByExternalIDResponseEntryTypeIncrement         CustomerCreditLedgerListByExternalIDResponseEntryType = "increment"
	CustomerCreditLedgerListByExternalIDResponseEntryTypeDecrement         CustomerCreditLedgerListByExternalIDResponseEntryType = "decrement"
	CustomerCreditLedgerListByExternalIDResponseEntryTypeExpirationChange  CustomerCreditLedgerListByExternalIDResponseEntryType = "expiration_change"
	CustomerCreditLedgerListByExternalIDResponseEntryTypeCreditBlockExpiry CustomerCreditLedgerListByExternalIDResponseEntryType = "credit_block_expiry"
	CustomerCreditLedgerListByExternalIDResponseEntryTypeVoid              CustomerCreditLedgerListByExternalIDResponseEntryType = "void"
	CustomerCreditLedgerListByExternalIDResponseEntryTypeVoidInitiated     CustomerCreditLedgerListByExternalIDResponseEntryType = "void_initiated"
	CustomerCreditLedgerListByExternalIDResponseEntryTypeAmendment         CustomerCreditLedgerListByExternalIDResponseEntryType = "amendment"
)

func (r CustomerCreditLedgerListByExternalIDResponseEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerListByExternalIDResponseEntryTypeIncrement, CustomerCreditLedgerListByExternalIDResponseEntryTypeDecrement, CustomerCreditLedgerListByExternalIDResponseEntryTypeExpirationChange, CustomerCreditLedgerListByExternalIDResponseEntryTypeCreditBlockExpiry, CustomerCreditLedgerListByExternalIDResponseEntryTypeVoid, CustomerCreditLedgerListByExternalIDResponseEntryTypeVoidInitiated, CustomerCreditLedgerListByExternalIDResponseEntryTypeAmendment:
		return true
	}
	return false
}

type CustomerCreditLedgerListParams struct {
	CreatedAtGt  param.Field[time.Time] `query:"created_at[gt]" format:"date-time"`
	CreatedAtGte param.Field[time.Time] `query:"created_at[gte]" format:"date-time"`
	CreatedAtLt  param.Field[time.Time] `query:"created_at[lt]" format:"date-time"`
	CreatedAtLte param.Field[time.Time] `query:"created_at[lte]" format:"date-time"`
	// The ledger currency or custom pricing unit to use.
	Currency param.Field[string] `query:"currency"`
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor      param.Field[string]                                    `query:"cursor"`
	EntryStatus param.Field[CustomerCreditLedgerListParamsEntryStatus] `query:"entry_status"`
	EntryType   param.Field[CustomerCreditLedgerListParamsEntryType]   `query:"entry_type"`
	// The number of items to fetch. Defaults to 20.
	Limit         param.Field[int64]  `query:"limit"`
	MinimumAmount param.Field[string] `query:"minimum_amount"`
}

// URLQuery serializes [CustomerCreditLedgerListParams]'s query parameters as
// `url.Values`.
func (r CustomerCreditLedgerListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type CustomerCreditLedgerListParamsEntryStatus string

const (
	CustomerCreditLedgerListParamsEntryStatusCommitted CustomerCreditLedgerListParamsEntryStatus = "committed"
	CustomerCreditLedgerListParamsEntryStatusPending   CustomerCreditLedgerListParamsEntryStatus = "pending"
)

func (r CustomerCreditLedgerListParamsEntryStatus) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerListParamsEntryStatusCommitted, CustomerCreditLedgerListParamsEntryStatusPending:
		return true
	}
	return false
}

type CustomerCreditLedgerListParamsEntryType string

const (
	CustomerCreditLedgerListParamsEntryTypeIncrement         CustomerCreditLedgerListParamsEntryType = "increment"
	CustomerCreditLedgerListParamsEntryTypeDecrement         CustomerCreditLedgerListParamsEntryType = "decrement"
	CustomerCreditLedgerListParamsEntryTypeExpirationChange  CustomerCreditLedgerListParamsEntryType = "expiration_change"
	CustomerCreditLedgerListParamsEntryTypeCreditBlockExpiry CustomerCreditLedgerListParamsEntryType = "credit_block_expiry"
	CustomerCreditLedgerListParamsEntryTypeVoid              CustomerCreditLedgerListParamsEntryType = "void"
	CustomerCreditLedgerListParamsEntryTypeVoidInitiated     CustomerCreditLedgerListParamsEntryType = "void_initiated"
	CustomerCreditLedgerListParamsEntryTypeAmendment         CustomerCreditLedgerListParamsEntryType = "amendment"
)

func (r CustomerCreditLedgerListParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerListParamsEntryTypeIncrement, CustomerCreditLedgerListParamsEntryTypeDecrement, CustomerCreditLedgerListParamsEntryTypeExpirationChange, CustomerCreditLedgerListParamsEntryTypeCreditBlockExpiry, CustomerCreditLedgerListParamsEntryTypeVoid, CustomerCreditLedgerListParamsEntryTypeVoidInitiated, CustomerCreditLedgerListParamsEntryTypeAmendment:
		return true
	}
	return false
}

// This interface is a union satisfied by one of the following:
// [CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParams],
// [CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParams],
// [CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParams],
// [CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParams],
// [CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParams].
type CustomerCreditLedgerNewEntryParams interface {
	ImplementsCustomerCreditLedgerNewEntryParams()
}

type CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParams struct {
	// The number of credits to effect. Note that this is required for increment,
	// decrement, void, or undo operations.
	Amount    param.Field[float64]                                                                               `json:"amount" api:"required"`
	EntryType param.Field[CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// An ISO 8601 format date that denotes when this credit balance should become
	// available for use.
	EffectiveDate param.Field[time.Time] `json:"effective_date" format:"date-time"`
	// An ISO 8601 format date that denotes when this credit balance should expire.
	ExpiryDate param.Field[time.Time] `json:"expiry_date" format:"date-time"`
	// Optional filter to specify which items this credit block applies to. If not
	// specified, the block will apply to all items for the pricing unit.
	Filters param.Field[[]CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFilter] `json:"filters"`
	// Passing `invoice_settings` automatically generates an invoice for the newly
	// added credits. If `invoice_settings` is passed, you must specify
	// per_unit_cost_basis, as the calculation of the invoice total is done on that
	// basis.
	InvoiceSettings param.Field[CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsInvoiceSettings] `json:"invoice_settings"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// Can only be specified when entry_type=increment. How much, in the customer's
	// currency, a customer paid for a single credit in this block
	PerUnitCostBasis param.Field[string] `json:"per_unit_cost_basis"`
}

func (r CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryParams() {

}

type CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsEntryTypeIncrement CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsEntryType = "increment"
)

func (r CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsEntryTypeIncrement:
		return true
	}
	return false
}

// A PriceFilter that only allows item_id field for block filters.
type CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFilter struct {
	// The property of the price the block applies to. Only item_id is supported.
	Field param.Field[CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersField] `json:"field" api:"required"`
	// Should prices that match the filter be included or excluded.
	Operator param.Field[CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator] `json:"operator" api:"required"`
	// The IDs or values that match this filter.
	Values param.Field[[]string] `json:"values" api:"required"`
}

func (r CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFilter) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The property of the price the block applies to. Only item_id is supported.
type CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersField string

const (
	CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersFieldItemID CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersField = "item_id"
)

func (r CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersField) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersFieldItemID:
		return true
	}
	return false
}

// Should prices that match the filter be included or excluded.
type CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator string

const (
	CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperatorIncludes CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator = "includes"
	CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperatorExcludes CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator = "excludes"
)

func (r CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperatorIncludes, CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperatorExcludes:
		return true
	}
	return false
}

// Passing `invoice_settings` automatically generates an invoice for the newly
// added credits. If `invoice_settings` is passed, you must specify
// per_unit_cost_basis, as the calculation of the invoice total is done on that
// basis.
type CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsInvoiceSettings struct {
	// Whether the credits purchase invoice should auto collect with the customer's
	// saved payment method.
	AutoCollection param.Field[bool] `json:"auto_collection" api:"required"`
	// An optional custom due date for the invoice. If not set, the due date will be
	// calculated based on the `net_terms` value.
	CustomDueDate param.Field[time.Time] `json:"custom_due_date" format:"date-time"`
	// An ISO 8601 format date that denotes when this invoice should be dated in the
	// customer's timezone. If not provided, the invoice date will default to the
	// credit block's effective date.
	InvoiceDate param.Field[time.Time] `json:"invoice_date" format:"date-time"`
	// The ID of the Item to be used for the invoice line item. If not provided, a
	// default 'Credits' item will be used.
	ItemID param.Field[string] `json:"item_id"`
	// If true, the new credits purchase invoice will be marked as paid.
	MarkAsPaid param.Field[bool] `json:"mark_as_paid"`
	// An optional memo to display on the invoice.
	Memo param.Field[string] `json:"memo"`
	// The number of days until the invoice is due, counting the start date as day 1,
	// so net 30 from October 1 is due October 30. The account's
	// [due date calculation method](/invoicing/payments#configuring-net-terms-and-collection-behavior)
	// sets whether the start date is the invoice date or the issuance date. A value of
	// '0' here represents that the invoice is due on issue. You must set either
	// `net_terms` or `custom_due_date`, but not both.
	NetTerms param.Field[int64] `json:"net_terms"`
	// An optional external ID to associate with the payment. Only applicable when
	// `mark_as_paid` is true.
	PaymentExternalID param.Field[string] `json:"payment_external_id"`
	// If true, the new credit block will require that the corresponding invoice is
	// paid before it can be drawn down from.
	RequireSuccessfulPayment param.Field[bool] `json:"require_successful_payment"`
}

func (r CustomerCreditLedgerNewEntryParamsAddIncrementCreditLedgerEntryRequestParamsInvoiceSettings) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParams struct {
	// The number of credits to effect. Note that this is required for increment,
	// decrement, void, or undo operations.
	Amount    param.Field[float64]                                                                               `json:"amount" api:"required"`
	EntryType param.Field[CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
}

func (r CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryParams() {

}

type CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParamsEntryTypeDecrement CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParamsEntryType = "decrement"
)

func (r CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryParamsAddDecrementCreditLedgerEntryRequestParamsEntryTypeDecrement:
		return true
	}
	return false
}

type CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParams struct {
	EntryType param.Field[CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// A date (specified in YYYY-MM-DD format) used for expiration change, denoting
	// when credits transferred (as part of a partial block expiration) should expire.
	// This date must be on or after the effective date of the credit block.
	TargetExpiryDate param.Field[time.Time] `json:"target_expiry_date" api:"required" format:"date"`
	// The number of credits to effect. Note that this is required for increment,
	// decrement, void, or undo operations.
	Amount param.Field[float64] `json:"amount"`
	// The ID of the block affected by an expiration_change, used to differentiate
	// between multiple blocks with the same `expiry_date`.
	BlockID param.Field[string] `json:"block_id"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// An ISO 8601 format date that identifies the origination credit block to expire
	ExpiryDate param.Field[time.Time] `json:"expiry_date" format:"date-time"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
}

func (r CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryParams() {

}

type CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryTypeExpirationChange CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryType = "expiration_change"
)

func (r CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryTypeExpirationChange:
		return true
	}
	return false
}

type CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParams struct {
	// The number of credits to effect. Note that this is required for increment,
	// decrement, void, or undo operations.
	Amount param.Field[float64] `json:"amount" api:"required"`
	// The ID of the block to void.
	BlockID   param.Field[string]                                                                           `json:"block_id" api:"required"`
	EntryType param.Field[CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// Can only be specified when `entry_type=void`. The reason for the void.
	VoidReason param.Field[CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsVoidReason] `json:"void_reason"`
}

func (r CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryParams() {

}

type CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsEntryTypeVoid CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsEntryType = "void"
)

func (r CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsEntryTypeVoid:
		return true
	}
	return false
}

// Can only be specified when `entry_type=void`. The reason for the void.
type CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsVoidReason string

const (
	CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsVoidReasonRefund CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsVoidReason = "refund"
)

func (r CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsVoidReason) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryParamsAddVoidCreditLedgerEntryRequestParamsVoidReasonRefund:
		return true
	}
	return false
}

type CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParams struct {
	// The number of credits to effect. Note that this is required for increment,
	// decrement or void operations.
	Amount param.Field[float64] `json:"amount" api:"required"`
	// The ID of the block to reverse a decrement from.
	BlockID   param.Field[string]                                                                                `json:"block_id" api:"required"`
	EntryType param.Field[CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
}

func (r CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryParams() {

}

type CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParamsEntryTypeAmendment CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParamsEntryType = "amendment"
)

func (r CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryParamsAddAmendmentCreditLedgerEntryRequestParamsEntryTypeAmendment:
		return true
	}
	return false
}

// This interface is a union satisfied by one of the following:
// [CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParams],
// [CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParams],
// [CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParams],
// [CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParams],
// [CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParams].
type CustomerCreditLedgerNewEntryByExternalIDParams interface {
	ImplementsCustomerCreditLedgerNewEntryByExternalIDParams()
}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParams struct {
	// The number of credits to effect. Note that this is required for increment,
	// decrement, void, or undo operations.
	Amount    param.Field[float64]                                                                                           `json:"amount" api:"required"`
	EntryType param.Field[CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// An ISO 8601 format date that denotes when this credit balance should become
	// available for use.
	EffectiveDate param.Field[time.Time] `json:"effective_date" format:"date-time"`
	// An ISO 8601 format date that denotes when this credit balance should expire.
	ExpiryDate param.Field[time.Time] `json:"expiry_date" format:"date-time"`
	// Optional filter to specify which items this credit block applies to. If not
	// specified, the block will apply to all items for the pricing unit.
	Filters param.Field[[]CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFilter] `json:"filters"`
	// Passing `invoice_settings` automatically generates an invoice for the newly
	// added credits. If `invoice_settings` is passed, you must specify
	// per_unit_cost_basis, as the calculation of the invoice total is done on that
	// basis.
	InvoiceSettings param.Field[CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsInvoiceSettings] `json:"invoice_settings"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// Can only be specified when entry_type=increment. How much, in the customer's
	// currency, a customer paid for a single credit in this block
	PerUnitCostBasis param.Field[string] `json:"per_unit_cost_basis"`
}

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryByExternalIDParams() {

}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsEntryTypeIncrement CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsEntryType = "increment"
)

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsEntryTypeIncrement:
		return true
	}
	return false
}

// A PriceFilter that only allows item_id field for block filters.
type CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFilter struct {
	// The property of the price the block applies to. Only item_id is supported.
	Field param.Field[CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersField] `json:"field" api:"required"`
	// Should prices that match the filter be included or excluded.
	Operator param.Field[CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator] `json:"operator" api:"required"`
	// The IDs or values that match this filter.
	Values param.Field[[]string] `json:"values" api:"required"`
}

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFilter) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The property of the price the block applies to. Only item_id is supported.
type CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersField string

const (
	CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersFieldItemID CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersField = "item_id"
)

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersField) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersFieldItemID:
		return true
	}
	return false
}

// Should prices that match the filter be included or excluded.
type CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator string

const (
	CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperatorIncludes CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator = "includes"
	CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperatorExcludes CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator = "excludes"
)

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperator) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperatorIncludes, CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsFiltersOperatorExcludes:
		return true
	}
	return false
}

// Passing `invoice_settings` automatically generates an invoice for the newly
// added credits. If `invoice_settings` is passed, you must specify
// per_unit_cost_basis, as the calculation of the invoice total is done on that
// basis.
type CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsInvoiceSettings struct {
	// Whether the credits purchase invoice should auto collect with the customer's
	// saved payment method.
	AutoCollection param.Field[bool] `json:"auto_collection" api:"required"`
	// An optional custom due date for the invoice. If not set, the due date will be
	// calculated based on the `net_terms` value.
	CustomDueDate param.Field[time.Time] `json:"custom_due_date" format:"date-time"`
	// An ISO 8601 format date that denotes when this invoice should be dated in the
	// customer's timezone. If not provided, the invoice date will default to the
	// credit block's effective date.
	InvoiceDate param.Field[time.Time] `json:"invoice_date" format:"date-time"`
	// The ID of the Item to be used for the invoice line item. If not provided, a
	// default 'Credits' item will be used.
	ItemID param.Field[string] `json:"item_id"`
	// If true, the new credits purchase invoice will be marked as paid.
	MarkAsPaid param.Field[bool] `json:"mark_as_paid"`
	// An optional memo to display on the invoice.
	Memo param.Field[string] `json:"memo"`
	// The number of days until the invoice is due, counting the start date as day 1,
	// so net 30 from October 1 is due October 30. The account's
	// [due date calculation method](/invoicing/payments#configuring-net-terms-and-collection-behavior)
	// sets whether the start date is the invoice date or the issuance date. A value of
	// '0' here represents that the invoice is due on issue. You must set either
	// `net_terms` or `custom_due_date`, but not both.
	NetTerms param.Field[int64] `json:"net_terms"`
	// An optional external ID to associate with the payment. Only applicable when
	// `mark_as_paid` is true.
	PaymentExternalID param.Field[string] `json:"payment_external_id"`
	// If true, the new credit block will require that the corresponding invoice is
	// paid before it can be drawn down from.
	RequireSuccessfulPayment param.Field[bool] `json:"require_successful_payment"`
}

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddIncrementCreditLedgerEntryRequestParamsInvoiceSettings) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParams struct {
	// The number of credits to effect. Note that this is required for increment,
	// decrement, void, or undo operations.
	Amount    param.Field[float64]                                                                                           `json:"amount" api:"required"`
	EntryType param.Field[CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
}

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryByExternalIDParams() {

}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParamsEntryTypeDecrement CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParamsEntryType = "decrement"
)

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDParamsAddDecrementCreditLedgerEntryRequestParamsEntryTypeDecrement:
		return true
	}
	return false
}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParams struct {
	EntryType param.Field[CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// A date (specified in YYYY-MM-DD format) used for expiration change, denoting
	// when credits transferred (as part of a partial block expiration) should expire.
	// This date must be on or after the effective date of the credit block.
	TargetExpiryDate param.Field[time.Time] `json:"target_expiry_date" api:"required" format:"date"`
	// The number of credits to effect. Note that this is required for increment,
	// decrement, void, or undo operations.
	Amount param.Field[float64] `json:"amount"`
	// The ID of the block affected by an expiration_change, used to differentiate
	// between multiple blocks with the same `expiry_date`.
	BlockID param.Field[string] `json:"block_id"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// An ISO 8601 format date that identifies the origination credit block to expire
	ExpiryDate param.Field[time.Time] `json:"expiry_date" format:"date-time"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
}

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryByExternalIDParams() {

}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryTypeExpirationChange CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryType = "expiration_change"
)

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDParamsAddExpirationChangeCreditLedgerEntryRequestParamsEntryTypeExpirationChange:
		return true
	}
	return false
}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParams struct {
	// The number of credits to effect. Note that this is required for increment,
	// decrement, void, or undo operations.
	Amount param.Field[float64] `json:"amount" api:"required"`
	// The ID of the block to void.
	BlockID   param.Field[string]                                                                                       `json:"block_id" api:"required"`
	EntryType param.Field[CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// Can only be specified when `entry_type=void`. The reason for the void.
	VoidReason param.Field[CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsVoidReason] `json:"void_reason"`
}

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryByExternalIDParams() {

}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsEntryTypeVoid CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsEntryType = "void"
)

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsEntryTypeVoid:
		return true
	}
	return false
}

// Can only be specified when `entry_type=void`. The reason for the void.
type CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsVoidReason string

const (
	CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsVoidReasonRefund CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsVoidReason = "refund"
)

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsVoidReason) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDParamsAddVoidCreditLedgerEntryRequestParamsVoidReasonRefund:
		return true
	}
	return false
}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParams struct {
	// The number of credits to effect. Note that this is required for increment,
	// decrement or void operations.
	Amount param.Field[float64] `json:"amount" api:"required"`
	// The ID of the block to reverse a decrement from.
	BlockID   param.Field[string]                                                                                            `json:"block_id" api:"required"`
	EntryType param.Field[CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParamsEntryType] `json:"entry_type" api:"required"`
	// The currency or custom pricing unit to use for this ledger entry. If this is a
	// real-world currency, it must match the customer's invoicing currency.
	Currency param.Field[string] `json:"currency"`
	// Optional metadata that can be specified when adding ledger results via the API.
	// For example, this can be used to note an increment refers to trial credits, or
	// for noting corrections as a result of an incident, etc.
	Description param.Field[string] `json:"description"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
}

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParams) ImplementsCustomerCreditLedgerNewEntryByExternalIDParams() {

}

type CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParamsEntryType string

const (
	CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParamsEntryTypeAmendment CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParamsEntryType = "amendment"
)

func (r CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerNewEntryByExternalIDParamsAddAmendmentCreditLedgerEntryRequestParamsEntryTypeAmendment:
		return true
	}
	return false
}

type CustomerCreditLedgerListByExternalIDParams struct {
	CreatedAtGt  param.Field[time.Time] `query:"created_at[gt]" format:"date-time"`
	CreatedAtGte param.Field[time.Time] `query:"created_at[gte]" format:"date-time"`
	CreatedAtLt  param.Field[time.Time] `query:"created_at[lt]" format:"date-time"`
	CreatedAtLte param.Field[time.Time] `query:"created_at[lte]" format:"date-time"`
	// The ledger currency or custom pricing unit to use.
	Currency param.Field[string] `query:"currency"`
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor      param.Field[string]                                                `query:"cursor"`
	EntryStatus param.Field[CustomerCreditLedgerListByExternalIDParamsEntryStatus] `query:"entry_status"`
	EntryType   param.Field[CustomerCreditLedgerListByExternalIDParamsEntryType]   `query:"entry_type"`
	// The number of items to fetch. Defaults to 20.
	Limit         param.Field[int64]  `query:"limit"`
	MinimumAmount param.Field[string] `query:"minimum_amount"`
}

// URLQuery serializes [CustomerCreditLedgerListByExternalIDParams]'s query
// parameters as `url.Values`.
func (r CustomerCreditLedgerListByExternalIDParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type CustomerCreditLedgerListByExternalIDParamsEntryStatus string

const (
	CustomerCreditLedgerListByExternalIDParamsEntryStatusCommitted CustomerCreditLedgerListByExternalIDParamsEntryStatus = "committed"
	CustomerCreditLedgerListByExternalIDParamsEntryStatusPending   CustomerCreditLedgerListByExternalIDParamsEntryStatus = "pending"
)

func (r CustomerCreditLedgerListByExternalIDParamsEntryStatus) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerListByExternalIDParamsEntryStatusCommitted, CustomerCreditLedgerListByExternalIDParamsEntryStatusPending:
		return true
	}
	return false
}

type CustomerCreditLedgerListByExternalIDParamsEntryType string

const (
	CustomerCreditLedgerListByExternalIDParamsEntryTypeIncrement         CustomerCreditLedgerListByExternalIDParamsEntryType = "increment"
	CustomerCreditLedgerListByExternalIDParamsEntryTypeDecrement         CustomerCreditLedgerListByExternalIDParamsEntryType = "decrement"
	CustomerCreditLedgerListByExternalIDParamsEntryTypeExpirationChange  CustomerCreditLedgerListByExternalIDParamsEntryType = "expiration_change"
	CustomerCreditLedgerListByExternalIDParamsEntryTypeCreditBlockExpiry CustomerCreditLedgerListByExternalIDParamsEntryType = "credit_block_expiry"
	CustomerCreditLedgerListByExternalIDParamsEntryTypeVoid              CustomerCreditLedgerListByExternalIDParamsEntryType = "void"
	CustomerCreditLedgerListByExternalIDParamsEntryTypeVoidInitiated     CustomerCreditLedgerListByExternalIDParamsEntryType = "void_initiated"
	CustomerCreditLedgerListByExternalIDParamsEntryTypeAmendment         CustomerCreditLedgerListByExternalIDParamsEntryType = "amendment"
)

func (r CustomerCreditLedgerListByExternalIDParamsEntryType) IsKnown() bool {
	switch r {
	case CustomerCreditLedgerListByExternalIDParamsEntryTypeIncrement, CustomerCreditLedgerListByExternalIDParamsEntryTypeDecrement, CustomerCreditLedgerListByExternalIDParamsEntryTypeExpirationChange, CustomerCreditLedgerListByExternalIDParamsEntryTypeCreditBlockExpiry, CustomerCreditLedgerListByExternalIDParamsEntryTypeVoid, CustomerCreditLedgerListByExternalIDParamsEntryTypeVoidInitiated, CustomerCreditLedgerListByExternalIDParamsEntryTypeAmendment:
		return true
	}
	return false
}
