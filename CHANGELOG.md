# Changelog

## 1.0.0 (2026-07-21)


### Features

* add comment deduplication and auto-resolve for outdated reviews ([6f3f2f5](https://github.com/alisyihab/yuks-review/commit/6f3f2f52c0c40e1e5a5ec34f4b15737526798fa1))
* add diff chunking and extended file exclusions to prevent token limit errors ([c84d039](https://github.com/alisyihab/yuks-review/commit/c84d039c49534b7e6070aea57dac921a9525a81a))
* extend diff filter to exclude generated, binary, asset, and vendor files ([450c05d](https://github.com/alisyihab/yuks-review/commit/450c05d2b9828233f40b887f40bcb493787b48ed))
* implement senvia-reviewer using Go and Groq Llama 3.1 70B with Clean Architecture ([dee0612](https://github.com/alisyihab/yuks-review/commit/dee0612f0f4fdc873ba95855cc2760470d010773))
* **reviewer:** add configurable language, prompt, temperature, path … ([a9b22e5](https://github.com/alisyihab/yuks-review/commit/a9b22e513e27ec8c586f4ae42a7652e679d67e86))
* **reviewer:** add configurable language, prompt, temperature, path filters, and token budget ([20943bb](https://github.com/alisyihab/yuks-review/commit/20943bb138a1259199f343b592305ab2fbdf5655))
* **reviewer:** add severity-based review summaries ([8209804](https://github.com/alisyihab/yuks-review/commit/8209804ee5c0fa414f8b98768f3cb4904ace4836))
* **reviewer:** add severity-based review summaries ([9818a6f](https://github.com/alisyihab/yuks-review/commit/9818a6f24b14681e1d4231e9e4458dddeabf3c6d))


### Bug Fixes

* fetch tags before updating floating v1 tag in release workflow ([719c184](https://github.com/alisyihab/yuks-review/commit/719c1849e91bd13d0f5f7bd98970e904520180af))
* **github:** broaden bot user detection in FetchReviewComments ([3fe52b7](https://github.com/alisyihab/yuks-review/commit/3fe52b75ecf2ad41af62bc2ea1dae89029eb703b))
* **review:** resolve/reopen bot threads instead of leaving stale comm… ([030caaa](https://github.com/alisyihab/yuks-review/commit/030caaaebf4cc443dea7701c822130fd5c2ed698))
* **review:** resolve/reopen bot threads instead of leaving stale comments ([3a01c58](https://github.com/alisyihab/yuks-review/commit/3a01c5813020365084fcd303365afd87fe51d88d))
* update default AI model to llama-3.3-70b-versatile (llama-3.1 decommissioned) ([639bbef](https://github.com/alisyihab/yuks-review/commit/639bbef4656452769581e68ff5d1d6ef1538b70b))

## [1.5.0](https://github.com/alisyihab/yuks-review/compare/v1.4.0...v1.5.0) (2026-07-21)


### Features

* **reviewer:** add severity-based review summaries ([3dad3f4](https://github.com/alisyihab/yuks-review/commit/3dad3f4de57767d523c6b8f43e59b5ede2edd30b))
* **reviewer:** add severity-based review summaries ([ff71e6e](https://github.com/alisyihab/yuks-review/commit/ff71e6e86920e6951b2145bd73c091906b41dac8))

## [1.4.0](https://github.com/alisyihab/yuks-review/compare/v1.3.2...v1.4.0) (2026-07-21)


### Features

* **reviewer:** add configurable language, prompt, temperature, path … ([0cc7799](https://github.com/alisyihab/yuks-review/commit/0cc77991d82617826ed8d52d298408bece548074))
* **reviewer:** add configurable language, prompt, temperature, path filters, and token budget ([b219685](https://github.com/alisyihab/yuks-review/commit/b219685a0009299c411c1ea496414cce04b84c57))

## [1.3.2](https://github.com/alisyihab/yuks-review/compare/v1.3.1...v1.3.2) (2026-07-21)


### Bug Fixes

* **review:** resolve/reopen bot threads instead of leaving stale comm… ([a9bcc1f](https://github.com/alisyihab/yuks-review/commit/a9bcc1fb7494df6ceb70243b843df13697f8f89d))
* **review:** resolve/reopen bot threads instead of leaving stale comments ([a15b4af](https://github.com/alisyihab/yuks-review/commit/a15b4af551c924f16693c35bcc02f25d09358fb9))

## [1.3.1](https://github.com/alisyihab/yuks-review/compare/v1.3.0...v1.3.1) (2026-07-21)


### Bug Fixes

* **github:** broaden bot user detection in FetchReviewComments ([3fe52b7](https://github.com/alisyihab/yuks-review/commit/3fe52b75ecf2ad41af62bc2ea1dae89029eb703b))

## [1.3.0](https://github.com/alisyihab/yuks-review/compare/v1.2.0...v1.3.0) (2026-07-21)


### Features

* add comment deduplication and auto-resolve for outdated reviews ([6f3f2f5](https://github.com/alisyihab/yuks-review/commit/6f3f2f52c0c40e1e5a5ec34f4b15737526798fa1))

## [1.2.0](https://github.com/alisyihab/yuks-review/compare/v1.1.1...v1.2.0) (2026-07-21)


### Features

* add diff chunking and extended file exclusions to prevent token limit errors ([c84d039](https://github.com/alisyihab/yuks-review/commit/c84d039c49534b7e6070aea57dac921a9525a81a))

## [1.1.1](https://github.com/alisyihab/yuks-review/compare/v1.1.0...v1.1.1) (2026-07-20)


### Bug Fixes

* fetch tags before updating floating v1 tag in release workflow ([719c184](https://github.com/alisyihab/yuks-review/commit/719c1849e91bd13d0f5f7bd98970e904520180af))

## [1.1.0](https://github.com/alisyihab/yuks-review/compare/v1.0.0...v1.1.0) (2026-07-20)


### Features

* extend diff filter to exclude generated, binary, asset, and vendor files ([450c05d](https://github.com/alisyihab/yuks-review/commit/450c05d2b9828233f40b887f40bcb493787b48ed))
