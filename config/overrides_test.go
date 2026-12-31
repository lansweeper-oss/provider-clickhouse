package config

import (
	"context"
	"testing"

	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

// TestCreateOnlyResourcesAreEmptyBeforeCreate covers the resources whose upstream Read returns its input unchanged.
// Without the check, a state seeded from the spec reads as an existing resource and Create never runs.
func TestCreateOnlyResourcesAreEmptyBeforeCreate(t *testing.T) {
	for name, attr := range map[string]string{
		"clickhouse_byoc_enrollment_token":     "expires_at",
		"clickhouse_byoc_infrastructure_ready": "state",
	} {
		isEmpty := GetProviderNamespaced().Resources[name].TerraformPluginFrameworkIsStateEmptyFn
		require.NotNil(t, isEmpty, name)

		typ := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"byoc_id": tftypes.String, attr: tftypes.String}}
		for value, want := range map[any]bool{nil: true, "set": false} {
			got, err := isEmpty(context.Background(), tftypes.NewValue(typ, map[string]tftypes.Value{
				"byoc_id": tftypes.NewValue(tftypes.String, "byoc"),
				attr:      tftypes.NewValue(tftypes.String, value),
			}), rschema.Schema{})
			require.NoError(t, err)
			require.Equal(t, want, got, "%s with %s = %v", name, attr, value)
		}
	}
}

// TestClickStackAppGetIDFnUsesSentinelBeforeCreate: an empty id would hit the list endpoint.
func TestClickStackAppGetIDFnUsesSentinelBeforeCreate(t *testing.T) {
	getID := ExternalNameConfigs["clickhouse_clickstack_app"].GetIDFn
	for in, want := range map[string]string{
		"":                         clickStackSentinelID,
		"507f1f77bcf86cd799439011": "507f1f77bcf86cd799439011",
	} {
		got, err := getID(context.Background(), in, nil, nil)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
}
