// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package orb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/orbcorp/orb-go/internal/apijson"
	"github.com/orbcorp/orb-go/internal/apiquery"
	"github.com/orbcorp/orb-go/internal/param"
	"github.com/orbcorp/orb-go/internal/requestconfig"
	"github.com/orbcorp/orb-go/option"
	"github.com/orbcorp/orb-go/packages/pagination"
	"github.com/orbcorp/orb-go/shared"
)

// [Alerts within Orb](/product-catalog/configuring-alerts) monitor spending,
// usage, or credit balance and trigger webhooks when a threshold is exceeded.
//
// Alerts created through the API can be scoped to either customers or
// subscriptions.
//
// AlertService contains methods and other services that help with interacting with
// the orb API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAlertService] method instead.
type AlertService struct {
	Options []option.RequestOption
}

// NewAlertService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAlertService(opts ...option.RequestOption) (r *AlertService) {
	r = &AlertService{}
	r.Options = opts
	return
}

// This endpoint retrieves an alert by its ID.
func (r *AlertService) Get(ctx context.Context, alertID string, opts ...option.RequestOption) (res *Alert, err error) {
	opts = slices.Concat(r.Options, opts)
	if alertID == "" {
		err = errors.New("missing required alert_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("alerts/%s", requestconfig.EscapePathParam(alertID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// This endpoint updates the thresholds of an alert. On cost alerts it also updates
// `price_filters`, and on subscription-scoped grouped cost alerts
// `threshold_overrides`; omitting either leaves it unchanged, and an empty list
// clears it.
func (r *AlertService) Update(ctx context.Context, alertConfigurationID string, body AlertUpdateParams, opts ...option.RequestOption) (res *Alert, err error) {
	opts = slices.Concat(r.Options, opts)
	if alertConfigurationID == "" {
		err = errors.New("missing required alert_configuration_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("alerts/%s", requestconfig.EscapePathParam(alertConfigurationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// This endpoint returns a list of alerts within Orb.
//
// The request must specify one of `customer_id`, `external_customer_id`, or
// `subscription_id`.
//
// If querying by subscription_id, the endpoint will return the subscription level
// alerts as well as the plan level alerts associated with the subscription.
//
// The list of alerts is ordered starting from the most recently created alert.
// This endpoint follows Orb's
// [standardized pagination format](/api-reference/pagination).
func (r *AlertService) List(ctx context.Context, query AlertListParams, opts ...option.RequestOption) (res *pagination.Page[Alert], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "alerts"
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

// This endpoint returns a list of alerts within Orb.
//
// The request must specify one of `customer_id`, `external_customer_id`, or
// `subscription_id`.
//
// If querying by subscription_id, the endpoint will return the subscription level
// alerts as well as the plan level alerts associated with the subscription.
//
// The list of alerts is ordered starting from the most recently created alert.
// This endpoint follows Orb's
// [standardized pagination format](/api-reference/pagination).
func (r *AlertService) ListAutoPaging(ctx context.Context, query AlertListParams, opts ...option.RequestOption) *pagination.PageAutoPager[Alert] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// This endpoint deletes a subscription or customer-scoped alert. The alert is
// soft-deleted: it stops firing immediately and no longer appears in fetch or list
// responses, while the underlying record is retained internally for audit.
//
// Plan-level alerts cannot be deleted via the API — disable them instead
// (`POST /v1/alerts/{alert_configuration_id}/disable`). Their removal would need
// to be unwound from every subscription the alert was propagated to, which isn't
// supported yet.
func (r *AlertService) Delete(ctx context.Context, alertConfigurationID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if alertConfigurationID == "" {
		err = errors.New("missing required alert_configuration_id parameter")
		return err
	}
	path := fmt.Sprintf("alerts/%s", requestconfig.EscapePathParam(alertConfigurationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// This endpoint creates a new alert to monitor a customer's credit balance. There
// are three types of alerts that can be scoped to customers:
// `credit_balance_depleted`, `credit_balance_dropped`, and
// `credit_balance_recovered`. Customers can have a maximum of one of each type of
// alert per [credit balance currency](/product-catalog/prepurchase).
// `credit_balance_dropped` alerts require a list of thresholds to be provided
// while `credit_balance_depleted` and `credit_balance_recovered` alerts do not
// require thresholds.
//
// The first credit balance alert for a customer and currency records the
// customer's current balance, which later evaluations compare against to detect a
// drop, depletion or recovery. By default Orb computes that balance from live
// usage, which adds latency proportional to the customer's usage queries. Pass the
// `Orb-Cache-Control: cache` header to use the usage Orb has already processed
// instead. This is most useful when creating alerts for a customer you just
// created: they have no processed usage yet, so their starting balance is their
// credit grants, and Orb skips the usage queries. See
// [cached usage responses](/api-reference/cached-responses).
func (r *AlertService) NewForCustomer(ctx context.Context, customerID string, body AlertNewForCustomerParams, opts ...option.RequestOption) (res *Alert, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("alerts/customer_id/%s", requestconfig.EscapePathParam(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint creates a new alert to monitor a customer's credit balance. There
// are three types of alerts that can be scoped to customers:
// `credit_balance_depleted`, `credit_balance_dropped`, and
// `credit_balance_recovered`. Customers can have a maximum of one of each type of
// alert per [credit balance currency](/product-catalog/prepurchase).
// `credit_balance_dropped` alerts require a list of thresholds to be provided
// while `credit_balance_depleted` and `credit_balance_recovered` alerts do not
// require thresholds.
//
// The first credit balance alert for a customer and currency records the
// customer's current balance, which later evaluations compare against to detect a
// drop, depletion or recovery. By default Orb computes that balance from live
// usage, which adds latency proportional to the customer's usage queries. Pass the
// `Orb-Cache-Control: cache` header to use the usage Orb has already processed
// instead. This is most useful when creating alerts for a customer you just
// created: they have no processed usage yet, so their starting balance is their
// credit grants, and Orb skips the usage queries. See
// [cached usage responses](/api-reference/cached-responses).
func (r *AlertService) NewForExternalCustomer(ctx context.Context, externalCustomerID string, body AlertNewForExternalCustomerParams, opts ...option.RequestOption) (res *Alert, err error) {
	opts = slices.Concat(r.Options, opts)
	if externalCustomerID == "" {
		err = errors.New("missing required external_customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("alerts/external_customer_id/%s", requestconfig.EscapePathParam(externalCustomerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint is used to create alerts at the plan level. Plan level alerts are
// automatically propagated to all subscriptions associated with the plan. These
// alerts are scoped to a specific plan version; if no version is specified, the
// active plan version is used.
//
// Plan level alerts can be of three types: `usage_exceeded`, `cost_exceeded`, or
// `spend_exceeded`. A `usage_exceeded` alert is scoped to a particular metric and
// is triggered when the usage of that metric exceeds predefined thresholds during
// the current billing cycle. A `cost_exceeded` alert is triggered when the total
// amount due during the current billing cycle surpasses predefined thresholds.
// `cost_exceeded` alerts do not include burndown of pre-purchase credits. A
// `spend_exceeded` alert is triggered when the rated spend (the pricing subtotal,
// before invoice-level adjustments and credits) denominated in the alert's
// currency exceeds predefined thresholds during the current billing cycle;
// `price_filters` can scope which prices contribute. Each plan can have one
// `cost_exceeded` alert, one `usage_exceeded` alert per metric that is a part of
// the plan, and up to 50 `spend_exceeded` alerts, one per combination of currency
// and `price_filters`, so separate products can each have their own spend alert.
func (r *AlertService) NewForPlan(ctx context.Context, planID string, body AlertNewForPlanParams, opts ...option.RequestOption) (res *Alert, err error) {
	opts = slices.Concat(r.Options, opts)
	if planID == "" {
		err = errors.New("missing required plan_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("alerts/plan_id/%s", requestconfig.EscapePathParam(planID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint is used to create alerts at the subscription level.
//
// Subscription level alerts can be one of three types: `usage_exceeded`,
// `cost_exceeded`, or `spend_exceeded`. A `usage_exceeded` alert is scoped to a
// particular metric and is triggered when the usage of that metric exceeds
// predefined thresholds during the current billing cycle. A `cost_exceeded` alert
// is triggered when the total amount due during the current billing cycle
// surpasses predefined thresholds. `cost_exceeded` alerts do not include burndown
// of pre-purchase credits. A `spend_exceeded` alert is triggered when the rated
// spend (the pricing subtotal, before invoice-level adjustments and credits)
// denominated in the alert's currency exceeds predefined thresholds during the
// current billing cycle; `price_filters` can scope which prices contribute. Each
// subscription can have one `cost_exceeded` alert, one `usage_exceeded` alert per
// metric that is a part of the subscription, and up to 50 `spend_exceeded` alerts,
// one per combination of currency and `price_filters`, so separate products can
// each have their own spend alert.
func (r *AlertService) NewForSubscription(ctx context.Context, subscriptionID string, body AlertNewForSubscriptionParams, opts ...option.RequestOption) (res *Alert, err error) {
	opts = slices.Concat(r.Options, opts)
	if subscriptionID == "" {
		err = errors.New("missing required subscription_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("alerts/subscription_id/%s", requestconfig.EscapePathParam(subscriptionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint allows you to disable an alert. To disable a plan-level alert for
// a specific subscription, you must include the `subscription_id`. The
// `subscription_id` is not required for customer or subscription level alerts.
func (r *AlertService) Disable(ctx context.Context, alertConfigurationID string, body AlertDisableParams, opts ...option.RequestOption) (res *Alert, err error) {
	opts = slices.Concat(r.Options, opts)
	if alertConfigurationID == "" {
		err = errors.New("missing required alert_configuration_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("alerts/%s/disable", requestconfig.EscapePathParam(alertConfigurationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint allows you to enable an alert. To enable a plan-level alert for a
// specific subscription, you must include the `subscription_id`. The
// `subscription_id` is not required for customer or subscription level alerts.
func (r *AlertService) Enable(ctx context.Context, alertConfigurationID string, body AlertEnableParams, opts ...option.RequestOption) (res *Alert, err error) {
	opts = slices.Concat(r.Options, opts)
	if alertConfigurationID == "" {
		err = errors.New("missing required alert_configuration_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("alerts/%s/enable", requestconfig.EscapePathParam(alertConfigurationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// [Alerts within Orb](/product-catalog/configuring-alerts) monitor spending,
// usage, or credit balance and trigger webhooks when a threshold is exceeded.
//
// Alerts created through the API can be scoped to either customers or
// subscriptions.
type Alert struct {
	// Also referred to as alert_id in this documentation.
	ID string `json:"id" api:"required"`
	// The creation time of the resource in Orb.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The name of the currency the credit balance or invoice cost is denominated in.
	Currency string `json:"currency" api:"required,nullable"`
	// The customer the alert applies to.
	Customer shared.CustomerMinified `json:"customer" api:"required,nullable"`
	// Whether the alert is enabled or disabled.
	Enabled bool `json:"enabled" api:"required"`
	// The metric the alert applies to.
	Metric AlertMetric `json:"metric" api:"required,nullable"`
	// The plan the alert applies to.
	Plan AlertPlan `json:"plan" api:"required,nullable"`
	// The subscription the alert applies to.
	Subscription shared.SubscriptionMinified `json:"subscription" api:"required,nullable"`
	// The thresholds that define the conditions under which the alert will be
	// triggered.
	Thresholds []Threshold `json:"thresholds" api:"required,nullable"`
	// The type of alert. This must be a valid alert type.
	Type AlertType `json:"type" api:"required"`
	// The current status of the alert. This field is only present for credit balance
	// alerts.
	BalanceAlertStatus []AlertBalanceAlertStatus `json:"balance_alert_status" api:"nullable"`
	// The property keys to group cost alerts by. Only present for cost alerts with
	// grouping enabled.
	GroupingKeys []string `json:"grouping_keys" api:"nullable"`
	// Minified license type for alert serialization.
	LicenseType AlertLicenseType `json:"license_type" api:"nullable"`
	// Filters scoping which prices are included in spend and grouped cost alert
	// evaluation. Alerts use the price_id, item_id, and price_type fields only; the
	// alert's pricing unit is reported by currency.
	PriceFilters []AlertPriceFilter `json:"price_filters" api:"nullable"`
	// Per-group threshold overrides. Each override maps a specific combination of
	// grouping_keys values to a replacement threshold list. Only present for grouped
	// cost alerts that have at least one override.
	ThresholdOverrides []AlertThresholdOverride `json:"threshold_overrides" api:"nullable"`
	JSON               alertJSON                `json:"-"`
}

// alertJSON contains the JSON metadata for the struct [Alert]
type alertJSON struct {
	ID                 apijson.Field
	CreatedAt          apijson.Field
	Currency           apijson.Field
	Customer           apijson.Field
	Enabled            apijson.Field
	Metric             apijson.Field
	Plan               apijson.Field
	Subscription       apijson.Field
	Thresholds         apijson.Field
	Type               apijson.Field
	BalanceAlertStatus apijson.Field
	GroupingKeys       apijson.Field
	LicenseType        apijson.Field
	PriceFilters       apijson.Field
	ThresholdOverrides apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *Alert) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r alertJSON) RawJSON() string {
	return r.raw
}

// The metric the alert applies to.
type AlertMetric struct {
	ID   string          `json:"id" api:"required"`
	JSON alertMetricJSON `json:"-"`
}

// alertMetricJSON contains the JSON metadata for the struct [AlertMetric]
type alertMetricJSON struct {
	ID          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AlertMetric) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r alertMetricJSON) RawJSON() string {
	return r.raw
}

// The plan the alert applies to.
type AlertPlan struct {
	ID string `json:"id" api:"required,nullable"`
	// An optional user-defined ID for this plan resource, used throughout the system
	// as an alias for this Plan. Use this field to identify a plan by an existing
	// identifier in your system.
	ExternalPlanID string `json:"external_plan_id" api:"required,nullable"`
	Name           string `json:"name" api:"required,nullable"`
	PlanVersion    string `json:"plan_version" api:"required"`
	// The id of the default billing entity of this plan.
	BillingEntityID string        `json:"billing_entity_id" api:"nullable"`
	JSON            alertPlanJSON `json:"-"`
}

// alertPlanJSON contains the JSON metadata for the struct [AlertPlan]
type alertPlanJSON struct {
	ID              apijson.Field
	ExternalPlanID  apijson.Field
	Name            apijson.Field
	PlanVersion     apijson.Field
	BillingEntityID apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *AlertPlan) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r alertPlanJSON) RawJSON() string {
	return r.raw
}

// The type of alert. This must be a valid alert type.
type AlertType string

const (
	AlertTypeCreditBalanceDepleted          AlertType = "credit_balance_depleted"
	AlertTypeCreditBalanceDropped           AlertType = "credit_balance_dropped"
	AlertTypeCreditBalanceRecovered         AlertType = "credit_balance_recovered"
	AlertTypeUsageExceeded                  AlertType = "usage_exceeded"
	AlertTypeCostExceeded                   AlertType = "cost_exceeded"
	AlertTypeSpendExceeded                  AlertType = "spend_exceeded"
	AlertTypeLicenseBalanceThresholdReached AlertType = "license_balance_threshold_reached"
)

func (r AlertType) IsKnown() bool {
	switch r {
	case AlertTypeCreditBalanceDepleted, AlertTypeCreditBalanceDropped, AlertTypeCreditBalanceRecovered, AlertTypeUsageExceeded, AlertTypeCostExceeded, AlertTypeSpendExceeded, AlertTypeLicenseBalanceThresholdReached:
		return true
	}
	return false
}

// Alert status is used to determine if an alert is currently in-alert or not.
type AlertBalanceAlertStatus struct {
	// Whether the alert is currently in-alert or not.
	InAlert bool `json:"in_alert" api:"required"`
	// The value of the threshold that defines the alert status.
	ThresholdValue float64                     `json:"threshold_value" api:"required"`
	JSON           alertBalanceAlertStatusJSON `json:"-"`
}

// alertBalanceAlertStatusJSON contains the JSON metadata for the struct
// [AlertBalanceAlertStatus]
type alertBalanceAlertStatusJSON struct {
	InAlert        apijson.Field
	ThresholdValue apijson.Field
	raw            string
	ExtraFields    map[string]apijson.Field
}

func (r *AlertBalanceAlertStatus) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r alertBalanceAlertStatusJSON) RawJSON() string {
	return r.raw
}

// Minified license type for alert serialization.
type AlertLicenseType struct {
	ID   string               `json:"id" api:"required"`
	JSON alertLicenseTypeJSON `json:"-"`
}

// alertLicenseTypeJSON contains the JSON metadata for the struct
// [AlertLicenseType]
type alertLicenseTypeJSON struct {
	ID          apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AlertLicenseType) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r alertLicenseTypeJSON) RawJSON() string {
	return r.raw
}

type AlertPriceFilter struct {
	// The property of the price to filter on.
	Field AlertPriceFiltersField `json:"field" api:"required"`
	// Should prices that match the filter be included or excluded.
	Operator AlertPriceFiltersOperator `json:"operator" api:"required"`
	// The IDs or values that match this filter.
	Values []string             `json:"values" api:"required"`
	JSON   alertPriceFilterJSON `json:"-"`
}

// alertPriceFilterJSON contains the JSON metadata for the struct
// [AlertPriceFilter]
type alertPriceFilterJSON struct {
	Field       apijson.Field
	Operator    apijson.Field
	Values      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AlertPriceFilter) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r alertPriceFilterJSON) RawJSON() string {
	return r.raw
}

// The property of the price to filter on.
type AlertPriceFiltersField string

const (
	AlertPriceFiltersFieldPriceID       AlertPriceFiltersField = "price_id"
	AlertPriceFiltersFieldItemID        AlertPriceFiltersField = "item_id"
	AlertPriceFiltersFieldPriceType     AlertPriceFiltersField = "price_type"
	AlertPriceFiltersFieldCurrency      AlertPriceFiltersField = "currency"
	AlertPriceFiltersFieldPricingUnitID AlertPriceFiltersField = "pricing_unit_id"
)

func (r AlertPriceFiltersField) IsKnown() bool {
	switch r {
	case AlertPriceFiltersFieldPriceID, AlertPriceFiltersFieldItemID, AlertPriceFiltersFieldPriceType, AlertPriceFiltersFieldCurrency, AlertPriceFiltersFieldPricingUnitID:
		return true
	}
	return false
}

// Should prices that match the filter be included or excluded.
type AlertPriceFiltersOperator string

const (
	AlertPriceFiltersOperatorIncludes AlertPriceFiltersOperator = "includes"
	AlertPriceFiltersOperatorExcludes AlertPriceFiltersOperator = "excludes"
)

func (r AlertPriceFiltersOperator) IsKnown() bool {
	switch r {
	case AlertPriceFiltersOperatorIncludes, AlertPriceFiltersOperatorExcludes:
		return true
	}
	return false
}

// A per-group threshold override on a grouped cost alert.
//
// An empty `thresholds` list means the group is silenced (never fires). A
// non-empty list fully replaces the default thresholds for that group.
type AlertThresholdOverride struct {
	// The values identifying this group, ordered to match group_keys when set and the
	// alert's grouping_keys otherwise.
	GroupValues []string `json:"group_values" api:"required"`
	// The thresholds applied to this group. An empty list means the group is silenced.
	Thresholds []Threshold `json:"thresholds" api:"required"`
	// The subset of the alert's grouping_keys this override binds. Null when the
	// override targets one exact group across every grouping key.
	GroupKeys []string                   `json:"group_keys" api:"nullable"`
	JSON      alertThresholdOverrideJSON `json:"-"`
}

// alertThresholdOverrideJSON contains the JSON metadata for the struct
// [AlertThresholdOverride]
type alertThresholdOverrideJSON struct {
	GroupValues apijson.Field
	Thresholds  apijson.Field
	GroupKeys   apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *AlertThresholdOverride) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r alertThresholdOverrideJSON) RawJSON() string {
	return r.raw
}

// Thresholds are used to define the conditions under which an alert will be
// triggered.
type Threshold struct {
	// The value at which an alert will fire. For credit balance alerts, the alert will
	// fire at or below this value. For usage and cost alerts, the alert will fire at
	// or above this value.
	Value float64       `json:"value" api:"required"`
	JSON  thresholdJSON `json:"-"`
}

// thresholdJSON contains the JSON metadata for the struct [Threshold]
type thresholdJSON struct {
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *Threshold) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r thresholdJSON) RawJSON() string {
	return r.raw
}

// Thresholds are used to define the conditions under which an alert will be
// triggered.
type ThresholdParam struct {
	// The value at which an alert will fire. For credit balance alerts, the alert will
	// fire at or below this value. For usage and cost alerts, the alert will fire at
	// or above this value.
	Value param.Field[float64] `json:"value" api:"required"`
}

func (r ThresholdParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type AlertUpdateParams struct {
	// The thresholds that define the values at which the alert will be triggered.
	Thresholds param.Field[[]ThresholdParam] `json:"thresholds" api:"required"`
	// Replaces the price filters on the alert; an empty list clears them. Only
	// applicable to spend_exceeded alerts and to cost_exceeded alerts with
	// grouping_keys set. Alerts accept the price_id, item_id, and price_type fields
	// only. Omit to leave unchanged.
	PriceFilters param.Field[[]AlertUpdateParamsPriceFilter] `json:"price_filters"`
	// Replaces the per-group threshold overrides on a grouped cost alert; an empty
	// list clears them. Only applicable to cost alerts with grouping_keys. Omit to
	// leave unchanged.
	ThresholdOverrides param.Field[[]AlertUpdateParamsThresholdOverride] `json:"threshold_overrides"`
}

func (r AlertUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type AlertUpdateParamsPriceFilter struct {
	// The property of the price to filter on.
	Field param.Field[AlertUpdateParamsPriceFiltersField] `json:"field" api:"required"`
	// Should prices that match the filter be included or excluded.
	Operator param.Field[AlertUpdateParamsPriceFiltersOperator] `json:"operator" api:"required"`
	// The IDs or values that match this filter.
	Values param.Field[[]string] `json:"values" api:"required"`
}

func (r AlertUpdateParamsPriceFilter) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The property of the price to filter on.
type AlertUpdateParamsPriceFiltersField string

const (
	AlertUpdateParamsPriceFiltersFieldPriceID       AlertUpdateParamsPriceFiltersField = "price_id"
	AlertUpdateParamsPriceFiltersFieldItemID        AlertUpdateParamsPriceFiltersField = "item_id"
	AlertUpdateParamsPriceFiltersFieldPriceType     AlertUpdateParamsPriceFiltersField = "price_type"
	AlertUpdateParamsPriceFiltersFieldCurrency      AlertUpdateParamsPriceFiltersField = "currency"
	AlertUpdateParamsPriceFiltersFieldPricingUnitID AlertUpdateParamsPriceFiltersField = "pricing_unit_id"
)

func (r AlertUpdateParamsPriceFiltersField) IsKnown() bool {
	switch r {
	case AlertUpdateParamsPriceFiltersFieldPriceID, AlertUpdateParamsPriceFiltersFieldItemID, AlertUpdateParamsPriceFiltersFieldPriceType, AlertUpdateParamsPriceFiltersFieldCurrency, AlertUpdateParamsPriceFiltersFieldPricingUnitID:
		return true
	}
	return false
}

// Should prices that match the filter be included or excluded.
type AlertUpdateParamsPriceFiltersOperator string

const (
	AlertUpdateParamsPriceFiltersOperatorIncludes AlertUpdateParamsPriceFiltersOperator = "includes"
	AlertUpdateParamsPriceFiltersOperatorExcludes AlertUpdateParamsPriceFiltersOperator = "excludes"
)

func (r AlertUpdateParamsPriceFiltersOperator) IsKnown() bool {
	switch r {
	case AlertUpdateParamsPriceFiltersOperatorIncludes, AlertUpdateParamsPriceFiltersOperatorExcludes:
		return true
	}
	return false
}

// Per-group threshold override on a grouped cost alert.
//
// - An empty `thresholds` list silences alerts for this group (never fires).
// - A non-empty list fully replaces the default thresholds for this group.
type AlertUpdateParamsThresholdOverride struct {
	// The values of the grouping keys that identify this group. The list length must
	// match group_keys when it is set, and the alert's grouping_keys otherwise, with
	// values in the same order as whichever applies.
	GroupValues param.Field[[]string] `json:"group_values" api:"required"`
	// The thresholds to apply to this group. An empty list silences alerts for this
	// group. A non-empty list fully replaces the default thresholds for this group.
	Thresholds param.Field[[]ThresholdParam] `json:"thresholds" api:"required"`
	// The subset of the alert's grouping_keys that this override binds. Any grouping
	// key not named is unconstrained, so the override applies to every group matching
	// the named values. When omitted, group_values must cover every grouping key in
	// order.
	GroupKeys param.Field[[]string] `json:"group_keys"`
}

func (r AlertUpdateParamsThresholdOverride) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type AlertListParams struct {
	CreatedAtGt  param.Field[time.Time] `query:"created_at[gt]" format:"date-time"`
	CreatedAtGte param.Field[time.Time] `query:"created_at[gte]" format:"date-time"`
	CreatedAtLt  param.Field[time.Time] `query:"created_at[lt]" format:"date-time"`
	CreatedAtLte param.Field[time.Time] `query:"created_at[lte]" format:"date-time"`
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor param.Field[string] `query:"cursor"`
	// Fetch alerts scoped to this customer_id
	CustomerID param.Field[string] `query:"customer_id"`
	// Fetch alerts scoped to this external_customer_id
	ExternalCustomerID param.Field[string] `query:"external_customer_id"`
	// The number of items to fetch. Defaults to 20.
	Limit param.Field[int64] `query:"limit"`
	// Fetch alerts scoped to this subscription_id
	SubscriptionID param.Field[string] `query:"subscription_id"`
}

// URLQuery serializes [AlertListParams]'s query parameters as `url.Values`.
func (r AlertListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AlertNewForCustomerParams struct {
	// The case sensitive currency or custom pricing unit to use for this alert.
	Currency param.Field[string] `json:"currency" api:"required"`
	// The type of alert to create. This must be a valid alert type.
	Type param.Field[AlertNewForCustomerParamsType] `json:"type" api:"required"`
	// The thresholds that define the values at which the alert will be triggered.
	Thresholds param.Field[[]ThresholdParam] `json:"thresholds"`
}

func (r AlertNewForCustomerParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The type of alert to create. This must be a valid alert type.
type AlertNewForCustomerParamsType string

const (
	AlertNewForCustomerParamsTypeCreditBalanceDepleted  AlertNewForCustomerParamsType = "credit_balance_depleted"
	AlertNewForCustomerParamsTypeCreditBalanceDropped   AlertNewForCustomerParamsType = "credit_balance_dropped"
	AlertNewForCustomerParamsTypeCreditBalanceRecovered AlertNewForCustomerParamsType = "credit_balance_recovered"
)

func (r AlertNewForCustomerParamsType) IsKnown() bool {
	switch r {
	case AlertNewForCustomerParamsTypeCreditBalanceDepleted, AlertNewForCustomerParamsTypeCreditBalanceDropped, AlertNewForCustomerParamsTypeCreditBalanceRecovered:
		return true
	}
	return false
}

type AlertNewForExternalCustomerParams struct {
	// The case sensitive currency or custom pricing unit to use for this alert.
	Currency param.Field[string] `json:"currency" api:"required"`
	// The type of alert to create. This must be a valid alert type.
	Type param.Field[AlertNewForExternalCustomerParamsType] `json:"type" api:"required"`
	// The thresholds that define the values at which the alert will be triggered.
	Thresholds param.Field[[]ThresholdParam] `json:"thresholds"`
}

func (r AlertNewForExternalCustomerParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The type of alert to create. This must be a valid alert type.
type AlertNewForExternalCustomerParamsType string

const (
	AlertNewForExternalCustomerParamsTypeCreditBalanceDepleted  AlertNewForExternalCustomerParamsType = "credit_balance_depleted"
	AlertNewForExternalCustomerParamsTypeCreditBalanceDropped   AlertNewForExternalCustomerParamsType = "credit_balance_dropped"
	AlertNewForExternalCustomerParamsTypeCreditBalanceRecovered AlertNewForExternalCustomerParamsType = "credit_balance_recovered"
)

func (r AlertNewForExternalCustomerParamsType) IsKnown() bool {
	switch r {
	case AlertNewForExternalCustomerParamsTypeCreditBalanceDepleted, AlertNewForExternalCustomerParamsTypeCreditBalanceDropped, AlertNewForExternalCustomerParamsTypeCreditBalanceRecovered:
		return true
	}
	return false
}

type AlertNewForPlanParams struct {
	// The thresholds that define the values at which the alert will be triggered.
	Thresholds param.Field[[]ThresholdParam] `json:"thresholds" api:"required"`
	// The type of alert to create. This must be a valid alert type.
	Type param.Field[AlertNewForPlanParamsType] `json:"type" api:"required"`
	// The case sensitive currency or custom pricing unit the alert is denominated in.
	// Required for spend_exceeded alerts and when grouping_keys is set.
	Currency param.Field[string] `json:"currency"`
	// The property keys to group cost alerts by. Only applicable for cost_exceeded
	// alerts.
	GroupingKeys param.Field[[]string] `json:"grouping_keys"`
	// The metric to track usage for.
	MetricID param.Field[string] `json:"metric_id"`
	// The plan version to create alerts for. If not specified, the default will be the
	// plan's active plan version.
	PlanVersion param.Field[int64] `json:"plan_version"`
	// Filters to scope which prices are included in alert evaluation. Supports
	// filtering by price_id, item_id, or price_type with includes/excludes operators.
	// Only applicable to spend_exceeded alerts and to cost_exceeded alerts with
	// grouping_keys set.
	PriceFilters param.Field[[]AlertNewForPlanParamsPriceFilter] `json:"price_filters"`
}

func (r AlertNewForPlanParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The type of alert to create. This must be a valid alert type.
type AlertNewForPlanParamsType string

const (
	AlertNewForPlanParamsTypeUsageExceeded AlertNewForPlanParamsType = "usage_exceeded"
	AlertNewForPlanParamsTypeCostExceeded  AlertNewForPlanParamsType = "cost_exceeded"
	AlertNewForPlanParamsTypeSpendExceeded AlertNewForPlanParamsType = "spend_exceeded"
)

func (r AlertNewForPlanParamsType) IsKnown() bool {
	switch r {
	case AlertNewForPlanParamsTypeUsageExceeded, AlertNewForPlanParamsTypeCostExceeded, AlertNewForPlanParamsTypeSpendExceeded:
		return true
	}
	return false
}

type AlertNewForPlanParamsPriceFilter struct {
	// The property of the price to filter on.
	Field param.Field[AlertNewForPlanParamsPriceFiltersField] `json:"field" api:"required"`
	// Should prices that match the filter be included or excluded.
	Operator param.Field[AlertNewForPlanParamsPriceFiltersOperator] `json:"operator" api:"required"`
	// The IDs or values that match this filter.
	Values param.Field[[]string] `json:"values" api:"required"`
}

func (r AlertNewForPlanParamsPriceFilter) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The property of the price to filter on.
type AlertNewForPlanParamsPriceFiltersField string

const (
	AlertNewForPlanParamsPriceFiltersFieldPriceID       AlertNewForPlanParamsPriceFiltersField = "price_id"
	AlertNewForPlanParamsPriceFiltersFieldItemID        AlertNewForPlanParamsPriceFiltersField = "item_id"
	AlertNewForPlanParamsPriceFiltersFieldPriceType     AlertNewForPlanParamsPriceFiltersField = "price_type"
	AlertNewForPlanParamsPriceFiltersFieldCurrency      AlertNewForPlanParamsPriceFiltersField = "currency"
	AlertNewForPlanParamsPriceFiltersFieldPricingUnitID AlertNewForPlanParamsPriceFiltersField = "pricing_unit_id"
)

func (r AlertNewForPlanParamsPriceFiltersField) IsKnown() bool {
	switch r {
	case AlertNewForPlanParamsPriceFiltersFieldPriceID, AlertNewForPlanParamsPriceFiltersFieldItemID, AlertNewForPlanParamsPriceFiltersFieldPriceType, AlertNewForPlanParamsPriceFiltersFieldCurrency, AlertNewForPlanParamsPriceFiltersFieldPricingUnitID:
		return true
	}
	return false
}

// Should prices that match the filter be included or excluded.
type AlertNewForPlanParamsPriceFiltersOperator string

const (
	AlertNewForPlanParamsPriceFiltersOperatorIncludes AlertNewForPlanParamsPriceFiltersOperator = "includes"
	AlertNewForPlanParamsPriceFiltersOperatorExcludes AlertNewForPlanParamsPriceFiltersOperator = "excludes"
)

func (r AlertNewForPlanParamsPriceFiltersOperator) IsKnown() bool {
	switch r {
	case AlertNewForPlanParamsPriceFiltersOperatorIncludes, AlertNewForPlanParamsPriceFiltersOperatorExcludes:
		return true
	}
	return false
}

type AlertNewForSubscriptionParams struct {
	// The thresholds that define the values at which the alert will be triggered.
	Thresholds param.Field[[]ThresholdParam] `json:"thresholds" api:"required"`
	// The type of alert to create. This must be a valid alert type.
	Type param.Field[AlertNewForSubscriptionParamsType] `json:"type" api:"required"`
	// The case sensitive currency or custom pricing unit the alert is denominated in.
	// Required for spend_exceeded alerts and when grouping_keys is set.
	Currency param.Field[string] `json:"currency"`
	// The property keys to group cost alerts by. Only applicable for cost_exceeded
	// alerts.
	GroupingKeys param.Field[[]string] `json:"grouping_keys"`
	// The metric to track usage for.
	MetricID param.Field[string] `json:"metric_id"`
	// Filters to scope which prices are included in alert evaluation. Supports
	// filtering by price_id, item_id, or price_type with includes/excludes operators.
	// Only applicable to spend_exceeded alerts and to cost_exceeded alerts with
	// grouping_keys set.
	PriceFilters param.Field[[]AlertNewForSubscriptionParamsPriceFilter] `json:"price_filters"`
	// Per-group threshold overrides. Each override maps a specific combination of
	// grouping_keys values to a list of thresholds that fully replaces the default
	// thresholds for that group. An empty thresholds list silences the group. Groups
	// without an override use the default thresholds. Only applicable when
	// grouping_keys is set.
	ThresholdOverrides param.Field[[]AlertNewForSubscriptionParamsThresholdOverride] `json:"threshold_overrides"`
}

func (r AlertNewForSubscriptionParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The type of alert to create. This must be a valid alert type.
type AlertNewForSubscriptionParamsType string

const (
	AlertNewForSubscriptionParamsTypeUsageExceeded AlertNewForSubscriptionParamsType = "usage_exceeded"
	AlertNewForSubscriptionParamsTypeCostExceeded  AlertNewForSubscriptionParamsType = "cost_exceeded"
	AlertNewForSubscriptionParamsTypeSpendExceeded AlertNewForSubscriptionParamsType = "spend_exceeded"
)

func (r AlertNewForSubscriptionParamsType) IsKnown() bool {
	switch r {
	case AlertNewForSubscriptionParamsTypeUsageExceeded, AlertNewForSubscriptionParamsTypeCostExceeded, AlertNewForSubscriptionParamsTypeSpendExceeded:
		return true
	}
	return false
}

type AlertNewForSubscriptionParamsPriceFilter struct {
	// The property of the price to filter on.
	Field param.Field[AlertNewForSubscriptionParamsPriceFiltersField] `json:"field" api:"required"`
	// Should prices that match the filter be included or excluded.
	Operator param.Field[AlertNewForSubscriptionParamsPriceFiltersOperator] `json:"operator" api:"required"`
	// The IDs or values that match this filter.
	Values param.Field[[]string] `json:"values" api:"required"`
}

func (r AlertNewForSubscriptionParamsPriceFilter) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The property of the price to filter on.
type AlertNewForSubscriptionParamsPriceFiltersField string

const (
	AlertNewForSubscriptionParamsPriceFiltersFieldPriceID       AlertNewForSubscriptionParamsPriceFiltersField = "price_id"
	AlertNewForSubscriptionParamsPriceFiltersFieldItemID        AlertNewForSubscriptionParamsPriceFiltersField = "item_id"
	AlertNewForSubscriptionParamsPriceFiltersFieldPriceType     AlertNewForSubscriptionParamsPriceFiltersField = "price_type"
	AlertNewForSubscriptionParamsPriceFiltersFieldCurrency      AlertNewForSubscriptionParamsPriceFiltersField = "currency"
	AlertNewForSubscriptionParamsPriceFiltersFieldPricingUnitID AlertNewForSubscriptionParamsPriceFiltersField = "pricing_unit_id"
)

func (r AlertNewForSubscriptionParamsPriceFiltersField) IsKnown() bool {
	switch r {
	case AlertNewForSubscriptionParamsPriceFiltersFieldPriceID, AlertNewForSubscriptionParamsPriceFiltersFieldItemID, AlertNewForSubscriptionParamsPriceFiltersFieldPriceType, AlertNewForSubscriptionParamsPriceFiltersFieldCurrency, AlertNewForSubscriptionParamsPriceFiltersFieldPricingUnitID:
		return true
	}
	return false
}

// Should prices that match the filter be included or excluded.
type AlertNewForSubscriptionParamsPriceFiltersOperator string

const (
	AlertNewForSubscriptionParamsPriceFiltersOperatorIncludes AlertNewForSubscriptionParamsPriceFiltersOperator = "includes"
	AlertNewForSubscriptionParamsPriceFiltersOperatorExcludes AlertNewForSubscriptionParamsPriceFiltersOperator = "excludes"
)

func (r AlertNewForSubscriptionParamsPriceFiltersOperator) IsKnown() bool {
	switch r {
	case AlertNewForSubscriptionParamsPriceFiltersOperatorIncludes, AlertNewForSubscriptionParamsPriceFiltersOperatorExcludes:
		return true
	}
	return false
}

// Per-group threshold override on a grouped cost alert.
//
// - An empty `thresholds` list silences alerts for this group (never fires).
// - A non-empty list fully replaces the default thresholds for this group.
type AlertNewForSubscriptionParamsThresholdOverride struct {
	// The values of the grouping keys that identify this group. The list length must
	// match group_keys when it is set, and the alert's grouping_keys otherwise, with
	// values in the same order as whichever applies.
	GroupValues param.Field[[]string] `json:"group_values" api:"required"`
	// The thresholds to apply to this group. An empty list silences alerts for this
	// group. A non-empty list fully replaces the default thresholds for this group.
	Thresholds param.Field[[]ThresholdParam] `json:"thresholds" api:"required"`
	// The subset of the alert's grouping_keys that this override binds. Any grouping
	// key not named is unconstrained, so the override applies to every group matching
	// the named values. When omitted, group_values must cover every grouping key in
	// order.
	GroupKeys param.Field[[]string] `json:"group_keys"`
}

func (r AlertNewForSubscriptionParamsThresholdOverride) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type AlertDisableParams struct {
	// Used to update the status of a plan alert scoped to this subscription_id
	SubscriptionID param.Field[string] `query:"subscription_id"`
}

// URLQuery serializes [AlertDisableParams]'s query parameters as `url.Values`.
func (r AlertDisableParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AlertEnableParams struct {
	// Used to update the status of a plan alert scoped to this subscription_id
	SubscriptionID param.Field[string] `query:"subscription_id"`
}

// URLQuery serializes [AlertEnableParams]'s query parameters as `url.Values`.
func (r AlertEnableParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
