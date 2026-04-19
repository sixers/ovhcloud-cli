// SPDX-FileCopyrightText: 2025 OVH SAS <opensource@ovh.net>
//
// SPDX-License-Identifier: Apache-2.0

package account

import (
	_ "embed"
	"fmt"
	"net/url"

	"github.com/ovh/ovhcloud-cli/internal/assets"
	"github.com/ovh/ovhcloud-cli/internal/display"
	filtersLib "github.com/ovh/ovhcloud-cli/internal/filters"
	"github.com/ovh/ovhcloud-cli/internal/flags"
	httpLib "github.com/ovh/ovhcloud-cli/internal/http"
	"github.com/ovh/ovhcloud-cli/internal/services/common"
	"github.com/spf13/cobra"
)

var (
	//go:embed parameter-samples/oauth2-client-create.json
	Oauth2ClientCreateSample string

	//go:embed templates/me.tmpl
	meTemplate string

	//go:embed templates/bill.tmpl
	billTemplate string

	sshKeysColumnsToDisplay = []string{"keyName name", "key"}
	billColumnsToDisplay    = []string{"billId", "category", "date", "orderId", "priceWithTax.text priceWithTax", "pdfUrl"}

	Oauth2ClientSpec struct {
		CallbackUrls []string `json:"callbackUrls,omitempty"`
		Description  string   `json:"description,omitempty"`
		Flow         string   `json:"flow,omitempty"`
		Name         string   `json:"name,omitempty"`
	}

	BillListFilter struct {
		Category string
		DateFrom string
		DateTo   string
		OrderID  int
	}

	BillExportSpec struct {
		ArchiveType string   `json:"archiveType,omitempty"`
		EndDate     string   `json:"endDate,omitempty"`
		IDs         []string `json:"ids,omitempty"`
		StartDate   string   `json:"startDate,omitempty"`
	}
)

func GetMe(_ *cobra.Command, _ []string) {
	common.ManageObjectRequest("/v1/me", "", meTemplate)
}

func ListSSHKeys(_ *cobra.Command, _ []string) {
	common.ManageListRequest("/v1/me/sshKey", "", sshKeysColumnsToDisplay, flags.GenericFilters)
}

func ListBills(_ *cobra.Command, _ []string) {
	query := url.Values{}
	if BillListFilter.Category != "" {
		query.Set("category", BillListFilter.Category)
	}
	if BillListFilter.DateFrom != "" {
		query.Set("date.from", BillListFilter.DateFrom)
	}
	if BillListFilter.DateTo != "" {
		query.Set("date.to", BillListFilter.DateTo)
	}
	if BillListFilter.OrderID > 0 {
		query.Set("orderId", fmt.Sprintf("%d", BillListFilter.OrderID))
	}

	listEndpoint := "/v1/me/bill"
	if encoded := query.Encode(); encoded != "" {
		listEndpoint += "?" + encoded
	}

	ids, err := httpLib.FetchArray(listEndpoint, "")
	if err != nil {
		display.OutputError(&flags.OutputFormatConfig, "failed to fetch results: %s", err)
		return
	}

	bills, err := httpLib.FetchObjectsParallel[map[string]any]("/v1/me/bill/%s", ids, flags.IgnoreErrors)
	if err != nil {
		display.OutputError(&flags.OutputFormatConfig, "failed to fetch results: %s", err)
		return
	}

	bills, err = filtersLib.FilterLines(bills, flags.GenericFilters)
	if err != nil {
		display.OutputError(&flags.OutputFormatConfig, "failed to filter results: %s", err)
		return
	}

	display.RenderTable(bills, billColumnsToDisplay, &flags.OutputFormatConfig)
}

func GetBill(_ *cobra.Command, args []string) {
	common.ManageObjectRequest("/v1/me/bill", args[0], billTemplate)
}

func ExportBills(_ *cobra.Command, _ []string) {
	if BillExportSpec.ArchiveType == "" {
		display.OutputError(&flags.OutputFormatConfig, "archive type is required")
		return
	}

	if err := httpLib.Client.Post("/v1/me/bill/export", BillExportSpec, nil); err != nil {
		display.OutputError(&flags.OutputFormatConfig, "failed to export bills: %s", err)
		return
	}

	display.OutputInfo(&flags.OutputFormatConfig, BillExportSpec, "✅ Bill export requested successfully")
}

func CreateOAuth2Client(cmd *cobra.Command, args []string) {
	client, err := common.CreateResource(
		cmd,
		"/me/api/oauth2/client",
		"/v1/me/api/oauth2/client",
		Oauth2ClientCreateSample,
		Oauth2ClientSpec,
		assets.MeOpenapiSchema,
		[]string{"name", "description", "flow"},
	)
	if err != nil {
		display.OutputError(&flags.OutputFormatConfig, "failed to create OAuth2 client: %s", err)
		return
	}

	display.OutputInfo(
		&flags.OutputFormatConfig,
		client,
		"✅ OAuth2 client created successfully (client ID: %s, client secret: %s)",
		client["clientId"],
		client["clientSecret"],
	)
}

func ListOAuth2Clients(_ *cobra.Command, _ []string) {
	endpoint := "/v1/me/api/oauth2/client"
	common.ManageListRequest(endpoint, "", []string{"clientId", "name", "description", "flow", "createdAt"}, flags.GenericFilters)
}

func GetOauth2Client(cmd *cobra.Command, args []string) {
	common.ManageObjectRequest("/v1/me/api/oauth2/client", args[0], "")
}

func DeleteOauth2Client(_ *cobra.Command, args []string) {
	endpoint := fmt.Sprintf("/v1/me/api/oauth2/client/%s", url.PathEscape(args[0]))

	if err := httpLib.Client.Delete(endpoint, nil); err != nil {
		display.OutputError(&flags.OutputFormatConfig, "failed to delete OAuth2 client: %s", err)
		return
	}

	display.OutputInfo(&flags.OutputFormatConfig, nil, "✅ OAuth2 client '%s' deleted successfully", args[0])
}

func EditOauth2Client(cmd *cobra.Command, args []string) {
	if err := common.EditResource(
		cmd,
		"/me/api/oauth2/client/{clientId}",
		fmt.Sprintf("/v1/me/api/oauth2/client/%s", url.PathEscape(args[0])),
		Oauth2ClientSpec,
		assets.MeOpenapiSchema,
	); err != nil {
		display.OutputError(&flags.OutputFormatConfig, "%s", err)
		return
	}
}
