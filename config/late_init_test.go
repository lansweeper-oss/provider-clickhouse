package config

import (
	"testing"

	"github.com/stretchr/testify/require"

	clusterv1alpha1 "github.com/lansweeper-oss/provider-clickhouse/apis/cluster/clickhouse/v1alpha1"
	namespacedv1alpha1 "github.com/lansweeper-oss/provider-clickhouse/apis/namespaced/clickhouse/v1alpha1"
)

// serviceStateIdleScalingOn is the Terraform state of a service that still has idle scaling on:
// the refresh in Observe runs before a change to idle_scaling reaches ClickHouse Cloud.
const serviceStateIdleScalingOn = `{"idle_scaling": true, "idle_timeout_minutes": 15, "release_channel": "default"}`

// TestServiceLateInitializeSkipsIdleTimeoutMinutes asserts that late-initialization does not copy
// idle_timeout_minutes into a spec that turned idle scaling off. The Terraform provider rejects a timeout
// while idle_scaling is false, so the copied value would fail every plan after that.
// Other fields must still be late-initialized.
func TestServiceLateInitializeSkipsIdleTimeoutMinutes(t *testing.T) {
	type lateInitializer interface {
		LateInitialize(attrs []byte) (bool, error)
	}
	idleScalingOff := false

	clusterService := &clusterv1alpha1.Service{}
	clusterService.Spec.ForProvider.IdleScaling = &idleScalingOff
	namespacedService := &namespacedv1alpha1.Service{}
	namespacedService.Spec.ForProvider.IdleScaling = &idleScalingOff

	cases := map[string]struct {
		service            lateInitializer
		idleTimeoutMinutes func() *float64
		releaseChannel     func() *string
	}{
		"Cluster": {
			service:            clusterService,
			idleTimeoutMinutes: func() *float64 { return clusterService.Spec.ForProvider.IdleTimeoutMinutes },
			releaseChannel:     func() *string { return clusterService.Spec.ForProvider.ReleaseChannel },
		},
		"Namespaced": {
			service:            namespacedService,
			idleTimeoutMinutes: func() *float64 { return namespacedService.Spec.ForProvider.IdleTimeoutMinutes },
			releaseChannel:     func() *string { return namespacedService.Spec.ForProvider.ReleaseChannel },
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := tc.service.LateInitialize([]byte(serviceStateIdleScalingOn))
			require.NoError(t, err)
			require.Nil(t, tc.idleTimeoutMinutes(), "idleTimeoutMinutes must not be late-initialized")
			require.NotNil(t, tc.releaseChannel(), "other fields must still be late-initialized")
			require.Equal(t, "default", *tc.releaseChannel())
		})
	}
}

// TestServiceLateInitializeSkipsReplicaFields asserts that late-initialization does not copy the replica fields
// of the previous autoscaling mode into a spec that switched modes. The refresh in Observe runs before the switch
// reaches ClickHouse Cloud, and the Terraform provider rejects the fields of the other mode.
func TestServiceLateInitializeSkipsReplicaFields(t *testing.T) {
	cases := map[string]struct {
		specMode string
		state    string
	}{
		"VerticalToHorizontal": {
			specMode: "horizontal",
			state:    `{"autoscaling_mode": "vertical", "num_replicas": 1, "release_channel": "default"}`,
		},
		"HorizontalToVertical": {
			specMode: "vertical",
			state: `{"autoscaling_mode": "horizontal", "min_replicas": 1, "max_replicas": 3,
				"release_channel": "default"}`,
		},
	}
	for name, tc := range cases {
		t.Run(name+"/Cluster", func(t *testing.T) {
			service := &clusterv1alpha1.Service{}
			service.Spec.ForProvider.AutoscalingMode = &tc.specMode
			_, err := service.LateInitialize([]byte(tc.state))
			require.NoError(t, err)
			params := service.Spec.ForProvider
			require.Nil(t, params.NumReplicas)
			require.Nil(t, params.MinReplicas)
			require.Nil(t, params.MaxReplicas)
			require.NotNil(t, params.ReleaseChannel, "other fields must still be late-initialized")
		})
		t.Run(name+"/Namespaced", func(t *testing.T) {
			service := &namespacedv1alpha1.Service{}
			service.Spec.ForProvider.AutoscalingMode = &tc.specMode
			_, err := service.LateInitialize([]byte(tc.state))
			require.NoError(t, err)
			params := service.Spec.ForProvider
			require.Nil(t, params.NumReplicas)
			require.Nil(t, params.MinReplicas)
			require.Nil(t, params.MaxReplicas)
			require.NotNil(t, params.ReleaseChannel, "other fields must still be late-initialized")
		})
	}
}
