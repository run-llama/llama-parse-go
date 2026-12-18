// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package llamacloud

import (
	"context"
	"encoding/json"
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

// OrganizationGrantService contains methods and other services that help with
// interacting with the llama-cloud API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationGrantService] method instead.
type OrganizationGrantService struct {
	options []option.RequestOption
}

// NewOrganizationGrantService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewOrganizationGrantService(opts ...option.RequestOption) (r OrganizationGrantService) {
	r = OrganizationGrantService{}
	r.options = opts
	return
}

// Grant a member a role on the organization or one of its projects.
//
// Returns 409 when the member already holds a role at that scope; change that
// grant instead. Needs the `admin` role on the organization: other members get
// 404, as if it didn't exist, and a project-scoped API key gets 403.
func (r *OrganizationGrantService) New(ctx context.Context, organizationID string, body OrganizationGrantNewParams, opts ...option.RequestOption) (res *Grant, err error) {
	opts = slices.Concat(r.options, opts)
	if organizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/organizations/%s/grants", organizationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Change the role a grant holds.
//
// Needs the `admin` role on the organization: other members get 404, as if it
// didn't exist, and a project-scoped API key gets 403.
func (r *OrganizationGrantService) Update(ctx context.Context, grantID string, params OrganizationGrantUpdateParams, opts ...option.RequestOption) (res *Grant, err error) {
	opts = slices.Concat(r.options, opts)
	if params.OrganizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	if grantID == "" {
		err = errors.New("missing required grant_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/organizations/%s/grants/%s", params.OrganizationID, url.PathEscape(grantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// List the grants on an organization and its projects, newest first.
//
// Anyone in the organization can list their own grants (`user_id` set to their ID,
// no `email`). Listing anyone else's needs a role on the organization.
func (r *OrganizationGrantService) List(ctx context.Context, organizationID string, query OrganizationGrantListParams, opts ...option.RequestOption) (res *pagination.PaginatedCursor[Grant], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if organizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/organizations/%s/grants", organizationID)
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

// List the grants on an organization and its projects, newest first.
//
// Anyone in the organization can list their own grants (`user_id` set to their ID,
// no `email`). Listing anyone else's needs a role on the organization.
func (r *OrganizationGrantService) ListAutoPaging(ctx context.Context, organizationID string, query OrganizationGrantListParams, opts ...option.RequestOption) *pagination.PaginatedCursorAutoPager[Grant] {
	return pagination.NewPaginatedCursorAutoPager(r.List(ctx, organizationID, query, opts...))
}

// Delete a grant.
//
// Returns 409 when it is the member's last grant in the organization; remove the
// member instead. Needs the `admin` role on the organization: other members get
// 404, as if it didn't exist, and a project-scoped API key gets 403.
func (r *OrganizationGrantService) Delete(ctx context.Context, grantID string, body OrganizationGrantDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.OrganizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return err
	}
	if grantID == "" {
		err = errors.New("missing required grant_id parameter")
		return err
	}
	path := fmt.Sprintf("api/v2/organizations/%s/grants/%s", body.OrganizationID, url.PathEscape(grantID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// A role one principal holds on an organization or one of its projects.
type Grant struct {
	// The grant's ID.
	ID string `json:"id" api:"required"`
	// When the grant was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Who holds the role.
	Principal GrantPrincipalUnion `json:"principal" api:"required"`
	// The role held.
	//
	// Any of "admin", "agent_viewer", "viewer", "viewer_v2".
	Role GrantRole `json:"role" api:"required"`
	// Where the role is held.
	Scope GrantScopeUnion `json:"scope" api:"required"`
	// When the grant last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Principal   respjson.Field
		Role        respjson.Field
		Scope       respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Grant) RawJSON() string { return r.JSON.raw }
func (r *Grant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GrantPrincipalUnion contains all possible properties and values from
// [InvitePrincipal], [UserPrincipal].
//
// Use the [GrantPrincipalUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type GrantPrincipalUnion struct {
	Email string `json:"email"`
	// Any of "invite", "user".
	Type string `json:"type"`
	// This field is from variant [UserPrincipal].
	UserID string `json:"user_id"`
	JSON   struct {
		Email  respjson.Field
		Type   respjson.Field
		UserID respjson.Field
		raw    string
	} `json:"-"`
}

// anyGrantPrincipal is implemented by each variant of [GrantPrincipalUnion] to add
// type safety for the return type of [GrantPrincipalUnion.AsAny]
type anyGrantPrincipal interface {
	implGrantPrincipalUnion()
}

func (InvitePrincipal) implGrantPrincipalUnion() {}
func (UserPrincipal) implGrantPrincipalUnion()   {}

// Use the following switch statement to find the correct variant
//
//	switch variant := GrantPrincipalUnion.AsAny().(type) {
//	case llamacloud.InvitePrincipal:
//	case llamacloud.UserPrincipal:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u GrantPrincipalUnion) AsAny() anyGrantPrincipal {
	switch u.Type {
	case "invite":
		return u.AsInvite()
	case "user":
		return u.AsUser()
	}
	return nil
}

func (u GrantPrincipalUnion) AsInvite() (v InvitePrincipal) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u GrantPrincipalUnion) AsUser() (v UserPrincipal) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u GrantPrincipalUnion) RawJSON() string { return u.JSON.raw }

func (r *GrantPrincipalUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The role held.
type GrantRole string

const (
	GrantRoleAdmin       GrantRole = "admin"
	GrantRoleAgentViewer GrantRole = "agent_viewer"
	GrantRoleViewer      GrantRole = "viewer"
	GrantRoleViewerV2    GrantRole = "viewer_v2"
)

// GrantScopeUnion contains all possible properties and values from
// [OrganizationScope], [ProjectScope].
//
// Use the [GrantScopeUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type GrantScopeUnion struct {
	// This field is from variant [OrganizationScope].
	OrganizationID string `json:"organization_id"`
	// Any of "organization", "project".
	Type string `json:"type"`
	// This field is from variant [ProjectScope].
	ProjectID string `json:"project_id"`
	JSON      struct {
		OrganizationID respjson.Field
		Type           respjson.Field
		ProjectID      respjson.Field
		raw            string
	} `json:"-"`
}

// anyGrantScope is implemented by each variant of [GrantScopeUnion] to add type
// safety for the return type of [GrantScopeUnion.AsAny]
type anyGrantScope interface {
	implGrantScopeUnion()
}

func (OrganizationScope) implGrantScopeUnion() {}
func (ProjectScope) implGrantScopeUnion()      {}

// Use the following switch statement to find the correct variant
//
//	switch variant := GrantScopeUnion.AsAny().(type) {
//	case llamacloud.OrganizationScope:
//	case llamacloud.ProjectScope:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u GrantScopeUnion) AsAny() anyGrantScope {
	switch u.Type {
	case "organization":
		return u.AsOrganization()
	case "project":
		return u.AsProject()
	}
	return nil
}

func (u GrantScopeUnion) AsOrganization() (v OrganizationScope) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u GrantScopeUnion) AsProject() (v ProjectScope) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u GrantScopeUnion) RawJSON() string { return u.JSON.raw }

func (r *GrantScopeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A pending invitation that holds a grant until someone accepts it.
type InvitePrincipal struct {
	// The email address the invitation was sent to.
	Email string `json:"email" api:"required"`
	// Always `invite`.
	//
	// Any of "invite".
	Type InvitePrincipalType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Email       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InvitePrincipal) RawJSON() string { return r.JSON.raw }
func (r *InvitePrincipal) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `invite`.
type InvitePrincipalType string

const (
	InvitePrincipalTypeInvite InvitePrincipalType = "invite"
)

// A grant held on an organization, which covers its projects as its role allows.
type OrganizationScope struct {
	// The organization's ID.
	OrganizationID string `json:"organization_id" api:"required"`
	// Always `organization`.
	//
	// Any of "organization".
	Type OrganizationScopeType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OrganizationID respjson.Field
		Type           respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationScope) RawJSON() string { return r.JSON.raw }
func (r *OrganizationScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `organization`.
type OrganizationScopeType string

const (
	OrganizationScopeTypeOrganization OrganizationScopeType = "organization"
)

// A grant held on one project.
type ProjectScope struct {
	// The project's ID.
	ProjectID string `json:"project_id" api:"required"`
	// Always `project`.
	//
	// Any of "project".
	Type ProjectScopeType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ProjectID   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ProjectScope) RawJSON() string { return r.JSON.raw }
func (r *ProjectScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `project`.
type ProjectScopeType string

const (
	ProjectScopeTypeProject ProjectScopeType = "project"
)

// A user who holds a grant.
type UserPrincipal struct {
	// The user's ID.
	UserID string `json:"user_id" api:"required"`
	// The user's email address, when known.
	Email string `json:"email" api:"nullable"`
	// Always `user`.
	//
	// Any of "user".
	Type UserPrincipalType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		UserID      respjson.Field
		Email       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UserPrincipal) RawJSON() string { return r.JSON.raw }
func (r *UserPrincipal) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Always `user`.
type UserPrincipalType string

const (
	UserPrincipalTypeUser UserPrincipalType = "user"
)

type OrganizationGrantNewParams struct {
	// The role to grant.
	//
	// Any of "admin", "viewer_v2".
	Role OrganizationGrantNewParamsRole `json:"role,omitzero" api:"required"`
	// A pending invitation's email address. Set this or `user_id`.
	Email param.Opt[string] `json:"email,omitzero"`
	// The project to grant the role on. Omit it to grant the role on the organization.
	ProjectID param.Opt[string] `json:"project_id,omitzero" format:"uuid"`
	// The member to grant the role to. Set this or `email`.
	UserID param.Opt[string] `json:"user_id,omitzero"`
	paramObj
}

func (r OrganizationGrantNewParams) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationGrantNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationGrantNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The role to grant.
type OrganizationGrantNewParamsRole string

const (
	OrganizationGrantNewParamsRoleAdmin    OrganizationGrantNewParamsRole = "admin"
	OrganizationGrantNewParamsRoleViewerV2 OrganizationGrantNewParamsRole = "viewer_v2"
)

type OrganizationGrantUpdateParams struct {
	OrganizationID string `path:"organization_id" api:"required" format:"uuid" json:"-"`
	// The new role.
	//
	// Any of "admin", "viewer_v2".
	Role OrganizationGrantUpdateParamsRole `json:"role,omitzero" api:"required"`
	paramObj
}

func (r OrganizationGrantUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationGrantUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationGrantUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The new role.
type OrganizationGrantUpdateParamsRole string

const (
	OrganizationGrantUpdateParamsRoleAdmin    OrganizationGrantUpdateParamsRole = "admin"
	OrganizationGrantUpdateParamsRoleViewerV2 OrganizationGrantUpdateParamsRole = "viewer_v2"
)

type OrganizationGrantListParams struct {
	// Only this pending invitation's grants.
	Email param.Opt[string] `query:"email,omitzero" json:"-"`
	// Cursor from the previous page's `next_page_token`.
	PageToken param.Opt[string] `query:"page_token,omitzero" json:"-"`
	// Only grants on this project.
	ProjectID param.Opt[string] `query:"project_id,omitzero" format:"uuid" json:"-"`
	// Only this user's grants.
	UserID param.Opt[string] `query:"user_id,omitzero" json:"-"`
	// Include `total_size`, the count of matching items. Adds latency, so leave it off
	// unless you need it.
	IncludeTotal param.Opt[bool] `query:"include_total,omitzero" json:"-"`
	// Number of items per page
	PageSize param.Opt[int64] `query:"page_size,omitzero" json:"-"`
	// Only grants on the organization, or only grants on its projects.
	//
	// Any of "organization", "project".
	ScopeType OrganizationGrantListParamsScopeType `query:"scope_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OrganizationGrantListParams]'s query parameters as
// `url.Values`.
func (r OrganizationGrantListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only grants on the organization, or only grants on its projects.
type OrganizationGrantListParamsScopeType string

const (
	OrganizationGrantListParamsScopeTypeOrganization OrganizationGrantListParamsScopeType = "organization"
	OrganizationGrantListParamsScopeTypeProject      OrganizationGrantListParamsScopeType = "project"
)

type OrganizationGrantDeleteParams struct {
	OrganizationID string `path:"organization_id" api:"required" format:"uuid" json:"-"`
	paramObj
}
