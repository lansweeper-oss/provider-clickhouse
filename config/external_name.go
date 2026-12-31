package config

import (
	"context"
	"regexp"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/pkg/errors"
)

// getExternalNameFromServiceID returns a GetExternalNameFn that reads
// "service_id" from tfstate. Use for TF resources whose schema does not expose
// an "id" attribute, where upjet's default IDAsExternalName fails post-apply
// with "cannot find id in tfstate".
func getExternalNameFromServiceID() func(map[string]any) (string, error) {
	return func(tfstate map[string]any) (string, error) {
		v, ok := tfstate["service_id"]
		if !ok {
			return "", errors.Errorf("cannot find %s in tfstate", "service_id")
		}
		s, ok := v.(string)
		if !ok {
			return "", errors.Errorf("%s in tfstate is not a string", "service_id")
		}
		return s, nil
	}
}

// sentinelUUID stands in for external-names that are not real ClickHouse Cloud
// ids (empty, or the k8s metadata.name default). It must be a well-formed UUID
// the API will never assign, so the Read returns a clean 404 instead of
// unmarshal errors from list endpoints or 400s that upstream's IsNotFound
// misses. v1 chosen over v7 to avoid collision with API-issued ids.
const sentinelUUID = "00000000-0000-1000-8000-000000000000"

// clickPipeSentinelUUID is the sentinel for ClickPipes: the ClickPipes API
// answers a non-v4 id with 400, not 404, so the v1 sentinel never reads as
// missing there.
const clickPipeSentinelUUID = "00000000-0000-4000-8000-000000000000"

// clickStackSentinelID is the sentinel for ClickStack, whose ids are 24 hex characters.
// An empty id would make the Read call the list endpoint and fail to decode the array.
const clickStackSentinelID = "000000000000000000000000"

// uuidRe matches a canonical UUID. Used to detect a real ClickHouse Cloud
// resource id versus a pre-create placeholder (k8s name or empty).
var uuidRe = regexp.MustCompile(`^[[:xdigit:]]{8}(-[[:xdigit:]]{4}){3}-[[:xdigit:]]{12}$`)

// ExternalNameConfigs contains all external name configurations for this
// provider.
var ExternalNameConfigs = map[string]config.ExternalName{
	// ClickHouse Cloud resources
	"clickhouse_api_key":                                                withSentinelWhenNotUUID(config.IdentifierFromProvider),
	"clickhouse_byoc_enrollment_token":                                  config.IdentifierFromProvider,
	"clickhouse_byoc_infrastructure_ready":                              config.IdentifierFromProvider,
	"clickhouse_byoc_infrastructure":                                    withSentinelWhenNotUUID(config.IdentifierFromProvider),
	"clickhouse_clickpipe_cdc_infrastructure":                           withSentinelWhenNotUUID(config.ParameterAsIdentifier("service_id")),
	"clickhouse_clickpipe":                                              withSentinel(config.IdentifierFromProvider, clickPipeSentinelUUID),
	"clickhouse_clickpipes_reverse_private_endpoint_custom_private_dns": config.IdentifierFromProvider,
	"clickhouse_clickpipes_reverse_private_endpoint":                    config.IdentifierFromProvider,
	"clickhouse_clickpipes_ssh_key":                                     withSentinelWhenNotUUID(config.IdentifierFromProvider),
	"clickhouse_notification_settings":                                  identifierFromParameterOrAnnotation("user_id"),
	"clickhouse_organization_settings":                                  config.IdentifierFromProvider,
	"clickhouse_query_api_endpoint":                                     withSentinelWhenNotUUID(config.IdentifierFromProvider),
	"clickhouse_role_assignment":                                        withSentinelWhenNotUUID(config.ParameterAsIdentifier("role_id")),
	"clickhouse_role":                                                   withSentinelWhenNotUUID(config.IdentifierFromProvider),
	"clickhouse_saved_query":                                            withSentinelWhenNotUUID(config.IdentifierFromProvider),
	"clickhouse_service_clickhouse_settings":                            withSentinelWhenNotUUID(config.ParameterAsIdentifier("service_id")),
	"clickhouse_service_jwt_provider":                                   identifierFromParameter("name"),
	"clickhouse_service_private_endpoints_attachment":                   withSentinelWhenNotUUID(config.ParameterAsIdentifier("service_id")),
	"clickhouse_service_scheduled_scaling":                              withSentinelWhenNotUUID(config.ParameterAsIdentifier("service_id")),
	"clickhouse_service_transparent_data_encryption_key_association":    withSentinelWhenNotUUID(config.ParameterAsIdentifier("service_id")),
	"clickhouse_service_upgrade_window":                                 withSentinelWhenNotUUID(config.ParameterAsIdentifier("service_id")),
	"clickhouse_udf_attachment":                                         withSentinelWhenNotUUID(config.ParameterAsIdentifier("service_id")),
	"clickhouse_udf":                                                    identifierFromParameter("function_name"),
	"clickhouse_service":                                                withSentinelWhenNotUUID(config.IdentifierFromProvider),
	"clickhouse_warehouse":                                              identifierFromParameterOrAnnotation("warehouse_id"),
	// Postgres resources
	"clickhouse_postgres_jwt_provider":                withSentinelWhenNotUUID(config.IdentifierFromProvider),
	"clickhouse_postgres_private_endpoint":            identifierFromParameter("postgres_id"),
	"clickhouse_postgres_private_endpoint_attachment": identifierFromParameter("postgres_id"),
	"clickhouse_postgres_service":                     withSentinelWhenNotUUID(config.IdentifierFromProvider),
	// ClickStack resources
	"clickhouse_clickstack_alert":        config.IdentifierFromProvider,
	"clickhouse_clickstack_app":          withSentinelWhenEmpty(config.IdentifierFromProvider, clickStackSentinelID),
	"clickhouse_clickstack_connection":   config.IdentifierFromProvider,
	"clickhouse_clickstack_dashboard":    config.IdentifierFromProvider,
	"clickhouse_clickstack_role":         config.IdentifierFromProvider,
	"clickhouse_clickstack_saved_search": config.IdentifierFromProvider,
	"clickhouse_clickstack_source":       config.IdentifierFromProvider,
	"clickhouse_clickstack_team":         config.IdentifierFromProvider,
	"clickhouse_clickstack_team_member":  withOptionalPrefix(identifierFromParameterOrAnnotation("email"), "team"),
	"clickhouse_clickstack_webhook":      config.IdentifierFromProvider,
}

