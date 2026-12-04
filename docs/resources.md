# Resources

The resources that [`get`](get.md), [`create`](create.md), [`replace`](replace.md), [`patch`](patch.md), [`delete`](delete.md) and [`test`](test.md) work with.

The properties of each resource are defined by the API, not by this page. In [`api/openapi.yaml`](../api/openapi.yaml), find the resource's operations by the tag below, and read the request and response schemas they use. For the CLI itself, run `ibm-agentid <verb> --help`, and `ibm-agentid create <resource> --template` for a commented skeleton.

Each resource has a plural name, such as `agents`, and a singular alias, such as `agent`. Either works with any verb. `server-connections` also has the alias `sc`. A verb is offered for a resource only if its API has it.

| Resource | Verbs | Tag in `api/openapi.yaml` |
| :--- | :--- | :--- |
| `agents` | get, create, replace, patch, delete | `Registry` |
| `clients` | get, create, replace, delete | `OAuth2` |
| `server-connections` | get, create, replace, delete, test | `Platform` |
| `oauth-providers` | get, replace | `OAuth2` |
| `keystores` | get, create, replace, delete | `Platform` |
| `auth-detail-types` | get, create, replace, delete | `OAuth2` |
| `custom-token-types` | get, create, replace, delete | `OAuth2` |
| `rules` | get, create, replace, delete | `Platform` |
| `registry-config` | get, create, replace, delete | `Platform` |

`registry-config` is the configuration of the Agent Registry, at `/v1.0/config/registry`. It also answers to `registry_config` and `registry`. It currently holds `ownerValidation`: the server connection and search used to check that the owners of an agent exist, and what to do when they cannot be checked (`enforcement`: `strict`, the default, or `warn`). The server holds one such document, so its commands take no ID and no `--name`:

```
ibm-agentid create  registry-config -d registry-config.yaml
ibm-agentid get     registry-config
ibm-agentid replace registry-config -d registry-config.yaml
ibm-agentid delete  registry-config
```

`create` fails if the document exists already, and `replace` creates it if it does not. The server connection and search it names must exist, so create the server connection first. `get` and `delete` fail with "has not been set" until then. After `delete`, agent owners are no longer validated.

Adding a resource is described in [`internal/resource/spec.md`](../internal/resource/spec.md) §10.
