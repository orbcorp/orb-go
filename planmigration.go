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

// The [Plan](/core-concepts#plan-and-price) resource represents a plan that can be
// subscribed to by a customer. Plans define the billing behavior of the
// subscription. You can see more about how to configure prices in the
// [Price resource](/reference/price).
//
// PlanMigrationService contains methods and other services that help with
// interacting with the orb API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewPlanMigrationService] method instead.
type PlanMigrationService struct {
	Options []option.RequestOption
}

// NewPlanMigrationService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewPlanMigrationService(opts ...option.RequestOption) (r *PlanMigrationService) {
	r = &PlanMigrationService{}
	r.Options = opts
	return
}

// This endpoint returns a migration for a plan, identified by its ID. A migration
// moves a plan's subscriptions onto a new version of that plan; the response
// reports the effective time it is scheduled for and its current status.
func (r *PlanMigrationService) Get(ctx context.Context, planID string, migrationID string, opts ...option.RequestOption) (res *PlanMigrationGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if planID == "" {
		err = errors.New("missing required plan_id parameter")
		return nil, err
	}
	if migrationID == "" {
		err = errors.New("missing required migration_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("plans/%s/migrations/%s", requestconfig.EscapePathParam(planID), requestconfig.EscapePathParam(migrationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// This endpoint returns a list of all migrations for a plan. The list of
// migrations is ordered starting from the most recently created migration. The
// response also includes pagination_metadata, which lets the caller retrieve the
// next page of results if they exist.
func (r *PlanMigrationService) List(ctx context.Context, planID string, query PlanMigrationListParams, opts ...option.RequestOption) (res *pagination.Page[PlanMigrationListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if planID == "" {
		err = errors.New("missing required plan_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("plans/%s/migrations", requestconfig.EscapePathParam(planID))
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

// This endpoint returns a list of all migrations for a plan. The list of
// migrations is ordered starting from the most recently created migration. The
// response also includes pagination_metadata, which lets the caller retrieve the
// next page of results if they exist.
func (r *PlanMigrationService) ListAutoPaging(ctx context.Context, planID string, query PlanMigrationListParams, opts ...option.RequestOption) *pagination.PageAutoPager[PlanMigrationListResponse] {
	return pagination.NewPageAutoPager(r.List(ctx, planID, query, opts...))
}

// This endpoint cancels a migration.
func (r *PlanMigrationService) Cancel(ctx context.Context, planID string, migrationID string, opts ...option.RequestOption) (res *PlanMigrationCancelResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if planID == "" {
		err = errors.New("missing required plan_id parameter")
		return nil, err
	}
	if migrationID == "" {
		err = errors.New("missing required migration_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("plans/%s/migrations/%s/cancel", requestconfig.EscapePathParam(planID), requestconfig.EscapePathParam(migrationID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// A migration moves a plan's subscriptions onto one of the plan's versions. Each
// subscription is migrated asynchronously, either immediately or at a scheduled
// time, and the migration reports its overall status as it progresses.
type PlanMigrationGetResponse struct {
	// Unique identifier for this plan version change.
	ID string `json:"id" api:"required"`
	// When the migration takes effect. Can be a specific date/time, 'start_of_term' or
	// 'end_of_term' when scheduled to be at the start or end of the current billing
	// period, or 'start_of_invoice' or 'end_of_invoice' when scheduled to be at the
	// start of the current or next invoice.
	EffectiveTime PlanMigrationGetResponseEffectiveTimeUnion `json:"effective_time" api:"required,nullable" format:"date"`
	// When the migration completed or was canceled, or null if it is still in
	// progress.
	EndedAt time.Time `json:"ended_at" api:"required,nullable" format:"date-time"`
	// The ID of the plan being migrated.
	PlanID string `json:"plan_id" api:"required"`
	// When Orb began migrating the plan's subscriptions. Null if the migration has not
	// begun, or was canceled before it began.
	StartedAt time.Time `json:"started_at" api:"required,nullable" format:"date-time"`
	// Current status of the migration: 'not_started', 'in_progress', 'completed',
	// 'action_needed', or 'canceled'.
	Status PlanMigrationGetResponseStatus `json:"status" api:"required"`
	// The plan version subscriptions are migrated to.
	TargetPlanVersionNumber int64                        `json:"target_plan_version_number" api:"required"`
	JSON                    planMigrationGetResponseJSON `json:"-"`
}

// planMigrationGetResponseJSON contains the JSON metadata for the struct
// [PlanMigrationGetResponse]
type planMigrationGetResponseJSON struct {
	ID                      apijson.Field
	EffectiveTime           apijson.Field
	EndedAt                 apijson.Field
	PlanID                  apijson.Field
	StartedAt               apijson.Field
	Status                  apijson.Field
	TargetPlanVersionNumber apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *PlanMigrationGetResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r planMigrationGetResponseJSON) RawJSON() string {
	return r.raw
}

// When the migration takes effect. Can be a specific date/time, 'start_of_term' or
// 'end_of_term' when scheduled to be at the start or end of the current billing
// period, or 'start_of_invoice' or 'end_of_invoice' when scheduled to be at the
// start of the current or next invoice.
//
// Union satisfied by [shared.UnionTime], [shared.UnionTime] or
// [PlanMigrationGetResponseEffectiveTimeString].
type PlanMigrationGetResponseEffectiveTimeUnion interface {
	ImplementsPlanMigrationGetResponseEffectiveTimeUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*PlanMigrationGetResponseEffectiveTimeUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionTime(shared.UnionTime{})),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionTime(shared.UnionTime{})),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(PlanMigrationGetResponseEffectiveTimeString("")),
		},
	)
}

type PlanMigrationGetResponseEffectiveTimeString string

const (
	PlanMigrationGetResponseEffectiveTimeStringStartOfTerm    PlanMigrationGetResponseEffectiveTimeString = "start_of_term"
	PlanMigrationGetResponseEffectiveTimeStringEndOfTerm      PlanMigrationGetResponseEffectiveTimeString = "end_of_term"
	PlanMigrationGetResponseEffectiveTimeStringStartOfInvoice PlanMigrationGetResponseEffectiveTimeString = "start_of_invoice"
	PlanMigrationGetResponseEffectiveTimeStringEndOfInvoice   PlanMigrationGetResponseEffectiveTimeString = "end_of_invoice"
)

func (r PlanMigrationGetResponseEffectiveTimeString) IsKnown() bool {
	switch r {
	case PlanMigrationGetResponseEffectiveTimeStringStartOfTerm, PlanMigrationGetResponseEffectiveTimeStringEndOfTerm, PlanMigrationGetResponseEffectiveTimeStringStartOfInvoice, PlanMigrationGetResponseEffectiveTimeStringEndOfInvoice:
		return true
	}
	return false
}

func (r PlanMigrationGetResponseEffectiveTimeString) ImplementsPlanMigrationGetResponseEffectiveTimeUnion() {
}

// Current status of the migration: 'not_started', 'in_progress', 'completed',
// 'action_needed', or 'canceled'.
type PlanMigrationGetResponseStatus string

const (
	PlanMigrationGetResponseStatusNotStarted   PlanMigrationGetResponseStatus = "not_started"
	PlanMigrationGetResponseStatusInProgress   PlanMigrationGetResponseStatus = "in_progress"
	PlanMigrationGetResponseStatusCompleted    PlanMigrationGetResponseStatus = "completed"
	PlanMigrationGetResponseStatusActionNeeded PlanMigrationGetResponseStatus = "action_needed"
	PlanMigrationGetResponseStatusCanceled     PlanMigrationGetResponseStatus = "canceled"
)

func (r PlanMigrationGetResponseStatus) IsKnown() bool {
	switch r {
	case PlanMigrationGetResponseStatusNotStarted, PlanMigrationGetResponseStatusInProgress, PlanMigrationGetResponseStatusCompleted, PlanMigrationGetResponseStatusActionNeeded, PlanMigrationGetResponseStatusCanceled:
		return true
	}
	return false
}

// A migration moves a plan's subscriptions onto one of the plan's versions. Each
// subscription is migrated asynchronously, either immediately or at a scheduled
// time, and the migration reports its overall status as it progresses.
type PlanMigrationListResponse struct {
	// Unique identifier for this plan version change.
	ID string `json:"id" api:"required"`
	// When the migration takes effect. Can be a specific date/time, 'start_of_term' or
	// 'end_of_term' when scheduled to be at the start or end of the current billing
	// period, or 'start_of_invoice' or 'end_of_invoice' when scheduled to be at the
	// start of the current or next invoice.
	EffectiveTime PlanMigrationListResponseEffectiveTimeUnion `json:"effective_time" api:"required,nullable" format:"date"`
	// When the migration completed or was canceled, or null if it is still in
	// progress.
	EndedAt time.Time `json:"ended_at" api:"required,nullable" format:"date-time"`
	// The ID of the plan being migrated.
	PlanID string `json:"plan_id" api:"required"`
	// When Orb began migrating the plan's subscriptions. Null if the migration has not
	// begun, or was canceled before it began.
	StartedAt time.Time `json:"started_at" api:"required,nullable" format:"date-time"`
	// Current status of the migration: 'not_started', 'in_progress', 'completed',
	// 'action_needed', or 'canceled'.
	Status PlanMigrationListResponseStatus `json:"status" api:"required"`
	// The plan version subscriptions are migrated to.
	TargetPlanVersionNumber int64                         `json:"target_plan_version_number" api:"required"`
	JSON                    planMigrationListResponseJSON `json:"-"`
}

// planMigrationListResponseJSON contains the JSON metadata for the struct
// [PlanMigrationListResponse]
type planMigrationListResponseJSON struct {
	ID                      apijson.Field
	EffectiveTime           apijson.Field
	EndedAt                 apijson.Field
	PlanID                  apijson.Field
	StartedAt               apijson.Field
	Status                  apijson.Field
	TargetPlanVersionNumber apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *PlanMigrationListResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r planMigrationListResponseJSON) RawJSON() string {
	return r.raw
}

// When the migration takes effect. Can be a specific date/time, 'start_of_term' or
// 'end_of_term' when scheduled to be at the start or end of the current billing
// period, or 'start_of_invoice' or 'end_of_invoice' when scheduled to be at the
// start of the current or next invoice.
//
// Union satisfied by [shared.UnionTime], [shared.UnionTime] or
// [PlanMigrationListResponseEffectiveTimeString].
type PlanMigrationListResponseEffectiveTimeUnion interface {
	ImplementsPlanMigrationListResponseEffectiveTimeUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*PlanMigrationListResponseEffectiveTimeUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionTime(shared.UnionTime{})),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionTime(shared.UnionTime{})),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(PlanMigrationListResponseEffectiveTimeString("")),
		},
	)
}

type PlanMigrationListResponseEffectiveTimeString string

const (
	PlanMigrationListResponseEffectiveTimeStringStartOfTerm    PlanMigrationListResponseEffectiveTimeString = "start_of_term"
	PlanMigrationListResponseEffectiveTimeStringEndOfTerm      PlanMigrationListResponseEffectiveTimeString = "end_of_term"
	PlanMigrationListResponseEffectiveTimeStringStartOfInvoice PlanMigrationListResponseEffectiveTimeString = "start_of_invoice"
	PlanMigrationListResponseEffectiveTimeStringEndOfInvoice   PlanMigrationListResponseEffectiveTimeString = "end_of_invoice"
)

func (r PlanMigrationListResponseEffectiveTimeString) IsKnown() bool {
	switch r {
	case PlanMigrationListResponseEffectiveTimeStringStartOfTerm, PlanMigrationListResponseEffectiveTimeStringEndOfTerm, PlanMigrationListResponseEffectiveTimeStringStartOfInvoice, PlanMigrationListResponseEffectiveTimeStringEndOfInvoice:
		return true
	}
	return false
}

func (r PlanMigrationListResponseEffectiveTimeString) ImplementsPlanMigrationListResponseEffectiveTimeUnion() {
}

// Current status of the migration: 'not_started', 'in_progress', 'completed',
// 'action_needed', or 'canceled'.
type PlanMigrationListResponseStatus string

const (
	PlanMigrationListResponseStatusNotStarted   PlanMigrationListResponseStatus = "not_started"
	PlanMigrationListResponseStatusInProgress   PlanMigrationListResponseStatus = "in_progress"
	PlanMigrationListResponseStatusCompleted    PlanMigrationListResponseStatus = "completed"
	PlanMigrationListResponseStatusActionNeeded PlanMigrationListResponseStatus = "action_needed"
	PlanMigrationListResponseStatusCanceled     PlanMigrationListResponseStatus = "canceled"
)

func (r PlanMigrationListResponseStatus) IsKnown() bool {
	switch r {
	case PlanMigrationListResponseStatusNotStarted, PlanMigrationListResponseStatusInProgress, PlanMigrationListResponseStatusCompleted, PlanMigrationListResponseStatusActionNeeded, PlanMigrationListResponseStatusCanceled:
		return true
	}
	return false
}

// A migration moves a plan's subscriptions onto one of the plan's versions. Each
// subscription is migrated asynchronously, either immediately or at a scheduled
// time, and the migration reports its overall status as it progresses.
type PlanMigrationCancelResponse struct {
	// Unique identifier for this plan version change.
	ID string `json:"id" api:"required"`
	// When the migration takes effect. Can be a specific date/time, 'start_of_term' or
	// 'end_of_term' when scheduled to be at the start or end of the current billing
	// period, or 'start_of_invoice' or 'end_of_invoice' when scheduled to be at the
	// start of the current or next invoice.
	EffectiveTime PlanMigrationCancelResponseEffectiveTimeUnion `json:"effective_time" api:"required,nullable" format:"date"`
	// When the migration completed or was canceled, or null if it is still in
	// progress.
	EndedAt time.Time `json:"ended_at" api:"required,nullable" format:"date-time"`
	// The ID of the plan being migrated.
	PlanID string `json:"plan_id" api:"required"`
	// When Orb began migrating the plan's subscriptions. Null if the migration has not
	// begun, or was canceled before it began.
	StartedAt time.Time `json:"started_at" api:"required,nullable" format:"date-time"`
	// Current status of the migration: 'not_started', 'in_progress', 'completed',
	// 'action_needed', or 'canceled'.
	Status PlanMigrationCancelResponseStatus `json:"status" api:"required"`
	// The plan version subscriptions are migrated to.
	TargetPlanVersionNumber int64                           `json:"target_plan_version_number" api:"required"`
	JSON                    planMigrationCancelResponseJSON `json:"-"`
}

// planMigrationCancelResponseJSON contains the JSON metadata for the struct
// [PlanMigrationCancelResponse]
type planMigrationCancelResponseJSON struct {
	ID                      apijson.Field
	EffectiveTime           apijson.Field
	EndedAt                 apijson.Field
	PlanID                  apijson.Field
	StartedAt               apijson.Field
	Status                  apijson.Field
	TargetPlanVersionNumber apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *PlanMigrationCancelResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r planMigrationCancelResponseJSON) RawJSON() string {
	return r.raw
}

// When the migration takes effect. Can be a specific date/time, 'start_of_term' or
// 'end_of_term' when scheduled to be at the start or end of the current billing
// period, or 'start_of_invoice' or 'end_of_invoice' when scheduled to be at the
// start of the current or next invoice.
//
// Union satisfied by [shared.UnionTime], [shared.UnionTime] or
// [PlanMigrationCancelResponseEffectiveTimeString].
type PlanMigrationCancelResponseEffectiveTimeUnion interface {
	ImplementsPlanMigrationCancelResponseEffectiveTimeUnion()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*PlanMigrationCancelResponseEffectiveTimeUnion)(nil)).Elem(),
		"",
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionTime(shared.UnionTime{})),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(shared.UnionTime(shared.UnionTime{})),
		},
		apijson.UnionVariant{
			TypeFilter: gjson.String,
			Type:       reflect.TypeOf(PlanMigrationCancelResponseEffectiveTimeString("")),
		},
	)
}

