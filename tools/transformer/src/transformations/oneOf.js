const ignoreModel = require("../engine/ignoreModel");
const {
  getObjectFromReference,
  getObjectNameFromReferenceString,
  getNameFromYamlPath,
  getObjectFromYamlPath,
  getAllObjects,
} = require("../engine/readers");
const { ignoreModels } = require("../oneOf.ignore.json");
const { ignoredProperties } = require("../duplicate.ignore.json");
const {
  detectDuplicates,
  mergeVariantEnums,
  X_XGEN_DISCRIMINATOR_KEY,
} = require("../engine/transformers");

// Name of the schema-level extension declaring the default mapping key used
// when a discriminator selector is omitted.
const X_XGEN_DEFAULT_MAPPING = "x-xgen-default-mapping";
// Name of the emitted field carrying the resolved default mapping key.
const DEFAULT_MAPPING = "defaultMapping";

/**
 * Transforms provided API JSON file using oneOf transformation
 *
 * @param {*} api OpenAPI JSON File
 * @param {object} [options] Transformation options
 * @param {boolean} [options.nestedDiscriminators] When true, variants that carry their own
 *   discriminator record it as a nested `discriminator` entry in `x-xgen-discriminator`.
 * @returns OpenAPI JSON File
 */
function applyOneOfTransformations(api, options = {}) {
  const oneOfTransformations = getAllObjects(api, (obj) => {
    return canApplyOneOfTransformation(obj, api);
  }).filter((e) => !ignoreModels.includes(e.path));

  const transformationPaths = oneOfTransformations.map((e) => e.path);
  console.info(
    "# OneOf transformations: " +
      JSON.stringify(transformationPaths, undefined, 2),
  );

  for (let { path } of oneOfTransformations) {
    // Skip nodes already collapsed on demand.
    if (getObjectFromYamlPath(path, api).oneOf) {
      transformOneOf(path, api, options);
    }
  }
  failOnUnconsumedDefaultMappings(api);
  return api;
}

// A declared default is consumed when its schema collapses. A schema that
// never collapses (e.g. it is listed in oneOf.ignore.json) would silently
// keep its x-xgen-default-mapping while the flattened spec loses the
// discriminator it belongs to, so the declared default would be lost. Failing
// here is deliberate, on every flatten and transform run (see
// resolveDefaultMappingKey for the rationale) — the schema must be fixed or
// the extension removed, not warned about.
function failOnUnconsumedDefaultMappings(api) {
  // Only schema objects can declare the extension. Other values may contain
  // the same key without declaring a default (a property named after it, an
  // example payload, another extension's payload), so they are not scanned.
  const leftovers = getAllSchemaObjects(api).filter(
    ({ obj }) => obj[X_XGEN_DEFAULT_MAPPING] !== undefined,
  );
  for (const { path } of leftovers) {
    throw new Error(
      `${schemaNameFromPath(path)}: still carries ${X_XGEN_DEFAULT_MAPPING} after flattening, so its declared default mapping would be lost. Remove the extension or add the schema's oneOf so it can collapse.`,
    );
  }
}

// Best-effort schema name for error messages; other paths fall back to the
// raw path.
function schemaNameFromPath(path) {
  const match = path.match(/^\.components\.schemas\.([^.]+)$/);
  return match ? match[1] : path;
}

// Schema keywords holding one subschema, and those holding a list of them.
const SUBSCHEMA_KEYWORDS = ["items", "additionalProperties", "not"];
const SUBSCHEMA_LIST_KEYWORDS = ["allOf", "oneOf", "anyOf"];
const OPERATION_METHODS = [
  "get",
  "put",
  "post",
  "delete",
  "options",
  "head",
  "patch",
  "trace",
];

const isPlainObject = (value) =>
  typeof value === "object" && value !== null && !Array.isArray(value);
const valuesOf = (value) => (isPlainObject(value) ? Object.entries(value) : []);
const itemsOf = (value) => (Array.isArray(value) ? value.entries() : []);

/**
 * Collects every schema object in the spec: components.schemas, the schemas of
 * parameters, headers, request bodies and responses (components and inline in
 * paths), and every subschema reachable from those through properties, items,
 * additionalProperties, allOf/oneOf/anyOf and not. Component schemas are the
 * roots; $refs are not followed. Values that are not schemas (examples,
 * property names, discriminator mappings, extension payloads) are never
 * visited.
 *
 * Known gaps: webhooks, callbacks, components.pathItems and the OAS 3.1
 * tuple form of items (an array) are not visited, so the scan is not
 * exhaustive for specs that use them. The Atlas spec uses none of them.
 *
 * @param {*} api OpenAPI JSON File
 * @returns {{ path: String, obj: Object }[]} paths use the same dotted form as getAllObjects
 */
