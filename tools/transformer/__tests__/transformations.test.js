const fs = require("fs");
const { test, beforeEach, expect, jest: jestGlobal } = require("@jest/globals");
const {
  applyModelNameTransformations,
  transformAllOf,
  transformOneOf,
  applyAnyOfTransformations,
  applyDiscriminatorTransformations,
  applyOneOfTransformations,
  applyOperationIdOverrides,
  applyServersValidation,
  applyRemoveEnumsTransformations,
} = require("../src/transformations");
const cases = require("./transformations-snapshots");
const {
  cloudProviderAccessFeatureUsageTransformation,
} = require("../src/atlasTransformations");
const { runFlatteningTransformations } = require("../src/atlasTransformations");

let api = {};
beforeEach(() => {
  api = JSON.parse(fs.readFileSync(__dirname + "/input.json", "utf8"));
});

// Mirrors the Logs integration request: LogIntegrationRequest is
// discriminated by `type`, and its OTEL_LOG_EXPORT variant is itself
// discriminated by `authType` (HEADER uses otelSuppliedHeaders, OAUTH2 uses
// oauthConfig). Variants use allOf $refs to their base, as in the Atlas spec.
const buildNestedLogIntegrationApi = () => {
  const schemas = {
    LogIntegrationRequest: {
      description: "Request schema for creating or updating a log integration.",
      discriminator: {
        mapping: {
          OTEL_LOG_EXPORT: "#/components/schemas/OtelLogIntegrationRequest",
          S3_LOG_EXPORT: "#/components/schemas/S3LogIntegrationRequest",
        },
        propertyName: "type",
      },
      oneOf: [
        { $ref: "#/components/schemas/OtelLogIntegrationRequest" },
        { $ref: "#/components/schemas/S3LogIntegrationRequest" },
      ],
      properties: {
        logTypes: { type: "array", items: { type: "string" } },
        type: {
          type: "string",
          enum: ["OTEL_LOG_EXPORT", "S3_LOG_EXPORT"],
        },
      },
      required: ["logTypes", "type"],
      type: "object",
    },
    OtelLogIntegrationRequest: {
      allOf: [
        { $ref: "#/components/schemas/LogIntegrationRequest" },
        {
          properties: {
            otelEndpoint: { type: "string" },
            authType: { type: "string", enum: ["HEADER", "OAUTH2"] },
          },
          type: "object",
        },
      ],
      description: "OTel log export integration.",
      discriminator: {
        mapping: {
          HEADER: "#/components/schemas/OtelHeaderAuthLogIntegrationRequest",
          OAUTH2: "#/components/schemas/OtelOauthLogIntegrationRequest",
        },
        propertyName: "authType",
      },
      oneOf: [
        { $ref: "#/components/schemas/OtelHeaderAuthLogIntegrationRequest" },
        { $ref: "#/components/schemas/OtelOauthLogIntegrationRequest" },
      ],
      required: ["logTypes", "otelEndpoint", "type"],
      type: "object",
    },
    OtelHeaderAuthLogIntegrationRequest: {
      allOf: [
        { $ref: "#/components/schemas/OtelLogIntegrationRequest" },
        {
          properties: {
            otelSuppliedHeaders: {
              type: "array",
              items: { type: "string" },
            },
            authType: { type: "string", enum: ["HEADER"] },
          },
          type: "object",
        },
      ],
      // authType is required in the leaf's input, so the nested entries'
      // exclusion of the nested propertyName is exercised, not vacuous.
      required: ["otelSuppliedHeaders", "authType"],
      type: "object",
    },
    OtelOauthLogIntegrationRequest: {
      allOf: [
        { $ref: "#/components/schemas/OtelLogIntegrationRequest" },
        {
          properties: {
            oauthConfig: {
              type: "object",
              properties: { clientId: { type: "string" } },
            },
            authType: { type: "string", enum: ["OAUTH2"] },
          },
          type: "object",
        },
      ],
      required: ["oauthConfig"],
      type: "object",
    },
    S3LogIntegrationRequest: {
      allOf: [
        { $ref: "#/components/schemas/LogIntegrationRequest" },
        {
          properties: { bucketName: { type: "string" } },
          type: "object",
        },
      ],
      required: ["bucketName"],
      type: "object",
    },
  };
  return { components: { schemas } };
};

test("Transform oneOf enum", () => {
  transformOneOf(
    ".components.schemas.ApiAtlasRegionConfigView.properties.regionName",
    api,
  );
  expect(
    api.components.schemas.ApiAtlasRegionConfigView.properties.regionName,
  ).toMatchInlineSnapshot(cases.EnumOneOf);
});

test("Transform oneOf model", () => {
  transformOneOf(".components.schemas.ApiAtlasHardwareSpecView", api);
  expect(
    api.components.schemas.ApiAtlasHardwareSpecView.properties,
  ).toMatchInlineSnapshot(cases.PropertiesOneOf);
});

test("Transform nested oneOf preserves inline allOf properties", () => {
  transformOneOf(".components.schemas.StreamsDataCatalogConnection", api);
  transformOneOf(".components.schemas.StreamsConnection", api);
  expect(
    api.components.schemas.StreamsConnection.properties,
  ).toMatchInlineSnapshot(cases.NestedOneOfInlineAllOfProperties);
});

test("Transform nested anyOf preserves inline allOf properties", () => {
  applyAnyOfTransformations(api);
  expect(
    api.components.schemas.AnyOfConnection.properties,
  ).toMatchInlineSnapshot(cases.NestedAnyOfInlineAllOfProperties);
});

test("Transform oneOf model unions the enum values of duplicate properties", () => {
  const api = {
    components: {
      schemas: {
        ThirdPartyIntegration: {
          oneOf: [
            {
              title: "AwsLogIntegration",
              properties: {
                type: { type: "string", enum: ["AWS_S3", "GCS"] },
              },
            },
            {
              title: "AzureLogIntegration",
              properties: {
                type: { type: "string", enum: ["AZURE_LOG_EXPORT"] },
              },
            },
          ],
        },
      },
    },
  };
  applyOneOfTransformations(api);
  expect(
    api.components.schemas.ThirdPartyIntegration.properties.type.enum,
  ).toEqual(["AWS_S3", "GCS", "AZURE_LOG_EXPORT"]);
});

