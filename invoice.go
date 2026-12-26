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

// An [`Invoice`](/core-concepts#invoice) is a fundamental billing entity,
// representing the request for payment for a single subscription. This includes a
// set of line items, which correspond to prices in the subscription's plan and can
// represent fixed recurring fees or usage-based fees. They are generated at the
// end of a billing period, or as the result of an action, such as a cancellation.
//
// InvoiceService contains methods and other services that help with interacting
// with the orb API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewInvoiceService] method instead.
type InvoiceService struct {
	Options []option.RequestOption
}

// NewInvoiceService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewInvoiceService(opts ...option.RequestOption) (r *InvoiceService) {
	r = &InvoiceService{}
	r.Options = opts
	return
}

// This endpoint is used to create a one-off invoice for a customer.
func (r *InvoiceService) New(ctx context.Context, body InvoiceNewParams, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "invoices"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint allows you to update the `metadata`, `net_terms`, `due_date`,
// `invoice_date`, and `auto_collection` properties on an invoice. If you pass null
// for the metadata value, it will clear any existing metadata for that invoice.
//
// `metadata` can be modified regardless of invoice state. `net_terms`, `due_date`,
// `invoice_date`, and `auto_collection` can only be modified if the invoice is in
// a `draft` state. `invoice_date` can only be modified for non-subscription
// invoices.
func (r *InvoiceService) Update(ctx context.Context, invoiceID string, body InvoiceUpdateParams, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/%s", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// This endpoint returns a list of all [`Invoice`](/core-concepts#invoice)s for an
// account in a list format.
//
// The list of invoices is ordered starting from the most recently issued invoice
// date. The response also includes
// [`pagination_metadata`](/api-reference/pagination), which lets the caller
// retrieve the next page of results if they exist.
//
// By default, this only returns invoices that are `issued`, `paid`, or `synced`.
//
// When fetching any `draft` invoices, this returns the last-computed invoice
// values for each draft invoice, which may not always be up-to-date since Orb
// regularly refreshes invoices asynchronously.
//
// If you don't need line item details, minimums, maximums, or discounts, prefer
// the [list invoices summary](/api-reference/invoice/list-invoices-summary)
// endpoint for better performance.
func (r *InvoiceService) List(ctx context.Context, query InvoiceListParams, opts ...option.RequestOption) (res *pagination.Page[shared.Invoice], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "invoices"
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

// This endpoint returns a list of all [`Invoice`](/core-concepts#invoice)s for an
// account in a list format.
//
// The list of invoices is ordered starting from the most recently issued invoice
// date. The response also includes
// [`pagination_metadata`](/api-reference/pagination), which lets the caller
// retrieve the next page of results if they exist.
//
// By default, this only returns invoices that are `issued`, `paid`, or `synced`.
//
// When fetching any `draft` invoices, this returns the last-computed invoice
// values for each draft invoice, which may not always be up-to-date since Orb
// regularly refreshes invoices asynchronously.
//
// If you don't need line item details, minimums, maximums, or discounts, prefer
// the [list invoices summary](/api-reference/invoice/list-invoices-summary)
// endpoint for better performance.
func (r *InvoiceService) ListAutoPaging(ctx context.Context, query InvoiceListParams, opts ...option.RequestOption) *pagination.PageAutoPager[shared.Invoice] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// This endpoint deletes an invoice line item from a draft invoice.
//
// This endpoint only allows deletion of one-off line items (not subscription-based
// line items). The invoice must be in a draft status for this operation to
// succeed.
func (r *InvoiceService) DeleteLineItem(ctx context.Context, invoiceID string, lineItemID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return err
	}
	if lineItemID == "" {
		err = errors.New("missing required line_item_id parameter")
		return err
	}
	path := fmt.Sprintf("invoices/%s/invoice_line_items/%s", requestconfig.EscapePathParam(invoiceID), requestconfig.EscapePathParam(lineItemID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// This endpoint is used to fetch an [`Invoice`](/core-concepts#invoice) given an
// identifier.
func (r *InvoiceService) Fetch(ctx context.Context, invoiceID string, query InvoiceFetchParams, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/%s", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// This endpoint can be used to fetch the upcoming
// [invoice](/core-concepts#invoice) for the current billing period given a
// subscription.
func (r *InvoiceService) FetchUpcoming(ctx context.Context, query InvoiceFetchUpcomingParams, opts ...option.RequestOption) (res *InvoiceFetchUpcomingResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "invoices/upcoming"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// This endpoint allows an eligible invoice to be issued manually. This is only
// possible with invoices where status is `draft`, `will_auto_issue` is false, and
// an `eligible_to_issue_at` is a time in the past. Issuing an invoice could
// possibly trigger side effects, some of which could be customer-visible (e.g.
// sending emails, auto-collecting payment, syncing the invoice to external
// providers, etc).
func (r *InvoiceService) Issue(ctx context.Context, invoiceID string, body InvoiceIssueParams, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/%s/issue", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint allows an eligible invoice to be issued manually. This is only
// possible with invoices where status is `draft`, `will_auto_issue` is false, and
// an `eligible_to_issue_at` is a time in the past. Issuing an invoice could
// possibly trigger side effects, some of which could be customer-visible (e.g.
// sending emails, auto-collecting payment, syncing the invoice to external
// providers, etc).
//
// This is a lighter-weight alternative to the issue invoice endpoint, returning an
// invoice summary without any line item details.
func (r *InvoiceService) IssueSummary(ctx context.Context, invoiceID string, body InvoiceIssueSummaryParams, opts ...option.RequestOption) (res *InvoiceIssueSummaryResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/summary/%s/issue", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This is a lighter-weight endpoint that returns a list of all
// [`Invoice`](/core-concepts#invoice) summaries for an account in a list format.
//
// These invoice summaries do not include line item details, minimums, maximums,
// and discounts, making this endpoint more efficient.
//
// The list of invoices is ordered starting from the most recently issued invoice
// date. The response also includes
// [`pagination_metadata`](/api-reference/pagination), which lets the caller
// retrieve the next page of results if they exist.
//
// By default, this only returns invoices that are `issued`, `paid`, or `synced`.
//
// When fetching any `draft` invoices, this returns the last-computed invoice
// values for each draft invoice, which may not always be up-to-date since Orb
// regularly refreshes invoices asynchronously.
func (r *InvoiceService) ListSummary(ctx context.Context, query InvoiceListSummaryParams, opts ...option.RequestOption) (res *pagination.Page[InvoiceListSummaryResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "invoices/summary"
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

// This is a lighter-weight endpoint that returns a list of all
// [`Invoice`](/core-concepts#invoice) summaries for an account in a list format.
//
// These invoice summaries do not include line item details, minimums, maximums,
// and discounts, making this endpoint more efficient.
//
// The list of invoices is ordered starting from the most recently issued invoice
// date. The response also includes
// [`pagination_metadata`](/api-reference/pagination), which lets the caller
// retrieve the next page of results if they exist.
//
// By default, this only returns invoices that are `issued`, `paid`, or `synced`.
//
// When fetching any `draft` invoices, this returns the last-computed invoice
// values for each draft invoice, which may not always be up-to-date since Orb
// regularly refreshes invoices asynchronously.
func (r *InvoiceService) ListSummaryAutoPaging(ctx context.Context, query InvoiceListSummaryParams, opts ...option.RequestOption) *pagination.PageAutoPager[InvoiceListSummaryResponse] {
	return pagination.NewPageAutoPager(r.ListSummary(ctx, query, opts...))
}

// This endpoint allows an invoice's status to be set to the `paid` status. This
// can only be done to invoices that are in the `issued` or `synced` status.
func (r *InvoiceService) MarkPaid(ctx context.Context, invoiceID string, body InvoiceMarkPaidParams, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/%s/mark_paid", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint collects payment for an invoice. By default, it uses the
// customer's default payment method. Optionally, a shared payment token (SPT) can
// be provided to pay using agent-granted credentials instead. This action can only
// be taken on invoices with status "issued".
//
// A `200` response means Orb attempted the charge, not that the payment succeeded.
// A declined card still returns `200`. To check the outcome, read the returned
// invoice:
//
//   - `status` is `paid` if the payment succeeded. It stays `issued` if the payment
//     failed or is still processing.
//   - The newest entry in `payment_attempts` has `succeeded: true` only if the
//     charge went through.
//
// Some payment methods (such as ACH debits) settle asynchronously, so the outcome
// may not be known when this endpoint returns. Listen for the
// `invoice.payment_succeeded` and `invoice.payment_failed` webhooks to get the
// final result.
func (r *InvoiceService) Pay(ctx context.Context, invoiceID string, body InvoicePayParams, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/%s/pay", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint triggers a regeneration of the PDF for a finalized invoice.
//
// The invoice must be finalized (`issued`, `paid`, `synced`, or `void`) and must
// already have an existing PDF. The original PDF is archived (not permanently
// deleted) to maintain an audit trail.
//
// **Important Legal Considerations:**
//
// Regenerating invoice PDFs may not be permitted in all jurisdictions. Many tax
// authorities require that issued invoices remain unmodified. Before using this
// endpoint, ensure that:
//
//   - Your local tax regulations permit modification of issued billing documents
//   - You have a legitimate business reason (e.g., fixing template errors, updating
//     branding)
//   - You maintain proper records of the original PDF (archived automatically by
//     Orb)
//
// Recommended use cases:
//
// - Correcting template rendering issues
// - Applying updated company branding
// - Updating customer data that was incorrect at issuance
func (r *InvoiceService) RegenerateInvoicePdf(ctx context.Context, invoiceID string, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/%s/regenerate_invoice_pdf", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This endpoint triggers a regeneration of the receipt PDF for a paid invoice.
//
// The invoice must be in `paid` status and must already have an existing receipt
// PDF. The original PDF is archived (not permanently deleted) to maintain an audit
// trail.
//
// **Important Legal Considerations:**
//
// Regenerating receipt PDFs may not be permitted in all jurisdictions. Many tax
// authorities require that issued receipts remain unmodified. Before using this
// endpoint, ensure that:
//
//   - Your local tax regulations permit modification of issued billing documents
//   - You have a legitimate business reason (e.g., fixing template errors, updating
//     branding)
//   - You maintain proper records of the original PDF (archived automatically by
//     Orb)
//
// Recommended use cases:
//
// - Correcting template rendering issues
// - Applying updated company branding
// - Updating customer data that was incorrect at issuance
func (r *InvoiceService) RegenerateReceiptPdf(ctx context.Context, invoiceID string, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/%s/regenerate_receipt_pdf", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Resets the invoice's `hosted_invoice_url`. The existing URL stops working
// immediately and the returned invoice has a new `hosted_invoice_url`.
func (r *InvoiceService) ResetHostedInvoiceURL(ctx context.Context, invoiceID string, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/%s/reset_hosted_invoice_url", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This endpoint allows an invoice's status to be set to the `void` status. This
// can only be done to invoices that are in the `issued` status.
//
// If the associated invoice has used the customer balance to change the amount
// due, the customer balance operation will be reverted. For example, if the
// invoice used \$10 of customer balance, that amount will be added back to the
// customer balance upon voiding.
//
// If the invoice was used to purchase a credit block, but the invoice is not yet
// paid, the credit block will be voided. If the invoice was created due to a
// top-up, the top-up will be disabled.
func (r *InvoiceService) Void(ctx context.Context, invoiceID string, opts ...option.RequestOption) (res *shared.Invoice, err error) {
	opts = slices.Concat(r.Options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoice_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("invoices/%s/void", requestconfig.EscapePathParam(invoiceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type InvoiceStatusFilter string

const (
	InvoiceStatusFilterDraft  InvoiceStatusFilter = "draft"
	InvoiceStatusFilterIssued InvoiceStatusFilter = "issued"
	InvoiceStatusFilterPaid   InvoiceStatusFilter = "paid"
	InvoiceStatusFilterSynced InvoiceStatusFilter = "synced"
	InvoiceStatusFilterVoid   InvoiceStatusFilter = "void"
)

func (r InvoiceStatusFilter) IsKnown() bool {
	switch r {
	case InvoiceStatusFilterDraft, InvoiceStatusFilterIssued, InvoiceStatusFilterPaid, InvoiceStatusFilterSynced, InvoiceStatusFilterVoid:
		return true
	}
	return false
}

func (r InvoiceStatusFilter) implementsInvoiceListParamsStatusUnion() {}

func (r InvoiceStatusFilter) implementsInvoiceListSummaryParamsStatusUnion() {}

type InvoiceFetchUpcomingResponse struct {
	ID string `json:"id" api:"required"`
	// This is the final amount required to be charged to the customer and reflects the
	// application of the customer balance to the `total` of the invoice.
	AmountDue      string                                     `json:"amount_due" api:"required"`
	AutoCollection InvoiceFetchUpcomingResponseAutoCollection `json:"auto_collection" api:"required"`
	BillingAddress shared.Address                             `json:"billing_address" api:"required,nullable"`
	// The id of the billing entity that issues this invoice.
	BillingEntityID string `json:"billing_entity_id" api:"required,nullable"`
	// The creation time of the resource in Orb.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A list of credit notes associated with the invoice
	CreditNotes []InvoiceFetchUpcomingResponseCreditNote `json:"credit_notes" api:"required"`
	// An ISO 4217 currency string or `credits`
	Currency                    string                                                   `json:"currency" api:"required"`
	Customer                    shared.CustomerMinified                                  `json:"customer" api:"required"`
	CustomerBalanceTransactions []InvoiceFetchUpcomingResponseCustomerBalanceTransaction `json:"customer_balance_transactions" api:"required"`
	// Tax IDs are commonly required to be displayed on customer invoices, which are
	// added to the headers of invoices.
	//
	// ### Supported Tax ID Countries and Types
	//
	// | Country                | Type         | Description                                                                                             |
	// | ---------------------- | ------------ | ------------------------------------------------------------------------------------------------------- |
	// | Albania                | `al_tin`     | Albania Tax Identification Number                                                                       |
	// | Andorra                | `ad_nrt`     | Andorran NRT Number                                                                                     |
	// | Angola                 | `ao_tin`     | Angola Tax Identification Number                                                                        |
	// | Argentina              | `ar_cuit`    | Argentinian Tax ID Number                                                                               |
	// | Armenia                | `am_tin`     | Armenia Tax Identification Number                                                                       |
	// | Aruba                  | `aw_tin`     | Aruba Tax Identification Number                                                                         |
	// | Australia              | `au_abn`     | Australian Business Number (AU ABN)                                                                     |
	// | Australia              | `au_arn`     | Australian Taxation Office Reference Number                                                             |
	// | Austria                | `eu_vat`     | European VAT Number                                                                                     |
	// | Azerbaijan             | `az_tin`     | Azerbaijan Tax Identification Number                                                                    |
	// | Bahamas                | `bs_tin`     | Bahamas Tax Identification Number                                                                       |
	// | Bahrain                | `bh_vat`     | Bahraini VAT Number                                                                                     |
	// | Bangladesh             | `bd_bin`     | Bangladesh Business Identification Number                                                               |
	// | Barbados               | `bb_tin`     | Barbados Tax Identification Number                                                                      |
	// | Belarus                | `by_tin`     | Belarus TIN Number                                                                                      |
	// | Belgium                | `eu_vat`     | European VAT Number                                                                                     |
	// | Benin                  | `bj_ifu`     | Benin Tax Identification Number (Identifiant Fiscal Unique)                                             |
	// | Bolivia                | `bo_tin`     | Bolivian Tax ID                                                                                         |
	// | Bosnia and Herzegovina | `ba_tin`     | Bosnia and Herzegovina Tax Identification Number                                                        |
	// | Brazil                 | `br_cnpj`    | Brazilian CNPJ Number                                                                                   |
	// | Brazil                 | `br_cpf`     | Brazilian CPF Number                                                                                    |
	// | Bulgaria               | `bg_uic`     | Bulgaria Unified Identification Code                                                                    |
	// | Bulgaria               | `eu_vat`     | European VAT Number                                                                                     |
	// | Burkina Faso           | `bf_ifu`     | Burkina Faso Tax Identification Number (Numéro d'Identifiant Fiscal Unique)                             |
	// | Cambodia               | `kh_tin`     | Cambodia Tax Identification Number                                                                      |
	// | Cameroon               | `cm_niu`     | Cameroon Tax Identification Number (Numéro d'Identifiant fiscal Unique)                                 |
	// | Canada                 | `ca_bn`      | Canadian BN                                                                                             |
	// | Canada                 | `ca_gst_hst` | Canadian GST/HST Number                                                                                 |
	// | Canada                 | `ca_pst_bc`  | Canadian PST Number (British Columbia)                                                                  |
	// | Canada                 | `ca_pst_mb`  | Canadian PST Number (Manitoba)                                                                          |
	// | Canada                 | `ca_pst_sk`  | Canadian PST Number (Saskatchewan)                                                                      |
	// | Canada                 | `ca_qst`     | Canadian QST Number (Québec)                                                                            |
	// | Cape Verde             | `cv_nif`     | Cape Verde Tax Identification Number (Número de Identificação Fiscal)                                   |
	// | Chile                  | `cl_tin`     | Chilean TIN                                                                                             |
	// | China                  | `cn_tin`     | Chinese Tax ID                                                                                          |
	// | Colombia               | `co_nit`     | Colombian NIT Number                                                                                    |
	// | Congo-Kinshasa         | `cd_nif`     | Congo (DR) Tax Identification Number (Número de Identificação Fiscal)                                   |
	// | Costa Rica             | `cr_tin`     | Costa Rican Tax ID                                                                                      |
	// | Croatia                | `eu_vat`     | European VAT Number                                                                                     |
	// | Croatia                | `hr_oib`     | Croatian Personal Identification Number (OIB)                                                           |
	// | Cyprus                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Czech Republic         | `eu_vat`     | European VAT Number                                                                                     |
	// | Denmark                | `eu_vat`     | European VAT Number                                                                                     |
	// | Dominican Republic     | `do_rcn`     | Dominican RCN Number                                                                                    |
	// | Ecuador                | `ec_ruc`     | Ecuadorian RUC Number                                                                                   |
	// | Egypt                  | `eg_tin`     | Egyptian Tax Identification Number                                                                      |
	// | El Salvador            | `sv_nit`     | El Salvadorian NIT Number                                                                               |
	// | Estonia                | `eu_vat`     | European VAT Number                                                                                     |
	// | Ethiopia               | `et_tin`     | Ethiopia Tax Identification Number                                                                      |
	// | European Union         | `eu_oss_vat` | European One Stop Shop VAT Number for non-Union scheme                                                  |
	// | Faroe Islands          | `fo_vat`     | Faroe Islands VAT Number                                                                                |
	// | Finland                | `eu_vat`     | European VAT Number                                                                                     |
	// | France                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Georgia                | `ge_vat`     | Georgian VAT                                                                                            |
	// | Germany                | `de_stn`     | German Tax Number (Steuernummer)                                                                        |
	// | Germany                | `eu_vat`     | European VAT Number                                                                                     |
	// | Gibraltar              | `gi_tin`     | Gibraltar Tax Identification Number                                                                     |
	// | Greece                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Guinea                 | `gn_nif`     | Guinea Tax Identification Number (Número de Identificação Fiscal)                                       |
	// | Hong Kong              | `hk_br`      | Hong Kong BR Number                                                                                     |
	// | Hungary                | `eu_vat`     | European VAT Number                                                                                     |
	// | Hungary                | `hu_tin`     | Hungary Tax Number (adószám)                                                                            |
	// | Iceland                | `is_vat`     | Icelandic VAT                                                                                           |
	// | India                  | `in_gst`     | Indian GST Number                                                                                       |
	// | Indonesia              | `id_npwp`    | Indonesian NPWP Number                                                                                  |
	// | Ireland                | `eu_vat`     | European VAT Number                                                                                     |
	// | Israel                 | `il_vat`     | Israel VAT                                                                                              |
	// | Italy                  | `eu_vat`     | European VAT Number                                                                                     |
	// | Italy                  | `it_cf`      | Italian Codice Fiscale Number                                                                           |
	// | Japan                  | `jp_cn`      | Japanese Corporate Number (_Hōjin Bangō_)                                                               |
	// | Japan                  | `jp_rn`      | Japanese Registered Foreign Businesses' Registration Number (_Tōroku Kokugai Jigyōsha no Tōroku Bangō_) |
	// | Japan                  | `jp_trn`     | Japanese Tax Registration Number (_Tōroku Bangō_)                                                       |
	// | Kazakhstan             | `kz_bin`     | Kazakhstani Business Identification Number                                                              |
	// | Kenya                  | `ke_pin`     | Kenya Revenue Authority Personal Identification Number                                                  |
	// | Kyrgyzstan             | `kg_tin`     | Kyrgyzstan Tax Identification Number                                                                    |
	// | Laos                   | `la_tin`     | Laos Tax Identification Number                                                                          |
	// | Latvia                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Liechtenstein          | `li_uid`     | Liechtensteinian UID Number                                                                             |
	// | Liechtenstein          | `li_vat`     | Liechtenstein VAT Number                                                                                |
	// | Lithuania              | `eu_vat`     | European VAT Number                                                                                     |
	// | Luxembourg             | `eu_vat`     | European VAT Number                                                                                     |
	// | Malaysia               | `my_frp`     | Malaysian FRP Number                                                                                    |
	// | Malaysia               | `my_itn`     | Malaysian ITN                                                                                           |
	// | Malaysia               | `my_sst`     | Malaysian SST Number                                                                                    |
	// | Malta                  | `eu_vat`     | European VAT Number                                                                                     |
	// | Mauritania             | `mr_nif`     | Mauritania Tax Identification Number (Número de Identificação Fiscal)                                   |
	// | Mexico                 | `mx_rfc`     | Mexican RFC Number                                                                                      |
	// | Moldova                | `md_vat`     | Moldova VAT Number                                                                                      |
	// | Montenegro             | `me_pib`     | Montenegro PIB Number                                                                                   |
	// | Morocco                | `ma_vat`     | Morocco VAT Number                                                                                      |
	// | Nepal                  | `np_pan`     | Nepal PAN Number                                                                                        |
	// | Netherlands            | `eu_vat`     | European VAT Number                                                                                     |
	// | New Zealand            | `nz_gst`     | New Zealand GST Number                                                                                  |
	// | Nigeria                | `ng_tin`     | Nigerian Tax Identification Number                                                                      |
	// | North Macedonia        | `mk_vat`     | North Macedonia VAT Number                                                                              |
	// | Northern Ireland       | `eu_vat`     | Northern Ireland VAT Number                                                                             |
	// | Norway                 | `no_vat`     | Norwegian VAT Number                                                                                    |
	// | Norway                 | `no_voec`    | Norwegian VAT on e-commerce Number                                                                      |
	// | Oman                   | `om_vat`     | Omani VAT Number                                                                                        |
	// | Paraguay               | `py_ruc`     | Paraguayan RUC Number                                                                                   |
	// | Peru                   | `pe_ruc`     | Peruvian RUC Number                                                                                     |
	// | Philippines            | `ph_tin`     | Philippines Tax Identification Number                                                                   |
	// | Poland                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Poland                 | `pl_nip`     | Polish Tax ID Number                                                                                    |
	// | Portugal               | `eu_vat`     | European VAT Number                                                                                     |
	// | Romania                | `eu_vat`     | European VAT Number                                                                                     |
	// | Romania                | `ro_tin`     | Romanian Tax ID Number                                                                                  |
	// | Russia                 | `ru_inn`     | Russian INN                                                                                             |
	// | Russia                 | `ru_kpp`     | Russian KPP                                                                                             |
	// | Saudi Arabia           | `sa_vat`     | Saudi Arabia VAT                                                                                        |
	// | Senegal                | `sn_ninea`   | Senegal NINEA Number                                                                                    |
	// | Serbia                 | `rs_pib`     | Serbian PIB Number                                                                                      |
	// | Singapore              | `sg_gst`     | Singaporean GST                                                                                         |
	// | Singapore              | `sg_uen`     | Singaporean UEN                                                                                         |
	// | Slovakia               | `eu_vat`     | European VAT Number                                                                                     |
	// | Slovenia               | `eu_vat`     | European VAT Number                                                                                     |
	// | Slovenia               | `si_tin`     | Slovenia Tax Number (davčna številka)                                                                   |
	// | South Africa           | `za_vat`     | South African VAT Number                                                                                |
	// | South Korea            | `kr_brn`     | Korean BRN                                                                                              |
	// | Spain                  | `es_cif`     | Spanish NIF Number (previously Spanish CIF Number)                                                      |
	// | Spain                  | `eu_vat`     | European VAT Number                                                                                     |
	// | Sri Lanka              | `lk_vat`     | Sri Lanka VAT Number                                                                                    |
	// | Suriname               | `sr_fin`     | Suriname FIN Number                                                                                     |
	// | Sweden                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Switzerland            | `ch_uid`     | Switzerland UID Number                                                                                  |
	// | Switzerland            | `ch_vat`     | Switzerland VAT Number                                                                                  |
	// | Taiwan                 | `tw_vat`     | Taiwanese VAT                                                                                           |
	// | Tajikistan             | `tj_tin`     | Tajikistan Tax Identification Number                                                                    |
	// | Tanzania               | `tz_vat`     | Tanzania VAT Number                                                                                     |
	// | Thailand               | `th_vat`     | Thai VAT                                                                                                |
	// | Turkey                 | `tr_tin`     | Turkish Tax Identification Number                                                                       |
	// | Uganda                 | `ug_tin`     | Uganda Tax Identification Number                                                                        |
	// | Ukraine                | `ua_vat`     | Ukrainian VAT                                                                                           |
	// | United Arab Emirates   | `ae_trn`     | United Arab Emirates TRN                                                                                |
	// | United Kingdom         | `gb_vat`     | United Kingdom VAT Number                                                                               |
	// | United States          | `us_ein`     | United States EIN                                                                                       |
	// | Uruguay                | `uy_ruc`     | Uruguayan RUC Number                                                                                    |
	// | Uzbekistan             | `uz_tin`     | Uzbekistan TIN Number                                                                                   |
	// | Uzbekistan             | `uz_vat`     | Uzbekistan VAT Number                                                                                   |
	// | Venezuela              | `ve_rif`     | Venezuelan RIF Number                                                                                   |
	// | Vietnam                | `vn_tin`     | Vietnamese Tax ID Number                                                                                |
	// | Zambia                 | `zm_tin`     | Zambia Tax Identification Number                                                                        |
	// | Zimbabwe               | `zw_tin`     | Zimbabwe Tax Identification Number                                                                      |
	CustomerTaxID shared.CustomerTaxID `json:"customer_tax_id" api:"required,nullable"`
	// Every customer tax ID on the invoice. `customer_tax_id` is the first of these by
	// code.
	CustomerTaxIDs []shared.CustomerTaxID `json:"customer_tax_ids" api:"required"`
	// This field is deprecated in favor of `discounts`. If a `discounts` list is
	// provided, the first discount in the list will be returned. If the list is empty,
	// `None` will be returned.
	//
	// Deprecated: deprecated
	Discount  interface{}                   `json:"discount" api:"required"`
	Discounts []shared.InvoiceLevelDiscount `json:"discounts" api:"required"`
	// When the invoice payment is due. The due date is null if the invoice is not yet
	// finalized.
	DueDate time.Time `json:"due_date" api:"required,nullable" format:"date-time"`
	// If the invoice has a status of `draft`, this will be the time that the invoice
	// will be eligible to be issued, otherwise it will be `null`. If `auto-issue` is
	// true, the invoice will automatically begin issuing at this time.
	EligibleToIssueAt time.Time `json:"eligible_to_issue_at" api:"required,nullable" format:"date-time"`
	// The number of line items omitted from `line_items` because they have zero
	// quantity. Amounts such as `subtotal` and `total` are computed over every line
	// item on the invoice, including the omitted ones. In rare circumstances, hidden
	// line items may still contribute to these amounts.
	HiddenLineItemCount int64 `json:"hidden_line_item_count" api:"required"`
	// A URL for the customer-facing invoice portal. This URL expires 60 days after the
	// link is generated, or 30 days after the invoice's due date — whichever is later.
	HostedInvoiceURL string `json:"hosted_invoice_url" api:"required,nullable"`
	// Automatically generated invoice number to help track and reconcile invoices.
	// Invoice numbers have a prefix such as `RFOBWG`. These can be sequential per
	// account or customer.
	InvoiceNumber string `json:"invoice_number" api:"required"`
	// The link to download the PDF representation of the `Invoice`.
	InvoicePdf    string                                    `json:"invoice_pdf" api:"required,nullable"`
	InvoiceSource InvoiceFetchUpcomingResponseInvoiceSource `json:"invoice_source" api:"required"`
	// If the invoice failed to issue, this will be the last time it failed to issue
	// (even if it is now in a different state.)
	IssueFailedAt time.Time `json:"issue_failed_at" api:"required,nullable" format:"date-time"`
	// If the invoice has been issued, this will be the time it transitioned to
	// `issued` (even if it is now in a different state.)
	IssuedAt time.Time `json:"issued_at" api:"required,nullable" format:"date-time"`
	// The breakdown of prices in this invoice.
	LineItems     []InvoiceFetchUpcomingResponseLineItem `json:"line_items" api:"required"`
	Maximum       shared.Maximum                         `json:"maximum" api:"required,nullable"`
	MaximumAmount string                                 `json:"maximum_amount" api:"required,nullable"`
	// Free-form text which is available on the invoice PDF and the Orb invoice portal.
	Memo string `json:"memo" api:"required,nullable"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata      map[string]string `json:"metadata" api:"required"`
	Minimum       shared.Minimum    `json:"minimum" api:"required,nullable"`
	MinimumAmount string            `json:"minimum_amount" api:"required,nullable"`
	// If the invoice has a status of `paid`, this gives a timestamp when the invoice
	// was paid.
	PaidAt time.Time `json:"paid_at" api:"required,nullable" format:"date-time"`
	// A list of payment attempts associated with the invoice
	PaymentAttempts []InvoiceFetchUpcomingResponsePaymentAttempt `json:"payment_attempts" api:"required"`
	// If payment was attempted on this invoice but failed, this will be the time of
	// the most recent attempt.
	PaymentFailedAt time.Time `json:"payment_failed_at" api:"required,nullable" format:"date-time"`
	// When payment for this invoice was received. For an invoice manually marked as
	// paid, this is the `payment_received_date` that was supplied. For an invoice paid
	// through a payment provider, this is the settlement time reported by that
	// provider. It is `null` for an invoice that became `paid` without a payment, such
	// as a $0 invoice or one fully covered by credit notes. By contrast, `paid_at` is
	// when the invoice reached the `paid` status in Orb.
	PaymentReceivedAt time.Time `json:"payment_received_at" api:"required,nullable" format:"date-time"`
	// If payment was attempted on this invoice, this will be the start time of the
	// most recent attempt. This field is especially useful for delayed-notification
	// payment mechanisms (like bank transfers), where payment can take 3 days or more.
	PaymentStartedAt time.Time `json:"payment_started_at" api:"required,nullable" format:"date-time"`
	// If the invoice is in draft, this timestamp will reflect when the invoice is
	// scheduled to be issued.
	ScheduledIssueAt time.Time `json:"scheduled_issue_at" api:"required,nullable" format:"date-time"`
	// The latest `end_date` of the invoice's line items, including any line items
	// hidden because they have zero quantity. This is `null` when the invoice has no
	// line items.
	ServicePeriodEnd time.Time `json:"service_period_end" api:"required,nullable" format:"date-time"`
	// The earliest `start_date` of the invoice's line items, including any line items
	// hidden because they have zero quantity. This is `null` when the invoice has no
	// line items.
	ServicePeriodStart time.Time                          `json:"service_period_start" api:"required,nullable" format:"date-time"`
	ShippingAddress    shared.Address                     `json:"shipping_address" api:"required,nullable"`
	Status             InvoiceFetchUpcomingResponseStatus `json:"status" api:"required"`
	Subscription       shared.SubscriptionMinified        `json:"subscription" api:"required,nullable"`
	// The total before any discounts and minimums are applied.
	Subtotal string `json:"subtotal" api:"required"`
	// If the invoice failed to sync, this will be the last time an external invoicing
	// provider sync was attempted. This field will always be `null` for invoices using
	// Orb Invoicing.
	SyncFailedAt time.Time `json:"sync_failed_at" api:"required,nullable" format:"date-time"`
	// The scheduled date of the invoice
	TargetDate time.Time `json:"target_date" api:"required" format:"date-time"`
	// The total after any minimums and discounts have been applied.
	Total string `json:"total" api:"required"`
	// If the invoice has a status of `void`, this gives a timestamp when the invoice
	// was voided.
	VoidedAt time.Time `json:"voided_at" api:"required,nullable" format:"date-time"`
	// This is true if the invoice will be automatically issued in the future, and
	// false otherwise.
	WillAutoIssue bool                             `json:"will_auto_issue" api:"required"`
	JSON          invoiceFetchUpcomingResponseJSON `json:"-"`
}

// invoiceFetchUpcomingResponseJSON contains the JSON metadata for the struct
// [InvoiceFetchUpcomingResponse]
type invoiceFetchUpcomingResponseJSON struct {
	ID                          apijson.Field
	AmountDue                   apijson.Field
	AutoCollection              apijson.Field
	BillingAddress              apijson.Field
	BillingEntityID             apijson.Field
	CreatedAt                   apijson.Field
	CreditNotes                 apijson.Field
	Currency                    apijson.Field
	Customer                    apijson.Field
	CustomerBalanceTransactions apijson.Field
	CustomerTaxID               apijson.Field
	CustomerTaxIDs              apijson.Field
	Discount                    apijson.Field
	Discounts                   apijson.Field
	DueDate                     apijson.Field
	EligibleToIssueAt           apijson.Field
	HiddenLineItemCount         apijson.Field
	HostedInvoiceURL            apijson.Field
	InvoiceNumber               apijson.Field
	InvoicePdf                  apijson.Field
	InvoiceSource               apijson.Field
	IssueFailedAt               apijson.Field
	IssuedAt                    apijson.Field
	LineItems                   apijson.Field
	Maximum                     apijson.Field
	MaximumAmount               apijson.Field
	Memo                        apijson.Field
	Metadata                    apijson.Field
	Minimum                     apijson.Field
	MinimumAmount               apijson.Field
	PaidAt                      apijson.Field
	PaymentAttempts             apijson.Field
	PaymentFailedAt             apijson.Field
	PaymentReceivedAt           apijson.Field
	PaymentStartedAt            apijson.Field
	ScheduledIssueAt            apijson.Field
	ServicePeriodEnd            apijson.Field
	ServicePeriodStart          apijson.Field
	ShippingAddress             apijson.Field
	Status                      apijson.Field
	Subscription                apijson.Field
	Subtotal                    apijson.Field
	SyncFailedAt                apijson.Field
	TargetDate                  apijson.Field
	Total                       apijson.Field
	VoidedAt                    apijson.Field
	WillAutoIssue               apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *InvoiceFetchUpcomingResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFetchUpcomingResponseJSON) RawJSON() string {
	return r.raw
}

type InvoiceFetchUpcomingResponseAutoCollection struct {
	// True only if auto-collection is enabled for this invoice.
	Enabled bool `json:"enabled" api:"required,nullable"`
	// If the invoice is scheduled for auto-collection, this field will reflect when
	// the next attempt will occur. If dunning has been exhausted, or auto-collection
	// is not enabled for this invoice, this field will be `null`.
	NextAttemptAt time.Time `json:"next_attempt_at" api:"required,nullable" format:"date-time"`
	// Number of auto-collection payment attempts.
	NumAttempts int64 `json:"num_attempts" api:"required,nullable"`
	// If Orb has ever attempted payment auto-collection for this invoice, this field
	// will reflect when that attempt occurred. In conjunction with `next_attempt_at`,
	// this can be used to tell whether the invoice is currently in dunning (that is,
	// `previously_attempted_at` is non-null, and `next_attempt_at` is non-null), or if
	// dunning has been exhausted (`previously_attempted_at` is non-null, but
	// `next_attempt_at` is null).
	PreviouslyAttemptedAt time.Time                                      `json:"previously_attempted_at" api:"required,nullable" format:"date-time"`
	JSON                  invoiceFetchUpcomingResponseAutoCollectionJSON `json:"-"`
}

// invoiceFetchUpcomingResponseAutoCollectionJSON contains the JSON metadata for
// the struct [InvoiceFetchUpcomingResponseAutoCollection]
type invoiceFetchUpcomingResponseAutoCollectionJSON struct {
	Enabled               apijson.Field
	NextAttemptAt         apijson.Field
	NumAttempts           apijson.Field
	PreviouslyAttemptedAt apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *InvoiceFetchUpcomingResponseAutoCollection) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFetchUpcomingResponseAutoCollectionJSON) RawJSON() string {
	return r.raw
}

type InvoiceFetchUpcomingResponseCreditNote struct {
	ID               string `json:"id" api:"required"`
	CreditNoteNumber string `json:"credit_note_number" api:"required"`
	// An optional memo supplied on the credit note.
	Memo   string `json:"memo" api:"required,nullable"`
	Reason string `json:"reason" api:"required"`
	Total  string `json:"total" api:"required"`
	Type   string `json:"type" api:"required"`
	// If the credit note has a status of `void`, this gives a timestamp when the
	// credit note was voided.
	VoidedAt time.Time                                  `json:"voided_at" api:"required,nullable" format:"date-time"`
	JSON     invoiceFetchUpcomingResponseCreditNoteJSON `json:"-"`
}

// invoiceFetchUpcomingResponseCreditNoteJSON contains the JSON metadata for the
// struct [InvoiceFetchUpcomingResponseCreditNote]
type invoiceFetchUpcomingResponseCreditNoteJSON struct {
	ID               apijson.Field
	CreditNoteNumber apijson.Field
	Memo             apijson.Field
	Reason           apijson.Field
	Total            apijson.Field
	Type             apijson.Field
	VoidedAt         apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *InvoiceFetchUpcomingResponseCreditNote) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFetchUpcomingResponseCreditNoteJSON) RawJSON() string {
	return r.raw
}

type InvoiceFetchUpcomingResponseCustomerBalanceTransaction struct {
	// A unique id for this transaction.
	ID     string                                                        `json:"id" api:"required"`
	Action InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction `json:"action" api:"required"`
	// The value of the amount changed in the transaction.
	Amount string `json:"amount" api:"required"`
	// The creation time of this transaction.
	CreatedAt  time.Time             `json:"created_at" api:"required" format:"date-time"`
	CreditNote shared.CreditNoteTiny `json:"credit_note" api:"required,nullable"`
	// An optional description provided for manual customer balance adjustments.
	Description string `json:"description" api:"required,nullable"`
	// The new value of the customer's balance prior to the transaction, in the
	// customer's currency.
	EndingBalance string             `json:"ending_balance" api:"required"`
	Invoice       shared.InvoiceTiny `json:"invoice" api:"required,nullable"`
	// The original value of the customer's balance prior to the transaction, in the
	// customer's currency.
	StartingBalance string                                                      `json:"starting_balance" api:"required"`
	Type            InvoiceFetchUpcomingResponseCustomerBalanceTransactionsType `json:"type" api:"required"`
	JSON            invoiceFetchUpcomingResponseCustomerBalanceTransactionJSON  `json:"-"`
}

// invoiceFetchUpcomingResponseCustomerBalanceTransactionJSON contains the JSON
// metadata for the struct [InvoiceFetchUpcomingResponseCustomerBalanceTransaction]
type invoiceFetchUpcomingResponseCustomerBalanceTransactionJSON struct {
	ID              apijson.Field
	Action          apijson.Field
	Amount          apijson.Field
	CreatedAt       apijson.Field
	CreditNote      apijson.Field
	Description     apijson.Field
	EndingBalance   apijson.Field
	Invoice         apijson.Field
	StartingBalance apijson.Field
	Type            apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *InvoiceFetchUpcomingResponseCustomerBalanceTransaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFetchUpcomingResponseCustomerBalanceTransactionJSON) RawJSON() string {
	return r.raw
}

type InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction string

const (
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionAppliedToInvoice      InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "applied_to_invoice"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionManualAdjustment      InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "manual_adjustment"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionProratedRefund        InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "prorated_refund"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionRevertProratedRefund  InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "revert_prorated_refund"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionReturnFromVoiding     InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "return_from_voiding"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionCreditNoteApplied     InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "credit_note_applied"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionCreditNoteVoided      InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "credit_note_voided"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionOverpaymentRefund     InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "overpayment_refund"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionExternalPayment       InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "external_payment"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionSmallInvoiceCarryover InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "small_invoice_carryover"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionPrepaidCommitCancel   InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction = "prepaid_commit_cancel"
)

func (r InvoiceFetchUpcomingResponseCustomerBalanceTransactionsAction) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionAppliedToInvoice, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionManualAdjustment, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionProratedRefund, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionRevertProratedRefund, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionReturnFromVoiding, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionCreditNoteApplied, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionCreditNoteVoided, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionOverpaymentRefund, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionExternalPayment, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionSmallInvoiceCarryover, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsActionPrepaidCommitCancel:
		return true
	}
	return false
}

type InvoiceFetchUpcomingResponseCustomerBalanceTransactionsType string

const (
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsTypeIncrement InvoiceFetchUpcomingResponseCustomerBalanceTransactionsType = "increment"
	InvoiceFetchUpcomingResponseCustomerBalanceTransactionsTypeDecrement InvoiceFetchUpcomingResponseCustomerBalanceTransactionsType = "decrement"
)

func (r InvoiceFetchUpcomingResponseCustomerBalanceTransactionsType) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponseCustomerBalanceTransactionsTypeIncrement, InvoiceFetchUpcomingResponseCustomerBalanceTransactionsTypeDecrement:
		return true
	}
	return false
}

type InvoiceFetchUpcomingResponseInvoiceSource string

const (
	InvoiceFetchUpcomingResponseInvoiceSourceSubscription InvoiceFetchUpcomingResponseInvoiceSource = "subscription"
	InvoiceFetchUpcomingResponseInvoiceSourcePartial      InvoiceFetchUpcomingResponseInvoiceSource = "partial"
	InvoiceFetchUpcomingResponseInvoiceSourceOneOff       InvoiceFetchUpcomingResponseInvoiceSource = "one_off"
)

func (r InvoiceFetchUpcomingResponseInvoiceSource) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponseInvoiceSourceSubscription, InvoiceFetchUpcomingResponseInvoiceSourcePartial, InvoiceFetchUpcomingResponseInvoiceSourceOneOff:
		return true
	}
	return false
}

type InvoiceFetchUpcomingResponseLineItem struct {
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
	Adjustments []InvoiceFetchUpcomingResponseLineItemsAdjustment `json:"adjustments" api:"required"`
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
	SubLineItems []InvoiceFetchUpcomingResponseLineItemsSubLineItem `json:"sub_line_items" api:"required"`
	// The line amount before any adjustments, rounded to the invoicing currency's
	// precision.
	Subtotal string `json:"subtotal" api:"required"`
	// An array of tax rates and their incurred tax amounts. Empty if no tax
	// integration is configured.
	TaxAmounts []shared.TaxAmount `json:"tax_amounts" api:"required"`
	// A list of customer ids that were used to calculate the usage for this line item.
	UsageCustomerIDs []string                                 `json:"usage_customer_ids" api:"required,nullable"`
	JSON             invoiceFetchUpcomingResponseLineItemJSON `json:"-"`
}

// invoiceFetchUpcomingResponseLineItemJSON contains the JSON metadata for the
// struct [InvoiceFetchUpcomingResponseLineItem]
type invoiceFetchUpcomingResponseLineItemJSON struct {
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

func (r *InvoiceFetchUpcomingResponseLineItem) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFetchUpcomingResponseLineItemJSON) RawJSON() string {
	return r.raw
}

type InvoiceFetchUpcomingResponseLineItemsAdjustment struct {
	ID             string                                                         `json:"id" api:"required"`
	AdjustmentType InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentType `json:"adjustment_type" api:"required"`
	// The value applied by an adjustment.
	Amount string `json:"amount" api:"required"`
	// This field can have the runtime type of [[]string].
	AppliesToPriceIDs interface{} `json:"applies_to_price_ids" api:"required"`
	// This field can have the runtime type of
	// [[]shared.MonetaryUsageDiscountAdjustmentFilter],
	// [[]shared.MonetaryAmountDiscountAdjustmentFilter],
	// [[]shared.MonetaryPercentageDiscountAdjustmentFilter],
	// [[]InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter],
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
	// [[]InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier].
	Tiers interface{} `json:"tiers"`
	// The number of usage units by which to discount the price this adjustment applies
	// to in a given billing period.
	UsageDiscount float64                                             `json:"usage_discount"`
	JSON          invoiceFetchUpcomingResponseLineItemsAdjustmentJSON `json:"-"`
	union         InvoiceFetchUpcomingResponseLineItemsAdjustmentsUnion
}

// invoiceFetchUpcomingResponseLineItemsAdjustmentJSON contains the JSON metadata
// for the struct [InvoiceFetchUpcomingResponseLineItemsAdjustment]
type invoiceFetchUpcomingResponseLineItemsAdjustmentJSON struct {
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

func (r invoiceFetchUpcomingResponseLineItemsAdjustmentJSON) RawJSON() string {
	return r.raw
}

func (r *InvoiceFetchUpcomingResponseLineItemsAdjustment) UnmarshalJSON(data []byte) (err error) {
	*r = InvoiceFetchUpcomingResponseLineItemsAdjustment{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [InvoiceFetchUpcomingResponseLineItemsAdjustmentsUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are
// [shared.MonetaryUsageDiscountAdjustment],
// [shared.MonetaryAmountDiscountAdjustment],
// [shared.MonetaryPercentageDiscountAdjustment],
// [InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustment],
// [shared.MonetaryMinimumAdjustment], [shared.MonetaryMaximumAdjustment].
func (r InvoiceFetchUpcomingResponseLineItemsAdjustment) AsUnion() InvoiceFetchUpcomingResponseLineItemsAdjustmentsUnion {
	return r.union
}

// Union satisfied by [shared.MonetaryUsageDiscountAdjustment],
// [shared.MonetaryAmountDiscountAdjustment],
// [shared.MonetaryPercentageDiscountAdjustment],
// [InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustment],
// [shared.MonetaryMinimumAdjustment] or [shared.MonetaryMaximumAdjustment].
type InvoiceFetchUpcomingResponseLineItemsAdjustmentsUnion interface {
	ImplementsInvoiceFetchUpcomingResponseLineItemsAdjustment()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*InvoiceFetchUpcomingResponseLineItemsAdjustmentsUnion)(nil)).Elem(),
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
			Type:               reflect.TypeOf(InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustment{}),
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

type InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustment struct {
	ID             string                                                                                                   `json:"id" api:"required"`
	AdjustmentType InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentType `json:"adjustment_type" api:"required"`
	// The value applied by an adjustment.
	Amount string `json:"amount" api:"required"`
	// The price IDs that this adjustment applies to.
	//
	// Deprecated: deprecated
	AppliesToPriceIDs []string `json:"applies_to_price_ids" api:"required"`
	// The filters that determine which prices to apply this adjustment to.
	Filters []InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter `json:"filters" api:"required"`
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
	Tiers []InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier `json:"tiers" api:"required"`
	JSON  invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentJSON   `json:"-"`
}

// invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentJSON
// contains the JSON metadata for the struct
// [InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustment]
type invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentJSON struct {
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

func (r *InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustment) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentJSON) RawJSON() string {
	return r.raw
}

func (r InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustment) ImplementsInvoiceFetchUpcomingResponseLineItemsAdjustment() {
}

type InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentType string

const (
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentTypeTieredPercentageDiscount InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentType = "tiered_percentage_discount"
)

func (r InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentType) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentAdjustmentTypeTieredPercentageDiscount:
		return true
	}
	return false
}

type InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter struct {
	// The property of the price to filter on.
	Field InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField `json:"field" api:"required"`
	// Should prices that match the filter be included or excluded.
	Operator InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator `json:"operator" api:"required"`
	// The IDs or values that match this filter.
	Values []string                                                                                             `json:"values" api:"required"`
	JSON   invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilterJSON `json:"-"`
}

// invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilterJSON
// contains the JSON metadata for the struct
// [InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter]
type invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilterJSON struct {
	Field       apijson.Field
	Operator    apijson.Field
	Values      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilter) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFilterJSON) RawJSON() string {
	return r.raw
}

// The property of the price to filter on.
type InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField string

const (
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPriceID       InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "price_id"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldItemID        InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "item_id"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPriceType     InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "price_type"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldCurrency      InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "currency"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPricingUnitID InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField = "pricing_unit_id"
)

func (r InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersField) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPriceID, InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldItemID, InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPriceType, InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldCurrency, InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersFieldPricingUnitID:
		return true
	}
	return false
}

// Should prices that match the filter be included or excluded.
type InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator string

const (
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperatorIncludes InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator = "includes"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperatorExcludes InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator = "excludes"
)

func (r InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperator) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperatorIncludes, InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentFiltersOperatorExcludes:
		return true
	}
	return false
}

// One band of a tiered percentage discount. Bounds are denominated in the
// discount's currency. `lower_bound` is the exclusive start of the band and
// `upper_bound` is the inclusive end; `upper_bound` is null only for the
// open-ended final tier.
type InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier struct {
	// Exclusive lower bound of cumulative spend for this tier.
	LowerBound float64 `json:"lower_bound" api:"required"`
	// The percentage (between 0 and 1) discounted from spend that falls within this
	// tier.
	Percentage float64 `json:"percentage" api:"required"`
	// Inclusive upper bound of cumulative spend for this tier; null for the final
	// open-ended tier.
	UpperBound float64                                                                                            `json:"upper_bound" api:"nullable"`
	JSON       invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTierJSON `json:"-"`
}

// invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTierJSON
// contains the JSON metadata for the struct
// [InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier]
type invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTierJSON struct {
	LowerBound  apijson.Field
	Percentage  apijson.Field
	UpperBound  apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *InvoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTier) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFetchUpcomingResponseLineItemsAdjustmentsMonetaryTieredPercentageDiscountAdjustmentTierJSON) RawJSON() string {
	return r.raw
}

type InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentType string

const (
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeUsageDiscount            InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentType = "usage_discount"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeAmountDiscount           InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentType = "amount_discount"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypePercentageDiscount       InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentType = "percentage_discount"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeTieredPercentageDiscount InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentType = "tiered_percentage_discount"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeMinimum                  InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentType = "minimum"
	InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeMaximum                  InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentType = "maximum"
)

func (r InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentType) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeUsageDiscount, InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeAmountDiscount, InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypePercentageDiscount, InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeTieredPercentageDiscount, InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeMinimum, InvoiceFetchUpcomingResponseLineItemsAdjustmentsAdjustmentTypeMaximum:
		return true
	}
	return false
}

type InvoiceFetchUpcomingResponseLineItemsSubLineItem struct {
	// The total amount for this sub line item.
	Amount       string                                                `json:"amount" api:"required"`
	Grouping     shared.SubLineItemGrouping                            `json:"grouping" api:"required,nullable"`
	Name         string                                                `json:"name" api:"required"`
	Quantity     float64                                               `json:"quantity" api:"required"`
	Type         InvoiceFetchUpcomingResponseLineItemsSubLineItemsType `json:"type" api:"required"`
	MatrixConfig shared.SubLineItemMatrixConfig                        `json:"matrix_config"`
	// The scaled quantity for this line item for specific pricing structures
	ScaledQuantity float64 `json:"scaled_quantity" api:"nullable"`
	// This field can have the runtime type of [shared.TierSubLineItemTierConfig].
	TierConfig interface{}                                          `json:"tier_config"`
	JSON       invoiceFetchUpcomingResponseLineItemsSubLineItemJSON `json:"-"`
	union      InvoiceFetchUpcomingResponseLineItemsSubLineItemsUnion
}

// invoiceFetchUpcomingResponseLineItemsSubLineItemJSON contains the JSON metadata
// for the struct [InvoiceFetchUpcomingResponseLineItemsSubLineItem]
type invoiceFetchUpcomingResponseLineItemsSubLineItemJSON struct {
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

func (r invoiceFetchUpcomingResponseLineItemsSubLineItemJSON) RawJSON() string {
	return r.raw
}

func (r *InvoiceFetchUpcomingResponseLineItemsSubLineItem) UnmarshalJSON(data []byte) (err error) {
	*r = InvoiceFetchUpcomingResponseLineItemsSubLineItem{}
	err = apijson.UnmarshalRoot(data, &r.union)
	if err != nil {
		return err
	}
	return apijson.Port(r.union, &r)
}

// AsUnion returns a [InvoiceFetchUpcomingResponseLineItemsSubLineItemsUnion]
// interface which you can cast to the specific types for more type safety.
//
// Possible runtime types of the union are [shared.MatrixSubLineItem],
// [shared.TierSubLineItem], [shared.OtherSubLineItem].
func (r InvoiceFetchUpcomingResponseLineItemsSubLineItem) AsUnion() InvoiceFetchUpcomingResponseLineItemsSubLineItemsUnion {
	return r.union
}

// Union satisfied by [shared.MatrixSubLineItem], [shared.TierSubLineItem] or
// [shared.OtherSubLineItem].
type InvoiceFetchUpcomingResponseLineItemsSubLineItemsUnion interface {
	ImplementsInvoiceFetchUpcomingResponseLineItemsSubLineItem()
}

func init() {
	apijson.RegisterUnion(
		reflect.TypeOf((*InvoiceFetchUpcomingResponseLineItemsSubLineItemsUnion)(nil)).Elem(),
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

type InvoiceFetchUpcomingResponseLineItemsSubLineItemsType string

const (
	InvoiceFetchUpcomingResponseLineItemsSubLineItemsTypeMatrix InvoiceFetchUpcomingResponseLineItemsSubLineItemsType = "matrix"
	InvoiceFetchUpcomingResponseLineItemsSubLineItemsTypeTier   InvoiceFetchUpcomingResponseLineItemsSubLineItemsType = "tier"
	InvoiceFetchUpcomingResponseLineItemsSubLineItemsTypeNull   InvoiceFetchUpcomingResponseLineItemsSubLineItemsType = "'null'"
)

func (r InvoiceFetchUpcomingResponseLineItemsSubLineItemsType) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponseLineItemsSubLineItemsTypeMatrix, InvoiceFetchUpcomingResponseLineItemsSubLineItemsTypeTier, InvoiceFetchUpcomingResponseLineItemsSubLineItemsTypeNull:
		return true
	}
	return false
}

type InvoiceFetchUpcomingResponsePaymentAttempt struct {
	// The ID of the payment attempt.
	ID string `json:"id" api:"required"`
	// The amount of the payment attempt.
	Amount string `json:"amount" api:"required"`
	// The time at which the payment attempt was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The payment provider that attempted to collect the payment.
	PaymentProvider InvoiceFetchUpcomingResponsePaymentAttemptsPaymentProvider `json:"payment_provider" api:"required,nullable"`
	// The ID of the payment attempt in the payment provider.
	PaymentProviderID string `json:"payment_provider_id" api:"required,nullable"`
	// URL to the downloadable PDF version of the receipt. This field will be `null`
	// for payment attempts that did not succeed.
	ReceiptPdf string `json:"receipt_pdf" api:"required,nullable"`
	// Whether the payment attempt succeeded.
	Succeeded bool                                           `json:"succeeded" api:"required"`
	JSON      invoiceFetchUpcomingResponsePaymentAttemptJSON `json:"-"`
}

// invoiceFetchUpcomingResponsePaymentAttemptJSON contains the JSON metadata for
// the struct [InvoiceFetchUpcomingResponsePaymentAttempt]
type invoiceFetchUpcomingResponsePaymentAttemptJSON struct {
	ID                apijson.Field
	Amount            apijson.Field
	CreatedAt         apijson.Field
	PaymentProvider   apijson.Field
	PaymentProviderID apijson.Field
	ReceiptPdf        apijson.Field
	Succeeded         apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *InvoiceFetchUpcomingResponsePaymentAttempt) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceFetchUpcomingResponsePaymentAttemptJSON) RawJSON() string {
	return r.raw
}

// The payment provider that attempted to collect the payment.
type InvoiceFetchUpcomingResponsePaymentAttemptsPaymentProvider string

const (
	InvoiceFetchUpcomingResponsePaymentAttemptsPaymentProviderStripe InvoiceFetchUpcomingResponsePaymentAttemptsPaymentProvider = "stripe"
	InvoiceFetchUpcomingResponsePaymentAttemptsPaymentProviderAdyen  InvoiceFetchUpcomingResponsePaymentAttemptsPaymentProvider = "adyen"
)

func (r InvoiceFetchUpcomingResponsePaymentAttemptsPaymentProvider) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponsePaymentAttemptsPaymentProviderStripe, InvoiceFetchUpcomingResponsePaymentAttemptsPaymentProviderAdyen:
		return true
	}
	return false
}

type InvoiceFetchUpcomingResponseStatus string

const (
	InvoiceFetchUpcomingResponseStatusIssued InvoiceFetchUpcomingResponseStatus = "issued"
	InvoiceFetchUpcomingResponseStatusPaid   InvoiceFetchUpcomingResponseStatus = "paid"
	InvoiceFetchUpcomingResponseStatusSynced InvoiceFetchUpcomingResponseStatus = "synced"
	InvoiceFetchUpcomingResponseStatusVoid   InvoiceFetchUpcomingResponseStatus = "void"
	InvoiceFetchUpcomingResponseStatusDraft  InvoiceFetchUpcomingResponseStatus = "draft"
)

func (r InvoiceFetchUpcomingResponseStatus) IsKnown() bool {
	switch r {
	case InvoiceFetchUpcomingResponseStatusIssued, InvoiceFetchUpcomingResponseStatusPaid, InvoiceFetchUpcomingResponseStatusSynced, InvoiceFetchUpcomingResponseStatusVoid, InvoiceFetchUpcomingResponseStatusDraft:
		return true
	}
	return false
}

// An invoice without its line items, subtotal, discounts, minimums or maximums.
// Fetch the invoice for those.
type InvoiceIssueSummaryResponse struct {
	ID string `json:"id" api:"required"`
	// This is the final amount required to be charged to the customer and reflects the
	// application of the customer balance to the `total` of the invoice.
	AmountDue      string                                    `json:"amount_due" api:"required"`
	AutoCollection InvoiceIssueSummaryResponseAutoCollection `json:"auto_collection" api:"required"`
	BillingAddress shared.Address                            `json:"billing_address" api:"required,nullable"`
	// The id of the billing entity that issues this invoice.
	BillingEntityID string `json:"billing_entity_id" api:"required,nullable"`
	// The creation time of the resource in Orb.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A list of credit notes associated with the invoice
	CreditNotes []InvoiceIssueSummaryResponseCreditNote `json:"credit_notes" api:"required"`
	// An ISO 4217 currency string or `credits`
	Currency                    string                                                  `json:"currency" api:"required"`
	Customer                    shared.CustomerMinified                                 `json:"customer" api:"required"`
	CustomerBalanceTransactions []InvoiceIssueSummaryResponseCustomerBalanceTransaction `json:"customer_balance_transactions" api:"required"`
	// Tax IDs are commonly required to be displayed on customer invoices, which are
	// added to the headers of invoices.
	//
	// ### Supported Tax ID Countries and Types
	//
	// | Country                | Type         | Description                                                                                             |
	// | ---------------------- | ------------ | ------------------------------------------------------------------------------------------------------- |
	// | Albania                | `al_tin`     | Albania Tax Identification Number                                                                       |
	// | Andorra                | `ad_nrt`     | Andorran NRT Number                                                                                     |
	// | Angola                 | `ao_tin`     | Angola Tax Identification Number                                                                        |
	// | Argentina              | `ar_cuit`    | Argentinian Tax ID Number                                                                               |
	// | Armenia                | `am_tin`     | Armenia Tax Identification Number                                                                       |
	// | Aruba                  | `aw_tin`     | Aruba Tax Identification Number                                                                         |
	// | Australia              | `au_abn`     | Australian Business Number (AU ABN)                                                                     |
	// | Australia              | `au_arn`     | Australian Taxation Office Reference Number                                                             |
	// | Austria                | `eu_vat`     | European VAT Number                                                                                     |
	// | Azerbaijan             | `az_tin`     | Azerbaijan Tax Identification Number                                                                    |
	// | Bahamas                | `bs_tin`     | Bahamas Tax Identification Number                                                                       |
	// | Bahrain                | `bh_vat`     | Bahraini VAT Number                                                                                     |
	// | Bangladesh             | `bd_bin`     | Bangladesh Business Identification Number                                                               |
	// | Barbados               | `bb_tin`     | Barbados Tax Identification Number                                                                      |
	// | Belarus                | `by_tin`     | Belarus TIN Number                                                                                      |
	// | Belgium                | `eu_vat`     | European VAT Number                                                                                     |
	// | Benin                  | `bj_ifu`     | Benin Tax Identification Number (Identifiant Fiscal Unique)                                             |
	// | Bolivia                | `bo_tin`     | Bolivian Tax ID                                                                                         |
	// | Bosnia and Herzegovina | `ba_tin`     | Bosnia and Herzegovina Tax Identification Number                                                        |
	// | Brazil                 | `br_cnpj`    | Brazilian CNPJ Number                                                                                   |
	// | Brazil                 | `br_cpf`     | Brazilian CPF Number                                                                                    |
	// | Bulgaria               | `bg_uic`     | Bulgaria Unified Identification Code                                                                    |
	// | Bulgaria               | `eu_vat`     | European VAT Number                                                                                     |
	// | Burkina Faso           | `bf_ifu`     | Burkina Faso Tax Identification Number (Numéro d'Identifiant Fiscal Unique)                             |
	// | Cambodia               | `kh_tin`     | Cambodia Tax Identification Number                                                                      |
	// | Cameroon               | `cm_niu`     | Cameroon Tax Identification Number (Numéro d'Identifiant fiscal Unique)                                 |
	// | Canada                 | `ca_bn`      | Canadian BN                                                                                             |
	// | Canada                 | `ca_gst_hst` | Canadian GST/HST Number                                                                                 |
	// | Canada                 | `ca_pst_bc`  | Canadian PST Number (British Columbia)                                                                  |
	// | Canada                 | `ca_pst_mb`  | Canadian PST Number (Manitoba)                                                                          |
	// | Canada                 | `ca_pst_sk`  | Canadian PST Number (Saskatchewan)                                                                      |
	// | Canada                 | `ca_qst`     | Canadian QST Number (Québec)                                                                            |
	// | Cape Verde             | `cv_nif`     | Cape Verde Tax Identification Number (Número de Identificação Fiscal)                                   |
	// | Chile                  | `cl_tin`     | Chilean TIN                                                                                             |
	// | China                  | `cn_tin`     | Chinese Tax ID                                                                                          |
	// | Colombia               | `co_nit`     | Colombian NIT Number                                                                                    |
	// | Congo-Kinshasa         | `cd_nif`     | Congo (DR) Tax Identification Number (Número de Identificação Fiscal)                                   |
	// | Costa Rica             | `cr_tin`     | Costa Rican Tax ID                                                                                      |
	// | Croatia                | `eu_vat`     | European VAT Number                                                                                     |
	// | Croatia                | `hr_oib`     | Croatian Personal Identification Number (OIB)                                                           |
	// | Cyprus                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Czech Republic         | `eu_vat`     | European VAT Number                                                                                     |
	// | Denmark                | `eu_vat`     | European VAT Number                                                                                     |
	// | Dominican Republic     | `do_rcn`     | Dominican RCN Number                                                                                    |
	// | Ecuador                | `ec_ruc`     | Ecuadorian RUC Number                                                                                   |
	// | Egypt                  | `eg_tin`     | Egyptian Tax Identification Number                                                                      |
	// | El Salvador            | `sv_nit`     | El Salvadorian NIT Number                                                                               |
	// | Estonia                | `eu_vat`     | European VAT Number                                                                                     |
	// | Ethiopia               | `et_tin`     | Ethiopia Tax Identification Number                                                                      |
	// | European Union         | `eu_oss_vat` | European One Stop Shop VAT Number for non-Union scheme                                                  |
	// | Faroe Islands          | `fo_vat`     | Faroe Islands VAT Number                                                                                |
	// | Finland                | `eu_vat`     | European VAT Number                                                                                     |
	// | France                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Georgia                | `ge_vat`     | Georgian VAT                                                                                            |
	// | Germany                | `de_stn`     | German Tax Number (Steuernummer)                                                                        |
	// | Germany                | `eu_vat`     | European VAT Number                                                                                     |
	// | Gibraltar              | `gi_tin`     | Gibraltar Tax Identification Number                                                                     |
	// | Greece                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Guinea                 | `gn_nif`     | Guinea Tax Identification Number (Número de Identificação Fiscal)                                       |
	// | Hong Kong              | `hk_br`      | Hong Kong BR Number                                                                                     |
	// | Hungary                | `eu_vat`     | European VAT Number                                                                                     |
	// | Hungary                | `hu_tin`     | Hungary Tax Number (adószám)                                                                            |
	// | Iceland                | `is_vat`     | Icelandic VAT                                                                                           |
	// | India                  | `in_gst`     | Indian GST Number                                                                                       |
	// | Indonesia              | `id_npwp`    | Indonesian NPWP Number                                                                                  |
	// | Ireland                | `eu_vat`     | European VAT Number                                                                                     |
	// | Israel                 | `il_vat`     | Israel VAT                                                                                              |
	// | Italy                  | `eu_vat`     | European VAT Number                                                                                     |
	// | Italy                  | `it_cf`      | Italian Codice Fiscale Number                                                                           |
	// | Japan                  | `jp_cn`      | Japanese Corporate Number (_Hōjin Bangō_)                                                               |
	// | Japan                  | `jp_rn`      | Japanese Registered Foreign Businesses' Registration Number (_Tōroku Kokugai Jigyōsha no Tōroku Bangō_) |
	// | Japan                  | `jp_trn`     | Japanese Tax Registration Number (_Tōroku Bangō_)                                                       |
	// | Kazakhstan             | `kz_bin`     | Kazakhstani Business Identification Number                                                              |
	// | Kenya                  | `ke_pin`     | Kenya Revenue Authority Personal Identification Number                                                  |
	// | Kyrgyzstan             | `kg_tin`     | Kyrgyzstan Tax Identification Number                                                                    |
	// | Laos                   | `la_tin`     | Laos Tax Identification Number                                                                          |
	// | Latvia                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Liechtenstein          | `li_uid`     | Liechtensteinian UID Number                                                                             |
	// | Liechtenstein          | `li_vat`     | Liechtenstein VAT Number                                                                                |
	// | Lithuania              | `eu_vat`     | European VAT Number                                                                                     |
	// | Luxembourg             | `eu_vat`     | European VAT Number                                                                                     |
	// | Malaysia               | `my_frp`     | Malaysian FRP Number                                                                                    |
	// | Malaysia               | `my_itn`     | Malaysian ITN                                                                                           |
	// | Malaysia               | `my_sst`     | Malaysian SST Number                                                                                    |
	// | Malta                  | `eu_vat`     | European VAT Number                                                                                     |
	// | Mauritania             | `mr_nif`     | Mauritania Tax Identification Number (Número de Identificação Fiscal)                                   |
	// | Mexico                 | `mx_rfc`     | Mexican RFC Number                                                                                      |
	// | Moldova                | `md_vat`     | Moldova VAT Number                                                                                      |
	// | Montenegro             | `me_pib`     | Montenegro PIB Number                                                                                   |
	// | Morocco                | `ma_vat`     | Morocco VAT Number                                                                                      |
	// | Nepal                  | `np_pan`     | Nepal PAN Number                                                                                        |
	// | Netherlands            | `eu_vat`     | European VAT Number                                                                                     |
	// | New Zealand            | `nz_gst`     | New Zealand GST Number                                                                                  |
	// | Nigeria                | `ng_tin`     | Nigerian Tax Identification Number                                                                      |
	// | North Macedonia        | `mk_vat`     | North Macedonia VAT Number                                                                              |
	// | Northern Ireland       | `eu_vat`     | Northern Ireland VAT Number                                                                             |
	// | Norway                 | `no_vat`     | Norwegian VAT Number                                                                                    |
	// | Norway                 | `no_voec`    | Norwegian VAT on e-commerce Number                                                                      |
	// | Oman                   | `om_vat`     | Omani VAT Number                                                                                        |
	// | Paraguay               | `py_ruc`     | Paraguayan RUC Number                                                                                   |
	// | Peru                   | `pe_ruc`     | Peruvian RUC Number                                                                                     |
	// | Philippines            | `ph_tin`     | Philippines Tax Identification Number                                                                   |
	// | Poland                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Poland                 | `pl_nip`     | Polish Tax ID Number                                                                                    |
	// | Portugal               | `eu_vat`     | European VAT Number                                                                                     |
	// | Romania                | `eu_vat`     | European VAT Number                                                                                     |
	// | Romania                | `ro_tin`     | Romanian Tax ID Number                                                                                  |
	// | Russia                 | `ru_inn`     | Russian INN                                                                                             |
	// | Russia                 | `ru_kpp`     | Russian KPP                                                                                             |
	// | Saudi Arabia           | `sa_vat`     | Saudi Arabia VAT                                                                                        |
	// | Senegal                | `sn_ninea`   | Senegal NINEA Number                                                                                    |
	// | Serbia                 | `rs_pib`     | Serbian PIB Number                                                                                      |
	// | Singapore              | `sg_gst`     | Singaporean GST                                                                                         |
	// | Singapore              | `sg_uen`     | Singaporean UEN                                                                                         |
	// | Slovakia               | `eu_vat`     | European VAT Number                                                                                     |
	// | Slovenia               | `eu_vat`     | European VAT Number                                                                                     |
	// | Slovenia               | `si_tin`     | Slovenia Tax Number (davčna številka)                                                                   |
	// | South Africa           | `za_vat`     | South African VAT Number                                                                                |
	// | South Korea            | `kr_brn`     | Korean BRN                                                                                              |
	// | Spain                  | `es_cif`     | Spanish NIF Number (previously Spanish CIF Number)                                                      |
	// | Spain                  | `eu_vat`     | European VAT Number                                                                                     |
	// | Sri Lanka              | `lk_vat`     | Sri Lanka VAT Number                                                                                    |
	// | Suriname               | `sr_fin`     | Suriname FIN Number                                                                                     |
	// | Sweden                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Switzerland            | `ch_uid`     | Switzerland UID Number                                                                                  |
	// | Switzerland            | `ch_vat`     | Switzerland VAT Number                                                                                  |
	// | Taiwan                 | `tw_vat`     | Taiwanese VAT                                                                                           |
	// | Tajikistan             | `tj_tin`     | Tajikistan Tax Identification Number                                                                    |
	// | Tanzania               | `tz_vat`     | Tanzania VAT Number                                                                                     |
	// | Thailand               | `th_vat`     | Thai VAT                                                                                                |
	// | Turkey                 | `tr_tin`     | Turkish Tax Identification Number                                                                       |
	// | Uganda                 | `ug_tin`     | Uganda Tax Identification Number                                                                        |
	// | Ukraine                | `ua_vat`     | Ukrainian VAT                                                                                           |
	// | United Arab Emirates   | `ae_trn`     | United Arab Emirates TRN                                                                                |
	// | United Kingdom         | `gb_vat`     | United Kingdom VAT Number                                                                               |
	// | United States          | `us_ein`     | United States EIN                                                                                       |
	// | Uruguay                | `uy_ruc`     | Uruguayan RUC Number                                                                                    |
	// | Uzbekistan             | `uz_tin`     | Uzbekistan TIN Number                                                                                   |
	// | Uzbekistan             | `uz_vat`     | Uzbekistan VAT Number                                                                                   |
	// | Venezuela              | `ve_rif`     | Venezuelan RIF Number                                                                                   |
	// | Vietnam                | `vn_tin`     | Vietnamese Tax ID Number                                                                                |
	// | Zambia                 | `zm_tin`     | Zambia Tax Identification Number                                                                        |
	// | Zimbabwe               | `zw_tin`     | Zimbabwe Tax Identification Number                                                                      |
	CustomerTaxID shared.CustomerTaxID `json:"customer_tax_id" api:"required,nullable"`
	// Every customer tax ID on the invoice. `customer_tax_id` is the first of these by
	// code.
	CustomerTaxIDs []shared.CustomerTaxID `json:"customer_tax_ids" api:"required"`
	// When the invoice payment is due. The due date is null if the invoice is not yet
	// finalized.
	DueDate time.Time `json:"due_date" api:"required,nullable" format:"date-time"`
	// If the invoice has a status of `draft`, this will be the time that the invoice
	// will be eligible to be issued, otherwise it will be `null`. If `auto-issue` is
	// true, the invoice will automatically begin issuing at this time.
	EligibleToIssueAt time.Time `json:"eligible_to_issue_at" api:"required,nullable" format:"date-time"`
	// A URL for the customer-facing invoice portal. This URL expires 60 days after the
	// link is generated, or 30 days after the invoice's due date — whichever is later.
	HostedInvoiceURL string `json:"hosted_invoice_url" api:"required,nullable"`
	// The scheduled date of the invoice
	InvoiceDate time.Time `json:"invoice_date" api:"required" format:"date-time"`
	// Automatically generated invoice number to help track and reconcile invoices.
	// Invoice numbers have a prefix such as `RFOBWG`. These can be sequential per
	// account or customer.
	InvoiceNumber string `json:"invoice_number" api:"required"`
	// The link to download the PDF representation of the `Invoice`.
	InvoicePdf    string                                   `json:"invoice_pdf" api:"required,nullable"`
	InvoiceSource InvoiceIssueSummaryResponseInvoiceSource `json:"invoice_source" api:"required"`
	// If the invoice failed to issue, this will be the last time it failed to issue
	// (even if it is now in a different state.)
	IssueFailedAt time.Time `json:"issue_failed_at" api:"required,nullable" format:"date-time"`
	// If the invoice has been issued, this will be the time it transitioned to
	// `issued` (even if it is now in a different state.)
	IssuedAt time.Time `json:"issued_at" api:"required,nullable" format:"date-time"`
	// Free-form text which is available on the invoice PDF and the Orb invoice portal.
	Memo string `json:"memo" api:"required,nullable"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata map[string]string `json:"metadata" api:"required"`
	// If the invoice has a status of `paid`, this gives a timestamp when the invoice
	// was paid.
	PaidAt time.Time `json:"paid_at" api:"required,nullable" format:"date-time"`
	// A list of payment attempts associated with the invoice
	PaymentAttempts []InvoiceIssueSummaryResponsePaymentAttempt `json:"payment_attempts" api:"required"`
	// If payment was attempted on this invoice but failed, this will be the time of
	// the most recent attempt.
	PaymentFailedAt time.Time `json:"payment_failed_at" api:"required,nullable" format:"date-time"`
	// When payment for this invoice was received. For an invoice manually marked as
	// paid, this is the `payment_received_date` that was supplied. For an invoice paid
	// through a payment provider, this is the settlement time reported by that
	// provider. It is `null` for an invoice that became `paid` without a payment, such
	// as a $0 invoice or one fully covered by credit notes. By contrast, `paid_at` is
	// when the invoice reached the `paid` status in Orb.
	PaymentReceivedAt time.Time `json:"payment_received_at" api:"required,nullable" format:"date-time"`
	// If payment was attempted on this invoice, this will be the start time of the
	// most recent attempt. This field is especially useful for delayed-notification
	// payment mechanisms (like bank transfers), where payment can take 3 days or more.
	PaymentStartedAt time.Time `json:"payment_started_at" api:"required,nullable" format:"date-time"`
	// If the invoice is in draft, this timestamp will reflect when the invoice is
	// scheduled to be issued.
	ScheduledIssueAt time.Time `json:"scheduled_issue_at" api:"required,nullable" format:"date-time"`
	// The latest `end_date` of the invoice's line items, including any line items
	// hidden because they have zero quantity. This is `null` when the invoice has no
	// line items.
	ServicePeriodEnd time.Time `json:"service_period_end" api:"required,nullable" format:"date-time"`
	// The earliest `start_date` of the invoice's line items, including any line items
	// hidden because they have zero quantity. This is `null` when the invoice has no
	// line items.
	ServicePeriodStart time.Time                         `json:"service_period_start" api:"required,nullable" format:"date-time"`
	ShippingAddress    shared.Address                    `json:"shipping_address" api:"required,nullable"`
	Status             InvoiceIssueSummaryResponseStatus `json:"status" api:"required"`
	Subscription       shared.SubscriptionMinified       `json:"subscription" api:"required,nullable"`
	// If the invoice failed to sync, this will be the last time an external invoicing
	// provider sync was attempted. This field will always be `null` for invoices using
	// Orb Invoicing.
	SyncFailedAt time.Time `json:"sync_failed_at" api:"required,nullable" format:"date-time"`
	// The total after any minimums and discounts have been applied.
	Total string `json:"total" api:"required"`
	// If the invoice has a status of `void`, this gives a timestamp when the invoice
	// was voided.
	VoidedAt time.Time `json:"voided_at" api:"required,nullable" format:"date-time"`
	// This is true if the invoice will be automatically issued in the future, and
	// false otherwise.
	WillAutoIssue bool `json:"will_auto_issue" api:"required"`
	// The date tax is calculated as of, when it differs from the invoice date. `null`
	// means the invoice date.
	TaxDate time.Time                       `json:"tax_date" api:"nullable" format:"date"`
	JSON    invoiceIssueSummaryResponseJSON `json:"-"`
}

// invoiceIssueSummaryResponseJSON contains the JSON metadata for the struct
// [InvoiceIssueSummaryResponse]
type invoiceIssueSummaryResponseJSON struct {
	ID                          apijson.Field
	AmountDue                   apijson.Field
	AutoCollection              apijson.Field
	BillingAddress              apijson.Field
	BillingEntityID             apijson.Field
	CreatedAt                   apijson.Field
	CreditNotes                 apijson.Field
	Currency                    apijson.Field
	Customer                    apijson.Field
	CustomerBalanceTransactions apijson.Field
	CustomerTaxID               apijson.Field
	CustomerTaxIDs              apijson.Field
	DueDate                     apijson.Field
	EligibleToIssueAt           apijson.Field
	HostedInvoiceURL            apijson.Field
	InvoiceDate                 apijson.Field
	InvoiceNumber               apijson.Field
	InvoicePdf                  apijson.Field
	InvoiceSource               apijson.Field
	IssueFailedAt               apijson.Field
	IssuedAt                    apijson.Field
	Memo                        apijson.Field
	Metadata                    apijson.Field
	PaidAt                      apijson.Field
	PaymentAttempts             apijson.Field
	PaymentFailedAt             apijson.Field
	PaymentReceivedAt           apijson.Field
	PaymentStartedAt            apijson.Field
	ScheduledIssueAt            apijson.Field
	ServicePeriodEnd            apijson.Field
	ServicePeriodStart          apijson.Field
	ShippingAddress             apijson.Field
	Status                      apijson.Field
	Subscription                apijson.Field
	SyncFailedAt                apijson.Field
	Total                       apijson.Field
	VoidedAt                    apijson.Field
	WillAutoIssue               apijson.Field
	TaxDate                     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *InvoiceIssueSummaryResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceIssueSummaryResponseJSON) RawJSON() string {
	return r.raw
}

type InvoiceIssueSummaryResponseAutoCollection struct {
	// True only if auto-collection is enabled for this invoice.
	Enabled bool `json:"enabled" api:"required,nullable"`
	// If the invoice is scheduled for auto-collection, this field will reflect when
	// the next attempt will occur. If dunning has been exhausted, or auto-collection
	// is not enabled for this invoice, this field will be `null`.
	NextAttemptAt time.Time `json:"next_attempt_at" api:"required,nullable" format:"date-time"`
	// Number of auto-collection payment attempts.
	NumAttempts int64 `json:"num_attempts" api:"required,nullable"`
	// If Orb has ever attempted payment auto-collection for this invoice, this field
	// will reflect when that attempt occurred. In conjunction with `next_attempt_at`,
	// this can be used to tell whether the invoice is currently in dunning (that is,
	// `previously_attempted_at` is non-null, and `next_attempt_at` is non-null), or if
	// dunning has been exhausted (`previously_attempted_at` is non-null, but
	// `next_attempt_at` is null).
	PreviouslyAttemptedAt time.Time                                     `json:"previously_attempted_at" api:"required,nullable" format:"date-time"`
	JSON                  invoiceIssueSummaryResponseAutoCollectionJSON `json:"-"`
}

// invoiceIssueSummaryResponseAutoCollectionJSON contains the JSON metadata for the
// struct [InvoiceIssueSummaryResponseAutoCollection]
type invoiceIssueSummaryResponseAutoCollectionJSON struct {
	Enabled               apijson.Field
	NextAttemptAt         apijson.Field
	NumAttempts           apijson.Field
	PreviouslyAttemptedAt apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *InvoiceIssueSummaryResponseAutoCollection) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceIssueSummaryResponseAutoCollectionJSON) RawJSON() string {
	return r.raw
}

type InvoiceIssueSummaryResponseCreditNote struct {
	ID               string `json:"id" api:"required"`
	CreditNoteNumber string `json:"credit_note_number" api:"required"`
	// An optional memo supplied on the credit note.
	Memo   string `json:"memo" api:"required,nullable"`
	Reason string `json:"reason" api:"required"`
	Total  string `json:"total" api:"required"`
	Type   string `json:"type" api:"required"`
	// If the credit note has a status of `void`, this gives a timestamp when the
	// credit note was voided.
	VoidedAt time.Time                                 `json:"voided_at" api:"required,nullable" format:"date-time"`
	JSON     invoiceIssueSummaryResponseCreditNoteJSON `json:"-"`
}

// invoiceIssueSummaryResponseCreditNoteJSON contains the JSON metadata for the
// struct [InvoiceIssueSummaryResponseCreditNote]
type invoiceIssueSummaryResponseCreditNoteJSON struct {
	ID               apijson.Field
	CreditNoteNumber apijson.Field
	Memo             apijson.Field
	Reason           apijson.Field
	Total            apijson.Field
	Type             apijson.Field
	VoidedAt         apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *InvoiceIssueSummaryResponseCreditNote) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceIssueSummaryResponseCreditNoteJSON) RawJSON() string {
	return r.raw
}

type InvoiceIssueSummaryResponseCustomerBalanceTransaction struct {
	// A unique id for this transaction.
	ID     string                                                       `json:"id" api:"required"`
	Action InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction `json:"action" api:"required"`
	// The value of the amount changed in the transaction.
	Amount string `json:"amount" api:"required"`
	// The creation time of this transaction.
	CreatedAt  time.Time             `json:"created_at" api:"required" format:"date-time"`
	CreditNote shared.CreditNoteTiny `json:"credit_note" api:"required,nullable"`
	// An optional description provided for manual customer balance adjustments.
	Description string `json:"description" api:"required,nullable"`
	// The new value of the customer's balance prior to the transaction, in the
	// customer's currency.
	EndingBalance string             `json:"ending_balance" api:"required"`
	Invoice       shared.InvoiceTiny `json:"invoice" api:"required,nullable"`
	// The original value of the customer's balance prior to the transaction, in the
	// customer's currency.
	StartingBalance string                                                     `json:"starting_balance" api:"required"`
	Type            InvoiceIssueSummaryResponseCustomerBalanceTransactionsType `json:"type" api:"required"`
	JSON            invoiceIssueSummaryResponseCustomerBalanceTransactionJSON  `json:"-"`
}

// invoiceIssueSummaryResponseCustomerBalanceTransactionJSON contains the JSON
// metadata for the struct [InvoiceIssueSummaryResponseCustomerBalanceTransaction]
type invoiceIssueSummaryResponseCustomerBalanceTransactionJSON struct {
	ID              apijson.Field
	Action          apijson.Field
	Amount          apijson.Field
	CreatedAt       apijson.Field
	CreditNote      apijson.Field
	Description     apijson.Field
	EndingBalance   apijson.Field
	Invoice         apijson.Field
	StartingBalance apijson.Field
	Type            apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *InvoiceIssueSummaryResponseCustomerBalanceTransaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceIssueSummaryResponseCustomerBalanceTransactionJSON) RawJSON() string {
	return r.raw
}

type InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction string

const (
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionAppliedToInvoice      InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "applied_to_invoice"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionManualAdjustment      InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "manual_adjustment"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionProratedRefund        InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "prorated_refund"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionRevertProratedRefund  InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "revert_prorated_refund"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionReturnFromVoiding     InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "return_from_voiding"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionCreditNoteApplied     InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "credit_note_applied"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionCreditNoteVoided      InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "credit_note_voided"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionOverpaymentRefund     InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "overpayment_refund"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionExternalPayment       InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "external_payment"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionSmallInvoiceCarryover InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "small_invoice_carryover"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionPrepaidCommitCancel   InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction = "prepaid_commit_cancel"
)

func (r InvoiceIssueSummaryResponseCustomerBalanceTransactionsAction) IsKnown() bool {
	switch r {
	case InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionAppliedToInvoice, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionManualAdjustment, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionProratedRefund, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionRevertProratedRefund, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionReturnFromVoiding, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionCreditNoteApplied, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionCreditNoteVoided, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionOverpaymentRefund, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionExternalPayment, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionSmallInvoiceCarryover, InvoiceIssueSummaryResponseCustomerBalanceTransactionsActionPrepaidCommitCancel:
		return true
	}
	return false
}

type InvoiceIssueSummaryResponseCustomerBalanceTransactionsType string

const (
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsTypeIncrement InvoiceIssueSummaryResponseCustomerBalanceTransactionsType = "increment"
	InvoiceIssueSummaryResponseCustomerBalanceTransactionsTypeDecrement InvoiceIssueSummaryResponseCustomerBalanceTransactionsType = "decrement"
)

func (r InvoiceIssueSummaryResponseCustomerBalanceTransactionsType) IsKnown() bool {
	switch r {
	case InvoiceIssueSummaryResponseCustomerBalanceTransactionsTypeIncrement, InvoiceIssueSummaryResponseCustomerBalanceTransactionsTypeDecrement:
		return true
	}
	return false
}

type InvoiceIssueSummaryResponseInvoiceSource string

const (
	InvoiceIssueSummaryResponseInvoiceSourceSubscription InvoiceIssueSummaryResponseInvoiceSource = "subscription"
	InvoiceIssueSummaryResponseInvoiceSourcePartial      InvoiceIssueSummaryResponseInvoiceSource = "partial"
	InvoiceIssueSummaryResponseInvoiceSourceOneOff       InvoiceIssueSummaryResponseInvoiceSource = "one_off"
)

func (r InvoiceIssueSummaryResponseInvoiceSource) IsKnown() bool {
	switch r {
	case InvoiceIssueSummaryResponseInvoiceSourceSubscription, InvoiceIssueSummaryResponseInvoiceSourcePartial, InvoiceIssueSummaryResponseInvoiceSourceOneOff:
		return true
	}
	return false
}

type InvoiceIssueSummaryResponsePaymentAttempt struct {
	// The ID of the payment attempt.
	ID string `json:"id" api:"required"`
	// The amount of the payment attempt.
	Amount string `json:"amount" api:"required"`
	// The time at which the payment attempt was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The payment provider that attempted to collect the payment.
	PaymentProvider InvoiceIssueSummaryResponsePaymentAttemptsPaymentProvider `json:"payment_provider" api:"required,nullable"`
	// The ID of the payment attempt in the payment provider.
	PaymentProviderID string `json:"payment_provider_id" api:"required,nullable"`
	// URL to the downloadable PDF version of the receipt. This field will be `null`
	// for payment attempts that did not succeed.
	ReceiptPdf string `json:"receipt_pdf" api:"required,nullable"`
	// Whether the payment attempt succeeded.
	Succeeded bool                                          `json:"succeeded" api:"required"`
	JSON      invoiceIssueSummaryResponsePaymentAttemptJSON `json:"-"`
}

// invoiceIssueSummaryResponsePaymentAttemptJSON contains the JSON metadata for the
// struct [InvoiceIssueSummaryResponsePaymentAttempt]
type invoiceIssueSummaryResponsePaymentAttemptJSON struct {
	ID                apijson.Field
	Amount            apijson.Field
	CreatedAt         apijson.Field
	PaymentProvider   apijson.Field
	PaymentProviderID apijson.Field
	ReceiptPdf        apijson.Field
	Succeeded         apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *InvoiceIssueSummaryResponsePaymentAttempt) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceIssueSummaryResponsePaymentAttemptJSON) RawJSON() string {
	return r.raw
}

// The payment provider that attempted to collect the payment.
type InvoiceIssueSummaryResponsePaymentAttemptsPaymentProvider string

const (
	InvoiceIssueSummaryResponsePaymentAttemptsPaymentProviderStripe InvoiceIssueSummaryResponsePaymentAttemptsPaymentProvider = "stripe"
	InvoiceIssueSummaryResponsePaymentAttemptsPaymentProviderAdyen  InvoiceIssueSummaryResponsePaymentAttemptsPaymentProvider = "adyen"
)

func (r InvoiceIssueSummaryResponsePaymentAttemptsPaymentProvider) IsKnown() bool {
	switch r {
	case InvoiceIssueSummaryResponsePaymentAttemptsPaymentProviderStripe, InvoiceIssueSummaryResponsePaymentAttemptsPaymentProviderAdyen:
		return true
	}
	return false
}

type InvoiceIssueSummaryResponseStatus string

const (
	InvoiceIssueSummaryResponseStatusIssued InvoiceIssueSummaryResponseStatus = "issued"
	InvoiceIssueSummaryResponseStatusPaid   InvoiceIssueSummaryResponseStatus = "paid"
	InvoiceIssueSummaryResponseStatusSynced InvoiceIssueSummaryResponseStatus = "synced"
	InvoiceIssueSummaryResponseStatusVoid   InvoiceIssueSummaryResponseStatus = "void"
	InvoiceIssueSummaryResponseStatusDraft  InvoiceIssueSummaryResponseStatus = "draft"
)

func (r InvoiceIssueSummaryResponseStatus) IsKnown() bool {
	switch r {
	case InvoiceIssueSummaryResponseStatusIssued, InvoiceIssueSummaryResponseStatusPaid, InvoiceIssueSummaryResponseStatusSynced, InvoiceIssueSummaryResponseStatusVoid, InvoiceIssueSummaryResponseStatusDraft:
		return true
	}
	return false
}

// An invoice without its line items, subtotal, discounts, minimums or maximums.
// Fetch the invoice for those.
type InvoiceListSummaryResponse struct {
	ID string `json:"id" api:"required"`
	// This is the final amount required to be charged to the customer and reflects the
	// application of the customer balance to the `total` of the invoice.
	AmountDue      string                                   `json:"amount_due" api:"required"`
	AutoCollection InvoiceListSummaryResponseAutoCollection `json:"auto_collection" api:"required"`
	BillingAddress shared.Address                           `json:"billing_address" api:"required,nullable"`
	// The id of the billing entity that issues this invoice.
	BillingEntityID string `json:"billing_entity_id" api:"required,nullable"`
	// The creation time of the resource in Orb.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// A list of credit notes associated with the invoice
	CreditNotes []InvoiceListSummaryResponseCreditNote `json:"credit_notes" api:"required"`
	// An ISO 4217 currency string or `credits`
	Currency                    string                                                 `json:"currency" api:"required"`
	Customer                    shared.CustomerMinified                                `json:"customer" api:"required"`
	CustomerBalanceTransactions []InvoiceListSummaryResponseCustomerBalanceTransaction `json:"customer_balance_transactions" api:"required"`
	// Tax IDs are commonly required to be displayed on customer invoices, which are
	// added to the headers of invoices.
	//
	// ### Supported Tax ID Countries and Types
	//
	// | Country                | Type         | Description                                                                                             |
	// | ---------------------- | ------------ | ------------------------------------------------------------------------------------------------------- |
	// | Albania                | `al_tin`     | Albania Tax Identification Number                                                                       |
	// | Andorra                | `ad_nrt`     | Andorran NRT Number                                                                                     |
	// | Angola                 | `ao_tin`     | Angola Tax Identification Number                                                                        |
	// | Argentina              | `ar_cuit`    | Argentinian Tax ID Number                                                                               |
	// | Armenia                | `am_tin`     | Armenia Tax Identification Number                                                                       |
	// | Aruba                  | `aw_tin`     | Aruba Tax Identification Number                                                                         |
	// | Australia              | `au_abn`     | Australian Business Number (AU ABN)                                                                     |
	// | Australia              | `au_arn`     | Australian Taxation Office Reference Number                                                             |
	// | Austria                | `eu_vat`     | European VAT Number                                                                                     |
	// | Azerbaijan             | `az_tin`     | Azerbaijan Tax Identification Number                                                                    |
	// | Bahamas                | `bs_tin`     | Bahamas Tax Identification Number                                                                       |
	// | Bahrain                | `bh_vat`     | Bahraini VAT Number                                                                                     |
	// | Bangladesh             | `bd_bin`     | Bangladesh Business Identification Number                                                               |
	// | Barbados               | `bb_tin`     | Barbados Tax Identification Number                                                                      |
	// | Belarus                | `by_tin`     | Belarus TIN Number                                                                                      |
	// | Belgium                | `eu_vat`     | European VAT Number                                                                                     |
	// | Benin                  | `bj_ifu`     | Benin Tax Identification Number (Identifiant Fiscal Unique)                                             |
	// | Bolivia                | `bo_tin`     | Bolivian Tax ID                                                                                         |
	// | Bosnia and Herzegovina | `ba_tin`     | Bosnia and Herzegovina Tax Identification Number                                                        |
	// | Brazil                 | `br_cnpj`    | Brazilian CNPJ Number                                                                                   |
	// | Brazil                 | `br_cpf`     | Brazilian CPF Number                                                                                    |
	// | Bulgaria               | `bg_uic`     | Bulgaria Unified Identification Code                                                                    |
	// | Bulgaria               | `eu_vat`     | European VAT Number                                                                                     |
	// | Burkina Faso           | `bf_ifu`     | Burkina Faso Tax Identification Number (Numéro d'Identifiant Fiscal Unique)                             |
	// | Cambodia               | `kh_tin`     | Cambodia Tax Identification Number                                                                      |
	// | Cameroon               | `cm_niu`     | Cameroon Tax Identification Number (Numéro d'Identifiant fiscal Unique)                                 |
	// | Canada                 | `ca_bn`      | Canadian BN                                                                                             |
	// | Canada                 | `ca_gst_hst` | Canadian GST/HST Number                                                                                 |
	// | Canada                 | `ca_pst_bc`  | Canadian PST Number (British Columbia)                                                                  |
	// | Canada                 | `ca_pst_mb`  | Canadian PST Number (Manitoba)                                                                          |
	// | Canada                 | `ca_pst_sk`  | Canadian PST Number (Saskatchewan)                                                                      |
	// | Canada                 | `ca_qst`     | Canadian QST Number (Québec)                                                                            |
	// | Cape Verde             | `cv_nif`     | Cape Verde Tax Identification Number (Número de Identificação Fiscal)                                   |
	// | Chile                  | `cl_tin`     | Chilean TIN                                                                                             |
	// | China                  | `cn_tin`     | Chinese Tax ID                                                                                          |
	// | Colombia               | `co_nit`     | Colombian NIT Number                                                                                    |
	// | Congo-Kinshasa         | `cd_nif`     | Congo (DR) Tax Identification Number (Número de Identificação Fiscal)                                   |
	// | Costa Rica             | `cr_tin`     | Costa Rican Tax ID                                                                                      |
	// | Croatia                | `eu_vat`     | European VAT Number                                                                                     |
	// | Croatia                | `hr_oib`     | Croatian Personal Identification Number (OIB)                                                           |
	// | Cyprus                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Czech Republic         | `eu_vat`     | European VAT Number                                                                                     |
	// | Denmark                | `eu_vat`     | European VAT Number                                                                                     |
	// | Dominican Republic     | `do_rcn`     | Dominican RCN Number                                                                                    |
	// | Ecuador                | `ec_ruc`     | Ecuadorian RUC Number                                                                                   |
	// | Egypt                  | `eg_tin`     | Egyptian Tax Identification Number                                                                      |
	// | El Salvador            | `sv_nit`     | El Salvadorian NIT Number                                                                               |
	// | Estonia                | `eu_vat`     | European VAT Number                                                                                     |
	// | Ethiopia               | `et_tin`     | Ethiopia Tax Identification Number                                                                      |
	// | European Union         | `eu_oss_vat` | European One Stop Shop VAT Number for non-Union scheme                                                  |
	// | Faroe Islands          | `fo_vat`     | Faroe Islands VAT Number                                                                                |
	// | Finland                | `eu_vat`     | European VAT Number                                                                                     |
	// | France                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Georgia                | `ge_vat`     | Georgian VAT                                                                                            |
	// | Germany                | `de_stn`     | German Tax Number (Steuernummer)                                                                        |
	// | Germany                | `eu_vat`     | European VAT Number                                                                                     |
	// | Gibraltar              | `gi_tin`     | Gibraltar Tax Identification Number                                                                     |
	// | Greece                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Guinea                 | `gn_nif`     | Guinea Tax Identification Number (Número de Identificação Fiscal)                                       |
	// | Hong Kong              | `hk_br`      | Hong Kong BR Number                                                                                     |
	// | Hungary                | `eu_vat`     | European VAT Number                                                                                     |
	// | Hungary                | `hu_tin`     | Hungary Tax Number (adószám)                                                                            |
	// | Iceland                | `is_vat`     | Icelandic VAT                                                                                           |
	// | India                  | `in_gst`     | Indian GST Number                                                                                       |
	// | Indonesia              | `id_npwp`    | Indonesian NPWP Number                                                                                  |
	// | Ireland                | `eu_vat`     | European VAT Number                                                                                     |
	// | Israel                 | `il_vat`     | Israel VAT                                                                                              |
	// | Italy                  | `eu_vat`     | European VAT Number                                                                                     |
	// | Italy                  | `it_cf`      | Italian Codice Fiscale Number                                                                           |
	// | Japan                  | `jp_cn`      | Japanese Corporate Number (_Hōjin Bangō_)                                                               |
	// | Japan                  | `jp_rn`      | Japanese Registered Foreign Businesses' Registration Number (_Tōroku Kokugai Jigyōsha no Tōroku Bangō_) |
	// | Japan                  | `jp_trn`     | Japanese Tax Registration Number (_Tōroku Bangō_)                                                       |
	// | Kazakhstan             | `kz_bin`     | Kazakhstani Business Identification Number                                                              |
	// | Kenya                  | `ke_pin`     | Kenya Revenue Authority Personal Identification Number                                                  |
	// | Kyrgyzstan             | `kg_tin`     | Kyrgyzstan Tax Identification Number                                                                    |
	// | Laos                   | `la_tin`     | Laos Tax Identification Number                                                                          |
	// | Latvia                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Liechtenstein          | `li_uid`     | Liechtensteinian UID Number                                                                             |
	// | Liechtenstein          | `li_vat`     | Liechtenstein VAT Number                                                                                |
	// | Lithuania              | `eu_vat`     | European VAT Number                                                                                     |
	// | Luxembourg             | `eu_vat`     | European VAT Number                                                                                     |
	// | Malaysia               | `my_frp`     | Malaysian FRP Number                                                                                    |
	// | Malaysia               | `my_itn`     | Malaysian ITN                                                                                           |
	// | Malaysia               | `my_sst`     | Malaysian SST Number                                                                                    |
	// | Malta                  | `eu_vat`     | European VAT Number                                                                                     |
	// | Mauritania             | `mr_nif`     | Mauritania Tax Identification Number (Número de Identificação Fiscal)                                   |
	// | Mexico                 | `mx_rfc`     | Mexican RFC Number                                                                                      |
	// | Moldova                | `md_vat`     | Moldova VAT Number                                                                                      |
	// | Montenegro             | `me_pib`     | Montenegro PIB Number                                                                                   |
	// | Morocco                | `ma_vat`     | Morocco VAT Number                                                                                      |
	// | Nepal                  | `np_pan`     | Nepal PAN Number                                                                                        |
	// | Netherlands            | `eu_vat`     | European VAT Number                                                                                     |
	// | New Zealand            | `nz_gst`     | New Zealand GST Number                                                                                  |
	// | Nigeria                | `ng_tin`     | Nigerian Tax Identification Number                                                                      |
	// | North Macedonia        | `mk_vat`     | North Macedonia VAT Number                                                                              |
	// | Northern Ireland       | `eu_vat`     | Northern Ireland VAT Number                                                                             |
	// | Norway                 | `no_vat`     | Norwegian VAT Number                                                                                    |
	// | Norway                 | `no_voec`    | Norwegian VAT on e-commerce Number                                                                      |
	// | Oman                   | `om_vat`     | Omani VAT Number                                                                                        |
	// | Paraguay               | `py_ruc`     | Paraguayan RUC Number                                                                                   |
	// | Peru                   | `pe_ruc`     | Peruvian RUC Number                                                                                     |
	// | Philippines            | `ph_tin`     | Philippines Tax Identification Number                                                                   |
	// | Poland                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Poland                 | `pl_nip`     | Polish Tax ID Number                                                                                    |
	// | Portugal               | `eu_vat`     | European VAT Number                                                                                     |
	// | Romania                | `eu_vat`     | European VAT Number                                                                                     |
	// | Romania                | `ro_tin`     | Romanian Tax ID Number                                                                                  |
	// | Russia                 | `ru_inn`     | Russian INN                                                                                             |
	// | Russia                 | `ru_kpp`     | Russian KPP                                                                                             |
	// | Saudi Arabia           | `sa_vat`     | Saudi Arabia VAT                                                                                        |
	// | Senegal                | `sn_ninea`   | Senegal NINEA Number                                                                                    |
	// | Serbia                 | `rs_pib`     | Serbian PIB Number                                                                                      |
	// | Singapore              | `sg_gst`     | Singaporean GST                                                                                         |
	// | Singapore              | `sg_uen`     | Singaporean UEN                                                                                         |
	// | Slovakia               | `eu_vat`     | European VAT Number                                                                                     |
	// | Slovenia               | `eu_vat`     | European VAT Number                                                                                     |
	// | Slovenia               | `si_tin`     | Slovenia Tax Number (davčna številka)                                                                   |
	// | South Africa           | `za_vat`     | South African VAT Number                                                                                |
	// | South Korea            | `kr_brn`     | Korean BRN                                                                                              |
	// | Spain                  | `es_cif`     | Spanish NIF Number (previously Spanish CIF Number)                                                      |
	// | Spain                  | `eu_vat`     | European VAT Number                                                                                     |
	// | Sri Lanka              | `lk_vat`     | Sri Lanka VAT Number                                                                                    |
	// | Suriname               | `sr_fin`     | Suriname FIN Number                                                                                     |
	// | Sweden                 | `eu_vat`     | European VAT Number                                                                                     |
	// | Switzerland            | `ch_uid`     | Switzerland UID Number                                                                                  |
	// | Switzerland            | `ch_vat`     | Switzerland VAT Number                                                                                  |
	// | Taiwan                 | `tw_vat`     | Taiwanese VAT                                                                                           |
	// | Tajikistan             | `tj_tin`     | Tajikistan Tax Identification Number                                                                    |
	// | Tanzania               | `tz_vat`     | Tanzania VAT Number                                                                                     |
	// | Thailand               | `th_vat`     | Thai VAT                                                                                                |
	// | Turkey                 | `tr_tin`     | Turkish Tax Identification Number                                                                       |
	// | Uganda                 | `ug_tin`     | Uganda Tax Identification Number                                                                        |
	// | Ukraine                | `ua_vat`     | Ukrainian VAT                                                                                           |
	// | United Arab Emirates   | `ae_trn`     | United Arab Emirates TRN                                                                                |
	// | United Kingdom         | `gb_vat`     | United Kingdom VAT Number                                                                               |
	// | United States          | `us_ein`     | United States EIN                                                                                       |
	// | Uruguay                | `uy_ruc`     | Uruguayan RUC Number                                                                                    |
	// | Uzbekistan             | `uz_tin`     | Uzbekistan TIN Number                                                                                   |
	// | Uzbekistan             | `uz_vat`     | Uzbekistan VAT Number                                                                                   |
	// | Venezuela              | `ve_rif`     | Venezuelan RIF Number                                                                                   |
	// | Vietnam                | `vn_tin`     | Vietnamese Tax ID Number                                                                                |
	// | Zambia                 | `zm_tin`     | Zambia Tax Identification Number                                                                        |
	// | Zimbabwe               | `zw_tin`     | Zimbabwe Tax Identification Number                                                                      |
	CustomerTaxID shared.CustomerTaxID `json:"customer_tax_id" api:"required,nullable"`
	// Every customer tax ID on the invoice. `customer_tax_id` is the first of these by
	// code.
	CustomerTaxIDs []shared.CustomerTaxID `json:"customer_tax_ids" api:"required"`
	// When the invoice payment is due. The due date is null if the invoice is not yet
	// finalized.
	DueDate time.Time `json:"due_date" api:"required,nullable" format:"date-time"`
	// If the invoice has a status of `draft`, this will be the time that the invoice
	// will be eligible to be issued, otherwise it will be `null`. If `auto-issue` is
	// true, the invoice will automatically begin issuing at this time.
	EligibleToIssueAt time.Time `json:"eligible_to_issue_at" api:"required,nullable" format:"date-time"`
	// A URL for the customer-facing invoice portal. This URL expires 60 days after the
	// link is generated, or 30 days after the invoice's due date — whichever is later.
	HostedInvoiceURL string `json:"hosted_invoice_url" api:"required,nullable"`
	// The scheduled date of the invoice
	InvoiceDate time.Time `json:"invoice_date" api:"required" format:"date-time"`
	// Automatically generated invoice number to help track and reconcile invoices.
	// Invoice numbers have a prefix such as `RFOBWG`. These can be sequential per
	// account or customer.
	InvoiceNumber string `json:"invoice_number" api:"required"`
	// The link to download the PDF representation of the `Invoice`.
	InvoicePdf    string                                  `json:"invoice_pdf" api:"required,nullable"`
	InvoiceSource InvoiceListSummaryResponseInvoiceSource `json:"invoice_source" api:"required"`
	// If the invoice failed to issue, this will be the last time it failed to issue
	// (even if it is now in a different state.)
	IssueFailedAt time.Time `json:"issue_failed_at" api:"required,nullable" format:"date-time"`
	// If the invoice has been issued, this will be the time it transitioned to
	// `issued` (even if it is now in a different state.)
	IssuedAt time.Time `json:"issued_at" api:"required,nullable" format:"date-time"`
	// Free-form text which is available on the invoice PDF and the Orb invoice portal.
	Memo string `json:"memo" api:"required,nullable"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata map[string]string `json:"metadata" api:"required"`
	// If the invoice has a status of `paid`, this gives a timestamp when the invoice
	// was paid.
	PaidAt time.Time `json:"paid_at" api:"required,nullable" format:"date-time"`
	// A list of payment attempts associated with the invoice
	PaymentAttempts []InvoiceListSummaryResponsePaymentAttempt `json:"payment_attempts" api:"required"`
	// If payment was attempted on this invoice but failed, this will be the time of
	// the most recent attempt.
	PaymentFailedAt time.Time `json:"payment_failed_at" api:"required,nullable" format:"date-time"`
	// When payment for this invoice was received. For an invoice manually marked as
	// paid, this is the `payment_received_date` that was supplied. For an invoice paid
	// through a payment provider, this is the settlement time reported by that
	// provider. It is `null` for an invoice that became `paid` without a payment, such
	// as a $0 invoice or one fully covered by credit notes. By contrast, `paid_at` is
	// when the invoice reached the `paid` status in Orb.
	PaymentReceivedAt time.Time `json:"payment_received_at" api:"required,nullable" format:"date-time"`
	// If payment was attempted on this invoice, this will be the start time of the
	// most recent attempt. This field is especially useful for delayed-notification
	// payment mechanisms (like bank transfers), where payment can take 3 days or more.
	PaymentStartedAt time.Time `json:"payment_started_at" api:"required,nullable" format:"date-time"`
	// If the invoice is in draft, this timestamp will reflect when the invoice is
	// scheduled to be issued.
	ScheduledIssueAt time.Time `json:"scheduled_issue_at" api:"required,nullable" format:"date-time"`
	// The latest `end_date` of the invoice's line items, including any line items
	// hidden because they have zero quantity. This is `null` when the invoice has no
	// line items.
	ServicePeriodEnd time.Time `json:"service_period_end" api:"required,nullable" format:"date-time"`
	// The earliest `start_date` of the invoice's line items, including any line items
	// hidden because they have zero quantity. This is `null` when the invoice has no
	// line items.
	ServicePeriodStart time.Time                        `json:"service_period_start" api:"required,nullable" format:"date-time"`
	ShippingAddress    shared.Address                   `json:"shipping_address" api:"required,nullable"`
	Status             InvoiceListSummaryResponseStatus `json:"status" api:"required"`
	Subscription       shared.SubscriptionMinified      `json:"subscription" api:"required,nullable"`
	// If the invoice failed to sync, this will be the last time an external invoicing
	// provider sync was attempted. This field will always be `null` for invoices using
	// Orb Invoicing.
	SyncFailedAt time.Time `json:"sync_failed_at" api:"required,nullable" format:"date-time"`
	// The total after any minimums and discounts have been applied.
	Total string `json:"total" api:"required"`
	// If the invoice has a status of `void`, this gives a timestamp when the invoice
	// was voided.
	VoidedAt time.Time `json:"voided_at" api:"required,nullable" format:"date-time"`
	// This is true if the invoice will be automatically issued in the future, and
	// false otherwise.
	WillAutoIssue bool `json:"will_auto_issue" api:"required"`
	// The date tax is calculated as of, when it differs from the invoice date. `null`
	// means the invoice date.
	TaxDate time.Time                      `json:"tax_date" api:"nullable" format:"date"`
	JSON    invoiceListSummaryResponseJSON `json:"-"`
}

// invoiceListSummaryResponseJSON contains the JSON metadata for the struct
// [InvoiceListSummaryResponse]
type invoiceListSummaryResponseJSON struct {
	ID                          apijson.Field
	AmountDue                   apijson.Field
	AutoCollection              apijson.Field
	BillingAddress              apijson.Field
	BillingEntityID             apijson.Field
	CreatedAt                   apijson.Field
	CreditNotes                 apijson.Field
	Currency                    apijson.Field
	Customer                    apijson.Field
	CustomerBalanceTransactions apijson.Field
	CustomerTaxID               apijson.Field
	CustomerTaxIDs              apijson.Field
	DueDate                     apijson.Field
	EligibleToIssueAt           apijson.Field
	HostedInvoiceURL            apijson.Field
	InvoiceDate                 apijson.Field
	InvoiceNumber               apijson.Field
	InvoicePdf                  apijson.Field
	InvoiceSource               apijson.Field
	IssueFailedAt               apijson.Field
	IssuedAt                    apijson.Field
	Memo                        apijson.Field
	Metadata                    apijson.Field
	PaidAt                      apijson.Field
	PaymentAttempts             apijson.Field
	PaymentFailedAt             apijson.Field
	PaymentReceivedAt           apijson.Field
	PaymentStartedAt            apijson.Field
	ScheduledIssueAt            apijson.Field
	ServicePeriodEnd            apijson.Field
	ServicePeriodStart          apijson.Field
	ShippingAddress             apijson.Field
	Status                      apijson.Field
	Subscription                apijson.Field
	SyncFailedAt                apijson.Field
	Total                       apijson.Field
	VoidedAt                    apijson.Field
	WillAutoIssue               apijson.Field
	TaxDate                     apijson.Field
	raw                         string
	ExtraFields                 map[string]apijson.Field
}

func (r *InvoiceListSummaryResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceListSummaryResponseJSON) RawJSON() string {
	return r.raw
}

type InvoiceListSummaryResponseAutoCollection struct {
	// True only if auto-collection is enabled for this invoice.
	Enabled bool `json:"enabled" api:"required,nullable"`
	// If the invoice is scheduled for auto-collection, this field will reflect when
	// the next attempt will occur. If dunning has been exhausted, or auto-collection
	// is not enabled for this invoice, this field will be `null`.
	NextAttemptAt time.Time `json:"next_attempt_at" api:"required,nullable" format:"date-time"`
	// Number of auto-collection payment attempts.
	NumAttempts int64 `json:"num_attempts" api:"required,nullable"`
	// If Orb has ever attempted payment auto-collection for this invoice, this field
	// will reflect when that attempt occurred. In conjunction with `next_attempt_at`,
	// this can be used to tell whether the invoice is currently in dunning (that is,
	// `previously_attempted_at` is non-null, and `next_attempt_at` is non-null), or if
	// dunning has been exhausted (`previously_attempted_at` is non-null, but
	// `next_attempt_at` is null).
	PreviouslyAttemptedAt time.Time                                    `json:"previously_attempted_at" api:"required,nullable" format:"date-time"`
	JSON                  invoiceListSummaryResponseAutoCollectionJSON `json:"-"`
}

// invoiceListSummaryResponseAutoCollectionJSON contains the JSON metadata for the
// struct [InvoiceListSummaryResponseAutoCollection]
type invoiceListSummaryResponseAutoCollectionJSON struct {
	Enabled               apijson.Field
	NextAttemptAt         apijson.Field
	NumAttempts           apijson.Field
	PreviouslyAttemptedAt apijson.Field
	raw                   string
	ExtraFields           map[string]apijson.Field
}

func (r *InvoiceListSummaryResponseAutoCollection) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceListSummaryResponseAutoCollectionJSON) RawJSON() string {
	return r.raw
}

type InvoiceListSummaryResponseCreditNote struct {
	ID               string `json:"id" api:"required"`
	CreditNoteNumber string `json:"credit_note_number" api:"required"`
	// An optional memo supplied on the credit note.
	Memo   string `json:"memo" api:"required,nullable"`
	Reason string `json:"reason" api:"required"`
	Total  string `json:"total" api:"required"`
	Type   string `json:"type" api:"required"`
	// If the credit note has a status of `void`, this gives a timestamp when the
	// credit note was voided.
	VoidedAt time.Time                                `json:"voided_at" api:"required,nullable" format:"date-time"`
	JSON     invoiceListSummaryResponseCreditNoteJSON `json:"-"`
}

// invoiceListSummaryResponseCreditNoteJSON contains the JSON metadata for the
// struct [InvoiceListSummaryResponseCreditNote]
type invoiceListSummaryResponseCreditNoteJSON struct {
	ID               apijson.Field
	CreditNoteNumber apijson.Field
	Memo             apijson.Field
	Reason           apijson.Field
	Total            apijson.Field
	Type             apijson.Field
	VoidedAt         apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *InvoiceListSummaryResponseCreditNote) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceListSummaryResponseCreditNoteJSON) RawJSON() string {
	return r.raw
}

type InvoiceListSummaryResponseCustomerBalanceTransaction struct {
	// A unique id for this transaction.
	ID     string                                                      `json:"id" api:"required"`
	Action InvoiceListSummaryResponseCustomerBalanceTransactionsAction `json:"action" api:"required"`
	// The value of the amount changed in the transaction.
	Amount string `json:"amount" api:"required"`
	// The creation time of this transaction.
	CreatedAt  time.Time             `json:"created_at" api:"required" format:"date-time"`
	CreditNote shared.CreditNoteTiny `json:"credit_note" api:"required,nullable"`
	// An optional description provided for manual customer balance adjustments.
	Description string `json:"description" api:"required,nullable"`
	// The new value of the customer's balance prior to the transaction, in the
	// customer's currency.
	EndingBalance string             `json:"ending_balance" api:"required"`
	Invoice       shared.InvoiceTiny `json:"invoice" api:"required,nullable"`
	// The original value of the customer's balance prior to the transaction, in the
	// customer's currency.
	StartingBalance string                                                    `json:"starting_balance" api:"required"`
	Type            InvoiceListSummaryResponseCustomerBalanceTransactionsType `json:"type" api:"required"`
	JSON            invoiceListSummaryResponseCustomerBalanceTransactionJSON  `json:"-"`
}

// invoiceListSummaryResponseCustomerBalanceTransactionJSON contains the JSON
// metadata for the struct [InvoiceListSummaryResponseCustomerBalanceTransaction]
type invoiceListSummaryResponseCustomerBalanceTransactionJSON struct {
	ID              apijson.Field
	Action          apijson.Field
	Amount          apijson.Field
	CreatedAt       apijson.Field
	CreditNote      apijson.Field
	Description     apijson.Field
	EndingBalance   apijson.Field
	Invoice         apijson.Field
	StartingBalance apijson.Field
	Type            apijson.Field
	raw             string
	ExtraFields     map[string]apijson.Field
}

func (r *InvoiceListSummaryResponseCustomerBalanceTransaction) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceListSummaryResponseCustomerBalanceTransactionJSON) RawJSON() string {
	return r.raw
}

type InvoiceListSummaryResponseCustomerBalanceTransactionsAction string

const (
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionAppliedToInvoice      InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "applied_to_invoice"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionManualAdjustment      InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "manual_adjustment"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionProratedRefund        InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "prorated_refund"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionRevertProratedRefund  InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "revert_prorated_refund"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionReturnFromVoiding     InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "return_from_voiding"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionCreditNoteApplied     InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "credit_note_applied"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionCreditNoteVoided      InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "credit_note_voided"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionOverpaymentRefund     InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "overpayment_refund"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionExternalPayment       InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "external_payment"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionSmallInvoiceCarryover InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "small_invoice_carryover"
	InvoiceListSummaryResponseCustomerBalanceTransactionsActionPrepaidCommitCancel   InvoiceListSummaryResponseCustomerBalanceTransactionsAction = "prepaid_commit_cancel"
)

func (r InvoiceListSummaryResponseCustomerBalanceTransactionsAction) IsKnown() bool {
	switch r {
	case InvoiceListSummaryResponseCustomerBalanceTransactionsActionAppliedToInvoice, InvoiceListSummaryResponseCustomerBalanceTransactionsActionManualAdjustment, InvoiceListSummaryResponseCustomerBalanceTransactionsActionProratedRefund, InvoiceListSummaryResponseCustomerBalanceTransactionsActionRevertProratedRefund, InvoiceListSummaryResponseCustomerBalanceTransactionsActionReturnFromVoiding, InvoiceListSummaryResponseCustomerBalanceTransactionsActionCreditNoteApplied, InvoiceListSummaryResponseCustomerBalanceTransactionsActionCreditNoteVoided, InvoiceListSummaryResponseCustomerBalanceTransactionsActionOverpaymentRefund, InvoiceListSummaryResponseCustomerBalanceTransactionsActionExternalPayment, InvoiceListSummaryResponseCustomerBalanceTransactionsActionSmallInvoiceCarryover, InvoiceListSummaryResponseCustomerBalanceTransactionsActionPrepaidCommitCancel:
		return true
	}
	return false
}

type InvoiceListSummaryResponseCustomerBalanceTransactionsType string

const (
	InvoiceListSummaryResponseCustomerBalanceTransactionsTypeIncrement InvoiceListSummaryResponseCustomerBalanceTransactionsType = "increment"
	InvoiceListSummaryResponseCustomerBalanceTransactionsTypeDecrement InvoiceListSummaryResponseCustomerBalanceTransactionsType = "decrement"
)

func (r InvoiceListSummaryResponseCustomerBalanceTransactionsType) IsKnown() bool {
	switch r {
	case InvoiceListSummaryResponseCustomerBalanceTransactionsTypeIncrement, InvoiceListSummaryResponseCustomerBalanceTransactionsTypeDecrement:
		return true
	}
	return false
}

type InvoiceListSummaryResponseInvoiceSource string

const (
	InvoiceListSummaryResponseInvoiceSourceSubscription InvoiceListSummaryResponseInvoiceSource = "subscription"
	InvoiceListSummaryResponseInvoiceSourcePartial      InvoiceListSummaryResponseInvoiceSource = "partial"
	InvoiceListSummaryResponseInvoiceSourceOneOff       InvoiceListSummaryResponseInvoiceSource = "one_off"
)

func (r InvoiceListSummaryResponseInvoiceSource) IsKnown() bool {
	switch r {
	case InvoiceListSummaryResponseInvoiceSourceSubscription, InvoiceListSummaryResponseInvoiceSourcePartial, InvoiceListSummaryResponseInvoiceSourceOneOff:
		return true
	}
	return false
}

type InvoiceListSummaryResponsePaymentAttempt struct {
	// The ID of the payment attempt.
	ID string `json:"id" api:"required"`
	// The amount of the payment attempt.
	Amount string `json:"amount" api:"required"`
	// The time at which the payment attempt was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The payment provider that attempted to collect the payment.
	PaymentProvider InvoiceListSummaryResponsePaymentAttemptsPaymentProvider `json:"payment_provider" api:"required,nullable"`
	// The ID of the payment attempt in the payment provider.
	PaymentProviderID string `json:"payment_provider_id" api:"required,nullable"`
	// URL to the downloadable PDF version of the receipt. This field will be `null`
	// for payment attempts that did not succeed.
	ReceiptPdf string `json:"receipt_pdf" api:"required,nullable"`
	// Whether the payment attempt succeeded.
	Succeeded bool                                         `json:"succeeded" api:"required"`
	JSON      invoiceListSummaryResponsePaymentAttemptJSON `json:"-"`
}

// invoiceListSummaryResponsePaymentAttemptJSON contains the JSON metadata for the
// struct [InvoiceListSummaryResponsePaymentAttempt]
type invoiceListSummaryResponsePaymentAttemptJSON struct {
	ID                apijson.Field
	Amount            apijson.Field
	CreatedAt         apijson.Field
	PaymentProvider   apijson.Field
	PaymentProviderID apijson.Field
	ReceiptPdf        apijson.Field
	Succeeded         apijson.Field
	raw               string
	ExtraFields       map[string]apijson.Field
}

func (r *InvoiceListSummaryResponsePaymentAttempt) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r invoiceListSummaryResponsePaymentAttemptJSON) RawJSON() string {
	return r.raw
}

// The payment provider that attempted to collect the payment.
type InvoiceListSummaryResponsePaymentAttemptsPaymentProvider string

const (
	InvoiceListSummaryResponsePaymentAttemptsPaymentProviderStripe InvoiceListSummaryResponsePaymentAttemptsPaymentProvider = "stripe"
	InvoiceListSummaryResponsePaymentAttemptsPaymentProviderAdyen  InvoiceListSummaryResponsePaymentAttemptsPaymentProvider = "adyen"
)

func (r InvoiceListSummaryResponsePaymentAttemptsPaymentProvider) IsKnown() bool {
	switch r {
	case InvoiceListSummaryResponsePaymentAttemptsPaymentProviderStripe, InvoiceListSummaryResponsePaymentAttemptsPaymentProviderAdyen:
		return true
	}
	return false
}

type InvoiceListSummaryResponseStatus string

const (
	InvoiceListSummaryResponseStatusIssued InvoiceListSummaryResponseStatus = "issued"
	InvoiceListSummaryResponseStatusPaid   InvoiceListSummaryResponseStatus = "paid"
	InvoiceListSummaryResponseStatusSynced InvoiceListSummaryResponseStatus = "synced"
	InvoiceListSummaryResponseStatusVoid   InvoiceListSummaryResponseStatus = "void"
	InvoiceListSummaryResponseStatusDraft  InvoiceListSummaryResponseStatus = "draft"
)

func (r InvoiceListSummaryResponseStatus) IsKnown() bool {
	switch r {
	case InvoiceListSummaryResponseStatusIssued, InvoiceListSummaryResponseStatusPaid, InvoiceListSummaryResponseStatusSynced, InvoiceListSummaryResponseStatusVoid, InvoiceListSummaryResponseStatusDraft:
		return true
	}
	return false
}

type InvoiceNewParams struct {
	// An ISO 4217 currency string. Must be the same as the customer's currency if it
	// is set.
	Currency param.Field[string] `json:"currency" api:"required"`
	// An ISO 8601 date or timestamp, interpreted in the customer's timezone. If a date
	// is set without a time, `invoice_date` is set to midnight on the chosen date in
	// the customer's timezone. `invoice_date` cannot be more than one year in the
	// future.
	InvoiceDate param.Field[time.Time]                  `json:"invoice_date" api:"required" format:"date-time"`
	LineItems   param.Field[[]InvoiceNewParamsLineItem] `json:"line_items" api:"required"`
	// Determines whether this invoice will automatically attempt to charge a saved
	// payment method, if any. If not specified, the invoice inherits the customer's
	// auto_collection setting.
	AutoCollection param.Field[bool] `json:"auto_collection"`
	// The id of the active billing entity that issues this invoice. If not specified,
	// falls back to the customer's billing entity.
	BillingEntityID param.Field[string] `json:"billing_entity_id"`
	// The id of the `Customer` to create this invoice for. One of `customer_id` and
	// `external_customer_id` are required.
	CustomerID param.Field[string] `json:"customer_id"`
	// An optional discount to attach to the invoice.
	Discount param.Field[shared.DiscountUnionParam] `json:"discount"`
	// An optional custom due date for the invoice. If not set, the due date will be
	// calculated based on the `net_terms` value.
	DueDate param.Field[time.Time] `json:"due_date" format:"date-time"`
	// The external id of the active billing entity that issues this invoice.
	ExternalBillingEntityID param.Field[string] `json:"external_billing_entity_id"`
	// The `external_customer_id` of the `Customer` to create this invoice for. One of
	// `customer_id` and `external_customer_id` are required.
	ExternalCustomerID param.Field[string] `json:"external_customer_id"`
	// An optional memo to attach to the invoice. If no memo is provided, we will
	// attach the default memo
	Memo param.Field[string] `json:"memo"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// The number of days until the invoice is due, counting the start date as day 1,
	// so net 30 from October 1 is due October 30. The account's
	// [due date calculation method](/invoicing/payments#configuring-net-terms-and-collection-behavior)
	// sets whether the start date is the invoice date or the issuance date. A value of
	// '0' here represents that the invoice is due on issue. Do not set this field if
	// you want to set a custom due date.
	NetTerms param.Field[int64] `json:"net_terms"`
	// The date tax is calculated as of, when it should differ from the invoice date.
	// Only for customers whose tax provider accepts a tax date.
	TaxDate param.Field[time.Time] `json:"tax_date" format:"date"`
	// When true, auto-issues the invoice on the invoice date. If the invoice date is
	// today's date or earlier, the invoice will be issued upon creation. When false,
	// the resulting invoice will require manual review to issue. Defaults to false.
	WillAutoIssue param.Field[bool] `json:"will_auto_issue"`
}

func (r InvoiceNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type InvoiceNewParamsLineItem struct {
	// A date string to specify the line item's end date in the customer's timezone.
	EndDate   param.Field[time.Time]                          `json:"end_date" api:"required" format:"date"`
	ItemID    param.Field[string]                             `json:"item_id" api:"required"`
	ModelType param.Field[InvoiceNewParamsLineItemsModelType] `json:"model_type" api:"required"`
	// The name of the line item.
	Name param.Field[string] `json:"name" api:"required"`
	// The number of units on the line item
	Quantity param.Field[float64] `json:"quantity" api:"required"`
	// A date string to specify the line item's start date in the customer's timezone.
	StartDate param.Field[time.Time] `json:"start_date" api:"required" format:"date"`
	// Configuration for unit pricing
	UnitConfig param.Field[shared.UnitConfigParam] `json:"unit_config" api:"required"`
}

func (r InvoiceNewParamsLineItem) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type InvoiceNewParamsLineItemsModelType string

const (
	InvoiceNewParamsLineItemsModelTypeUnit InvoiceNewParamsLineItemsModelType = "unit"
)

func (r InvoiceNewParamsLineItemsModelType) IsKnown() bool {
	switch r {
	case InvoiceNewParamsLineItemsModelTypeUnit:
		return true
	}
	return false
}

type InvoiceUpdateParams struct {
	// Determines whether this invoice will automatically attempt to charge a saved
	// payment method, if any. Can only be modified on draft invoices. If not
	// specified, the invoice's existing setting is unchanged.
	AutoCollection param.Field[bool] `json:"auto_collection"`
	// An optional custom due date for the invoice. If not set, the due date will be
	// calculated based on the `net_terms` value.
	DueDate param.Field[time.Time] `json:"due_date" format:"date-time"`
	// The date of the invoice. Can only be modified for one-off draft invoices.
	InvoiceDate param.Field[time.Time] `json:"invoice_date" format:"date-time"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// The number of days until the invoice is due, counting the start date as day 1,
	// so net 30 from October 1 is due October 30. The account's
	// [due date calculation method](/invoicing/payments#configuring-net-terms-and-collection-behavior)
	// sets whether the start date is the invoice date or the issuance date. A value of
	// '0' here represents that the invoice is due on issue. Do not set this field if
	// you want to set a custom due date.
	NetTerms param.Field[int64] `json:"net_terms"`
	// The date tax is calculated as of, when it should differ from the invoice date.
	// `null` clears it. Can only be modified on draft invoices whose tax provider
	// accepts a tax date.
	TaxDate param.Field[time.Time] `json:"tax_date" format:"date"`
}

func (r InvoiceUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type InvoiceListParams struct {
	Amount   param.Field[string] `query:"amount"`
	AmountGt param.Field[string] `query:"amount[gt]"`
	AmountLt param.Field[string] `query:"amount[lt]"`
	// Filters to objects issued by this billing entity. Filtering on the account's
	// default billing entity also matches objects created before the account had
	// billing entities.
	BillingEntityID param.Field[string] `query:"billing_entity_id"`
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor     param.Field[string]                    `query:"cursor"`
	CustomerID param.Field[string]                    `query:"customer_id"`
	DateType   param.Field[InvoiceListParamsDateType] `query:"date_type"`
	DueDate    param.Field[time.Time]                 `query:"due_date" format:"date"`
	// Filters invoices by their due dates within a specific time range in the past.
	// Specify the range as a number followed by 'd' (days) or 'm' (months). For
	// example, '7d' filters invoices due in the last 7 days, and '2m' filters those
	// due in the last 2 months.
	DueDateWindow      param.Field[string]    `query:"due_date_window"`
	DueDateGt          param.Field[time.Time] `query:"due_date[gt]" format:"date"`
	DueDateLt          param.Field[time.Time] `query:"due_date[lt]" format:"date"`
	ExternalCustomerID param.Field[string]    `query:"external_customer_id"`
	// Whether to return line items with a quantity of zero. When omitted, Orb follows
	// the account's invoice setting for hiding zero-quantity line items, and returns
	// every line item if that setting is off. A line item that is grouped as part of a
	// line item minimum is always returned; an invoice-level minimum does not exempt
	// it.
	IncludeZeroQuantityLineItems param.Field[bool]      `query:"include_zero_quantity_line_items"`
	InvoiceDateGt                param.Field[time.Time] `query:"invoice_date[gt]" format:"date-time"`
	InvoiceDateGte               param.Field[time.Time] `query:"invoice_date[gte]" format:"date-time"`
	InvoiceDateLt                param.Field[time.Time] `query:"invoice_date[lt]" format:"date-time"`
	InvoiceDateLte               param.Field[time.Time] `query:"invoice_date[lte]" format:"date-time"`
	IsRecurring                  param.Field[bool]      `query:"is_recurring"`
	// The number of items to fetch. Defaults to 20.
	Limit          param.Field[int64]                        `query:"limit"`
	Status         param.Field[InvoiceListParamsStatusUnion] `query:"status"`
	SubscriptionID param.Field[string]                       `query:"subscription_id"`
}

// URLQuery serializes [InvoiceListParams]'s query parameters as `url.Values`.
func (r InvoiceListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type InvoiceListParamsDateType string

const (
	InvoiceListParamsDateTypeDueDate     InvoiceListParamsDateType = "due_date"
	InvoiceListParamsDateTypeInvoiceDate InvoiceListParamsDateType = "invoice_date"
)

func (r InvoiceListParamsDateType) IsKnown() bool {
	switch r {
	case InvoiceListParamsDateTypeDueDate, InvoiceListParamsDateTypeInvoiceDate:
		return true
	}
	return false
}

// Satisfied by [InvoiceStatusFilter], [InvoiceListParamsStatusArray].
type InvoiceListParamsStatusUnion interface {
	implementsInvoiceListParamsStatusUnion()
}

type InvoiceListParamsStatusArray []InvoiceStatusFilter

func (r InvoiceListParamsStatusArray) implementsInvoiceListParamsStatusUnion() {}

type InvoiceFetchParams struct {
	// Whether to return line items with a quantity of zero. When omitted, Orb follows
	// the account's invoice setting for hiding zero-quantity line items, and returns
	// every line item if that setting is off. A line item that is grouped as part of a
	// line item minimum is always returned; an invoice-level minimum does not exempt
	// it.
	IncludeZeroQuantityLineItems param.Field[bool] `query:"include_zero_quantity_line_items"`
}

// URLQuery serializes [InvoiceFetchParams]'s query parameters as `url.Values`.
func (r InvoiceFetchParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type InvoiceFetchUpcomingParams struct {
	SubscriptionID param.Field[string] `query:"subscription_id" api:"required"`
	// Whether to return line items with a quantity of zero. When omitted, Orb follows
	// the account's invoice setting for hiding zero-quantity line items, and returns
	// every line item if that setting is off. A line item that is grouped as part of a
	// line item minimum is always returned; an invoice-level minimum does not exempt
	// it.
	IncludeZeroQuantityLineItems param.Field[bool] `query:"include_zero_quantity_line_items"`
}

// URLQuery serializes [InvoiceFetchUpcomingParams]'s query parameters as
// `url.Values`.
func (r InvoiceFetchUpcomingParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type InvoiceIssueParams struct {
	// If true, the invoice will be issued synchronously. If false, the invoice will be
	// issued asynchronously. The synchronous option is only available for invoices
	// that have no usage fees. If the invoice is configured to sync to an external
	// provider, a successful response from this endpoint guarantees the invoice is
	// present in the provider.
	Synchronous param.Field[bool] `json:"synchronous"`
}

func (r InvoiceIssueParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type InvoiceIssueSummaryParams struct {
	// If true, the invoice will be issued synchronously. If false, the invoice will be
	// issued asynchronously. The synchronous option is only available for invoices
	// that have no usage fees. If the invoice is configured to sync to an external
	// provider, a successful response from this endpoint guarantees the invoice is
	// present in the provider.
	Synchronous param.Field[bool] `json:"synchronous"`
}

func (r InvoiceIssueSummaryParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type InvoiceListSummaryParams struct {
	Amount   param.Field[string] `query:"amount"`
	AmountGt param.Field[string] `query:"amount[gt]"`
	AmountLt param.Field[string] `query:"amount[lt]"`
	// Filters to objects issued by this billing entity. Filtering on the account's
	// default billing entity also matches objects created before the account had
	// billing entities.
	BillingEntityID param.Field[string] `query:"billing_entity_id"`
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor     param.Field[string]                           `query:"cursor"`
	CustomerID param.Field[string]                           `query:"customer_id"`
	DateType   param.Field[InvoiceListSummaryParamsDateType] `query:"date_type"`
	DueDate    param.Field[time.Time]                        `query:"due_date" format:"date"`
	// Filters invoices by their due dates within a specific time range in the past.
	// Specify the range as a number followed by 'd' (days) or 'm' (months). For
	// example, '7d' filters invoices due in the last 7 days, and '2m' filters those
	// due in the last 2 months.
	DueDateWindow      param.Field[string]    `query:"due_date_window"`
	DueDateGt          param.Field[time.Time] `query:"due_date[gt]" format:"date"`
	DueDateLt          param.Field[time.Time] `query:"due_date[lt]" format:"date"`
	ExternalCustomerID param.Field[string]    `query:"external_customer_id"`
	InvoiceDateGt      param.Field[time.Time] `query:"invoice_date[gt]" format:"date-time"`
	InvoiceDateGte     param.Field[time.Time] `query:"invoice_date[gte]" format:"date-time"`
	InvoiceDateLt      param.Field[time.Time] `query:"invoice_date[lt]" format:"date-time"`
	InvoiceDateLte     param.Field[time.Time] `query:"invoice_date[lte]" format:"date-time"`
	IsRecurring        param.Field[bool]      `query:"is_recurring"`
	// The number of items to fetch. Defaults to 20.
	Limit          param.Field[int64]                               `query:"limit"`
	Status         param.Field[InvoiceListSummaryParamsStatusUnion] `query:"status"`
	SubscriptionID param.Field[string]                              `query:"subscription_id"`
}

// URLQuery serializes [InvoiceListSummaryParams]'s query parameters as
// `url.Values`.
func (r InvoiceListSummaryParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type InvoiceListSummaryParamsDateType string

const (
	InvoiceListSummaryParamsDateTypeDueDate     InvoiceListSummaryParamsDateType = "due_date"
	InvoiceListSummaryParamsDateTypeInvoiceDate InvoiceListSummaryParamsDateType = "invoice_date"
)

func (r InvoiceListSummaryParamsDateType) IsKnown() bool {
	switch r {
	case InvoiceListSummaryParamsDateTypeDueDate, InvoiceListSummaryParamsDateTypeInvoiceDate:
		return true
	}
	return false
}

// Satisfied by [InvoiceStatusFilter], [InvoiceListSummaryParamsStatusArray].
type InvoiceListSummaryParamsStatusUnion interface {
	implementsInvoiceListSummaryParamsStatusUnion()
}

type InvoiceListSummaryParamsStatusArray []InvoiceStatusFilter

func (r InvoiceListSummaryParamsStatusArray) implementsInvoiceListSummaryParamsStatusUnion() {}

type InvoiceMarkPaidParams struct {
	// A date string to specify the date of the payment.
	PaymentReceivedDate param.Field[time.Time] `json:"payment_received_date" api:"required" format:"date"`
	// An optional external ID to associate with the payment.
	ExternalID param.Field[string] `json:"external_id"`
	// An optional note to associate with the payment.
	Notes param.Field[string] `json:"notes"`
}

func (r InvoiceMarkPaidParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type InvoicePayParams struct {
	// The ID of a shared payment token granted by an agent to use for this payment.
	SharedPaymentTokenID param.Field[string] `json:"shared_payment_token_id"`
}

func (r InvoicePayParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}
