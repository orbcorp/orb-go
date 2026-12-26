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

// A customer is a buyer of your products, and the other party to the billing
// relationship.
//
// In Orb, customers are assigned system generated identifiers automatically, but
// it's often desirable to have these match existing identifiers in your system. To
// avoid having to denormalize Orb ID information, you can pass in an
// `external_customer_id` with your own identifier. See
// [Customer ID Aliases](/events-and-metrics/customer-aliases) for further
// information about how these aliases work in Orb.
//
// In addition to having an identifier in your system, a customer may exist in a
// payment provider solution like Stripe. Use the `payment_provider_id` and the
// `payment_provider` enum field to express this mapping.
//
// A customer also has a timezone (from the standard
// [IANA timezone database](https://www.iana.org/time-zones)), which defaults to
// your account's timezone. See [Timezone localization](/essentials/timezones) for
// information on what this timezone parameter influences within Orb.
//
// CustomerService contains methods and other services that help with interacting
// with the orb API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCustomerService] method instead.
type CustomerService struct {
	Options []option.RequestOption
	// A customer is a buyer of your products, and the other party to the billing
	// relationship.
	//
	// In Orb, customers are assigned system generated identifiers automatically, but
	// it's often desirable to have these match existing identifiers in your system. To
	// avoid having to denormalize Orb ID information, you can pass in an
	// `external_customer_id` with your own identifier. See
	// [Customer ID Aliases](/events-and-metrics/customer-aliases) for further
	// information about how these aliases work in Orb.
	//
	// In addition to having an identifier in your system, a customer may exist in a
	// payment provider solution like Stripe. Use the `payment_provider_id` and the
	// `payment_provider` enum field to express this mapping.
	//
	// A customer also has a timezone (from the standard
	// [IANA timezone database](https://www.iana.org/time-zones)), which defaults to
	// your account's timezone. See [Timezone localization](/essentials/timezones) for
	// information on what this timezone parameter influences within Orb.
	Costs *CustomerCostService
	// The [Credit Ledger Entry resource](/product-catalog/prepurchase) models prepaid
	// credits within Orb.
	Credits *CustomerCreditService
	// A customer is a buyer of your products, and the other party to the billing
	// relationship.
	//
	// In Orb, customers are assigned system generated identifiers automatically, but
	// it's often desirable to have these match existing identifiers in your system. To
	// avoid having to denormalize Orb ID information, you can pass in an
	// `external_customer_id` with your own identifier. See
	// [Customer ID Aliases](/events-and-metrics/customer-aliases) for further
	// information about how these aliases work in Orb.
	//
	// In addition to having an identifier in your system, a customer may exist in a
	// payment provider solution like Stripe. Use the `payment_provider_id` and the
	// `payment_provider` enum field to express this mapping.
	//
	// A customer also has a timezone (from the standard
	// [IANA timezone database](https://www.iana.org/time-zones)), which defaults to
	// your account's timezone. See [Timezone localization](/essentials/timezones) for
	// information on what this timezone parameter influences within Orb.
	BalanceTransactions *CustomerBalanceTransactionService
	// A customer is a buyer of your products, and the other party to the billing
	// relationship.
	//
	// In Orb, customers are assigned system generated identifiers automatically, but
	// it's often desirable to have these match existing identifiers in your system. To
	// avoid having to denormalize Orb ID information, you can pass in an
	// `external_customer_id` with your own identifier. See
	// [Customer ID Aliases](/events-and-metrics/customer-aliases) for further
	// information about how these aliases work in Orb.
	//
	// In addition to having an identifier in your system, a customer may exist in a
	// payment provider solution like Stripe. Use the `payment_provider_id` and the
	// `payment_provider` enum field to express this mapping.
	//
	// A customer also has a timezone (from the standard
	// [IANA timezone database](https://www.iana.org/time-zones)), which defaults to
	// your account's timezone. See [Timezone localization](/essentials/timezones) for
	// information on what this timezone parameter influences within Orb.
	PaymentGatewayConnections *CustomerPaymentGatewayConnectionService
}

// NewCustomerService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCustomerService(opts ...option.RequestOption) (r *CustomerService) {
	r = &CustomerService{}
	r.Options = opts
	r.Costs = NewCustomerCostService(opts...)
	r.Credits = NewCustomerCreditService(opts...)
	r.BalanceTransactions = NewCustomerBalanceTransactionService(opts...)
	r.PaymentGatewayConnections = NewCustomerPaymentGatewayConnectionService(opts...)
	return
}