test("Transform anyOf model unions the enum values of duplicate properties", () => {
  const api = {
    components: {
      schemas: {
        Tokenizer: {
          anyOf: [
            {
              title: "WhitespaceTokenizer",
              properties: {
                type: { type: "string", enum: ["WHITESPACE"] },
              },
            },
            {
              title: "NgramTokenizer",
              properties: {
                type: { type: "string", enum: ["NGRAM"] },
              },
            },
          ],
        },
      },
    },
  };
  applyAnyOfTransformations(api);
  expect(api.components.schemas.Tokenizer.properties.type.enum).toEqual([
    "WHITESPACE",
    "NGRAM",
  ]);
});

test("Transform oneOf model with discriminator emits x-xgen-discriminator extension", () => {
  transformOneOf(".components.schemas.ApiAtlasRegionConfigView", api);
  const result = api.components.schemas.ApiAtlasRegionConfigView;

  // Extension is present and discriminator/oneOf are removed
  expect(result["x-xgen-discriminator"]).toBeDefined();
  expect(result.discriminator).toBeUndefined();
  expect(result.oneOf).toBeUndefined();

  // Snapshot the full extension
  expect(result["x-xgen-discriminator"]).toMatchInlineSnapshot(
    cases.DiscriminatorExtension,
  );
});

test("Transform AllOf model", () => {
  transformAllOf(".components.schemas.ApiAtlasRegionConfigView", api);
  expect(api.components.schemas.ApiAtlasRegionConfigView).toMatchInlineSnapshot(
    cases.ParentAllOf,
  );
  expect(
    api.components.schemas.ApiAtlasAWSRegionConfigView,
  ).toMatchInlineSnapshot(cases.ChildAllOf);
});

test("Transform already transformed model ", () => {
  // First transform
  transformAllOf(".components.schemas.ApiAtlasRegionConfigView", api);
  // Second transform with no effect
  transformAllOf(".components.schemas.ApiAtlasRegionConfigView", api);

  expect(api.components.schemas.ApiAtlasRegionConfigView).toMatchInlineSnapshot(
    cases.ParentAllOf,
  );
  expect(
    api.components.schemas.ApiAtlasAWSRegionConfigView,
  ).toMatchInlineSnapshot(cases.ChildAllOf);
});

test("applyModelNameTransformations", () => {
  api = applyModelNameTransformations(api, "ApiAtlas", "View");
  api = applyModelNameTransformations(api, "Api", "View");
  for (const modelKey in api.components.schemas) {
    expect(modelKey.startsWith("ApiAtlas")).toBeFalsy();
    expect(modelKey.startsWith("Api")).toBeFalsy();
    expect(modelKey.endsWith("View")).toBeFalsy();
  }
});

test("applyOperationIdOverrides", () => {
  api = applyOperationIdOverrides(api);
  expect(
    api.paths["/api/atlas/v1.5/groups/{groupId}/clusters"].post.operationId,
  ).toEqual("createCluster");
  expect(api.paths["/api/atlas/v2/example/info"].get.operationId).toEqual(
    "getVersionedExample",
  );
  expect(
    api.paths["/api/atlas/v2/example/info"].get["x-xgen-operation-id-override"],
  ).toBeFalsy();
});

describe("applyServersValidation", () => {
  const singleRootServer = {
    servers: [{ url: "https://cloud.mongodb.com" }],
    paths: {
      "/api/atlas/v2/groups": { get: { operationId: "listGroups" } },
    },
  };

  test("passes with exactly one root server and no operation-level servers", () => {
    expect(applyServersValidation(singleRootServer)).toBe(singleRootServer);
  });

  test("throws when root servers are missing", () => {
    expect(() => applyServersValidation({ paths: {} })).toThrow(
      /exactly one root server/,
    );
  });

  test("throws when multiple root servers are defined", () => {
    const multipleServers = {
      servers: [
        { url: "https://cloud.mongodb.com" },
        { url: "https://api.mongodb.com" },
      ],
      paths: {},
    };
    expect(() => applyServersValidation(multipleServers)).toThrow(
      /exactly one root server/,
    );
  });

  test("throws when a path-level servers block is defined", () => {
    const pathServers = {
      servers: [{ url: "https://cloud.mongodb.com" }],
      paths: {
        "/api/atlas/v2/groups": {
          servers: [{ url: "https://api.mongodb.com" }],
          get: { operationId: "listGroups" },
        },
      },
    };
    expect(() => applyServersValidation(pathServers)).toThrow(
      /servers block at path level/,
    );
  });

  test("throws when an operation-level servers block is defined", () => {
    const operationServers = {
      servers: [{ url: "https://cloud.mongodb.com" }],
      paths: {
        "/api/atlas/v2/groups": {
          get: {
            operationId: "listGroups",
            servers: [{ url: "https://api.mongodb.com" }],
          },
        },
      },
    };
    expect(() => applyServersValidation(operationServers)).toThrow(
      /servers block at operation level/,
    );
  });
});

