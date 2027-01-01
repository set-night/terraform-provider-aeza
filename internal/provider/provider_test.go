package provider

import (
	"context"
	"testing"

	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
)

func TestProviderSchema(t *testing.T) {
	var response frameworkprovider.SchemaResponse
	New("test")().Schema(context.Background(), frameworkprovider.SchemaRequest{}, &response)
	if _, ok := response.Schema.Attributes["api_key"]; !ok {
		t.Fatal("provider schema must expose api_key")
	}
	if _, ok := response.Schema.Attributes["base_url"]; !ok {
		t.Fatal("provider schema must expose base_url")
	}
}

