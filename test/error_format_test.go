package test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/atlas-sdk/v20261209001/admin"
)

func TestFormatErrorMessageWithDetails(t *testing.T) {
	const (
		status         = "403"
		path           = "/api/atlas/v2/groups/64b0c7f9e4b0a1b2c3d4e5f6"
		method         = "GET"
		errorCode      = "ATLAS_RESOURCE_POLICIES_VIOLATION_NOT_AUTHORIZED"
		detail         = "Request blocked by Atlas Resource Policies."
		reason         = "Not authorized"
		baseMessage    = `GET /api/atlas/v2/groups/64b0c7f9e4b0a1b2c3d4e5f6: HTTP 403 (Error code: "ATLAS_RESOURCE_POLICIES_VIOLATION_NOT_AUTHORIZED") Detail: Request blocked by Atlas Resource Policies. Reason: Not authorized. Params: [64b0c7f9e4b0a1b2c3d4e5f6], BadRequestDetail: `
		policiesSuffix = `, PoliciesCausingDecision: [{"id":"64b0c7f9e4b0a1b2c3d4e5f7","name":"No production deletes"}]`
	)

	params := []any{"64b0c7f9e4b0a1b2c3d4e5f6"}
	emptyPolicies := []admin.ResourcePolicyReference{}
	policies := []admin.ResourcePolicyReference{
		*admin.NewResourcePolicyReference("64b0c7f9e4b0a1b2c3d4e5f7", "No production deletes"),
	}

	testCases := []struct {
		name                    string
		policiesCausingDecision *[]admin.ResourcePolicyReference
		expected                string
	}{
		{
			name:     "without policiesCausingDecision",
			expected: baseMessage,
		},
		{
			name:                    "with empty policiesCausingDecision",
			policiesCausingDecision: &emptyPolicies,
			expected:                baseMessage,
		},
		{
			name:                    "with policiesCausingDecision",
			policiesCausingDecision: &policies,
			expected:                baseMessage + policiesSuffix,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			errModel := admin.ApiError{
				Detail:                  admin.PtrString(detail),
				ErrorCode:               errorCode,
				Parameters:              &params,
				PoliciesCausingDecision: tc.policiesCausingDecision,
				Reason:                  admin.PtrString(reason),
			}

			got := admin.FormatErrorMessageWithDetails(status, path, method, errModel)
			assert.Equal(t, tc.expected, got)
		})
	}
}