describe("applyRemoveEnumsTransformations", () => {
  test("appends enum values to the description of every property", () => {
    applyRemoveEnumsTransformations(api);
    expect(
      api.components.schemas.ApiAtlasClusterDescriptionV15View.properties,
    ).toMatchInlineSnapshot(cases.EnumDescriptionsProperties);
  });

  test("creates the description when the property has none", () => {
    const schema = {
      type: "string",
      enum: ["REPLICASET", "SHARDED", "GEOSHARDED"],
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.description).toEqual(
      "Possible values are `REPLICASET`, `SHARDED`, and `GEOSHARDED`.",
    );
    expect(schema.enum).toBeUndefined();
  });

  test("appends to an existing description", () => {
    const schema = {
      description: "Classification of the cluster's role.",
      type: "string",
      enum: ["REPLICASET", "SHARDED"],
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.description).toEqual(
      "Classification of the cluster's role. Possible values are `REPLICASET` and `SHARDED`.",
    );
  });

  test("leaves descriptions that already mention possible values untouched", () => {
    const schema = {
      description:
        "Policy that controls delegated access. Possible values are `DISALLOWED` and `READ_WRITE`.",
      type: "string",
      enum: ["DISALLOWED", "READ_WRITE"],
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.description).toEqual(
      "Policy that controls delegated access. Possible values are `DISALLOWED` and `READ_WRITE`.",
    );
  });

  test("annotates enums nested in items and oneOf entries", () => {
    const schema = {
      type: "object",
      properties: {
        regionName: {
          type: "object",
          oneOf: [
            { title: "AWS Regions", type: "string", enum: ["US_EAST_1"] },
            { title: "Azure Regions", type: "string", enum: ["US_CENTRAL"] },
          ],
        },
        versions: {
          type: "array",
          items: { type: "string", enum: ["4.0", "4.2"] },
        },
      },
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema).toMatchInlineSnapshot(cases.NestedEnumDescriptions);
  });

  test("annotates the array property with the enum values of its items", () => {
    const schema = {
      type: "object",
      properties: {
        logTypes: {
          description: "Array of log types exported by this integration.",
          type: "array",
          items: { type: "string", enum: ["MONGOD", "MONGOS"] },
        },
      },
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.properties.logTypes.description).toEqual(
      "Array of log types exported by this integration. Possible values are `MONGOD` and `MONGOS`.",
    );
    expect(schema.properties.logTypes.items.description).toEqual(
      "Possible values are `MONGOD` and `MONGOS`.",
    );
  });

  test("annotates the parameter's own description, not only its schema", () => {
    const schema = {
      components: { schemas: {} },
      paths: {
        "/groups/{groupId}": {
          get: {
            operationId: "getGroup",
            parameters: [
              {
                name: "view",
                in: "query",
                description: "The view of the group.",
                schema: { type: "string", enum: ["ADMIN", "TENANT"] },
              },
              {
                name: "m",
                in: "query",
                description: "Types of measurement to request.",
                schema: {
                  type: "array",
                  items: {
                    type: "string",
                    enum: ["ASSERT_MSG", "OP_COUNTERS"],
                  },
                },
              },
              {
                name: "groupId",
                in: "path",
                required: true,
                description:
                  "Unique 24-hexadecimal digit string that identifies the group.",
                schema: { type: "string", enum: ["ABC123"] },
              },
            ],
          },
        },
      },
    };
    applyRemoveEnumsTransformations(schema);
    const parameters = schema.paths["/groups/{groupId}"].get.parameters;
    expect(parameters[0].description).toEqual(
      "The view of the group. Possible values are `ADMIN` and `TENANT`.",
    );
    expect(parameters[1].description).toEqual(
      "Types of measurement to request. Possible values are `ASSERT_MSG` and `OP_COUNTERS`.",
    );
    expect(parameters[2].description).toEqual(
      "Unique 24-hexadecimal digit string that identifies the group. Possible values are `ABC123`.",
    );
    // The schema's own description is annotated too (pinned: intentional,
    // it is harmless and some docs pages render it).
    expect(parameters[0].schema.description).toEqual(
      "Possible values are `ADMIN` and `TENANT`.",
    );
    expect(parameters[1].schema.items.description).toEqual(
      "Possible values are `ASSERT_MSG` and `OP_COUNTERS`.",
    );
    for (const parameter of parameters) {
      expect(parameter.schema.enum).toBeUndefined();
    }
  });

  test("appends only the values missing from a partial list", () => {
    const schema = {
      description: "Possible values are `M0`, `M2`, and `M5`.",
      type: "string",
      enum: ["M0", "M2", "M5", "M10", "M40"],
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.description).toEqual(
      "Possible values are `M0`, `M2`, and `M5`. Additional possible values are `M10` and `M40`.",
    );
  });

  test("adds a period between the description and the sentence when missing", () => {
    const schema = {
      description: "Name of the cluster",
      type: "string",
      enum: ["CLUSTER_1"],
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.description).toEqual(
      "Name of the cluster. Possible values are `CLUSTER_1`.",
    );
  });

  test("annotates descriptions that only mention possible values in passing", () => {
    const schema = {
      description: "Not all possible values apply here.",
      type: "string",
      enum: ["DISALLOWED", "READ_WRITE"],
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.description).toEqual(
      "Not all possible values apply here. Possible values are `DISALLOWED` and `READ_WRITE`.",
    );
  });

  test("leaves the 'Possible values:' colon form untouched", () => {
    const schema = {
      description:
        "Role of the cluster. Possible values: `NONE` (regular user cluster), `SYSTEM` (internal).",
      type: "string",
      enum: ["NONE", "SYSTEM"],
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.description).toEqual(
      "Role of the cluster. Possible values: `NONE` (regular user cluster), `SYSTEM` (internal).",
    );
  });

  test("skips null enum values and stringifies objects", () => {
    const schema = {
      type: "string",
      enum: ["A", null, { b: 2 }],
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.description).toEqual(
      'Possible values are `A` and `{"b":2}`.',
    );
  });

  test("handles non-string enum values", () => {
    const schema = {
      type: "integer",
      enum: [0, 7],
    };
    applyRemoveEnumsTransformations({
      components: { schemas: { Schema: schema } },
    });
    expect(schema.description).toEqual("Possible values are `0` and `7`.");
  });
});