// identifierFromParameter returns an ExternalName config that keeps "param" in spec.forProvider
// and mirrors it to the external-name annotation after observe.
// Based on IdentifierFromProvider, but reads "param" from the tfstate.
func identifierFromParameter(param string) config.ExternalName {
	e := config.IdentifierFromProvider
	e.GetExternalNameFn = func(tfstate map[string]any) (string, error) {
		v, ok := tfstate[param]
		if !ok {
			return "", errors.Errorf("cannot find %s in tfstate", param)
		}
		s, ok := v.(string)
		if !ok {
			return "", errors.Errorf("%s in tfstate is not a string", param)
		}
		return s, nil
	}
	return e
}

// withOptionalPrefix wraps an ExternalName so GetIDFn prepends "prefix/" when the given parameter
// is non-empty. Covers resources whose TF import accepts both "value" and "prefix/value" forms.
func withOptionalPrefix(base config.ExternalName, prefixParam string) config.ExternalName {
	parentGetID := base.GetIDFn
	base.GetIDFn = func(ctx context.Context, externalName string, parameters map[string]any, setup map[string]any) (string, error) {
		id, err := parentGetID(ctx, externalName, parameters, setup)
		if err != nil {
			return "", err
		}
		if prefix, _ := parameters[prefixParam].(string); prefix != "" {
			return prefix + "/" + id, nil
		}
		return id, nil
	}
	return base
}

// identifierFromParameterOrAnnotation builds an ExternalName whose GetIDFn
// prefers the named parameter from spec.forProvider, falling back to the
// external-name annotation when the parameter is empty (import scenario).
func identifierFromParameterOrAnnotation(param string) config.ExternalName {
	e := identifierFromParameter(param)
	e.GetIDFn = func(_ context.Context, externalName string, parameters map[string]any, _ map[string]any) (string, error) {
		if v, _ := parameters[param].(string); v != "" {
			return v, nil
		}
		if externalName != "" {
			return externalName, nil
		}
		return "", errors.Errorf("cannot determine ID: neither %s parameter nor external-name annotation is set", param)
	}
	return e
}

// withSentinelWhenNotUUID is withSentinel with the default sentinelUUID.
func withSentinelWhenNotUUID(base config.ExternalName) config.ExternalName {
	return withSentinel(base, sentinelUUID)
}

// withSentinel wraps an ExternalName so GetIDFn returns sentinel whenever the
// parent would return a value that is not a canonical UUID.
// Covers empty (IdentifierFromProvider pre-create) and k8s metadata.name
// fallback (Crossplane default when external-name annotation is unset).
func withSentinel(base config.ExternalName, sentinel string) config.ExternalName {
	parentGetID := base.GetIDFn
	base.GetIDFn = func(ctx context.Context, externalName string, parameters map[string]any, setup map[string]any) (string, error) {
		id, err := parentGetID(ctx, externalName, parameters, setup)
		if err != nil {
			return "", err
		}
		if !uuidRe.MatchString(id) {
			return sentinel, nil
		}
		return id, nil
	}
	return base
}

// withSentinelWhenEmpty wraps an ExternalName so GetIDFn returns sentinel while the resource has no id yet.
func withSentinelWhenEmpty(base config.ExternalName, sentinel string) config.ExternalName {
	parentGetID := base.GetIDFn
	base.GetIDFn = func(ctx context.Context, externalName string, parameters map[string]any, setup map[string]any) (string, error) {
		id, err := parentGetID(ctx, externalName, parameters, setup)
		if err != nil {
			return "", err
		}
		if id == "" {
			return sentinel, nil
		}
		return id, nil
	}
	return base
}

// ExternalNameConfigured returns the list of possible external name
// configurations for this provider.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		l[i] = name
		i++
	}
	return l
}

// ExternalNameConfigurations applies all external name configurations for each
// group resource separately.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}
