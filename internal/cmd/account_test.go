// SPDX-FileCopyrightText: 2025 OVH SAS <opensource@ovh.net>
//
// SPDX-License-Identifier: Apache-2.0

package cmd_test

import (
	"encoding/json"
	"net/http"

	"github.com/jarcoal/httpmock"
	"github.com/maxatome/go-testdeep/td"
	"github.com/maxatome/tdhttpmock"
	"github.com/ovh/ovhcloud-cli/internal/cmd"
)

func (ms *MockSuite) TestOauth2ClientCreateCmd(assert, require *td.T) {
	httpmock.RegisterMatcherResponder(http.MethodPost,
		"https://eu.api.ovh.com/v1/me/api/oauth2/client",
		tdhttpmock.JSONBody(td.JSON(`
			{
				"callbackUrls": [
					"https://example.com/callback"
				],
				"description": "Test OAuth2 client",
				"flow": "AUTHORIZATION_CODE",
				"name": "test-client"
			}`),
		),
		httpmock.NewStringResponder(200, `{"clientId": "client-12345", "clientSecret": "sicrette"}`),
	)

	out, err := cmd.Execute("account", "api", "oauth2", "client", "create", "--name", "test-client",
		"--flow", "AUTHORIZATION_CODE", "--callback-urls", "https://example.com/callback",
		"--description", "Test OAuth2 client", "-o", "json")
	require.CmpNoError(err)
	assert.Cmp(json.RawMessage(out), td.JSON(`
		{
			"message": "✅ OAuth2 client created successfully (client ID: client-12345, client secret: sicrette)",
			"details": {
				"clientId": "client-12345",
				"clientSecret": "sicrette"
			}
		}`),
	)
}

func (ms *MockSuite) TestBillListCmd(assert, require *td.T) {
	httpmock.RegisterResponder(http.MethodGet,
		"https://eu.api.ovh.com/v1/me/bill?category=invoice&date.from=2026-01-01T00%3A00%3A00Z&date.to=2026-01-31T23%3A59%3A59Z&orderId=42",
		httpmock.NewStringResponder(200, `["inv-001","inv-002"]`),
	)
	httpmock.RegisterResponder(http.MethodGet,
		"https://eu.api.ovh.com/v1/me/bill/inv-001",
		httpmock.NewStringResponder(200, `{
			"billId": "inv-001",
			"category": "invoice",
			"date": "2026-01-15T10:00:00Z",
			"orderId": 42,
			"priceWithTax": {"text": "12.34 EUR", "value": 12.34},
			"pdfUrl": "https://example.com/inv-001.pdf"
		}`),
	)
	httpmock.RegisterResponder(http.MethodGet,
		"https://eu.api.ovh.com/v1/me/bill/inv-002",
		httpmock.NewStringResponder(200, `{
			"billId": "inv-002",
			"category": "invoice",
			"date": "2026-01-16T10:00:00Z",
			"orderId": 42,
			"priceWithTax": {"text": "56.78 EUR", "value": 56.78},
			"pdfUrl": "https://example.com/inv-002.pdf"
		}`),
	)

	out, err := cmd.Execute(
		"account", "bill", "list",
		"--category", "invoice",
		"--date-from", "2026-01-01T00:00:00Z",
		"--date-to", "2026-01-31T23:59:59Z",
		"--order-id", "42",
		"-o", "json",
	)
	require.CmpNoError(err)
	assert.Cmp(json.RawMessage(out), td.JSON(`
		[
			{
				"billId": "inv-001",
				"category": "invoice",
				"date": "2026-01-15T10:00:00Z",
				"orderId": 42,
				"priceWithTax": {"text": "12.34 EUR", "value": 12.34},
				"pdfUrl": "https://example.com/inv-001.pdf"
			},
			{
				"billId": "inv-002",
				"category": "invoice",
				"date": "2026-01-16T10:00:00Z",
				"orderId": 42,
				"priceWithTax": {"text": "56.78 EUR", "value": 56.78},
				"pdfUrl": "https://example.com/inv-002.pdf"
			}
		]`),
	)
}

func (ms *MockSuite) TestBillGetCmd(assert, require *td.T) {
	httpmock.RegisterResponder(http.MethodGet,
		"https://eu.api.ovh.com/v1/me/bill/inv-001",
		httpmock.NewStringResponder(200, `{
			"billId": "inv-001",
			"category": "invoice",
			"date": "2026-01-15T10:00:00Z",
			"orderId": 42,
			"priceWithoutTax": {"text": "10.00 EUR", "value": 10},
			"tax": {"text": "2.34 EUR", "value": 2.34},
			"priceWithTax": {"text": "12.34 EUR", "value": 12.34},
			"pdfUrl": "https://example.com/inv-001.pdf",
			"url": "https://example.com/inv-001"
		}`),
	)

	out, err := cmd.Execute("account", "bill", "get", "inv-001", "-o", "json")
	require.CmpNoError(err)
	assert.Cmp(json.RawMessage(out), td.JSON(`
		{
			"billId": "inv-001",
			"category": "invoice",
			"date": "2026-01-15T10:00:00Z",
			"orderId": 42,
			"priceWithoutTax": {"text": "10.00 EUR", "value": 10},
			"tax": {"text": "2.34 EUR", "value": 2.34},
			"priceWithTax": {"text": "12.34 EUR", "value": 12.34},
			"pdfUrl": "https://example.com/inv-001.pdf",
			"url": "https://example.com/inv-001"
		}`),
	)
}

func (ms *MockSuite) TestBillExportCmd(assert, require *td.T) {
	httpmock.RegisterMatcherResponder(http.MethodPost,
		"https://eu.api.ovh.com/v1/me/bill/export",
		tdhttpmock.JSONBody(td.JSON(`
			{
				"archiveType": "zip",
				"endDate": "2026-01-31T23:59:59Z",
				"ids": ["inv-001", "inv-002"],
				"startDate": "2026-01-01T00:00:00Z"
			}`),
		),
		httpmock.NewStringResponder(200, ``),
	)

	out, err := cmd.Execute(
		"account", "bill", "export",
		"--archive-type", "zip",
		"--start-date", "2026-01-01T00:00:00Z",
		"--end-date", "2026-01-31T23:59:59Z",
		"--id", "inv-001",
		"--id", "inv-002",
		"-o", "json",
	)
	require.CmpNoError(err)
	assert.Cmp(json.RawMessage(out), td.JSON(`
		{
			"message": "✅ Bill export requested successfully",
			"details": {
				"archiveType": "zip",
				"endDate": "2026-01-31T23:59:59Z",
				"ids": ["inv-001", "inv-002"],
				"startDate": "2026-01-01T00:00:00Z"
			}
		}`),
	)
}