describe("cloudProviderAccessFeatureUsageTransformation", () => {
  function variant(featureIdRef) {
    return {
      allOf: [
        { $ref: "#/components/schemas/CloudProviderAccessFeatureUsage" },
        {
          properties: {
            featureId: { $ref: "#/components/schemas/" + featureIdRef },
          },
          type: "object",
        },
      ],
    };
  }

  const buildApi = () => ({
    components: {
      schemas: {
        CloudProviderAccessFeatureUsage: {
          discriminator: {
            mapping: {
              ATLAS_DATA_LAKE:
                "#/components/schemas/CloudProviderAccessDataLakeFeatureUsage",
              ENCRYPTION_AT_REST:
                "#/components/schemas/CloudProviderAccessEncryptionAtRestFeatureUsage",
              PUSH_BASED_LOG_EXPORT:
                "#/components/schemas/CloudProviderAccessPushBasedLogExportFeatureUsage",
            },
            propertyName: "featureType",
          },
          properties: { featureType: { type: "string" } },
          type: "object",
        },
        CloudProviderAccessDataLakeFeatureUsage: variant(
          "CloudProviderAccessFeatureUsageDataLakeFeatureId",
        ),
        CloudProviderAccessEncryptionAtRestFeatureUsage: variant(
          "ApiAtlasCloudProviderAccessFeatureUsageFeatureIdView",
        ),
        CloudProviderAccessPushBasedLogExportFeatureUsage: variant(
          "CloudProviderAccessFeatureUsagePushBasedLogExportFeatureId",
        ),
        CloudProviderAccessFeatureUsageDataLakeFeatureId: {
          properties: {
            groupId: { type: "string" },
            name: { type: "string" },
          },
          type: "object",
        },
        CloudProviderAccessFeatureUsagePushBasedLogExportFeatureId: {
          properties: {
            bucketName: { type: "string" },
            groupId: { type: "string" },
          },
          type: "object",
        },
        // The ENCRYPTION_AT_REST variant points at an empty schema.
        ApiAtlasCloudProviderAccessFeatureUsageFeatureIdView: {
          nullable: true,
          type: "object",
        },
      },
    },
  });

  test("collects every variant featureId into a synthetic oneOf model", () => {
    const api = buildApi();
    cloudProviderAccessFeatureUsageTransformation(api);

    expect(
      api.components.schemas.CloudProviderAccessFeatureUsage.properties
        .featureId,
    ).toEqual({
      $ref: "#/components/schemas/BaseCloudProviderAccessFeatureUsageFeatureId",
    });
    expect(
      api.components.schemas.BaseCloudProviderAccessFeatureUsageFeatureId,
    ).toEqual({
      oneOf: [
        {
          $ref: "#/components/schemas/CloudProviderAccessFeatureUsageDataLakeFeatureId",
        },
        {
          $ref: "#/components/schemas/CloudProviderAccessFeatureUsagePushBasedLogExportFeatureId",
        },
      ],
    });
  });

  test("strips featureId from the variant that is not collected", () => {
    const api = buildApi();
    cloudProviderAccessFeatureUsageTransformation(api);

    // An empty schema cannot be a oneOf entry, but the property still has to go.
    // Leaving it behind would overwrite the synthetic ref during flattening.
    expect(
      api.components.schemas.CloudProviderAccessEncryptionAtRestFeatureUsage
        .allOf[1].properties.featureId,
    ).toBeUndefined();
  });

  test("is a no-op when the parent schema is absent", () => {
    const api = { components: { schemas: {} } };
    expect(() =>
      cloudProviderAccessFeatureUsageTransformation(api),
    ).not.toThrow();
    expect(api.components.schemas).toEqual({});
  });

  test("keeps every variant field through the discriminator and oneOf passes", () => {
    const api = buildApi();
    cloudProviderAccessFeatureUsageTransformation(api);
    applyDiscriminatorTransformations(api);
    applyOneOfTransformations(api);

    // The parent has to survive flattening still pointing at the synthetic model.
    // If a child kept its own featureId it would overwrite this ref, which is the
    // bug the property stripping exists to prevent.
    expect(
      api.components.schemas.CloudProviderAccessFeatureUsage.properties
        .featureId,
    ).toEqual({
      $ref: "#/components/schemas/BaseCloudProviderAccessFeatureUsageFeatureId",
    });

    // The synthetic model is flattened in place, so it ends up holding the fields
    // of every variant rather than only the last one.
    expect(
      Object.keys(
        api.components.schemas.BaseCloudProviderAccessFeatureUsageFeatureId
          .properties,
      ).sort(),
    ).toEqual(["bucketName", "groupId", "name"]);
  });
});

describe("applyOneOfTransformations", () => {
  // Mirrors ObjectStoragePrivateEndpoint*: variants declare regionName and
  // vpcRegionName as an object wrapping a oneOf of a string enum.
  // Variants come before the parent, as in the Atlas spec.
  const buildObjectStorageApi = () => ({
    components: {
      schemas: {
        ObjectStoragePrivateEndpointAWSRequest: {
          allOf: [
            {
              properties: {
                cloudProvider: { enum: ["AWS"], type: "string" },
              },
              type: "object",
            },
            {
              properties: {
                regionName: {
                  description: "AWS region of the S3 bucket.",
                  oneOf: [
                    {
                      description: "AWS Regions.",
                      enum: ["US_EAST_1", "US_WEST_1"],
                      type: "string",
                    },
                  ],
                  type: "object",
                },
                vpcRegionName: {
                  description: "AWS region of the VPC interface endpoint.",
                  oneOf: [
                    {
                      description: "AWS Regions.",
                      enum: ["US_EAST_1", "US_WEST_1"],
                      type: "string",
                    },
                  ],
                  type: "object",
                },
              },
              type: "object",
            },
          ],
          type: "object",
        },
        ObjectStoragePrivateEndpointAzureRequest: {
          allOf: [
            {
              properties: {
                cloudProvider: { enum: ["AZURE"], type: "string" },
              },
              type: "object",
            },
            {
              properties: {
                vpcRegionName: {
                  description: "Azure region of the VPC interface endpoint.",
                  oneOf: [
                    {
                      description: "Azure Regions.",
                      enum: ["US_CENTRAL", "EUROPE_WEST"],
                      type: "string",
                    },
                  ],
                  type: "object",
                },
              },
              type: "object",
            },
          ],
          type: "object",
        },
        ObjectStoragePrivateEndpointRequest: {
          description: "Object Storage private endpoint request.",
          discriminator: {
            mapping: {
              AWS: "#/components/schemas/ObjectStoragePrivateEndpointAWSRequest",
              AZURE:
                "#/components/schemas/ObjectStoragePrivateEndpointAzureRequest",
            },
            propertyName: "cloudProvider",
          },
          oneOf: [
            {
              $ref: "#/components/schemas/ObjectStoragePrivateEndpointAWSRequest",
            },
            {
              $ref: "#/components/schemas/ObjectStoragePrivateEndpointAzureRequest",
            },
          ],
          properties: {
            cloudProvider: { enum: ["AWS", "AZURE"], type: "string" },
          },
          type: "object",
        },
      },
    },
  });

  test("collapses variant properties that wrap a oneOf of a string enum", () => {
    const api = buildObjectStorageApi();
    applyOneOfTransformations(api);

    const properties =
      api.components.schemas.ObjectStoragePrivateEndpointRequest.properties;

    // Only the AWS variant declares regionName.
    expect(properties.regionName).toEqual({
      description: "AWS region of the S3 bucket.",
      enum: ["US_EAST_1", "US_WEST_1"],
      type: "string",
    });

    // Both variants declare vpcRegionName; their enums are unioned so the
    // parent documents every possible value (see mergeVariantEnums), while
    // the last variant's description is kept.
    expect(properties.vpcRegionName).toEqual({
      description: "Azure region of the VPC interface endpoint.",
      enum: ["US_EAST_1", "US_WEST_1", "US_CENTRAL", "EUROPE_WEST"],
      type: "string",
    });
  });

  test("collapses a parent's own oneOf enum before merging variants that declare it too", () => {
    // Mirrors EARPrivateEndpoint: the parent declares regionName like its
    // variants do. Collapsing only the parent's own first throws a type mismatch.
    const region = (enumValue, description) => ({
      description,
      oneOf: [{ enum: [enumValue], type: "string" }],
      type: "object",
    });
    const api = {
      components: {
        schemas: {
          AWSKMSEARPrivateEndpoint: {
            allOf: [
              {
                properties: {
                  regionName: region("US_EAST_1", "AWS region."),
                },
              },
            ],
            title: "AWS KMS EAR Private Endpoint",
            type: "object",
          },
          AzureKeyVaultEARPrivateEndpoint: {
            allOf: [
              {
                properties: {
                  regionName: region("US_CENTRAL", "Azure region."),
                },
              },
            ],
            title: "Azure Key Vault EAR Private Endpoint",
            type: "object",
          },
          EARPrivateEndpoint: {
            oneOf: [
              {
                $ref: "#/components/schemas/AzureKeyVaultEARPrivateEndpoint",
              },
              { $ref: "#/components/schemas/AWSKMSEARPrivateEndpoint" },
            ],
            properties: {
              cloudProvider: { enum: ["AZURE", "AWS"], type: "string" },
              regionName: region(
                "US_CENTRAL",
                "Merged Azure and AWS region enums.",
              ),
            },
            type: "object",
          },
        },
      },
    };

    expect(() => applyOneOfTransformations(api)).not.toThrow();

    // The last variant overwrites the property description, while the enum
    // values of the parent and all variants are unioned (mergeVariantEnums).
    expect(
      api.components.schemas.EARPrivateEndpoint.properties.regionName,
    ).toEqual({
      description: "AWS region.",
      enum: ["US_CENTRAL", "US_EAST_1"],
      type: "string",
    });
  });

  test("collapses a referenced string-enum union before the oneOf that references it", () => {
    // The union must collapse before the oneOf that references it, otherwise
    // the merge throws (no properties or allOf).
    const api = {
      components: {
        schemas: {
          RegionUnion: {
            oneOf: [{ enum: ["US_EAST_1", "US_WEST_1"], type: "string" }],
          },
          Consumer: {
            properties: {
              regionName: {
                oneOf: [{ $ref: "#/components/schemas/RegionUnion" }],
              },
            },
            type: "object",
          },
        },
      },
    };

    expect(() => applyOneOfTransformations(api)).not.toThrow();
    expect(api.components.schemas.Consumer.properties.regionName).toEqual({
      enum: ["US_EAST_1", "US_WEST_1"],
      type: "string",
    });
  });

  test.each([
    ["Branch declared before Node", ["Branch", "Node"]],
    ["Node declared before Branch", ["Node", "Branch"]],
  ])("completes on a recursive union, %s", (_name, declarationOrder) => {
    const definitions = {
      Branch: {
        properties: {
          child: { oneOf: [{ $ref: "#/components/schemas/Node" }] },
        },
        type: "object",
      },
      Node: {
        oneOf: [{ $ref: "#/components/schemas/Branch" }],
        type: "object",
      },
    };
    const schemas = Object.fromEntries(
      declarationOrder.map((name) => [name, definitions[name]]),
    );

    expect(() =>
      applyOneOfTransformations({ components: { schemas } }),
    ).not.toThrow();
  });

  test("keeps the properties of a referenced component that has its own oneOf", () => {
    // Only the outer oneOf is transformed; the inner one must collapse on
    // demand, otherwise its variants' properties are dropped.
    transformOneOf(".components.schemas.StreamsConnection", api);

    expect(
      api.components.schemas.StreamsConnection.properties,
    ).toMatchInlineSnapshot(cases.NestedOneOfInlineAllOfProperties);
  });
});

