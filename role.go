// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package llamacloud

import (
	"context"
	"net/http"
	"slices"

	"github.com/run-llama/llama-parse-go/internal/apijson"
	"github.com/run-llama/llama-parse-go/internal/requestconfig"
	"github.com/run-llama/llama-parse-go/option"
	"github.com/run-llama/llama-parse-go/packages/respjson"
)

// RoleService contains methods and other services that help with interacting with
// the llama-cloud API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRoleService] method instead.
type RoleService struct {
	options []option.RequestOption
}

// NewRoleService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewRoleService(opts ...option.RequestOption) (r RoleService) {
	r = RoleService{}
	r.options = opts
	return
}

// List the roles a grant can hold on an organization or a project, and what each
// allows.
func (r *RoleService) List(ctx context.Context, opts ...option.RequestOption) (res *[]RoleDefinition, err error) {
	opts = slices.Concat(r.options, opts)
	path := "api/v2/roles"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// A role a grant can hold at one scope, and what it allows.
type RoleDefinition struct {
	// Whether new grants may use this role. Older roles are reported but not
	// assignable.
	Assignable bool `json:"assignable" api:"required"`
	// The role's name.
	//
	// Any of "admin", "agent_viewer", "viewer", "viewer_v2".
	Name RoleDefinitionName `json:"name" api:"required"`
	// What a holder of this role may do at this scope.
	//
	// Any of "org:member:manage", "org:read", "org:write", "project:api_key:manage",
	// "project:create", "project:extract:manage", "project:job:write", "project:read",
	// "project:write", "token_vault_app:manage".
	Permissions []string `json:"permissions" api:"required"`
	// Whether the role is held on an organization or a project.
	//
	// Any of "organization", "project".
	ScopeType RoleDefinitionScopeType `json:"scope_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Assignable  respjson.Field
		Name        respjson.Field
		Permissions respjson.Field
		ScopeType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoleDefinition) RawJSON() string { return r.JSON.raw }
func (r *RoleDefinition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The role's name.
type RoleDefinitionName string

const (
	RoleDefinitionNameAdmin       RoleDefinitionName = "admin"
	RoleDefinitionNameAgentViewer RoleDefinitionName = "agent_viewer"
	RoleDefinitionNameViewer      RoleDefinitionName = "viewer"
	RoleDefinitionNameViewerV2    RoleDefinitionName = "viewer_v2"
)

// Whether the role is held on an organization or a project.
type RoleDefinitionScopeType string

const (
	RoleDefinitionScopeTypeOrganization RoleDefinitionScopeType = "organization"
	RoleDefinitionScopeTypeProject      RoleDefinitionScopeType = "project"
)