function getAllSchemaObjects(api) {
  const schemas = [];
  const seen = new Set();

  const visitSchema = (schema, path) => {
    if (!isPlainObject(schema) || seen.has(schema)) {
      return;
    }
    seen.add(schema);
    schemas.push({ path, obj: schema });
    for (const [name, property] of valuesOf(schema.properties)) {
      visitSchema(property, `${path}.properties.${name}`);
    }
    for (const keyword of SUBSCHEMA_KEYWORDS) {
      visitSchema(schema[keyword], `${path}.${keyword}`);
    }
    for (const keyword of SUBSCHEMA_LIST_KEYWORDS) {
      for (const [i, subschema] of itemsOf(schema[keyword])) {
        visitSchema(subschema, `${path}.${keyword}.${i}`);
      }
    }
  };
  const visitContent = (holder, path) => {
    for (const [mediaType, media] of valuesOf(holder?.content)) {
      visitSchema(media?.schema, `${path}.content.${mediaType}.schema`);
    }
  };
  // Parameters and headers hold a schema either directly or per media type.
  const visitParameter = (parameter, path) => {
    visitSchema(parameter?.schema, `${path}.schema`);
    visitContent(parameter, path);
  };
  const visitResponse = (response, path) => {
    visitContent(response, path);
    for (const [name, header] of valuesOf(response?.headers)) {
      visitParameter(header, `${path}.headers.${name}`);
    }
  };
  const visitParameters = (parameters, path) => {
    for (const [i, parameter] of itemsOf(parameters)) {
      visitParameter(parameter, `${path}.parameters.${i}`);
    }
  };

  const components = api?.components;
  for (const [name, schema] of valuesOf(components?.schemas)) {
    visitSchema(schema, `.components.schemas.${name}`);
  }
  for (const [name, parameter] of valuesOf(components?.parameters)) {
    visitParameter(parameter, `.components.parameters.${name}`);
  }
  for (const [name, header] of valuesOf(components?.headers)) {
    visitParameter(header, `.components.headers.${name}`);
  }
  for (const [name, body] of valuesOf(components?.requestBodies)) {
    visitContent(body, `.components.requestBodies.${name}`);
  }
  for (const [name, response] of valuesOf(components?.responses)) {
    visitResponse(response, `.components.responses.${name}`);
  }

  for (const [route, pathItem] of valuesOf(api?.paths)) {
    const pathItemPath = `.paths.${route}`;
    visitParameters(pathItem?.parameters, pathItemPath);
    for (const method of OPERATION_METHODS) {
      const operation = pathItem?.[method];
      if (!isPlainObject(operation)) {
        continue;
      }
      const operationPath = `${pathItemPath}.${method}`;
      visitParameters(operation.parameters, operationPath);
      visitContent(operation.requestBody, `${operationPath}.requestBody`);
      for (const [status, response] of valuesOf(operation.responses)) {
        visitResponse(response, `${operationPath}.responses.${status}`);
      }
    }
  }

  return schemas;
}

// Moves all the properties/enum values of the children into the parent
function transformOneOf(objectPath, api, options = {}) {
  const parentObject = getObjectFromYamlPath(objectPath, api);
  const parentName = getNameFromYamlPath(objectPath);

  if (!parentObject.oneOf) {
    throw new Error(`Invalid object for OneOf Transformation: ${parentName}`);
  }

  transformOneOfObject(parentObject, api, new Set(), options, parentName);
}