describe("applyOneOfTransformations with nested discriminators", () => {
  const expectedOtelNestedDiscriminator = {
    propertyName: "authType",
    mapping: {
      HEADER: {
        properties: ["otelSuppliedHeaders", "authType"],
        required: ["otelSuppliedHeaders"],
      },
      OAUTH2: {
        properties: ["oauthConfig", "authType"],
        required: ["oauthConfig"],
      },
    },
  };

  test.each([
    ["parent declared before the variants", false],
    ["variants declared before the parent", true],
  ])(
    "emits nested discriminators for variant-scoped discriminated oneOfs (%s)",
    (_name, reverseOrder) => {
      const api = buildNestedLogIntegrationApi();
      if (reverseOrder) {
        api.components.schemas = Object.fromEntries(
          Object.entries(api.components.schemas).reverse(),
        );
      }

      applyOneOfTransformations(api, { nestedDiscriminators: true });

      const extension =
        api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"];

      expect(extension).toEqual({
        propertyName: "type",
        mapping: {
          OTEL_LOG_EXPORT: {
            properties: [
              "otelSuppliedHeaders",
              "authType",
              "oauthConfig",
              "otelEndpoint",
            ],
            required: ["otelEndpoint"],
            discriminator: expectedOtelNestedDiscriminator,
          },
          S3_LOG_EXPORT: {
            properties: ["bucketName"],
            required: ["bucketName"],
          },
        },
      });

      // The variant keeps its own extension, unchanged by the parent's.
      expect(
        api.components.schemas.OtelLogIntegrationRequest[
          "x-xgen-discriminator"
        ],
      ).toEqual(expectedOtelNestedDiscriminator);
    },
  );

  test("does not emit nested discriminators by default", () => {
    const api = buildNestedLogIntegrationApi();
    applyOneOfTransformations(api);

    const mapping =
      api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
        .mapping;

    expect(mapping.OTEL_LOG_EXPORT).toEqual({
      properties: [
        "otelSuppliedHeaders",
        "authType",
        "oauthConfig",
        "otelEndpoint",
      ],
      required: ["otelEndpoint"],
    });
    expect(mapping.OTEL_LOG_EXPORT.discriminator).toBeUndefined();

    // The variant keeps emitting its own extension, as before this change.
    expect(
      api.components.schemas.OtelLogIntegrationRequest["x-xgen-discriminator"],
    ).toEqual(expectedOtelNestedDiscriminator);
  });

  test("propagates nested discriminators through three levels", () => {
    const api = buildNestedLogIntegrationApi();
    api.components.schemas.OtelOauthLogIntegrationRequest = {
      allOf: [
        { $ref: "#/components/schemas/OtelLogIntegrationRequest" },
        {
          properties: {
            oauthConfig: {
              type: "object",
              properties: { clientId: { type: "string" } },
            },
            authType: { type: "string", enum: ["OAUTH2"] },
            flow: {
              type: "string",
              enum: ["CLIENT_CREDENTIALS", "DEVICE_CODE"],
            },
          },
          type: "object",
        },
      ],
      discriminator: {
        mapping: {
          CLIENT_CREDENTIALS:
            "#/components/schemas/OauthClientCredentialsLogIntegrationRequest",
          DEVICE_CODE:
            "#/components/schemas/OauthDeviceCodeLogIntegrationRequest",
        },
        propertyName: "flow",
      },
      oneOf: [
        {
          $ref: "#/components/schemas/OauthClientCredentialsLogIntegrationRequest",
        },
        { $ref: "#/components/schemas/OauthDeviceCodeLogIntegrationRequest" },
      ],
      required: ["oauthConfig"],
      type: "object",
    };
    api.components.schemas.OauthClientCredentialsLogIntegrationRequest = {
      allOf: [
        { $ref: "#/components/schemas/OtelOauthLogIntegrationRequest" },
        {
          properties: {
            clientSecret: { type: "string", format: "password" },
            flow: { type: "string", enum: ["CLIENT_CREDENTIALS"] },
          },
          type: "object",
        },
      ],
      required: ["clientSecret"],
      type: "object",
    };
    api.components.schemas.OauthDeviceCodeLogIntegrationRequest = {
      allOf: [
        { $ref: "#/components/schemas/OtelOauthLogIntegrationRequest" },
        {
          properties: {
            deviceCode: { type: "string" },
            flow: { type: "string", enum: ["DEVICE_CODE"] },
          },
          type: "object",
        },
      ],
      required: ["deviceCode"],
      type: "object",
    };

    applyOneOfTransformations(api, { nestedDiscriminators: true });

    const otelEntry =
      api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
        .mapping.OTEL_LOG_EXPORT;

    // Mid-level entries include the deeper subtree's variant-specific
    // properties (those variants collapse before the mid-level extension is
    // built), while `required` stays level-local: conditional requireds of
    // deeper variants are only recorded in the nested metadata.
    expect(otelEntry.discriminator).toEqual({
      propertyName: "authType",
      mapping: {
        HEADER: {
          properties: ["otelSuppliedHeaders", "authType"],
          required: ["otelSuppliedHeaders"],
        },
        OAUTH2: {
          properties: [
            "clientSecret",
            "flow",
            "deviceCode",
            "oauthConfig",
            "authType",
          ],
          required: ["oauthConfig"],
          discriminator: {
            propertyName: "flow",
            mapping: {
              CLIENT_CREDENTIALS: {
                properties: ["clientSecret", "flow"],
                required: ["clientSecret"],
              },
              DEVICE_CODE: {
                properties: ["deviceCode", "flow"],
                required: ["deviceCode"],
              },
            },
          },
        },
      },
    });
  });

  test("skips nested metadata when the nested propertyName is shared with the outer base", () => {
    // The consumer requires the nested propertyName to be listed among the
    // variant's properties; when the outer base already declares it, it is
    // filtered out of the variant entry and the nested declaration would be
    // discarded downstream, so it is not emitted.
    const api = buildNestedLogIntegrationApi();
    api.components.schemas.LogIntegrationRequest.properties.authType = {
      type: "string",
      enum: ["HEADER", "OAUTH2"],
    };

    applyOneOfTransformations(api, { nestedDiscriminators: true });

    const mapping =
      api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
        .mapping;

    expect(mapping.OTEL_LOG_EXPORT.properties).not.toContain("authType");
    expect(mapping.OTEL_LOG_EXPORT.discriminator).toBeUndefined();

    // The variant's own extension is unrelated to the outer base and stays.
    expect(
      api.components.schemas.OtelLogIntegrationRequest["x-xgen-discriminator"],
    ).toEqual(expectedOtelNestedDiscriminator);
  });

  test.each([
    ["default", {}],
    ["nested discriminators enabled", { nestedDiscriminators: true }],
  ])(
    "unions the nested selector's enum values declared only by the variants (%s)",
    (_name, options) => {
      // Mirrors StreamsConnection → DataCatalog → catalogProvider: the nested
      // selector is declared only by the nested variants with single-value
      // enums, and no union is pre-seeded on the intermediate schema.
      const api = buildNestedLogIntegrationApi();
      delete api.components.schemas.OtelLogIntegrationRequest.allOf[1]
        .properties.authType;

      applyOneOfTransformations(api, options);

      // The inner collapse unions the variants' single-value enums instead of
      // keeping the last one, and the outer collapse propagates the union.
      expect(
        api.components.schemas.OtelLogIntegrationRequest.properties.authType
          .enum,
      ).toEqual(["HEADER", "OAUTH2"]);
      expect(
        api.components.schemas.LogIntegrationRequest.properties.authType.enum,
      ).toEqual(["HEADER", "OAUTH2"]);
    },
  );

  test("flattens an inner oneOf without a discriminator without nested metadata", () => {
    const api = buildNestedLogIntegrationApi();
    // The inner variants exist but the OTEL variant no longer declares its
    // discriminator: its inner oneOf still collapses and the inner fields
    // still flatten, with no nested metadata to emit.
    delete api.components.schemas.OtelLogIntegrationRequest.discriminator;

    applyOneOfTransformations(api, { nestedDiscriminators: true });

    const mapping =
      api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
        .mapping;
    expect(mapping.OTEL_LOG_EXPORT.discriminator).toBeUndefined();

    const properties = api.components.schemas.LogIntegrationRequest.properties;
    expect(properties.otelSuppliedHeaders).toBeDefined();
    expect(properties.oauthConfig).toBeDefined();
    expect(properties.authType).toBeDefined();

    // No extension is emitted on the variant without a discriminator.
    expect(
      api.components.schemas.OtelLogIntegrationRequest["x-xgen-discriminator"],
    ).toBeUndefined();
  });

  test("reprocessing an opt-in flattened spec leaves nested entries untouched", () => {
    // The nested entries store a `discriminator` key inside the extension.
    // A second flattening pass must not treat them as OpenAPI discriminators.
    const api = buildNestedLogIntegrationApi();
    api.paths = {
      "/api/atlas/v2/logIntegrations": {
        post: {
          operationId: "createLogIntegration",
          requestBody: {
            content: {
              "application/json": {
                schema: {
                  $ref: "#/components/schemas/LogIntegrationRequest",
                },
              },
            },
          },
          responses: { 201: { description: "Created" } },
        },
      },
    };

    applyOneOfTransformations(api, { nestedDiscriminators: true });
    const extension =
      api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"];

    let reprocessed;
    expect(() => {
      reprocessed = runFlatteningTransformations(api, {
        nestedDiscriminators: true,
      });
    }).not.toThrow();

    expect(
      reprocessed.components.schemas.LogIntegrationRequest[
        "x-xgen-discriminator"
      ],
    ).toEqual(extension);
  });
});

