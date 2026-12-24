const fs = require("fs");
const os = require("os");
const path = require("path");
const { execFileSync } = require("child_process");
const { parse } = require("yaml");
const { test, expect } = require("@jest/globals");

const CLI_PATH = path.join(__dirname, "../src/cli.js");

function writeYaml(dir, name, doc) {
  const { stringify } = require("yaml");
  const filePath = path.join(dir, name);
  fs.writeFileSync(filePath, stringify(doc));
  return filePath;
}

test("merge-preview CLI layers multiple --preview flags in order", () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "merge-preview-cli-"));

  const base = {
    paths: {
      "/clusters": {
        get: { operationId: "listClusters", tags: ["Clusters"] },
      },
    },
    components: { schemas: {} },
    tags: [{ name: "Clusters" }],
  };
  const publicPreview = {
    paths: {
      "/streams": {
        get: { operationId: "listStreamsPreview", tags: ["Streams"] },
      },
    },
  };
  const privatePreview = {
    paths: {
      "/rateLimits": {
        get: { operationId: "listRateLimits", tags: ["Rate Limiting"] },
      },
    },
  };

  const basePath = writeYaml(dir, "base.yaml", base);
  const publicPreviewPath = writeYaml(
    dir,
    "public-preview.yaml",
    publicPreview,
  );
  const privatePreviewPath = writeYaml(
    dir,
    "private-preview.yaml",
    privatePreview,
  );
  const outputPath = path.join(dir, "out.yaml");

  execFileSync(
    process.execPath,
    [
      CLI_PATH,
      "merge-preview",
      "--base",
      basePath,
      "--preview",
      publicPreviewPath,
      "--preview",
      privatePreviewPath,
      "--output",
      outputPath,
    ],
    { encoding: "utf8" },
  );

  const merged = parse(fs.readFileSync(outputPath, "utf8"));

  // Base and both deltas' additions are all present in the output.
  expect(merged.paths["/clusters"].get.operationId).toEqual("listClusters");
  expect(merged.paths["/streams"].get.operationId).toEqual(
    "listStreamsPreview",
  );
  expect(merged.paths["/rateLimits"].get.operationId).toEqual("listRateLimits");

  fs.rmSync(dir, { recursive: true, force: true });
});

describe("flatten --nested-discriminators", () => {
  // LogIntegrationRequest is discriminated by `type`; its OTEL_LOG_EXPORT
  // variant is itself discriminated by `authType`.
  const nestedSpec = {
    paths: {
      "/api/atlas/v2/groups/{groupId}/logIntegrations": {
        post: {
          operationId: "createLogIntegration",
          parameters: [
            {
              name: "groupId",
              in: "path",
              required: true,
              schema: { type: "string" },
            },
          ],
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
    },
    components: {
      schemas: {
        LogIntegrationRequest: {
          discriminator: {
            mapping: {
              OTEL_LOG_EXPORT: "#/components/schemas/OtelLogIntegrationRequest",
            },
            propertyName: "type",
          },
          oneOf: [{ $ref: "#/components/schemas/OtelLogIntegrationRequest" }],
          properties: { type: { type: "string" } },
          required: ["type"],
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
          required: ["otelEndpoint"],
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
          required: ["otelSuppliedHeaders"],
          type: "object",
        },
        OtelOauthLogIntegrationRequest: {
          allOf: [
            { $ref: "#/components/schemas/OtelLogIntegrationRequest" },
            {
              properties: {
                oauthConfig: { type: "object" },
                authType: { type: "string", enum: ["OAUTH2"] },
              },
              type: "object",
            },
          ],
          required: ["oauthConfig"],
          type: "object",
        },
      },
    },
  };

  function runFlatten(extraArgs, doc) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), "nested-disc-cli-"));
    const inputPath = writeYaml(dir, "input.yaml", doc);
    const outputPath = path.join(dir, "out.yaml");
    execFileSync(
      process.execPath,
      [
        CLI_PATH,
        "flatten",
        "--input",
        inputPath,
        "--output",
        outputPath,
        ...extraArgs,
      ],
      // Silence stderr: flatten logs the expected SearchTransformation
      // missing-model errors for specs without search schemas.
      { encoding: "utf8", stdio: ["ignore", "pipe", "ignore"] },
    );
    const out = parse(fs.readFileSync(outputPath, "utf8"));
    fs.rmSync(dir, { recursive: true, force: true });
    return out;
  }

  test("records the variant's nested discriminator when the flag is set", () => {
    const out = runFlatten(["--nested-discriminators"], nestedSpec);

    const mapping =
      out.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
        .mapping;
    expect(mapping.OTEL_LOG_EXPORT.discriminator).toEqual({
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
    });
  });

  test("omits nested discriminators without the flag", () => {
    const out = runFlatten([], nestedSpec);

    const mapping =
      out.components.schemas.LogIntegrationRequest["x-xgen-discriminator"]
        .mapping;
    expect(mapping.OTEL_LOG_EXPORT.discriminator).toBeUndefined();
  });
});
