package config

import (
	"github.com/crossplane/upjet/v2/pkg/config"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/lansweeper-oss/provider-clickhouse/config/common"
)

var gkvOverrideMap = map[string]schema.GroupVersionKind{
	"clickhouse_api_key":     {Group: "iam", Kind: "APIKey"},
	"clickhouse_clickpipe":   {Group: "clickpipe"},
	"clickhouse_role":        {Group: "iam"},
	"clickhouse_saved_query": {Group: "query", Kind: "SavedQuery"},
	"clickhouse_udf":         {Group: "udf"},
}

func gvkOverride() config.ResourceOption {
	return func(r *config.Resource) {
		if r.ShortGroup == resourcePrefix {
			r.ShortGroup = "clickhouse"
		}
		if gvk, ok := gkvOverrideMap[r.Name]; ok {
			r.ShortGroup = gvk.Group
			if gvk.Kind != "" {
				r.Kind = gvk.Kind
			}
			if gvk.Version != "" {
				r.Version = gvk.Version
			}
		}
	}
}

// addExternalTags registers upjet's tagger for resources whose tags field is a map,
// so they carry the crossplane-* tags defined in upjet.
// Resources with tags as a list (ClickStack Alert, SavedSearch) are left out: the tagger writes a map.
func addExternalTags() config.ResourceOption {
	return func(r *config.Resource) {
		if r.TerraformResource == nil {
			return
		}
		if s, ok := r.TerraformResource.Schema["tags"]; ok && s.Type == sdkschema.TypeMap {
			r.InitializerFns = append(r.InitializerFns, config.TagInitializer)
		}
	}
}

