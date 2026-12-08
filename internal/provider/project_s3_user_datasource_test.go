package provider

import (
	"context"
	"testing"

	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/stretchr/testify/require"
)

func TestProjectS3UserDataSourceSchema(t *testing.T) {
	ctx := context.Background()
	var resp fwdatasource.SchemaResponse
	(&projectS3UserDataSource{}).Schema(ctx, fwdatasource.SchemaRequest{}, &resp)
	require.False(t, resp.Diagnostics.HasError())

	orgID, ok := resp.Schema.Attributes["org_id"].(datasourceschema.StringAttribute)
	require.True(t, ok)
	require.True(t, orgID.Required)

	projectID, ok := resp.Schema.Attributes["project_id"].(datasourceschema.StringAttribute)
	require.True(t, ok)
	require.True(t, projectID.Required)

	name, ok := resp.Schema.Attributes["name"].(datasourceschema.StringAttribute)
	require.True(t, ok)
	require.True(t, name.Required)

	id, ok := resp.Schema.Attributes["id"].(datasourceschema.StringAttribute)
	require.True(t, ok)
	require.True(t, id.Computed)

	description, ok := resp.Schema.Attributes["description"].(datasourceschema.StringAttribute)
	require.True(t, ok)
	require.True(t, description.Computed)
}

func TestProjectS3UserDataSourceIsRegistered(t *testing.T) {
	ctx := context.Background()
	p := New()()

	found := false
	for _, factory := range p.DataSources(ctx) {
		var resp fwdatasource.MetadataResponse
		factory().Metadata(ctx, fwdatasource.MetadataRequest{ProviderTypeName: "sys11iam"}, &resp)
		if resp.TypeName == "sys11iam_organization_project_s3_user" {
			found = true
		}
	}

	require.True(t, found)
}
