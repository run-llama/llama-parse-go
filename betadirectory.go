// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package llamacloud

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/run-llama/llama-parse-go/internal/apijson"
	"github.com/run-llama/llama-parse-go/internal/apiquery"
	"github.com/run-llama/llama-parse-go/internal/requestconfig"
	"github.com/run-llama/llama-parse-go/option"
	"github.com/run-llama/llama-parse-go/packages/pagination"
	"github.com/run-llama/llama-parse-go/packages/param"
	"github.com/run-llama/llama-parse-go/packages/respjson"
)

// BetaDirectoryService contains methods and other services that help with
// interacting with the llama-cloud API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBetaDirectoryService] method instead.
type BetaDirectoryService struct {
	options []option.RequestOption
	Files   BetaDirectoryFileService
}

// NewBetaDirectoryService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewBetaDirectoryService(opts ...option.RequestOption) (r BetaDirectoryService) {
	r = BetaDirectoryService{}
	r.options = opts
	r.Files = NewBetaDirectoryFileService(opts...)
	return
}

// Create a new directory within the specified project.
//
// A connector subscription syncs into at most one directory. Creating a second one
// for the same subscription returns `409` with the existing directory's id in
// `detail.directory_id`. A subscription that is not in the project returns `404`.
func (r *BetaDirectoryService) New(ctx context.Context, params BetaDirectoryNewParams, opts ...option.RequestOption) (res *BetaDirectoryNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "api/v1/beta/directories"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Update directory metadata.
func (r *BetaDirectoryService) Update(ctx context.Context, directoryID string, params BetaDirectoryUpdateParams, opts ...option.RequestOption) (res *BetaDirectoryUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if directoryID == "" {
		err = errors.New("missing required directory_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v1/beta/directories/%s", url.PathEscape(directoryID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// List Directories
func (r *BetaDirectoryService) List(ctx context.Context, query BetaDirectoryListParams, opts ...option.RequestOption) (res *pagination.PaginatedCursor[BetaDirectoryListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "api/v1/beta/directories"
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

// List Directories
func (r *BetaDirectoryService) ListAutoPaging(ctx context.Context, query BetaDirectoryListParams, opts ...option.RequestOption) *pagination.PaginatedCursorAutoPager[BetaDirectoryListResponse] {
	return pagination.NewPaginatedCursorAutoPager(r.List(ctx, query, opts...))
}

// Permanently delete a directory, and the files in it that no other directory or
// index uses.
func (r *BetaDirectoryService) Delete(ctx context.Context, directoryID string, body BetaDirectoryDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if directoryID == "" {
		err = errors.New("missing required directory_id parameter")
		return err
	}
	path := fmt.Sprintf("api/v1/beta/directories/%s", url.PathEscape(directoryID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, nil, opts...)
	return err
}

// Retrieve a directory by its identifier.
func (r *BetaDirectoryService) Get(ctx context.Context, directoryID string, query BetaDirectoryGetParams, opts ...option.RequestOption) (res *BetaDirectoryGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if directoryID == "" {
		err = errors.New("missing required directory_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v1/beta/directories/%s", url.PathEscape(directoryID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// API response schema for a directory.
type BetaDirectoryNewResponse struct {
	// Unique identifier for the directory.
	ID string `json:"id" api:"required"`
	// Human-readable name for the directory.
	Name string `json:"name" api:"required"`
	// Project the directory belongs to.
	ProjectID string `json:"project_id" api:"required"`
	// Connector Subscription whose files sync into this directory. Null for a
	// directory populated by manual uploads.
	ConnectorSubscriptionID string `json:"connector_subscription_id" api:"nullable"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Optional timestamp of when the directory was deleted. Null if not deleted.
	DeletedAt time.Time `json:"deleted_at" api:"nullable" format:"date-time"`
	// Optional description shown to users.
	Description string `json:"description" api:"nullable"`
	// When this directory expires and is eligible for cleanup.
	ExpiresAt time.Time `json:"expires_at" api:"nullable" format:"date-time"`
	// Reserved system-managed metadata.
	SystemMetadata map[string]any `json:"system_metadata" api:"nullable"`
	// Directory type: 'user', 'index', or 'ephemeral'.
	//
	// Any of "ephemeral", "index", "user".
	Type BetaDirectoryNewResponseType `json:"type" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		Name                    respjson.Field
		ProjectID               respjson.Field
		ConnectorSubscriptionID respjson.Field
		CreatedAt               respjson.Field
		DeletedAt               respjson.Field
		Description             respjson.Field
		ExpiresAt               respjson.Field
		SystemMetadata          respjson.Field
		Type                    respjson.Field
		UpdatedAt               respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaDirectoryNewResponse) RawJSON() string { return r.JSON.raw }
func (r *BetaDirectoryNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directory type: 'user', 'index', or 'ephemeral'.
type BetaDirectoryNewResponseType string

const (
	BetaDirectoryNewResponseTypeEphemeral BetaDirectoryNewResponseType = "ephemeral"
	BetaDirectoryNewResponseTypeIndex     BetaDirectoryNewResponseType = "index"
	BetaDirectoryNewResponseTypeUser      BetaDirectoryNewResponseType = "user"
)

// API response schema for a directory.
type BetaDirectoryUpdateResponse struct {
	// Unique identifier for the directory.
	ID string `json:"id" api:"required"`
	// Human-readable name for the directory.
	Name string `json:"name" api:"required"`
	// Project the directory belongs to.
	ProjectID string `json:"project_id" api:"required"`
	// Connector Subscription whose files sync into this directory. Null for a
	// directory populated by manual uploads.
	ConnectorSubscriptionID string `json:"connector_subscription_id" api:"nullable"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Optional timestamp of when the directory was deleted. Null if not deleted.
	DeletedAt time.Time `json:"deleted_at" api:"nullable" format:"date-time"`
	// Optional description shown to users.
	Description string `json:"description" api:"nullable"`
	// When this directory expires and is eligible for cleanup.
	ExpiresAt time.Time `json:"expires_at" api:"nullable" format:"date-time"`
	// Reserved system-managed metadata.
	SystemMetadata map[string]any `json:"system_metadata" api:"nullable"`
	// Directory type: 'user', 'index', or 'ephemeral'.
	//
	// Any of "ephemeral", "index", "user".
	Type BetaDirectoryUpdateResponseType `json:"type" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		Name                    respjson.Field
		ProjectID               respjson.Field
		ConnectorSubscriptionID respjson.Field
		CreatedAt               respjson.Field
		DeletedAt               respjson.Field
		Description             respjson.Field
		ExpiresAt               respjson.Field
		SystemMetadata          respjson.Field
		Type                    respjson.Field
		UpdatedAt               respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaDirectoryUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *BetaDirectoryUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directory type: 'user', 'index', or 'ephemeral'.
type BetaDirectoryUpdateResponseType string

const (
	BetaDirectoryUpdateResponseTypeEphemeral BetaDirectoryUpdateResponseType = "ephemeral"
	BetaDirectoryUpdateResponseTypeIndex     BetaDirectoryUpdateResponseType = "index"
	BetaDirectoryUpdateResponseTypeUser      BetaDirectoryUpdateResponseType = "user"
)

// API response schema for a directory.
type BetaDirectoryListResponse struct {
	// Unique identifier for the directory.
	ID string `json:"id" api:"required"`
	// Human-readable name for the directory.
	Name string `json:"name" api:"required"`
	// Project the directory belongs to.
	ProjectID string `json:"project_id" api:"required"`
	// Connector Subscription whose files sync into this directory. Null for a
	// directory populated by manual uploads.
	ConnectorSubscriptionID string `json:"connector_subscription_id" api:"nullable"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Optional timestamp of when the directory was deleted. Null if not deleted.
	DeletedAt time.Time `json:"deleted_at" api:"nullable" format:"date-time"`
	// Optional description shown to users.
	Description string `json:"description" api:"nullable"`
	// When this directory expires and is eligible for cleanup.
	ExpiresAt time.Time `json:"expires_at" api:"nullable" format:"date-time"`
	// Reserved system-managed metadata.
	SystemMetadata map[string]any `json:"system_metadata" api:"nullable"`
	// Directory type: 'user', 'index', or 'ephemeral'.
	//
	// Any of "ephemeral", "index", "user".
	Type BetaDirectoryListResponseType `json:"type" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		Name                    respjson.Field
		ProjectID               respjson.Field
		ConnectorSubscriptionID respjson.Field
		CreatedAt               respjson.Field
		DeletedAt               respjson.Field
		Description             respjson.Field
		ExpiresAt               respjson.Field
		SystemMetadata          respjson.Field
		Type                    respjson.Field
		UpdatedAt               respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaDirectoryListResponse) RawJSON() string { return r.JSON.raw }
func (r *BetaDirectoryListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directory type: 'user', 'index', or 'ephemeral'.
type BetaDirectoryListResponseType string

const (
	BetaDirectoryListResponseTypeEphemeral BetaDirectoryListResponseType = "ephemeral"
	BetaDirectoryListResponseTypeIndex     BetaDirectoryListResponseType = "index"
	BetaDirectoryListResponseTypeUser      BetaDirectoryListResponseType = "user"
)

// API response schema for a directory.
type BetaDirectoryGetResponse struct {
	// Unique identifier for the directory.
	ID string `json:"id" api:"required"`
	// Human-readable name for the directory.
	Name string `json:"name" api:"required"`
	// Project the directory belongs to.
	ProjectID string `json:"project_id" api:"required"`
	// Connector Subscription whose files sync into this directory. Null for a
	// directory populated by manual uploads.
	ConnectorSubscriptionID string `json:"connector_subscription_id" api:"nullable"`
	// Creation datetime
	CreatedAt time.Time `json:"created_at" api:"nullable" format:"date-time"`
	// Optional timestamp of when the directory was deleted. Null if not deleted.
	DeletedAt time.Time `json:"deleted_at" api:"nullable" format:"date-time"`
	// Optional description shown to users.
	Description string `json:"description" api:"nullable"`
	// When this directory expires and is eligible for cleanup.
	ExpiresAt time.Time `json:"expires_at" api:"nullable" format:"date-time"`
	// Reserved system-managed metadata.
	SystemMetadata map[string]any `json:"system_metadata" api:"nullable"`
	// Directory type: 'user', 'index', or 'ephemeral'.
	//
	// Any of "ephemeral", "index", "user".
	Type BetaDirectoryGetResponseType `json:"type" api:"nullable"`
	// Update datetime
	UpdatedAt time.Time `json:"updated_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		Name                    respjson.Field
		ProjectID               respjson.Field
		ConnectorSubscriptionID respjson.Field
		CreatedAt               respjson.Field
		DeletedAt               respjson.Field
		Description             respjson.Field
		ExpiresAt               respjson.Field
		SystemMetadata          respjson.Field
		Type                    respjson.Field
		UpdatedAt               respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BetaDirectoryGetResponse) RawJSON() string { return r.JSON.raw }
func (r *BetaDirectoryGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Directory type: 'user', 'index', or 'ephemeral'.
type BetaDirectoryGetResponseType string

const (
	BetaDirectoryGetResponseTypeEphemeral BetaDirectoryGetResponseType = "ephemeral"
	BetaDirectoryGetResponseTypeIndex     BetaDirectoryGetResponseType = "index"
	BetaDirectoryGetResponseTypeUser      BetaDirectoryGetResponseType = "user"
)

type BetaDirectoryNewParams struct {
	// Human-readable name for the directory.
	Name           string            `json:"name" api:"required"`
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Connector Subscription whose files sync into this directory. Omit for manual
	// uploads.
	ConnectorSubscriptionID param.Opt[string] `json:"connector_subscription_id,omitzero"`
	// Optional description shown to users.
	Description param.Opt[string] `json:"description,omitzero"`
	// Reserved system-managed metadata.
	SystemMetadata map[string]any `json:"system_metadata,omitzero"`
	// Directory type. Use 'ephemeral' for batch processing with automatic cleanup.
	//
	// Any of "ephemeral", "user".
	Type BetaDirectoryNewParamsType `json:"type,omitzero"`
	paramObj
}

func (r BetaDirectoryNewParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaDirectoryNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaDirectoryNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [BetaDirectoryNewParams]'s query parameters as `url.Values`.
func (r BetaDirectoryNewParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Directory type. Use 'ephemeral' for batch processing with automatic cleanup.
type BetaDirectoryNewParamsType string

const (
	BetaDirectoryNewParamsTypeEphemeral BetaDirectoryNewParamsType = "ephemeral"
	BetaDirectoryNewParamsTypeUser      BetaDirectoryNewParamsType = "user"
)

type BetaDirectoryUpdateParams struct {
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Updated description for the directory.
	Description param.Opt[string] `json:"description,omitzero"`
	// Updated name for the directory.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r BetaDirectoryUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow BetaDirectoryUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BetaDirectoryUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [BetaDirectoryUpdateParams]'s query parameters as
// `url.Values`.
func (r BetaDirectoryUpdateParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BetaDirectoryListParams struct {
	// Directory name to match.
	Name           param.Opt[string] `query:"name,omitzero" json:"-"`
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	PageSize       param.Opt[int64]  `query:"page_size,omitzero" json:"-"`
	PageToken      param.Opt[string] `query:"page_token,omitzero" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Include deleted directories.
	IncludeDeleted param.Opt[bool] `query:"include_deleted,omitzero" json:"-"`
	// Directory type to include.
	//
	// Any of "ephemeral", "index", "user".
	Type BetaDirectoryListParamsType `query:"type,omitzero" json:"-"`
	// Filter by one or more directory types. Repeat the parameter for multiple values.
	//
	// Any of "ephemeral", "index", "user".
	Types []string `query:"types,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BetaDirectoryListParams]'s query parameters as
// `url.Values`.
func (r BetaDirectoryListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Directory type to include.
type BetaDirectoryListParamsType string

const (
	BetaDirectoryListParamsTypeEphemeral BetaDirectoryListParamsType = "ephemeral"
	BetaDirectoryListParamsTypeIndex     BetaDirectoryListParamsType = "index"
	BetaDirectoryListParamsTypeUser      BetaDirectoryListParamsType = "user"
)

type BetaDirectoryDeleteParams struct {
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [BetaDirectoryDeleteParams]'s query parameters as
// `url.Values`.
func (r BetaDirectoryDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BetaDirectoryGetParams struct {
	OrganizationID param.Opt[string] `query:"organization_id,omitzero" format:"uuid" json:"-"`
	ProjectID      param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	paramObj
}

// URLQuery serializes [BetaDirectoryGetParams]'s query parameters as `url.Values`.
func (r BetaDirectoryGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
