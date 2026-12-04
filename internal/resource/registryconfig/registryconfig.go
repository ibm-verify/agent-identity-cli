// Package registryconfig is the registry-config resource: the one configuration
// document of the Agent Registry, at /v1.0/config/registry. Today it selects the
// user registry that agent owners are validated against.
package registryconfig

import (
	"github.com/ibm-verify/agent-identity-cli/internal/client/platform"
	"github.com/ibm-verify/agent-identity-cli/internal/resource"
)

const template = `# How agent owners are checked. Leave this block out to turn owner validation off.
ownerValidation:
  # What happens to an owner that cannot be validated: strict rejects it, warn
  # accepts it and logs it. Optional, and strict when left out.
  enforcement: strict
  # Name of the server connection that holds the user registry. It must exist,
  # and be of type http or ldap. Required.
  serverConnection: corp-ldap
  # Name of a search defined on that server connection. Its filter, or for http
  # its path or query filter, must contain the {value} placeholder. Required.
  searchType: user_by_value
`

// Resource returns the definition of registry-config, which is all that
// cmd.NewRoot needs. The server holds one document, so the commands take no ID
// or --name. The API has no PATCH and no test call, so those verbs are not offered.
func Resource() *resource.Resource {
	d := &resource.Def[platform.RegistryConfig]{
		Name:      "registry-config",
		Singular:  singular,
		Aliases:   []string{"registry_config", "registry"},
		Singleton: true,
		Template:  template,

		// There are no read-only properties and no secrets, so no Strip or
		// Mask: the output of get is valid input as it is.
		Get:     get,
		Create:  create,
		Replace: replace,
		Delete:  remove,
	}
	return d.Resource()
}
