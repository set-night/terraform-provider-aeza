package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestServiceSchemaContainsDestroyGuard(t *testing.T) {
	var resp resource.SchemaResponse
	NewService().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if _, ok := resp.Schema.Attributes["allow_destroy"]; !ok {
		t.Fatal("service schema must expose allow_destroy")
	}
}

func TestIPv4SchemaContainsDestroyGuard(t *testing.T) {
	var resp resource.SchemaResponse
	NewIPv4().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if _, ok := resp.Schema.Attributes["allow_destroy"]; !ok {
		t.Fatal("IPv4 schema must expose allow_destroy")
	}
}

func TestSafetyGuardDefaultsFalse(t *testing.T) {
	var model ServiceModel
	if !model.AllowDestroy.IsNull() && model.AllowDestroy.ValueBool() {
		t.Fatal("zero-value service guard must not allow destruction")
	}
	var ip IPv4Model
	if !ip.AllowDestroy.IsNull() && ip.AllowDestroy.ValueBool() {
		t.Fatal("zero-value IPv4 guard must not allow destruction")
	}
	_ = types.BoolNull
}
