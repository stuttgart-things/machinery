# [1.21.0](https://github.com/stuttgart-things/machinery/compare/v1.20.0...v1.21.0) (2026-12-20)


### Features

* **api:** return infoFields in /api/v1/resources ([#130](https://github.com/stuttgart-things/machinery/issues/130)) ([9147394](https://github.com/stuttgart-things/machinery/commit/9147394713be2403a17099244e27884b89427c44)), closes [stuttgart-things/sthings-backstage#378](https://github.com/stuttgart-things/sthings-backstage/issues/378)

# [1.20.0](https://github.com/stuttgart-things/machinery/compare/v1.19.0...v1.20.0) (2026-11-30)


### Features

* label selector for GetResources/WatchResources, fleet labels and annotations in ResourceStatus ([#116](https://github.com/stuttgart-things/machinery/issues/116)) ([#123](https://github.com/stuttgart-things/machinery/issues/123)) ([0b65f3a](https://github.com/stuttgart-things/machinery/commit/0b65f3a480f21de357ae73eb979dc73a1a1c2909))

# [1.19.0](https://github.com/stuttgart-things/machinery/compare/v1.18.0...v1.19.0) (2026-11-25)


### Features

* readiness per kind (readyConditions, readyWithoutStatus), ownerReferences only the controller ([#120](https://github.com/stuttgart-things/machinery/issues/120)) ([ab15973](https://github.com/stuttgart-things/machinery/commit/ab15973c6fcda9c487b6b3a9d0751e955dbded6c))

# [1.18.0](https://github.com/stuttgart-things/machinery/compare/v1.17.0...v1.18.0) (2026-11-25)


### Features

* render maps of scalars in info fields, e.g. metadata.labels ([#118](https://github.com/stuttgart-things/machinery/issues/118)) ([9faa9cf](https://github.com/stuttgart-things/machinery/commit/9faa9cf821bc1bb80eb819ad4610c07cb69bf48e))

# [1.17.0](https://github.com/stuttgart-things/machinery/compare/v1.16.0...v1.17.0) (2026-10-25)


### Features

* compact header and portal tokens inside sthings-portal ([#112](https://github.com/stuttgart-things/machinery/issues/112)) ([b87e3ac](https://github.com/stuttgart-things/machinery/commit/b87e3ac45e5a4afce38f13c25a67bdc31b404bec))

# [1.16.0](https://github.com/stuttgart-things/machinery/compare/v1.15.0...v1.16.0) (2026-10-25)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.84.0 ([#102](https://github.com/stuttgart-things/machinery/issues/102)) ([4c3abc6](https://github.com/stuttgart-things/machinery/commit/4c3abc60d9c923cc4d3dca88074002ecb863d200))


### Features

* serve the web UI under BASE_PATH for sthings-portal ([#111](https://github.com/stuttgart-things/machinery/issues/111)) ([f9a3aaf](https://github.com/stuttgart-things/machinery/commit/f9a3aafc660f0af4d398f60cfe7ef440bcd21581))

# [1.15.0](https://github.com/stuttgart-things/machinery/compare/v1.14.1...v1.15.0) (2026-10-24)


### Features

* JSON API GET /api/v1/resources with fleet annotations ([#106](https://github.com/stuttgart-things/machinery/issues/106)) ([aee981d](https://github.com/stuttgart-things/machinery/commit/aee981de062030905efe666de72efee0ec4d8f04))

## [1.14.1](https://github.com/stuttgart-things/machinery/compare/v1.14.0...v1.14.1) (2026-10-19)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.83.1 [security] ([#94](https://github.com/stuttgart-things/machinery/issues/94)) ([bd24b33](https://github.com/stuttgart-things/machinery/commit/bd24b3378b842e5f624cf80b340230cf9d808345))

# [1.14.0](https://github.com/stuttgart-things/machinery/compare/v1.13.5...v1.14.0) (2026-10-01)


### Features

* **resourceservice:** conditions, generation and creationTimestamp in ResourceStatus ([#97](https://github.com/stuttgart-things/machinery/issues/97)) ([4880b20](https://github.com/stuttgart-things/machinery/commit/4880b200d1c91d1c3c1c256a1b7be0db40a16d0c)), closes [#96](https://github.com/stuttgart-things/machinery/issues/96)

## [1.13.5](https://github.com/stuttgart-things/machinery/compare/v1.13.4...v1.13.5) (2026-09-04)


### Bug Fixes

* retry kinds the cluster does not serve yet instead of dropping them ([#95](https://github.com/stuttgart-things/machinery/issues/95)) ([f009da4](https://github.com/stuttgart-things/machinery/commit/f009da4231805aa25541c87436686532a45adcb0)), closes [stuttgart-things/clusterbook#186](https://github.com/stuttgart-things/clusterbook/issues/186)

## [1.13.4](https://github.com/stuttgart-things/machinery/compare/v1.13.3...v1.13.4) (2026-06-06)


### Bug Fixes

* rename Go module path to github.com/stuttgart-things/machinery ([#85](https://github.com/stuttgart-things/machinery/issues/85)) ([b83dcc3](https://github.com/stuttgart-things/machinery/commit/b83dcc37a3bd6f47cc3a4eb8442f4e27f94a5cbd))

## [1.13.3](https://github.com/stuttgart-things/machinery/compare/v1.13.2...v1.13.3) (2026-05-31)


### Bug Fixes

* **configs:** correct AnsibleRun field paths in platforms.json example ([#84](https://github.com/stuttgart-things/machinery/issues/84)) ([70e4305](https://github.com/stuttgart-things/machinery/commit/70e4305a086f236f0df910fcad3512569cf48fbd))

## [1.13.2](https://github.com/stuttgart-things/machinery/compare/v1.13.1...v1.13.2) (2026-05-22)


### Bug Fixes

* **cmd:** machinery-client list shows all resources by default ([#82](https://github.com/stuttgart-things/machinery/issues/82)) ([2960ff0](https://github.com/stuttgart-things/machinery/commit/2960ff011695923939edbe6c4b9fefd56c94a304))

## [1.13.1](https://github.com/stuttgart-things/machinery/compare/v1.13.0...v1.13.1) (2026-05-22)


### Bug Fixes

* **web:** preserve filter selection across dashboard auto-refresh ([#81](https://github.com/stuttgart-things/machinery/issues/81)) ([be64494](https://github.com/stuttgart-things/machinery/commit/be6449432933354bffc6bef07aa6e3751dbb4534))

# [1.13.0](https://github.com/stuttgart-things/machinery/compare/v1.12.0...v1.13.0) (2026-05-22)


### Features

* **cmd:** release machinery-client as a versioned CLI binary ([#80](https://github.com/stuttgart-things/machinery/issues/80)) ([04b4acb](https://github.com/stuttgart-things/machinery/commit/04b4acb07bf0cea7ba2772092e0fa5f9dd5208b0))

# [1.12.0](https://github.com/stuttgart-things/machinery/compare/v1.11.0...v1.12.0) (2026-05-21)


### Features

* **grpc:** add WatchResources streaming RPC ([#79](https://github.com/stuttgart-things/machinery/issues/79)) ([067b6e5](https://github.com/stuttgart-things/machinery/commit/067b6e5669fb0602b2803cda7454b4351a9a570c))

# [1.11.0](https://github.com/stuttgart-things/machinery/compare/v1.10.1...v1.11.0) (2026-05-21)


### Features

* **grpc:** serve resource reads from a shared informer cache ([#78](https://github.com/stuttgart-things/machinery/issues/78)) ([31ed13c](https://github.com/stuttgart-things/machinery/commit/31ed13c6170d3bb453a0449ebe5246913872eecf)), closes [#76](https://github.com/stuttgart-things/machinery/issues/76)

## [1.10.1](https://github.com/stuttgart-things/machinery/compare/v1.10.0...v1.10.1) (2026-05-21)


### Bug Fixes

* **kcl:** set appProtocol h2c on gRPC Service port ([#73](https://github.com/stuttgart-things/machinery/issues/73)) ([ae65e63](https://github.com/stuttgart-things/machinery/commit/ae65e6387ade87e7656eb154630ff92cee93f2c2)), closes [stuttgart-things/argocd#188](https://github.com/stuttgart-things/argocd/issues/188) [stuttgart-things/argocd#184](https://github.com/stuttgart-things/argocd/issues/184)

# [1.10.0](https://github.com/stuttgart-things/machinery/compare/v1.9.0...v1.10.0) (2026-05-20)


### Features

* **examples:** gRPC consumer CLI for GRPCRoute access patterns ([#57](https://github.com/stuttgart-things/machinery/issues/57)) ([1187940](https://github.com/stuttgart-things/machinery/commit/118794031c773987b4691290340b261f56ca1573)), closes [stuttgart-things/argocd#184](https://github.com/stuttgart-things/argocd/issues/184)

# [1.9.0](https://github.com/stuttgart-things/machinery/compare/v1.8.0...v1.9.0) (2026-05-20)


### Features

* **kcl:** Secret-mount auth token ([#70](https://github.com/stuttgart-things/machinery/issues/70)) ([#71](https://github.com/stuttgart-things/machinery/issues/71)) ([1a49f60](https://github.com/stuttgart-things/machinery/commit/1a49f602f24ae450f5009b54cae123eca21d2c2f))

# [1.8.0](https://github.com/stuttgart-things/machinery/compare/v1.7.0...v1.8.0) (2026-05-20)


### Features

* **auth:** bearer-token gRPC interceptor ([#56](https://github.com/stuttgart-things/machinery/issues/56)) ([#69](https://github.com/stuttgart-things/machinery/issues/69)) ([ae03bcc](https://github.com/stuttgart-things/machinery/commit/ae03bcc73477c5cd67002ccc820a14825de916c3))

# [1.7.0](https://github.com/stuttgart-things/machinery/compare/v1.6.1...v1.7.0) (2026-05-20)


### Features

* **kcl:** GRPCRoute for in-cluster gRPC access ([#68](https://github.com/stuttgart-things/machinery/issues/68)) ([490fba0](https://github.com/stuttgart-things/machinery/commit/490fba096388b9e61cfb22ec02120419d413d7f4)), closes [#55](https://github.com/stuttgart-things/machinery/issues/55) [argocd#161](https://github.com/argocd/issues/161)

## [1.6.1](https://github.com/stuttgart-things/machinery/compare/v1.6.0...v1.6.1) (2026-05-19)


### Bug Fixes

* **web:** drive filter request via htmx.ajax, not htmx.trigger ([23ac318](https://github.com/stuttgart-things/machinery/commit/23ac31844fef921193f071fa283b48083afeb4a7))

# [1.6.0](https://github.com/stuttgart-things/machinery/compare/v1.5.5...v1.6.0) (2026-05-19)


### Features

* **web:** multi-select kind+namespace filters, fix stale-poll race ([#65](https://github.com/stuttgart-things/machinery/issues/65)) ([b1d7f0b](https://github.com/stuttgart-things/machinery/commit/b1d7f0befd5476f33dc49db57f551d6957a68b09))

## [1.5.5](https://github.com/stuttgart-things/machinery/compare/v1.5.4...v1.5.5) (2026-05-19)


### Bug Fixes

* tolerate per-kind 404s in GetResources, bump ExternalSecret example to v1 ([#66](https://github.com/stuttgart-things/machinery/issues/66)) ([56d9c28](https://github.com/stuttgart-things/machinery/commit/56d9c288ff2c5f30a87a01f0dc81f850fa621597))

## [1.5.4](https://github.com/stuttgart-things/machinery/compare/v1.5.3...v1.5.4) (2026-05-19)


### Bug Fixes

* surface Gateway API status + render slice info fields ([#63](https://github.com/stuttgart-things/machinery/issues/63)) ([65bc7c6](https://github.com/stuttgart-things/machinery/commit/65bc7c6801f0737c3101c39aecee09dc4ac8757a))

## [1.5.3](https://github.com/stuttgart-things/machinery/compare/v1.5.2...v1.5.3) (2026-05-19)


### Bug Fixes

* **ci:** publish PR image to GHCR with pr-<num>-<sha> tag ([73bb943](https://github.com/stuttgart-things/machinery/commit/73bb943cd9306b5126213ead8c3f3b972a685647))

## [1.5.2](https://github.com/stuttgart-things/machinery/compare/v1.5.1...v1.5.2) (2026-05-19)


### Bug Fixes

* **deps:** update kubernetes monorepo to v0.36.1 ([a1fbabc](https://github.com/stuttgart-things/machinery/commit/a1fbabcb36879f7abe85c128241c827995b0ea89))

## [1.5.1](https://github.com/stuttgart-things/machinery/compare/v1.5.0...v1.5.1) (2026-05-19)


### Bug Fixes

* **kcl:** mount MACHINERY_CONFIG as a file instead of injecting contents ([29a8ca4](https://github.com/stuttgart-things/machinery/commit/29a8ca4179e8dcf261fb5b9cee7b249fcb3b1892)), closes [#52](https://github.com/stuttgart-things/machinery/issues/52)

# [1.5.0](https://github.com/stuttgart-things/machinery/compare/v1.4.2...v1.5.0) (2026-05-18)


### Features

* add PR-preview CI workflows ([4005f21](https://github.com/stuttgart-things/machinery/commit/4005f21f3e1fdf853b8b15a1621baef092d7bb59))

## [1.4.2](https://github.com/stuttgart-things/machinery/compare/v1.4.1...v1.4.2) (2026-05-18)


### Bug Fixes

* **e2e:** extract port-forward into bash script for mvdan/sh compatibility ([b96e4f9](https://github.com/stuttgart-things/machinery/commit/b96e4f989d093ac63b402611678dafa93a7cf5f3))

## [1.4.1](https://github.com/stuttgart-things/machinery/compare/v1.4.0...v1.4.1) (2026-05-18)


### Bug Fixes

* **e2e:** pre-warm kcl module cache so first run doesn't pollute stdout ([a1d1d78](https://github.com/stuttgart-things/machinery/commit/a1d1d7889a17ea14e6cf2d25ab16b30cae9b1cc8))

# [1.4.0](https://github.com/stuttgart-things/machinery/compare/v1.3.2...v1.4.0) (2026-05-18)


### Features

* add kind-based e2e job ([00844cc](https://github.com/stuttgart-things/machinery/commit/00844cc909bda2c6179bf2438384b6b152e24380))

## [1.3.2](https://github.com/stuttgart-things/machinery/compare/v1.3.1...v1.3.2) (2026-05-18)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.81.1 ([d2d9403](https://github.com/stuttgart-things/machinery/commit/d2d94037015de20a1c5b10805778f03eda9b1c06))

## [1.3.1](https://github.com/stuttgart-things/machinery/compare/v1.3.0...v1.3.1) (2026-05-18)


### Bug Fixes

* **deps:** update module google.golang.org/grpc to v1.79.3 [security] ([bb580c1](https://github.com/stuttgart-things/machinery/commit/bb580c1ed92225ffb3382033fb947be9a91e6e5b))

# [1.3.0](https://github.com/stuttgart-things/machinery/compare/v1.2.1...v1.3.0) (2026-04-10)


### Features

* rework README and align footer with clusterbook branding ([a9c58a2](https://github.com/stuttgart-things/machinery/commit/a9c58a22e0c3de91014d23df8260117e7759df24))

## [1.2.1](https://github.com/stuttgart-things/machinery/compare/v1.2.0...v1.2.1) (2026-04-10)


### Bug Fixes

* add docs directory for pages deployment ([0c0f6e1](https://github.com/stuttgart-things/machinery/commit/0c0f6e17ec10fd25fb23a9b3509d45a9275664db))

# [1.2.0](https://github.com/stuttgart-things/machinery/compare/v1.1.0...v1.2.0) (2026-04-10)


### Features

* add build info footer and favicon ([0881ecd](https://github.com/stuttgart-things/machinery/commit/0881ecd3a955c0abbf12d2a535d0a00967f3636d)), closes [#43](https://github.com/stuttgart-things/machinery/issues/43) [#44](https://github.com/stuttgart-things/machinery/issues/44)

# [1.1.0](https://github.com/stuttgart-things/machinery/compare/v1.0.0...v1.1.0) (2026-04-09)


### Bug Fixes

* downgrade go directive to 1.25.0 for CI compatibility ([e02b744](https://github.com/stuttgart-things/machinery/commit/e02b744ab3df84d403deb8ebc648b300aab780d8))


### Features

* add infoFields config and clickable detail view ([9adf2e6](https://github.com/stuttgart-things/machinery/commit/9adf2e692c31f8ed6531abd84a15fba8768e1140)), closes [stuttgart-things/machinery#45](https://github.com/stuttgart-things/machinery/issues/45)

# 1.0.0 (2026-03-14)


### Bug Fixes

* add .releaserc for semantic-release ([d22c67d](https://github.com/stuttgart-things/machinery/commit/d22c67d596f1103f582e5b215378cef99da636ad))
* correct KCL conditional list syntax in deploy and service ([23e4869](https://github.com/stuttgart-things/machinery/commit/23e48698fc4cfa620c3be4ce5379c66104bb0049))
* **deps:** update module google.golang.org/grpc to v1.79.2 ([e598bba](https://github.com/stuttgart-things/machinery/commit/e598bbadd960eebf277f3c16cc3f99c61d92d784))
* **deps:** update module google.golang.org/protobuf to v1.36.11 ([3eced39](https://github.com/stuttgart-things/machinery/commit/3eced391cc277ea577f3a67bf28860d73a60d24a))
* **deps:** update module google.golang.org/protobuf to v1.36.6 ([af89e62](https://github.com/stuttgart-things/machinery/commit/af89e622c395bda0644c8cb135f9cee8524699f9))
* handle ignored error return values from unstructured field access ([79fd231](https://github.com/stuttgart-things/machinery/commit/79fd231ccc2fde37d79af573d998e03d98d6d233)), closes [#13](https://github.com/stuttgart-things/machinery/issues/13)
* remove hardcoded InsecureSkipVerify from TLS config ([70609db](https://github.com/stuttgart-things/machinery/commit/70609db6aa9692da5e325800a237221794989206)), closes [#10](https://github.com/stuttgart-things/machinery/issues/10)
* use correct kcl_options format in deploy profile ([3cdef72](https://github.com/stuttgart-things/machinery/commit/3cdef721f9df1c844536d312cefc3d81f0926588))


### Features

* add Backstage catalog-info.yaml and comprehensive README ([a2ee33e](https://github.com/stuttgart-things/machinery/commit/a2ee33ee252a9e6deba8046f13649d12579e1f0f)), closes [#21](https://github.com/stuttgart-things/machinery/issues/21) [#20](https://github.com/stuttgart-things/machinery/issues/20)
* add GitHub Actions CI/CD workflows ([f64a091](https://github.com/stuttgart-things/machinery/commit/f64a09194d1d8bc032f24b8cd04af69f7fcd188f)), closes [#19](https://github.com/stuttgart-things/machinery/issues/19) [#9](https://github.com/stuttgart-things/machinery/issues/9)
* add HTMX web frontend for resource browsing ([3536e0c](https://github.com/stuttgart-things/machinery/commit/3536e0ca62282f857c3ca5834c9b8c585060bfdb)), closes [#16](https://github.com/stuttgart-things/machinery/issues/16)
* add KCL-based Kubernetes deployment manifests ([d7e15d5](https://github.com/stuttgart-things/machinery/commit/d7e15d57081aa2f56b86e2add2a1aacad7addfa9)), closes [#18](https://github.com/stuttgart-things/machinery/issues/18)
* add unit tests for config, server, and helper functions ([bda177f](https://github.com/stuttgart-things/machinery/commit/bda177f8aa8e14b2907b96f05f2f24918d721420)), closes [#8](https://github.com/stuttgart-things/machinery/issues/8)
* main ([a73422e](https://github.com/stuttgart-things/machinery/commit/a73422e66587c924fb0a731a3052a6ed52a8b8bd))
* main ([accdc68](https://github.com/stuttgart-things/machinery/commit/accdc6813eb6bf2495fe1de13197fe8055832369))
* make resource watching generic with configurable status fields ([2f9d33b](https://github.com/stuttgart-things/machinery/commit/2f9d33bc548ee6e24842c7dbd61e5e5edba55ec5))
* structured logging, graceful shutdown, validation, configurable resources ([a699d6a](https://github.com/stuttgart-things/machinery/commit/a699d6af0fdfcaa198ed2b95d4017912832a289b)), closes [#12](https://github.com/stuttgart-things/machinery/issues/12) [#14](https://github.com/stuttgart-things/machinery/issues/14) [#15](https://github.com/stuttgart-things/machinery/issues/15) [#11](https://github.com/stuttgart-things/machinery/issues/11)
* update Go to 1.26.0 and k8s deps to v0.35.2 ([b1816ae](https://github.com/stuttgart-things/machinery/commit/b1816aeee478b047e6d4c44e4c5d67228369e1c9)), closes [#17](https://github.com/stuttgart-things/machinery/issues/17)
