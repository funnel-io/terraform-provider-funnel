package resources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"terraform-provider-funnel/provider/common"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const testWorkspace = "abcdefghij0123456789"

// dataSourceTestProvider serves only the data source resource, so the tests run
// through the real framework server without the Auth0 login.
type dataSourceTestProvider struct {
	apiURL string
}

func (p *dataSourceTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "funnel"
}

func (p *dataSourceTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, _ *provider.SchemaResponse) {
}

func (p *dataSourceTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = &common.FunnelProviderModel{
		Environment:    types.StringValue(p.apiURL),
		SubscriptionId: types.StringValue("sub-123"),
		Token:          "Bearer test-token",
	}
}

func (p *dataSourceTestProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

func (p *dataSourceTestProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewDataSourceResource}
}

func dataSourceTestServer(t *testing.T, apiURL string) tfprotov6.ProviderServer {
	t.Helper()
	server := providerserver.NewProtocol6(&dataSourceTestProvider{apiURL: apiURL})()

	emptyConfig := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	config, err := tfprotov6.NewDynamicValue(emptyConfig, tftypes.NewValue(emptyConfig, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := server.ConfigureProvider(context.Background(), &tfprotov6.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatal(err)
	}
	failOnDiagnostics(t, resp.Diagnostics)
	return server
}

func failOnDiagnostics(t *testing.T, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		t.Fatalf("unexpected diagnostic: %s: %s", d.Summary, d.Detail)
	}
}

func dataSourceType() tftypes.Type {
	var resp resource.SchemaResponse
	NewDataSourceResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	return resp.Schema.Type().TerraformType(context.Background())
}

// dataSourceValue builds a resource value where the attributes not in attrs are null.
// Use tftypes.UnknownValue for unknown attributes.
func dataSourceValue(t *testing.T, attrs map[string]any) *tfprotov6.DynamicValue {
	t.Helper()
	typ := dataSourceType()
	values := map[string]tftypes.Value{}
	for name, attrType := range typ.(tftypes.Object).AttributeTypes {
		values[name] = tftypes.NewValue(attrType, attrs[name])
	}
	dv, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, values))
	if err != nil {
		t.Fatal(err)
	}
	return &dv
}

func nullDataSourceValue(t *testing.T) *tfprotov6.DynamicValue {
	t.Helper()
	typ := dataSourceType()
	dv, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, nil))
	if err != nil {
		t.Fatal(err)
	}
	return &dv
}

func dataSourceAttributes(t *testing.T, dv *tfprotov6.DynamicValue) map[string]tftypes.Value {
	t.Helper()
	value, err := dv.Unmarshal(dataSourceType())
	if err != nil {
		t.Fatal(err)
	}
	attrs := map[string]tftypes.Value{}
	if err := value.As(&attrs); err != nil {
		t.Fatal(err)
	}
	return attrs
}

// Renaming a data source must be an in-place update, not a replacement.
func TestDataSourceResource_PlanRenameDoesNotReplace(t *testing.T) {
	tests := []struct {
		name   string
		state  map[string]any
		config map[string]any
	}{
		{
			name:   "with remote_id",
			state:  map[string]any{"remote_id": "123"},
			config: map[string]any{"remote_id": "123"},
		},
		{
			name:   "with remote_struct",
			state:  map[string]any{"remote_struct": `{"propertyId": "1", "accountId": "2"}`},
			config: map[string]any{"remote_struct": `{"accountId":"2","propertyId":"1"}`},
		},
		{
			name: "without remote_id and remote_struct",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := map[string]any{
				"id":                       "ds-1",
				"workspace":                testWorkspace,
				"type":                     "googleanalytics4",
				"name":                     "Old name",
				"download_disabled":        false,
				"exclude_data_from_funnel": false,
				"is_demo":                  false,
				"state":                    "OK",
				"credential_id":            "cred-1",
			}
			config := map[string]any{
				"workspace": testWorkspace,
				"type":      "googleanalytics4",
				"name":      "New name",
			}
			// Terraform proposes the config values, and the prior state for
			// computed attributes that are not in the config.
			proposed := map[string]any{}
			for name, value := range tt.state {
				state[name] = value
			}
			for name, value := range state {
				proposed[name] = value
			}
			for name, value := range tt.config {
				config[name] = value
			}
			for name, value := range config {
				proposed[name] = value
			}

			server := dataSourceTestServer(t, "http://unused")
			resp, err := server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
				TypeName:         "funnel_data_source",
				PriorState:       dataSourceValue(t, state),
				ProposedNewState: dataSourceValue(t, proposed),
				Config:           dataSourceValue(t, config),
			})
			if err != nil {
				t.Fatal(err)
			}
			failOnDiagnostics(t, resp.Diagnostics)

			if len(resp.RequiresReplace) > 0 {
				t.Errorf("expected an in-place update, got replacement because of %v", resp.RequiresReplace)
			}

			planned := dataSourceAttributes(t, resp.PlannedState)
			for _, name := range []string{"remote_id", "remote_struct"} {
				want := tftypes.NewValue(tftypes.String, state[name])
				if !planned[name].Equal(want) {
					t.Errorf("expected planned %s to be %s, got %s", name, want, planned[name])
				}
			}
		})
	}
}

