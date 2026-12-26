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
)

// The Metric resource represents a calculation of a quantity based on events.
// Metrics are defined by the query that transforms raw usage events into
// meaningful values for your customers.
//
// MetricService contains methods and other services that help with interacting
// with the orb API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMetricService] method instead.
type MetricService struct {
	Options []option.RequestOption
}

// NewMetricService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewMetricService(opts ...option.RequestOption) (r *MetricService) {
	r = &MetricService{}
	r.Options = opts
	return
}

// This endpoint is used to create a [metric](/core-concepts###metric) using a SQL
// string. See [SQL support](/extensibility/advanced-metrics#sql-support) for a
// description of constructing SQL queries with examples.
func (r *MetricService) New(ctx context.Context, body MetricNewParams, opts ...option.RequestOption) (res *BillableMetric, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "metrics"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint allows you to update the `name`, `description`, `item_id`, and
// `metadata` properties on a metric. Fields left out of the request are not
// changed, and `name` cannot be empty. If you pass `null` for the metadata value,
// it will clear any existing metadata for that metric. Changing `item_id` applies
// to prices created on the metric afterwards; existing prices keep the item they
// were created with.
//
// While a metric is in `draft` status, its `sql` can also be changed. Use
// [publish metric](/api-reference/metric/publish-metric) to make a draft metric
// active.
func (r *MetricService) Update(ctx context.Context, metricID string, body MetricUpdateParams, opts ...option.RequestOption) (res *BillableMetric, err error) {
	opts = slices.Concat(r.Options, opts)
	if metricID == "" {
		err = errors.New("missing required metric_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("metrics/%s", requestconfig.EscapePathParam(metricID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// This endpoint is used to list [metrics](/core-concepts#metric). It returns
// information about the metrics including its name, description, and item.
//
// Pass `status` to only return metrics with that status, e.g. `status=active` to
// leave out archived metrics.
func (r *MetricService) List(ctx context.Context, query MetricListParams, opts ...option.RequestOption) (res *pagination.Page[BillableMetric], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "metrics"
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

// This endpoint is used to list [metrics](/core-concepts#metric). It returns
// information about the metrics including its name, description, and item.
//
// Pass `status` to only return metrics with that status, e.g. `status=active` to
// leave out archived metrics.
func (r *MetricService) ListAutoPaging(ctx context.Context, query MetricListParams, opts ...option.RequestOption) *pagination.PageAutoPager[BillableMetric] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// This endpoint archives a [metric](/core-concepts#metric). Archived metrics are
// left out of `GET /v1/metrics` when filtering with `status=active`, and can't be
// chosen when creating new plans in the Orb dashboard.
//
// Archiving does not change existing prices, plans, or subscriptions that use the
// metric, and usage on those prices continues to be billed. A metric that is
// already archived cannot be archived again.
func (r *MetricService) Archive(ctx context.Context, metricID string, opts ...option.RequestOption) (res *BillableMetric, err error) {
	opts = slices.Concat(r.Options, opts)
	if metricID == "" {
		err = errors.New("missing required metric_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("metrics/%s/archive", requestconfig.EscapePathParam(metricID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This endpoint is used to fetch [metric](/core-concepts#metric) details given a
// metric identifier. It returns information about the metrics including its name,
// description, and item.
func (r *MetricService) Fetch(ctx context.Context, metricID string, opts ...option.RequestOption) (res *BillableMetric, err error) {
	opts = slices.Concat(r.Options, opts)
	if metricID == "" {
		err = errors.New("missing required metric_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("metrics/%s", requestconfig.EscapePathParam(metricID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// This endpoint publishes a [metric](/core-concepts#metric) in `draft` status,
// making it `active`. Only draft metrics can be published, and an active metric
// can't be moved back into `draft`, so its `sql` can no longer be changed.
func (r *MetricService) Publish(ctx context.Context, metricID string, opts ...option.RequestOption) (res *BillableMetric, err error) {
	opts = slices.Concat(r.Options, opts)
	if metricID == "" {
		err = errors.New("missing required metric_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("metrics/%s/publish", requestconfig.EscapePathParam(metricID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This endpoint restores an archived [metric](/core-concepts#metric) to `active`,
// so it can be chosen for new plans again. Only archived metrics can be
// unarchived.
func (r *MetricService) Unarchive(ctx context.Context, metricID string, opts ...option.RequestOption) (res *BillableMetric, err error) {
	opts = slices.Concat(r.Options, opts)
	if metricID == "" {
		err = errors.New("missing required metric_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("metrics/%s/unarchive", requestconfig.EscapePathParam(metricID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// The Metric resource represents a calculation of a quantity based on events.
// Metrics are defined by the query that transforms raw usage events into
// meaningful values for your customers.
type BillableMetric struct {
	ID          string `json:"id" api:"required"`
	Description string `json:"description" api:"required,nullable"`
	// The Item resource represents a sellable product or good. Items are associated
	// with all line items, billable metrics, and prices and are used for defining
	// external sync behavior for invoices and tax calculation purposes.
	Item Item `json:"item" api:"required"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata map[string]string `json:"metadata" api:"required"`
	Name     string            `json:"name" api:"required"`
	// The SQL definition of the metric. For metrics defined via configuration rather
	// than SQL, this is a derived SQL representation.
	Sql                  string                   `json:"sql" api:"required"`
	Status               BillableMetricStatus     `json:"status" api:"required"`
	ParameterDefinitions []map[string]interface{} `json:"parameter_definitions" api:"nullable"`
	JSON                 billableMetricJSON       `json:"-"`
}

// billableMetricJSON contains the JSON metadata for the struct [BillableMetric]
type billableMetricJSON struct {
	ID                   apijson.Field
	Description          apijson.Field
	Item                 apijson.Field
	Metadata             apijson.Field
	Name                 apijson.Field
	Sql                  apijson.Field
	Status               apijson.Field
	ParameterDefinitions apijson.Field
	raw                  string
	ExtraFields          map[string]apijson.Field
}

func (r *BillableMetric) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r billableMetricJSON) RawJSON() string {
	return r.raw
}

type BillableMetricStatus string

const (
	BillableMetricStatusActive   BillableMetricStatus = "active"
	BillableMetricStatusDraft    BillableMetricStatus = "draft"
	BillableMetricStatusArchived BillableMetricStatus = "archived"
)

func (r BillableMetricStatus) IsKnown() bool {
	switch r {
	case BillableMetricStatusActive, BillableMetricStatusDraft, BillableMetricStatusArchived:
		return true
	}
	return false
}

type MetricNewParams struct {
	// A description of the metric.
	Description param.Field[string] `json:"description" api:"required"`
	// The id of the item
	ItemID param.Field[string] `json:"item_id" api:"required"`
	// The name of the metric.
	Name param.Field[string] `json:"name" api:"required"`
	// A sql string defining the metric.
	Sql param.Field[string] `json:"sql" api:"required"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// The status of the metric to create (either active or draft). If not specified,
	// this defaults to active. A draft metric's `sql` and `item_id` can be changed
	// until it's published.
	Status param.Field[MetricNewParamsStatus] `json:"status"`
}

func (r MetricNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The status of the metric to create (either active or draft). If not specified,
// this defaults to active. A draft metric's `sql` and `item_id` can be changed
// until it's published.
type MetricNewParamsStatus string

const (
	MetricNewParamsStatusActive MetricNewParamsStatus = "active"
	MetricNewParamsStatusDraft  MetricNewParamsStatus = "draft"
)

func (r MetricNewParamsStatus) IsKnown() bool {
	switch r {
	case MetricNewParamsStatusActive, MetricNewParamsStatusDraft:
		return true
	}
	return false
}

type MetricUpdateParams struct {
	// A description of the metric.
	Description param.Field[string] `json:"description"`
	// The id of the item to associate the metric with. Prices created on the metric
	// afterwards use the new item; existing prices keep the item they were created
	// with.
	ItemID param.Field[string] `json:"item_id"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// The name of the metric.
	Name param.Field[string] `json:"name"`
	// A new sql string defining the metric. Can only be changed while the metric is in
	// `draft` status and no price uses it. If the metric has parameters, the new sql
	// must use the same ones.
	Sql param.Field[string] `json:"sql"`
}

func (r MetricUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type MetricListParams struct {
	CreatedAtGt  param.Field[time.Time] `query:"created_at[gt]" format:"date-time"`
	CreatedAtGte param.Field[time.Time] `query:"created_at[gte]" format:"date-time"`
	CreatedAtLt  param.Field[time.Time] `query:"created_at[lt]" format:"date-time"`
	CreatedAtLte param.Field[time.Time] `query:"created_at[lte]" format:"date-time"`
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor param.Field[string] `query:"cursor"`
	// The number of items to fetch. Defaults to 20.
	Limit param.Field[int64] `query:"limit"`
	// The metric status to filter to ('active', 'archived', or 'draft').
	Status param.Field[MetricListParamsStatus] `query:"status"`
}

// URLQuery serializes [MetricListParams]'s query parameters as `url.Values`.
func (r MetricListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The metric status to filter to ('active', 'archived', or 'draft').
type MetricListParamsStatus string

const (
	MetricListParamsStatusActive   MetricListParamsStatus = "active"
	MetricListParamsStatusDraft    MetricListParamsStatus = "draft"
	MetricListParamsStatusArchived MetricListParamsStatus = "archived"
)

func (r MetricListParamsStatus) IsKnown() bool {
	switch r {
	case MetricListParamsStatusActive, MetricListParamsStatusDraft, MetricListParamsStatusArchived:
		return true
	}
	return false
}
