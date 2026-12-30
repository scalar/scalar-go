# Changelog

## [0.8.0](https://github.com/scalar/scalar-go/compare/v0.7.0...v0.8.0) (2026-12-30)


### ⚠ BREAKING CHANGES

* **api:** request-shape ScalarDocPublishProjectParams.commitSha — untyped in after, typed in the other (review: direction-dependent; read the hunk)

### Features

* **api:** add response-shape `GET v1/guides→[].signInExpirySeconds` ([b8780f6](https://github.com/scalar/scalar-go/commit/b8780f6ecb2437d733244b3ea8ee1256dfe877d5))
* **api:** update request-shape ScalarDocPublishProjectParams.commitSha ([405af7c](https://github.com/scalar/scalar-go/commit/405af7c9473d2184c42a78e7d43658e38d0a7556))
* **api:** update SDK surface (12 changes) ([b93326b](https://github.com/scalar/scalar-go/commit/b93326b31248d2cdb3ab9e434bfc5faad09f9163))
* **api:** update SDK surface (2 changes) ([0549961](https://github.com/scalar/scalar-go/commit/054996157ce70329485150c39b1ab525d35e050e))
* **api:** update SDK surface (3 changes) ([886fd97](https://github.com/scalar/scalar-go/commit/886fd9781011f2bee0a6f207dee7ac53359a3703))
* **api:** update SDK surface (6 changes) ([e7491e6](https://github.com/scalar/scalar-go/commit/e7491e6aaee78619332fd98265a4229b0a279599))


### Chores

* **api:** update generated SDK content ([fb7f336](https://github.com/scalar/scalar-go/commit/fb7f33640c9764a1eeb7cf1cddae33d53675e8db))
* **api:** update generated SDK content ([7ec7861](https://github.com/scalar/scalar-go/commit/7ec78613949ddef5a75b1fce88a9868fb6a9488c))

## [0.7.0](https://github.com/scalar/scalar-go/compare/v0.6.0...v0.7.0) (2026-11-25)


### ⚠ BREAKING CHANGES

* **api:** 21 breaking changes to the SDK surface.
    - operation-coverage DELETE v1/mcp/servers/{p} — operation only in before (breaking: the new snapshot no longer has it)
    - operation-coverage DELETE v1/mcp/servers/{p}/installations/{p} — operation only in before (breaking: the new snapshot no longer has it)
    - operation-coverage DELETE v1/mcp/servers/{p}/installations/{p}/access-group — operation only in before (breaking: the new snapshot no longer has it)
    - operation-coverage GET v1/mcp/servers/{p} — operation only in before (breaking: the new snapshot no longer has it)
    - operation-coverage GET v1/mcp/servers/{p}/installations — operation only in before (breaking: the new snapshot no longer has it)
    - operation-coverage GET v1/mcp/servers/{p}/installations/{p} — operation only in before (breaking: the new snapshot no longer has it)
    - operation-coverage PATCH v1/mcp/servers/{p} — operation only in before (breaking: the new snapshot no longer has it)
    - operation-coverage PATCH v1/mcp/servers/{p}/installations/{p} — operation only in before (breaking: the new snapshot no longer has it)
    - operation-coverage POST v1/mcp/servers/{p}/installations/{p}/access-group — operation only in before (breaking: the new snapshot no longer has it)
    - response-shape GET v1/mcp/servers→[] — holds another named type — after: McpServerListItem, before: McpServer (breaking: retyped to another named struct; Go types are nominal, so values of the old type no longer assign)
    - response-shape GET v1/mcp/servers→[].createdAt — shape kinds differ (primitive vs primitive) (breaking: changed in a way existing callers can observe)
    - response-shape GET v1/mcp/servers→[].updatedAt — shape kinds differ (primitive vs primitive) (breaking: changed in a way existing callers can observe)
    - response-shape GET v1/mcp/servers→[].id — field only in before (breaking: removed; uid, domain, namespace (and 1 more) appeared in its place, likely a rename)
    - response-shape POST v1/mcp/servers→.server.createdAt — shape kinds differ (primitive vs primitive) (breaking: changed in a way existing callers can observe)
    - response-shape POST v1/mcp/servers→.server.updatedAt — shape kinds differ (primitive vs primitive) (breaking: changed in a way existing callers can observe)
    - response-shape POST v1/mcp/servers→.server.id — field only in before (breaking: removed; uid, domain, namespace appeared in its place, likely a rename)
    - response-shape POST v1/mcp/servers→.installation — field only in before (breaking: the new snapshot no longer has it)
    - go-functions NewMcpServerInstallationService — top-level func only in before (breaking: the new snapshot no longer has it)
    - types-files mcpserverinstallation.go — type file only in before (5 members: 0 matched by name and kind elsewhere in after, 5 not found) (breaking: the new snapshot no longer has it)
    - types-classes mcpserver.go:McpInstallation — struct only in before (breaking: removed; McpServerListItem, McpServerListItemEnvironment appeared in its place, likely a rename)
    - types-classes mcpserver.go:McpServerUpdateParams — struct only in before (breaking: removed; McpServerListItem, McpServerListItemEnvironment appeared in its place, likely a rename)
* **api:** 9 breaking changes to the SDK surface.
    - Added required property `sdk.current`.
    - Property `sdk.currentVersion` type changed from `version` to `string`.
    - Added required property `sdk.latestVersion`.
    - Removed optional property `sdk.apiVersion`.
    - Property `sdk_version.version` type changed from `version` to `string`.
    - Property `sdk_version.createdAt` is now required.
    - Removed required property `sdk_version.apiVersion`.
    - Removed required property `sdk_version.status`.
    - Removed optional property `sdk_version.publishedAt`.
* **api:** Added required property `github_project.chatInsightsEnabled`.
* **api:** 3 breaking changes to the SDK surface.
    - Property `api_document.tags` type changed from `string` to `unknown`.
    - Property `github_project.accessGroups` type changed from `string` to `unknown`.
    - Property `docs_project.accessGroups` type changed from `string` to `unknown`.
* **api:** 8 breaking changes to the SDK surface.
    - Removed body field `autoAddOperations` from `mcp.servers.update`.
    - Removed body field `isPrivate` from `mcp.servers.installations.update`.
    - Removed body field `loginPortalUid` from `mcp.servers.installations.update`.
    - Removed body field `documentAuth` from `mcp.servers.installations.update`.
    - Removed operation `mcp.servers.installations.create` (`POST /v1/mcp/servers/{id}/installations`).
    - Removed required property `mcp_server.autoAddOperations`.
    - Removed required property `mcp_installation.isPrivate`.
    - Removed required property `mcp_installation_list_item.isPrivate`.

### Features

* **api:** add property github_project.chatInsightsEnabled ([0a7aab0](https://github.com/scalar/scalar-go/commit/0a7aab02096d31e4571cf028fd0528a0c6238bd8))
* **api:** add property sdk.current (+9 more changes) ([6865281](https://github.com/scalar/scalar-go/commit/68652819dbd85b5ff4927096888dda5dc0d54d3c))
* **api:** update property api_document.tags (+3 more changes) ([ec121d5](https://github.com/scalar/scalar-go/commit/ec121d5410383836af1a7c815b78a40515e2f993))
* **api:** update request-shape SdkNewParams.languages (+2 more changes) ([365d1e9](https://github.com/scalar/scalar-go/commit/365d1e9abdc695ea52ee087fa8bb8811f00cddca))
* **api:** update SDK surface (14 changes) ([0b55348](https://github.com/scalar/scalar-go/commit/0b553483c983cbd5f01642a9067b30a2cd49d72b))
* **api:** update SDK surface (3 changes) ([d6eb332](https://github.com/scalar/scalar-go/commit/d6eb3322dbd047a2d9318033aa33a9422697c4e4))
* **api:** update SDK surface (30 changes) ([1d4614b](https://github.com/scalar/scalar-go/commit/1d4614b038bfa620bcbebb14139654cde1efed61))
* **api:** update SDK surface (4 changes) ([9e3ece1](https://github.com/scalar/scalar-go/commit/9e3ece1459136b359e1ac0b760873ea150ae4092))


### Chores

* **api:** regenerate SDK ([1e5194c](https://github.com/scalar/scalar-go/commit/1e5194cc02b9174db5f0ae3f21f67f03c85ee250))
* **api:** regenerate SDK ([244ab12](https://github.com/scalar/scalar-go/commit/244ab1287454f5e117affadf621d67a6a15e4ba3))
* **api:** regenerate SDK ([145f559](https://github.com/scalar/scalar-go/commit/145f5596a1045b0d4297c17fbfa8a155e6d079b3))
* **api:** regenerate SDK ([9c1d224](https://github.com/scalar/scalar-go/commit/9c1d22451672290739d17eac7693801f72a83788))
* **api:** update generated SDK content ([91a38cd](https://github.com/scalar/scalar-go/commit/91a38cd70a801d297571d81d331c17e0fb4ed795))
* **api:** update generated SDK content ([13b4be3](https://github.com/scalar/scalar-go/commit/13b4be32a1ddb5a70f16b6185f7a26be77ff1408))

## [0.6.0](https://github.com/scalar/scalar-go/compare/v0.5.0...v0.6.0) (2026-10-09)


### ⚠ BREAKING CHANGES

* **api:** Schema `method` changed from `enum(delete | get | head | …)` to `string`.
* **api:** Configuration of `oauth2` auth scheme `OAuth2` changed.
* **api:** 10 breaking changes to the SDK surface.
    - Removed operation `oAuth.oauthAuthorize` (`GET /v1/oauth/authorize`).
    - Removed operation `oAuth.oauthToken` (`POST /v1/oauth/token`).
    - Removed operation `oAuth.oauthRevoke` (`POST /v1/oauth/revoke`).
    - Removed operation `oAuth.oauthAuthorizationServerMetadata` (`GET /.well-known/oauth-authorization-server`).
    - Removed schema `oauth_token`.
    - Removed schema `oauth_scope`.
    - Removed schema `oauth_error`.
    - Removed schema `oauth_token_request`.
    - Removed schema `oauth_revoke_request`.
    - Removed schema `oauth_authorization_server_metadata`.
* **api:** 4 breaking changes to the SDK surface.
    - Property `api_document.tags` type changed from `unknown` to `string`.
    - Property `managed_doc_version.tools` type changed from `Array<object>` to `Array<object>`.
    - Property `github_project.accessGroups` type changed from `unknown` to `string`.
    - Property `docs_project.accessGroups` type changed from `unknown` to `string`.
* **api:** 10 breaking changes to the SDK surface.
    - Removed body field `lastKnownVersionSha` from `registry.updateApiDocumentVersion`.
    - Removed body field `lastKnownVersionSha` from `registry.createApiDocumentVersion`.
    - Response of `schemas.version.create` changed from `uid` to `none`.
    - Schema `slug` shape changed.
    - Schema `namespace` shape changed.
    - Added required property `managed_doc_version.endpointCount`.
    - Removed optional property `managed_doc_version.versionSha`.
    - Schema `method` shape changed.
    - Added required property `github_project.userInfoHookUrl`.
    - Added required property `github_project.analyticsEnabled`.

### Features

* **api:** add operation accessGroups.create (+66 more changes) ([2525329](https://github.com/scalar/scalar-go/commit/2525329c943198e1beafb9724983cbf493472e89))
* **api:** remove operation oAuth.oauthAuthorize (+9 more changes) ([72b0fac](https://github.com/scalar/scalar-go/commit/72b0fac3c970a9d224c55bd908c0c9854d09509d))
* **api:** update auth scheme OAuth2 (+1 more change) ([2051889](https://github.com/scalar/scalar-go/commit/2051889577d555128ed32c9e005e0263b7984b1f))
* **api:** update property api_document.tags (+3 more changes) ([c520e7d](https://github.com/scalar/scalar-go/commit/c520e7db126836c265c2a8cc59b4a0a7f5ea11c8))
* **api:** update schema method ([a9f6eef](https://github.com/scalar/scalar-go/commit/a9f6eef404efad655b9986d29a265ca830270067))
* **api:** update SDK surface (15 changes) ([adfaf35](https://github.com/scalar/scalar-go/commit/adfaf358d7cdad8539e30d1743d1fd1f3c4eb40d))


### Chores

* **api:** update generated SDK content ([db06c1c](https://github.com/scalar/scalar-go/commit/db06c1cc66c872ceb784e2379d44f3a1da85921a))

## [0.5.0](https://github.com/scalar/scalar-go/compare/v0.4.0...v0.5.0) (2026-09-15)


### ⚠ BREAKING CHANGES

* **api:** Schema `timestamp` shape changed.

### Features

* **api:** update schema timestamp (+1 more change) ([185d091](https://github.com/scalar/scalar-go/commit/185d091c8746d5ed0b4702d70b866e07cdc2c1e8))


### Chores

* **api:** regenerate SDK ([442976c](https://github.com/scalar/scalar-go/commit/442976c4fdc59546cb6a9621a835a0808015f8f6))
* **api:** regenerate SDK ([135fe46](https://github.com/scalar/scalar-go/commit/135fe461db9bc25ff511c5e6c5915dc557fc6eea))
* **api:** update generated SDK content ([95bb4ee](https://github.com/scalar/scalar-go/commit/95bb4eebb04db10b6f891f4b8da4709a631ffa17))

## [0.4.0](https://github.com/scalar/scalar-go/compare/v0.3.4...v0.4.0) (2026-08-28)


### ⚠ BREAKING CHANGES

* **api:** Renamed SDK from `ScalarApi` to `Scalar`.
* **api:** Renamed SDK from `Scalar` to `ScalarApi`.
* **api:** 6 breaking changes to the SDK surface.
    - Renamed SDK from `ScalarApi` to `Scalar`.
    - Removed operation `schemas.version.retrieveSchema` (`GET /v1/schemas/{namespace}/{slug}/version/{semver}`).
    - Removed operation `schemas.version.deleteSchema` (`DELETE /v1/schemas/{namespace}/{slug}/version/{semver}`).
    - Removed operation `schemas.version.createSchema` (`POST /v1/schemas/{namespace}/{slug}/version`).
    - Removed operation `schemas.accessGroup.createSchema` (`POST /v1/schemas/{namespace}/{slug}/access-group`).
    - Removed operation `schemas.accessGroup.deleteSchema` (`DELETE /v1/schemas/{namespace}/{slug}/access-group`).

### Features

* **api:** update SDK name ([775c32d](https://github.com/scalar/scalar-go/commit/775c32d67926a52ef5e28fa9e0c486900262a3d3))
* **api:** update SDK name ([9330288](https://github.com/scalar/scalar-go/commit/93302884345fbd6265588e80b95b7e2e0fd203ab))
* **api:** update SDK name (+11 more changes) ([d1eddb9](https://github.com/scalar/scalar-go/commit/d1eddb9d756ffcd296a9537f4d6c50b92d705192))


### Chores

* **api:** regenerate SDK ([492bebb](https://github.com/scalar/scalar-go/commit/492bebb996c773d6d759ae4657cd00bfb48a5bde))
* **api:** regenerate SDK ([fa383e3](https://github.com/scalar/scalar-go/commit/fa383e3892a10eda54587177c7e61371a4439a67))

## [0.3.4](https://github.com/scalar/scalar-go/compare/v0.3.3...v0.3.4) (2026-08-07)


### Chores

* **api:** regenerate SDK ([f09ba38](https://github.com/scalar/scalar-go/commit/f09ba389a1a522a98d3edf630d77053ef4886c54))

## [0.3.3](https://github.com/scalar/scalar-go/compare/v0.3.2...v0.3.3) (2026-08-07)


### Chores

* **api:** regenerate SDK ([e42fe57](https://github.com/scalar/scalar-go/commit/e42fe5753f11219fc6120edca090cce4bd353f0c))
* **api:** update generated SDK content ([dfc277c](https://github.com/scalar/scalar-go/commit/dfc277ce6ad36e2758c24f2bb1069c9ffe630f34))
* **api:** update generated SDK content ([3e11d54](https://github.com/scalar/scalar-go/commit/3e11d54ec66bba80b4307da1dfc06e3ab844308f))

## [0.3.2](https://github.com/scalar/scalar-go/compare/v0.3.1...v0.3.2) (2026-07-28)


### Chores

* **api:** regenerate SDK ([0de1cd0](https://github.com/scalar/scalar-go/commit/0de1cd02992c79f52b3edde36e10a96406243f63))

## [0.3.1](https://github.com/scalar/scalar-go/compare/v0.3.0...v0.3.1) (2026-07-27)


### Chores

* **api:** regenerate SDK ([6d74d45](https://github.com/scalar/scalar-go/commit/6d74d455978650aaf8d63b3d47f830e5422c90b6))

## [0.3.0](https://github.com/scalar/scalar-go/compare/v0.2.0...v0.3.0) (2026-07-23)


### ⚠ BREAKING CHANGES

* **api:** 316 breaking changes to the SDK surface.
    - `400` error response of `registry.listAllApiDocuments` changed from `_400` to `400`.
    - `401` error response of `registry.listAllApiDocuments` changed from `_401` to `401`.
    - `403` error response of `registry.listAllApiDocuments` changed from `_403` to `403`.
    - `404` error response of `registry.listAllApiDocuments` changed from `_404` to `404`.
    - `422` error response of `registry.listAllApiDocuments` changed from `_422` to `422`.
    - `500` error response of `registry.listAllApiDocuments` changed from `_500` to `500`.
    - `400` error response of `registry.listApiDocuments` changed from `_400` to `400`.
    - `401` error response of `registry.listApiDocuments` changed from `_401` to `401`.
    - `403` error response of `registry.listApiDocuments` changed from `_403` to `403`.
    - `404` error response of `registry.listApiDocuments` changed from `_404` to `404`.
    - `422` error response of `registry.listApiDocuments` changed from `_422` to `422`.
    - `500` error response of `registry.listApiDocuments` changed from `_500` to `500`.
    - `400` error response of `registry.createApiDocument` changed from `_400` to `400`.
    - `401` error response of `registry.createApiDocument` changed from `_401` to `401`.
    - `403` error response of `registry.createApiDocument` changed from `_403` to `403`.
    - `404` error response of `registry.createApiDocument` changed from `_404` to `404`.
    - `422` error response of `registry.createApiDocument` changed from `_422` to `422`.
    - `500` error response of `registry.createApiDocument` changed from `_500` to `500`.
    - `400` error response of `registry.updateApiDocument` changed from `_400` to `400`.
    - `401` error response of `registry.updateApiDocument` changed from `_401` to `401`.
    - `403` error response of `registry.updateApiDocument` changed from `_403` to `403`.
    - `404` error response of `registry.updateApiDocument` changed from `_404` to `404`.
    - `422` error response of `registry.updateApiDocument` changed from `_422` to `422`.
    - `500` error response of `registry.updateApiDocument` changed from `_500` to `500`.
    - `400` error response of `registry.deleteApiDocument` changed from `_400` to `400`.
    - `401` error response of `registry.deleteApiDocument` changed from `_401` to `401`.
    - `403` error response of `registry.deleteApiDocument` changed from `_403` to `403`.
    - `404` error response of `registry.deleteApiDocument` changed from `_404` to `404`.
    - `422` error response of `registry.deleteApiDocument` changed from `_422` to `422`.
    - `500` error response of `registry.deleteApiDocument` changed from `_500` to `500`.
    - `400` error response of `registry.retrieveApiDocumentVersion` changed from `_400` to `400`.
    - `401` error response of `registry.retrieveApiDocumentVersion` changed from `_401` to `401`.
    - `403` error response of `registry.retrieveApiDocumentVersion` changed from `_403` to `403`.
    - `404` error response of `registry.retrieveApiDocumentVersion` changed from `_404` to `404`.
    - `422` error response of `registry.retrieveApiDocumentVersion` changed from `_422` to `422`.
    - `500` error response of `registry.retrieveApiDocumentVersion` changed from `_500` to `500`.
    - `400` error response of `registry.updateApiDocumentVersion` changed from `_400` to `400`.
    - `401` error response of `registry.updateApiDocumentVersion` changed from `_401` to `401`.
    - `403` error response of `registry.updateApiDocumentVersion` changed from `_403` to `403`.
    - `404` error response of `registry.updateApiDocumentVersion` changed from `_404` to `404`.
    - `422` error response of `registry.updateApiDocumentVersion` changed from `_422` to `422`.
    - `500` error response of `registry.updateApiDocumentVersion` changed from `_500` to `500`.
    - `400` error response of `registry.deleteApiDocumentVersion` changed from `_400` to `400`.
    - `401` error response of `registry.deleteApiDocumentVersion` changed from `_401` to `401`.
    - `403` error response of `registry.deleteApiDocumentVersion` changed from `_403` to `403`.
    - `404` error response of `registry.deleteApiDocumentVersion` changed from `_404` to `404`.
    - `422` error response of `registry.deleteApiDocumentVersion` changed from `_422` to `422`.
    - `500` error response of `registry.deleteApiDocumentVersion` changed from `_500` to `500`.
    - Response of `registry.listApiDocumentVersionMetadata` changed from `ManagedDocVersion` to `managed_doc_version`.
    - `400` error response of `registry.listApiDocumentVersionMetadata` changed from `_400` to `400`.
    - `401` error response of `registry.listApiDocumentVersionMetadata` changed from `_401` to `401`.
    - `403` error response of `registry.listApiDocumentVersionMetadata` changed from `_403` to `403`.
    - `404` error response of `registry.listApiDocumentVersionMetadata` changed from `_404` to `404`.
    - `422` error response of `registry.listApiDocumentVersionMetadata` changed from `_422` to `422`.
    - `500` error response of `registry.listApiDocumentVersionMetadata` changed from `_500` to `500`.
    - Response of `registry.createApiDocumentVersion` changed from `ManagedDocVersion` to `managed_doc_version`.
    - `400` error response of `registry.createApiDocumentVersion` changed from `_400` to `400`.
    - `401` error response of `registry.createApiDocumentVersion` changed from `_401` to `401`.
    - `403` error response of `registry.createApiDocumentVersion` changed from `_403` to `403`.
    - `404` error response of `registry.createApiDocumentVersion` changed from `_404` to `404`.
    - `422` error response of `registry.createApiDocumentVersion` changed from `_422` to `422`.
    - `500` error response of `registry.createApiDocumentVersion` changed from `_500` to `500`.
    - `400` error response of `registry.createApiDocumentAccessGroup` changed from `_400` to `400`.
    - `401` error response of `registry.createApiDocumentAccessGroup` changed from `_401` to `401`.
    - `403` error response of `registry.createApiDocumentAccessGroup` changed from `_403` to `403`.
    - `404` error response of `registry.createApiDocumentAccessGroup` changed from `_404` to `404`.
    - `422` error response of `registry.createApiDocumentAccessGroup` changed from `_422` to `422`.
    - `500` error response of `registry.createApiDocumentAccessGroup` changed from `_500` to `500`.
    - `400` error response of `registry.deleteApiDocumentAccessGroup` changed from `_400` to `400`.
    - `401` error response of `registry.deleteApiDocumentAccessGroup` changed from `_401` to `401`.
    - `403` error response of `registry.deleteApiDocumentAccessGroup` changed from `_403` to `403`.
    - `404` error response of `registry.deleteApiDocumentAccessGroup` changed from `_404` to `404`.
    - `422` error response of `registry.deleteApiDocumentAccessGroup` changed from `_422` to `422`.
    - `500` error response of `registry.deleteApiDocumentAccessGroup` changed from `_500` to `500`.
    - `400` error response of `schemas.list` changed from `_400` to `400`.
    - `401` error response of `schemas.list` changed from `_401` to `401`.
    - `403` error response of `schemas.list` changed from `_403` to `403`.
    - `404` error response of `schemas.list` changed from `_404` to `404`.
    - `422` error response of `schemas.list` changed from `_422` to `422`.
    - `500` error response of `schemas.list` changed from `_500` to `500`.
    - Response of `schemas.create` changed from `Uid` to `uid`.
    - `400` error response of `schemas.create` changed from `_400` to `400`.
    - `401` error response of `schemas.create` changed from `_401` to `401`.
    - `403` error response of `schemas.create` changed from `_403` to `403`.
    - `404` error response of `schemas.create` changed from `_404` to `404`.
    - `422` error response of `schemas.create` changed from `_422` to `422`.
    - `500` error response of `schemas.create` changed from `_500` to `500`.
    - `400` error response of `schemas.update` changed from `_400` to `400`.
    - `401` error response of `schemas.update` changed from `_401` to `401`.
    - `403` error response of `schemas.update` changed from `_403` to `403`.
    - `404` error response of `schemas.update` changed from `_404` to `404`.
    - `422` error response of `schemas.update` changed from `_422` to `422`.
    - `500` error response of `schemas.update` changed from `_500` to `500`.
    - `400` error response of `schemas.delete` changed from `_400` to `400`.
    - `401` error response of `schemas.delete` changed from `_401` to `401`.
    - `403` error response of `schemas.delete` changed from `_403` to `403`.
    - `404` error response of `schemas.delete` changed from `_404` to `404`.
    - `422` error response of `schemas.delete` changed from `_422` to `422`.
    - `500` error response of `schemas.delete` changed from `_500` to `500`.
    - `400` error response of `schemas.version.retrieveSchema` changed from `_400` to `400`.
    - `401` error response of `schemas.version.retrieveSchema` changed from `_401` to `401`.
    - `403` error response of `schemas.version.retrieveSchema` changed from `_403` to `403`.
    - `404` error response of `schemas.version.retrieveSchema` changed from `_404` to `404`.
    - `422` error response of `schemas.version.retrieveSchema` changed from `_422` to `422`.
    - `500` error response of `schemas.version.retrieveSchema` changed from `_500` to `500`.
    - `400` error response of `schemas.version.deleteSchema` changed from `_400` to `400`.
    - `401` error response of `schemas.version.deleteSchema` changed from `_401` to `401`.
    - `403` error response of `schemas.version.deleteSchema` changed from `_403` to `403`.
    - `404` error response of `schemas.version.deleteSchema` changed from `_404` to `404`.
    - `422` error response of `schemas.version.deleteSchema` changed from `_422` to `422`.
    - `500` error response of `schemas.version.deleteSchema` changed from `_500` to `500`.
    - Response of `schemas.version.createSchema` changed from `Uid` to `uid`.
    - `400` error response of `schemas.version.createSchema` changed from `_400` to `400`.
    - `401` error response of `schemas.version.createSchema` changed from `_401` to `401`.
    - `403` error response of `schemas.version.createSchema` changed from `_403` to `403`.
    - `404` error response of `schemas.version.createSchema` changed from `_404` to `404`.
    - `422` error response of `schemas.version.createSchema` changed from `_422` to `422`.
    - `500` error response of `schemas.version.createSchema` changed from `_500` to `500`.
    - `400` error response of `schemas.accessGroup.createSchema` changed from `_400` to `400`.
    - `401` error response of `schemas.accessGroup.createSchema` changed from `_401` to `401`.
    - `403` error response of `schemas.accessGroup.createSchema` changed from `_403` to `403`.
    - `404` error response of `schemas.accessGroup.createSchema` changed from `_404` to `404`.
    - `422` error response of `schemas.accessGroup.createSchema` changed from `_422` to `422`.
    - `500` error response of `schemas.accessGroup.createSchema` changed from `_500` to `500`.
    - `400` error response of `schemas.accessGroup.deleteSchema` changed from `_400` to `400`.
    - `401` error response of `schemas.accessGroup.deleteSchema` changed from `_401` to `401`.
    - `403` error response of `schemas.accessGroup.deleteSchema` changed from `_403` to `403`.
    - `404` error response of `schemas.accessGroup.deleteSchema` changed from `_404` to `404`.
    - `422` error response of `schemas.accessGroup.deleteSchema` changed from `_422` to `422`.
    - `500` error response of `schemas.accessGroup.deleteSchema` changed from `_500` to `500`.
    - `400` error response of `loginPortals.retrieve` changed from `_400` to `400`.
    - `401` error response of `loginPortals.retrieve` changed from `_401` to `401`.
    - `403` error response of `loginPortals.retrieve` changed from `_403` to `403`.
    - `404` error response of `loginPortals.retrieve` changed from `_404` to `404`.
    - `422` error response of `loginPortals.retrieve` changed from `_422` to `422`.
    - `500` error response of `loginPortals.retrieve` changed from `_500` to `500`.
    - `400` error response of `loginPortals.update` changed from `_400` to `400`.
    - `401` error response of `loginPortals.update` changed from `_401` to `401`.
    - `403` error response of `loginPortals.update` changed from `_403` to `403`.
    - `404` error response of `loginPortals.update` changed from `_404` to `404`.
    - `422` error response of `loginPortals.update` changed from `_422` to `422`.
    - `500` error response of `loginPortals.update` changed from `_500` to `500`.
    - `400` error response of `loginPortals.delete` changed from `_400` to `400`.
    - `401` error response of `loginPortals.delete` changed from `_401` to `401`.
    - `403` error response of `loginPortals.delete` changed from `_403` to `403`.
    - `404` error response of `loginPortals.delete` changed from `_404` to `404`.
    - `422` error response of `loginPortals.delete` changed from `_422` to `422`.
    - `500` error response of `loginPortals.delete` changed from `_500` to `500`.
    - Response of `loginPortals.create` changed from `Uid` to `uid`.
    - `400` error response of `loginPortals.create` changed from `_400` to `400`.
    - `401` error response of `loginPortals.create` changed from `_401` to `401`.
    - `403` error response of `loginPortals.create` changed from `_403` to `403`.
    - `404` error response of `loginPortals.create` changed from `_404` to `404`.
    - `422` error response of `loginPortals.create` changed from `_422` to `422`.
    - `500` error response of `loginPortals.create` changed from `_500` to `500`.
    - `400` error response of `loginPortals.list` changed from `_400` to `400`.
    - `401` error response of `loginPortals.list` changed from `_401` to `401`.
    - `403` error response of `loginPortals.list` changed from `_403` to `403`.
    - `404` error response of `loginPortals.list` changed from `_404` to `404`.
    - `422` error response of `loginPortals.list` changed from `_422` to `422`.
    - `500` error response of `loginPortals.list` changed from `_500` to `500`.
    - `400` error response of `rules.listRulesets` changed from `_400` to `400`.
    - `401` error response of `rules.listRulesets` changed from `_401` to `401`.
    - `403` error response of `rules.listRulesets` changed from `_403` to `403`.
    - `404` error response of `rules.listRulesets` changed from `_404` to `404`.
    - `422` error response of `rules.listRulesets` changed from `_422` to `422`.
    - `500` error response of `rules.listRulesets` changed from `_500` to `500`.
    - Response of `rules.createRuleset` changed from `Uid` to `uid`.
    - `400` error response of `rules.createRuleset` changed from `_400` to `400`.
    - `401` error response of `rules.createRuleset` changed from `_401` to `401`.
    - `403` error response of `rules.createRuleset` changed from `_403` to `403`.
    - `404` error response of `rules.createRuleset` changed from `_404` to `404`.
    - `422` error response of `rules.createRuleset` changed from `_422` to `422`.
    - `500` error response of `rules.createRuleset` changed from `_500` to `500`.
    - `400` error response of `rules.updateRuleset` changed from `_400` to `400`.
    - `401` error response of `rules.updateRuleset` changed from `_401` to `401`.
    - `403` error response of `rules.updateRuleset` changed from `_403` to `403`.
    - `404` error response of `rules.updateRuleset` changed from `_404` to `404`.
    - `422` error response of `rules.updateRuleset` changed from `_422` to `422`.
    - `500` error response of `rules.updateRuleset` changed from `_500` to `500`.
    - `400` error response of `rules.deleteRuleset` changed from `_400` to `400`.
    - `401` error response of `rules.deleteRuleset` changed from `_401` to `401`.
    - `403` error response of `rules.deleteRuleset` changed from `_403` to `403`.
    - `404` error response of `rules.deleteRuleset` changed from `_404` to `404`.
    - `422` error response of `rules.deleteRuleset` changed from `_422` to `422`.
    - `500` error response of `rules.deleteRuleset` changed from `_500` to `500`.
    - `400` error response of `rules.retrieveRulesetDocument` changed from `_400` to `400`.
    - `401` error response of `rules.retrieveRulesetDocument` changed from `_401` to `401`.
    - `403` error response of `rules.retrieveRulesetDocument` changed from `_403` to `403`.
    - `404` error response of `rules.retrieveRulesetDocument` changed from `_404` to `404`.
    - `422` error response of `rules.retrieveRulesetDocument` changed from `_422` to `422`.
    - `500` error response of `rules.retrieveRulesetDocument` changed from `_500` to `500`.
    - `400` error response of `rules.createRulesetAccessGroup` changed from `_400` to `400`.
    - `401` error response of `rules.createRulesetAccessGroup` changed from `_401` to `401`.
    - `403` error response of `rules.createRulesetAccessGroup` changed from `_403` to `403`.
    - `404` error response of `rules.createRulesetAccessGroup` changed from `_404` to `404`.
    - `422` error response of `rules.createRulesetAccessGroup` changed from `_422` to `422`.
    - `500` error response of `rules.createRulesetAccessGroup` changed from `_500` to `500`.
    - `400` error response of `rules.deleteRulesetAccessGroup` changed from `_400` to `400`.
    - `401` error response of `rules.deleteRulesetAccessGroup` changed from `_401` to `401`.
    - `403` error response of `rules.deleteRulesetAccessGroup` changed from `_403` to `403`.
    - `404` error response of `rules.deleteRulesetAccessGroup` changed from `_404` to `404`.
    - `422` error response of `rules.deleteRulesetAccessGroup` changed from `_422` to `422`.
    - `500` error response of `rules.deleteRulesetAccessGroup` changed from `_500` to `500`.
    - `400` error response of `themes.list` changed from `_400` to `400`.
    - `401` error response of `themes.list` changed from `_401` to `401`.
    - `403` error response of `themes.list` changed from `_403` to `403`.
    - `404` error response of `themes.list` changed from `_404` to `404`.
    - `422` error response of `themes.list` changed from `_422` to `422`.
    - `500` error response of `themes.list` changed from `_500` to `500`.
    - Response of `themes.create` changed from `Uid` to `uid`.
    - `400` error response of `themes.create` changed from `_400` to `400`.
    - `401` error response of `themes.create` changed from `_401` to `401`.
    - `403` error response of `themes.create` changed from `_403` to `403`.
    - `404` error response of `themes.create` changed from `_404` to `404`.
    - `422` error response of `themes.create` changed from `_422` to `422`.
    - `500` error response of `themes.create` changed from `_500` to `500`.
    - `400` error response of `themes.update` changed from `_400` to `400`.
    - `401` error response of `themes.update` changed from `_401` to `401`.
    - `403` error response of `themes.update` changed from `_403` to `403`.
    - `404` error response of `themes.update` changed from `_404` to `404`.
    - `422` error response of `themes.update` changed from `_422` to `422`.
    - `500` error response of `themes.update` changed from `_500` to `500`.
    - `400` error response of `themes.replaceDocument` changed from `_400` to `400`.
    - `401` error response of `themes.replaceDocument` changed from `_401` to `401`.
    - `403` error response of `themes.replaceDocument` changed from `_403` to `403`.
    - `404` error response of `themes.replaceDocument` changed from `_404` to `404`.
    - `422` error response of `themes.replaceDocument` changed from `_422` to `422`.
    - `500` error response of `themes.replaceDocument` changed from `_500` to `500`.
    - `400` error response of `themes.delete` changed from `_400` to `400`.
    - `401` error response of `themes.delete` changed from `_401` to `401`.
    - `403` error response of `themes.delete` changed from `_403` to `403`.
    - `404` error response of `themes.delete` changed from `_404` to `404`.
    - `422` error response of `themes.delete` changed from `_422` to `422`.
    - `500` error response of `themes.delete` changed from `_500` to `500`.
    - `400` error response of `themes.retrieve` changed from `_400` to `400`.
    - `401` error response of `themes.retrieve` changed from `_401` to `401`.
    - `403` error response of `themes.retrieve` changed from `_403` to `403`.
    - `404` error response of `themes.retrieve` changed from `_404` to `404`.
    - `422` error response of `themes.retrieve` changed from `_422` to `422`.
    - `500` error response of `themes.retrieve` changed from `_500` to `500`.
    - `400` error response of `teams.list` changed from `_400` to `400`.
    - `401` error response of `teams.list` changed from `_401` to `401`.
    - `403` error response of `teams.list` changed from `_403` to `403`.
    - `404` error response of `teams.list` changed from `_404` to `404`.
    - `422` error response of `teams.list` changed from `_422` to `422`.
    - `500` error response of `teams.list` changed from `_500` to `500`.
    - `400` error response of `scalarDocs.listGuides` changed from `_400` to `400`.
    - `401` error response of `scalarDocs.listGuides` changed from `_401` to `401`.
    - `403` error response of `scalarDocs.listGuides` changed from `_403` to `403`.
    - `404` error response of `scalarDocs.listGuides` changed from `_404` to `404`.
    - `422` error response of `scalarDocs.listGuides` changed from `_422` to `422`.
    - `500` error response of `scalarDocs.listGuides` changed from `_500` to `500`.
    - `400` error response of `scalarDocs.createGuide` changed from `_400` to `400`.
    - `401` error response of `scalarDocs.createGuide` changed from `_401` to `401`.
    - `403` error response of `scalarDocs.createGuide` changed from `_403` to `403`.
    - `404` error response of `scalarDocs.createGuide` changed from `_404` to `404`.
    - `422` error response of `scalarDocs.createGuide` changed from `_422` to `422`.
    - `500` error response of `scalarDocs.createGuide` changed from `_500` to `500`.
    - `400` error response of `scalarDocs.publishGuide` changed from `_400` to `400`.
    - `401` error response of `scalarDocs.publishGuide` changed from `_401` to `401`.
    - `403` error response of `scalarDocs.publishGuide` changed from `_403` to `403`.
    - `404` error response of `scalarDocs.publishGuide` changed from `_404` to `404`.
    - `422` error response of `scalarDocs.publishGuide` changed from `_422` to `422`.
    - `500` error response of `scalarDocs.publishGuide` changed from `_500` to `500`.
    - `400` error response of `namespaces.list` changed from `_400` to `400`.
    - `401` error response of `namespaces.list` changed from `_401` to `401`.
    - `403` error response of `namespaces.list` changed from `_403` to `403`.
    - `404` error response of `namespaces.list` changed from `_404` to `404`.
    - `422` error response of `namespaces.list` changed from `_422` to `422`.
    - `500` error response of `namespaces.list` changed from `_500` to `500`.
    - `400` error response of `authentication.exchangePersonalToken` changed from `_400` to `400`.
    - `401` error response of `authentication.exchangePersonalToken` changed from `_401` to `401`.
    - `403` error response of `authentication.exchangePersonalToken` changed from `_403` to `403`.
    - `404` error response of `authentication.exchangePersonalToken` changed from `_404` to `404`.
    - `422` error response of `authentication.exchangePersonalToken` changed from `_422` to `422`.
    - `500` error response of `authentication.exchangePersonalToken` changed from `_500` to `500`.
    - Response of `authentication.listCurrentUser` changed from `User` to `user`.
    - `400` error response of `authentication.listCurrentUser` changed from `_400` to `400`.
    - `401` error response of `authentication.listCurrentUser` changed from `_401` to `401`.
    - `403` error response of `authentication.listCurrentUser` changed from `_403` to `403`.
    - `404` error response of `authentication.listCurrentUser` changed from `_404` to `404`.
    - `422` error response of `authentication.listCurrentUser` changed from `_422` to `422`.
    - `500` error response of `authentication.listCurrentUser` changed from `_500` to `500`.
    - Removed schema `_400`.
    - Removed schema `_401`.
    - Removed schema `_403`.
    - Removed schema `_404`.
    - Removed schema `_422`.
    - Removed schema `_500`.
    - Removed schema `ApiDocument`.
    - Removed schema `Nanoid`.
    - Removed schema `Version`.
    - Removed schema `Slug`.
    - Removed schema `Namespace`.
    - Removed schema `ManagedDocVersion`.
    - Removed schema `Method`.
    - Removed schema `AccessGroup`.
    - Removed schema `Schema`.
    - Removed schema `ManagedSchemaVersion`.
    - Removed schema `Timestamp`.
    - Removed schema `Uid`.
    - Removed schema `LoginPortalEmail`.
    - Removed schema `LoginPortalPage`.
    - Removed schema `LoginPortal`.
    - Removed schema `Rule`.
    - Removed schema `Theme`.
    - Removed schema `Team`.
    - Removed schema `TeamName`.
    - Removed schema `TeamImage`.
    - Removed schema `GithubProject`.
    - Removed schema `ActiveDeployment`.
    - Removed schema `GithubProjectRepository`.
    - Removed schema `Email`.
    - Removed schema `TeamSummary`.
    - Removed schema `User`.

### Features

* **api:** update SDK surface (349 changes) ([362a5b3](https://github.com/scalar/scalar-go/commit/362a5b3b87b2fa0a97006143614881cea5a8b662))

## [0.2.0](https://github.com/scalar/scalar-go/compare/v0.1.0...v0.2.0) (2026-07-20)


### Features

* **api:** initial SDK generation ([a74adc7](https://github.com/scalar/scalar-go/commit/a74adc70bc83ace7f96538f6b7197b56a9774d2e))


### Chores

* **api:** update generated SDK content ([9fa10b8](https://github.com/scalar/scalar-go/commit/9fa10b812e871152c627ba33cca581b7b0d2cf71))