// Terraform fails the apply if a value that was known in the plan changes, so the
// state must keep the planned remote_struct even if the API formats it differently.
func TestDataSourceResource_CreateKeepsPlannedRemoteStruct(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"key": "ds-1",
			"type": "googleanalytics4",
			"funnelAccountId": "` + testWorkspace + `",
			"name": "GA4",
			"state": "OK",
			"remoteStruct": {"propertyId": "1", "accountId": "2"}
		}`))
	}))
	defer mockServer.Close()

	plannedRemoteStruct := `{"accountId":"2","propertyId":"1"}`
	config := map[string]any{
		"workspace":     testWorkspace,
		"type":          "googleanalytics4",
		"name":          "GA4",
		"remote_struct": plannedRemoteStruct,
	}
	planned := map[string]any{
		"id":                       tftypes.UnknownValue,
		"workspace":                testWorkspace,
		"type":                     "googleanalytics4",
		"name":                     "GA4",
		"download_disabled":        tftypes.UnknownValue,
		"exclude_data_from_funnel": tftypes.UnknownValue,
		"is_demo":                  false,
		"state":                    tftypes.UnknownValue,
		"credential_id":            tftypes.UnknownValue,
		"remote_id":                tftypes.UnknownValue,
		"remote_struct":            plannedRemoteStruct,
	}

	server := dataSourceTestServer(t, mockServer.URL)
	resp, err := server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "funnel_data_source",
		PriorState:   nullDataSourceValue(t),
		PlannedState: dataSourceValue(t, planned),
		Config:       dataSourceValue(t, config),
	})
	if err != nil {
		t.Fatal(err)
	}
	failOnDiagnostics(t, resp.Diagnostics)

	var got string
	if err := dataSourceAttributes(t, resp.NewState)["remote_struct"].As(&got); err != nil {
		t.Fatal(err)
	}
	if got != plannedRemoteStruct {
		t.Errorf("expected remote_struct to stay %s, got %s", plannedRemoteStruct, got)
	}
}

func TestDataSourceResource_ValidateRemoteStruct(t *testing.T) {
	tests := []struct {
		name         string
		remoteStruct string
		valid        bool
	}{
		{name: "object", remoteStruct: `{"accountId":"2","propertyId":"1"}`, valid: true},
		{name: "invalid JSON", remoteStruct: `{x`},
		{name: "array", remoteStruct: `[]`},
		{name: "string", remoteStruct: `"ab"`},
		{name: "null", remoteStruct: `null`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := dataSourceTestServer(t, "http://unused")
			resp, err := server.ValidateResourceConfig(context.Background(), &tfprotov6.ValidateResourceConfigRequest{
				TypeName: "funnel_data_source",
				Config: dataSourceValue(t, map[string]any{
					"workspace":     testWorkspace,
					"type":          "googleanalytics4",
					"name":          "GA4",
					"remote_struct": tt.remoteStruct,
				}),
			})
			if err != nil {
				t.Fatal(err)
			}

			if tt.valid {
				failOnDiagnostics(t, resp.Diagnostics)
			} else if len(resp.Diagnostics) == 0 {
				t.Errorf("expected remote_struct %s to be rejected", tt.remoteStruct)
			}
		})
	}
}