describe("x-xgen-discriminator defaultMapping", () => {
  // Two mapping keys pointing at the same schema, to exercise ambiguity.
  const buildSharedTargetApi = (extra) => {
    const api = {
      components: {
        schemas: {
          LogIntegrationRequest: {
            discriminator: {
              mapping: {
                HEADER: "#/components/schemas/HeaderAuthLogIntegrationRequest",
                OAUTH2: "#/components/schemas/HeaderAuthLogIntegrationRequest",
              },
              propertyName: "type",
              ...((extra && extra.discriminator) || {}),
            },
            oneOf: [
              {
                $ref: "#/components/schemas/HeaderAuthLogIntegrationRequest",
              },
            ],
            properties: { type: { type: "string" } },
            type: "object",
          },
          HeaderAuthLogIntegrationRequest: {
            allOf: [
              { $ref: "#/components/schemas/LogIntegrationRequest" },
              {
                properties: { otelSuppliedHeaders: { type: "array" } },
                type: "object",
              },
            ],
            required: ["otelSuppliedHeaders"],
            type: "object",
          },
        },
      },
    };
    if (extra && extra.schemaExtensions) {
      Object.assign(
        api.components.schemas.LogIntegrationRequest,
        extra.schemaExtensions,
      );
    }
    return api;
  };

  const buildTopLevelDefaultApi = (defaultFields) => {
    const api = {
      components: {
        schemas: {
          LogIntegrationRequest: {
            discriminator: {
              mapping: {
                OTEL_LOG_EXPORT:
                  "#/components/schemas/OtelLogIntegrationRequest",
                S3_LOG_EXPORT: "#/components/schemas/S3LogIntegrationRequest",
              },
              propertyName: "type",
              ...((defaultFields && defaultFields.discriminator) || {}),
            },
            oneOf: [
              { $ref: "#/components/schemas/OtelLogIntegrationRequest" },
              { $ref: "#/components/schemas/S3LogIntegrationRequest" },
            ],
            properties: { type: { type: "string" } },
            type: "object",
          },
          OtelLogIntegrationRequest: {
            allOf: [
              { $ref: "#/components/schemas/LogIntegrationRequest" },
              {
                properties: { otelEndpoint: { type: "string" } },
                type: "object",
              },
            ],
            required: ["otelEndpoint"],
            type: "object",
          },
          S3LogIntegrationRequest: {
            allOf: [
              { $ref: "#/components/schemas/LogIntegrationRequest" },
              {
                properties: { bucketName: { type: "string" } },
                type: "object",
              },
            ],
            required: ["bucketName"],
            type: "object",
          },
        },
      },
    };
    if (defaultFields && defaultFields.schemaExtension) {
      Object.assign(
        api.components.schemas.LogIntegrationRequest,
        defaultFields.schemaExtension,
      );
    }
    return api;
  };

  test.each([
    ["default mode", {}],
    ["nested discriminators enabled", { nestedDiscriminators: true }],
  ])(
    "emits the schema-level extension default as defaultMapping (%s)",
    (_name, options) => {
      const api = buildTopLevelDefaultApi({
        schemaExtension: { "x-xgen-default-mapping": "S3_LOG_EXPORT" },
      });

      applyOneOfTransformations(api, options);

      const extension =
        api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"];
      expect(extension.defaultMapping).toEqual("S3_LOG_EXPORT");

      // The source extension is consumed after capture.
      expect(
        api.components.schemas.LogIntegrationRequest["x-xgen-default-mapping"],
      ).toBeUndefined();
    },
  );

  test.each([
    ["schema name form", "S3LogIntegrationRequest"],
    ["URI reference form", "#/components/schemas/S3LogIntegrationRequest"],
  ])(
    "resolves the OpenAPI 3.2 discriminator.defaultMapping to its key (%s)",
    (_name, defaultValue) => {
      const api = buildTopLevelDefaultApi({
        discriminator: { defaultMapping: defaultValue },
      });

      applyOneOfTransformations(api);

      expect(
        api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
          .defaultMapping,
      ).toEqual("S3_LOG_EXPORT");
    },
  );

  test("emits the resolved key when both declarations agree", () => {
    const api = buildTopLevelDefaultApi({
      schemaExtension: { "x-xgen-default-mapping": "S3_LOG_EXPORT" },
      discriminator: { defaultMapping: "S3LogIntegrationRequest" },
    });

    applyOneOfTransformations(api);

    expect(
      api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
        .defaultMapping,
    ).toEqual("S3_LOG_EXPORT");
  });

  test("throws when both default declarations resolve to different keys", () => {
    const api = buildTopLevelDefaultApi({
      schemaExtension: { "x-xgen-default-mapping": "S3_LOG_EXPORT" },
      discriminator: { defaultMapping: "OtelLogIntegrationRequest" },
    });

    expect(() => applyOneOfTransformations(api)).toThrow(
      /resolve to different mapping keys/,
    );
  });

  test("throws when the extension default is not a mapping key", () => {
    const api = buildTopLevelDefaultApi({
      schemaExtension: { "x-xgen-default-mapping": "BOGUS" },
    });

    expect(() => applyOneOfTransformations(api)).toThrow(
      /"BOGUS" is not a mapping key. Known keys: OTEL_LOG_EXPORT, S3_LOG_EXPORT/,
    );
  });

  test("throws when the OpenAPI 3.2 default matches no mapping entry", () => {
    const api = buildTopLevelDefaultApi({
      discriminator: { defaultMapping: "NoSuchSchema" },
    });

    expect(() => applyOneOfTransformations(api)).toThrow(
      /does not match any mapping entry/,
    );
  });

  test("throws when the OpenAPI 3.2 default is ambiguous", () => {
    const api = buildSharedTargetApi({
      discriminator: { defaultMapping: "HeaderAuthLogIntegrationRequest" },
    });

    expect(() => applyOneOfTransformations(api)).toThrow(/is ambiguous/);
  });

  test.each([
    [
      "empty extension default",
      { schemaExtension: { "x-xgen-default-mapping": "" } },
    ],
    [
      "non-string extension default",
      { schemaExtension: { "x-xgen-default-mapping": 42 } },
    ],
    ["empty OpenAPI 3.2 default", { discriminator: { defaultMapping: "" } }],
    [
      "non-string OpenAPI 3.2 default",
      { discriminator: { defaultMapping: {} } },
    ],
  ])("throws on invalid default values (%s)", (_name, defaultFields) => {
    const api = buildTopLevelDefaultApi(defaultFields);

    expect(() => applyOneOfTransformations(api)).toThrow(/must be a non-empty/);
  });

  test("throws when a default is declared without a mapping to resolve against", () => {
    const api = buildTopLevelDefaultApi({
      schemaExtension: { "x-xgen-default-mapping": "S3_LOG_EXPORT" },
    });
    delete api.components.schemas.LogIntegrationRequest.discriminator.mapping;

    expect(() => applyOneOfTransformations(api)).toThrow(
      /declares a default mapping but the discriminator has no mapping/,
    );
  });

  test("throws when a default is declared without a propertyName", () => {
    const api = buildTopLevelDefaultApi({
      schemaExtension: { "x-xgen-default-mapping": "S3_LOG_EXPORT" },
    });
    delete api.components.schemas.LogIntegrationRequest.discriminator
      .propertyName;

    expect(() => applyOneOfTransformations(api)).toThrow(
      /declares a default mapping but the discriminator is missing propertyName or mapping/,
    );
  });

  test.each([
    ["default mode", {}],
    ["nested discriminators enabled", { nestedDiscriminators: true }],
  ])(
    "resolves nested defaults on the variant schema (%s)",
    (_name, options) => {
      const api = buildNestedLogIntegrationApi();
      api.components.schemas.OtelLogIntegrationRequest[
        "x-xgen-default-mapping"
      ] = "HEADER";

      applyOneOfTransformations(api, options);

      const childExtension =
        api.components.schemas.OtelLogIntegrationRequest[
          "x-xgen-discriminator"
        ];
      expect(childExtension.defaultMapping).toEqual("HEADER");

      if (options.nestedDiscriminators) {
        expect(
          api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
            .mapping.OTEL_LOG_EXPORT.discriminator.defaultMapping,
        ).toEqual("HEADER");
      } else {
        // Without the flag the nested metadata is not emitted at all.
        expect(
          api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
            .mapping.OTEL_LOG_EXPORT.discriminator,
        ).toBeUndefined();
      }
    },
  );

  test.each([
    [
      "x-xgen-default-mapping",
      { schemaExtension: { "x-xgen-default-mapping": "S3_LOG_EXPORT" } },
    ],
    [
      "discriminator.defaultMapping (schema name)",
      { discriminator: { defaultMapping: "S3LogIntegrationRequest" } },
    ],
    [
      "discriminator.defaultMapping (URI reference)",
      {
        discriminator: {
          defaultMapping: "#/components/schemas/S3LogIntegrationRequest",
        },
      },
    ],
  ])(
    "both input forms produce identical output (%s)",
    (_name, defaultFields) => {
      const api = buildTopLevelDefaultApi(defaultFields);

      applyOneOfTransformations(api);

      // The extension form carries the key directly; the OpenAPI 3.2 form is
      // resolved back to the same key, so the flattened output is identical.
      expect(
        api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"],
      ).toEqual({
        propertyName: "type",
        mapping: {
          OTEL_LOG_EXPORT: {
            properties: ["otelEndpoint"],
            required: ["otelEndpoint"],
          },
          S3_LOG_EXPORT: {
            properties: ["bucketName"],
            required: ["bucketName"],
          },
        },
        defaultMapping: "S3_LOG_EXPORT",
      });
    },
  );

  test("throws when a default is declared on an enum-only or empty synthesized union", () => {
    // A discriminator without explicit oneOf synthesizes oneOf from the
    // mapping; an empty (or enum-only) union cannot carry selector metadata,
    // so the declared default must fail loudly instead of disappearing (and
    // must not leave the source extension stale on the schema).
    const apis = [
      buildTopLevelDefaultApi({
        schemaExtension: { "x-xgen-default-mapping": "BOGUS" },
      }),
      buildTopLevelDefaultApi({
        discriminator: { defaultMapping: "S3LogIntegrationRequest" },
      }),
    ].map((api) => {
      // An empty mapping and no explicit oneOf: the discriminator pass
      // synthesizes oneOf: [], which the oneOf pass treats as enum-only.
      api.components.schemas.LogIntegrationRequest.discriminator.mapping = {};
      delete api.components.schemas.LogIntegrationRequest.oneOf;
      return api;
    });

    for (const api of apis) {
      // Runs both passes so the empty oneOf is synthesized from the mapping.
      expect(() => {
        applyDiscriminatorTransformations(api);
        applyOneOfTransformations(api);
      }).toThrow(/cannot carry selector metadata/);
    }
  });

  test("throws when the resolved default key is empty", () => {
    // A mapping entry with an empty key resolves the OpenAPI 3.2 default to
    // "", which the consumer would read as an absent default.
    const api = buildTopLevelDefaultApi({
      discriminator: { defaultMapping: "S3LogIntegrationRequest" },
    });
    api.components.schemas.LogIntegrationRequest.discriminator.mapping = {
      "": "#/components/schemas/S3LogIntegrationRequest",
      BASE: "#/components/schemas/OtelLogIntegrationRequest",
    };

    expect(() => applyOneOfTransformations(api)).toThrow(
      /is not a non-empty key of the emitted mapping/,
    );
  });

  test("retains prototype-like mapping keys and validates their defaults", () => {
    const api = buildTopLevelDefaultApi({
      schemaExtension: { "x-xgen-default-mapping": "__proto__" },
    });
    // JSON.parse creates "__proto__" as an own property, unlike an object
    // literal, where it would trigger the prototype setter.
    api.components.schemas.LogIntegrationRequest.discriminator.mapping =
      JSON.parse(
        '{"__proto__": "#/components/schemas/S3LogIntegrationRequest", "BASE": "#/components/schemas/OtelLogIntegrationRequest"}',
      );

    applyOneOfTransformations(api);

    const extension =
      api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"];
    expect(extension.defaultMapping).toEqual("__proto__");
    expect(
      Object.prototype.hasOwnProperty.call(extension.mapping, "__proto__"),
    ).toBe(true);
    expect(extension.mapping.__proto__).toEqual({
      properties: ["bucketName"],
      required: ["bucketName"],
    });
  });

  test("keeps defaultMapping stable when reprocessing the flattened output", () => {
    const api = buildTopLevelDefaultApi({
      schemaExtension: { "x-xgen-default-mapping": "S3_LOG_EXPORT" },
    });
    api.paths = {
      "/api/atlas/v2/logIntegrations": {
        post: {
          operationId: "createLogIntegration",
          requestBody: {
            content: {
              "application/json": {
                schema: {
                  $ref: "#/components/schemas/LogIntegrationRequest",
                },
              },
            },
          },
          responses: { 201: { description: "Created" } },
        },
      },
    };

    applyOneOfTransformations(api, { nestedDiscriminators: true });
    // Snapshot the extension so an in-place mutation cannot satisfy the
    // equality check below.
    const extensionSnapshot = JSON.parse(
      JSON.stringify(
        api.components.schemas.LogIntegrationRequest["x-xgen-discriminator"],
      ),
    );

    const reprocessed = runFlatteningTransformations(api, {
      nestedDiscriminators: true,
    });

    expect(
      reprocessed.components.schemas.LogIntegrationRequest[
        "x-xgen-discriminator"
      ],
    ).toEqual(extensionSnapshot);
  });
});