type PlanMigrationCancelResponseEffectiveTimeString string

const (
	PlanMigrationCancelResponseEffectiveTimeStringStartOfTerm    PlanMigrationCancelResponseEffectiveTimeString = "start_of_term"
	PlanMigrationCancelResponseEffectiveTimeStringEndOfTerm      PlanMigrationCancelResponseEffectiveTimeString = "end_of_term"
	PlanMigrationCancelResponseEffectiveTimeStringStartOfInvoice PlanMigrationCancelResponseEffectiveTimeString = "start_of_invoice"
	PlanMigrationCancelResponseEffectiveTimeStringEndOfInvoice   PlanMigrationCancelResponseEffectiveTimeString = "end_of_invoice"
)

func (r PlanMigrationCancelResponseEffectiveTimeString) IsKnown() bool {
	switch r {
	case PlanMigrationCancelResponseEffectiveTimeStringStartOfTerm, PlanMigrationCancelResponseEffectiveTimeStringEndOfTerm, PlanMigrationCancelResponseEffectiveTimeStringStartOfInvoice, PlanMigrationCancelResponseEffectiveTimeStringEndOfInvoice:
		return true
	}
	return false
}

func (r PlanMigrationCancelResponseEffectiveTimeString) ImplementsPlanMigrationCancelResponseEffectiveTimeUnion() {
}

