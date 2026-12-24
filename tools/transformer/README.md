## Atlas SDK Transformation Engine

## Why transforming OpenAPI

OpenAPI file returned by major cloud providers is pretty generic to suit the needs of various tools and projects.
When generating SDK we want to typically finetune the experience to:

- Avoid unnecessary breaking changes
- Flatten structure when overly complex (oneOf, allOf)
- Simplify models - names etc.

The transformation engine enables us to perform that actions by processing OpenAPI file for each generated client.
Additionally, framework enables us to extend it by additional rules per usage to finetune the experience as we wish.

## When to add transformation

Transformations should be generic - they should be reusable across OpenAPI files and be generally an unopinionated way of
handling OpenAPI file. That means that they would improve any public OpenAPI for.
Parameters for transformations (actual scripts) can be more finetuned to current OpenAPI file.

## Usage

1. Run the transformation engine

```
OPENAPI_FILE=openapi.yaml node ./transform.js
```

> NOTE: the provided file will be overwritten
> NOTE: engine supports yaml openapi files

## Reviewing and changing parameters for transformations

See [atlas transformations](./src/atlasTransformations.js) to review transformations
that are applied to atlas.

> NOTE: Order of the transformations matters.

## Implemented transformations

1. oneOf transformation
   Applied to all objects that meet either of the following criteria:

- Have "oneOf" field

For parent model containing multiple children:

- Moves all child enum or property fields into parent properties.
- Removes redundant oneOf fields on parent

2. allOf transformation.

Applied to all objects that meet the following criteria:

> Have a "properties" field
> Have the "oneOf" field

For parent model containing multiple children:

- Moves all parent property fields into children.
- Removes redundant allOf fields on children

3. Discriminator transformation

Applied to all objects that meet the following criteria:

> Have a "discriminator" field
> Missing "oneOf" field

For the parent model containing discriminator

- Fails if discriminator is missing mapping field (invalid case)
- Uses discriminator mapping in order to add oneOf field

4. Model name transformation

> components.schemas is has models

For each model:

- Remove prefix or suffix from model name
- Ignore if model name is not matching prefix or suffix

5. Remove enums transformation

For each model we will effectively remove all enum instances.
Enums in current form are hard to ensure backwards compatibility.

5. Remove nullable transformation

This transformation removes all openapi `nullable` fields from the schema.
Useful for situations for schemas where nullability handling is not desired.

6. Apply Operation ID Overrides

This transformation updates the operation IDs in the OpenAPI file if the operation has an `x-xgen-operation-id-override` extension. Then, it removes the Operation ID override extension from the OpenAPI file.

7. Field transformations (optional fields)

Driven by [field.transformations.json](./src/field.transformations.json). Each entry under `optionalFields` maps a schema name to a list of property names to strip from that schema's `required` array, making them optional in the generated SDK (pointer type, `omitempty`, no constructor argument).

Main use case: properties that are both `required` and `readOnly: true` in the spec. Per OpenAPI 3.0, read-only properties must not be sent in requests, and `required` on them applies to responses only. The generator derives pointer type and `omitempty` from `required` alone, so such fields would otherwise be serialized on every request body with their zero value and forced as a constructor argument. Add an entry here for each such field on a request schema (see `StreamsProcessor.effectiveTier`, CLOUDP-437811).

8. Nested discriminators (optional, opt-in)

The oneOf transformation flattens a discriminated `oneOf` into one object and records `x-xgen-discriminator: { propertyName, mapping: { <VALUE>: { properties, required? } } }`. When a variant schema is itself discriminated (a nested `oneOf`), that second level is normally lost.

Passing `--nested-discriminators` to the `flatten` command records the variant's own discriminator as a nested entry:

```yaml
x-xgen-discriminator:
  propertyName: type
  mapping:
    OTEL_LOG_EXPORT:
      properties: [otelEndpoint, authType, otelSuppliedHeaders, oauthConfig]
      required: [otelEndpoint]
      discriminator:
        propertyName: authType
        mapping:
          HEADER:
            properties: [otelSuppliedHeaders, authType]
            required: [otelSuppliedHeaders]
          OAUTH2:
            properties: [oauthConfig, authType]
            required: [oauthConfig]
```

Notes:

- Default is off. Without the flag the flattened output is byte-identical to a transformer without this option; the SDK generation pipeline (`transform` command) is unaffected either way. Only specs that already contain variant-scoped discriminators (e.g. `StreamsConnection` → `DataCatalog` → `catalogProvider`) gain the nested entries when the flag is set.
- A nested entry uses the same `{ propertyName, mapping }` shape as the top-level one. It is emitted only when its `propertyName` is listed among the variant's type-specific properties; otherwise the flattened shape cannot carry the selector and the transformation fails with an error naming the schema, instead of emitting metadata that would be discarded downstream.
- Nested selector enum values declared only by the variants are unioned into the flattened property, with and without the flag.
- This output is consumed by the Terraform provider autogen, which needs the nested entries to generate per-variant validations. Its spec generation must opt in by passing `--nested-discriminators`.

### Default mapping (omitted selector)

A discriminated schema may declare which mapping entry applies when the selector is omitted. Two input forms are accepted, both resolved to a mapping key and emitted as `defaultMapping` next to `propertyName`/`mapping` (top level, or inside a nested entry):

