// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package llamacloud

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/run-llama/llama-parse-go/internal/apijson"
	"github.com/run-llama/llama-parse-go/internal/requestconfig"
	"github.com/run-llama/llama-parse-go/option"
	"github.com/run-llama/llama-parse-go/packages/param"
	"github.com/run-llama/llama-parse-go/packages/respjson"
)

// OrganizationUserService contains methods and other services that help with
// interacting with the llama-cloud API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationUserService] method instead.
type OrganizationUserService struct {
	options []option.RequestOption
}

// NewOrganizationUserService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewOrganizationUserService(opts ...option.RequestOption) (r OrganizationUserService) {
	r = OrganizationUserService{}
	r.options = opts
	return
}

// Set every role a member holds in the organization, replacing the ones they hold
// now.
//
// The changes apply together or not at all. Returns the member's grants
// afterwards. Needs the `admin` role on the organization: other members get 404,
// as if it didn't exist, and a project-scoped API key gets 403.
func (r *OrganizationUserService) SetAccess(ctx context.Context, userID string, params OrganizationUserSetAccessParams, opts ...option.RequestOption) (res *MemberAccess, err error) {
	opts = slices.Concat(r.options, opts)
	if params.OrganizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	if userID == "" {
		err = errors.New("missing required user_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("api/v2/organizations/%s/users/%s/access", params.OrganizationID, url.PathEscape(userID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// The grants a member holds in an organization after their access was set.
type MemberAccess struct {
	// The member's grants, newest first: one per role in the request, so at most 1001.
	Grants []Grant `json:"grants" api:"required"`
	// The member's user ID.
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Grants      respjson.Field
		UserID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemberAccess) RawJSON() string { return r.JSON.raw }
func (r *MemberAccess) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationUserSetAccessParams struct {
	OrganizationID string `path:"organization_id" api:"required" format:"uuid" json:"-"`
	// The member's role on the organization, which covers its projects as the role
	// allows. Omit it to give project roles only.
	//
	// Any of "admin", "viewer_v2".
	OrganizationRole OrganizationUserSetAccessParamsOrganizationRole `json:"organization_role,omitzero"`
	// The member's role on each project, beside any organization role.
	ProjectRoles []OrganizationUserSetAccessParamsProjectRole `json:"project_roles,omitzero"`
	paramObj
}

func (r OrganizationUserSetAccessParams) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationUserSetAccessParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationUserSetAccessParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The member's role on the organization, which covers its projects as the role
// allows. Omit it to give project roles only.
type OrganizationUserSetAccessParamsOrganizationRole string

const (
	OrganizationUserSetAccessParamsOrganizationRoleAdmin    OrganizationUserSetAccessParamsOrganizationRole = "admin"
	OrganizationUserSetAccessParamsOrganizationRoleViewerV2 OrganizationUserSetAccessParamsOrganizationRole = "viewer_v2"
)

// A member's role on one project.
//
// The properties ProjectID, Role are required.
type OrganizationUserSetAccessParamsProjectRole struct {
	// The project's ID.
	ProjectID string `json:"project_id" api:"required" format:"uuid"`
	// The role on that project.
	//
	// Any of "admin", "viewer_v2".
	Role string `json:"role,omitzero" api:"required"`
	paramObj
}

func (r OrganizationUserSetAccessParamsProjectRole) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationUserSetAccessParamsProjectRole
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationUserSetAccessParamsProjectRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[OrganizationUserSetAccessParamsProjectRole](
		"role", "admin", "viewer_v2",
	)
}
