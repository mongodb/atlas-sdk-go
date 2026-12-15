const removeField = require("../engine/removeField");

/**
 * Formats the enum values as a sentence that can be appended to a description,
 * e.g. `Possible values are `AWS`, `AZURE`, and `GCP`.` The wording and
 * backticks follow the style already used in the upstream spec descriptions.
 * @param {*} values enum values
 * @returns the sentence describing the possible values
 */
function enumValuesToSentence(values) {
  // Null and undefined carry no usable value, so they are skipped; objects
  // and arrays become their JSON form instead of "[object Object]".
  const formatted = values
    .filter((value) => value !== null && value !== undefined)
    .map(
      (value) =>
        "`" +
        (typeof value === "object" ? JSON.stringify(value) : String(value)) +
        "`",
    );
  if (formatted.length === 1) {
    return "Possible values are " + formatted[0] + ".";
  }
  const last = formatted[formatted.length - 1];
  const head = formatted.slice(0, -1).join(", ");
  if (formatted.length === 2) {
    return "Possible values are " + head + " and " + last + ".";
  }
  return "Possible values are " + head + ", and " + last + ".";
}

/**
 * Appends the possible values to the description of the given schema object,
 * creating the description when it is missing. Descriptions that already
 * document the possible values are left untouched.
 * @param {*} obj schema object holding an enum
 */
function appendEnumValuesToDescription(obj, enumValues = obj.enum) {
  if (!Array.isArray(enumValues) || enumValues.length === 0) {
    return;
  }
  if (
    typeof obj.description === "string" &&
    /possible values?(\s+(are|is|include)\b|:)/i.test(obj.description)
  ) {
    return;
  }
  const sentence = enumValuesToSentence(enumValues);
  if (typeof obj.description === "string" && obj.description.length > 0) {
    obj.description = obj.description.replace(/\s+$/, "") + " " + sentence;
  } else {
    obj.description = sentence;
  }
}

/**
 * Remove all enums from the schema.
 * Enums would not allow us to ensure API contract and will introduce breaking changes.
 * Enums should be defined as metadata in the schema.
 * The values are preserved by appending them to the description of whatever
 * holds the enum ("Possible values are ...") before the field is deleted.
 * @param {*} api OpenAPI JSON File
 * @returns OpenAPI JSON File
 */
function applyRemoveEnumsTransformations(api) {
  function annotateEnumDescriptions(obj) {
    if (typeof obj !== "object" || obj === null) {
      return;
    }
    if (Array.isArray(obj)) {
      for (const item of obj) {
        annotateEnumDescriptions(item);
      }
      return;
    }
    if (obj.hasOwnProperty("enum")) {
      appendEnumValuesToDescription(obj);
    }
    // Array properties hold the enum on their items schema, but the model
    // templates render the containing property's description, so the allowed
    // element values must be annotated there as well.
    if (obj.items && Array.isArray(obj.items.enum)) {
      appendEnumValuesToDescription(obj, obj.items.enum);
    }
    // Request-builder doc comments, @param lines and the API docs render the
    // parameter's own description, not its schema's, so the allowed values
    // must be annotated there as well. Covers inline parameters and
    // components.parameters alike, since the walk visits both.
    if (
      typeof obj.in === "string" &&
      obj.schema &&
      typeof obj.schema === "object"
    ) {
      const schema = obj.schema;
      appendEnumValuesToDescription(
        obj,
        Array.isArray(schema.enum) ? schema.enum : schema.items?.enum,
      );
    }
    for (const prop in obj) {
      if (obj.hasOwnProperty(prop)) {
        annotateEnumDescriptions(obj[prop]);
      }
    }
  }

  annotateEnumDescriptions(api);
  return removeField(api, "enum");
}

module.exports = {
  applyRemoveEnumsTransformations,
  enumValuesToSentence,
};
