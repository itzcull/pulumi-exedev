package exedev

import (
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
)

// Name is the provider (package) name. It must match the plugin binary name
// pulumi-resource-<Name>.
const Name = "exedev"

// NewProvider builds the exe.dev provider.
func NewProvider() (p.Provider, error) {
	return infer.NewProviderBuilder().
		WithNamespace("itzcull").
		WithDisplayName("exe.dev").
		WithDescription("A Pulumi provider for managing exe.dev VMs.").
		WithHomepage("https://exe.dev").
		WithRepository("https://github.com/itzcull/pulumi-exedev").
		WithPublisher("itzcull").
		WithPluginDownloadURL("github://api.github.com/itzcull/pulumi-exedev").
		WithGoImportPath("github.com/itzcull/pulumi-exedev/sdk/go/exedev").
		WithLicense("Apache-2.0").
		WithKeywords("exe.dev", "vm", "compute", "category/cloud").
		WithConfig(infer.Config(&Config{})).
		WithResources(
			infer.Resource(&Vm{}),
			infer.Resource(&Domain{}),
			infer.Resource(&SshKey{}),
			infer.Resource(&Integration{}),
			infer.Resource(&TeamMember{}),
			infer.Resource(&ShareLink{}),
			infer.Resource(&Share{}),
		).
		WithFunctions(
			infer.Function(&GetVm{}),
		).
		Build()
}