// Current status of the migration: 'not_started', 'in_progress', 'completed',
// 'action_needed', or 'canceled'.
type PlanMigrationCancelResponseStatus string

const (
	PlanMigrationCancelResponseStatusNotStarted   PlanMigrationCancelResponseStatus = "not_started"
	PlanMigrationCancelResponseStatusInProgress   PlanMigrationCancelResponseStatus = "in_progress"
	PlanMigrationCancelResponseStatusCompleted    PlanMigrationCancelResponseStatus = "completed"
	PlanMigrationCancelResponseStatusActionNeeded PlanMigrationCancelResponseStatus = "action_needed"
	PlanMigrationCancelResponseStatusCanceled     PlanMigrationCancelResponseStatus = "canceled"
)

func (r PlanMigrationCancelResponseStatus) IsKnown() bool {
	switch r {
	case PlanMigrationCancelResponseStatusNotStarted, PlanMigrationCancelResponseStatusInProgress, PlanMigrationCancelResponseStatusCompleted, PlanMigrationCancelResponseStatusActionNeeded, PlanMigrationCancelResponseStatusCanceled:
		return true
	}
	return false
}

type PlanMigrationListParams struct {
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor param.Field[string] `query:"cursor"`
	// The number of items to fetch. Defaults to 20.
	Limit param.Field[int64] `query:"limit"`
}

// URLQuery serializes [PlanMigrationListParams]'s query parameters as
// `url.Values`.
func (r PlanMigrationListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