- `x-xgen-default-mapping: <mapping key>` on the schema holding the `discriminator` (the extension carries the key directly). The extension is consumed during flattening, so the flattened output does not carry it alongside the emitted metadata.
- The OpenAPI 3.2 `discriminator.defaultMapping`, which holds the schema name or URI reference of a mapping entry and is resolved back to its key (e.g. `S3LogIntegrationRequest` or `#/components/schemas/S3LogIntegrationRequest` → `S3_LOG_EXPORT`). Only local schema references are resolved — no general URI lookup.

```yaml
LogIntegrationRequest:
  x-xgen-default-mapping: S3_LOG_EXPORT
  discriminator:
    propertyName: type
    mapping:
      S3_LOG_EXPORT: "#/components/schemas/S3LogIntegrationRequest"
      OTEL_LOG_EXPORT: "#/components/schemas/OtelLogIntegrationRequest"
# → flattened:
#   x-xgen-discriminator:
#     propertyName: type
#     mapping: ...
#     defaultMapping: S3_LOG_EXPORT
```

Transformation fails with a clear error when the declared default does not name a mapping key (extension form), references a schema that no mapping entry covers or is ambiguous (OpenAPI 3.2 form), when the two forms resolve to different keys, when either value is not a non-empty string, or when a default is declared on a discriminator without `propertyName`/`mapping`. Top-level defaults are emitted in both modes; nested entries (and their defaults) require `--nested-discriminators`.

Default mapping is processed on every `flatten` and `transform` run, regardless of the flag, and any of the problems above fails the run hard — there is no warning-only path. A declared default that is silently dropped could cause drift in the generated specs (and SDK/provider output) that would change again once the spec is fixed, so failing surfaces the spec problem at generation time.

## Pinning the transformer

The `atlas-openapi-transformer` CLI is typically consumed from this repository, for example:

```bash
npx -y --package github:mongodb/atlas-sdk-go atlas-openapi-transformer flatten -i spec.yaml -o flattened.yaml
```

Without a ref, `npx` resolves the repository's default branch at run time. That is a reproducibility risk: a pipeline's output can change without any local change when the tooling changes. Passing `--nested-discriminators` to an older revision fails loudly — the CLI parses arguments with yargs `.strict()`, so it exits with `Unknown arguments: nested-discriminators, nestedDiscriminators` instead of silently producing output without nested entries — but a loud failure does not protect against output drift. Consumers that depend on stable output (for example `terraform-provider-mongodbatlas`'s `scripts/generate-autogen-api-spec.sh`) should pin a reachable ref — a full commit SHA or an existing release tag:

```bash
# Full commit SHA (recommended)
npx -y --package "github:mongodb/atlas-sdk-go#<full-commit-sha>" atlas-openapi-transformer flatten -i "$SPEC" -o "$OUT"

# Or a release tag
npx -y --package "github:mongodb/atlas-sdk-go#<release-tag>" atlas-openapi-transformer flatten -i "$SPEC" -o "$OUT"
```

Notes:

- The root `package.json` that publishes the `atlas-openapi-transformer` bin has no `version` field, and the version in `tools/package.json` belongs to a private package that is not bumped per change. There is no package version to bump for tooling changes; pin by ref instead.
- `--nested-discriminators` is only available from a ref that contains the change. Releases tagged before it do not have the flag; passing it to such a revision fails with `Unknown arguments: nested-discriminators, nestedDiscriminators`, which makes the mismatch obvious rather than silent.

## Transformation Validation

Transformation engine does perform validation for invalid cases.
If transformation fails it usually means that OpenAPI file is not correct and has issues that require human attention.

The process of fixing OpenAPI always involves:

1. Finding the path of the failure in the generated OpenAPI file
2. Typical errors print path to the OpenAPI file that caused the issue:

For example:

```
   paths.'/api/atlas/v2/groups/{groupId}/clusters/{clusterName}/backup/exports'(post).requestBody.content is missing
```

3. We look into the line number of the URL path and search for it in the OpenAPI file. In the yaml section of our file, we need to find operationId a property.

## Known problems

1. "Missing object reference"

One of the Java annotations has a hardcoded $ref value that points to an object that is missing. Please review your changes for potential invalid references.

- $ref: "#/components/schemas/InvalidObject"

2. Missing oneOf

"OpenAPI object schema contains discriminator but missing oneOf or discriminator mapping. Please consider adding a oneOf or discriminator mapping section to the object"
Discriminator needs a mapping section and oneOf to reflect the proper inheritance structure
discriminator:
mapping:
...
oneOf:

3. Recursive reference in mapping
   "discriminator.mapping contains $ref to itself"
   Discriminator base objects cannot be mapped to themselves. This causes circular dependencies in many open-source tools

```
       ReplicaSet:
             discriminator:
                       mapping:
                             SET: "#/components/schemas/ReplicaSet"
```

## Adjusting logging

`XGEN_LOGGING_LEVEL` env variable can be used to specify logging levels:

- info
- warn
- debug
- error

Default: 'warn"

## Model ignore

Some transformations have ability to work with ignore list.
When writing transformation developers can use `isModelIgnored` function.
See [Name transformation](./src/transformations/name.js) for example.