// Collapses a oneOf into a flat schema, collapsing the oneOfs it reads first so
// the result does not depend on processing order. `seen` stops reference cycles.
// `parentName` labels error messages; it is only known for top-level schemas,
// inline or nested variants fall back to their title or selector name.
function transformOneOfObject(
  parentObject,
  api,
  seen,
  options = {},
  parentName,
) {
  seen.add(parentObject);

  // Expand references
  const childObjects = parentObject.oneOf.map((childRef) =>
    getObjectFromReference(childRef, api),
  );

  // A child that is still being collapsed has no properties yet. Leave this
  // oneOf for the main loop, which reaches it once the child is done.
  if (
    childObjects.some(
      (child) => child !== parentObject && child.oneOf && seen.has(child),
    )
  ) {
    return;
  }

  for (let childObject of childObjects) {
    if (childObject.oneOf && !seen.has(childObject)) {
      transformOneOfObject(childObject, api, seen, options);
    }
  }

  const isEnum = childObjects.reduce(
    (isEnum, childObject) => isEnum && childObject.enum,
    true,
  );

  if (isEnum) {
    transformOneOfEnum(parentObject, api, parentName);
  } else {
    transformOneOfProperties(parentObject, api, seen, options, parentName);
  }
}

// Moves all the enum values of the children into the parent
function transformOneOfEnum(parentObject, api, parentName) {
  // An enum-only union carries no selector metadata, so an explicitly
  // declared default would silently disappear. Fail instead of dropping it.
  if (hasExplicitDefault(parentObject)) {
    throw new Error(
      `${schemaLabel(parentObject, parentObject.discriminator, parentName)}: declares a default mapping but the oneOf collapses to an enum union, which cannot carry selector metadata.`,
    );
  }

  const childObjects = parentObject.oneOf.map((childRef) =>
    getObjectFromReference(childRef, api),
  );

  if (!parentObject.enum) {
    parentObject.enum = [];
  }
  parentObject.enum = new Set(parentObject.enum);

  for (let childObject of childObjects) {
    console.debug(`${childObject.title}: moving child enum values into parent`);
    childObject.enum.forEach((enumValue) => parentObject.enum.add(enumValue));
    // Requires all enums to be same type
    parentObject.type = childObject.type;
  }

  parentObject.enum = [...parentObject.enum];

  // Remove invalid fields
  delete parentObject.discriminator;
  delete parentObject.oneOf;
}

// Collects all properties from a child schema, resolving $ref entries in allOf.
// This is needed because at the time oneOf runs, children still have their allOf structure.
function collectAllProperties(childObject, api) {
  let properties = {};
  if (childObject.properties) {
    properties = { ...childObject.properties };
  }
  if (childObject.allOf) {
    for (const allOfItem of childObject.allOf) {
      const resolved = allOfItem.$ref
        ? getObjectFromReference(allOfItem, api)
        : allOfItem;
      if (resolved && resolved.properties) {
        Object.assign(properties, resolved.properties);
      }
    }
  }
  return properties;
}

// Collects all required arrays from a child schema, resolving $ref entries in allOf.
function collectAllRequired(childObject, api) {
  const required = new Set();
  if (childObject.required) {
    childObject.required.forEach((r) => required.add(r));
  }
  if (childObject.allOf) {
    for (const allOfItem of childObject.allOf) {
      const resolved = allOfItem.$ref
        ? getObjectFromReference(allOfItem, api)
        : allOfItem;
      if (resolved && resolved.required) {
        resolved.required.forEach((r) => required.add(r));
      }
    }
  }
  return required;
}