// This operation is used to create an Orb customer, who is party to the core
// billing relationship. See [Customer](/core-concepts##customer) for an overview
// of the customer resource.
//
// This endpoint is critical in the following Orb functionality:
//
//   - Automated charges can be configured by setting `payment_provider` and
//     `payment_provider_id` to automatically issue invoices
//   - [Customer ID Aliases](/events-and-metrics/customer-aliases) can be configured
//     by setting `external_customer_id`
//   - [Timezone localization](/essentials/timezones) can be configured on a
//     per-customer basis by setting the `timezone` parameter
func (r *CustomerService) New(ctx context.Context, body CustomerNewParams, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "customers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint can be used to update the `payment_provider`,
// `payment_provider_id`, `name`, `email`, `email_delivery`, `tax_id`,
// `auto_collection`, `metadata`, `shipping_address`, `billing_address`,
// `additional_emails`, and `currency` of an existing customer. `currency` can only
// be set if it has not already been set on the customer. Other fields on a
// customer are currently immutable.
func (r *CustomerService) Update(ctx context.Context, customerID string, body CustomerUpdateParams, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/%s", requestconfig.EscapePathParam(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// This endpoint returns a list of all customers for an account. The list of
// customers is ordered starting from the most recently created customer. This
// endpoint follows Orb's
// [standardized pagination format](/api-reference/pagination).
//
// See [Customer](/core-concepts##customer) for an overview of the customer model.
func (r *CustomerService) List(ctx context.Context, query CustomerListParams, opts ...option.RequestOption) (res *pagination.Page[Customer], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "customers"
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

// This endpoint returns a list of all customers for an account. The list of
// customers is ordered starting from the most recently created customer. This
// endpoint follows Orb's
// [standardized pagination format](/api-reference/pagination).
//
// See [Customer](/core-concepts##customer) for an overview of the customer model.
func (r *CustomerService) ListAutoPaging(ctx context.Context, query CustomerListParams, opts ...option.RequestOption) *pagination.PageAutoPager[Customer] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// This performs a deletion of this customer, its subscriptions, and its invoices.
// In live mode, customers with issued invoices cannot be deleted. This operation
// is irreversible. Note that this is a _soft_ deletion, but the data will be
// inaccessible through the API and Orb dashboard.
//
// For a hard-deletion, please reach out to the Orb team directly.
//
// **Note**: This operation happens asynchronously and can be expected to take a
// few minutes to propagate to related resources. However, querying for the
// customer on subsequent GET requests while deletion is in process will reflect
// its deletion.
func (r *CustomerService) Delete(ctx context.Context, customerID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return err
	}
	path := fmt.Sprintf("customers/%s", requestconfig.EscapePathParam(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Creates a portal session for the customer, returning a short-lived URL that
// provides authenticated access to the customer's billing portal. The session
// expires after `expires_in_minutes` (default 60, max 180). By default, creating a
// new session invalidates any other active portal sessions for the customer; pass
// `invalidate_existing=false` to allow concurrent sessions.
func (r *CustomerService) NewPortalSession(ctx context.Context, customerID string, body CustomerNewPortalSessionParams, opts ...option.RequestOption) (res *CustomerNewPortalSessionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/%s/portal_sessions", requestconfig.EscapePathParam(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Creates a portal session for the customer, returning a short-lived URL that
// provides authenticated access to the customer's billing portal. The session
// expires after `expires_in_minutes` (default 60, max 180). By default, creating a
// new session invalidates any other active portal sessions for the customer; pass
// `invalidate_existing=false` to allow concurrent sessions.
func (r *CustomerService) NewPortalSessionByExternalID(ctx context.Context, externalCustomerID string, body CustomerNewPortalSessionByExternalIDParams, opts ...option.RequestOption) (res *CustomerNewPortalSessionByExternalIDResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if externalCustomerID == "" {
		err = errors.New("missing required external_customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/external_customer_id/%s/portal_sessions", requestconfig.EscapePathParam(externalCustomerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This endpoint is used to fetch customer details given an identifier. If the
// `Customer` is in the process of being deleted, only the properties `id` and
// `deleted: true` will be returned.
//
// See the [Customer resource](/core-concepts#customer) for a full discussion of
// the Customer model.
func (r *CustomerService) Fetch(ctx context.Context, customerID string, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/%s", requestconfig.EscapePathParam(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// This endpoint is used to fetch customer details given an `external_customer_id`
// (see [Customer ID Aliases](/events-and-metrics/customer-aliases)).
//
// Note that the resource and semantics of this endpoint exactly mirror
// [Get Customer](fetch-customer).
func (r *CustomerService) FetchByExternalID(ctx context.Context, externalCustomerID string, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	if externalCustomerID == "" {
		err = errors.New("missing required external_customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/external_customer_id/%s", requestconfig.EscapePathParam(externalCustomerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Resets the customer's permanent portal URL. The existing `portal_url` stops
// working immediately and the returned customer has a new `portal_url`.
// Short-lived URLs created with
// [Create portal session](create-customer-portal-session) are not affected.
func (r *CustomerService) ResetPortalURL(ctx context.Context, customerID string, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/%s/reset_portal_url", requestconfig.EscapePathParam(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Resets the customer's permanent portal URL. The existing `portal_url` stops
// working immediately and the returned customer has a new `portal_url`.
// Short-lived URLs created with
// [Create portal session](create-customer-portal-session) are not affected.
func (r *CustomerService) ResetPortalURLByExternalID(ctx context.Context, externalCustomerID string, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	if externalCustomerID == "" {
		err = errors.New("missing required external_customer_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/external_customer_id/%s/reset_portal_url", requestconfig.EscapePathParam(externalCustomerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Sync Orb's payment methods for the customer with their gateway.
//
// This method can be called before taking an action that may cause the customer to
// be charged, ensuring that the most up-to-date payment method is charged.
//
// **Note**: This functionality is currently only available for Stripe.
func (r *CustomerService) SyncPaymentMethodsFromGateway(ctx context.Context, customerID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if customerID == "" {
		err = errors.New("missing required customer_id parameter")
		return err
	}
	path := fmt.Sprintf("customers/%s/sync_payment_methods_from_gateway", requestconfig.EscapePathParam(customerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

// Sync Orb's payment methods for the customer with their gateway.
//
// This method can be called before taking an action that may cause the customer to
// be charged, ensuring that the most up-to-date payment method is charged.
//
// **Note**: This functionality is currently only available for Stripe.
func (r *CustomerService) SyncPaymentMethodsFromGatewayByExternalCustomerID(ctx context.Context, externalCustomerID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if externalCustomerID == "" {
		err = errors.New("missing required external_customer_id parameter")
		return err
	}
	path := fmt.Sprintf("customers/external_customer_id/%s/sync_payment_methods_from_gateway", requestconfig.EscapePathParam(externalCustomerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

// This endpoint is used to update customer details given an `external_customer_id`
// (see [Customer ID Aliases](/events-and-metrics/customer-aliases)). Note that the
// resource and semantics of this endpoint exactly mirror
// [Update Customer](update-customer).
func (r *CustomerService) UpdateByExternalID(ctx context.Context, id string, body CustomerUpdateByExternalIDParams, opts ...option.RequestOption) (res *Customer, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("customers/external_customer_id/%s", requestconfig.EscapePathParam(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

type AccountingProviderConfigParam struct {
	ExternalProviderID param.Field[string]                               `json:"external_provider_id" api:"required"`
	ProviderType       param.Field[AccountingProviderConfigProviderType] `json:"provider_type" api:"required"`
}

func (r AccountingProviderConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type AccountingProviderConfigProviderType string

const (
	AccountingProviderConfigProviderTypeQuickbooks AccountingProviderConfigProviderType = "quickbooks"
	AccountingProviderConfigProviderTypeNetsuite   AccountingProviderConfigProviderType = "netsuite"
)

func (r AccountingProviderConfigProviderType) IsKnown() bool {
	switch r {
	case AccountingProviderConfigProviderTypeQuickbooks, AccountingProviderConfigProviderTypeNetsuite:
		return true
	}
	return false
}

type AddressInputParam struct {
	Country    param.Field[string] `json:"country" api:"required"`
	City       param.Field[string] `json:"city"`
	Line1      param.Field[string] `json:"line1"`
	Line2      param.Field[string] `json:"line2"`
	PostalCode param.Field[string] `json:"postal_code"`
	State      param.Field[string] `json:"state"`
}

func (r AddressInputParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// A customer is a buyer of your products, and the other party to the billing
// relationship.
//
// In Orb, customers are assigned system generated identifiers automatically, but
// it's often desirable to have these match existing identifiers in your system. To
// avoid having to denormalize Orb ID information, you can pass in an
// `external_customer_id` with your own identifier. See
// [Customer ID Aliases](/events-and-metrics/customer-aliases) for further
// information about how these aliases work in Orb.
//
// In addition to having an identifier in your system, a customer may exist in a
// payment provider solution like Stripe. Use the `payment_provider_id` and the
// `payment_provider` enum field to express this mapping.
//
// A customer also has a timezone (from the standard
// [IANA timezone database](https://www.iana.org/time-zones)), which defaults to
// your account's timezone. See [Timezone localization](/essentials/timezones) for
// information on what this timezone parameter influences within Orb.
type Customer struct {
	ID               string   `json:"id" api:"required"`
	AdditionalEmails []string `json:"additional_emails" api:"required"`
	AutoCollection   bool     `json:"auto_collection" api:"required"`
	// Whether invoices for this customer should be automatically issued. If true,
	// invoices will be automatically issued. If false, invoices will require manual
	// approval. If null, inherits the account-level setting.
	AutoIssuance bool `json:"auto_issuance" api:"required,nullable"`
	// The customer's current balance in their currency.
	Balance        string         `json:"balance" api:"required"`
	BillingAddress shared.Address `json:"billing_address" api:"required,nullable"`
	CreatedAt      time.Time      `json:"created_at" api:"required" format:"date-time"`
	Currency       string         `json:"currency" api:"required,nullable"`
	// A valid customer email, to be used for notifications. When Orb triggers payment
	// through a payment gateway, this email will be used for any automatically issued
	// receipts.
	Email                  string `json:"email" api:"required"`
	EmailDelivery          bool   `json:"email_delivery" api:"required"`
	ExemptFromAutomatedTax bool   `json:"exempt_from_automated_tax" api:"required,nullable"`
	// An optional user-defined ID for this customer resource, used throughout the
	// system as an alias for this Customer. Use this field to identify a customer by
	// an existing identifier in your system.
	ExternalCustomerID string `json:"external_customer_id" api:"required,nullable"`
	// The hierarchical relationships for this customer.
	Hierarchy CustomerHierarchy `json:"hierarchy" api:"required"`
	// User specified key-value pairs for the resource. If not present, this defaults
	// to an empty dictionary. Individual keys can be removed by setting the value to
	// `null`, and the entire metadata mapping can be cleared by setting `metadata` to
	// `null`.
	Metadata map[string]string `json:"metadata" api:"required"`
	// The full name of the customer
	Name string `json:"name" api:"required"`
	// This is used for creating charges or invoices in an external system via Orb.
	// When not in test mode, the connection must first be configured in the Orb
	// webapp.
	PaymentProvider CustomerPaymentProvider `json:"payment_provider" api:"required,nullable"`
	// The ID of this customer in an external payments solution, such as Stripe. This
	// is used for creating charges or invoices in the external system via Orb.
	PaymentProviderID string `json:"payment_provider_id" api:"required,nullable"`
	// Deprecated. Returns the URL of the most recent non-expired portal link, or null.
	// When the account has opted into customer portal sessions, this field always
	// returns null. Use POST /v1/customers/{id}/portal_sessions to mint short-lived
	// portal session URLs.
	PortalURL       string         `json:"portal_url" api:"required,nullable"`
	ShippingAddress shared.Address `json:"shipping_address" api:"required,nullable"`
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
	TaxID shared.CustomerTaxID `json:"tax_id" api:"required,nullable"`
	// Every tax ID the customer holds. `tax_id` is the first of these by code.
	TaxIDs []shared.CustomerTaxID `json:"tax_ids" api:"required"`
	// A timezone identifier from the IANA timezone database, such as
	// "America/Los_Angeles". This "defaults to your account's timezone if not set.
	// This cannot be changed after customer creation.
	Timezone                    string                              `json:"timezone" api:"required"`
	AccountingSyncConfiguration CustomerAccountingSyncConfiguration `json:"accounting_sync_configuration" api:"nullable"`
	// Whether automatic tax calculation is enabled for this customer. This field is
	// nullable for backwards compatibility but will always return a boolean value.
	AutomaticTaxEnabled bool `json:"automatic_tax_enabled" api:"nullable"`
	// The id of the default billing entity of this customer.
	BillingEntityID string `json:"billing_entity_id" api:"nullable"`
	// A payment method represents a customer's stored payment instrument held with an
	// external payment provider (such as Adyen or Stripe).
	DefaultPaymentMethod CustomerDefaultPaymentMethod `json:"default_payment_method" api:"nullable"`
	// Settings Orb passes to a third-party invoicing provider (currently Stripe
	// Invoicing) when it creates this customer's invoices there. Only used when the
	// customer's `payment_provider` is `stripe_invoice`; it has no effect on invoices
	// issued through Orb Invoicing. Applies to invoices synced after it's set. To
	// limit the payment methods Orb uses when it collects payment itself, use
	// `payment_configuration`.
	InvoicingProviderConfiguration CustomerInvoicingProviderConfiguration `json:"invoicing_provider_configuration" api:"nullable"`
	// Payment configuration for the customer, applicable when using Orb Invoicing with
	// a supported payment provider such as Stripe.
	PaymentConfiguration   CustomerPaymentConfiguration   `json:"payment_configuration" api:"nullable"`
	ReportingConfiguration CustomerReportingConfiguration `json:"reporting_configuration" api:"nullable"`
	JSON                   customerJSON                   `json:"-"`
}

// customerJSON contains the JSON metadata for the struct [Customer]
type customerJSON struct {
	ID                             apijson.Field
	AdditionalEmails               apijson.Field
	AutoCollection                 apijson.Field
	AutoIssuance                   apijson.Field
	Balance                        apijson.Field
	BillingAddress                 apijson.Field
	CreatedAt                      apijson.Field
	Currency                       apijson.Field
	Email                          apijson.Field
	EmailDelivery                  apijson.Field
	ExemptFromAutomatedTax         apijson.Field
	ExternalCustomerID             apijson.Field
	Hierarchy                      apijson.Field
	Metadata                       apijson.Field
	Name                           apijson.Field
	PaymentProvider                apijson.Field
	PaymentProviderID              apijson.Field
	PortalURL                      apijson.Field
	ShippingAddress                apijson.Field
	TaxID                          apijson.Field
	TaxIDs                         apijson.Field
	Timezone                       apijson.Field
	AccountingSyncConfiguration    apijson.Field
	AutomaticTaxEnabled            apijson.Field
	BillingEntityID                apijson.Field
	DefaultPaymentMethod           apijson.Field
	InvoicingProviderConfiguration apijson.Field
	PaymentConfiguration           apijson.Field
	ReportingConfiguration         apijson.Field
	raw                            string
	ExtraFields                    map[string]apijson.Field
}

func (r *Customer) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerJSON) RawJSON() string {
	return r.raw
}

// The hierarchical relationships for this customer.
type CustomerHierarchy struct {
	Children []shared.CustomerMinified `json:"children" api:"required"`
	Parent   shared.CustomerMinified   `json:"parent" api:"required,nullable"`
	JSON     customerHierarchyJSON     `json:"-"`
}

// customerHierarchyJSON contains the JSON metadata for the struct
// [CustomerHierarchy]
type customerHierarchyJSON struct {
	Children    apijson.Field
	Parent      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerHierarchy) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerHierarchyJSON) RawJSON() string {
	return r.raw
}

// This is used for creating charges or invoices in an external system via Orb.
// When not in test mode, the connection must first be configured in the Orb
// webapp.
type CustomerPaymentProvider string

const (
	CustomerPaymentProviderQuickbooks    CustomerPaymentProvider = "quickbooks"
	CustomerPaymentProviderBillCom       CustomerPaymentProvider = "bill.com"
	CustomerPaymentProviderStripeCharge  CustomerPaymentProvider = "stripe_charge"
	CustomerPaymentProviderStripeInvoice CustomerPaymentProvider = "stripe_invoice"
	CustomerPaymentProviderNetsuite      CustomerPaymentProvider = "netsuite"
	CustomerPaymentProviderAdyen         CustomerPaymentProvider = "adyen"
)

func (r CustomerPaymentProvider) IsKnown() bool {
	switch r {
	case CustomerPaymentProviderQuickbooks, CustomerPaymentProviderBillCom, CustomerPaymentProviderStripeCharge, CustomerPaymentProviderStripeInvoice, CustomerPaymentProviderNetsuite, CustomerPaymentProviderAdyen:
		return true
	}
	return false
}

type CustomerAccountingSyncConfiguration struct {
	AccountingProviders []CustomerAccountingSyncConfigurationAccountingProvider `json:"accounting_providers" api:"required"`
	Excluded            bool                                                    `json:"excluded" api:"required"`
	JSON                customerAccountingSyncConfigurationJSON                 `json:"-"`
}

// customerAccountingSyncConfigurationJSON contains the JSON metadata for the
// struct [CustomerAccountingSyncConfiguration]
type customerAccountingSyncConfigurationJSON struct {
	AccountingProviders apijson.Field
	Excluded            apijson.Field
	raw                 string
	ExtraFields         map[string]apijson.Field
}

func (r *CustomerAccountingSyncConfiguration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerAccountingSyncConfigurationJSON) RawJSON() string {
	return r.raw
}

type CustomerAccountingSyncConfigurationAccountingProvider struct {
	ExternalProviderID string                                                             `json:"external_provider_id" api:"required,nullable"`
	ProviderType       CustomerAccountingSyncConfigurationAccountingProvidersProviderType `json:"provider_type" api:"required"`
	JSON               customerAccountingSyncConfigurationAccountingProviderJSON          `json:"-"`
}

// customerAccountingSyncConfigurationAccountingProviderJSON contains the JSON
// metadata for the struct [CustomerAccountingSyncConfigurationAccountingProvider]
type customerAccountingSyncConfigurationAccountingProviderJSON struct {
	ExternalProviderID apijson.Field
	ProviderType       apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CustomerAccountingSyncConfigurationAccountingProvider) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerAccountingSyncConfigurationAccountingProviderJSON) RawJSON() string {
	return r.raw
}

type CustomerAccountingSyncConfigurationAccountingProvidersProviderType string

const (
	CustomerAccountingSyncConfigurationAccountingProvidersProviderTypeQuickbooks CustomerAccountingSyncConfigurationAccountingProvidersProviderType = "quickbooks"
	CustomerAccountingSyncConfigurationAccountingProvidersProviderTypeNetsuite   CustomerAccountingSyncConfigurationAccountingProvidersProviderType = "netsuite"
)

func (r CustomerAccountingSyncConfigurationAccountingProvidersProviderType) IsKnown() bool {
	switch r {
	case CustomerAccountingSyncConfigurationAccountingProvidersProviderTypeQuickbooks, CustomerAccountingSyncConfigurationAccountingProvidersProviderTypeNetsuite:
		return true
	}
	return false
}

// A payment method represents a customer's stored payment instrument held with an
// external payment provider (such as Adyen or Stripe).
type CustomerDefaultPaymentMethod struct {
	// The Orb-assigned unique identifier for the payment method.
	ID string `json:"id" api:"required"`
	// The time at which the payment method was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The ID of the Orb customer this payment method is attached to.
	CustomerID string `json:"customer_id" api:"required"`
	// Whether this is the customer's default payment method on its payment gateway
	// connection.
	Default bool `json:"default" api:"required"`
	// The identifier of this payment method in the external payment provider.
	ExternalPaymentMethodID string `json:"external_payment_method_id" api:"required"`
	// The type of the underlying payment instrument, e.g. `card` or `us_bank_account`.
	PaymentMethodType CustomerDefaultPaymentMethodPaymentMethodType `json:"payment_method_type" api:"required"`
	// The external payment provider this method belongs to, derived from the linked
	// payment gateway connection (e.g. `adyen` or `stripe`). Null if the connection
	// has been removed.
	ProviderType string                           `json:"provider_type" api:"required,nullable"`
	JSON         customerDefaultPaymentMethodJSON `json:"-"`
}

// customerDefaultPaymentMethodJSON contains the JSON metadata for the struct
// [CustomerDefaultPaymentMethod]
type customerDefaultPaymentMethodJSON struct {
	ID                      apijson.Field
	CreatedAt               apijson.Field
	CustomerID              apijson.Field
	Default                 apijson.Field
	ExternalPaymentMethodID apijson.Field
	PaymentMethodType       apijson.Field
	ProviderType            apijson.Field
	raw                     string
	ExtraFields             map[string]apijson.Field
}

func (r *CustomerDefaultPaymentMethod) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerDefaultPaymentMethodJSON) RawJSON() string {
	return r.raw
}

// The type of the underlying payment instrument, e.g. `card` or `us_bank_account`.
type CustomerDefaultPaymentMethodPaymentMethodType string

const (
	CustomerDefaultPaymentMethodPaymentMethodTypeCard          CustomerDefaultPaymentMethodPaymentMethodType = "card"
	CustomerDefaultPaymentMethodPaymentMethodTypeUsBankAccount CustomerDefaultPaymentMethodPaymentMethodType = "us_bank_account"
	CustomerDefaultPaymentMethodPaymentMethodTypeLink          CustomerDefaultPaymentMethodPaymentMethodType = "link"
	CustomerDefaultPaymentMethodPaymentMethodTypeAmazonPay     CustomerDefaultPaymentMethodPaymentMethodType = "amazon_pay"
	CustomerDefaultPaymentMethodPaymentMethodTypeCrypto        CustomerDefaultPaymentMethodPaymentMethodType = "crypto"
)

func (r CustomerDefaultPaymentMethodPaymentMethodType) IsKnown() bool {
	switch r {
	case CustomerDefaultPaymentMethodPaymentMethodTypeCard, CustomerDefaultPaymentMethodPaymentMethodTypeUsBankAccount, CustomerDefaultPaymentMethodPaymentMethodTypeLink, CustomerDefaultPaymentMethodPaymentMethodTypeAmazonPay, CustomerDefaultPaymentMethodPaymentMethodTypeCrypto:
		return true
	}
	return false
}

// Settings Orb passes to a third-party invoicing provider (currently Stripe
// Invoicing) when it creates this customer's invoices there. Only used when the
// customer's `payment_provider` is `stripe_invoice`; it has no effect on invoices
// issued through Orb Invoicing. Applies to invoices synced after it's set. To
// limit the payment methods Orb uses when it collects payment itself, use
// `payment_configuration`.
type CustomerInvoicingProviderConfiguration struct {
	// Settings for each third-party invoicing provider. Each provider can appear at
	// most once.
	InvoicingProviders []CustomerInvoicingProviderConfigurationInvoicingProvider `json:"invoicing_providers"`
	JSON               customerInvoicingProviderConfigurationJSON                `json:"-"`
}

// customerInvoicingProviderConfigurationJSON contains the JSON metadata for the
// struct [CustomerInvoicingProviderConfiguration]
type customerInvoicingProviderConfigurationJSON struct {
	InvoicingProviders apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CustomerInvoicingProviderConfiguration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerInvoicingProviderConfigurationJSON) RawJSON() string {
	return r.raw
}

// Settings for one third-party invoicing provider. A setting left null isn't sent,
// so the provider's own default applies.
type CustomerInvoicingProviderConfigurationInvoicingProvider struct {
	// The third-party invoicing provider these settings are for. `stripe` is Stripe
	// Invoicing.
	ProviderType CustomerInvoicingProviderConfigurationInvoicingProvidersProviderType `json:"provider_type" api:"required"`
	// Up to 4 name-value pairs shown on the Stripe invoice. When unset, Stripe adds
	// the Stripe customer's default custom fields; an empty list sends none.
	CustomFields []CustomerInvoicingProviderConfigurationInvoicingProvidersCustomField `json:"custom_fields" api:"nullable"`
	// Footer text shown on the Stripe invoice.
	Footer string `json:"footer" api:"nullable"`
	// Stripe payment method types offered on the invoice, sent as
	// `payment_settings.payment_method_types`. Not sent when Stripe charges the
	// invoice automatically.
	PaymentMethodTypes []string `json:"payment_method_types" api:"nullable"`
	// ID of the Stripe invoice rendering template to use, sent as
	// `rendering.template`.
	RenderingTemplate string                                                      `json:"rendering_template" api:"nullable"`
	JSON              customerInvoicingProviderConfigurationInvoicingProviderJSON `json:"-"`
}

// customerInvoicingProviderConfigurationInvoicingProviderJSON contains the JSON
// metadata for the struct
// [CustomerInvoicingProviderConfigurationInvoicingProvider]
type customerInvoicingProviderConfigurationInvoicingProviderJSON struct {
	ProviderType       apijson.Field
	CustomFields       apijson.Field
	Footer             apijson.Field
	PaymentMethodTypes apijson.Field
	RenderingTemplate  apijson.Field
	raw                string
	ExtraFields        map[string]apijson.Field
}

func (r *CustomerInvoicingProviderConfigurationInvoicingProvider) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerInvoicingProviderConfigurationInvoicingProviderJSON) RawJSON() string {
	return r.raw
}

// The third-party invoicing provider these settings are for. `stripe` is Stripe
// Invoicing.
type CustomerInvoicingProviderConfigurationInvoicingProvidersProviderType string

const (
	CustomerInvoicingProviderConfigurationInvoicingProvidersProviderTypeStripe CustomerInvoicingProviderConfigurationInvoicingProvidersProviderType = "stripe"
)

func (r CustomerInvoicingProviderConfigurationInvoicingProvidersProviderType) IsKnown() bool {
	switch r {
	case CustomerInvoicingProviderConfigurationInvoicingProvidersProviderTypeStripe:
		return true
	}
	return false
}

type CustomerInvoicingProviderConfigurationInvoicingProvidersCustomField struct {
	// The custom field's label, up to 40 characters.
	Name string `json:"name" api:"required"`
	// The custom field's value, up to 140 characters.
	Value string                                                                  `json:"value" api:"required"`
	JSON  customerInvoicingProviderConfigurationInvoicingProvidersCustomFieldJSON `json:"-"`
}

// customerInvoicingProviderConfigurationInvoicingProvidersCustomFieldJSON contains
// the JSON metadata for the struct
// [CustomerInvoicingProviderConfigurationInvoicingProvidersCustomField]
type customerInvoicingProviderConfigurationInvoicingProvidersCustomFieldJSON struct {
	Name        apijson.Field
	Value       apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerInvoicingProviderConfigurationInvoicingProvidersCustomField) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerInvoicingProviderConfigurationInvoicingProvidersCustomFieldJSON) RawJSON() string {
	return r.raw
}

// Payment configuration for the customer, applicable when using Orb Invoicing with
// a supported payment provider such as Stripe.
type CustomerPaymentConfiguration struct {
	// Provider-specific payment configuration.
	PaymentProviders []CustomerPaymentConfigurationPaymentProvider `json:"payment_providers"`
	JSON             customerPaymentConfigurationJSON              `json:"-"`
}

// customerPaymentConfigurationJSON contains the JSON metadata for the struct
// [CustomerPaymentConfiguration]
type customerPaymentConfigurationJSON struct {
	PaymentProviders apijson.Field
	raw              string
	ExtraFields      map[string]apijson.Field
}

func (r *CustomerPaymentConfiguration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerPaymentConfigurationJSON) RawJSON() string {
	return r.raw
}

type CustomerPaymentConfigurationPaymentProvider struct {
	// The payment provider to configure.
	ProviderType CustomerPaymentConfigurationPaymentProvidersProviderType `json:"provider_type" api:"required"`
	// The ID of a shared payment token granted by an agent to use as the default
	// payment instrument for this customer. When set, auto-collection will use this
	// token instead of the customer's default payment method.
	DefaultSharedPaymentToken string `json:"default_shared_payment_token" api:"nullable"`
	// List of Stripe payment method types to exclude for this customer. Excluded
	// payment methods will not be available for the customer to select during payment,
	// and will not be used for auto-collection. If a customer's default payment method
	// becomes excluded, Orb will attempt to use the next available compatible payment
	// method for auto-collection.
	ExcludedPaymentMethodTypes []string                                        `json:"excluded_payment_method_types"`
	JSON                       customerPaymentConfigurationPaymentProviderJSON `json:"-"`
}

// customerPaymentConfigurationPaymentProviderJSON contains the JSON metadata for
// the struct [CustomerPaymentConfigurationPaymentProvider]
type customerPaymentConfigurationPaymentProviderJSON struct {
	ProviderType               apijson.Field
	DefaultSharedPaymentToken  apijson.Field
	ExcludedPaymentMethodTypes apijson.Field
	raw                        string
	ExtraFields                map[string]apijson.Field
}

func (r *CustomerPaymentConfigurationPaymentProvider) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerPaymentConfigurationPaymentProviderJSON) RawJSON() string {
	return r.raw
}

// The payment provider to configure.
type CustomerPaymentConfigurationPaymentProvidersProviderType string

const (
	CustomerPaymentConfigurationPaymentProvidersProviderTypeStripe CustomerPaymentConfigurationPaymentProvidersProviderType = "stripe"
)

func (r CustomerPaymentConfigurationPaymentProvidersProviderType) IsKnown() bool {
	switch r {
	case CustomerPaymentConfigurationPaymentProvidersProviderTypeStripe:
		return true
	}
	return false
}

type CustomerReportingConfiguration struct {
	Exempt bool                               `json:"exempt" api:"required"`
	JSON   customerReportingConfigurationJSON `json:"-"`
}

// customerReportingConfigurationJSON contains the JSON metadata for the struct
// [CustomerReportingConfiguration]
type customerReportingConfigurationJSON struct {
	Exempt      apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerReportingConfiguration) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerReportingConfigurationJSON) RawJSON() string {
	return r.raw
}

type CustomerHierarchyConfigParam struct {
	// A list of child customer IDs to add to the hierarchy. The desired child
	// customers must not already be part of another hierarchy.
	ChildCustomerIDs param.Field[[]string] `json:"child_customer_ids"`
	// The ID of the parent customer in the hierarchy. The desired parent customer must
	// not be a child of another customer.
	ParentCustomerID param.Field[string] `json:"parent_customer_id"`
}

func (r CustomerHierarchyConfigParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type NewAccountingSyncConfigurationParam struct {
	AccountingProviders param.Field[[]AccountingProviderConfigParam] `json:"accounting_providers"`
	Excluded            param.Field[bool]                            `json:"excluded"`
}

func (r NewAccountingSyncConfigurationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type NewAvalaraTaxConfigurationParam struct {
	TaxExempt   param.Field[bool]                                  `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[NewAvalaraTaxConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool]   `json:"automatic_tax_enabled"`
	TaxExemptionCode    param.Field[string] `json:"tax_exemption_code"`
}

func (r NewAvalaraTaxConfigurationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r NewAvalaraTaxConfigurationParam) implementsCustomerNewParamsTaxConfigurationUnion() {}

func (r NewAvalaraTaxConfigurationParam) implementsCustomerUpdateParamsTaxConfigurationUnion() {}

func (r NewAvalaraTaxConfigurationParam) implementsCustomerUpdateByExternalIDParamsTaxConfigurationUnion() {
}

type NewAvalaraTaxConfigurationTaxProvider string

const (
	NewAvalaraTaxConfigurationTaxProviderAvalara NewAvalaraTaxConfigurationTaxProvider = "avalara"
)

func (r NewAvalaraTaxConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case NewAvalaraTaxConfigurationTaxProviderAvalara:
		return true
	}
	return false
}

type NewReportingConfigurationParam struct {
	Exempt param.Field[bool] `json:"exempt" api:"required"`
}

func (r NewReportingConfigurationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type NewSphereConfigurationParam struct {
	TaxExempt   param.Field[bool]                              `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[NewSphereConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r NewSphereConfigurationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r NewSphereConfigurationParam) implementsCustomerNewParamsTaxConfigurationUnion() {}

func (r NewSphereConfigurationParam) implementsCustomerUpdateParamsTaxConfigurationUnion() {}

func (r NewSphereConfigurationParam) implementsCustomerUpdateByExternalIDParamsTaxConfigurationUnion() {
}

type NewSphereConfigurationTaxProvider string

const (
	NewSphereConfigurationTaxProviderSphere NewSphereConfigurationTaxProvider = "sphere"
)

func (r NewSphereConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case NewSphereConfigurationTaxProviderSphere:
		return true
	}
	return false
}

type NewTaxJarConfigurationParam struct {
	TaxExempt   param.Field[bool]                              `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[NewTaxJarConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r NewTaxJarConfigurationParam) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r NewTaxJarConfigurationParam) implementsCustomerNewParamsTaxConfigurationUnion() {}

func (r NewTaxJarConfigurationParam) implementsCustomerUpdateParamsTaxConfigurationUnion() {}

func (r NewTaxJarConfigurationParam) implementsCustomerUpdateByExternalIDParamsTaxConfigurationUnion() {
}

type NewTaxJarConfigurationTaxProvider string

const (
	NewTaxJarConfigurationTaxProviderTaxjar NewTaxJarConfigurationTaxProvider = "taxjar"
)

func (r NewTaxJarConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case NewTaxJarConfigurationTaxProviderTaxjar:
		return true
	}
	return false
}

type CustomerNewPortalSessionResponse struct {
	ID         string                               `json:"id" api:"required"`
	CreatedAt  time.Time                            `json:"created_at" api:"required" format:"date-time"`
	CustomerID string                               `json:"customer_id" api:"required"`
	ExpiresAt  time.Time                            `json:"expires_at" api:"required,nullable" format:"date-time"`
	URL        string                               `json:"url" api:"required"`
	JSON       customerNewPortalSessionResponseJSON `json:"-"`
}

// customerNewPortalSessionResponseJSON contains the JSON metadata for the struct
// [CustomerNewPortalSessionResponse]
type customerNewPortalSessionResponseJSON struct {
	ID          apijson.Field
	CreatedAt   apijson.Field
	CustomerID  apijson.Field
	ExpiresAt   apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerNewPortalSessionResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerNewPortalSessionResponseJSON) RawJSON() string {
	return r.raw
}

type CustomerNewPortalSessionByExternalIDResponse struct {
	ID         string                                           `json:"id" api:"required"`
	CreatedAt  time.Time                                        `json:"created_at" api:"required" format:"date-time"`
	CustomerID string                                           `json:"customer_id" api:"required"`
	ExpiresAt  time.Time                                        `json:"expires_at" api:"required,nullable" format:"date-time"`
	URL        string                                           `json:"url" api:"required"`
	JSON       customerNewPortalSessionByExternalIDResponseJSON `json:"-"`
}

// customerNewPortalSessionByExternalIDResponseJSON contains the JSON metadata for
// the struct [CustomerNewPortalSessionByExternalIDResponse]
type customerNewPortalSessionByExternalIDResponseJSON struct {
	ID          apijson.Field
	CreatedAt   apijson.Field
	CustomerID  apijson.Field
	ExpiresAt   apijson.Field
	URL         apijson.Field
	raw         string
	ExtraFields map[string]apijson.Field
}

func (r *CustomerNewPortalSessionByExternalIDResponse) UnmarshalJSON(data []byte) (err error) {
	return apijson.UnmarshalRoot(data, r)
}

func (r customerNewPortalSessionByExternalIDResponseJSON) RawJSON() string {
	return r.raw
}

type CustomerNewParams struct {
	// A valid customer email, to be used for notifications. When Orb triggers payment
	// through a payment gateway, this email will be used for any automatically issued
	// receipts.
	Email param.Field[string] `json:"email" api:"required" format:"email"`
	// The full name of the customer
	Name                        param.Field[string]                              `json:"name" api:"required"`
	AccountingSyncConfiguration param.Field[NewAccountingSyncConfigurationParam] `json:"accounting_sync_configuration"`
	// Additional email addresses for this customer. If populated, these email
	// addresses will be CC'd for customer communications. The total number of email
	// addresses (including the primary email) cannot exceed 50.
	AdditionalEmails param.Field[[]string] `json:"additional_emails" format:"email"`
	// Used to determine if invoices for this customer will automatically attempt to
	// charge a saved payment method, if available. This parameter defaults to `True`
	// when a payment provider is provided on customer creation.
	AutoCollection param.Field[bool] `json:"auto_collection"`
	// Used to determine if invoices for this customer will be automatically issued. If
	// true, invoices will be automatically issued. If false, invoices will require
	// manual approval. If `null` is specified, the customer's auto issuance setting
	// will be inherited from the account-level setting.
	AutoIssuance   param.Field[bool]              `json:"auto_issuance"`
	BillingAddress param.Field[AddressInputParam] `json:"billing_address"`
	// The Orb ID of the active billing entity to set as this customer's default
	// entity.
	BillingEntityID param.Field[string] `json:"billing_entity_id"`
	// An ISO 4217 currency string used for the customer's invoices and balance. If not
	// set at creation time, will be set at subscription creation time.
	Currency      param.Field[string] `json:"currency"`
	EmailDelivery param.Field[bool]   `json:"email_delivery"`
	// An optional user-defined ID for this customer resource, used throughout the
	// system as an alias for this Customer. Use this field to identify a customer by
	// an existing identifier in your system.
	ExternalCustomerID param.Field[string] `json:"external_customer_id"`
	// The hierarchical relationships for this customer.
	Hierarchy param.Field[CustomerHierarchyConfigParam] `json:"hierarchy"`
	// Settings Orb passes to a third-party invoicing provider (currently Stripe
	// Invoicing) when it creates this customer's invoices there. Only used when the
	// customer's `payment_provider` is `stripe_invoice`; it has no effect on invoices
	// issued through Orb Invoicing. Applies to invoices synced after it's set. To
	// limit the payment methods Orb uses when it collects payment itself, use
	// `payment_configuration`.
	InvoicingProviderConfiguration param.Field[CustomerNewParamsInvoicingProviderConfiguration] `json:"invoicing_provider_configuration"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// Payment configuration for the customer, applicable when using Orb Invoicing with
	// a supported payment provider such as Stripe.
	PaymentConfiguration param.Field[CustomerNewParamsPaymentConfiguration] `json:"payment_configuration"`
	// This is used for creating charges or invoices in an external system via Orb.
	// When not in test mode, the connection must first be configured in the Orb
	// webapp.
	PaymentProvider param.Field[CustomerNewParamsPaymentProvider] `json:"payment_provider"`
	// The ID of this customer in an external payments solution, such as Stripe. This
	// is used for creating charges or invoices in the external system via Orb.
	PaymentProviderID      param.Field[string]                                 `json:"payment_provider_id"`
	ReportingConfiguration param.Field[NewReportingConfigurationParam]         `json:"reporting_configuration"`
	ShippingAddress        param.Field[AddressInputParam]                      `json:"shipping_address"`
	TaxConfiguration       param.Field[CustomerNewParamsTaxConfigurationUnion] `json:"tax_configuration"`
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
	TaxID param.Field[shared.CustomerTaxIDParam] `json:"tax_id"`
	// Every tax ID for a customer that holds more than one, for example a federal and
	// a provincial registration. Replaces all of the customer's tax IDs when sent;
	// can't be sent with `tax_id`.
	TaxIDs param.Field[[]shared.CustomerTaxIDParam] `json:"tax_ids"`
	// A timezone identifier from the IANA timezone database, such as
	// `"America/Los_Angeles"`. This defaults to your account's timezone if not set.
	// This cannot be changed after customer creation.
	Timezone param.Field[string] `json:"timezone"`
}

func (r CustomerNewParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Settings Orb passes to a third-party invoicing provider (currently Stripe
// Invoicing) when it creates this customer's invoices there. Only used when the
// customer's `payment_provider` is `stripe_invoice`; it has no effect on invoices
// issued through Orb Invoicing. Applies to invoices synced after it's set. To
// limit the payment methods Orb uses when it collects payment itself, use
// `payment_configuration`.
type CustomerNewParamsInvoicingProviderConfiguration struct {
	// Settings for each third-party invoicing provider. Each provider can appear at
	// most once.
	InvoicingProviders param.Field[[]CustomerNewParamsInvoicingProviderConfigurationInvoicingProvider] `json:"invoicing_providers"`
}

func (r CustomerNewParamsInvoicingProviderConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Settings for one third-party invoicing provider. A setting left null isn't sent,
// so the provider's own default applies.
type CustomerNewParamsInvoicingProviderConfigurationInvoicingProvider struct {
	// The third-party invoicing provider these settings are for. `stripe` is Stripe
	// Invoicing.
	ProviderType param.Field[CustomerNewParamsInvoicingProviderConfigurationInvoicingProvidersProviderType] `json:"provider_type" api:"required"`
	// Up to 4 name-value pairs shown on the Stripe invoice. When unset, Stripe adds
	// the Stripe customer's default custom fields; an empty list sends none.
	CustomFields param.Field[[]CustomerNewParamsInvoicingProviderConfigurationInvoicingProvidersCustomField] `json:"custom_fields"`
	// Footer text shown on the Stripe invoice.
	Footer param.Field[string] `json:"footer"`
	// Stripe payment method types offered on the invoice, sent as
	// `payment_settings.payment_method_types`. Not sent when Stripe charges the
	// invoice automatically.
	PaymentMethodTypes param.Field[[]string] `json:"payment_method_types"`
	// ID of the Stripe invoice rendering template to use, sent as
	// `rendering.template`.
	RenderingTemplate param.Field[string] `json:"rendering_template"`
}

func (r CustomerNewParamsInvoicingProviderConfigurationInvoicingProvider) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The third-party invoicing provider these settings are for. `stripe` is Stripe
// Invoicing.
type CustomerNewParamsInvoicingProviderConfigurationInvoicingProvidersProviderType string

const (
	CustomerNewParamsInvoicingProviderConfigurationInvoicingProvidersProviderTypeStripe CustomerNewParamsInvoicingProviderConfigurationInvoicingProvidersProviderType = "stripe"
)

func (r CustomerNewParamsInvoicingProviderConfigurationInvoicingProvidersProviderType) IsKnown() bool {
	switch r {
	case CustomerNewParamsInvoicingProviderConfigurationInvoicingProvidersProviderTypeStripe:
		return true
	}
	return false
}

type CustomerNewParamsInvoicingProviderConfigurationInvoicingProvidersCustomField struct {
	// The custom field's label, up to 40 characters.
	Name param.Field[string] `json:"name" api:"required"`
	// The custom field's value, up to 140 characters.
	Value param.Field[string] `json:"value" api:"required"`
}

func (r CustomerNewParamsInvoicingProviderConfigurationInvoicingProvidersCustomField) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Payment configuration for the customer, applicable when using Orb Invoicing with
// a supported payment provider such as Stripe.
type CustomerNewParamsPaymentConfiguration struct {
	// Provider-specific payment configuration.
	PaymentProviders param.Field[[]CustomerNewParamsPaymentConfigurationPaymentProvider] `json:"payment_providers"`
}

func (r CustomerNewParamsPaymentConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CustomerNewParamsPaymentConfigurationPaymentProvider struct {
	// The payment provider to configure.
	ProviderType param.Field[CustomerNewParamsPaymentConfigurationPaymentProvidersProviderType] `json:"provider_type" api:"required"`
	// The ID of a shared payment token granted by an agent to use as the default
	// payment instrument for this customer. When set, auto-collection will use this
	// token instead of the customer's default payment method.
	DefaultSharedPaymentToken param.Field[string] `json:"default_shared_payment_token"`
	// List of Stripe payment method types to exclude for this customer. Excluded
	// payment methods will not be available for the customer to select during payment,
	// and will not be used for auto-collection. If a customer's default payment method
	// becomes excluded, Orb will attempt to use the next available compatible payment
	// method for auto-collection.
	ExcludedPaymentMethodTypes param.Field[[]string] `json:"excluded_payment_method_types"`
}

func (r CustomerNewParamsPaymentConfigurationPaymentProvider) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The payment provider to configure.
type CustomerNewParamsPaymentConfigurationPaymentProvidersProviderType string

const (
	CustomerNewParamsPaymentConfigurationPaymentProvidersProviderTypeStripe CustomerNewParamsPaymentConfigurationPaymentProvidersProviderType = "stripe"
)

func (r CustomerNewParamsPaymentConfigurationPaymentProvidersProviderType) IsKnown() bool {
	switch r {
	case CustomerNewParamsPaymentConfigurationPaymentProvidersProviderTypeStripe:
		return true
	}
	return false
}

// This is used for creating charges or invoices in an external system via Orb.
// When not in test mode, the connection must first be configured in the Orb
// webapp.
type CustomerNewParamsPaymentProvider string

const (
	CustomerNewParamsPaymentProviderQuickbooks    CustomerNewParamsPaymentProvider = "quickbooks"
	CustomerNewParamsPaymentProviderBillCom       CustomerNewParamsPaymentProvider = "bill.com"
	CustomerNewParamsPaymentProviderStripeCharge  CustomerNewParamsPaymentProvider = "stripe_charge"
	CustomerNewParamsPaymentProviderStripeInvoice CustomerNewParamsPaymentProvider = "stripe_invoice"
	CustomerNewParamsPaymentProviderNetsuite      CustomerNewParamsPaymentProvider = "netsuite"
	CustomerNewParamsPaymentProviderAdyen         CustomerNewParamsPaymentProvider = "adyen"
)

func (r CustomerNewParamsPaymentProvider) IsKnown() bool {
	switch r {
	case CustomerNewParamsPaymentProviderQuickbooks, CustomerNewParamsPaymentProviderBillCom, CustomerNewParamsPaymentProviderStripeCharge, CustomerNewParamsPaymentProviderStripeInvoice, CustomerNewParamsPaymentProviderNetsuite, CustomerNewParamsPaymentProviderAdyen:
		return true
	}
	return false
}

type CustomerNewParamsTaxConfiguration struct {
	TaxExempt   param.Field[bool]                                         `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerNewParamsTaxConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool]   `json:"automatic_tax_enabled"`
	TaxExemptionCode    param.Field[string] `json:"tax_exemption_code"`
}

func (r CustomerNewParamsTaxConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerNewParamsTaxConfiguration) implementsCustomerNewParamsTaxConfigurationUnion() {}

// Satisfied by [NewAvalaraTaxConfigurationParam], [NewTaxJarConfigurationParam],
// [NewSphereConfigurationParam],
// [CustomerNewParamsTaxConfigurationNewNumeralConfiguration],
// [CustomerNewParamsTaxConfigurationNewAnrokConfiguration],
// [CustomerNewParamsTaxConfigurationNewStripeTaxConfiguration],
// [CustomerNewParamsTaxConfigurationNewTaxwireConfiguration],
// [CustomerNewParamsTaxConfiguration].
type CustomerNewParamsTaxConfigurationUnion interface {
	implementsCustomerNewParamsTaxConfigurationUnion()
}

type CustomerNewParamsTaxConfigurationNewNumeralConfiguration struct {
	TaxExempt   param.Field[bool]                                                                `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerNewParamsTaxConfigurationNewNumeralConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerNewParamsTaxConfigurationNewNumeralConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerNewParamsTaxConfigurationNewNumeralConfiguration) implementsCustomerNewParamsTaxConfigurationUnion() {
}

type CustomerNewParamsTaxConfigurationNewNumeralConfigurationTaxProvider string

const (
	CustomerNewParamsTaxConfigurationNewNumeralConfigurationTaxProviderNumeral CustomerNewParamsTaxConfigurationNewNumeralConfigurationTaxProvider = "numeral"
)

func (r CustomerNewParamsTaxConfigurationNewNumeralConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerNewParamsTaxConfigurationNewNumeralConfigurationTaxProviderNumeral:
		return true
	}
	return false
}

type CustomerNewParamsTaxConfigurationNewAnrokConfiguration struct {
	TaxExempt   param.Field[bool]                                                              `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerNewParamsTaxConfigurationNewAnrokConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerNewParamsTaxConfigurationNewAnrokConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerNewParamsTaxConfigurationNewAnrokConfiguration) implementsCustomerNewParamsTaxConfigurationUnion() {
}

type CustomerNewParamsTaxConfigurationNewAnrokConfigurationTaxProvider string

const (
	CustomerNewParamsTaxConfigurationNewAnrokConfigurationTaxProviderAnrok CustomerNewParamsTaxConfigurationNewAnrokConfigurationTaxProvider = "anrok"
)

func (r CustomerNewParamsTaxConfigurationNewAnrokConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerNewParamsTaxConfigurationNewAnrokConfigurationTaxProviderAnrok:
		return true
	}
	return false
}

type CustomerNewParamsTaxConfigurationNewStripeTaxConfiguration struct {
	TaxExempt   param.Field[bool]                                                                  `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerNewParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerNewParamsTaxConfigurationNewStripeTaxConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerNewParamsTaxConfigurationNewStripeTaxConfiguration) implementsCustomerNewParamsTaxConfigurationUnion() {
}

type CustomerNewParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider string

const (
	CustomerNewParamsTaxConfigurationNewStripeTaxConfigurationTaxProviderStripe CustomerNewParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider = "stripe"
)

func (r CustomerNewParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerNewParamsTaxConfigurationNewStripeTaxConfigurationTaxProviderStripe:
		return true
	}
	return false
}

type CustomerNewParamsTaxConfigurationNewTaxwireConfiguration struct {
	TaxExempt   param.Field[bool]                                                                `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerNewParamsTaxConfigurationNewTaxwireConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerNewParamsTaxConfigurationNewTaxwireConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerNewParamsTaxConfigurationNewTaxwireConfiguration) implementsCustomerNewParamsTaxConfigurationUnion() {
}

type CustomerNewParamsTaxConfigurationNewTaxwireConfigurationTaxProvider string

const (
	CustomerNewParamsTaxConfigurationNewTaxwireConfigurationTaxProviderTaxwire CustomerNewParamsTaxConfigurationNewTaxwireConfigurationTaxProvider = "taxwire"
)

func (r CustomerNewParamsTaxConfigurationNewTaxwireConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerNewParamsTaxConfigurationNewTaxwireConfigurationTaxProviderTaxwire:
		return true
	}
	return false
}

type CustomerNewParamsTaxConfigurationTaxProvider string

const (
	CustomerNewParamsTaxConfigurationTaxProviderAvalara CustomerNewParamsTaxConfigurationTaxProvider = "avalara"
	CustomerNewParamsTaxConfigurationTaxProviderTaxjar  CustomerNewParamsTaxConfigurationTaxProvider = "taxjar"
	CustomerNewParamsTaxConfigurationTaxProviderSphere  CustomerNewParamsTaxConfigurationTaxProvider = "sphere"
	CustomerNewParamsTaxConfigurationTaxProviderNumeral CustomerNewParamsTaxConfigurationTaxProvider = "numeral"
	CustomerNewParamsTaxConfigurationTaxProviderAnrok   CustomerNewParamsTaxConfigurationTaxProvider = "anrok"
	CustomerNewParamsTaxConfigurationTaxProviderStripe  CustomerNewParamsTaxConfigurationTaxProvider = "stripe"
	CustomerNewParamsTaxConfigurationTaxProviderTaxwire CustomerNewParamsTaxConfigurationTaxProvider = "taxwire"
)

func (r CustomerNewParamsTaxConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerNewParamsTaxConfigurationTaxProviderAvalara, CustomerNewParamsTaxConfigurationTaxProviderTaxjar, CustomerNewParamsTaxConfigurationTaxProviderSphere, CustomerNewParamsTaxConfigurationTaxProviderNumeral, CustomerNewParamsTaxConfigurationTaxProviderAnrok, CustomerNewParamsTaxConfigurationTaxProviderStripe, CustomerNewParamsTaxConfigurationTaxProviderTaxwire:
		return true
	}
	return false
}

type CustomerUpdateParams struct {
	AccountingSyncConfiguration param.Field[NewAccountingSyncConfigurationParam] `json:"accounting_sync_configuration"`
	// Additional email addresses for this customer. If populated, these email
	// addresses will be CC'd for customer communications. The total number of email
	// addresses (including the primary email) cannot exceed 50.
	AdditionalEmails param.Field[[]string] `json:"additional_emails"`
	// Used to determine if invoices for this customer will automatically attempt to
	// charge a saved payment method, if available. This parameter defaults to `True`
	// when a payment provider is provided on customer creation.
	AutoCollection param.Field[bool] `json:"auto_collection"`
	// Used to determine if invoices for this customer will be automatically issued. If
	// true, invoices will be automatically issued. If false, invoices will require
	// manual approval.If `null` is specified, the customer's auto issuance setting
	// will be inherited from the account-level setting.
	AutoIssuance   param.Field[bool]              `json:"auto_issuance"`
	BillingAddress param.Field[AddressInputParam] `json:"billing_address"`
	// The Orb ID of the active billing entity to set as this customer's default
	// entity. Pass `null` to clear it.
	BillingEntityID param.Field[string] `json:"billing_entity_id"`
	// An ISO 4217 currency string used for the customer's invoices and balance. This
	// can only be set if the customer does not already have a currency configured. If
	// not set at creation or update time, it will be set at subscription creation
	// time.
	Currency param.Field[string] `json:"currency"`
	// The Orb ID of the payment method to set as this customer's default. Pass `null`
	// to clear the customer's default payment method.
	DefaultPaymentMethodID param.Field[string] `json:"default_payment_method_id"`
	// A valid customer email, to be used for invoicing and notifications.
	Email         param.Field[string] `json:"email" format:"email"`
	EmailDelivery param.Field[bool]   `json:"email_delivery"`
	// The external customer ID. This can only be set if the customer has no existing
	// external customer ID. Since this action may change usage quantities for all
	// existing subscriptions, it is disallowed if the customer has issued invoices
	// with usage line items and subject to the same restrictions as backdated
	// subscription creation.
	ExternalCustomerID param.Field[string] `json:"external_customer_id"`
	// The hierarchical relationships for this customer.
	Hierarchy param.Field[CustomerHierarchyConfigParam] `json:"hierarchy"`
	// Settings Orb passes to a third-party invoicing provider (currently Stripe
	// Invoicing) when it creates this customer's invoices there. Only used when the
	// customer's `payment_provider` is `stripe_invoice`; it has no effect on invoices
	// issued through Orb Invoicing. Applies to invoices synced after it's set. To
	// limit the payment methods Orb uses when it collects payment itself, use
	// `payment_configuration`. Replaces the customer's current invoicing provider
	// configuration; pass `null` to clear it.
	InvoicingProviderConfiguration param.Field[CustomerUpdateParamsInvoicingProviderConfiguration] `json:"invoicing_provider_configuration"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// The full name of the customer
	Name param.Field[string] `json:"name"`
	// Payment configuration for the customer, applicable when using Orb Invoicing with
	// a supported payment provider such as Stripe.
	PaymentConfiguration param.Field[CustomerUpdateParamsPaymentConfiguration] `json:"payment_configuration"`
	// This is used for creating charges or invoices in an external system via Orb.
	// When not in test mode:
	//
	//   - the connection must first be configured in the Orb webapp.
	//   - if the provider is an invoicing provider (`stripe_invoice`, `quickbooks`,
	//     `bill.com`, `netsuite`), any product mappings must first be configured with
	//     the Orb team.
	PaymentProvider param.Field[CustomerUpdateParamsPaymentProvider] `json:"payment_provider"`
	// The ID of this customer in an external payments solution, such as Stripe. This
	// is used for creating charges or invoices in the external system via Orb.
	PaymentProviderID      param.Field[string]                                    `json:"payment_provider_id"`
	ReportingConfiguration param.Field[NewReportingConfigurationParam]            `json:"reporting_configuration"`
	ShippingAddress        param.Field[AddressInputParam]                         `json:"shipping_address"`
	TaxConfiguration       param.Field[CustomerUpdateParamsTaxConfigurationUnion] `json:"tax_configuration"`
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
	TaxID param.Field[shared.CustomerTaxIDParam] `json:"tax_id"`
	// Every tax ID for a customer that holds more than one, for example a federal and
	// a provincial registration. Replaces all of the customer's tax IDs when sent;
	// can't be sent with `tax_id`.
	TaxIDs param.Field[[]shared.CustomerTaxIDParam] `json:"tax_ids"`
}

func (r CustomerUpdateParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Settings Orb passes to a third-party invoicing provider (currently Stripe
// Invoicing) when it creates this customer's invoices there. Only used when the
// customer's `payment_provider` is `stripe_invoice`; it has no effect on invoices
// issued through Orb Invoicing. Applies to invoices synced after it's set. To
// limit the payment methods Orb uses when it collects payment itself, use
// `payment_configuration`. Replaces the customer's current invoicing provider
// configuration; pass `null` to clear it.
type CustomerUpdateParamsInvoicingProviderConfiguration struct {
	// Settings for each third-party invoicing provider. Each provider can appear at
	// most once.
	InvoicingProviders param.Field[[]CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvider] `json:"invoicing_providers"`
}

func (r CustomerUpdateParamsInvoicingProviderConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Settings for one third-party invoicing provider. A setting left null isn't sent,
// so the provider's own default applies.
type CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvider struct {
	// The third-party invoicing provider these settings are for. `stripe` is Stripe
	// Invoicing.
	ProviderType param.Field[CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvidersProviderType] `json:"provider_type" api:"required"`
	// Up to 4 name-value pairs shown on the Stripe invoice. When unset, Stripe adds
	// the Stripe customer's default custom fields; an empty list sends none.
	CustomFields param.Field[[]CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvidersCustomField] `json:"custom_fields"`
	// Footer text shown on the Stripe invoice.
	Footer param.Field[string] `json:"footer"`
	// Stripe payment method types offered on the invoice, sent as
	// `payment_settings.payment_method_types`. Not sent when Stripe charges the
	// invoice automatically.
	PaymentMethodTypes param.Field[[]string] `json:"payment_method_types"`
	// ID of the Stripe invoice rendering template to use, sent as
	// `rendering.template`.
	RenderingTemplate param.Field[string] `json:"rendering_template"`
}

func (r CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvider) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The third-party invoicing provider these settings are for. `stripe` is Stripe
// Invoicing.
type CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvidersProviderType string

const (
	CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvidersProviderTypeStripe CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvidersProviderType = "stripe"
)

func (r CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvidersProviderType) IsKnown() bool {
	switch r {
	case CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvidersProviderTypeStripe:
		return true
	}
	return false
}

type CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvidersCustomField struct {
	// The custom field's label, up to 40 characters.
	Name param.Field[string] `json:"name" api:"required"`
	// The custom field's value, up to 140 characters.
	Value param.Field[string] `json:"value" api:"required"`
}

func (r CustomerUpdateParamsInvoicingProviderConfigurationInvoicingProvidersCustomField) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Payment configuration for the customer, applicable when using Orb Invoicing with
// a supported payment provider such as Stripe.
type CustomerUpdateParamsPaymentConfiguration struct {
	// Provider-specific payment configuration.
	PaymentProviders param.Field[[]CustomerUpdateParamsPaymentConfigurationPaymentProvider] `json:"payment_providers"`
}

func (r CustomerUpdateParamsPaymentConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CustomerUpdateParamsPaymentConfigurationPaymentProvider struct {
	// The payment provider to configure.
	ProviderType param.Field[CustomerUpdateParamsPaymentConfigurationPaymentProvidersProviderType] `json:"provider_type" api:"required"`
	// The ID of a shared payment token granted by an agent to use as the default
	// payment instrument for this customer. When set, auto-collection will use this
	// token instead of the customer's default payment method.
	DefaultSharedPaymentToken param.Field[string] `json:"default_shared_payment_token"`
	// List of Stripe payment method types to exclude for this customer. Excluded
	// payment methods will not be available for the customer to select during payment,
	// and will not be used for auto-collection. If a customer's default payment method
	// becomes excluded, Orb will attempt to use the next available compatible payment
	// method for auto-collection.
	ExcludedPaymentMethodTypes param.Field[[]string] `json:"excluded_payment_method_types"`
}

func (r CustomerUpdateParamsPaymentConfigurationPaymentProvider) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The payment provider to configure.
type CustomerUpdateParamsPaymentConfigurationPaymentProvidersProviderType string

const (
	CustomerUpdateParamsPaymentConfigurationPaymentProvidersProviderTypeStripe CustomerUpdateParamsPaymentConfigurationPaymentProvidersProviderType = "stripe"
)

func (r CustomerUpdateParamsPaymentConfigurationPaymentProvidersProviderType) IsKnown() bool {
	switch r {
	case CustomerUpdateParamsPaymentConfigurationPaymentProvidersProviderTypeStripe:
		return true
	}
	return false
}

// This is used for creating charges or invoices in an external system via Orb.
// When not in test mode:
//
//   - the connection must first be configured in the Orb webapp.
//   - if the provider is an invoicing provider (`stripe_invoice`, `quickbooks`,
//     `bill.com`, `netsuite`), any product mappings must first be configured with
//     the Orb team.
type CustomerUpdateParamsPaymentProvider string

const (
	CustomerUpdateParamsPaymentProviderQuickbooks    CustomerUpdateParamsPaymentProvider = "quickbooks"
	CustomerUpdateParamsPaymentProviderBillCom       CustomerUpdateParamsPaymentProvider = "bill.com"
	CustomerUpdateParamsPaymentProviderStripeCharge  CustomerUpdateParamsPaymentProvider = "stripe_charge"
	CustomerUpdateParamsPaymentProviderStripeInvoice CustomerUpdateParamsPaymentProvider = "stripe_invoice"
	CustomerUpdateParamsPaymentProviderNetsuite      CustomerUpdateParamsPaymentProvider = "netsuite"
	CustomerUpdateParamsPaymentProviderAdyen         CustomerUpdateParamsPaymentProvider = "adyen"
)

func (r CustomerUpdateParamsPaymentProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateParamsPaymentProviderQuickbooks, CustomerUpdateParamsPaymentProviderBillCom, CustomerUpdateParamsPaymentProviderStripeCharge, CustomerUpdateParamsPaymentProviderStripeInvoice, CustomerUpdateParamsPaymentProviderNetsuite, CustomerUpdateParamsPaymentProviderAdyen:
		return true
	}
	return false
}

type CustomerUpdateParamsTaxConfiguration struct {
	TaxExempt   param.Field[bool]                                            `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateParamsTaxConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool]   `json:"automatic_tax_enabled"`
	TaxExemptionCode    param.Field[string] `json:"tax_exemption_code"`
}

func (r CustomerUpdateParamsTaxConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateParamsTaxConfiguration) implementsCustomerUpdateParamsTaxConfigurationUnion() {}

// Satisfied by [NewAvalaraTaxConfigurationParam], [NewTaxJarConfigurationParam],
// [NewSphereConfigurationParam],
// [CustomerUpdateParamsTaxConfigurationNewNumeralConfiguration],
// [CustomerUpdateParamsTaxConfigurationNewAnrokConfiguration],
// [CustomerUpdateParamsTaxConfigurationNewStripeTaxConfiguration],
// [CustomerUpdateParamsTaxConfigurationNewTaxwireConfiguration],
// [CustomerUpdateParamsTaxConfiguration].
type CustomerUpdateParamsTaxConfigurationUnion interface {
	implementsCustomerUpdateParamsTaxConfigurationUnion()
}

type CustomerUpdateParamsTaxConfigurationNewNumeralConfiguration struct {
	TaxExempt   param.Field[bool]                                                                   `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateParamsTaxConfigurationNewNumeralConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerUpdateParamsTaxConfigurationNewNumeralConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateParamsTaxConfigurationNewNumeralConfiguration) implementsCustomerUpdateParamsTaxConfigurationUnion() {
}

type CustomerUpdateParamsTaxConfigurationNewNumeralConfigurationTaxProvider string

const (
	CustomerUpdateParamsTaxConfigurationNewNumeralConfigurationTaxProviderNumeral CustomerUpdateParamsTaxConfigurationNewNumeralConfigurationTaxProvider = "numeral"
)

func (r CustomerUpdateParamsTaxConfigurationNewNumeralConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateParamsTaxConfigurationNewNumeralConfigurationTaxProviderNumeral:
		return true
	}
	return false
}

type CustomerUpdateParamsTaxConfigurationNewAnrokConfiguration struct {
	TaxExempt   param.Field[bool]                                                                 `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateParamsTaxConfigurationNewAnrokConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerUpdateParamsTaxConfigurationNewAnrokConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateParamsTaxConfigurationNewAnrokConfiguration) implementsCustomerUpdateParamsTaxConfigurationUnion() {
}

type CustomerUpdateParamsTaxConfigurationNewAnrokConfigurationTaxProvider string

const (
	CustomerUpdateParamsTaxConfigurationNewAnrokConfigurationTaxProviderAnrok CustomerUpdateParamsTaxConfigurationNewAnrokConfigurationTaxProvider = "anrok"
)

func (r CustomerUpdateParamsTaxConfigurationNewAnrokConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateParamsTaxConfigurationNewAnrokConfigurationTaxProviderAnrok:
		return true
	}
	return false
}

type CustomerUpdateParamsTaxConfigurationNewStripeTaxConfiguration struct {
	TaxExempt   param.Field[bool]                                                                     `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerUpdateParamsTaxConfigurationNewStripeTaxConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateParamsTaxConfigurationNewStripeTaxConfiguration) implementsCustomerUpdateParamsTaxConfigurationUnion() {
}

type CustomerUpdateParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider string

const (
	CustomerUpdateParamsTaxConfigurationNewStripeTaxConfigurationTaxProviderStripe CustomerUpdateParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider = "stripe"
)

func (r CustomerUpdateParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateParamsTaxConfigurationNewStripeTaxConfigurationTaxProviderStripe:
		return true
	}
	return false
}

type CustomerUpdateParamsTaxConfigurationNewTaxwireConfiguration struct {
	TaxExempt   param.Field[bool]                                                                   `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateParamsTaxConfigurationNewTaxwireConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerUpdateParamsTaxConfigurationNewTaxwireConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateParamsTaxConfigurationNewTaxwireConfiguration) implementsCustomerUpdateParamsTaxConfigurationUnion() {
}

type CustomerUpdateParamsTaxConfigurationNewTaxwireConfigurationTaxProvider string

const (
	CustomerUpdateParamsTaxConfigurationNewTaxwireConfigurationTaxProviderTaxwire CustomerUpdateParamsTaxConfigurationNewTaxwireConfigurationTaxProvider = "taxwire"
)

func (r CustomerUpdateParamsTaxConfigurationNewTaxwireConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateParamsTaxConfigurationNewTaxwireConfigurationTaxProviderTaxwire:
		return true
	}
	return false
}

type CustomerUpdateParamsTaxConfigurationTaxProvider string

const (
	CustomerUpdateParamsTaxConfigurationTaxProviderAvalara CustomerUpdateParamsTaxConfigurationTaxProvider = "avalara"
	CustomerUpdateParamsTaxConfigurationTaxProviderTaxjar  CustomerUpdateParamsTaxConfigurationTaxProvider = "taxjar"
	CustomerUpdateParamsTaxConfigurationTaxProviderSphere  CustomerUpdateParamsTaxConfigurationTaxProvider = "sphere"
	CustomerUpdateParamsTaxConfigurationTaxProviderNumeral CustomerUpdateParamsTaxConfigurationTaxProvider = "numeral"
	CustomerUpdateParamsTaxConfigurationTaxProviderAnrok   CustomerUpdateParamsTaxConfigurationTaxProvider = "anrok"
	CustomerUpdateParamsTaxConfigurationTaxProviderStripe  CustomerUpdateParamsTaxConfigurationTaxProvider = "stripe"
	CustomerUpdateParamsTaxConfigurationTaxProviderTaxwire CustomerUpdateParamsTaxConfigurationTaxProvider = "taxwire"
)

func (r CustomerUpdateParamsTaxConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateParamsTaxConfigurationTaxProviderAvalara, CustomerUpdateParamsTaxConfigurationTaxProviderTaxjar, CustomerUpdateParamsTaxConfigurationTaxProviderSphere, CustomerUpdateParamsTaxConfigurationTaxProviderNumeral, CustomerUpdateParamsTaxConfigurationTaxProviderAnrok, CustomerUpdateParamsTaxConfigurationTaxProviderStripe, CustomerUpdateParamsTaxConfigurationTaxProviderTaxwire:
		return true
	}
	return false
}

type CustomerListParams struct {
	CreatedAtGt  param.Field[time.Time] `query:"created_at[gt]" format:"date-time"`
	CreatedAtGte param.Field[time.Time] `query:"created_at[gte]" format:"date-time"`
	CreatedAtLt  param.Field[time.Time] `query:"created_at[lt]" format:"date-time"`
	CreatedAtLte param.Field[time.Time] `query:"created_at[lte]" format:"date-time"`
	// Cursor for pagination. This can be populated by the `next_cursor` value returned
	// from the initial request.
	Cursor param.Field[string] `query:"cursor"`
	// The number of items to fetch. Defaults to 20.
	Limit param.Field[int64] `query:"limit"`
}

// URLQuery serializes [CustomerListParams]'s query parameters as `url.Values`.
func (r CustomerListParams) URLQuery() (v url.Values) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type CustomerNewPortalSessionParams struct {
	// Duration in minutes until the portal session expires. Defaults to 60.
	// Maximum 180.
	ExpiresInMinutes param.Field[int64] `json:"expires_in_minutes"`
	// When true (default), creating this session soft-deletes any other active portal
	// sessions for the customer. Set to false to allow concurrent sessions — useful
	// when minting portal links for multiple authenticated end-users at once. The
	// customer's permanent portal link (if any) is never invalidated by this.
	InvalidateExisting param.Field[bool] `json:"invalidate_existing"`
}

func (r CustomerNewPortalSessionParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CustomerNewPortalSessionByExternalIDParams struct {
	// Duration in minutes until the portal session expires. Defaults to 60.
	// Maximum 180.
	ExpiresInMinutes param.Field[int64] `json:"expires_in_minutes"`
	// When true (default), creating this session soft-deletes any other active portal
	// sessions for the customer. Set to false to allow concurrent sessions — useful
	// when minting portal links for multiple authenticated end-users at once. The
	// customer's permanent portal link (if any) is never invalidated by this.
	InvalidateExisting param.Field[bool] `json:"invalidate_existing"`
}

func (r CustomerNewPortalSessionByExternalIDParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CustomerUpdateByExternalIDParams struct {
	AccountingSyncConfiguration param.Field[NewAccountingSyncConfigurationParam] `json:"accounting_sync_configuration"`
	// Additional email addresses for this customer. If populated, these email
	// addresses will be CC'd for customer communications. The total number of email
	// addresses (including the primary email) cannot exceed 50.
	AdditionalEmails param.Field[[]string] `json:"additional_emails"`
	// Used to determine if invoices for this customer will automatically attempt to
	// charge a saved payment method, if available. This parameter defaults to `True`
	// when a payment provider is provided on customer creation.
	AutoCollection param.Field[bool] `json:"auto_collection"`
	// Used to determine if invoices for this customer will be automatically issued. If
	// true, invoices will be automatically issued. If false, invoices will require
	// manual approval.If `null` is specified, the customer's auto issuance setting
	// will be inherited from the account-level setting.
	AutoIssuance   param.Field[bool]              `json:"auto_issuance"`
	BillingAddress param.Field[AddressInputParam] `json:"billing_address"`
	// The Orb ID of the active billing entity to set as this customer's default
	// entity. Pass `null` to clear it.
	BillingEntityID param.Field[string] `json:"billing_entity_id"`
	// An ISO 4217 currency string used for the customer's invoices and balance. This
	// can only be set if the customer does not already have a currency configured. If
	// not set at creation or update time, it will be set at subscription creation
	// time.
	Currency param.Field[string] `json:"currency"`
	// The Orb ID of the payment method to set as this customer's default. Pass `null`
	// to clear the customer's default payment method.
	DefaultPaymentMethodID param.Field[string] `json:"default_payment_method_id"`
	// A valid customer email, to be used for invoicing and notifications.
	Email         param.Field[string] `json:"email" format:"email"`
	EmailDelivery param.Field[bool]   `json:"email_delivery"`
	// The external customer ID. This can only be set if the customer has no existing
	// external customer ID. Since this action may change usage quantities for all
	// existing subscriptions, it is disallowed if the customer has issued invoices
	// with usage line items and subject to the same restrictions as backdated
	// subscription creation.
	ExternalCustomerID param.Field[string] `json:"external_customer_id"`
	// The hierarchical relationships for this customer.
	Hierarchy param.Field[CustomerHierarchyConfigParam] `json:"hierarchy"`
	// Settings Orb passes to a third-party invoicing provider (currently Stripe
	// Invoicing) when it creates this customer's invoices there. Only used when the
	// customer's `payment_provider` is `stripe_invoice`; it has no effect on invoices
	// issued through Orb Invoicing. Applies to invoices synced after it's set. To
	// limit the payment methods Orb uses when it collects payment itself, use
	// `payment_configuration`. Replaces the customer's current invoicing provider
	// configuration; pass `null` to clear it.
	InvoicingProviderConfiguration param.Field[CustomerUpdateByExternalIDParamsInvoicingProviderConfiguration] `json:"invoicing_provider_configuration"`
	// User-specified key/value pairs for the resource. Individual keys can be removed
	// by setting the value to `null`, and the entire metadata mapping can be cleared
	// by setting `metadata` to `null`.
	Metadata param.Field[map[string]string] `json:"metadata"`
	// The full name of the customer
	Name param.Field[string] `json:"name"`
	// Payment configuration for the customer, applicable when using Orb Invoicing with
	// a supported payment provider such as Stripe.
	PaymentConfiguration param.Field[CustomerUpdateByExternalIDParamsPaymentConfiguration] `json:"payment_configuration"`
	// This is used for creating charges or invoices in an external system via Orb.
	// When not in test mode:
	//
	//   - the connection must first be configured in the Orb webapp.
	//   - if the provider is an invoicing provider (`stripe_invoice`, `quickbooks`,
	//     `bill.com`, `netsuite`), any product mappings must first be configured with
	//     the Orb team.
	PaymentProvider param.Field[CustomerUpdateByExternalIDParamsPaymentProvider] `json:"payment_provider"`
	// The ID of this customer in an external payments solution, such as Stripe. This
	// is used for creating charges or invoices in the external system via Orb.
	PaymentProviderID      param.Field[string]                                                `json:"payment_provider_id"`
	ReportingConfiguration param.Field[NewReportingConfigurationParam]                        `json:"reporting_configuration"`
	ShippingAddress        param.Field[AddressInputParam]                                     `json:"shipping_address"`
	TaxConfiguration       param.Field[CustomerUpdateByExternalIDParamsTaxConfigurationUnion] `json:"tax_configuration"`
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
	TaxID param.Field[shared.CustomerTaxIDParam] `json:"tax_id"`
	// Every tax ID for a customer that holds more than one, for example a federal and
	// a provincial registration. Replaces all of the customer's tax IDs when sent;
	// can't be sent with `tax_id`.
	TaxIDs param.Field[[]shared.CustomerTaxIDParam] `json:"tax_ids"`
}

func (r CustomerUpdateByExternalIDParams) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Settings Orb passes to a third-party invoicing provider (currently Stripe
// Invoicing) when it creates this customer's invoices there. Only used when the
// customer's `payment_provider` is `stripe_invoice`; it has no effect on invoices
// issued through Orb Invoicing. Applies to invoices synced after it's set. To
// limit the payment methods Orb uses when it collects payment itself, use
// `payment_configuration`. Replaces the customer's current invoicing provider
// configuration; pass `null` to clear it.
type CustomerUpdateByExternalIDParamsInvoicingProviderConfiguration struct {
	// Settings for each third-party invoicing provider. Each provider can appear at
	// most once.
	InvoicingProviders param.Field[[]CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvider] `json:"invoicing_providers"`
}

func (r CustomerUpdateByExternalIDParamsInvoicingProviderConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Settings for one third-party invoicing provider. A setting left null isn't sent,
// so the provider's own default applies.
type CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvider struct {
	// The third-party invoicing provider these settings are for. `stripe` is Stripe
	// Invoicing.
	ProviderType param.Field[CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvidersProviderType] `json:"provider_type" api:"required"`
	// Up to 4 name-value pairs shown on the Stripe invoice. When unset, Stripe adds
	// the Stripe customer's default custom fields; an empty list sends none.
	CustomFields param.Field[[]CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvidersCustomField] `json:"custom_fields"`
	// Footer text shown on the Stripe invoice.
	Footer param.Field[string] `json:"footer"`
	// Stripe payment method types offered on the invoice, sent as
	// `payment_settings.payment_method_types`. Not sent when Stripe charges the
	// invoice automatically.
	PaymentMethodTypes param.Field[[]string] `json:"payment_method_types"`
	// ID of the Stripe invoice rendering template to use, sent as
	// `rendering.template`.
	RenderingTemplate param.Field[string] `json:"rendering_template"`
}

func (r CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvider) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The third-party invoicing provider these settings are for. `stripe` is Stripe
// Invoicing.
type CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvidersProviderType string

const (
	CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvidersProviderTypeStripe CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvidersProviderType = "stripe"
)

func (r CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvidersProviderType) IsKnown() bool {
	switch r {
	case CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvidersProviderTypeStripe:
		return true
	}
	return false
}

type CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvidersCustomField struct {
	// The custom field's label, up to 40 characters.
	Name param.Field[string] `json:"name" api:"required"`
	// The custom field's value, up to 140 characters.
	Value param.Field[string] `json:"value" api:"required"`
}

func (r CustomerUpdateByExternalIDParamsInvoicingProviderConfigurationInvoicingProvidersCustomField) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// Payment configuration for the customer, applicable when using Orb Invoicing with
// a supported payment provider such as Stripe.
type CustomerUpdateByExternalIDParamsPaymentConfiguration struct {
	// Provider-specific payment configuration.
	PaymentProviders param.Field[[]CustomerUpdateByExternalIDParamsPaymentConfigurationPaymentProvider] `json:"payment_providers"`
}

func (r CustomerUpdateByExternalIDParamsPaymentConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

type CustomerUpdateByExternalIDParamsPaymentConfigurationPaymentProvider struct {
	// The payment provider to configure.
	ProviderType param.Field[CustomerUpdateByExternalIDParamsPaymentConfigurationPaymentProvidersProviderType] `json:"provider_type" api:"required"`
	// The ID of a shared payment token granted by an agent to use as the default
	// payment instrument for this customer. When set, auto-collection will use this
	// token instead of the customer's default payment method.
	DefaultSharedPaymentToken param.Field[string] `json:"default_shared_payment_token"`
	// List of Stripe payment method types to exclude for this customer. Excluded
	// payment methods will not be available for the customer to select during payment,
	// and will not be used for auto-collection. If a customer's default payment method
	// becomes excluded, Orb will attempt to use the next available compatible payment
	// method for auto-collection.
	ExcludedPaymentMethodTypes param.Field[[]string] `json:"excluded_payment_method_types"`
}

func (r CustomerUpdateByExternalIDParamsPaymentConfigurationPaymentProvider) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

// The payment provider to configure.
type CustomerUpdateByExternalIDParamsPaymentConfigurationPaymentProvidersProviderType string

const (
	CustomerUpdateByExternalIDParamsPaymentConfigurationPaymentProvidersProviderTypeStripe CustomerUpdateByExternalIDParamsPaymentConfigurationPaymentProvidersProviderType = "stripe"
)

func (r CustomerUpdateByExternalIDParamsPaymentConfigurationPaymentProvidersProviderType) IsKnown() bool {
	switch r {
	case CustomerUpdateByExternalIDParamsPaymentConfigurationPaymentProvidersProviderTypeStripe:
		return true
	}
	return false
}

// This is used for creating charges or invoices in an external system via Orb.
// When not in test mode:
//
//   - the connection must first be configured in the Orb webapp.
//   - if the provider is an invoicing provider (`stripe_invoice`, `quickbooks`,
//     `bill.com`, `netsuite`), any product mappings must first be configured with
//     the Orb team.
type CustomerUpdateByExternalIDParamsPaymentProvider string

const (
	CustomerUpdateByExternalIDParamsPaymentProviderQuickbooks    CustomerUpdateByExternalIDParamsPaymentProvider = "quickbooks"
	CustomerUpdateByExternalIDParamsPaymentProviderBillCom       CustomerUpdateByExternalIDParamsPaymentProvider = "bill.com"
	CustomerUpdateByExternalIDParamsPaymentProviderStripeCharge  CustomerUpdateByExternalIDParamsPaymentProvider = "stripe_charge"
	CustomerUpdateByExternalIDParamsPaymentProviderStripeInvoice CustomerUpdateByExternalIDParamsPaymentProvider = "stripe_invoice"
	CustomerUpdateByExternalIDParamsPaymentProviderNetsuite      CustomerUpdateByExternalIDParamsPaymentProvider = "netsuite"
	CustomerUpdateByExternalIDParamsPaymentProviderAdyen         CustomerUpdateByExternalIDParamsPaymentProvider = "adyen"
)

func (r CustomerUpdateByExternalIDParamsPaymentProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateByExternalIDParamsPaymentProviderQuickbooks, CustomerUpdateByExternalIDParamsPaymentProviderBillCom, CustomerUpdateByExternalIDParamsPaymentProviderStripeCharge, CustomerUpdateByExternalIDParamsPaymentProviderStripeInvoice, CustomerUpdateByExternalIDParamsPaymentProviderNetsuite, CustomerUpdateByExternalIDParamsPaymentProviderAdyen:
		return true
	}
	return false
}

type CustomerUpdateByExternalIDParamsTaxConfiguration struct {
	TaxExempt   param.Field[bool]                                                        `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool]   `json:"automatic_tax_enabled"`
	TaxExemptionCode    param.Field[string] `json:"tax_exemption_code"`
}

func (r CustomerUpdateByExternalIDParamsTaxConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateByExternalIDParamsTaxConfiguration) implementsCustomerUpdateByExternalIDParamsTaxConfigurationUnion() {
}

// Satisfied by [NewAvalaraTaxConfigurationParam], [NewTaxJarConfigurationParam],
// [NewSphereConfigurationParam],
// [CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfiguration],
// [CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfiguration],
// [CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfiguration],
// [CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfiguration],
// [CustomerUpdateByExternalIDParamsTaxConfiguration].
type CustomerUpdateByExternalIDParamsTaxConfigurationUnion interface {
	implementsCustomerUpdateByExternalIDParamsTaxConfigurationUnion()
}

type CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfiguration struct {
	TaxExempt   param.Field[bool]                                                                               `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfiguration) implementsCustomerUpdateByExternalIDParamsTaxConfigurationUnion() {
}

type CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfigurationTaxProvider string

const (
	CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfigurationTaxProviderNumeral CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfigurationTaxProvider = "numeral"
)

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateByExternalIDParamsTaxConfigurationNewNumeralConfigurationTaxProviderNumeral:
		return true
	}
	return false
}

type CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfiguration struct {
	TaxExempt   param.Field[bool]                                                                             `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfiguration) implementsCustomerUpdateByExternalIDParamsTaxConfigurationUnion() {
}

type CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfigurationTaxProvider string

const (
	CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfigurationTaxProviderAnrok CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfigurationTaxProvider = "anrok"
)

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateByExternalIDParamsTaxConfigurationNewAnrokConfigurationTaxProviderAnrok:
		return true
	}
	return false
}

type CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfiguration struct {
	TaxExempt   param.Field[bool]                                                                                 `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfiguration) implementsCustomerUpdateByExternalIDParamsTaxConfigurationUnion() {
}

type CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider string

const (
	CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfigurationTaxProviderStripe CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider = "stripe"
)

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateByExternalIDParamsTaxConfigurationNewStripeTaxConfigurationTaxProviderStripe:
		return true
	}
	return false
}

type CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfiguration struct {
	TaxExempt   param.Field[bool]                                                                               `json:"tax_exempt" api:"required"`
	TaxProvider param.Field[CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfigurationTaxProvider] `json:"tax_provider" api:"required"`
	// Whether to automatically calculate tax for this customer. When null, inherits
	// from account-level setting. When true or false, overrides the account setting.
	AutomaticTaxEnabled param.Field[bool] `json:"automatic_tax_enabled"`
}

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfiguration) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(r)
}

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfiguration) implementsCustomerUpdateByExternalIDParamsTaxConfigurationUnion() {
}

type CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfigurationTaxProvider string

const (
	CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfigurationTaxProviderTaxwire CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfigurationTaxProvider = "taxwire"
)

func (r CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateByExternalIDParamsTaxConfigurationNewTaxwireConfigurationTaxProviderTaxwire:
		return true
	}
	return false
}

type CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider string

const (
	CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderAvalara CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider = "avalara"
	CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderTaxjar  CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider = "taxjar"
	CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderSphere  CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider = "sphere"
	CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderNumeral CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider = "numeral"
	CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderAnrok   CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider = "anrok"
	CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderStripe  CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider = "stripe"
	CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderTaxwire CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider = "taxwire"
)

func (r CustomerUpdateByExternalIDParamsTaxConfigurationTaxProvider) IsKnown() bool {
	switch r {
	case CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderAvalara, CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderTaxjar, CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderSphere, CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderNumeral, CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderAnrok, CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderStripe, CustomerUpdateByExternalIDParamsTaxConfigurationTaxProviderTaxwire:
		return true
	}
	return false
}
