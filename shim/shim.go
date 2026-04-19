// Package shim re-exports the provider factory so it can be imported by the
// Pulumi Terraform bridge. The upstream factory lives in internal/provider,
// which Go's visibility rules forbid external modules from importing.
package shim

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"

	internalprovider "github.com/UpCloudLtd/terraform-provider-objsto/internal/provider"
)

// New returns the objsto provider factory. The version string is embedded in
// the provider metadata; callers pass "dev" during bridge codegen and the real
// release version when building the bridge binary.
func New(version string) func() provider.Provider {
	return internalprovider.New(version)
}