// Builds the x-xgen-discriminator extension object from the parent's discriminator metadata.
// Returns null if the parent has no discriminator with propertyName and mapping.
function buildDiscriminatorExtension(
  parentObject,
  api,
  options = {},
  parentName,
) {
  const discriminator = parentObject.discriminator;
  const defaultMappingKey = resolveDefaultMappingKey(
    parentObject,
    discriminator,
    parentName,
  );
  if (!discriminator || !discriminator.propertyName || !discriminator.mapping) {
    // An explicitly declared default must never silently disappear.
    if (defaultMappingKey !== undefined) {
      throw new Error(
        `${schemaLabel(parentObject, discriminator, parentName)}: declares a default mapping but the discriminator is missing propertyName or mapping.`,
      );
    }
    return null;
  }

  const propertyName = discriminator.propertyName;
  const basePropertyNames = new Set(Object.keys(parentObject.properties || {}));

  const mapping = {};
  for (const [discriminatorValue, refString] of Object.entries(
    discriminator.mapping,
  )) {
    const childObject = getObjectFromReference({ $ref: refString }, api);
    if (!childObject) {
      console.warn(
        `Warning: could not resolve child reference ${refString} for discriminator value ${discriminatorValue}. Skipping.`,
      );
      continue;
    }

    const allChildProperties = collectAllProperties(childObject, api);
    // Filter out base properties to find type-specific ones
    const typeSpecificProperties = Object.keys(allChildProperties).filter(
      (prop) => !basePropertyNames.has(prop),
    );

    const allChildRequired = collectAllRequired(childObject, api);
    const typeSpecificRequired = typeSpecificProperties.filter(
      (prop) => prop !== propertyName && allChildRequired.has(prop),
    );

    const entry = { properties: typeSpecificProperties };
    if (typeSpecificRequired.length > 0) {
      entry.required = typeSpecificRequired;
    }
    if (options.nestedDiscriminators) {
      attachNestedDiscriminator(entry, childObject, {
        childName: getObjectNameFromReferenceString(refString),
        outerPropertyName: propertyName,
      });
    }
    defineMappingEntry(mapping, discriminatorValue, entry);
  }

  const extension = { propertyName, mapping };
  if (defaultMappingKey !== undefined) {
    // Enforce the final default against the emitted mapping: it must be a
    // non-empty own key, so an empty resolved key (or one lost during
    // assignment, like __proto__) fails clearly instead of reaching the
    // consumer as an absent or dangling default.
    //
    // Default mapping handling runs on every flatten and transform run,
    // not only with --nested-discriminators, and every problem fails the
    // run on purpose (see resolveDefaultMappingKey).
    if (
      !isNonEmptyString(defaultMappingKey) ||
      !Object.prototype.hasOwnProperty.call(mapping, defaultMappingKey)
    ) {
      throw new Error(
        `${schemaLabel(parentObject, discriminator, parentName)}: the resolved default mapping key ${JSON.stringify(defaultMappingKey)} is not a non-empty key of the emitted mapping.`,
      );
    }
    extension[DEFAULT_MAPPING] = defaultMappingKey;
    // Consume the source extension after successful capture so reprocessed
    // output does not carry stale duplicate metadata next to the emitted
    // x-xgen-discriminator.
    delete parentObject[X_XGEN_DEFAULT_MAPPING];
  }
  return extension;
}

// Retains every string mapping key as an own property, including keys like
// "__proto__" that a plain assignment would silently turn into a prototype
// change instead of a mapping entry.
function defineMappingEntry(mapping, key, entry) {
  Object.defineProperty(mapping, key, {
    value: entry,
    enumerable: true,
    writable: true,
    configurable: true,
  });
}

// Resolves the default mapping key declared for an omitted discriminator
// selector, returning undefined when no default is declared. Two input forms
// are accepted:
// - `x-xgen-default-mapping` on the schema holding the discriminator, which
//   already holds a mapping key;
// - the OpenAPI 3.2 `discriminator.defaultMapping`, which holds the schema
//   name or URI reference of a mapping entry and is resolved back to its key.
// This runs on every flatten and transform run, not only with
// --nested-discriminators, and every problem below fails the run on purpose:
// a declared default that is malformed or unconsumed would silently
// disappear from the flattened spec, and passing it through with only a
// warning could cause drift in the generated specs (and SDK/provider output)
// that would change again once the spec is fixed. Failing hard makes the
// spec problem visible at generation time.
// Throws on invalid input; never returns an unvalidated key.
function resolveDefaultMappingKey(parentObject, discriminator, parentName) {
  const extensionDefault = parentObject[X_XGEN_DEFAULT_MAPPING];
  const oasDefault = discriminator && discriminator[DEFAULT_MAPPING];
  if (extensionDefault === undefined && oasDefault === undefined) {
    return undefined;
  }

  const label = schemaLabel(parentObject, discriminator, parentName);
  if (
    typeof extensionDefault !== "undefined" &&
    !isNonEmptyString(extensionDefault)
  ) {
    throw new Error(
      `${label}: x-xgen-default-mapping must be a non-empty mapping key, got ${JSON.stringify(extensionDefault)}.`,
    );
  }
  if (typeof oasDefault !== "undefined" && !isNonEmptyString(oasDefault)) {
    throw new Error(
      `${label}: discriminator.defaultMapping must be a non-empty schema name or URI reference, got ${JSON.stringify(oasDefault)}.`,
    );
  }
  if (!discriminator || !discriminator.mapping) {
    throw new Error(
      `${label}: declares a default mapping but the discriminator has no mapping to resolve it against.`,
    );
  }

  const knownKeys = Object.keys(discriminator.mapping);
  let resolved;
  if (extensionDefault !== undefined) {
    if (
      !Object.prototype.hasOwnProperty.call(
        discriminator.mapping,
        extensionDefault,
      )
    ) {
      throw new Error(
        `${label}: x-xgen-default-mapping "${extensionDefault}" is not a mapping key. Known keys: ${knownKeys.join(", ")}.`,
      );
    }
    resolved = extensionDefault;
  }
  if (oasDefault !== undefined) {
    const oasKey = mappingKeyForSchemaName(
      label,
      oasDefault,
      discriminator.mapping,
      knownKeys,
    );
    if (resolved !== undefined && resolved !== oasKey) {
      throw new Error(
        `${label}: x-xgen-default-mapping "${extensionDefault}" and discriminator.defaultMapping "${oasDefault}" resolve to different mapping keys ("${resolved}" and "${oasKey}").`,
      );
    }
    resolved = oasKey;
  }
  return resolved;
}

