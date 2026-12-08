# Changelog

## [1.12.0](https://github.com/run-llama/llama-parse-go/compare/v1.11.0...v1.12.0) (2026-12-07)


### Features

* **parse:** Cost Effective 2026-11-24 reads a page ocria-1 failed with ocria-agentic ([#35066](https://github.com/run-llama/llama-parse-go/issues/35066)) ([4710884](https://github.com/run-llama/llama-parse-go/commit/47108845b9b35613a61e33770b330369780ec6ac))
* **parse:** run struck-text and missing-rows page concerns on every job ([#36404](https://github.com/run-llama/llama-parse-go/issues/36404)) ([e0bc616](https://github.com/run-llama/llama-parse-go/commit/e0bc61696f342e62421ce7054d6d4e5837d976cb))
* **projects:** deprecate GET /api/v1/projects and cap unpaged responses at 5,000 (PROD-11819) ([#36298](https://github.com/run-llama/llama-parse-go/issues/36298)) ([fb26043](https://github.com/run-llama/llama-parse-go/commit/fb26043cc1d6d3a714d332ac59369f9bee2106c9))
* **projects:** support external_id on Projects v2 API ([#36923](https://github.com/run-llama/llama-parse-go/issues/36923)) ([af16755](https://github.com/run-llama/llama-parse-go/commit/af1675559f082cde836e361a78d1ff5d37d4c42a))


### Bug Fixes

* **directory:** check the connector subscription's project on create (PROD-11910) ([#36706](https://github.com/run-llama/llama-parse-go/issues/36706)) ([29e55a7](https://github.com/run-llama/llama-parse-go/commit/29e55a70ab1599650471e231af126c1135976047))
* **index-v1:** mask the Hugging Face token and Bedrock session token in embedding configs ([#37135](https://github.com/run-llama/llama-parse-go/issues/37135)) ([144ec92](https://github.com/run-llama/llama-parse-go/commit/144ec92e62e52d4c7002ca27110524eeb8cab14c))

## [1.11.0](https://github.com/run-llama/llama-parse-go/compare/v1.10.0...v1.11.0) (2026-11-20)


### Features

* **extract:** expose Max effort in the public API ([#30756](https://github.com/run-llama/llama-parse-go/issues/30756)) ([7d483cc](https://github.com/run-llama/llama-parse-go/commit/7d483cc5e2ea605fcc0343066fb08a48c6766711))
* **extract:** send a saved configuration's completed jobs to review by policy ([#34124](https://github.com/run-llama/llama-parse-go/issues/34124)) ([897045a](https://github.com/run-llama/llama-parse-go/commit/897045a2d1d2d4e273b96de20e464946b003f496))
* **parse-eval:** keep ground truth in Evaluate-owned storage ([#33781](https://github.com/run-llama/llama-parse-go/issues/33781)) ([c7dfc87](https://github.com/run-llama/llama-parse-go/commit/c7dfc8731767a4a428e81c9195bfa2b3d82927a2))
* **parse-eval:** let Parse delete ground-truth jobs like any other job ([#35004](https://github.com/run-llama/llama-parse-go/issues/35004)) ([f3b3a7c](https://github.com/run-llama/llama-parse-go/commit/f3b3a7c113052dab8c7f4a40598472529e0dc3b2))
* **parse:** add document page count bounds ([#34227](https://github.com/run-llama/llama-parse-go/issues/34227)) ([16bf917](https://github.com/run-llama/llama-parse-go/commit/16bf91703ffb67b3588ed194ac1bdb2f63849011))
* **parse:** Agentic and Cost Effective 2026-11-09 lead with OCRIA 1.5 ([#33718](https://github.com/run-llama/llama-parse-go/issues/33718)) ([fa2acc2](https://github.com/run-llama/llama-parse-go/commit/fa2acc26e9286bcaae455aee8efa0446e2ca12ce))
* **parse:** optional `bbox` on form text grounding in the public API schema ([#35073](https://github.com/run-llama/llama-parse-go/issues/35073)) ([ff83dec](https://github.com/run-llama/llama-parse-go/commit/ff83dec17ddd87a07cb8d81b2e79d97c96fe152f))
* **split:** advisory warnings for ambiguous category configs ([#34714](https://github.com/run-llama/llama-parse-go/issues/34714)) ([90bbcc8](https://github.com/run-llama/llama-parse-go/commit/90bbcc8387ec482f6a86d0fd63f2b21a8cda1428))
* **split:** category segment boundary in 1.3.0 ([#35081](https://github.com/run-llama/llama-parse-go/issues/35081)) ([e2cc009](https://github.com/run-llama/llama-parse-go/commit/e2cc0094dd4740249491de9354f1eaeddc1a8a9d))
* **webhooks:** keep a saved webhook's masked credentials by its id ([#32736](https://github.com/run-llama/llama-parse-go/issues/32736)) ([f6a264b](https://github.com/run-llama/llama-parse-go/commit/f6a264b9c6258612dbd86bece494a91ef1aba213))


### Bug Fixes

* **api:** reject a page_size below 1 on every list route's pagination query (PROD-10603) ([#30406](https://github.com/run-llama/llama-parse-go/issues/30406)) ([06d7fcc](https://github.com/run-llama/llama-parse-go/commit/06d7fcc509de428564b6c1887a47e60fcbd2edd8))
* keep legacy pipelines with empty embedding configs listable ([#31282](https://github.com/run-llama/llama-parse-go/issues/31282)) ([0362ad2](https://github.com/run-llama/llama-parse-go/commit/0362ad276979747e2f9132b2e2bd70e7766da13b))
* **split:** reject category names that make segment labels ambiguous (PROD-10501) ([#29963](https://github.com/run-llama/llama-parse-go/issues/29963)) ([2513fe7](https://github.com/run-llama/llama-parse-go/commit/2513fe7dade4f769e2440cbd1df271179626ccd9))


### Documentation

* **extract:** describe Max effort pricing by the processing each document needs ([#33403](https://github.com/run-llama/llama-parse-go/issues/33403)) ([39126df](https://github.com/run-llama/llama-parse-go/commit/39126dfa51a442266fe9de527d66fa5d6eb90ad1))
* **split:** PPTX segment pages count visible slides only (PROD-10504) ([#29972](https://github.com/run-llama/llama-parse-go/issues/29972)) ([695cc61](https://github.com/run-llama/llama-parse-go/commit/695cc61fd2c90d65453feb22f67164ef46b51012))

## [1.10.0](https://github.com/run-llama/llama-parse-go/compare/v1.9.0...v1.10.0) (2026-10-21)


### Features

* **classify:** add expand=usage to GET /api/v2/classify/{job_id} ([#29577](https://github.com/run-llama/llama-parse-go/issues/29577)) ([35114c0](https://github.com/run-llama/llama-parse-go/commit/35114c07b01af09a5979b4f34254a7c2ab257c5c))
* **split:** report the job's Split version on v1 SplitJobResponse ([#30318](https://github.com/run-llama/llama-parse-go/issues/30318)) ([0e5258f](https://github.com/run-llama/llama-parse-go/commit/0e5258f670339ac1d6e7d68a2da9d965a3c30f96))


### Bug Fixes

* **parse:** apply watermark and wrapped-word rules to Lite fallbacks ([#30128](https://github.com/run-llama/llama-parse-go/issues/30128)) ([330bc34](https://github.com/run-llama/llama-parse-go/commit/330bc34b1dd1674a7b8c755a7e384a754cef6ba0))
* **sdk:** one FormText model for the forms text node (PROD-10339) ([5705ff5](https://github.com/run-llama/llama-parse-go/commit/5705ff5ee29eab6c08b3650d345b869a4936ed46))
* **split:** refuse to delete a non-terminal job ([#29785](https://github.com/run-llama/llama-parse-go/issues/29785)) ([992d1f4](https://github.com/run-llama/llama-parse-go/commit/992d1f467d0f4073a7108bdb449f25e4a22a05d1))

## [1.9.0](https://github.com/run-llama/llama-parse-go/compare/v1.8.0...v1.9.0) (2026-10-09)


### Features

* **sdk:** move Index v2 indexes, retrieval and chat out of beta (PROD-10331) ([3d81404](https://github.com/run-llama/llama-parse-go/commit/3d814045a28219786ab8acf960a5d15b71895e41))
* **sdk:** publish Verify as client.alpha.verify (PROD-10334) ([4c6f189](https://github.com/run-llama/llama-parse-go/commit/4c6f1893313f17de45816f259cfb7ceba0af8277))

## [1.8.0](https://github.com/run-llama/llama-parse-go/compare/v1.7.0...v1.8.0) (2026-10-07)


### Features

* add redline prompt changes to new prod version ([#27635](https://github.com/run-llama/llama-parse-go/issues/27635)) ([87eb6e5](https://github.com/run-llama/llama-parse-go/commit/87eb6e5660941cc11e9824eed2005cee5637304f))
* **chat:** let a chat session refuse queries from its share link ([#27012](https://github.com/run-llama/llama-parse-go/issues/27012)) ([ddab949](https://github.com/run-llama/llama-parse-go/commit/ddab9493f60fa28a88b349019880e9343b6e4ca0))
* **parse:** add detected_form_types to the per-page enriched forms output ([#26052](https://github.com/run-llama/llama-parse-go/issues/26052)) ([e920c91](https://github.com/run-llama/llama-parse-go/commit/e920c919e2d514154c1c33b9d4678a9ab748b975))
* **parse:** add option to include hidden PPTX slides ([#27938](https://github.com/run-llama/llama-parse-go/issues/27938)) ([a4a7dcf](https://github.com/run-llama/llama-parse-go/commit/a4a7dcf6d3593a575438c812ede12a59ec7a98a1))
* **parse:** agentic 2026-09-09 — cache-stable prompt order + Flash Lite MINIMAL thinking ([#26273](https://github.com/run-llama/llama-parse-go/issues/26273)) ([aad09ff](https://github.com/run-llama/llama-parse-go/commit/aad09ff2f072b3dbe3ea23432f76d3d1c8d4d37a))
* **parse:** apply watermark_handling to text output; add watermark e2e test ([#27932](https://github.com/run-llama/llama-parse-go/issues/27932)) ([7071ba6](https://github.com/run-llama/llama-parse-go/commit/7071ba6372a7bdcd9a21536bb40c34f7126a4681))
* **parse:** display enriched Forms granular highlights ([#26366](https://github.com/run-llama/llama-parse-go/issues/26366)) ([73df061](https://github.com/run-llama/llama-parse-go/commit/73df061e9e8cde538f94cb8d444cfe9a3cdf4a01))
* **parse:** remove_watermark output option with 2026-09-28 tier versions ([#27813](https://github.com/run-llama/llama-parse-go/issues/27813)) ([9ae465f](https://github.com/run-llama/llama-parse-go/commit/9ae465fb4ba658194b289884bba0d072c9be083d))
* **parse:** ship the illegible-classification prompts as agentic_plus 2026-09-11 (latest) ([#26490](https://github.com/run-llama/llama-parse-go/issues/26490)) ([bd6cbff](https://github.com/run-llama/llama-parse-go/commit/bd6cbff8366ef7207698a3b6e6d1dcb89aa9e45b))
* **sdk:** publish beta.attachments list and get ([f2ae8c5](https://github.com/run-llama/llama-parse-go/commit/f2ae8c544da842b5f724d6c1faf68123ab874cba))
* **split:** accept a parse config or parse_job_id like extract_v2 ([#26303](https://github.com/run-llama/llama-parse-go/issues/26303)) ([54c812e](https://github.com/run-llama/llama-parse-go/commit/54c812ed5e0d353bf5e6209df77d80ce549d65c3))
* **split:** target_pages page selection when splitting a parse job ([#26921](https://github.com/run-llama/llama-parse-go/issues/26921)) ([2119867](https://github.com/run-llama/llama-parse-go/commit/211986782b19c9ef3b56f58d44ced1e57e5235d1))


### Bug Fixes

* **chat:** report every index a chat turn could not query ([#26981](https://github.com/run-llama/llama-parse-go/issues/26981)) ([aae2509](https://github.com/run-llama/llama-parse-go/commit/aae250939de947113b1ce73528c228e43e0623de))
* **extract:** refuse to delete a non-terminal job (LI-8700) ([#23793](https://github.com/run-llama/llama-parse-go/issues/23793)) ([24fc732](https://github.com/run-llama/llama-parse-go/commit/24fc7328bd601e20db73efad9a9a974219ffb20e))
* **split:** process target_pages in the order written, matching Extract ([#28173](https://github.com/run-llama/llama-parse-go/issues/28173)) ([fafd115](https://github.com/run-llama/llama-parse-go/commit/fafd115ee676da6fd6cc4cd9017be987d984d1a9))


### Documentation

* **changelog:** correct the shipped 1.7.0 changelog ([5ef4cf0](https://github.com/run-llama/llama-parse-go/commit/5ef4cf052a7a5a63b1215ef5853155a98b5d5482))
* **changelog:** correct the shipped 1.7.0 changelog ([62c99a3](https://github.com/run-llama/llama-parse-go/commit/62c99a3952fbd27de8b66b67b9786edc9305bd5d))
* **changelog:** match release-please's two-blank-line heading spacing ([a4ac555](https://github.com/run-llama/llama-parse-go/commit/a4ac555c760c2e0b37fb4195beb0a9a4faa8e9c2))
* update Extract versions and pricing ([#28128](https://github.com/run-llama/llama-parse-go/issues/28128)) ([3960f4c](https://github.com/run-llama/llama-parse-go/commit/3960f4cc30c662a2951d5bcf0724d8d62e1f914b))

## [1.6.0](https://github.com/run-llama/llama-parse-go/compare/v1.5.1...v1.6.0) (2026-08-28)


### Features

* **extract:** publish the turbo tier on the public API surface (LI-8873) ([#25281](https://github.com/run-llama/llama-parse-go/issues/25281)) ([7c844ea](https://github.com/run-llama/llama-parse-go/commit/7c844ea6098e1887720a1c1b7a84b98a52cebde1))

## [1.5.1](https://github.com/run-llama/llama-parse-go/compare/v1.5.0...v1.5.1) (2026-08-20)


### Features

* **parse:** expose legal-document preset in v2 ([#24192](https://github.com/run-llama/llama-parse-go/issues/24192)) ([2aaaa66](https://github.com/run-llama/llama-parse-go/commit/2aaaa661e3bbb3520fca278b1327c63d96c0379b))


### Bug Fixes

* **parse:** restore inline_images on cost_effective (new version 2026-08-11) ([#23804](https://github.com/run-llama/llama-parse-go/issues/23804)) ([cc98935](https://github.com/run-llama/llama-parse-go/commit/cc989353443e89144174b5ed89de3b7e566f7d4d))
* route security reports to support@runllama.ai; name LlamaIndex, Inc. in LICENSE ([#8](https://github.com/run-llama/llama-parse-go/issues/8)) ([5c12dc2](https://github.com/run-llama/llama-parse-go/commit/5c12dc2ec4717ae0da6d294814c1d7d895512f52))


### Reverts

* expose legal-document preset in v2 ([a55c266](https://github.com/run-llama/llama-parse-go/commit/a55c266de1491c3661c1887b55dd4a599fdd6469))


### Documentation

* fix non-compiling README examples (LI-8881) ([3970b7f](https://github.com/run-llama/llama-parse-go/commit/3970b7f8c412a3e4dacb052b22ebed4bc9af81f0))

## [1.4.0](https://github.com/run-llama/llama-parse-go/compare/v1.3.0...v1.4.0) (2026-07-22)


### Features

* **extract:** report num_pages_billed on extract job usage ([#22323](https://github.com/run-llama/llama-parse-go/issues/22323)) ([673894d](https://github.com/run-llama/llama-parse-go/commit/673894d764b14d3eeeb437028ffa574f7f07974d))
* **sheets:** cost_effective/agentic tiers and per-region billing ([#22508](https://github.com/run-llama/llama-parse-go/issues/22508)) ([e156f54](https://github.com/run-llama/llama-parse-go/commit/e156f54b7f1d083873f3da7a24f3091e49e9e358))

## [1.3.0](https://github.com/run-llama/llama-parse-go/compare/v1.2.0...v1.3.0) (2026-07-21)


### Features

* **brokered-connection:** wire data-source create/read to brokered_connection_id ([#21699](https://github.com/run-llama/llama-parse-go/issues/21699)) ([42370a3](https://github.com/run-llama/llama-parse-go/commit/42370a3695a6e6b8b4386e35771a476481def2eb))
* **gdrive:** reuse-first connection picker in the data-source connect modal ([#21725](https://github.com/run-llama/llama-parse-go/issues/21725)) ([8f68bd6](https://github.com/run-llama/llama-parse-go/commit/8f68bd602f5bb34af1eb49f37ed7923323312e82))
* **llamaparse:** agentic 2026-07-15 — Markdown-pipe table body for Gemini 3.1 Flash-Lite (EU primary) ([#22208](https://github.com/run-llama/llama-parse-go/issues/22208)) ([93c71a1](https://github.com/run-llama/llama-parse-go/commit/93c71a18cf6dd97485e3627a2c8aa2e099ede4b9))
* **parse:** adding forms pass to api layer (forms=`enrich` param + output types) ([#22012](https://github.com/run-llama/llama-parse-go/issues/22012)) ([a971e2a](https://github.com/run-llama/llama-parse-go/commit/a971e2a0a70b6075440a53d383168bb53edac05e))
* **parse:** confidence_scores="verified" — per-page AI-verified confidence + document-level score ([#22083](https://github.com/run-llama/llama-parse-go/issues/22083)) ([6b81de6](https://github.com/run-llama/llama-parse-go/commit/6b81de62a6621682eb6b5ef5154b147738398b49))
* **parse:** rename confidence scoring option + billing event (confidence_score_effort / confidence_score_high) ([#22290](https://github.com/run-llama/llama-parse-go/issues/22290)) ([9aca741](https://github.com/run-llama/llama-parse-go/commit/9aca741eeab198c0dca8258f3daf6649f21ce657))
* **sdk:** drop the `prod` project suffix from Go and Java namespaces ([868a030](https://github.com/run-llama/llama-parse-go/commit/868a030bf2f89ea49fab2055675cc67ddc699c2a))


### Bug Fixes

* **parse:** declare the recursive form node schemas as models ([d450216](https://github.com/run-llama/llama-parse-go/commit/d450216a1a7bda087f216ffe35ca3c8b1ed7fd8e))

## [1.2.0](https://github.com/run-llama/llama-parse-go/compare/v1.1.0...v1.2.0) (2026-07-09)


### Features

* **agentic-plus:** dated version 2026-07-08 — graduate decomposed-gemini (flash-lite), fallback to 2026-06-18 ([#21738](https://github.com/run-llama/llama-parse-go/issues/21738)) ([ac24c9d](https://github.com/run-llama/llama-parse-go/commit/ac24c9db7a3676cc5db23cf5601c4a6ebada4340))
* update fast tier latest version to use liteparse + markdown ([#21669](https://github.com/run-llama/llama-parse-go/issues/21669)) ([2df5fa2](https://github.com/run-llama/llama-parse-go/commit/2df5fa2abf6342214f5729cf28fc344371c17e6c))

## [1.1.0](https://github.com/run-llama/llama-parse-go/compare/v1.0.0...v1.1.0) (2026-06-30)


### Features

* **index:** add output_directory_id to IndexResponse ([#21149](https://github.com/run-llama/llama-parse-go/issues/21149)) ([bed12f3](https://github.com/run-llama/llama-parse-go/commit/bed12f31a6f7c8bbbadb38a6e43f959435fdd459))


### Bug Fixes

* **ci:** keep staging workflows on back-sync so GITHUB_TOKEN can push ([210783b](https://github.com/run-llama/llama-parse-go/commit/210783b00e32285d6e05fbddf72cf36d43dc6f73))
* **ci:** merge back-sync PR immediately instead of --auto ([883b7a7](https://github.com/run-llama/llama-parse-go/commit/883b7a7650ada825601728dc1aee96a172ae41ca))
* **ci:** squash-MERGE production into staging, don't reset to it ([0729cc5](https://github.com/run-llama/llama-parse-go/commit/0729cc5744ec0c22428133a0bc4e8c645cef9011))

## [1.0.0](https://github.com/run-llama/llama-parse-go/compare/v0.0.1...v1.0.0) (2026-06-25)


### Features

* **api:** Adding in Resources For Retrieval and Chat ([7f89b7b](https://github.com/run-llama/llama-parse-go/commit/7f89b7bff65d5d638899bad3154ca7ef9f83238f))
* **api:** api update ([49e4a47](https://github.com/run-llama/llama-parse-go/commit/49e4a475c172faac71c842aad7272de3722f6bd4))
* **api:** api update ([8f283a9](https://github.com/run-llama/llama-parse-go/commit/8f283a9d4312183a9d570c458c7e6127d4d0c912))
* **api:** api update ([22b0671](https://github.com/run-llama/llama-parse-go/commit/22b067153aa1c6d05a5727bab473cd70f7cefcf1))
* **api:** api update ([2618a02](https://github.com/run-llama/llama-parse-go/commit/2618a0265ff3ad850e0efdc225bcc8b904ac8dd4))
* **api:** api update ([afd84a2](https://github.com/run-llama/llama-parse-go/commit/afd84a2188fe6550670ae33a16041113be8fd1d1))
* **api:** api update ([331d0f7](https://github.com/run-llama/llama-parse-go/commit/331d0f735bd638667e83aafe974ee5fb7f19ef34))
* **api:** api update ([fc00ac5](https://github.com/run-llama/llama-parse-go/commit/fc00ac594c74d6a5211ffdc56a5e0ebab05df956))
* **api:** api update ([2e55130](https://github.com/run-llama/llama-parse-go/commit/2e5513094703c56add36ef9f8b537d613ff376a6))
* **api:** api update ([c5361d3](https://github.com/run-llama/llama-parse-go/commit/c5361d36176bb3ed07e63bc8099e453ae477db4b))
* **api:** api update ([46e62e1](https://github.com/run-llama/llama-parse-go/commit/46e62e12cd977f3543a8a3221a7e41a0f65e0f10))
* **api:** api update ([050c292](https://github.com/run-llama/llama-parse-go/commit/050c2924d027ccd71ccd7308c21e7044b5fa0779))
* **api:** api update ([295cc6c](https://github.com/run-llama/llama-parse-go/commit/295cc6cbc55967d7c1c4fe8b78c92731291748d9))
* **api:** api update ([ede0040](https://github.com/run-llama/llama-parse-go/commit/ede0040818e6be800100fa46e2dfce4bf550161e))
* **api:** api update ([2d66be8](https://github.com/run-llama/llama-parse-go/commit/2d66be8e3eb23f37736fa57c80e8455be6436871))
* **api:** batches support ([91aa9a8](https://github.com/run-llama/llama-parse-go/commit/91aa9a8926f5a51d1580750d93311c7e84c47d28))
* **api:** swap grep and file search to grep/find + pagination ([8510bb4](https://github.com/run-llama/llama-parse-go/commit/8510bb4c626b3cb44b2a578bc0a7dedf46e41bde))
* **api:** Updating indexes endpoints within the sub resources. ([fe82f63](https://github.com/run-llama/llama-parse-go/commit/fe82f636b3469da75afd3b1ee07950219874cb9e))
* **client:** optimize json encoder for internal types ([29e8d5d](https://github.com/run-llama/llama-parse-go/commit/29e8d5d3e4f295c58b217135a92e152cc8551911))
* initial stlc build ([ebff381](https://github.com/run-llama/llama-parse-go/commit/ebff38196870419a95db273c7d7ab87cbb6b3c92))


### Bug Fixes

* **go:** avoid panic when http.DefaultTransport is wrapped ([381c6d1](https://github.com/run-llama/llama-parse-go/commit/381c6d16cc13c996d6e6ba8a0af018a0036f255a))


### Chores

* avoid embedding reflect.Type for dead code elimination ([60aba76](https://github.com/run-llama/llama-parse-go/commit/60aba7629f3605a7a52b2a199803d93e17874a3a))
* configure new SDK language ([2a7ed44](https://github.com/run-llama/llama-parse-go/commit/2a7ed4451625afd581ef7133f8d5cac3463fc9e9))
* redact api-key headers in debug logs ([9d873b6](https://github.com/run-llama/llama-parse-go/commit/9d873b677ca5923e42423d90d54948c7c3e136aa))
* release 1.0.0 ([b3919ad](https://github.com/run-llama/llama-parse-go/commit/b3919ad94c05c9e6c34041f75bc44196b7bfb7a0))
* **spec:** sync OpenAPI spec from platform ([b08edad](https://github.com/run-llama/llama-parse-go/commit/b08edad107465514f838877789e1e24bbc8b1b8a))
* update SDK settings ([1654a7f](https://github.com/run-llama/llama-parse-go/commit/1654a7f126369c8500a8c8ce2dd2e5c6bba3927f))