func Configure(p *config.Provider) {
	p.AddResourceConfigurator("clickhouse_clickpipe", func(r *config.Resource) {
		// Upjet only supports primitive types (string, *string, …) as sensitive.
		// The upstream TF provider marks several nested credential blocks as
		// sensitive at the parent level. Clear sensitive on those parent objects
		// so upjet can generate CRDs; leaf string fields keep their own
		// Sensitive flag and become proper SecretRef fields.
		clearSensitiveOnNestedBlocks(r.TerraformResource.Schema)
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
			"source.kafka.reverse_private_endpoint_ids": {
				TerraformName: "clickhouse_clickpipes_reverse_private_endpoint",
			},
			"source.kafka.ssh_key_resource_id": {
				TerraformName: "clickhouse_clickpipes_ssh_key",
			},
			"source.mongodb.ssh_key_resource_id": {
				TerraformName: "clickhouse_clickpipes_ssh_key",
			},
			"source.mysql.ssh_key_resource_id": {
				TerraformName: "clickhouse_clickpipes_ssh_key",
			},
			"source.postgres.ssh_key_resource_id": {
				TerraformName: "clickhouse_clickpipes_ssh_key",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickpipe_cdc_infrastructure", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickpipes_reverse_private_endpoint_custom_private_dns", func(r *config.Resource) {
		r.References = config.References{
			"reverse_private_endpoint_id": {
				TerraformName: "clickhouse_clickpipes_reverse_private_endpoint",
			},
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickpipes_reverse_private_endpoint", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickpipes_ssh_key", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_query_api_endpoint", func(r *config.Resource) {
		r.References = config.References{
			"api_key_ids": {
				TerraformName: "clickhouse_api_key",
			},
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_role_assignment", func(r *config.Resource) {
		r.References = config.References{
			"api_key_ids": {
				TerraformName: "clickhouse_api_key",
			},
			"role_id": {
				TerraformName: "clickhouse_role",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_saved_query", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_postgres_service", func(r *config.Resource) {
		r.References = config.References{
			"read_replica_of": {
				TerraformName: "clickhouse_postgres_service",
			},
			"restore_to_point_in_time.source_id": {
				TerraformName: "clickhouse_postgres_service",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_service", func(r *config.Resource) {
		r.References = config.References{
			"byoc_id": {
				TerraformName: "clickhouse_byoc_infrastructure",
			},
			"query_api_endpoints.api_key_ids": {
				TerraformName: "clickhouse_api_key",
			},
			"warehouse_id": {
				TerraformName: "clickhouse_service",
				Extractor:     `github.com/crossplane/upjet/v2/pkg/resource.ExtractParamPath("warehouse_id",true)`,
			},
		}
		r.LateInitializer = config.LateInitializer{
			// idle_timeout_minutes: the refresh can still see idle scaling on after the spec turned it off.
			// A copied timeout then fails every plan ("must be null if idle_scaling is disabled").
			// num_replicas, min_replicas, max_replicas: the refresh can still see the previous autoscaling mode.
			// A copied value then fails every plan, because each mode rejects the replica fields of the other.
			IgnoredFields: []string{
				"warehouse_id", "backup_configuration", "password", "idle_timeout_minutes",
				"num_replicas", "min_replicas", "max_replicas",
			},
		}
		r.InitializerFns = append(r.InitializerFns,
			common.PasswordGenerator(
				"spec.forProvider.passwordSecretRef",
				"spec.writeConnectionSecretToRef",
			),
		)
		if pw, ok := r.TerraformResource.Schema["password"]; ok {
			pw.Description = "Password for the default ClickHouse user.\n" +
				"When passwordSecretRef is set, that secret is used (Bring Your Own Password).\n" +
				"Otherwise a password is auto-generated and written to writeConnectionSecretToRef."
		}
	})

	p.AddResourceConfigurator("clickhouse_service_clickhouse_settings", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
		r.ExternalName.GetExternalNameFn = getExternalNameFromServiceID()
	})

	p.AddResourceConfigurator("clickhouse_service_jwt_provider", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_service_private_endpoints_attachment", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
		r.ExternalName.GetExternalNameFn = getExternalNameFromServiceID()
	})

	p.AddResourceConfigurator("clickhouse_service_scheduled_scaling", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
		r.ExternalName.GetExternalNameFn = getExternalNameFromServiceID()
	})

	p.AddResourceConfigurator("clickhouse_service_transparent_data_encryption_key_association", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
		r.ExternalName.GetExternalNameFn = getExternalNameFromServiceID()
	})

	p.AddResourceConfigurator("clickhouse_service_upgrade_window", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
		r.ExternalName.GetExternalNameFn = getExternalNameFromServiceID()
	})

	p.AddResourceConfigurator("clickhouse_udf", func(r *config.Resource) {
		// arguments cannot use "name" as the list-map key: it is optional in
		// the generated CRD schema, and Kubernetes requires list-map keys to
		// be required or defaulted. Inject an index key instead so SSA patches
		// merging arguments do not atomically remove the list.
		r.ServerSideApplyMergeStrategies["arguments"] = config.MergeStrategy{
			ListMergeStrategy: config.ListMergeStrategy{
				MergeStrategy: config.ListTypeMap,
				ListMapKeys: config.ListMapKeys{
					InjectedKey: config.InjectedKey{
						Key:          "index",
						DefaultValue: `"0"`,
					},
				},
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_udf_attachment", func(r *config.Resource) {
		r.References = config.References{
			"service_id": {
				TerraformName: "clickhouse_service",
			},
		}
		r.ExternalName.GetExternalNameFn = getExternalNameFromServiceID()
	})

	// ClickStack resources

	p.AddResourceConfigurator("clickhouse_clickstack_alert", func(r *config.Resource) {
		r.References = config.References{
			"saved_search_id": {
				TerraformName: "clickhouse_clickstack_saved_search",
			},
			"channel.webhook_id": {
				TerraformName: "clickhouse_clickstack_webhook",
			},
			"channels.webhook_id": {
				TerraformName: "clickhouse_clickstack_webhook",
			},
			"dashboard_id": {
				TerraformName: "clickhouse_clickstack_dashboard",
			},
			"team": {
				TerraformName: "clickhouse_clickstack_team",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickstack_connection", func(r *config.Resource) {
		r.References = config.References{
			"team": {
				TerraformName: "clickhouse_clickstack_team",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickstack_dashboard", func(r *config.Resource) {
		r.References = config.References{
			"team": {
				TerraformName: "clickhouse_clickstack_team",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickstack_role", func(r *config.Resource) {
		r.References = config.References{
			"team": {
				TerraformName: "clickhouse_clickstack_team",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickstack_saved_search", func(r *config.Resource) {
		r.References = config.References{
			"source_id": {
				TerraformName: "clickhouse_clickstack_source",
			},
			"team": {
				TerraformName: "clickhouse_clickstack_team",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickstack_source", func(r *config.Resource) {
		r.References = config.References{
			"connection_id": {
				TerraformName: "clickhouse_clickstack_connection",
			},
			"log_source_id": {
				TerraformName: "clickhouse_clickstack_source",
			},
			"metric_source_id": {
				TerraformName: "clickhouse_clickstack_source",
			},
			"session_source_id": {
				TerraformName: "clickhouse_clickstack_source",
			},
			"trace_source_id": {
				TerraformName: "clickhouse_clickstack_source",
			},
			"team": {
				TerraformName: "clickhouse_clickstack_team",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickstack_team", func(r *config.Resource) {
		r.References = config.References{
			"default_user_role_id": {
				TerraformName: "clickhouse_clickstack_role",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickstack_team_member", func(r *config.Resource) {
		r.References = config.References{
			"role_id": {
				TerraformName: "clickhouse_clickstack_role",
			},
			"team": {
				TerraformName: "clickhouse_clickstack_team",
			},
		}
	})

	p.AddResourceConfigurator("clickhouse_clickstack_webhook", func(r *config.Resource) {
		r.References = config.References{
			"team": {
				TerraformName: "clickhouse_clickstack_team",
			},
		}
	})
}

// clearSensitiveOnNestedBlocks recursively walks an SDKv2 schema map and
// clears Sensitive on any entry that contains a nested Resource (i.e. is not a
// leaf). Leaf fields retain their Sensitive flag so upjet generates SecretRef
// fields for them. This is needed because upjet panics when a complex/nested
// type is marked sensitive; only primitive types are supported.
func clearSensitiveOnNestedBlocks(m map[string]*sdkschema.Schema) {
	for _, s := range m {
		if s.Elem == nil {
			continue
		}
		r, ok := s.Elem.(*sdkschema.Resource)
		if !ok {
			continue
		}
		s.Sensitive = false
		clearSensitiveOnNestedBlocks(r.Schema)
	}
}