// Resolves an OpenAPI 3.2 discriminator.defaultMapping value (schema name or
// local URI reference) to the mapping key whose entry references that schema.
// Throws when no entry matches or when several keys reference the same schema.
function mappingKeyForSchemaName(label, defaultValue, mapping, knownKeys) {
  const schemaName = getObjectNameFromReferenceString(defaultValue);
  const matches = knownKeys.filter(
    (key) => getObjectNameFromReferenceString(mapping[key]) === schemaName,
  );
  if (matches.length === 0) {
    // A common mistake is passing the mapping key where a schema name or URI
    // reference is expected (that form is the extension's job).
    const hint = Object.prototype.hasOwnProperty.call(mapping, defaultValue)
      ? `"${defaultValue}" is a mapping key; pass a schema name or URI reference instead, or use x-xgen-default-mapping for the key form. Known keys: ${knownKeys.join(", ")}.`
      : `Known keys: ${knownKeys.join(", ")}.`;
    throw new Error(
      `${label}: discriminator.defaultMapping "${defaultValue}" does not match any mapping entry. ${hint}`,
    );
  }
  if (matches.length > 1) {
    throw new Error(
      `${label}: discriminator.defaultMapping "${defaultValue}" is ambiguous, mapping keys ${matches.join(", ")} reference the same schema.`,
    );
  }
  return matches[0];
}

function isNonEmptyString(value) {
  return typeof value === "string" && value !== "";
}

// True when the schema declares a default for an omitted selector, either via
// the schema-level extension or the OpenAPI 3.2 discriminator field.
function hasExplicitDefault(parentObject) {
  return (
    parentObject[X_XGEN_DEFAULT_MAPPING] !== undefined ||
    Boolean(
      parentObject.discriminator &&
      parentObject.discriminator[DEFAULT_MAPPING] !== undefined,
    )
  );
}

// Label used in error messages: the schema name when known, falling back to
// the title or the discriminator selector name.
function schemaLabel(parentObject, discriminator, parentName) {
  return (
    parentName ||
    parentObject.title ||
    (discriminator && discriminator.propertyName) ||
    "unknown schema"
  );
}

// Records a nested discriminator when the variant schema was a discriminated
// oneOf that collapsed earlier and kept its own x-xgen-discriminator extension.
// The consumer requires the nested propertyName to be listed among the
// variant's properties; when it is absent (declared only in the outer base,
// for example) the flattened shape cannot carry the selector, so that is a
// hard failure instead of emitting metadata that would be discarded downstream.
function attachNestedDiscriminator(
  entry,
  childObject,
  { childName, outerPropertyName },
) {
  const nested = childObject[X_XGEN_DISCRIMINATOR_KEY];
  if (!nested) {
    return;
  }
  if (!entry.properties.includes(nested.propertyName)) {
    throw new Error(
      `${childName}: has a nested discriminator on "${nested.propertyName}" that is not among the variant's type-specific properties ` +
        `[${entry.properties.join(", ")}], so it cannot be nested under the "${outerPropertyName}" discriminator. ` +
        `Declare "${nested.propertyName}" as a type-specific property of ${childName}.`,
    );
  }
  entry.discriminator = JSON.parse(JSON.stringify(nested));
}

