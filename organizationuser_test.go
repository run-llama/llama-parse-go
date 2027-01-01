// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package llamacloud_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/run-llama/llama-parse-go"
	"github.com/run-llama/llama-parse-go/internal/testutil"
	"github.com/run-llama/llama-parse-go/option"
)

func TestOrganizationUserSetAccessWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := llamacloud.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Organizations.Users.SetAccess(
		context.TODO(),
		"user_id",
		llamacloud.OrganizationUserSetAccessParams{
			OrganizationID:   "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			OrganizationRole: llamacloud.OrganizationUserSetAccessParamsOrganizationRoleViewerV2,
			ProjectRoles: []llamacloud.OrganizationUserSetAccessParamsProjectRole{{
				ProjectID: "9b1f2c3d-4e5f-4a6b-8c7d-0e1f2a3b4c5d",
				Role:      "admin",
			}},
		},
	)
	if err != nil {
		var apierr *llamacloud.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
