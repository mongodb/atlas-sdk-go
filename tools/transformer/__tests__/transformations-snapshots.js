// Results of the transformations
module.exports = {
  ChildAllOf: `
{
  "properties": {
    "analyticsAutoScaling": {
      "$ref": "#/components/schemas/ApiAtlasAutoScalingV15View",
    },
    "analyticsSpecs": {
      "$ref": "#/components/schemas/ApiAtlasDedicatedHardwareSpecView",
    },
    "autoScaling": {
      "$ref": "#/components/schemas/ApiAtlasAutoScalingV15View",
    },
    "electableSpecs": {
      "$ref": "#/components/schemas/ApiAtlasHardwareSpecView",
    },
    "priority": {
      "format": "int32",
      "maximum": 7,
      "minimum": 0,
      "type": "integer",
    },
    "providerName": {
      "enum": [
        "AWS",
        "AZURE",
        "GCP",
        "TENANT",
      ],
      "type": "string",
    },
    "readOnlySpecs": {
      "$ref": "#/components/schemas/ApiAtlasDedicatedHardwareSpecView",
    },
    "regionName": {
      "oneOf": [
        {
          "enum": [
            "US_GOV_WEST_1",
            "US_GOV_EAST_1",
            "US_EAST_1",
            "US_EAST_2",
            "US_WEST_1",
            "US_WEST_2",
          ],
          "title": "AWS Regions",
          "type": "string",
        },
        {
          "enum": [
            "US_CENTRAL",
            "US_EAST",
            "US_EAST_2",
          ],
          "title": "Azure Regions",
          "type": "string",
        },
        {
          "enum": [
            "EASTERN_US",
            "US_EAST_4",
            "US_WEST_2",
            "US_WEST_3",
            "US_WEST_4",
          ],
          "title": "GCP Regions",
          "type": "string",
        },
      ],
      "type": "object",
    },
  },
  "required": [],
  "title": "AWS Regional Replication Specifications",
  "type": "object",
}
`,
  ParentAllOf: `
{
  "discriminator": {
    "mapping": {
      "AWS": "#/components/schemas/ApiAtlasAWSRegionConfigView",
      "AZURE": "#/components/schemas/ApiAtlasAzureRegionConfigView",
      "GCP": "#/components/schemas/ApiAtlasGCPRegionConfigView",
      "TENANT": "#/components/schemas/ApiAtlasTenantRegionConfigView",
    },
    "propertyName": "providerName",
  },
  "oneOf": [
    {
      "$ref": "#/components/schemas/ApiAtlasAWSRegionConfigView",
    },
    {
      "$ref": "#/components/schemas/ApiAtlasAzureRegionConfigView",
    },
    {
      "$ref": "#/components/schemas/ApiAtlasGCPRegionConfigView",
    },
    {
      "$ref": "#/components/schemas/ApiAtlasTenantRegionConfigView",
    },
  ],
  "title": "Cloud Service Provider Settings for Multi-Cloud Clusters",
  "type": "object",
}
`,
  EnumOneOf: `
{
  "enum": [
    "US_GOV_WEST_1",
    "US_GOV_EAST_1",
    "US_EAST_1",
    "US_EAST_2",
    "US_WEST_1",
    "US_WEST_2",
    "US_CENTRAL",
    "US_EAST",
    "EASTERN_US",
    "US_EAST_4",
    "US_WEST_3",
    "US_WEST_4",
  ],
  "type": "string",
}
`,
  PropertiesOneOf: `
{
  "diskIOPS": {
    "format": "int32",
    "type": "integer",
  },
  "ebsVolumeType": {
    "default": "STANDARD",
    "enum": [
      "STANDARD",
      "PROVISIONED",
    ],
    "type": "string",
  },
  "instanceSize": {
    "enum": [
      "M10",
      "M20",
      "M30",
      "M40",
      "M0",
      "M2",
      "M5",
    ],
    "title": "Tenant Instance Sizes",
    "type": "string",
  },
  "nodeCount": {
    "format": "int32",
    "type": "integer",
  },
}
`,
  NestedOneOfInlineAllOfProperties: `
{
  "catalogProvider": {
    "type": "string",
  },
  "catalogUrl": {
    "format": "uri",
    "type": "string",
  },
  "databricks": {
    "type": "object",
  },
}
`,
  NestedAnyOfInlineAllOfProperties: `
{
  "catalogProvider": {
    "type": "string",
  },
  "catalogUrl": {
    "format": "uri",
    "type": "string",
  },
  "databricks": {
    "type": "object",
  },
}
`,
  EnumDescriptionsProperties: `
{
  "backupEnabled": {
    "default": false,
    "type": "boolean",
  },
  "clusterType": {
    "description": "Possible values are \`REPLICASET\`, \`SHARDED\`, and \`GEOSHARDED\`.",
    "type": "string",
  },
  "createDate": {
    "format": "date-time",
    "readOnly": true,
    "type": "string",
  },
  "diskSizeGB": {
    "format": "double",
    "maximum": 4096,
    "minimum": 10,
    "type": "number",
  },
  "encryptionAtRestProvider": {
    "description": "Possible values are \`NONE\`, \`AWS\`, \`AZURE\`, and \`GCP\`.",
    "externalDocs": {
      "url": "https://www.mongodb.com/docs/atlas/security-kms-encryption/",
    },
    "type": "string",
  },
  "groupId": {
    "example": "32b6e34b3d91647abb20e7b8",
    "maxLength": 24,
    "minLength": 24,
    "pattern": "^([a-f0-9]{24})$",
    "readOnly": true,
    "type": "string",
  },
  "id": {
    "example": "6492cb3770e674ece4e89b41",
    "maxLength": 24,
    "minLength": 24,
    "pattern": "^([a-f0-9]{24})$",
    "readOnly": true,
    "type": "string",
  },
  "mongoDBMajorVersion": {
    "default": "5.0",
    "description": "Possible values are \`4.0\`, \`4.2\`, \`4.4\`, and \`5.0\`.",
    "type": "string",
  },
  "mongoDBVersion": {
    "pattern": "([\\d]+\\.[\\d]+\\.[\\d]+)",
    "readOnly": true,
    "type": "string",
  },
  "name": {
    "maxLength": 64,
    "minLength": 1,
    "pattern": "^([a-zA-Z0-9]([a-zA-Z0-9-]){0,21}(?<!-)([\\w]{0,42}))$",
    "type": "string",
  },
  "paused": {
    "type": "boolean",
  },
  "pitEnabled": {
    "externalDocs": {
      "url": "https://docs.atlas.mongodb.com/backup/cloud-backup/overview/",
    },
    "type": "boolean",
  },
  "replicationSpecs": {
    "items": {
      "$ref": "#/components/schemas/ApiAtlasReplicationSpecView",
    },
    "type": "array",
  },
  "rootCertType": {
    "default": "ISRGROOTX1",
    "description": "Possible values are \`ISRGROOTX1\`.",
    "type": "string",
  },
  "stateName": {
    "readOnly": true,
    "type": "string",
  },
  "terminationProtectionEnabled": {
    "default": false,
    "type": "boolean",
  },
  "versionReleaseSystem": {
    "default": "LTS",
    "description": "Possible values are \`LTS\` and \`CONTINUOUS\`.",
    "type": "string",
  },
}
`,
  NestedEnumDescriptions: `
{
  "properties": {
    "regionName": {
      "oneOf": [
        {
          "description": "Possible values are \`US_EAST_1\`.",
          "title": "AWS Regions",
          "type": "string",
        },
        {
          "description": "Possible values are \`US_CENTRAL\`.",
          "title": "Azure Regions",
          "type": "string",
        },
      ],
      "type": "object",
    },
    "versions": {
      "description": "Possible values are \`4.0\` and \`4.2\`.",
      "items": {
        "description": "Possible values are \`4.0\` and \`4.2\`.",
        "type": "string",
      },
      "type": "array",
    },
  },
  "type": "object",
}
`,
  DiscriminatorExtension: `
{
  "mapping": {
    "AWS": {
      "properties": [
        "analyticsAutoScaling",
        "analyticsSpecs",
        "autoScaling",
        "readOnlySpecs",
      ],
    },
    "AZURE": {
      "properties": [
        "analyticsAutoScaling",
        "analyticsSpecs",
        "autoScaling",
        "readOnlySpecs",
      ],
    },
    "GCP": {
      "properties": [
        "analyticsAutoScaling",
        "analyticsSpecs",
        "autoScaling",
        "readOnlySpecs",
      ],
    },
    "TENANT": {
      "properties": [
        "backingProviderName",
      ],
      "required": [
        "backingProviderName",
      ],
    },
  },
  "propertyName": "providerName",
}
`,
};
