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
  return api;
}

// Moves all the properties/enum values of the children into the parent
function transformOneOf(objectPath, api, options = {}) {
  const parentObject = getObjectFromYamlPath(objectPath, api);
  const parentName = getNameFromYamlPath(objectPath);

  if (!parentObject.oneOf) {
    throw new Error(`Invalid object for OneOf Transformation: ${parentName}`);
  }

  transformOneOfObject(parentObject, api, new Set(), options);
}

// Collapses a oneOf into a flat schema, collapsing the oneOfs it reads first so
// the result does not depend on processing order. `seen` stops reference cycles.
function transformOneOfObject(parentObject, api, seen, options = {}) {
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
    transformOneOfEnum(parentObject, api);
  } else {
    transformOneOfProperties(parentObject, api, seen, options);
  }
}

// Moves all the enum values of the children into the parent
function transformOneOfEnum(parentObject, api) {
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
function buildDiscriminatorExtension(parentObject, api, options = {}) {
  const discriminator = parentObject.discriminator;
  if (!discriminator || !discriminator.propertyName || !discriminator.mapping) {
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
    mapping[discriminatorValue] = entry;
  }

  return { propertyName, mapping };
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
) {
  // Collapse nested oneOfs first so the duplicate check compares final shapes.
  collapseNestedOneOfs(parentObject.properties, api, seen, options);

  // Capture discriminator metadata before it gets deleted
  // Enables terraform auto-generation to support plan-phase validations of required and allowed properties associated to each type
  const discriminatorExtension = buildDiscriminatorExtension(
    parentObject,
    api,
    options,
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
