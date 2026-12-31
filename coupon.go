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

// A coupon represents a reusable discount configuration that can be applied either
// as a fixed or percentage amount to an invoice or subscription. Coupons are
// activated using a redemption code, which applies the discount to a subscription
// or invoice. The duration of a coupon determines how long it remains available
// for use by end users.
//
// CouponService contains methods and other services that help with interacting
// with the orb API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCouponService] method instead.
type CouponService struct {
	Options []option.RequestOption
	// A coupon represents a reusable discount configuration that can be applied either
	// as a fixed or percentage amount to an invoice or subscription. Coupons are
	// activated using a redemption code, which applies the discount to a subscription
	// or invoice. The duration of a coupon determines how long it remains available
	// for use by end users.
	Subscriptions *CouponSubscriptionService
}

// NewCouponService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewCouponService(opts ...option.RequestOption) (r *CouponService) {
	r = &CouponService{}
	r.Options = opts
	r.Subscriptions = NewCouponSubscriptionService(opts...)
	return
}

// This endpoint allows the creation of coupons, which can then be redeemed at
// subscription creation or plan change.
func (r *CouponService) New(ctx context.Context, body CouponNewParams, opts ...option.RequestOption) (res *Coupon, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "coupons"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint returns a list of all coupons for an account in a list format.
//
// The list of coupons is ordered starting from the most recently created coupon.
// The response also includes `pagination_metadata`, which lets the caller retrieve
// the next page of results if they exist.
func (r *CouponService) List(ctx context.Context, query CouponListParams, opts ...option.RequestOption) (res *pagination.Page[Coupon], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "coupons"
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

// This endpoint returns a list of all coupons for an account in a list format.
//
// The list of coupons is ordered starting from the most recently created coupon.
// The response also includes `pagination_metadata`, which lets the caller retrieve
// the next page of results if they exist.
func (r *CouponService) ListAutoPaging(ctx context.Context, query CouponListParams, opts ...option.RequestOption) *pagination.PageAutoPager[Coupon] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// This endpoint allows a coupon to be archived. Archived coupons can no longer be
// redeemed, and will be hidden from lists of active coupons. Additionally, once a
// coupon is archived, its redemption code can be reused for a different coupon.
func (r *CouponService) Archive(ctx context.Context, couponID string, opts ...option.RequestOption) (res *Coupon, err error) {
	opts = slices.Concat(r.Options, opts)
	if couponID == "" {
		err = errors.New("missing required coupon_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("coupons/%s/archive", requestconfig.EscapePathParam(couponID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This endpoint retrieves a coupon by its ID. To fetch coupons by their redemption
// code, use the [List coupons](list-coupons) endpoint with the redemption_code
// parameter.
func (r *CouponService) Fetch(ctx context.Context, couponID string, opts ...option.RequestOption) (res *Coupon, err error) {
	opts = slices.Concat(r.Options, opts)
	if couponID == "" {
		err = errors.New("missing required coupon_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("coupons/%s", requestconfig.EscapePathParam(couponID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// A coupon represents a reusable discount configuration that can be applied either
// as a fixed or percentage amount to an invoice or subscription. Coupons are
// activated using a redemption code, which applies the discount to a subscription
// or invoice. The duration of a coupon determines how long it remains available
// for use by end users.
type Coupon struct {
	// Also referred to as coupon_id in this documentation.
	ID string `json:"id" api:"required"`
	// An archived coupon can no longer be redeemed. Active coupons will have a value
	// of null for `archived_at`; this field will be non-null for archived coupons.
	ArchivedAt time.Time `json:"archived_at" api:"required,nullable" format:"date-time"`
	// The currency or custom pricing unit of an amount discount coupon. The coupon can
	// only be redeemed on subscriptions invoiced in it. `null` for percentage discount
	// coupons.
	Currency string         `json:"currency" api:"required,nullable"`
	Discount CouponDiscount `json:"discount" api:"required"`
	// This allows for a coupon's discount to apply for a limited time (determined in
	// months); a `null` value here means "unlimited time".
	DurationInMonths int64 `json:"duration_in_months" api:"required,nullable"`
	// The maximum number of redemptions allowed for this coupon before it is
	// exhausted; `null` here means "unlimited".
	MaxRedemptions int64 `json:"max_redemptions" api:"required,nullable"`
	// This string can be used to redeem this coupon for a given subscription.
	RedemptionCode string `json:"redemption_code" api:"required"`
	// The number of times this coupon has been redeemed.
	TimesRedeemed int64      `json:"times_redeemed" api:"required"`
	JSON          couponJSON `json:"-"`
}

// couponJSON contains the JSON metadata for the struct [Coupon]
type couponJSON struct {
	ID               apijson.Field
	ArchivedAt       apijson.Field
	Currency         apijson.Field
	Discount         apijson.Field
	DurationInMonths apijson.Field
	MaxRedemptions   apijson.Field
	RedemptionCode   apijson.Field
	TimesRedeemed    apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *Coupon) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r couponJSON) RawJSON() string {
	return r.raw
}

type CouponDiscount struct {
	DiscountType CouponDiscountDiscountType `json:"discount_type" api:"required"`
	// Only available if discount_type is `amount`.
	AmountDiscount string `json:"amount_discount"`
	// This field can have the runtime type of [[]string].
	AppliesToPriceIDs interface{} `json:"applies_to_price_ids"`
	// This field can have the runtime type of [[]shared.PercentageDiscountFilter],
	// [[]shared.AmountDiscountFilter].
	Filters interface{} `json:"filters"`
	// Only available if discount_type is `percentage`. This is a number between 0
	// and 1.
	PercentageDiscount float64            `json:"percentage_discount"`
	Reason             string             `json:"reason" api:"nullable"`
	JSON               couponDiscountJSON `json:"-"`
	union              CouponDiscountUnion
}

// couponDiscountJSON contains the JSON metadata for the struct [CouponDiscount]
type couponDiscountJSON struct {
	DiscountType       apijson.Field
	AmountDiscount     apijson.Field
	AppliesToPriceIDs  apijson.Field
	Filters            apijson.Field
	PercentageDiscount apijson.Field
	Reason             apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r couponDiscountJSON) RawJSON() string {
	return r.raw
}

func (r *CouponDiscount) UnmarshalJSON(data []byte) (err error) {
	*r = CouponDiscount{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [CouponDiscountUnion] interface which you can cast to the
// specific types for more type safety.
//
// Possible runtime types of the union are [shared.PercentageDiscount],
// [shared.AmountDiscount].
func (r CouponDiscount) AsUnion() CouponDiscountUnion {
	return r.union
}

// Union satisfied by [shared.PercentageDiscount] or [shared.AmountDiscount].
type CouponDiscountUnion interface {
	ImplementsCouponDiscount()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*CouponDiscountUnion)(nil)).Elem(),
		"discount_type",
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.PercentageDiscount{}),
			DiscriminatorValue: "percentage",
		},
		apijson.UnionVariant{
			TypeFilter:         gjson.JSON,
			Type:               reflect.TypeOf(shared.AmountDiscount{}),
			DiscriminatorValue: "amount",
		},
	)
}

type CouponDiscountDiscountType string

const (
	CouponDiscountDiscountTypePercentage CouponDiscountDiscountType = "percentage"
	CouponDiscountDiscountTypeAmount     CouponDiscountDiscountType = "amount"
)

func (r CouponDiscountDiscountType) IsKnown() bool {
	switch r {
	case CouponDiscountDiscountTypePercentage, CouponDiscountDiscountTypeAmount:
		return true
	}
	return false
}

type CouponNewParams struct {
	Discount param.Field[CouponNewParamsDiscountUnion] `json:"discount" api:"required"`
	// This string can be used to redeem this coupon for a given subscription.
	RedemptionCode param.Field[string] `json:"redemption_code" api:"required"`
	// This allows for a coupon's discount to apply for a limited time (determined in
	// months); a `null` value here means "unlimited time".
	DurationInMonths param.Field[int64] `json:"duration_in_months"`
	// The maximum number of redemptions allowed for this coupon before it is
	// exhausted;`null` here means "unlimited".
	MaxRedemptions param.Field[int64] `json:"max_redemptions"`
}

func (r CouponNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CouponNewParamsDiscount struct {
	DiscountType   param.Field[CouponNewParamsDiscountDiscountType] `json:"discount_type" api:"required"`
	AmountDiscount param.Field[string]                              `json:"amount_discount"`
	// An ISO 4217 currency string for the discount amount. The coupon can only be
	// redeemed on subscriptions invoiced in this currency.
	Currency           param.Field[string]  `json:"currency"`
	PercentageDiscount param.Field[float64] `json:"percentage_discount"`
}

func (r CouponNewParamsDiscount) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CouponNewParamsDiscount) implementsCouponNewParamsDiscountUnion() {}

// Satisfied by [CouponNewParamsDiscountNewCouponPercentageDiscount],
// [CouponNewParamsDiscountNewCouponAmountDiscount], [CouponNewParamsDiscount].
type CouponNewParamsDiscountUnion interface {
	implementsCouponNewParamsDiscountUnion()
}

type CouponNewParamsDiscountNewCouponPercentageDiscount struct {
	DiscountType       param.Field[CouponNewParamsDiscountNewCouponPercentageDiscountDiscountType] `json:"discount_type" api:"required"`
	PercentageDiscount param.Field[float64]                                                        `json:"percentage_discount" api:"required"`
}

func (r CouponNewParamsDiscountNewCouponPercentageDiscount) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CouponNewParamsDiscountNewCouponPercentageDiscount) implementsCouponNewParamsDiscountUnion() {
}

type CouponNewParamsDiscountNewCouponPercentageDiscountDiscountType string

const (
	CouponNewParamsDiscountNewCouponPercentageDiscountDiscountTypePercentage CouponNewParamsDiscountNewCouponPercentageDiscountDiscountType = "percentage"
)

func (r CouponNewParamsDiscountNewCouponPercentageDiscountDiscountType) IsKnown() bool {
	switch r {
	case CouponNewParamsDiscountNewCouponPercentageDiscountDiscountTypePercentage:
		return true
	}
	return false
}

type CouponNewParamsDiscountNewCouponAmountDiscount struct {
	AmountDiscount param.Field[string]                                                     `json:"amount_discount" api:"required"`
	DiscountType   param.Field[CouponNewParamsDiscountNewCouponAmountDiscountDiscountType] `json:"discount_type" api:"required"`
	// An ISO 4217 currency string for the discount amount. The coupon can only be
	// redeemed on subscriptions invoiced in this currency.
	Currency param.Field[string] `json:"currency"`
}

func (r CouponNewParamsDiscountNewCouponAmountDiscount) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CouponNewParamsDiscountNewCouponAmountDiscount) implementsCouponNewParamsDiscountUnion() {}

type CouponNewParamsDiscountNewCouponAmountDiscountDiscountType string

const (
	CouponNewParamsDiscountNewCouponAmountDiscountDiscountTypeAmount CouponNewParamsDiscountNewCouponAmountDiscountDiscountType = "amount"
)

func (r CouponNewParamsDiscountNewCouponAmountDiscountDiscountType) IsKnown() bool {
	switch r {
	case CouponNewParamsDiscountNewCouponAmountDiscountDiscountTypeAmount:
		return true
	}
	return false
}

type CouponNewParamsDiscountDiscountType string

const (
	CouponNewParamsDiscountDiscountTypePercentage CouponNewParamsDiscountDiscountType = "percentage"
	CouponNewParamsDiscountDiscountTypeAmount     CouponNewParamsDiscountDiscountType = "amount"
)

func (r CouponNewParamsDiscountDiscountType) IsKnown() bool {
	switch r {
	case CouponNewParamsDiscountDiscountTypePercentage, CouponNewParamsDiscountDiscountTypeAmount:
		return true
	}
	return false
}

type CouponListParams struct {
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor param.Field[string] `query:"cursor"`
	// The number of items to fetch. Defaults to 20.
	Limit param.Field[int64] `query:"limit"`
	// Filter to coupons matching this redemption code.
	RedemptionCode param.Field[string] `query:"redemption_code"`
	// Show archived coupons as well (by default, this endpoint only returns active
	// coupons).
	ShowArchived param.Field[bool] `query:"show_archived"`
}

// URLQuery serializes [CouponListParams]'s query parameters as `url.Values`.
func (r CouponListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