// Moves all the properties of the children into the parent
function transformOneOfProperties(
  parentObject,
  api,
  seen = new Set(),
  options = {},
  parentName,
) {
  // Collapse nested oneOfs first so the duplicate check compares final shapes.
  collapseNestedOneOfs(parentObject.properties, api, seen, options);

  // Capture discriminator metadata before it gets deleted
  // Enables terraform auto-generation to support plan-phase validations of required and allowed properties associated to each type
  const discriminatorExtension = buildDiscriminatorExtension(
    parentObject,
    api,
    options,
    parentName,
  );

  const childObjects = parentObject.oneOf.map((childRef) =>
    getObjectFromReference(childRef, api),
  );

  for (let childObject of childObjects) {
    if (childObject.allOf) {
      // Children may define properties both directly and in inline allOf entries.
      childObject.properties = { ...childObject.properties };
      for (const allOfItem of childObject.allOf) {
        // We only add properties.
        if (allOfItem.properties) {
          childObject.properties = {
            ...childObject.properties,
            ...allOfItem.properties,
          };
        }
      }
    } else if (!childObject.properties) {
      // No direct properties and no allOf, invalid schema.
      console.error(
        "OpenAPI object is missing properties or allOf field. This is usually an error in the OpenAPI spec.",
      );
      console.error(
        "Please ensure that elements of oneOf schema are objects (classes) instead of single types (bool, string etc.).",
      );
      throw new Error(`${JSON.stringify(childObject, "", 2)}`);
    }
    console.debug(`${childObject.title}: moving child properties into parent`);
    collapseNestedOneOfs(childObject.properties, api, seen, options);
    handleDuplicates(parentObject, childObject);
    const childProperties = JSON.parse(JSON.stringify(childObject.properties));

    // A property that appears in several variants may allow different values
    // in each of them, so keep the union instead of the last variant's enum.
    mergeVariantEnums(parentObject, childProperties);

    parentObject.properties = {
      ...parentObject.properties,
      ...childProperties,
    };
  }

  // Emit discriminator extension before cleanup
  if (discriminatorExtension) {
    parentObject[X_XGEN_DISCRIMINATOR_KEY] = discriminatorExtension;
  }

  // Remove invalid fields
  delete parentObject.discriminator;
  delete parentObject.oneOf;
}

// Collapses the oneOfs nested in a properties object before a parent clones it.
function collapseNestedOneOfs(properties, api, seen, options = {}) {
  if (!properties) {
    return;
  }
  const nested = getAllObjects(properties, (obj) => !!obj.oneOf);
  for (const { obj } of nested) {
    if (!seen.has(obj)) {
      transformOneOfObject(obj, api, seen, options);
    }
  }
}

function handleDuplicates(parentObject, childObject) {
  const duplicates = detectDuplicates([
    parentObject.properties,
    childObject.properties,
  ]);
  if (duplicates.length > 0) {
    const duplicatesSource = childObject.title || "";
    let mismatches = duplicates.filter((e) => e.typeRefMismatch);
    if (mismatches.length > 0) {
      mismatches = filterReferenceOrTypeMissmatch(mismatches);
      if (mismatches.length !== 0) {
        throw new Error(
          `${duplicatesSource} mismatch type detected: ${JSON.stringify(
            mismatches,
            undefined,
            2,
          )}`,
        );
      }
    }
    mergeDuplicates(duplicatesSource, duplicates, childObject, parentObject);
  }
}

// Uses ignore list for known mismatches and removes them
function filterReferenceOrTypeMissmatch(mismatches) {
  return mismatches.filter((mismatch) => {
    for (const ignoredProperty of ignoredProperties) {
      if (mismatch.key === ignoredProperty) {
        console.warn(
          "Type mismatch found when merging base types. Ignoring due to known mismatches",
          JSON.stringify(mismatch, undefined, 2),
        );
        return false;
      }
    }
    return true;
  });
}

// Merge duplicates as they are representing the same type.
// Add description representing alternative meaning
function mergeDuplicates(
  duplicatesSourceLabel,
  duplicates,
  childObject,
  parentObject,
) {
  console.info(
    `## ${duplicatesSourceLabel} - Detected properties that would be overriden: ${JSON.stringify(
      duplicates,
    )}\n`,
  );
  for (duplicate of duplicates) {
    const childProperty = childObject.properties[duplicate.key];
    const parentProperty = parentObject.properties[duplicate.key];

    if (
      parentProperty.description &&
      childProperty.description !== parentProperty.description
    )
      childProperty.description = parentProperty.description;
  }
}

function canApplyOneOfTransformation(obj, api) {
  return !!obj.oneOf;
}

module.exports = {
  applyOneOfTransformations,
  transformOneOf,
  transformOneOfProperties,
};
