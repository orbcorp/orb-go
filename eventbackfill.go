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

// The [Event](/core-concepts#event) resource represents a usage event that has
// been created for a customer. Events are the core of Orb's usage-based billing
// model, and are used to calculate the usage charges for a given billing period.
//
// EventBackfillService contains methods and other services that help with
// interacting with the orb API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewEventBackfillService] method instead.
type EventBackfillService struct {
	Options []option.RequestOption
}

// NewEventBackfillService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewEventBackfillService(opts ...option.RequestOption) (r *EventBackfillService) {
	r = &EventBackfillService{}
	r.Options = opts
	return
}

// Creating the backfill enables adding or replacing past events, even those that
// are older than the ingestion grace period. Performing a backfill in Orb involves
// 3 steps:
//
//  1. Create the backfill, specifying its parameters.
//  2. [Ingest](/api-reference/event/ingest-events) usage events, referencing the
//     backfill (query parameter `backfill_id`).
//  3. [Close](close-backfill) the backfill, propagating the update in past usage
//     throughout Orb.
//
// Changes from a backfill are not reflected until the backfill is closed, so you
// won’t need to worry about your customers seeing partially updated usage data.
// Backfills are also reversible, so you’ll be able to revert a backfill if you’ve
// made a mistake.
//
// This endpoint will return a backfill object, which contains an `id`. That `id`
// can then be used as the `backfill_id` query parameter to the event ingestion
// endpoint to associate ingested events with this backfill. The effects (e.g.
// updated usage graphs) of this backfill will not take place until the backfill is
// closed.
//
// If the `replace_existing_events` is `true`, existing events in the backfill's
// timeframe will be replaced with the newly ingested events associated with the
// backfill. If `false`, newly ingested events will be added to the existing
// events.
//
// If a `customer_id` or `external_customer_id` is specified, the backfill will
// only affect events for that customer. If neither is specified, the backfill will
// affect all customers.
//
// When `replace_existing_events` is `true`, this indicates that existing events in
// the timeframe should no longer be counted towards invoiced usage. In this
// scenario, the parameter `deprecation_filter` can be optionally added which
// enables filtering using
// [computed properties](/extensibility/advanced-metrics#computed-properties). The
// expressiveness of computed properties allows you to deprecate existing events
// based on both a period of time and specific property values. When
// `deprecation_filter` is provided, the timeframe may extend to `now` rather than
// the event reporting grace boundary. Matching events that arrive later with
// timestamps inside the timeframe will also be deprecated.
//
// A backfill may not overlap in timeframe with another backfill in a pending or
// pending_revert state for the same customer, or with any account-wide backfill in
// one of those states. Backfills scoped to different customers may have
// overlapping timeframes.
func (r *EventBackfillService) New(ctx context.Context, body EventBackfillNewParams, opts ...option.RequestOption) (res *EventBackfillNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "events/backfills"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint returns a list of all backfills in a list format.
//
// The list of backfills is ordered starting from the most recently created
// backfill. The response also includes
// [`pagination_metadata`](/api-reference/pagination), which lets the caller
// retrieve the next page of results if they exist.
//
// Use `customer_id` and `status` to filter the results.
func (r *EventBackfillService) List(ctx context.Context, query EventBackfillListParams, opts ...option.RequestOption) (res *pagination.Page[EventBackfillListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "events/backfills"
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

// This endpoint returns a list of all backfills in a list format.
//
// The list of backfills is ordered starting from the most recently created
// backfill. The response also includes
// [`pagination_metadata`](/api-reference/pagination), which lets the caller
// retrieve the next page of results if they exist.
//
// Use `customer_id` and `status` to filter the results.
func (r *EventBackfillService) ListAutoPaging(ctx context.Context, query EventBackfillListParams, opts ...option.RequestOption) *pagination.PageAutoPager[EventBackfillListResponse] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// Closing a backfill makes the updated usage visible in Orb. Upon closing a
// backfill, Orb will asynchronously reflect the updated usage in invoice amounts
// and usage graphs. Once all of the updates are complete, the backfill's status
// will transition to `reflected`.
func (r *EventBackfillService) Close(ctx context.Context, backfillID string, opts ...option.RequestOption) (res *EventBackfillCloseResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if backfillID == "" {
		err = errors.New("missing required backfill_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("events/backfills/%s/close", requestconfig.EscapePathParam(backfillID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This endpoint is used to fetch a backfill given an identifier.
func (r *EventBackfillService) Fetch(ctx context.Context, backfillID string, opts ...option.RequestOption) (res *EventBackfillFetchResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if backfillID == "" {
		err = errors.New("missing required backfill_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("events/backfills/%s", requestconfig.EscapePathParam(backfillID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Reverting a backfill undoes all the effects of closing the backfill. If the
// backfill is reflected, the status will transition to `pending_revert` while the
// effects of the backfill are undone. Once all effects are undone, the backfill
// will transition to `reverted`.
//
// If a backfill is reverted before its closed, no usage will be updated as a
// result of the backfill and it will immediately transition to `reverted`.
func (r *EventBackfillService) Revert(ctx context.Context, backfillID string, opts ...option.RequestOption) (res *EventBackfillRevertResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if backfillID == "" {
		err = errors.New("missing required backfill_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("events/backfills/%s/revert", requestconfig.EscapePathParam(backfillID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// A backfill represents an update to historical usage data, adding or replacing
// events in a timeframe.
type EventBackfillNewResponse struct {
	ID string `json:"id" api:"required"`
	// If in the future, the time at which the backfill will automatically close. If in
	// the past, the time at which the backfill was closed.
	CloseTime time.Time `json:"close_time" api:"required,nullable" format:"date-time"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The Orb-generated ID of the customer to which this backfill is scoped. If
	// `null`, this backfill is scoped to all customers.
	CustomerID string `json:"customer_id" api:"required,nullable"`
	// The number of events ingested in this backfill.
	EventsIngested int64 `json:"events_ingested" api:"required"`
	// If `true`, existing events in the backfill's timeframe will be replaced with the
	// newly ingested events associated with the backfill. If `false`, newly ingested
	// events will be added to the existing events.
	ReplaceExistingEvents bool `json:"replace_existing_events" api:"required"`
	// The time at which this backfill was reverted.
	RevertedAt time.Time `json:"reverted_at" api:"required,nullable" format:"date-time"`
	// The status of the backfill.
	Status         EventBackfillNewResponseStatus `json:"status" api:"required"`
	TimeframeEnd   time.Time                      `json:"timeframe_end" api:"required" format:"date-time"`
	TimeframeStart time.Time                      `json:"timeframe_start" api:"required" format:"date-time"`
	// A boolean
	// [computed property](/extensibility/advanced-metrics#computed-properties) used to
	// filter the set of events to deprecate
	DeprecationFilter string                       `json:"deprecation_filter" api:"nullable"`
	JSON              eventBackfillNewResponseJSON `json:"-"`
}

// eventBackfillNewResponseJSON contains the JSON metadata for the struct
// [EventBackfillNewResponse]
type eventBackfillNewResponseJSON struct {
	ID                    apijson.Field
	CloseTime             apijson.Field
	CreatedAt             apijson.Field
	CustomerID            apijson.Field
	EventsIngested        apijson.Field
	ReplaceExistingEvents apijson.Field
	RevertedAt            apijson.Field
	Status                apijson.Field
	TimeframeEnd          apijson.Field
	TimeframeStart        apijson.Field
	DeprecationFilter     apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *EventBackfillNewResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r eventBackfillNewResponseJSON) RawJSON() string {
	return r.raw
}

// The status of the backfill.
type EventBackfillNewResponseStatus string

const (
	EventBackfillNewResponseStatusPending       EventBackfillNewResponseStatus = "pending"
	EventBackfillNewResponseStatusReflected     EventBackfillNewResponseStatus = "reflected"
	EventBackfillNewResponseStatusPendingRevert EventBackfillNewResponseStatus = "pending_revert"
	EventBackfillNewResponseStatusReverted      EventBackfillNewResponseStatus = "reverted"
)

func (r EventBackfillNewResponseStatus) IsKnown() bool {
	switch r {
	case EventBackfillNewResponseStatusPending, EventBackfillNewResponseStatusReflected, EventBackfillNewResponseStatusPendingRevert, EventBackfillNewResponseStatusReverted:
		return true
	}
	return false
}

// A backfill represents an update to historical usage data, adding or replacing
// events in a timeframe.
type EventBackfillListResponse struct {
	ID string `json:"id" api:"required"`
	// If in the future, the time at which the backfill will automatically close. If in
	// the past, the time at which the backfill was closed.
	CloseTime time.Time `json:"close_time" api:"required,nullable" format:"date-time"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The Orb-generated ID of the customer to which this backfill is scoped. If
	// `null`, this backfill is scoped to all customers.
	CustomerID string `json:"customer_id" api:"required,nullable"`
	// The number of events ingested in this backfill.
	EventsIngested int64 `json:"events_ingested" api:"required"`
	// If `true`, existing events in the backfill's timeframe will be replaced with the
	// newly ingested events associated with the backfill. If `false`, newly ingested
	// events will be added to the existing events.
	ReplaceExistingEvents bool `json:"replace_existing_events" api:"required"`
	// The time at which this backfill was reverted.
	RevertedAt time.Time `json:"reverted_at" api:"required,nullable" format:"date-time"`
	// The status of the backfill.
	Status         EventBackfillListResponseStatus `json:"status" api:"required"`
	TimeframeEnd   time.Time                       `json:"timeframe_end" api:"required" format:"date-time"`
	TimeframeStart time.Time                       `json:"timeframe_start" api:"required" format:"date-time"`
	// A boolean
	// [computed property](/extensibility/advanced-metrics#computed-properties) used to
	// filter the set of events to deprecate
	DeprecationFilter string                        `json:"deprecation_filter" api:"nullable"`
	JSON              eventBackfillListResponseJSON `json:"-"`
}

// eventBackfillListResponseJSON contains the JSON metadata for the struct
// [EventBackfillListResponse]
type eventBackfillListResponseJSON struct {
	ID                    apijson.Field
	CloseTime             apijson.Field
	CreatedAt             apijson.Field
	CustomerID            apijson.Field
	EventsIngested        apijson.Field
	ReplaceExistingEvents apijson.Field
	RevertedAt            apijson.Field
	Status                apijson.Field
	TimeframeEnd          apijson.Field
	TimeframeStart        apijson.Field
	DeprecationFilter     apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *EventBackfillListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r eventBackfillListResponseJSON) RawJSON() string {
	return r.raw
}

// The status of the backfill.
type EventBackfillListResponseStatus string

const (
	EventBackfillListResponseStatusPending       EventBackfillListResponseStatus = "pending"
	EventBackfillListResponseStatusReflected     EventBackfillListResponseStatus = "reflected"
	EventBackfillListResponseStatusPendingRevert EventBackfillListResponseStatus = "pending_revert"
	EventBackfillListResponseStatusReverted      EventBackfillListResponseStatus = "reverted"
)

func (r EventBackfillListResponseStatus) IsKnown() bool {
	switch r {
	case EventBackfillListResponseStatusPending, EventBackfillListResponseStatusReflected, EventBackfillListResponseStatusPendingRevert, EventBackfillListResponseStatusReverted:
		return true
	}
	return false
}

// A backfill represents an update to historical usage data, adding or replacing
// events in a timeframe.
type EventBackfillCloseResponse struct {
	ID string `json:"id" api:"required"`
	// If in the future, the time at which the backfill will automatically close. If in
	// the past, the time at which the backfill was closed.
	CloseTime time.Time `json:"close_time" api:"required,nullable" format:"date-time"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The Orb-generated ID of the customer to which this backfill is scoped. If
	// `null`, this backfill is scoped to all customers.
	CustomerID string `json:"customer_id" api:"required,nullable"`
	// The number of events ingested in this backfill.
	EventsIngested int64 `json:"events_ingested" api:"required"`
	// If `true`, existing events in the backfill's timeframe will be replaced with the
	// newly ingested events associated with the backfill. If `false`, newly ingested
	// events will be added to the existing events.
	ReplaceExistingEvents bool `json:"replace_existing_events" api:"required"`
	// The time at which this backfill was reverted.
	RevertedAt time.Time `json:"reverted_at" api:"required,nullable" format:"date-time"`
	// The status of the backfill.
	Status         EventBackfillCloseResponseStatus `json:"status" api:"required"`
	TimeframeEnd   time.Time                        `json:"timeframe_end" api:"required" format:"date-time"`
	TimeframeStart time.Time                        `json:"timeframe_start" api:"required" format:"date-time"`
	// A boolean
	// [computed property](/extensibility/advanced-metrics#computed-properties) used to
	// filter the set of events to deprecate
	DeprecationFilter string                         `json:"deprecation_filter" api:"nullable"`
	JSON              eventBackfillCloseResponseJSON `json:"-"`
}

// eventBackfillCloseResponseJSON contains the JSON metadata for the struct
// [EventBackfillCloseResponse]
type eventBackfillCloseResponseJSON struct {
	ID                    apijson.Field
	CloseTime             apijson.Field
	CreatedAt             apijson.Field
	CustomerID            apijson.Field
	EventsIngested        apijson.Field
	ReplaceExistingEvents apijson.Field
	RevertedAt            apijson.Field
	Status                apijson.Field
	TimeframeEnd          apijson.Field
	TimeframeStart        apijson.Field
	DeprecationFilter     apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *EventBackfillCloseResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r eventBackfillCloseResponseJSON) RawJSON() string {
	return r.raw
}

// The status of the backfill.
type EventBackfillCloseResponseStatus string

const (
	EventBackfillCloseResponseStatusPending       EventBackfillCloseResponseStatus = "pending"
	EventBackfillCloseResponseStatusReflected     EventBackfillCloseResponseStatus = "reflected"
	EventBackfillCloseResponseStatusPendingRevert EventBackfillCloseResponseStatus = "pending_revert"
	EventBackfillCloseResponseStatusReverted      EventBackfillCloseResponseStatus = "reverted"
)

func (r EventBackfillCloseResponseStatus) IsKnown() bool {
	switch r {
	case EventBackfillCloseResponseStatusPending, EventBackfillCloseResponseStatusReflected, EventBackfillCloseResponseStatusPendingRevert, EventBackfillCloseResponseStatusReverted:
		return true
	}
	return false
}

// A backfill represents an update to historical usage data, adding or replacing
// events in a timeframe.
type EventBackfillFetchResponse struct {
	ID string `json:"id" api:"required"`
	// If in the future, the time at which the backfill will automatically close. If in
	// the past, the time at which the backfill was closed.
	CloseTime time.Time `json:"close_time" api:"required,nullable" format:"date-time"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The Orb-generated ID of the customer to which this backfill is scoped. If
	// `null`, this backfill is scoped to all customers.
	CustomerID string `json:"customer_id" api:"required,nullable"`
	// The number of events ingested in this backfill.
	EventsIngested int64 `json:"events_ingested" api:"required"`
	// If `true`, existing events in the backfill's timeframe will be replaced with the
	// newly ingested events associated with the backfill. If `false`, newly ingested
	// events will be added to the existing events.
	ReplaceExistingEvents bool `json:"replace_existing_events" api:"required"`
	// The time at which this backfill was reverted.
	RevertedAt time.Time `json:"reverted_at" api:"required,nullable" format:"date-time"`
	// The status of the backfill.
	Status         EventBackfillFetchResponseStatus `json:"status" api:"required"`
	TimeframeEnd   time.Time                        `json:"timeframe_end" api:"required" format:"date-time"`
	TimeframeStart time.Time                        `json:"timeframe_start" api:"required" format:"date-time"`
	// A boolean
	// [computed property](/extensibility/advanced-metrics#computed-properties) used to
	// filter the set of events to deprecate
	DeprecationFilter string                         `json:"deprecation_filter" api:"nullable"`
	JSON              eventBackfillFetchResponseJSON `json:"-"`
}

// eventBackfillFetchResponseJSON contains the JSON metadata for the struct
// [EventBackfillFetchResponse]
type eventBackfillFetchResponseJSON struct {
	ID                    apijson.Field
	CloseTime             apijson.Field
	CreatedAt             apijson.Field
	CustomerID            apijson.Field
	EventsIngested        apijson.Field
	ReplaceExistingEvents apijson.Field
	RevertedAt            apijson.Field
	Status                apijson.Field
	TimeframeEnd          apijson.Field
	TimeframeStart        apijson.Field
	DeprecationFilter     apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *EventBackfillFetchResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r eventBackfillFetchResponseJSON) RawJSON() string {
	return r.raw
}

// The status of the backfill.
type EventBackfillFetchResponseStatus string

const (
	EventBackfillFetchResponseStatusPending       EventBackfillFetchResponseStatus = "pending"
	EventBackfillFetchResponseStatusReflected     EventBackfillFetchResponseStatus = "reflected"
	EventBackfillFetchResponseStatusPendingRevert EventBackfillFetchResponseStatus = "pending_revert"
	EventBackfillFetchResponseStatusReverted      EventBackfillFetchResponseStatus = "reverted"
)

func (r EventBackfillFetchResponseStatus) IsKnown() bool {
	switch r {
	case EventBackfillFetchResponseStatusPending, EventBackfillFetchResponseStatusReflected, EventBackfillFetchResponseStatusPendingRevert, EventBackfillFetchResponseStatusReverted:
		return true
	}
	return false
}

// A backfill represents an update to historical usage data, adding or replacing
// events in a timeframe.
type EventBackfillRevertResponse struct {
	ID string `json:"id" api:"required"`
	// If in the future, the time at which the backfill will automatically close. If in
	// the past, the time at which the backfill was closed.
	CloseTime time.Time `json:"close_time" api:"required,nullable" format:"date-time"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The Orb-generated ID of the customer to which this backfill is scoped. If
	// `null`, this backfill is scoped to all customers.
	CustomerID string `json:"customer_id" api:"required,nullable"`
	// The number of events ingested in this backfill.
	EventsIngested int64 `json:"events_ingested" api:"required"`
	// If `true`, existing events in the backfill's timeframe will be replaced with the
	// newly ingested events associated with the backfill. If `false`, newly ingested
	// events will be added to the existing events.
	ReplaceExistingEvents bool `json:"replace_existing_events" api:"required"`
	// The time at which this backfill was reverted.
	RevertedAt time.Time `json:"reverted_at" api:"required,nullable" format:"date-time"`
	// The status of the backfill.
	Status         EventBackfillRevertResponseStatus `json:"status" api:"required"`
	TimeframeEnd   time.Time                         `json:"timeframe_end" api:"required" format:"date-time"`
	TimeframeStart time.Time                         `json:"timeframe_start" api:"required" format:"date-time"`
	// A boolean
	// [computed property](/extensibility/advanced-metrics#computed-properties) used to
	// filter the set of events to deprecate
	DeprecationFilter string                          `json:"deprecation_filter" api:"nullable"`
	JSON              eventBackfillRevertResponseJSON `json:"-"`
}

// eventBackfillRevertResponseJSON contains the JSON metadata for the struct
// [EventBackfillRevertResponse]
type eventBackfillRevertResponseJSON struct {
	ID                    apijson.Field
	CloseTime             apijson.Field
	CreatedAt             apijson.Field
	CustomerID            apijson.Field
	EventsIngested        apijson.Field
	ReplaceExistingEvents apijson.Field
	RevertedAt            apijson.Field
	Status                apijson.Field
	TimeframeEnd          apijson.Field
	TimeframeStart        apijson.Field
	DeprecationFilter     apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *EventBackfillRevertResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r eventBackfillRevertResponseJSON) RawJSON() string {
	return r.raw
}

// The status of the backfill.
type EventBackfillRevertResponseStatus string

const (
	EventBackfillRevertResponseStatusPending       EventBackfillRevertResponseStatus = "pending"
	EventBackfillRevertResponseStatusReflected     EventBackfillRevertResponseStatus = "reflected"
	EventBackfillRevertResponseStatusPendingRevert EventBackfillRevertResponseStatus = "pending_revert"
	EventBackfillRevertResponseStatusReverted      EventBackfillRevertResponseStatus = "reverted"
)

func (r EventBackfillRevertResponseStatus) IsKnown() bool {
	switch r {
	case EventBackfillRevertResponseStatusPending, EventBackfillRevertResponseStatusReflected, EventBackfillRevertResponseStatusPendingRevert, EventBackfillRevertResponseStatusReverted:
		return true
	}
	return false
}

type EventBackfillNewParams struct {
	// The (exclusive) end of the usage timeframe affected by this backfill. By
	// default, Orb allows backfills up to 31 days in duration at a time. Reach out to
	// discuss extending this limit and your use case.
	TimeframeEnd param.Field[time.Time] `json:"timeframe_end" api:"required" format:"date-time"`
	// The (inclusive) start of the usage timeframe affected by this backfill. By
	// default, Orb allows backfills up to 31 days in duration at a time. Reach out to
	// discuss extending this limit and your use case.
	TimeframeStart param.Field[time.Time] `json:"timeframe_start" api:"required" format:"date-time"`
	// The time at which no more events will be accepted for this backfill. The
	// backfill will automatically begin reflecting throughout Orb at the close time.
	// If not specified, it will default to 1 day after the creation of the backfill.
	CloseTime param.Field[time.Time] `json:"close_time" format:"date-time"`
	// The Orb-generated ID of the customer to which this backfill is scoped. Omitting
	// this field will scope the backfill to all customers.
	CustomerID param.Field[string] `json:"customer_id"`
	// A boolean
	// [computed property](/extensibility/advanced-metrics#computed-properties) used to
	// filter the set of events to deprecate
	DeprecationFilter param.Field[string] `json:"deprecation_filter"`
	// The external customer ID of the customer to which this backfill is scoped.
	// Omitting this field will scope the backfill to all customers.
	ExternalCustomerID param.Field[string] `json:"external_customer_id"`
	// If true, replaces all existing events in the timeframe with the newly ingested
	// events. If false, adds the newly ingested events to the existing events.
	ReplaceExistingEvents param.Field[bool] `json:"replace_existing_events"`
}

func (r EventBackfillNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type EventBackfillListParams struct {
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor     param.Field[string] `query:"cursor"`
	CustomerID param.Field[string] `query:"customer_id"`
	// The number of items to fetch. Defaults to 20.
	Limit param.Field[int64] `query:"limit"`
	// The status of the backfill.
	Status param.Field[EventBackfillListParamsStatus] `query:"status"`
}

// URLQuery serializes [EventBackfillListParams]'s query parameters as
// `url.Values`.
func (r EventBackfillListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The status of the backfill.
type EventBackfillListParamsStatus string

const (
	EventBackfillListParamsStatusPending       EventBackfillListParamsStatus = "pending"
	EventBackfillListParamsStatusReflected     EventBackfillListParamsStatus = "reflected"
	EventBackfillListParamsStatusPendingRevert EventBackfillListParamsStatus = "pending_revert"
	EventBackfillListParamsStatusReverted      EventBackfillListParamsStatus = "reverted"
)

func (r EventBackfillListParamsStatus) IsKnown() bool {
	switch r {
	case EventBackfillListParamsStatusPending, EventBackfillListParamsStatusReflected, EventBackfillListParamsStatusPendingRevert, EventBackfillListParamsStatusReverted:
		return true
	}
	return false
}
