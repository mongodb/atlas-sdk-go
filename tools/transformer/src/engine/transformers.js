const {
  getObjectFromReference,
  getObjectNameFromReference,
} = require("../engine/readers");

function filterObjectProperties(object, filter = (_k, _v) => true) {
  return Object.keys(object)
    .filter((key) => filter(key, object[key]))
    .reduce((aggregationObj, key) => {
      aggregationObj[key] = object[key];
      return aggregationObj;
    }, {});
}

// Name of the extension the oneOf transformation emits for discriminator
// metadata. Nested discriminator entries are stored under a `discriminator`
// key inside its mapping entries, so the discriminator transformation uses
// this constant to keep extension payloads out of its object walk.
const X_XGEN_DISCRIMINATOR_KEY = "x-xgen-discriminator";

// Detects duplicates in array of object properties
// Function detects duplicates in type and $ref values.
function detectDuplicates(objArray) {
  const allKeys = {};
  const duplicates = [];

  for (const obj of objArray) {
    if (obj) {
      for (const key of Object.keys(obj)) {
        const currentEntry = obj[key];
        const currentValue = currentEntry.type || currentEntry.$ref;

        if (allKeys[key]) {
          const previousEntry = allKeys[key];
          const previousValue = previousEntry.type || previousEntry.$ref;

          // Check for typeRefMismatch
          const isTypeRefMismatch = previousValue !== currentValue;

          if (isTypeRefMismatch) {
            duplicates.push({
              key,
              firstValue: previousValue,
              secondValue: currentValue,
              typeRefMismatch: isTypeRefMismatch,
            });
          }
        } else {
          allKeys[key] = currentEntry;
        }
      }
    }
  }

  return duplicates;
}

// Unions the direct enum values of two schemas that describe the same
// property across alternative oneOf/anyOf variants. Flattening keeps the
// child property over the parent's, which would otherwise discard the
// earlier variants' allowed values and leave the generated "Possible
// values are ..." descriptions with an incomplete list.
function mergeEnumValues(parentProperty, childProperty) {
  if (
    Array.isArray(parentProperty?.enum) &&
    Array.isArray(childProperty?.enum)
  ) {
    const merged = new Set([...parentProperty.enum, ...childProperty.enum]);
    childProperty.enum = [...merged];
  }
}

// For every property present in both the parent and the incoming child's
// properties, unions their enum values. Call before spreading the child's
// properties over the parent's, which would otherwise keep the last
// variant's enum and lose the earlier variants' allowed values.
function mergeVariantEnums(parentObject, childProperties) {
  for (const [key, childProperty] of Object.entries(childProperties)) {
    const parentProperty = parentObject.properties?.[key];
    if (parentProperty) {
      mergeEnumValues(parentProperty, childProperty);
    }
  }
}

function expandReference(obj, apiObject) {
  if (!obj || !obj["$ref"]) {
    return obj;
  }

  const dereferencedObj = getObjectFromReference(obj, apiObject);
  delete obj["$ref"];

  Object.keys(dereferencedObj).forEach((key) => {
    obj[key] = dereferencedObj[key];
  });

  return obj;
}

function flattenAllOfObject(obj, apiObject) {
  if (!obj.allOf) {
    return obj;
  }

  if (!obj.properties) {
    obj.properties = {};
  }

  if (!obj.required) {
    obj.required = new Set();
  } else {
    obj.required = new Set(obj.required);
  }

  for (let parent of obj.allOf) {
    parent = expandReference(parent, apiObject);
    if (obj.properties) {
      obj.properties = mergeObjects(obj.properties, parent.properties);
    }

    if (parent.required) {
      parent.required.forEach((item) => obj.required.add(item));
    }
  }
  obj.required = [...obj.required];
  delete obj.allOf;

  return obj;
}

function mergeObjects(...objs) {
  let mergedObj = {};

  for (let obj of objs) {
    if (obj) {
      mergedObj = { ...mergedObj, ...obj };
    }
  }

  return mergedObj;
}

function removeParentFromAllOf(child, parentName) {
  if (!child.allOf) {
    return false;
  }

  const initialLength = child.allOf.length;
  child.allOf = child.allOf.filter((childAllOfItem) => {
    const objName = getObjectNameFromReference(childAllOfItem);
    return objName !== parentName;
  });

  return initialLength !== child.allOf.length;
}

// For string reference fetch object from openapi
function resolveOpenAPIReference(openapi, ref) {
  if (!ref.startsWith("#/")) {
    throw new Error("Invalid reference format: " + ref);
  }
  const parts = ref.split("/");
  // Skip the first empty part
  parts.shift();

  let current = openapi;
  for (const part of parts) {
    if (!current.hasOwnProperty(part)) {
      throw new Error("Reference not found: + ref");
    }
    current = current[part];
  }
  return current;
}

module.exports = {
  X_XGEN_DISCRIMINATOR_KEY,
  removeParentFromAllOf,
  detectDuplicates,
  mergeEnumValues,
  mergeVariantEnums,
  mergeObjects,
  filterObjectProperties,
  flattenAllOfObject,
  resolveOpenAPIReference,
};
