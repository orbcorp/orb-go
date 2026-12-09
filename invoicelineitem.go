// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package orb

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"time"

	"github.com/orbcorp/orb-go/internal/apijson"
	"github.com/orbcorp/orb-go/internal/param"
	"github.com/orbcorp/orb-go/internal/requestconfig"
	"github.com/orbcorp/orb-go/option"
	"github.com/orbcorp/orb-go/shared"
	"github.com/tidwall/gjson"
)

// An [`Invoice`](/core-concepts#invoice) is a fundamental billing entity,
// representing the request for payment for a single subscription. This includes a
// set of line items, which correspond to prices in the subscription's plan and can
// represent fixed recurring fees or usage-based fees. They are generated at the
// end of a billing period, or as the result of an action, such as a cancellation.
//
// InvoiceLineItemService contains methods and other services that help with
// interacting with the orb API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewInvoiceLineItemService] method instead.
type InvoiceLineItemService struct {
	Options []option.RequestOption
}

// NewInvoiceLineItemService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewInvoiceLineItemService(opts ...option.RequestOption) (r *InvoiceLineItemService) {
	r = &InvoiceLineItemService{}
	r.Options = opts
	return
}

// This creates a one-off fixed fee invoice line item on an Invoice. This can only
// be done for invoices that are in a `draft` status.
//
// The behavior depends on which parameters are provided:
//
//   - If `item_id` is provided without `name`: The item is looked up by ID, and the
//     item's name is used for the line item.
//   - If `name` is provided without `item_id`: An item with the given name is
//     searched for in the account. If found, that item is used. If not found, a new
//     item is created with that name. The new item's name is used for the line item.
//   - If both `item_id` and `name` are provided: The item is looked up by ID for
//     association, but the provided `name` is used for the line item (not the item's
//     name).
func (r *InvoiceLineItemService) New(ctx context.Context, body InvoiceLineItemNewParams, opts ...option.RequestOption) (res *InvoiceLineItemNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "invoice_line_items"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type InvoiceLineItemNewResponse struct {
	// A unique ID for this line item.
	ID string `json:"id" api:"required"`
	// The line amount after any adjustments and before overage conversion, credits and
	// partial invoicing. Unlike `subtotal` and `amount`, this is not rounded to the
	// currency's precision, so it matches the `adjusted_subtotal` in data exports. To
	// find the effect of adjustments, use `adjustments` rather than the difference
	// between `subtotal` and `adjusted_subtotal`. Each adjustment amount is rounded to
	// the currency's precision, so a sub-cent adjustment can show as zero.
	AdjustedSubtotal string `json:"adjusted_subtotal" api:"required"`
	// All adjustments applied to the line item in the order they were applied based on
	// invoice calculations (ie. usage discounts -> amount discounts -> percentage
	// discounts -> minimums -> maximums).
	Adjustments []InvoiceLineItemNewResponseAdjustment `json:"adjustments" api:"required"`
	// The final amount for a line item after all adjustments and pre paid credits have
	// been applied.
	Amount string `json:"amount" api:"required"`
	// The number of prepaid credits applied.
	CreditsApplied string `json:"credits_applied" api:"required"`
	// The end date of the range of time applied for this line item's price.
	EndDate time.Time `json:"end_date" api:"required" format:"date-time"`
	// An additional filter that was used to calculate the usage for this line item.
	Filter string `json:"filter" api:"required,nullable"`
	// [DEPRECATED] For configured prices that are split by a grouping key, this will
	// be populated with the key and a value. The `amount` and `subtotal` will be the
	// values for this particular grouping.
	Grouping string `json:"grouping" api:"required,nullable"`
	// The name of the price associated with this line item.
	Name string `json:"name" api:"required"`
	// Any amount applied from a partial invoice
	PartiallyInvoicedAmount string `json:"partially_invoiced_amount" api:"required"`
	// The Price resource represents a price that can be billed on a subscription,
	// resulting in a charge on an invoice in the form of an invoice line item. Prices
	// take a quantity and determine an amount to bill.
	//
	// Orb supports a few different pricing models out of the box. Each of these models
	// is serialized differently in a given Price object. The model_type field
	// determines the key for the configuration object that is present.
	//
	// For more on the types of prices, see
	// [the core concepts documentation](/core-concepts#plan-and-price)
	Price shared.Price `json:"price" api:"required"`
	// Either the fixed fee quantity or the usage during the service period.
	Quantity float64 `json:"quantity" api:"required"`
	// The start date of the range of time applied for this line item's price.
	StartDate time.Time `json:"start_date" api:"required" format:"date-time"`
	// For complex pricing structures, the line item can be broken down further in
	// `sub_line_items`.
	SubLineItems []InvoiceLineItemNewResponseSubLineItem `json:"sub_line_items" api:"required"`
	// The line amount before any adjustments, rounded to the invoicing currency's
	// precision.
	Subtotal string `json:"subtotal" api:"required"`
	// An array of tax rates and their incurred tax amounts. Empty if no tax
	// integration is configured.
	TaxAmounts []shared.TaxAmount `json:"tax_amounts" api:"required"`
	// A list of customer ids that were used to calculate the usage for this line item.
	UsageCustomerIDs []string                       `json:"usage_customer_ids" api:"required,nullable"`
	JSON             invoiceLineItemNewResponseJSON `json:"-"`
}

// invoiceLineItemNewResponseJSON contains the JSON metadata for the struct
// [InvoiceLineItemNewResponse]
type invoiceLineItemNewResponseJSON struct {
	ID                      apijson.Field
	AdjustedSubtotal        apijson.Field
	Adjustments             apijson.Field
	Amount                  apijson.Field
	CreditsApplied          apijson.Field
	EndDate                 apijson.Field
	Filter                  apijson.Field
	Grouping                apijson.Field
	Name                    apijson.Field
	PartiallyInvoicedAmount apijson.Field
	Price                   apijson.Field
	Quantity                apijson.Field
	StartDate               apijson.Field
	SubLineItems            apijson.Field
	Subtotal                apijson.Field
	TaxAmounts              apijson.Field
	UsageCustomerIDs        apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *InvoiceLineItemNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceLineItemNewResponseJSON) RawJSON() string {
	return r.raw
}

type InvoiceLineItemNewResponseAdjustment struct {
	ID             string                                              `json:"id" api:"required"`
	AdjustmentType InvoiceLineItemNewResponseAdjustmentsAdjustmentType `json:"adjustment_type" api:"required"`
	// The value applied by an adjustment.
	Amount string `json:"amount" api:"required"`
	// This field can have the runtime type of [[]string].
	AppliesToPriceIDs interface{} `json:"applies_to_price_ids" api:"required"`
	// This field can have the runtime type of
	// [[]shared.MonetaryUsageDiscountAdjustmentFilter],
	// [[]shared.MonetaryAmountDiscountAdjustmentFilter],
	// [[]shared.MonetaryPercentageDiscountAdjustmentFilter],
	// [[]InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter],
	// [[]shared.MonetaryMinimumAdjustmentFilter],
	// [[]shared.MonetaryMaximumAdjustmentFilter].
	Filters interface{} `json:"filters" api:"required"`
	// True for adjustments that apply to an entire invoice, false for adjustments that
	// apply to only one price.
	IsInvoiceLevel bool `json:"is_invoice_level" api:"required"`
	// The reason for the adjustment.
	Reason string `json:"reason" api:"required,nullable"`
	// The adjustment id this adjustment replaces. This adjustment will take the place
	// of the replaced adjustment in plan version migrations.
	ReplacesAdjustmentID string `json:"replaces_adjustment_id" api:"required,nullable"`
	// The amount by which to discount the prices this adjustment applies to in a given
	// billing period.
	AmountDiscount string `json:"amount_discount"`
	// The item ID that revenue from this minimum will be attributed to.
	ItemID string `json:"item_id"`
	// The maximum amount to charge in a given billing period for the prices this
	// adjustment applies to.
	MaximumAmount string `json:"maximum_amount"`
	// The minimum amount to charge in a given billing period for the prices this
	// adjustment applies to.
	MinimumAmount string `json:"minimum_amount"`
	// The percentage (as a value between 0 and 1) by which to discount the price
	// intervals this adjustment applies to in a given billing period.
	PercentageDiscount float64 `json:"percentage_discount"`
	// If true, the minimum amount is prorated for partial billing periods. If false,
	// the full minimum amount is enforced in every billing period it applies to.
	Prorated bool `json:"prorated"`
	// This field can have the runtime type of
	// [[]InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier].
	Tiers interface{} `json:"tiers"`
	// The number of usage units by which to discount the price this adjustment applies
	// to in a given billing period.
	UsageDiscount float64                                  `json:"usage_discount"`
	JSON          invoiceLineItemNewResponseAdjustmentJSON `json:"-"`
	union         InvoiceLineItemNewResponseAdjustmentsUnion
}

// invoiceLineItemNewResponseAdjustmentJSON contains the JSON metadata for the
// struct [InvoiceLineItemNewResponseAdjustment]
type invoiceLineItemNewResponseAdjustmentJSON struct {
	ID                   apijson.Field
	AdjustmentType       apijson.Field
	Amount               apijson.Field
	AppliesToPriceIDs    apijson.Field
	Filters              apijson.Field
	IsInvoiceLevel       apijson.Field
	Reason               apijson.Field
	ReplacesAdjustmentID apijson.Field
	AmountDiscount       apijson.Field
	ItemID               apijson.Field
	MaximumAmount        apijson.Field
	MinimumAmount        apijson.Field
	PercentageDiscount   apijson.Field
	Prorated             apijson.Field
	Tiers                apijson.Field
	UsageDiscount        apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r invoiceLineItemNewResponseAdjustmentJSON) RawJSON() string {
	return r.raw
}

func (r *InvoiceLineItemNewResponseAdjustment) UnmarshalJSON(data []byte) (err error) {
	*r = InvoiceLineItemNewResponseAdjustment{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [InvoiceLineItemNewResponseAdjustmentsUnion] interface which
// you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [shared.MonetaryUsageDiscountAdjustment],
// [shared.MonetaryAmountDiscountAdjustment],
// [shared.MonetaryPercentageDiscountAdjustment],
// [InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustment],
// [shared.MonetaryMinimumAdjustment], [shared.MonetaryMaximumAdjustment].
func (r InvoiceLineItemNewResponseAdjustment) AsUnion() InvoiceLineItemNewResponseAdjustmentsUnion {
	return r.union
}

// Union satisfied by [shared.MonetaryUsageDiscountAdjustment],
// [shared.MonetaryAmountDiscountAdjustment],
// [shared.MonetaryPercentageDiscountAdjustment],
// [InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustment],
// [shared.MonetaryMinimumAdjustment] or [shared.MonetaryMaximumAdjustment].
type InvoiceLineItemNewResponseAdjustmentsUnion interface {
	ImplementsInvoiceLineItemNewResponseAdjustment()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*InvoiceLineItemNewResponseAdjustmentsUnion)(nil)).Elem(),
		"adjustment_type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.MonetaryUsageDiscountAdjustment{}),
			DiscriminatorValue: "usage_discount",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.MonetaryAmountDiscountAdjustment{}),
			DiscriminatorValue: "amount_discount",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.MonetaryPercentageDiscountAdjustment{}),
			DiscriminatorValue: "percentage_discount",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustment{}),
			DiscriminatorValue: "tiered_percentage_discount",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.MonetaryMinimumAdjustment{}),
			DiscriminatorValue: "minimum",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.MonetaryMaximumAdjustment{}),
			DiscriminatorValue: "maximum",
		},
	)
}

type InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustment struct {
	ID             string                                                                                        `json:"id" api:"required"`
	AdjustmentType InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentType `json:"adjustment_type" api:"required"`
	// The value applied by an adjustment.
	Amount string `json:"amount" api:"required"`
	// The price IDs that this adjustment applies to.
	//
	// Deprecated: deprecated
	AppliesToPriceIDs []string `json:"applies_to_price_ids" api:"required"`
	// The filters that determine which prices to apply this adjustment to.
	Filters []InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter `json:"filters" api:"required"`
	// True for adjustments that apply to an entire invoice, false for adjustments that
	// apply to only one price.
	IsInvoiceLevel bool `json:"is_invoice_level" api:"required"`
	// The reason for the adjustment.
	Reason string `json:"reason" api:"required,nullable"`
	// The adjustment id this adjustment replaces. This adjustment will take the place
	// of the replaced adjustment in plan version migrations.
	ReplacesAdjustmentID string `json:"replaces_adjustment_id" api:"required,nullable"`
	// The ordered, contiguous bands of cumulative eligible spend, each discounted at
	// its own percentage (progressive fill-a-tier), applied to the prices this
	// adjustment covers in a given billing period.
	Tiers []InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier `json:"tiers" api:"required"`
	JSON  invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentJSON   `json:"-"`
}

// invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentJSON
// contains the JSON metadata for the struct
// [InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustment]
type invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentJSON struct {
	ID                   apijson.Field
	AdjustmentType       apijson.Field
	Amount               apijson.Field
	AppliesToPriceIDs    apijson.Field
	Filters              apijson.Field
	IsInvoiceLevel       apijson.Field
	Reason               apijson.Field
	ReplacesAdjustmentID apijson.Field
	Tiers                apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentJSON) RawJSON() string {
	return r.raw
}

func (r InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustment) ImplementsInvoiceLineItemNewResponseAdjustment() {
}

type InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentType string

const (
	InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentTypeTieredPercentageDiscount InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentType = "tiered_percentage_discount"
)

func (r InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentType) IsKnown() bool {
	switch r {
	case InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentTypeTieredPercentageDiscount:
		return true
	}
	return false
}

type InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter struct {
	// The property of the price to filter on.
	Field InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField `json:"field" api:"required"`
	// Should prices that match the filter be included or excluded.
	Operator InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator `json:"operator" api:"required"`
	// The IDs or values that match this filter.
	Values []string                                                                                  `json:"values" api:"required"`
	JSON   invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilterJSON `json:"-"`
}

// invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilterJSON
// contains the JSON metadata for the struct
// [InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter]
type invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilterJSON struct {
	Field       apijson.Field
	Operator    apijson.Field
	Values      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilterJSON) RawJSON() string {
	return r.raw
}

