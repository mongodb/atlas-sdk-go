// Mirrors the Logs integration request family: LogIntegrationRequest is
// discriminated by `type`, and its OTEL_LOG_EXPORT variant is itself
// discriminated by `authType` (HEADER uses otelSuppliedHeaders, OAUTH2 uses
// oauthConfig). Variants use allOf $refs to their base, as in the Atlas spec.
function buildNestedLogIntegrationApi() {
  return {
    components: {
      schemas: {
        LogIntegrationRequest: {
          description:
            "Request schema for creating or updating a log integration.",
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
              HEADER:
                "#/components/schemas/OtelHeaderAuthLogIntegrationRequest",
              OAUTH2: "#/components/schemas/OtelOauthLogIntegrationRequest",
            },
            propertyName: "authType",
          },
          oneOf: [
            {
              $ref: "#/components/schemas/OtelHeaderAuthLogIntegrationRequest",
            },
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
      },
    },
  };
}

module.exports = { buildNestedLogIntegrationApi, buildDefaultMappingApi };

// Mirrors the Logs integration request with two variants, for defaultMapping
// tests: S3_LOG_EXPORT -> S3LogIntegrationRequest, OTEL_LOG_EXPORT ->
// OtelLogIntegrationRequest.
function buildDefaultMappingApi() {
  return {
    components: {
      schemas: {
        LogIntegrationRequest: {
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
}
