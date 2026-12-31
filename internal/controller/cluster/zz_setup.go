// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	enrollmenttoken "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/byoc/enrollmenttoken"
	infrastructure "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/byoc/infrastructure"
	infrastructureready "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/byoc/infrastructureready"
	service "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickhouse/service"
	warehouse "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickhouse/warehouse"
	cdcinfrastructure "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickpipe/cdcinfrastructure"
	clickpipe "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickpipe/clickpipe"
	reverseprivateendpoint "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickpipes/reverseprivateendpoint"
	reverseprivateendpointcustomprivatedns "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickpipes/reverseprivateendpointcustomprivatedns"
	sshkey "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickpipes/sshkey"
	alert "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/alert"
	app "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/app"
	connection "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/connection"
	dashboard "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/dashboard"
	role "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/role"
	savedsearch "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/savedsearch"
	source "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/source"
	team "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/team"
	teammember "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/teammember"
	webhook "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/clickstack/webhook"
	apikey "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/iam/apikey"
	roleiam "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/iam/role"
	settings "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/notification/settings"
	settingsorganization "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/organization/settings"
	jwtprovider "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/postgres/jwtprovider"
	privateendpoint "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/postgres/privateendpoint"
	privateendpointattachment "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/postgres/privateendpointattachment"
	servicepostgres "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/postgres/service"
	providerconfig "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/providerconfig"
	apiendpoint "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/query/apiendpoint"
	savedquery "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/query/savedquery"
	assignment "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/role/assignment"
	clickhousesettings "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/service/clickhousesettings"
	jwtproviderservice "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/service/jwtprovider"
	privateendpointsattachment "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/service/privateendpointsattachment"
	scheduledscaling "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/service/scheduledscaling"
	transparentdataencryptionkeyassociation "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/service/transparentdataencryptionkeyassociation"
	upgradewindow "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/service/upgradewindow"
	attachment "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/udf/attachment"
	udf "github.com/lansweeper-oss/provider-clickhouse/internal/controller/cluster/udf/udf"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		enrollmenttoken.Setup,
		infrastructure.Setup,
		infrastructureready.Setup,
		service.Setup,
		warehouse.Setup,
		cdcinfrastructure.Setup,
		clickpipe.Setup,
		reverseprivateendpoint.Setup,
		reverseprivateendpointcustomprivatedns.Setup,
		sshkey.Setup,
		alert.Setup,
		app.Setup,
		connection.Setup,
		dashboard.Setup,
		role.Setup,
		savedsearch.Setup,
		source.Setup,
		team.Setup,
		teammember.Setup,
		webhook.Setup,
		apikey.Setup,
		roleiam.Setup,
		settings.Setup,
		settingsorganization.Setup,
		jwtprovider.Setup,
		privateendpoint.Setup,
		privateendpointattachment.Setup,
		servicepostgres.Setup,
		providerconfig.Setup,
		apiendpoint.Setup,
		savedquery.Setup,
		assignment.Setup,
		clickhousesettings.Setup,
		jwtproviderservice.Setup,
		privateendpointsattachment.Setup,
		scheduledscaling.Setup,
		transparentdataencryptionkeyassociation.Setup,
		upgradewindow.Setup,
		attachment.Setup,
		udf.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		enrollmenttoken.SetupGated,
		infrastructure.SetupGated,
		infrastructureready.SetupGated,
		service.SetupGated,
		warehouse.SetupGated,
		cdcinfrastructure.SetupGated,
		clickpipe.SetupGated,
		reverseprivateendpoint.SetupGated,
		reverseprivateendpointcustomprivatedns.SetupGated,
		sshkey.SetupGated,
		alert.SetupGated,
		app.SetupGated,
		connection.SetupGated,
		dashboard.SetupGated,
		role.SetupGated,
		savedsearch.SetupGated,
		source.SetupGated,
		team.SetupGated,
		teammember.SetupGated,
		webhook.SetupGated,
		apikey.SetupGated,
		roleiam.SetupGated,
		settings.SetupGated,
		settingsorganization.SetupGated,
		jwtprovider.SetupGated,
		privateendpoint.SetupGated,
		privateendpointattachment.SetupGated,
		servicepostgres.SetupGated,
		providerconfig.SetupGated,
		apiendpoint.SetupGated,
		savedquery.SetupGated,
		assignment.SetupGated,
		clickhousesettings.SetupGated,
		jwtproviderservice.SetupGated,
		privateendpointsattachment.SetupGated,
		scheduledscaling.SetupGated,
		transparentdataencryptionkeyassociation.SetupGated,
		upgradewindow.SetupGated,
		attachment.SetupGated,
		udf.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		enrollmenttoken.SetupWebhookWithManager,
		infrastructure.SetupWebhookWithManager,
		infrastructureready.SetupWebhookWithManager,
		service.SetupWebhookWithManager,
		warehouse.SetupWebhookWithManager,
		cdcinfrastructure.SetupWebhookWithManager,
		clickpipe.SetupWebhookWithManager,
		reverseprivateendpoint.SetupWebhookWithManager,
		reverseprivateendpointcustomprivatedns.SetupWebhookWithManager,
		sshkey.SetupWebhookWithManager,
		alert.SetupWebhookWithManager,
		app.SetupWebhookWithManager,
		connection.SetupWebhookWithManager,
		dashboard.SetupWebhookWithManager,
		role.SetupWebhookWithManager,
		savedsearch.SetupWebhookWithManager,
		source.SetupWebhookWithManager,
		team.SetupWebhookWithManager,
		teammember.SetupWebhookWithManager,
		webhook.SetupWebhookWithManager,
		apikey.SetupWebhookWithManager,
		roleiam.SetupWebhookWithManager,
		settings.SetupWebhookWithManager,
		settingsorganization.SetupWebhookWithManager,
		jwtprovider.SetupWebhookWithManager,
		privateendpoint.SetupWebhookWithManager,
		privateendpointattachment.SetupWebhookWithManager,
		servicepostgres.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		apiendpoint.SetupWebhookWithManager,
		savedquery.SetupWebhookWithManager,
		assignment.SetupWebhookWithManager,
		clickhousesettings.SetupWebhookWithManager,
		jwtproviderservice.SetupWebhookWithManager,
		privateendpointsattachment.SetupWebhookWithManager,
		scheduledscaling.SetupWebhookWithManager,
		transparentdataencryptionkeyassociation.SetupWebhookWithManager,
		upgradewindow.SetupWebhookWithManager,
		attachment.SetupWebhookWithManager,
		udf.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