// The property of the price to filter on.
type InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField string

const (
	InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPriceID       InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "price_id"
	InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldItemID        InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "item_id"
	InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPriceType     InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "price_type"
	InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldCurrency      InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "currency"
	InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPricingUnitID InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "pricing_unit_id"
)

func (r InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField) IsKnown() bool {
	switch r {
	case InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPriceID, InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldItemID, InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPriceType, InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldCurrency, InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPricingUnitID:
		return true
	}
	return false
}

// Should prices that match the filter be included or excluded.
type InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator string

const (
	InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperatorIncludes InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator = "includes"
	InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperatorExcludes InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator = "excludes"
)

func (r InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator) IsKnown() bool {
	switch r {
	case InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperatorIncludes, InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperatorExcludes:
		return true
	}
	return false
}

// One band of a tiered percentage discount. Bounds are denominated in the
// discount's currency. `lower_bound` is the exclusive start of the band and
// `upper_bound` is the inclusive end; `upper_bound` is null only for the
// open-ended final tier.
type InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier struct {
	// Exclusive lower bound of cumulative spend for this tier.
	LowerBound float64 `json:"lower_bound" api:"required"`
	// The percentage (between 0 and 1) discounted from spend that falls within this
	// tier.
	Percentage float64 `json:"percentage" api:"required"`
	// Inclusive upper bound of cumulative spend for this tier; null for the final
	// open-ended tier.
	UpperBound float64                                                                                 `json:"upper_bound" api:"nullable"`
	JSON       invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTierJSON `json:"-"`
}

// invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTierJSON
// contains the JSON metadata for the struct
// [InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier]
type invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTierJSON struct {
	LowerBound  apijson.Field
	Percentage  apijson.Field
	UpperBound  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceLineItemNewResponseAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTierJSON) RawJSON() string {
	return r.raw
}

type InvoiceLineItemNewResponseAdjustmentsAdjustmentType string

const (
	InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeUsageDiscount            InvoiceLineItemNewResponseAdjustmentsAdjustmentType = "usage_discount"
	InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeAmountDiscount           InvoiceLineItemNewResponseAdjustmentsAdjustmentType = "amount_discount"
	InvoiceLineItemNewResponseAdjustmentsAdjustmentTypePercentageDiscount       InvoiceLineItemNewResponseAdjustmentsAdjustmentType = "percentage_discount"
	InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeTieredPercentageDiscount InvoiceLineItemNewResponseAdjustmentsAdjustmentType = "tiered_percentage_discount"
	InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeMinimum                  InvoiceLineItemNewResponseAdjustmentsAdjustmentType = "minimum"
	InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeMaximum                  InvoiceLineItemNewResponseAdjustmentsAdjustmentType = "maximum"
)

func (r InvoiceLineItemNewResponseAdjustmentsAdjustmentType) IsKnown() bool {
	switch r {
	case InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeUsageDiscount, InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeAmountDiscount, InvoiceLineItemNewResponseAdjustmentsAdjustmentTypePercentageDiscount, InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeTieredPercentageDiscount, InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeMinimum, InvoiceLineItemNewResponseAdjustmentsAdjustmentTypeMaximum:
		return true
	}
	return false
}

