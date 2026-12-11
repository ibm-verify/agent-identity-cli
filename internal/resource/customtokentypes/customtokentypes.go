// Copyright IBM Corp. All Rights Reserved.
//
// SPDX-License-Identifier: Apache-2.0

package customtokentypes

import (
	"slices"
	"strings"

	"github.com/ibm-verify/agent-identity-cli/internal/client/oauth2"
	"github.com/ibm-verify/agent-identity-cli/internal/resource"
)

const template = `# Value clients send as subject_token_type / actor_token_type.
# Unique and immutable. In the legacy form it must not collide with a built-in
# token type; in the issuers form it must be urn:ietf:params:oauth:token-type:jwt.
# Required.
name: urn:example:token-type:partner
# Discriminator of the token type. Immutable. Only the JWT type is supported.
type: urn:ietf:params:oauth:token-type:jwt
# Legacy form: type, issuer and validate describe one issuer. Required in this form.
# Trusted issuer. Must match the iss claim of incoming tokens.
issuer: https://idp.example.com
# How incoming tokens are validated. Required.
# Exactly one of jwksUri (https only) and jwks (inline, public keys only).
validate:
  jwksUri: https://idp.example.com/jwks
  # jwks:
  #   keys:
  #     - kid: key-1
  #       kty: RSA
  #       n: "..."
  #       e: AQAB
  # At least one signing algorithm: RS256, RS384, RS512, PS256, PS384, PS512,
  # ES256, ES384 or ES512.
  allowedSigningAlgs:
    - RS256
  # Whitelist of key IDs. Empty means any key of the JWKS is accepted.
  # allowedKids: []
  # Check the jti claim for replay.
  validateJti: false
  # Clock skew tolerance in seconds.
  timeSkew: 30
  # Wider validity window for iat and exp in seconds. 0 means the default (1 hour).
  toleranceWindow: 3600
# Links the token subject to a local identity. Active only if searchBy is set.
# identityMapping:
#   subjectId: sub
#   searchBy: username
#   entityType: agent
#   userRegistryConnection: verify_saas_user
# Name of a mapping rule, instead of or as a fallback to identityMapping.
# identityMappingRule: my-mapping-rule
#
# Issuers form: instead of type, issuer and validate, map each trusted issuer
# (https URL) to its own configuration. The two forms cannot be mixed.
# issuers:
#   https://idp.example.com:
#     jwks_uri: https://idp.example.com/jwks
#     allowedSigningAlgs: [RS256]
#     allowedKids: []
#     validateJti: false
#     clockSkew: 30
#     toleranceWindow: 3600
#     identityMapping:
#       subjectId: sub
#       searchBy: username
#     identityMappingRule: my-mapping-rule
`

// issuersCell returns the trusted issuer of a token type in the legacy form, or
// the comma-separated issuers of the issuers form.
func issuersCell(t *oauth2.CustomTokenType) string {
	if t.Issuers == nil {
		return resource.Str(t.Issuer)
	}
	keys := make([]string, 0, len(*t.Issuers))
	for k := range *t.Issuers {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return strings.Join(keys, ",")
}

// Resource returns the definition of token-types, which is all that
// cmd.NewRoot needs. The API has no PATCH, so the patch verb is not offered.
// The ID is the server-derived base64url of the name; the name is the
// identifier users know.
func Resource() *resource.Resource {
	d := &resource.Def[oauth2.CustomTokenType, oauth2.CustomTokenTypeWriteRequest]{
		Name:     "token-types",
		Singular: "token-type",
		Aliases:  []string{"token-type", "token_types", "token_type", "custom-token-types", "custom-token-type", "custom_token_types", "custom_token_type"},
		Template: template,
		Columns: []resource.Column[oauth2.CustomTokenType]{
			{Header: "TYPE", Value: func(t *oauth2.CustomTokenType) string {
				if t.Type == nil {
					return ""
				}
				return string(*t.Type)
			}},
			{Header: "ISSUER", Value: issuersCell},
		},
		ListFlags: resource.ListSupport{Limit: true, Page: true, Search: true},

		ID:     func(t *oauth2.CustomTokenType) string { return resource.Str(t.Id) },
		NameOf: func(t *oauth2.CustomTokenType) string { return t.Name },

		// The server derives the id from the name.
		Strip: func(t *oauth2.CustomTokenTypeWriteRequest) {
			t.Id = nil
		},

		Get:     get,
		List:    list,
		Create:  create,
		Replace: replace,
		Delete:  remove,
	}
	return d.Resource()
}