type InvoiceLineItemNewResponseSubLineItem struct {
	// The total amount for this sub line item.
	Amount       string                                     `json:"amount" api:"required"`
	Grouping     shared.SubLineItemGrouping                 `json:"grouping" api:"required,nullable"`
	Name         string                                     `json:"name" api:"required"`
	Quantity     float64                                    `json:"quantity" api:"required"`
	Type         InvoiceLineItemNewResponseSubLineItemsType `json:"type" api:"required"`
	MatrixConfig shared.SubLineItemMatrixConfig             `json:"matrix_config"`
	// The scaled quantity for this line item for specific pricing structures
	ScaledQuantity float64 `json:"scaled_quantity" api:"nullable"`
	// This field can have the runtime type of [shared.TierSubLineItemTierConfig].
	TierConfig interface{}                               `json:"tier_config"`
	JSON       invoiceLineItemNewResponseSubLineItemJSON `json:"-"`
	union      InvoiceLineItemNewResponseSubLineItemsUnion
}

// invoiceLineItemNewResponseSubLineItemJSON contains the JSON metadata for the
// struct [InvoiceLineItemNewResponseSubLineItem]
type invoiceLineItemNewResponseSubLineItemJSON struct {
	Amount         apijson.Field
	Grouping       apijson.Field
	Name           apijson.Field
	Quantity       apijson.Field
	Type           apijson.Field
	MatrixConfig   apijson.Field
	ScaledQuantity apijson.Field
	TierConfig     apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r invoiceLineItemNewResponseSubLineItemJSON) RawJSON() string {
	return r.raw
}

func (r *InvoiceLineItemNewResponseSubLineItem) UnmarshalJSON(data []byte) (err error) {
	*r = InvoiceLineItemNewResponseSubLineItem{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [InvoiceLineItemNewResponseSubLineItemsUnion] interface which
// you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are [shared.MatrixSubLineItem],
// [shared.TierSubLineItem], [shared.OtherSubLineItem].
func (r InvoiceLineItemNewResponseSubLineItem) AsUnion() InvoiceLineItemNewResponseSubLineItemsUnion {
	return r.union
}

// Union satisfied by [shared.MatrixSubLineItem], [shared.TierSubLineItem] or
// [shared.OtherSubLineItem].
type InvoiceLineItemNewResponseSubLineItemsUnion interface {
	ImplementsInvoiceLineItemNewResponseSubLineItem()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*InvoiceLineItemNewResponseSubLineItemsUnion)(nil)).Elem(),
		"type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.MatrixSubLineItem{}),
			DiscriminatorValue: "matrix",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.TierSubLineItem{}),
			DiscriminatorValue: "tier",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.OtherSubLineItem{}),
			DiscriminatorValue: "'null'",
		},
	)
}

type InvoiceLineItemNewResponseSubLineItemsType string

const (
	InvoiceLineItemNewResponseSubLineItemsTypeMatrix InvoiceLineItemNewResponseSubLineItemsType = "matrix"
	InvoiceLineItemNewResponseSubLineItemsTypeTier   InvoiceLineItemNewResponseSubLineItemsType = "tier"
	InvoiceLineItemNewResponseSubLineItemsTypeNull   InvoiceLineItemNewResponseSubLineItemsType = "'null'"
)

func (r InvoiceLineItemNewResponseSubLineItemsType) IsKnown() bool {
	switch r {
	case InvoiceLineItemNewResponseSubLineItemsTypeMatrix, InvoiceLineItemNewResponseSubLineItemsTypeTier, InvoiceLineItemNewResponseSubLineItemsTypeNull:
		return true
	}
	return false
}

type InvoiceLineItemNewParams struct {
	// The total amount in the invoice's currency to add to the line item.
	Amount param.Field[string] `json:"amount" api:"required"`
	// A date string to specify the line item's end date in the customer's timezone.
	EndDate param.Field[time.Time] `json:"end_date" api:"required" format:"date"`
	// The id of the Invoice to add this line item.
	InvoiceID param.Field[string] `json:"invoice_id" api:"required"`
	// The number of units on the line item
	Quantity param.Field[float64] `json:"quantity" api:"required"`
	// A date string to specify the line item's start date in the customer's timezone.
	StartDate param.Field[time.Time] `json:"start_date" api:"required" format:"date"`
	// The id of the item to associate with this line item. If provided without `name`,
	// the item's name will be used for the price/line item. If provided with `name`,
	// the item will be associated but `name` will be used for the line item. At least
	// one of `name` or `item_id` must be provided.
	ItemID param.Field[string] `json:"item_id"`
	// The name to use for the line item. If `item_id` is not provided, Orb will search
	// for an item with this name. If found, that item will be associated with the line
	// item. If not found, a new item will be created with this name. If `item_id` is
	// provided, this name will be used for the line item, but the item association
	// will be based on `item_id`. At least one of `name` or `item_id` must be
	// provided.
	Name param.Field[string] `json:"name"`
}

func (r InvoiceLineItemNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
