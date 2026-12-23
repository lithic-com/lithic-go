# Changelog

## [0.124.0](https://github.com/lithic-com/lithic-go/compare/v0.123.0...v0.124.0) (2026-12-23)


### Features

* **api:** add ACH_ORIGINATION_SUBMITTED event type to payment simulate action ([b5dd62b](https://github.com/lithic-com/lithic-go/commit/b5dd62b3e361cab1f2fb51891d68e18bbac0f8ce))
* **api:** add create with PAN and retrieve with PAN endpoints to cards ([d721b66](https://github.com/lithic-com/lithic-go/commit/d721b66bbbf711fd063aa16573c13e0205d4368f))
* **api:** add network and lithic report date filters and fields to network totals ([9c6064c](https://github.com/lithic-com/lithic-go/commit/9c6064cc14f737594d712d7e1ed620cfbfc42cef))
* **api:** increase maximum page_size to 250 for event and event subscription list endpoints ([78ecfbb](https://github.com/lithic-com/lithic-go/commit/78ecfbb6c3aec05f0fb3fa793c7c3db45f5a4c2f))


### Documentation

* **api:** clarify when accounts open after updating credit configuration on financial accounts ([8ce9196](https://github.com/lithic-com/lithic-go/commit/8ce9196150ad79bc946fb0e312f7579b455e9fa8))
* **api:** document 100-condition limit on conditional auth rule conditions ([66b37d3](https://github.com/lithic-com/lithic-go/commit/66b37d370d617731a40eaa29ac7127c6437c4f7f))
* **api:** document 409 conflict responses for external payment create, release, and cancel ([eb68c85](https://github.com/lithic-com/lithic-go/commit/eb68c850b5204a7040402c0052c4a87252ce4e43))
* **api:** note that scoped API keys do not receive pan or cvv from card endpoints ([cecf1ce](https://github.com/lithic-com/lithic-go/commit/cecf1cee82e705cafa0a134260ae4ce37184c7be))

## [0.123.0](https://github.com/lithic-com/lithic-go/compare/v0.122.0...v0.123.0) (2026-12-16)


### Features

* **api:** add ACH_ORIGINATION_SUBMITTED event type to payment and financial transaction events ([8db0326](https://github.com/lithic-com/lithic-go/commit/8db032683c68a0a74158db13b43a02c45a45cbfd))
* **api:** add ATM_DEPOSIT_MISSING reason to dispute intake claims ([bf1c022](https://github.com/lithic-com/lithic-go/commit/bf1c022be9d37799e96c6e07fd315cb838d15606))
* **api:** add card type, card program family, and amount certainty attributes to auth rules ([dfe14d1](https://github.com/lithic-com/lithic-go/commit/dfe14d1d91d376f3a5afb4797ffb4e1a0e9608bb))
* **api:** add card_tags filter to list auth rules endpoint ([2730c46](https://github.com/lithic-com/lithic-go/commit/2730c46e3b5a2c3f6e6a1d0e18d464ea7d67b49f))
* **api:** add currency field to statement, loan tape, and installment plan responses ([3851437](https://github.com/lithic-com/lithic-go/commit/38514379386f455e45c662197f3abdc3174a0808))
* **api:** add external interest earned event types to management operations ([d44ce2c](https://github.com/lithic-com/lithic-go/commit/d44ce2c4ebb520e5817714d6fe493993eb481b42))
* **api:** add FINAL_CHARGEBACK stage to dispute financial events for American Express disputes ([ef1ba1d](https://github.com/lithic-com/lithic-go/commit/ef1ba1d4da1908cb8c49a720e8716f5b82a1f9c6))
* **api:** add new decline result values to transaction and transaction event result ([b031ef8](https://github.com/lithic-com/lithic-go/commit/b031ef81acdd4257945e7e616e0412058790c5c0))
* **api:** Remove deprecated verification_address from the account spec ([24cbf4f](https://github.com/lithic-com/lithic-go/commit/24cbf4f73aeee6b75f65ad0ab9c0eb0bbc37ef22))


### Bug Fixes

* **api:** remove AVG and STDEV transaction amount attributes from auth rule conditions ([65ed661](https://github.com/lithic-com/lithic-go/commit/65ed661822841841c661091bfb70a5ab16603426))


### Documentation

* **api:** clarify transaction event detailed_results include the ASA failure on fallback declines ([86e5206](https://github.com/lithic-com/lithic-go/commit/86e52065e2a48222d58deb5289f9b0093d3e6246))

## [0.122.0](https://github.com/lithic-com/lithic-go/compare/v0.121.0...v0.122.0) (2026-12-03)


### Features

* **api:** add AMEX to dispute network enum ([133325e](https://github.com/lithic-com/lithic-go/commit/133325ec3ba513e9c1effddcd8ecef5b295d9285))
* **api:** add decision_made_by and new rule result values to card transaction events ([e2d8a8f](https://github.com/lithic-com/lithic-go/commit/e2d8a8f88ff382e2d77e21d268dc6ab0486bc8f0))
* **api:** add FINAL_CHARGEBACK type to settlement detail records for American Express ([3db0c89](https://github.com/lithic-com/lithic-go/commit/3db0c8988dbb6930d43d6025268db0919c152cb6))
* **api:** add MONEYPASS and NYCE values to transaction and authorization network enums ([4c17edd](https://github.com/lithic-com/lithic-go/commit/4c17eddf4eaa7466563b90de03637c427195d156))
* **api:** Document UTC end-of-month card expiry cutoff ([d7147d7](https://github.com/lithic-com/lithic-go/commit/d7147d700039ec45ca091e0230ff66a476cc9eef))
* **api:** Drop the Fraud Command requirement from IS_DOMESTIC in the hold adjustment guide ([#1543](https://github.com/lithic-com/lithic-go/issues/1543)) ([0b612ab](https://github.com/lithic-com/lithic-go/commit/0b612abc403089937f23c68ec628dedc46f2ef69))
* **api:** Fix statement amount_due.amount description ([640c2b2](https://github.com/lithic-com/lithic-go/commit/640c2b2945b3826f54f710383d46b1438a83966a))
* **api:** support Idempotency-Key header on requests and accept non-UUID keys up to 255 chars ([235f2db](https://github.com/lithic-com/lithic-go/commit/235f2db0742a873cec0306f84c5120b8a997ec52))


### Bug Fixes

* **api:** limit memo to 512 characters on hold and external payment requests ([26e9932](https://github.com/lithic-com/lithic-go/commit/26e993271dccaef5bf30c8e2e52d6a6515a448df))
* **api:** limit memo to 512 characters when creating or reversing management operations ([70e3178](https://github.com/lithic-com/lithic-go/commit/70e317870b793f41bb732679b4c89be1ceaeb83f))
* **api:** remove ATM_DEPOSIT_MISSING from claim reason enum in claim webhook events ([6b5b561](https://github.com/lithic-com/lithic-go/commit/6b5b5612e23b36aa64d3fc98b7611b6f662a9d10))


### Documentation

* **api:** clarify auth rule draft version state and error cover dry run of typescript rules ([870f3c3](https://github.com/lithic-com/lithic-go/commit/870f3c3c3d6de078b42631ffc94a132b57c552ac))
* **api:** clarify when dispute claims can be submitted in outstanding_requirements description ([f275af5](https://github.com/lithic-com/lithic-go/commit/f275af5f5dcee228ec59049bc86b76d3b592c0db))

## [0.121.0](https://github.com/lithic-com/lithic-go/compare/v0.120.0...v0.121.0) (2026-11-09)


### Features

* **api:** add source, adjustment, and timestamp fields to installment plan statements ([a8a2f6d](https://github.com/lithic-com/lithic-go/commit/a8a2f6ded0d6d5bd0e88b9a5b62f60826e286c72))
* **api:** add AGENT_PAY tokenization channel and tfa_methods to tokenizations ([e35ef0f](https://github.com/lithic-com/lithic-go/commit/e35ef0f4c6d84bd56503dfd9c90b56e342d0b0a1))
* **api:** add updated to 3DS authentications and created to backtests and challenge events ([8c3336e](https://github.com/lithic-com/lithic-go/commit/8c3336e083fb75dc8eab2f58b7ff3525e49aa9c9))
* **api:** support hold adjustment actions in conditional authorization auth rule parameters ([4c2bc39](https://github.com/lithic-com/lithic-go/commit/4c2bc391c49bef477e50828964202dfa3e774089))


### Bug Fixes

* **api:** correct event_type on create management operation to creatable, non-reversal types ([0e92def](https://github.com/lithic-com/lithic-go/commit/0e92def41440d6909f7de65f36042a65f545d339))
* **api:** remove incorrect defaults for daily and monthly spend limits on account update ([92e6c7e](https://github.com/lithic-com/lithic-go/commit/92e6c7eca8d3d69f8dd18ecf15ee66f1acbd122f))


### Chores

* **ci:** Removing pre-release configuration ([ed9b4d4](https://github.com/lithic-com/lithic-go/commit/ed9b4d4a44e91e5d36d7488fbbb7a1278a3c512a))
* **ci:** Removing pre-release configuration ([96cf015](https://github.com/lithic-com/lithic-go/commit/96cf015b837cd784a411d5ec768d23f1295cbd7c))


### Documentation

* **api:** clarify that begin filters on list endpoints are inclusive (on or after) ([72d8c3e](https://github.com/lithic-com/lithic-go/commit/72d8c3eca32845899ed7e724fb0c3282224a68a5))
* **api:** note naics_code is required for KYB_BASIC account holder enrollment ([0093a87](https://github.com/lithic-com/lithic-go/commit/0093a877586b07f5ff5e614297f8572656150f51))

## [0.120.0](https://github.com/lithic-com/lithic-go/compare/v0.119.0...v0.120.0) (2026-10-28)


### Features

* **api:** add ALLPOINT to card transaction and authorization network enums ([f0e9638](https://github.com/lithic-com/lithic-go/commit/f0e96387e8262d1fe1fae3e62cc1ee3eede36d77))
* **api:** add financial_entity_id to transfer limits response items ([e4ece1b](https://github.com/lithic-com/lithic-go/commit/e4ece1b16c7dd637767ce93ab78770aa0f4414b6))
* **api:** add installments balance to loan tape balances on financial accounts ([0838f5a](https://github.com/lithic-com/lithic-go/commit/0838f5a8e26cc1d604edcbf66c151d24adc40044))
* **api:** add INSTANCE_TO_INSTANCE to book transfer type and financial event type enums ([f2cbecb](https://github.com/lithic-com/lithic-go/commit/f2cbecb0584f771482b2e4d4a85c5fe33d84123d))
* **api:** add intra-bank transaction category and intra_bank financial event types ([63aceb1](https://github.com/lithic-com/lithic-go/commit/63aceb1489e1093f9b776dd3d9268e8f8e11b42a))
* **api:** add page_size to financial transaction lists and date filters to funding events list ([06eac8e](https://github.com/lithic-com/lithic-go/commit/06eac8e5ceb7532d17109e9001ebc53725d43cd1))
* **api:** add reference_id field to claims for matching with the dashboard ([9a3a863](https://github.com/lithic-com/lithic-go/commit/9a3a8631003244b40a4afea34082ae6f3bd0b097))
* **api:** add unit_amount and total_amount to enhanced commercial data line items, deprecate amount ([0b3a7db](https://github.com/lithic-com/lithic-go/commit/0b3a7db2480c97e028ab2ffbc68f20176fc47d01))


### Bug Fixes

* **api:** correct status enum types on hold and card transaction models ([0c837c5](https://github.com/lithic-com/lithic-go/commit/0c837c5ebca39a1ab4898096c0fc982e2effec18))
* **api:** financial account balance last transaction tokens are nullable (breaks java/kotlin types) ([b026f5d](https://github.com/lithic-com/lithic-go/commit/b026f5dd7db0f3d490da6ea66faff31f1646da23))
* **api:** make tier_name, tier_rates, and penalty_rates nullable on account tier schedules ([aa66172](https://github.com/lithic-com/lithic-go/commit/aa661721e895f404cda8e24f578bf17c3b122a36))
* **api:** mark transaction pos field as nullable when no point of sale data is available ([5827219](https://github.com/lithic-com/lithic-go/commit/5827219939357b64bb23b2953fd2e52931963f34))


### Documentation

* **api:** clarify credit product can only be assigned once to pending financial accounts ([abe8db0](https://github.com/lithic-com/lithic-go/commit/abe8db04da5a5967f8ea841da995dd9b0316ff01))

## [0.119.0](https://github.com/lithic-com/lithic-go/compare/v0.118.0...v0.119.0) (2026-10-13)


### ⚠ BREAKING CHANGES

* **api:** the CONDITIONAL_BLOCK rule type and the ConditionalBlockParameters model are removed. All rules are now CONDITIONAL_ACTION.

### Features

* **api:** accept billing_currency and settlement_currency on transaction simulation endpoints ([852b46b](https://github.com/lithic-com/lithic-go/commit/852b46bbfc998cc5d76791454d23671d2f3b72c9))
* **api:** add entities to auth rules and an endpoint to update a rule's entities incrementally ([567a03f](https://github.com/lithic-com/lithic-go/commit/567a03f94c6fba06136c42db42d544917ec826ea))
* **api:** add installment plan statement endpoints to financial accounts ([1a4ccff](https://github.com/lithic-com/lithic-go/commit/1a4ccff29b86687353f33425d156b4d8ba3239f3))
* **api:** add payment-only allocation breakdown to the loan tape ([c57f684](https://github.com/lithic-com/lithic-go/commit/c57f684f0a7fb9002034328ec33523b40ed4d23e))
* **api:** add tags to card create and update parameters and card responses ([845da59](https://github.com/lithic-com/lithic-go/commit/845da594790b1f6a01bd60c3cbcc1c45a6ffe483))
* **api:** add tags to the card object in auth stream access requests ([314ee70](https://github.com/lithic-com/lithic-go/commit/314ee702e9ca695f27e8a7712658d79726c35cf4))
* **api:** expose the full conditional attribute set for authorization rules ([42fab2c](https://github.com/lithic-com/lithic-go/commit/42fab2c56179d56630022c406169021510fc98c3))
* **api:** remove CONDITIONAL_BLOCK from authorization rules ([1638473](https://github.com/lithic-com/lithic-go/commit/1638473822e5cf0768bb9a40dd7f438de3e61b1f))
* **api:** support international addresses and address2 for KYB_DELEGATED and KYC_EXEMPT workflows ([683d3ee](https://github.com/lithic-com/lithic-go/commit/683d3ee624cc2e300e8e7da0ab7f32a9c9419972))

## 0.118.0 (2026-09-18)

Full Changelog: [v0.117.0...v0.118.0](https://github.com/lithic-com/lithic-go/compare/v0.117.0...v0.118.0)

### Features

* [CARDS-5174] Add reiusse/renew 409 error ([48d546d](https://github.com/lithic-com/lithic-go/commit/48d546d3a2a493ac3d0f1a30541e88cdfa9c5dde))
* [TRE-14464] Update /retry payments endpoint to accept method ([70c69ae](https://github.com/lithic-com/lithic-go/commit/70c69ae4504a7429408bcbb8d956ee489069c30c))
* [TRE-14524] Add Open to buy API spec ([063e2e0](https://github.com/lithic-com/lithic-go/commit/063e2e0f070cb673deb7d756cad3cff928d80b10))
* Add missing blockchain/stablecoin endpoints to the spec ([28e0230](https://github.com/lithic-com/lithic-go/commit/28e023027c762068680c43a19d74eace0d681ed7))
* **api:** add card.pin_updated webhook event ([420da88](https://github.com/lithic-com/lithic-go/commit/420da8892d29f92f03382db44b39f31b81839b92))
* **api:** add EXTERNAL_STABLECOIN category and event types to payments/webhooks/statements ([0576509](https://github.com/lithic-com/lithic-go/commit/05765090cd4afd5035f23255290ea1e133a602c6))
* **api:** add FEE/FEE_REVERSAL event types to financial/statement/management types ([ba2a30a](https://github.com/lithic-com/lithic-go/commit/ba2a30a8164c6fd109cae3a489b5338d39c528e0))
* **api:** add get/list methods to financial accounts installment plans ([41b32bb](https://github.com/lithic-com/lithic-go/commit/41b32bb96eade22d85fd84d358056fd34966486e))
* **api:** add OTHER enum value to auth rule types ([2cec1ac](https://github.com/lithic-com/lithic-go/commit/2cec1ac01cc96c6cbfe3803019f54206edf3bd1d))
* **api:** add psd2_context field to threeds and webhook responses ([c4d25e5](https://github.com/lithic-com/lithic-go/commit/c4d25e5df257a661005fc42d72920928345f7ff1))
* **api:** add STABLECOIN_REVIEWED event type to payment simulate_action ([f08f552](https://github.com/lithic-com/lithic-go/commit/f08f552e884089e7b29a3e23f9c31f5db0368bed))
* AUTH-3759: Add DECLINE_SCA_REQUIRED and SCA_REQUIRED enum entries ([0fe4b78](https://github.com/lithic-com/lithic-go/commit/0fe4b78612e7a47ab9f352595dd382bcf505a80e))
* TRE-14349: add installment plan management operation event types ([79bba6d](https://github.com/lithic-com/lithic-go/commit/79bba6d013fa8d234851e2e6def70aba7c318029))
* TRE-14429: Document the stablecoin payments endpoint ([bab1551](https://github.com/lithic-com/lithic-go/commit/bab1551ce4606670997e98842224bf10b24aac57))

## 0.117.0 (2026-08-31)

Full Changelog: [v0.116.0...v0.117.0](https://github.com/lithic-com/lithic-go/compare/v0.116.0...v0.117.0)

### Features

* **api:** add blockchain recipients endpoint ([d6d07cc](https://github.com/lithic-com/lithic-go/commit/d6d07cc1cc1578bd3c2448626bc5d2f228ca72f6))
* **api:** add blockchain_addresses to FinancialAccount and webhook event ([d647ca4](https://github.com/lithic-com/lithic-go/commit/d647ca49d9c721f00aee52ebeea79b2d83df5afe))
* **api:** add claim_token to disputes/webhooks, write_off_reversed enum values ([db3ba6d](https://github.com/lithic-com/lithic-go/commit/db3ba6d342056027b982b020acb341e7da59b3c2))
* **api:** add limit_cash_amount and limit_cash_count parameters to auth rules ([ae63a9b](https://github.com/lithic-com/lithic-go/commit/ae63a9b5fad02577f69d6d8c4b257103b139fe8f))
* **api:** add PROGRAM scope to authrulev2 actions, FINANCIAL_ACCOUNT/PROGRAM to case entity ([27fda38](https://github.com/lithic-com/lithic-go/commit/27fda3896678f764af41b881792aefc66607777a))
* **api:** add reassign_account method to cards ([68b8cc3](https://github.com/lithic-com/lithic-go/commit/68b8cc3880bab6daf84c0d6d5aa1d975b841c9ab))
* **api:** add stablecoin event types to payment/financial/statement line item events ([08a6294](https://github.com/lithic-com/lithic-go/commit/08a62944700290841046fd7e50ccfbb7083b38d4))
* **api:** add STABLECOIN method, make payment method_attributes nullable ([0ce0f5a](https://github.com/lithic-com/lithic-go/commit/0ce0f5a891a344c78972ee84c832907c50ee5910))
* **api:** add stablecoin payment method to accountactivity/payment/webhook ([f8e18c6](https://github.com/lithic-com/lithic-go/commit/f8e18c6e266d956aad37126a80c2a4d6e12c3e3c))
* **api:** add STABLECOIN type to accountactivity/payment/webhook ([d639b8c](https://github.com/lithic-com/lithic-go/commit/d639b8ca0d9eab8978cf9c9e2f66272d62250305))
* **api:** add stablecoin_inbound/outbound enum values to activity/payment/webhook types ([198ac3d](https://github.com/lithic-com/lithic-go/commit/198ac3db5a391d27807bd542b94aefbb32774318))
* Make blockchain recipient account_token nullable ([893458a](https://github.com/lithic-com/lithic-go/commit/893458a964e9b2a0dcdefcb071404b9265b270bd))
* Remove stablecoin transfer type ([98b08de](https://github.com/lithic-com/lithic-go/commit/98b08de9e549f87db095c808865370062b4fed0c))


### Bug Fixes

* **types:** remove Type discriminator, rename dispute v2 event data types ([6706593](https://github.com/lithic-com/lithic-go/commit/6706593bf093fd06933bc690568a786ab1686e66))


### Chores

* **internal:** allow the mock server port to be set with STAINLESS_MOCK_PORT ([f840e22](https://github.com/lithic-com/lithic-go/commit/f840e222302668b543ccf1fc161f5fbeef1a9383))


### Documentation

* **api:** clarify client_device_id and client_wallet_account_id in card provision ([4962538](https://github.com/lithic-com/lithic-go/commit/4962538010c59086514d139ebebb29e1bc00f076))
* **api:** update CVV descriptions in Card and TokenizationSimulateParams ([d49bff1](https://github.com/lithic-com/lithic-go/commit/d49bff1336f239c50b34ea497231e50d4a0a46ed))

## 0.116.0 (2026-07-30)

Full Changelog: [v0.115.0...v0.116.0](https://github.com/lithic-com/lithic-go/compare/v0.115.0...v0.116.0)

### Features

* **api:** add disposition_reasons to queues, change resolution to string in cases ([9ea480f](https://github.com/lithic-com/lithic-go/commit/9ea480fddc7d1d2ebd3bc34b78938ed050b74567))
* **api:** add embed.session_generated and embed.viewed webhook event types ([8390f53](https://github.com/lithic-com/lithic-go/commit/8390f539f5b3a7318b3f383a4e4427f71f0ac8c1))
* **api:** add PAYMENT event type to book transfers ([030f8d1](https://github.com/lithic-com/lithic-go/commit/030f8d1641d8f3885039f2e597d97553c398ff96))
* **api:** add PROGRAM_TRANSFER category and event types to financial transaction types ([4f41a62](https://github.com/lithic-com/lithic-go/commit/4f41a62df97ba7b41f2db2a06e0182cb3d399e97))
* **api:** add RECIPIENT_NAME attribute to auth rule v2 ACH conditions ([a4cc7bd](https://github.com/lithic-com/lithic-go/commit/a4cc7bd5bd1f87df30c9af5590dc6885b7f4d835))
* **api:** add recipient_name field to payment method attributes ([8e7e6da](https://github.com/lithic-com/lithic-go/commit/8e7e6dabd2b9dbef32ad087cfa630803a7bbbd3c))
* **api:** add REVERSED status to payment list parameters ([778117c](https://github.com/lithic-com/lithic-go/commit/778117c555bbed242991722481bb8c2ed1637db7))
* **api:** add stablecoin category and events to activity/payments/statements/webhooks ([94db1b5](https://github.com/lithic-com/lithic-go/commit/94db1b548cee626a1f33b5cc5c85c20f923f5e61))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([38d2c5f](https://github.com/lithic-com/lithic-go/commit/38d2c5fe79e876071fce56f643988b5df2cd1c91))


### Bug Fixes

* **types:** make comment/created_at/fraud_type/updated_at nullable in fraud_transaction ([93e72ca](https://github.com/lithic-com/lithic-go/commit/93e72caa416a97b8b97bc333ae9b945794553144))


### Documentation

* **api:** clarify last_transaction_event_token behavior in financial account balance ([183ac4a](https://github.com/lithic-com/lithic-go/commit/183ac4a4b870642e43e6385eb874faefd78e4bb8))
* **api:** clarify SimulateClearing supports multiple calls ([be5af7c](https://github.com/lithic-com/lithic-go/commit/be5af7c05e9876ca298bd5f7557960a63aa18d58))
* **api:** update category parameter description in external payment list ([b140a08](https://github.com/lithic-com/lithic-go/commit/b140a0824b51b1a08b28fd257457387fd93cc418))
* **api:** update max duration for velocity limit period in auth rule v2 ([7ceb706](https://github.com/lithic-com/lithic-go/commit/7ceb7065bc83e6f5c9413def796b4cdd76b8da63))
* **types:** clarify dispute event type descriptions ([0d4a3b0](https://github.com/lithic-com/lithic-go/commit/0d4a3b07a2c3d4c421411249326972cb75e83e61))

## 0.115.0 (2026-06-29)

Full Changelog: [v0.114.0...v0.115.0](https://github.com/lithic-com/lithic-go/compare/v0.114.0...v0.115.0)

### Features

* **api:** add payment transaction support to transaction monitoring case ([706a898](https://github.com/lithic-com/lithic-go/commit/706a898b5124ed67def02b716fe5392ea94f7a50))


### Documentation

* **api:** update CashAmount field description in card authorization and webhook models ([cabb80f](https://github.com/lithic-com/lithic-go/commit/cabb80f04037cb6a886ec84f82d1388546c3151d))

## 0.114.0 (2026-06-23)

Full Changelog: [v0.113.0...v0.114.0](https://github.com/lithic-com/lithic-go/compare/v0.113.0...v0.114.0)

### Features

* **api:** add claim and claim_document webhook event types ([a58fbfc](https://github.com/lithic-com/lithic-go/commit/a58fbfc5ec55a1db3e82b877c527c380548aca1e))
* **api:** add external_bank_account/payment_velocity/consecutive_declines/ach_history to authrulev2 ([43b6b1e](https://github.com/lithic-com/lithic-go/commit/43b6b1e4832465c89bb5ebc1b59daa0c92733331))

## 0.113.0 (2026-06-22)

Full Changelog: [v0.112.0...v0.113.0](https://github.com/lithic-com/lithic-go/compare/v0.112.0...v0.113.0)

### Features

* **api:** add ACH payment update actions, card transaction results, event streams ([8b3c55b](https://github.com/lithic-com/lithic-go/commit/8b3c55b05b721f5196536f828cce61741ad71249))
* **api:** add ACH_EVENT_TYPE attribute to authrulev2 conditions ([f7e73f3](https://github.com/lithic-com/lithic-go/commit/f7e73f3252b3eea2671c358adffe0c3eb2db9077))

## 0.112.0 (2026-06-16)

Full Changelog: [v0.111.0...v0.112.0](https://github.com/lithic-com/lithic-go/compare/v0.111.0...v0.112.0)

### Features

* **api:** add 13 condition attributes, interval/unit params to auth rule v2 ([f627454](https://github.com/lithic-com/lithic-go/commit/f6274540cff64536d803cc60d6511b2e355e9ea7))
* **api:** add CARD_TRANSACTION feature type to auth rule v2 ([322992b](https://github.com/lithic-com/lithic-go/commit/322992b48daa4e3bdaa070ddf6dec9d97cfdd448))
* **api:** Add created field and make completed_at nullable in latest_challenge ([2a1a828](https://github.com/lithic-com/lithic-go/commit/2a1a828d217aea3383e9daca08456a5b18905f73))
* **api:** add day_of_period field to LoanTape and ParsedWebhookEvent ([63733a6](https://github.com/lithic-com/lithic-go/commit/63733a6dfc4d88bf1f2619eaf0f61335bbf06750))
* **api:** add hold adjustment action to auth rule parameters ([092f7cc](https://github.com/lithic-com/lithic-go/commit/092f7cc1009e5101101ccce9dbb91c021d1554c7))
* **api:** add name_validation field to card authorizations and webhooks ([a397d3a](https://github.com/lithic-com/lithic-go/commit/a397d3a13e5f5189cc0437abaf4ec2506b117a7d))
* **api:** add route method to transactions ([c200561](https://github.com/lithic-com/lithic-go/commit/c200561a9b82f457dc10e2ac66fed820beefa8e2))
* **api:** add tags field to Payment model ([24443c8](https://github.com/lithic-com/lithic-go/commit/24443c88835e6a9715731f8443cec67a71ca0aa6))
* **api:** add transaction monitoring cases/comments/files/queues endpoints, update types ([d0583ab](https://github.com/lithic-com/lithic-go/commit/d0583ab8b8b219235243d631a3957ff87cdbbb31))


### Documentation

* **api:** update support contact to support.lithic.com ([fefc28c](https://github.com/lithic-com/lithic-go/commit/fefc28c595c579a4f5c308906f7b951abec1f94d))

## 0.111.0 (2026-05-27)

Full Changelog: [v0.110.0...v0.111.0](https://github.com/lithic-com/lithic-go/compare/v0.110.0...v0.111.0)

### Features

* **api:** add card_authorization.challenge webhook event ([62657e1](https://github.com/lithic-com/lithic-go/commit/62657e14a7799ef1afb62c719ff1140271264111))
* **api:** add method field, OUT_OF_BAND/DECLINED enums to authorization challenges ([5917893](https://github.com/lithic-com/lithic-go/commit/59178930a38c215554d3b1dd1df9997af4718072))
* **api:** add pause method to external_bank_accounts ([2f7d2fe](https://github.com/lithic-com/lithic-go/commit/2f7d2fe93e7843c6b686bb6d2dfeb1093b21ef7f))
* **api:** Add schemas for authorization adjustment rules ([3376152](https://github.com/lithic-com/lithic-go/commit/3376152852f92ba938bdef9f4a0dc91328572ccb))
* **client:** add compatibility aliases for old type names ([7dd2ddf](https://github.com/lithic-com/lithic-go/commit/7dd2ddf740f3866d45f7786fd419b8226100c75f))


### Bug Fixes

* **api:** Add INVALID_PAN to tokenization decline reason enum ([3de5c93](https://github.com/lithic-com/lithic-go/commit/3de5c93ddcd012836120cc62b35856b37c2c6004))
* **api:** Correct nullable type annotation for cardholder_currency field in card schema ([8f9d052](https://github.com/lithic-com/lithic-go/commit/8f9d0521dac67f1936f45b003ee416bce7db7415))
* **api:** Correct schema validation for treasury schemas ([d30465b](https://github.com/lithic-com/lithic-go/commit/d30465bc08a87dade3390a13dfae67b01f791ea5))
* **api:** Fix nullable types in account holder and account response schemas ([584e5fd](https://github.com/lithic-com/lithic-go/commit/584e5fd0e220c185e3cb560a0c36eea4a73eab8a))
* **types:** change ConditionalValueUnion to float, add date-time format to auth rules ([aee884f](https://github.com/lithic-com/lithic-go/commit/aee884f368e56d824323becf1c07c416a84fc759))


### Chores

* **internal:** simplify release-please config ([8627027](https://github.com/lithic-com/lithic-go/commit/86270271b3e6dc57103420cda75f9ab3b7da6147))


### Documentation

* **api:** clarify ACCOUNT_AGE attribute behavior in authrulev2 conditions ([c35085b](https://github.com/lithic-com/lithic-go/commit/c35085b16a63cf7964a39a1e6a356f59edbcfecc))

## 0.110.0 (2026-05-11)

Full Changelog: [v0.109.0...v0.110.0](https://github.com/lithic-com/lithic-go/compare/v0.109.0...v0.110.0)

### Features

* **api:** add retrieve_signals methods to cards and accounts resources ([6595452](https://github.com/lithic-com/lithic-go/commit/65954529a469ca2983e2ed756664738872f459cb))
* **api:** add travel speed/distance attributes and unit field to authrulev2 ([8099a62](https://github.com/lithic-com/lithic-go/commit/8099a62b62316e04c864fc6bbe5e6a8e2151113b))


### Bug Fixes

* **go:** avoid panic when http.DefaultTransport is wrapped ([19be5c5](https://github.com/lithic-com/lithic-go/commit/19be5c5f0c0a8e4c075813e14d4229cac02a4397))


### Chores

* **internal:** codegen related update ([e96267e](https://github.com/lithic-com/lithic-go/commit/e96267e5cc8e37e4eb3f955ee4141d2fa12f67c0))
* redact api-key headers in debug logs ([f618586](https://github.com/lithic-com/lithic-go/commit/f6185867a2bb98b2b42e49b28bac49de6ed1d720))

## 0.109.0 (2026-05-06)

Full Changelog: [v0.108.0...v0.109.0](https://github.com/lithic-com/lithic-go/compare/v0.108.0...v0.109.0)

### Features

* **api:** add AMEX enum value to settlement network types ([0552e04](https://github.com/lithic-com/lithic-go/commit/0552e045c545e01b74aea34a01949cec13ec3846))
* **api:** add CARD_TRANSACTION_UPDATE event stream support to auth rules ([0e116f7](https://github.com/lithic-com/lithic-go/commit/0e116f7222f35555ec6380dbc02a99b8c14e9359))
* **api:** add IS_NEW_MERCHANT attribute to auth rule v2 conditions ([0b18af1](https://github.com/lithic-com/lithic-go/commit/0b18af13f0cd8661813e6ae7816d770df93740ba))
* **go:** add default http client with timeout ([07da638](https://github.com/lithic-com/lithic-go/commit/07da638b181c1dfd4a93959f183a54948b28cf37))
* support setting headers via env ([b5f9417](https://github.com/lithic-com/lithic-go/commit/b5f94171edcff067601ccd93899a9d612a1d6cb1))


### Bug Fixes

* **types:** make fields nullable in account/card, add empty enum to accountholder ([803dbd8](https://github.com/lithic-com/lithic-go/commit/803dbd85181db483098c24d4716f109901a2e3bc))


### Chores

* avoid embedding reflect.Type for dead code elimination ([c99a346](https://github.com/lithic-com/lithic-go/commit/c99a3469b49944e6907843ceb1a1449547b83035))
* **internal:** codegen related update ([5086429](https://github.com/lithic-com/lithic-go/commit/50864292840acb581d9efaca78539e8b6789d43e))
* **internal:** codegen related update ([2d41b74](https://github.com/lithic-com/lithic-go/commit/2d41b74ff8f9e807af4540615d524da8ea81d2ac))
* **internal:** more robust bootstrap script ([708ae2d](https://github.com/lithic-com/lithic-go/commit/708ae2d963d63d37a2165cd72abe4a0005005ba5))


### Documentation

* **api:** clarify expiration date generation in card new and renew params ([053c93d](https://github.com/lithic-com/lithic-go/commit/053c93dfd470774c2c941d888adad4cecec18d7a))
* **types:** clarify event_tokens and transaction_token fields in SettlementDetail ([6f03787](https://github.com/lithic-com/lithic-go/commit/6f0378773c39af476d33c2e6f8b632e416b6f7ff))

## 0.108.0 (2026-04-20)

Full Changelog: [v0.107.0...v0.108.0](https://github.com/lithic-com/lithic-go/compare/v0.107.0...v0.108.0)

### Features

* **api:** add card_authorization.challenge_response webhook event ([0a89349](https://github.com/lithic-com/lithic-go/commit/0a89349b0d44982e335d908911072ca2da783a67))
* **api:** Add card/account/business account signals endpoints and behavioral rule attributes ([0ac9da9](https://github.com/lithic-com/lithic-go/commit/0ac9da911293f3692a9add359a529ab5d8aaf667))
* **api:** add set_verification_method to external_bank_accounts ([b261845](https://github.com/lithic-com/lithic-go/commit/b26184544acb446a365febe90e6ca8c36318d4f1))

## 0.107.0 (2026-04-13)

Full Changelog: [v0.106.0...v0.107.0](https://github.com/lithic-com/lithic-go/compare/v0.106.0...v0.107.0)

### Features

* **api:** add CARD_DECLINE_COUNT enum values to authrulev2 conditions ([8759cfc](https://github.com/lithic-com/lithic-go/commit/8759cfc8ca5dff9043be4e4af2fa7632a53e61b5))
* **api:** add DELINQUENT substatus to financial_account update status ([f1a6dfb](https://github.com/lithic-com/lithic-go/commit/f1a6dfbbde4bcedef9f256ee49114b74bf874765))
* **api:** add interchange/chargeback/provisional_credit_account to financial account types ([fa89cb1](https://github.com/lithic-com/lithic-go/commit/fa89cb1fce5a47e3f48e145010615179401ee7eb))
* **api:** add override_company_name parameter to payment method attributes ([f024ccf](https://github.com/lithic-com/lithic-go/commit/f024ccf225bf006f718ef9103a9d319426726d24))
* **api:** add statement_totals field to Statement and ParsedWebhookEvent ([86a1180](https://github.com/lithic-com/lithic-go/commit/86a118046d214fa8d55c577895e7e2545b3a49ae))
* **api:** add transaction_token field to auth rule v2 list results responses ([e333632](https://github.com/lithic-com/lithic-go/commit/e333632d9338f3ae8fecc4be7d69fc6e1622bce5))
* **api:** add transaction_token field to authrulev2 stats examples ([805c6c8](https://github.com/lithic-com/lithic-go/commit/805c6c8296d2741dabf51c3735bf7fd157cec1cd))
* **api:** remove Interchange/Chargeback from financial account and webhook event types ([1a8f9e9](https://github.com/lithic-com/lithic-go/commit/1a8f9e97f616dd3faebe5f64a91fa9feb09b76f6))
* **internal:** support comma format in multipart form encoding ([26a774a](https://github.com/lithic-com/lithic-go/commit/26a774a9c25330574338e45365f59d662a367309))


### Bug Fixes

* better respect format tags from the spec ([4059511](https://github.com/lithic-com/lithic-go/commit/4059511757fb2d9ce2b339a454c94053546f6c93))
* prevent duplicate ? in query params ([0e82833](https://github.com/lithic-com/lithic-go/commit/0e828338bd69d2f4cd415e3391ed970364c6623c))
* **types:** generate shared enum types that are not referenced by other schemas ([13bae12](https://github.com/lithic-com/lithic-go/commit/13bae12ec49babb0938a36ec938810f59308765c))
* **types:** make credit_product_token optional in Statement/ParsedWebhookEvent ([f81eb76](https://github.com/lithic-com/lithic-go/commit/f81eb765113103141f9c853d21e78806ff6da86f))
* **types:** remove hostname, make fields required in authorization webhook card ([7e05474](https://github.com/lithic-com/lithic-go/commit/7e054748be4068cbf70b82d680c21fafaeb691fb))


### Chores

* **api:** [breaking] remove deprecated fields from authrulev2 report stats ([532c764](https://github.com/lithic-com/lithic-go/commit/532c764f22f84f0600a05e98de93bf4e680dad8c))
* **ci:** skip lint on metadata-only changes ([6ed7c0b](https://github.com/lithic-com/lithic-go/commit/6ed7c0b6f1494713141eef20f3604ff810d80aeb))
* **ci:** support opting out of skipping builds on metadata-only commits ([7e2b69b](https://github.com/lithic-com/lithic-go/commit/7e2b69b86ee78bc42aa83997a54617479326d299))
* remove unnecessary error check for url parsing ([de3a8c0](https://github.com/lithic-com/lithic-go/commit/de3a8c080acc16dd3ff32f6c08e5ed94e3d02f96))


### Documentation

* **api:** update nature_of_business and qr_code_url parameter descriptions ([0696488](https://github.com/lithic-com/lithic-go/commit/0696488eeb1fc5a2bbcfdda190d6ebcff6372ae3))
* improve examples ([06ceaad](https://github.com/lithic-com/lithic-go/commit/06ceaada0c3bfdcf0d3653d4e1b38765485e387d))
* update examples ([2df6a20](https://github.com/lithic-com/lithic-go/commit/2df6a208627d9a1d4fb093b3ee1bd19fc7ae82c7))

## 0.106.0 (2026-03-23)

Full Changelog: [v0.105.0...v0.106.0](https://github.com/lithic-com/lithic-go/compare/v0.105.0...v0.106.0)

### Features

* **api:** add card_age/account_age attributes to auth rule conditions ([ed54e79](https://github.com/lithic-com/lithic-go/commit/ed54e791d18023fc45334cd4ae829c473aed0716))
* **api:** add override_company_name parameter to external payments ([cc38aac](https://github.com/lithic-com/lithic-go/commit/cc38aacabb40b58028f5def7704aa82b3306e567))
* **api:** add service location fields to Merchant and auth rule conditions ([699d7c4](https://github.com/lithic-com/lithic-go/commit/699d7c4e8dbd9d317a5ac88ae3a183c45c00483d))


### Chores

* **internal:** switch mock server from steady to prism ([e7c13bc](https://github.com/lithic-com/lithic-go/commit/e7c13bc2d6696877630d50cdccd0504621aec819))
* **internal:** update gitignore ([91aabf6](https://github.com/lithic-com/lithic-go/commit/91aabf6d7fe4250b155cbfa73d7c7b53277a6c05))
* **tests:** bump steady to v0.19.4 ([688f938](https://github.com/lithic-com/lithic-go/commit/688f9383ebee6db521b5ca497d01ef2a3fdb31d6))
* **tests:** bump steady to v0.19.5 ([550512e](https://github.com/lithic-com/lithic-go/commit/550512e81bba7e374ed29928fda91c3785241348))
* **tests:** bump steady to v0.19.6 ([1162a97](https://github.com/lithic-com/lithic-go/commit/1162a979d8ef9d3352378ff11697824a8ad14af3))


### Documentation

* **api:** update nature_of_business and qr_code_url param descriptions ([0be7e9e](https://github.com/lithic-com/lithic-go/commit/0be7e9e82c7f28cbf50d40a8fc60419f247fda44))


### Refactors

* **tests:** switch from prism to steady ([7f662a6](https://github.com/lithic-com/lithic-go/commit/7f662a6ea3fe38feb27c44ae70eaae9f6e7a15c7))

## 0.105.0 (2026-03-17)

Full Changelog: [v0.104.0...v0.105.0](https://github.com/lithic-com/lithic-go/compare/v0.104.0...v0.105.0)

### Features

* **api:** add remittance_information to payment method attributes ([a95ce34](https://github.com/lithic-com/lithic-go/commit/a95ce34d916aa156881965702ca2a126c5855574))


### Bug Fixes

* **types:** make address/dob/email/government_id optional in KYB_DELEGATED individuals ([3a5f4b7](https://github.com/lithic-com/lithic-go/commit/3a5f4b75969652ad99580491e55b7a98441a09c4))


### Chores

* **internal:** tweak CI branches ([81664c2](https://github.com/lithic-com/lithic-go/commit/81664c2a72441f49481dc9e71bf6fdd9a9145086))


### Documentation

* **api:** add pdf to supported file types in account holder document upload ([9dfe6be](https://github.com/lithic-com/lithic-go/commit/9dfe6be8856a1e305acf8605ec1b7a84667d367c))

## 0.104.0 (2026-03-16)

Full Changelog: [v0.103.0...v0.104.0](https://github.com/lithic-com/lithic-go/compare/v0.103.0...v0.104.0)

### Features

* **api:** add ACH_RECEIPT_RELEASED_EARLY event type to payment ([01369fc](https://github.com/lithic-com/lithic-go/commit/01369fce4429ca5c4e817ee962d81b52104749f2))
* **api:** add EARLY_DIRECT_DEPOSIT_FLOAT enum to financial_account/webhook types ([59520dc](https://github.com/lithic-com/lithic-go/commit/59520dc2818e5263cb0ecc28f490512cfd5d8fa7))
* **api:** add event_subtype field to statement line items ([63662d9](https://github.com/lithic-com/lithic-go/commit/63662d93e6de30f10fd44fae05828dd564994da1))
* **api:** add excluded_account_tokens to auth rule V2 ([e6c9931](https://github.com/lithic-com/lithic-go/commit/e6c9931ef6000ee35b6d460bfb836f7e11cae082))
* **api:** add loan_tape_date field to statement line items ([3541af2](https://github.com/lithic-com/lithic-go/commit/3541af2ba10925f9e6a96a0c4bb690d8e314b63c))
* **api:** add penalty_rates field to interest tier schedule ([04fa775](https://github.com/lithic-com/lithic-go/commit/04fa775981ff4dd06e13fd14d554eae75183793e))
* **api:** add typescript code rules, rule features, draft state tracking to auth rules ([afc0dbb](https://github.com/lithic-com/lithic-go/commit/afc0dbbde29def1384a6b269c706b7b7942c614a))
* **api:** add versions field to auth rule v2 daily statistics response ([5d21ea4](https://github.com/lithic-com/lithic-go/commit/5d21ea481c8da027c2f52e9b191711ab611ee176))
* **api:** add WIRE category, wire transfer event types, remove remittance_information ([94306dd](https://github.com/lithic-com/lithic-go/commit/94306ddbbcdaca780abf91522527c0cc4b1c0f0b))


### Bug Fixes

* **api:** [breaking] unify webhook schemas for digital_wallet.tokenization_approval_request webhooks ([854f1ab](https://github.com/lithic-com/lithic-go/commit/854f1ab073691fbfb4dd8760f6265a98c4f0dd82))
* **types:** remove auth_rule_token, require end/start in backtest simulation parameters ([db127f3](https://github.com/lithic-com/lithic-go/commit/db127f3f4b121b636d4d1589ede2003fc8ca38d3))


### Chores

* **internal:** codegen related update ([636d523](https://github.com/lithic-com/lithic-go/commit/636d5237a6d38f1e365a501bb61b926bec9c47be))
* **internal:** codegen related update ([263a0a9](https://github.com/lithic-com/lithic-go/commit/263a0a94985fc759c6c25e2f522421a8e8287830))
* **internal:** codegen related update ([3b62530](https://github.com/lithic-com/lithic-go/commit/3b6253065cc4f358e4e27a3816025fd8d45f5e6a))
* **internal:** codegen related update ([41f596e](https://github.com/lithic-com/lithic-go/commit/41f596e0c528be81a7c306be8d612fa341d339e1))
* **internal:** codegen related update ([e7aa352](https://github.com/lithic-com/lithic-go/commit/e7aa3529507f81ac222c2dc1ed1c69e83231d2d9))
* **internal:** regenerate SDK with no functional changes ([c5d97e0](https://github.com/lithic-com/lithic-go/commit/c5d97e04ef3eb9f1d0ae730a65030939f4960ad8))


### Documentation

* add MCP server integration guide to README ([1959006](https://github.com/lithic-com/lithic-go/commit/195900619b8ae5dc86f5fb768c8f9d252cf8c03e))
* **api:** update dispute method and parameter descriptions ([79b55db](https://github.com/lithic-com/lithic-go/commit/79b55dbf1709cfc6d41ea18126164605f61032a5))
* **internal:** remove MCP server section from README ([d58f672](https://github.com/lithic-com/lithic-go/commit/d58f6722f4e946ece344abc5d9e60a05e78643dc))

## 0.103.0 (2026-03-05)

Full Changelog: [v0.102.0...v0.103.0](https://github.com/lithic-com/lithic-go/compare/v0.102.0...v0.103.0)

### Features

* **api:** add action_counts to rule performance reports and code to authorization actions ([3849aa1](https://github.com/lithic-com/lithic-go/commit/3849aa146493f2cfd3f6910c177eb79cfc6de64e))
* **api:** Add Hold API for financial account fund reservations ([df3e831](https://github.com/lithic-com/lithic-go/commit/df3e8318e5e5dc1a5f0ec915ee37640325cc4b8f))
* **api:** Remove deprecated beneficial owner entities field ([d22040a](https://github.com/lithic-com/lithic-go/commit/d22040adc5a5ecc609c9de050221018bf0c11b1f))


### Chores

* **internal:** codegen related update ([28e50ec](https://github.com/lithic-com/lithic-go/commit/28e50ec8bf3b645740df3e8496b2394c3f1df137))
* **internal:** codegen related update ([d17b62a](https://github.com/lithic-com/lithic-go/commit/d17b62a3c47830f7d5e7c28d23fc52d11abb7efd))

## 0.102.0 (2026-02-27)

Full Changelog: [v0.101.0...v0.102.0](https://github.com/lithic-com/lithic-go/compare/v0.101.0...v0.102.0)

### Features

* **api:** Add account holder entity endpoints ([43c3d59](https://github.com/lithic-com/lithic-go/commit/43c3d594f43a5e87349e6f8665e5d362e4d11765))
* **api:** Add INTEREST_AND_FEES_PAUSED substatus to financial account ([70c7dc8](https://github.com/lithic-com/lithic-go/commit/70c7dc8bb49e001f8794e0aee6f622fddbfd4ee8))
* **api:** Expose MIL interest schedules and loan tape configuration endpoints ([54ff6be](https://github.com/lithic-com/lithic-go/commit/54ff6be18033f493337483802b79acca9bb645b7))


### Bug Fixes

* allow canceling a request while it is waiting to retry ([43c5488](https://github.com/lithic-com/lithic-go/commit/43c548833bade683398375bc566dceb51503564a))
* **api:** Correct token_metadata field name in tokenization.approval_request schema ([04d1ff9](https://github.com/lithic-com/lithic-go/commit/04d1ff9b22452947ef5ed284f2c88b5d654a3342))


### Chores

* **internal:** move custom custom `json` tags to `api` ([9f7193b](https://github.com/lithic-com/lithic-go/commit/9f7193b39d1b62246b1431db84cb68fea9873cc2))
* update mock server docs ([1308e26](https://github.com/lithic-com/lithic-go/commit/1308e266f3b1170fe3dcf48fe1b9466a87c60c32))


### Documentation

* Remove CONDITIONAL_BLOCK from docs ([3560e08](https://github.com/lithic-com/lithic-go/commit/3560e08cc02151034ddd099652a4e58a78a98283))

## 0.101.0 (2026-02-18)

Full Changelog: [v0.100.0...v0.101.0](https://github.com/lithic-com/lithic-go/compare/v0.100.0...v0.101.0)

### Features

* **api:** Add /v2/auth_rules/results endpoint for listing rule evaluation data ([8514a07](https://github.com/lithic-com/lithic-go/commit/8514a07f988e85e4ab815e3d5545b7be71da4890))
* **api:** Add amounts object to ASA request ([66f4fe0](https://github.com/lithic-com/lithic-go/commit/66f4fe022bb16dc4f3343663bed94a827de6490b))
* **api:** Add hold token field to book transfers ([e42a159](https://github.com/lithic-com/lithic-go/commit/e42a159a2e1e164c9f590000e0a9664af34c713e))
* **api:** Add naics_code to account holder requests/responses ([2a4cbcc](https://github.com/lithic-com/lithic-go/commit/2a4cbccecab734c25ab1714bf65bfd598614540f))
* **api:** Add network specific wallet recommendation reasons ([53243ce](https://github.com/lithic-com/lithic-go/commit/53243ce1e73fcf4d8dd9c5ad4286584bc439ab2c))
* **api:** Add PENDING_REVIEW status to KYB enrollment simulation ([40cddec](https://github.com/lithic-com/lithic-go/commit/40cddecf1b08ceef8ce3a762d201a3f0f272fa3e))
* **api:** Add result schemas for Authorization and Authentication (3DS) actions ([a25aeea](https://github.com/lithic-com/lithic-go/commit/a25aeea44d8ffef7c25c2996d377d1eae81d68fc))


### Bug Fixes

* **api:** Update /v2/auth_rules/results endpoint parameter naming and action types ([1e0430a](https://github.com/lithic-com/lithic-go/commit/1e0430a7d634382f64dace2abf9bbbc3fbb70fa7))
* **client:** mark request body as required ([5a82cc1](https://github.com/lithic-com/lithic-go/commit/5a82cc1a2fefcdbbd422e804a6dd443a659c4f17))
* **client:** use correct format specifier for header serialization ([f0f3f3c](https://github.com/lithic-com/lithic-go/commit/f0f3f3cec2a4ea2f8a35eb5156fce4df4d179e1a))
* fix for namespace collisions with client and resource test methods ([be4daa0](https://github.com/lithic-com/lithic-go/commit/be4daa04d07384d828ddf5d2069c67318de49cf8))


### Chores

* configure new SDK language ([d5f72b8](https://github.com/lithic-com/lithic-go/commit/d5f72b8c86fd0c0b98f89d7029e53b26363e367c))
* Enable stainless MCP in config ([ba15022](https://github.com/lithic-com/lithic-go/commit/ba15022d3e0a4093b2c211c0fa7ba1f88e12ad85))
* **internal:** codegen related update ([8cc90f1](https://github.com/lithic-com/lithic-go/commit/8cc90f114a8321233dff878d92e40d9c306c1622))
* **internal:** codegen related update ([6fb143a](https://github.com/lithic-com/lithic-go/commit/6fb143a2d9d4944efd5b53c037dd2a989d045f52))
* **internal:** codegen related update ([761d45e](https://github.com/lithic-com/lithic-go/commit/761d45e74df7db7a91c5432393f212308585897d))


### Documentation

* Fix documentation of tokenization channel and tokenization source for tokenization rules ([66b48ff](https://github.com/lithic-com/lithic-go/commit/66b48ffc88ea37075f0689a1736653d65bde2fdb))

## 0.100.0 (2026-01-27)

Full Changelog: [v0.99.0...v0.100.0](https://github.com/lithic-com/lithic-go/compare/v0.99.0...v0.100.0)

### Features

* **api:** Add card.updated event ([0344a5c](https://github.com/lithic-com/lithic-go/commit/0344a5c11c59656af3cac505a8a473c8089c22a4))
* **api:** Add idempotency key to cards POST and PATCH endpoints ([c53307f](https://github.com/lithic-com/lithic-go/commit/c53307f891882c0bb333d723ad7d80f3bf4cab8a))
* **api:** Add merchant location fields to simulator endpoints ([e81f66b](https://github.com/lithic-com/lithic-go/commit/e81f66bc875fad3f5a806c560afa69adb4a4c9da))
* **api:** Add tags field to card transactions ([527b9b7](https://github.com/lithic-com/lithic-go/commit/527b9b739a83351f66a0f94e6591ac2905582708))
* **api:** make filter optional for Spend Velocity Auth Rules ([b987bc0](https://github.com/lithic-com/lithic-go/commit/b987bc05fc1a7610e217fbff2fb2118330799a22))


### Bug Fixes

* **api:** Correct field name from ach_hold__period to ach_hold_period ([e676940](https://github.com/lithic-com/lithic-go/commit/e67694071f100690aa25b98877250c0ac56be3cc))
* **api:** mark AppleWebPushProvisioningResponse fields required ([a0fa5cb](https://github.com/lithic-com/lithic-go/commit/a0fa5cb28ab6ce0def37fe2168952d161f44306a))
* **api:** rename WIRE_DRAWDOWN_REQUEST to WIRE_INBOUND_DRAWDOWN_REQUEST ([b987bc0](https://github.com/lithic-com/lithic-go/commit/b987bc05fc1a7610e217fbff2fb2118330799a22))
* **client:** invalid URL ([4e7dae0](https://github.com/lithic-com/lithic-go/commit/4e7dae0647db8c92254d85ecdddba84cbe0872e9))
* **docs:** add missing pointer prefix to api.md return types ([334e295](https://github.com/lithic-com/lithic-go/commit/334e295f64f0e1d650f9755f589f30438934097f))


### Chores

* Add spec linter for YAML and folded style multiline strings ([f51040c](https://github.com/lithic-com/lithic-go/commit/f51040c9e25cca47ca7e6d03b4601f02f528514f))
* configure new SDK language ([06ce143](https://github.com/lithic-com/lithic-go/commit/06ce14305a25ca5b8bf71817824597a2258a8db4))
* **internal:** codegen related update ([ec93032](https://github.com/lithic-com/lithic-go/commit/ec930327212131338bf3c9dc1ccc7caf4372ddd4))
* **internal:** update `actions/checkout` version ([29ed18f](https://github.com/lithic-com/lithic-go/commit/29ed18fbc43c2137e92ba04fcf69d3c74bfe6de7))
* Rework event type generation to support spec splitting ([a9a3198](https://github.com/lithic-com/lithic-go/commit/a9a3198374a71367182b91e1b34dbbd505eddd1c))


### Documentation

* Remove deprecated tag from MERCHANT_LOCKED card type ([6ab18f6](https://github.com/lithic-com/lithic-go/commit/6ab18f648377f306a5563c6fec6c3f56c9db36c9))

## 0.99.0 (2026-01-08)

Full Changelog: [v0.98.1...v0.99.0](https://github.com/lithic-com/lithic-go/compare/v0.98.1...v0.99.0)

### Features

* **api:** Add card state attribute to tokenization rules ([d2a631a](https://github.com/lithic-com/lithic-go/commit/d2a631ab05d150bdb92e64b9852e7d2cac0ac2c4))
* **api:** Add event_type to ASA request and 3DS decisioning request ([d2a631a](https://github.com/lithic-com/lithic-go/commit/d2a631ab05d150bdb92e64b9852e7d2cac0ac2c4))
* **api:** add external_id to payment_event ([f42a314](https://github.com/lithic-com/lithic-go/commit/f42a31473d6cc020a3e7da98976258de4831883e))
* **api:** add get /v1/transfer_limits endpoint ([f42a314](https://github.com/lithic-com/lithic-go/commit/f42a31473d6cc020a3e7da98976258de4831883e))
* **api:** add post /v1/book_transfers/{book_transfer_token}/retry endpoint ([f42a314](https://github.com/lithic-com/lithic-go/commit/f42a31473d6cc020a3e7da98976258de4831883e))
* **api:** Add user defined status to ledger accounts ([d2a631a](https://github.com/lithic-com/lithic-go/commit/d2a631ab05d150bdb92e64b9852e7d2cac0ac2c4))
* **api:** add WIRE_DRAWDOWN_REQUEST transfer type ([9015ffc](https://github.com/lithic-com/lithic-go/commit/9015ffcce5361aa50cc171ce720b00adda0987ad))
* **api:** Expose Payment Allocation Details ([d2a631a](https://github.com/lithic-com/lithic-go/commit/d2a631ab05d150bdb92e64b9852e7d2cac0ac2c4))
* **api:** remove unnecessary X-Lithic-Pagination header ([9015ffc](https://github.com/lithic-com/lithic-go/commit/9015ffcce5361aa50cc171ce720b00adda0987ad))
* **api:** remove v1/aggregate_balances and related models ([da86140](https://github.com/lithic-com/lithic-go/commit/da861407f17db3494fcbece040e8b695cc4ec7f4))


### Bug Fixes

* **api:** don't mark timestamp parsing as loose when a fallback format succeeds ([78776e3](https://github.com/lithic-com/lithic-go/commit/78776e39e5470b4951dd59da77f706f18ce14861))


### Chores

* **internal:** codegen related update ([0ddba7d](https://github.com/lithic-com/lithic-go/commit/0ddba7d03aaca11c6ee445ea81ce731421ff2aeb))
* update code formatting ([d2a631a](https://github.com/lithic-com/lithic-go/commit/d2a631ab05d150bdb92e64b9852e7d2cac0ac2c4))


### Documentation

* **api:** clarify description of token /  retry_token when it serves as idempotency key ([9015ffc](https://github.com/lithic-com/lithic-go/commit/9015ffcce5361aa50cc171ce720b00adda0987ad))
* Update language for Google Web Push Provisioning docs ([d2a631a](https://github.com/lithic-com/lithic-go/commit/d2a631ab05d150bdb92e64b9852e7d2cac0ac2c4))

## 0.98.1 (2025-12-12)

Full Changelog: [v0.98.0...v0.98.1](https://github.com/lithic-com/lithic-go/compare/v0.98.0...v0.98.1)

### Bug Fixes

* **api:** include schema and base URL in GetEmbedURL ([09f2a83](https://github.com/lithic-com/lithic-go/commit/09f2a83e006afa2339f0dd388c564779e1dc0511))

## 0.98.0 (2025-12-10)

Full Changelog: [v0.97.0...v0.98.0](https://github.com/lithic-com/lithic-go/compare/v0.97.0...v0.98.0)

### Features

* **api:** add bulk card creation APIs ([b9b6d6f](https://github.com/lithic-com/lithic-go/commit/b9b6d6fe2126d1e0eedfaa77a5c29ffe2b7831a8))
* **api:** Add event_streams to auth rules APIs ([e8956cb](https://github.com/lithic-com/lithic-go/commit/e8956cb7728230b222c4b8e25bab944f476a3436))
* **api:** add Google WPP to SDKs ([884c10a](https://github.com/lithic-com/lithic-go/commit/884c10a5f163eba876ddbf4edfc07894461a1f9a))
* **api:** add IS_AFTER / IS_BEFORE operators to Auth Rule APIs ([884c10a](https://github.com/lithic-com/lithic-go/commit/884c10a5f163eba876ddbf4edfc07894461a1f9a))
* **api:** Add new fee types ([e8956cb](https://github.com/lithic-com/lithic-go/commit/e8956cb7728230b222c4b8e25bab944f476a3436))
* **api:** Add optional ach_hold_period ([e8956cb](https://github.com/lithic-com/lithic-go/commit/e8956cb7728230b222c4b8e25bab944f476a3436))
* **api:** add WALLET_RECOMMENDATION_REASONS attribute for tokenization rules ([2a11b16](https://github.com/lithic-com/lithic-go/commit/2a11b1659b3ba327c5a3dc6232b3171ff211bb1c))
* **api:** add webhook schemas to SDKs - add parse and parse_unsafe ([ff840e9](https://github.com/lithic-com/lithic-go/commit/ff840e9306eeed31ccd58c477f5f8286399af3e2))
* **api:** provide a unified model for AuthRule ([2a11b16](https://github.com/lithic-com/lithic-go/commit/2a11b1659b3ba327c5a3dc6232b3171ff211bb1c))
* **api:** support event_streams in auth_rules list endpoint ([8e9cc3c](https://github.com/lithic-com/lithic-go/commit/8e9cc3c7ef4bdcf3c1de9e6e72922feee2792032))


### Bug Fixes

* **api:** extract several common types to reduce duplication ([b9b6d6f](https://github.com/lithic-com/lithic-go/commit/b9b6d6fe2126d1e0eedfaa77a5c29ffe2b7831a8))
* **api:** fix examples in spec that were not fully valid ([2a11b16](https://github.com/lithic-com/lithic-go/commit/2a11b1659b3ba327c5a3dc6232b3171ff211bb1c))
* **api:** make certain payoff fields nullable ([2a11b16](https://github.com/lithic-com/lithic-go/commit/2a11b1659b3ba327c5a3dc6232b3171ff211bb1c))
* **mcp:** correct code tool API endpoint ([174ec9e](https://github.com/lithic-com/lithic-go/commit/174ec9e1fa53e8b700a437ec864f135f1ca89e5a))
* rename param to avoid collision ([6f48a03](https://github.com/lithic-com/lithic-go/commit/6f48a036f88939f79d8111d840c491763044dcac))


### Chores

* elide duplicate aliases ([829889f](https://github.com/lithic-com/lithic-go/commit/829889fb8e62be7cce0405f30d2ddd3918ae374b))
* **internal:** codegen related update ([c2d4254](https://github.com/lithic-com/lithic-go/commit/c2d4254cb85fb5376b30753cb5816d2e2550675c))
* **internal:** codegen related update ([70d9a3d](https://github.com/lithic-com/lithic-go/commit/70d9a3dd440e1693c67cd4b355e2837be01df3c4))
* replace custom webhook signature verification with standardwebhooks ([ff840e9](https://github.com/lithic-com/lithic-go/commit/ff840e9306eeed31ccd58c477f5f8286399af3e2))
* revert some unnecessary custom code ([89da376](https://github.com/lithic-com/lithic-go/commit/89da3762a1cebcfa181fecdfe910ef60834c3360))


### Documentation

* **api:** clarify error 422 for 3DS challenge response ([884c10a](https://github.com/lithic-com/lithic-go/commit/884c10a5f163eba876ddbf4edfc07894461a1f9a))

## 0.97.0 (2025-11-20)

Full Changelog: [v0.96.1...v0.97.0](https://github.com/lithic-com/lithic-go/compare/v0.96.1...v0.97.0)

### Features

* **api:** Add Payoff Details ([7c60f38](https://github.com/lithic-com/lithic-go/commit/7c60f381d8db19db8ec899fc380b07b3b62c4d61))


### Bug Fixes

* **api:** Modify return type of returns API to payment-transaction ([7c60f38](https://github.com/lithic-com/lithic-go/commit/7c60f381d8db19db8ec899fc380b07b3b62c4d61))

## 0.96.1 (2025-11-18)

Full Changelog: [v0.96.0...v0.96.1](https://github.com/lithic-com/lithic-go/compare/v0.96.0...v0.96.1)

### Bug Fixes

* **client:** correctly specify Accept header with */* instead of empty ([008026d](https://github.com/lithic-com/lithic-go/commit/008026da0b5c0b7bad2f8d5d1e2a19722f904e12))

## 0.96.0 (2025-11-13)

Full Changelog: [v0.95.0...v0.96.0](https://github.com/lithic-com/lithic-go/compare/v0.95.0...v0.96.0)

### Features

* **api:** add disputes V2 endpoints ([9b75696](https://github.com/lithic-com/lithic-go/commit/9b756967728bea18ec1ccaa576a17c94085d904c))
* **api:** add payment_details ([fc4261b](https://github.com/lithic-com/lithic-go/commit/fc4261b057837c2f9087dfe8b85d7560befa5b20))
* **api:** add return payment method ([9b75696](https://github.com/lithic-com/lithic-go/commit/9b756967728bea18ec1ccaa576a17c94085d904c))
* **api:** add Tokenization and ACH Rules ([9b75696](https://github.com/lithic-com/lithic-go/commit/9b756967728bea18ec1ccaa576a17c94085d904c))
* **api:** add unpause external_bank_accounts API method ([9b75696](https://github.com/lithic-com/lithic-go/commit/9b756967728bea18ec1ccaa576a17c94085d904c))
* **api:** deprecate auth rule apply endpoint and fix several schemas ([d2978d9](https://github.com/lithic-com/lithic-go/commit/d2978d94b65315cb4081283f6738d865461db215))
* **api:** extract some common schemas into models ([9b75696](https://github.com/lithic-com/lithic-go/commit/9b756967728bea18ec1ccaa576a17c94085d904c))
* **api:** new fields in Statements APIs ([176cd0f](https://github.com/lithic-com/lithic-go/commit/176cd0f34a8627b955655187310e5ff811b49071))
* **api:** re-add rules metadata to tokenization events ([a7fe2bd](https://github.com/lithic-com/lithic-go/commit/a7fe2bd5daefaa0781b13cd267d9ec946153624d))
* **api:** remove deprecated fields from Cardholder Authentication object ([a7fe2bd](https://github.com/lithic-com/lithic-go/commit/a7fe2bd5daefaa0781b13cd267d9ec946153624d))


### Bug Fixes

* **api:** adjust Auth Rules spec for better SDK structure ([a7fe2bd](https://github.com/lithic-com/lithic-go/commit/a7fe2bd5daefaa0781b13cd267d9ec946153624d))
* **api:** change allowed phone number length from 18 to 16 ([9b75696](https://github.com/lithic-com/lithic-go/commit/9b756967728bea18ec1ccaa576a17c94085d904c))
* **api:** fix oneOf -&gt; anyOf in account holder update ([fc4261b](https://github.com/lithic-com/lithic-go/commit/fc4261b057837c2f9087dfe8b85d7560befa5b20))
* **api:** fixing spec for Tokenizations and Enhanced data ([176cd0f](https://github.com/lithic-com/lithic-go/commit/176cd0f34a8627b955655187310e5ff811b49071))
* **api:** mark certain optional fields as nullable ([9b75696](https://github.com/lithic-com/lithic-go/commit/9b756967728bea18ec1ccaa576a17c94085d904c))


### Chores

* **api:** adds support for new ACH_RECEIPT_RELEASED event ([32a90ab](https://github.com/lithic-com/lithic-go/commit/32a90ab31f5a632ed4c6926e32e9a4e32a0e9c25))

## 0.95.0 (2025-10-23)

Full Changelog: [v0.94.0...v0.95.0](https://github.com/lithic-com/lithic-go/compare/v0.94.0...v0.95.0)

### Features

* **api:** updates to Auth Rules and Card provisioning ([f5f27e7](https://github.com/lithic-com/lithic-go/commit/f5f27e79216ff6ae31f3b7cb1137e954d3f672dd))

## 0.94.0 (2025-10-08)

Full Changelog: [v0.93.0...v0.94.0](https://github.com/lithic-com/lithic-go/compare/v0.93.0...v0.94.0)

### Features

* **api:** adds support for Auto-Collections ([bfe4ee4](https://github.com/lithic-com/lithic-go/commit/bfe4ee4e86904ba76ffbd1e0d4b2cb6a5bfe1479))

## 0.93.0 (2025-09-30)

Full Changelog: [v0.92.2...v0.93.0](https://github.com/lithic-com/lithic-go/compare/v0.92.2...v0.93.0)

### Features

* **api:** adds support for Auth Rule features ([a270e40](https://github.com/lithic-com/lithic-go/commit/a270e40e5da87efd6a2a39be978850b6645f325d))

## 0.92.2 (2025-09-25)

Full Changelog: [v0.92.1...v0.92.2](https://github.com/lithic-com/lithic-go/compare/v0.92.1...v0.92.2)

### Bug Fixes

* bugfix for setting JSON keys with special characters ([9fb6ed1](https://github.com/lithic-com/lithic-go/commit/9fb6ed1dfec6867ff5f7bf30730cc8448d6d4f09))


### Chores

* do not install brew dependencies in ./scripts/bootstrap by default ([ac3b6b2](https://github.com/lithic-com/lithic-go/commit/ac3b6b2ca61321fdb3562d1b98d4f42f022d07ef))
* **docs:** small updates to doc strings on a few endpoints ([c639449](https://github.com/lithic-com/lithic-go/commit/c639449af799c1077c7e47150f6a5150a696e1f6))

## 0.92.1 (2025-09-19)

Full Changelog: [v0.92.0...v0.92.1](https://github.com/lithic-com/lithic-go/compare/v0.92.0...v0.92.1)

### Bug Fixes

* use slices.Concat instead of sometimes modifying r.Options ([ae18989](https://github.com/lithic-com/lithic-go/commit/ae189892f33a295d272a1c17e47da71bf84941f9))


### Chores

* bump minimum go version to 1.22 ([0c2412e](https://github.com/lithic-com/lithic-go/commit/0c2412ef8bea7b62d082f77357935e2c103761be))
* update more docs for 1.22 ([426ebb4](https://github.com/lithic-com/lithic-go/commit/426ebb4a222a1671600d7c4aafbe203d855928d8))

## 0.92.0 (2025-09-10)

Full Changelog: [v0.91.0...v0.92.0](https://github.com/lithic-com/lithic-go/compare/v0.91.0...v0.92.0)

### Features

* **api:** rename endpoint ([50d76dd](https://github.com/lithic-com/lithic-go/commit/50d76dda16f596458a5e05f84b2aa718d04899ef))

## 0.91.0 (2025-09-09)

Full Changelog: [v0.90.0...v0.91.0](https://github.com/lithic-com/lithic-go/compare/v0.90.0...v0.91.0)

### Features

* **api:** adds support for unpauseing external bank accounts ([fb6e255](https://github.com/lithic-com/lithic-go/commit/fb6e255516bbab9c64f827b220c411c8b6fd88af))

## 0.90.0 (2025-09-03)

Full Changelog: [v0.89.2...v0.90.0](https://github.com/lithic-com/lithic-go/compare/v0.89.2...v0.90.0)

### Features

* **api:** adds support for delegated KYB onboarding and more device details in 3DS Authentications ([70a2e68](https://github.com/lithic-com/lithic-go/commit/70a2e680b52c8bc366a5f628ca7d2caed5982a8b))

## 0.89.2 (2025-09-03)

Full Changelog: [v0.89.1...v0.89.2](https://github.com/lithic-com/lithic-go/compare/v0.89.1...v0.89.2)

### Bug Fixes

* remove null from release please manifest ([f358d4c](https://github.com/lithic-com/lithic-go/commit/f358d4c7b879a0031987b1e317567fdf3312f67b))
* use release please annotations on more places ([d918998](https://github.com/lithic-com/lithic-go/commit/d918998ab927613d18db59e53f472725d64d3cf0))

## 0.89.1 (2025-08-28)

Full Changelog: [v0.89.0...v0.89.1](https://github.com/lithic-com/lithic-go/compare/v0.89.0...v0.89.1)

### Bug Fixes

* close body before retrying ([a6d73ff](https://github.com/lithic-com/lithic-go/commit/a6d73ff17502d4ba126cf24752feb40a6423827d))

## 0.89.0 (2025-08-18)

Full Changelog: [v0.88.0...v0.89.0](https://github.com/lithic-com/lithic-go/compare/v0.88.0...v0.89.0)

### Features

* **api:** adds Event types for additional API resources ([96dfa46](https://github.com/lithic-com/lithic-go/commit/96dfa4634c2750ac466454bcf4bd40d8c9aa7d3c))

## 0.88.0 (2025-08-13)

Full Changelog: [v0.87.0...v0.88.0](https://github.com/lithic-com/lithic-go/compare/v0.87.0...v0.88.0)

### Features

* **api:** adds detailed 3DS challenge statuses ([166f077](https://github.com/lithic-com/lithic-go/commit/166f077c27f74b0c637e3b16c52e4314fed53ec3))
* **client:** support optional json html escaping ([20b2acc](https://github.com/lithic-com/lithic-go/commit/20b2acc917201a08331026c6014c6d63ebce37a7))


### Chores

* **internal:** update comment in script ([aa4c921](https://github.com/lithic-com/lithic-go/commit/aa4c92111f75c45e2e2375c01584d49ff0993520))
* update @stainless-api/prism-cli to v5.15.0 ([48914fb](https://github.com/lithic-com/lithic-go/commit/48914fb71e2156c1c2e4fadb91da37e6fbdc082d))

## 0.87.0 (2025-08-04)

Full Changelog: [v0.86.0...v0.87.0](https://github.com/lithic-com/lithic-go/compare/v0.86.0...v0.87.0)

### Features

* **api:** adds new Account Activity API ([9e3f757](https://github.com/lithic-com/lithic-go/commit/9e3f757cd46626e20dd0f2b855d2dbe903537aa2))

## 0.86.0 (2025-07-28)

Full Changelog: [v0.85.0...v0.86.0](https://github.com/lithic-com/lithic-go/compare/v0.85.0...v0.86.0)

### Features

* **api:** updates Transaction retrieve response to match API ([890f46b](https://github.com/lithic-com/lithic-go/commit/890f46bf7df7b24940186d3dc59b85e45ae5fc0c))

## 0.85.0 (2025-07-23)

Full Changelog: [v0.84.1...v0.85.0](https://github.com/lithic-com/lithic-go/compare/v0.84.1...v0.85.0)

### Features

* **api:** adds new Auth Rules Scope and Settlement Details type ([ec60225](https://github.com/lithic-com/lithic-go/commit/ec60225d2337da3e87807e71e1d2e151c647f24b))

## 0.84.1 (2025-07-21)

Full Changelog: [v0.84.0...v0.84.1](https://github.com/lithic-com/lithic-go/compare/v0.84.0...v0.84.1)

### Bug Fixes

* **client:** process custom base url ahead of time ([9e4e46f](https://github.com/lithic-com/lithic-go/commit/9e4e46f8e187b0b95bf4ca3c27d590db2e98d97e))


### Chores

* **docs:** update Account Holder deprecation formatting ([f041186](https://github.com/lithic-com/lithic-go/commit/f041186ca233cbf7cb0ce3f6d070ebd0b35b0eb3))

## 0.84.0 (2025-07-18)

Full Changelog: [v0.83.0...v0.84.0](https://github.com/lithic-com/lithic-go/compare/v0.83.0...v0.84.0)

### Features

* **api:** adds Network Programs and Account/Card Sub-statuses ([e64b3c3](https://github.com/lithic-com/lithic-go/commit/e64b3c3fc65f96363a9a9b7d2d95fb8e8f11fc13))


### Bug Fixes

* Remove invalid type references in VelocityLimitParamsPeriodWindow union ([e61a9c2](https://github.com/lithic-com/lithic-go/commit/e61a9c2ef85d84f053c98053ed2812fa2036e8c9))


### Chores

* **internal:** fix lint script for tests ([44efcfe](https://github.com/lithic-com/lithic-go/commit/44efcfe371369e5f11af243f59b4905ee0b1cb37))
* lint tests ([d08e1ec](https://github.com/lithic-com/lithic-go/commit/d08e1ec06ced51838de8ae4c0518e25b88f108d2))
* lint tests in subpackages ([9c70704](https://github.com/lithic-com/lithic-go/commit/9c707043dba73e7912b82287d82f4eda843df1ac))

## 0.83.0 (2025-07-03)

Full Changelog: [v0.82.0...v0.83.0](https://github.com/lithic-com/lithic-go/compare/v0.82.0...v0.83.0)

### Features

* **api:** api update ([d626260](https://github.com/lithic-com/lithic-go/commit/d6262600781baf03b58e55dec6d4d095dea57c80))
* **api:** api update ([b956295](https://github.com/lithic-com/lithic-go/commit/b9562955d2661a1568b0a0292cbc66728ae78a69))

## 0.82.0 (2025-07-02)

Full Changelog: [v0.81.0...v0.82.0](https://github.com/lithic-com/lithic-go/compare/v0.81.0...v0.82.0)

### Features

* **api:** add models for merchant_lock_parameters and conditional_3ds_action_parameters ([4af0ff2](https://github.com/lithic-com/lithic-go/commit/4af0ff261e0e216e921289789a8241c2ac7c152c))
* **api:** api update ([d7fd3b6](https://github.com/lithic-com/lithic-go/commit/d7fd3b6e1ae20c912ebe2d7da17027caed351b8e))


### Chores

* **ci:** only run for pushes and fork pull requests ([8c5c5c5](https://github.com/lithic-com/lithic-go/commit/8c5c5c511ce61f4bc95c574fc65a3f50321dd8ce))

## 0.81.0 (2025-06-27)

Full Changelog: [v0.80.1...v0.81.0](https://github.com/lithic-com/lithic-go/compare/v0.80.1...v0.81.0)

### Features

* **api:** introduce dedicated model for SpendLimitDuration ([7b3838e](https://github.com/lithic-com/lithic-go/commit/7b3838e4ca589b9c3857f038e9a293d7b0536c00))


### Bug Fixes

* don't try to deserialize as json when ResponseBodyInto is []byte ([ef36797](https://github.com/lithic-com/lithic-go/commit/ef3679747269f83a32013ad86004d90265650730))


### Chores

* **internal:** manual updates ([f10c8dc](https://github.com/lithic-com/lithic-go/commit/f10c8dc233cb4f407753e5aa22c3b20416fdc5d7))

## 0.80.1 (2025-06-27)

Full Changelog: [v0.80.0...v0.80.1](https://github.com/lithic-com/lithic-go/compare/v0.80.0...v0.80.1)

### Bug Fixes

* **pagination:** check if page data is empty in GetNextPage ([8a2b637](https://github.com/lithic-com/lithic-go/commit/8a2b637516190ad244ec0fa1c33cee3955c5b52f))

## 0.80.0 (2025-06-26)

Full Changelog: [v0.79.0...v0.80.0](https://github.com/lithic-com/lithic-go/compare/v0.79.0...v0.80.0)

### Features

* **client:** adds support for on-demand Auth Rule Performance Reports ([2dc23fa](https://github.com/lithic-com/lithic-go/commit/2dc23fae2e661ca0362c1e1d4341b9bd7919c1b6))

## 0.79.0 (2025-06-20)

Full Changelog: [v0.78.0...v0.79.0](https://github.com/lithic-com/lithic-go/compare/v0.78.0...v0.79.0)

### Features

* **api:** add CLOSED account state option and UNVERIFIED verification method ([1106e29](https://github.com/lithic-com/lithic-go/commit/1106e29df2648172730bc56341706dfdbd31821e))
* **client:** add debug log helper ([8da37b4](https://github.com/lithic-com/lithic-go/commit/8da37b4b0a2de149703d961dc7002616fb4b630d))
* **client:** adds endpoint to register an account number on a Financial Account ([8917aeb](https://github.com/lithic-com/lithic-go/commit/8917aeb222e9c69f5f3d6cf729bd146167152855))
* **client:** adds support for 3DS to Auth Rules ([37afe17](https://github.com/lithic-com/lithic-go/commit/37afe17532a7b6710855eda29875a8fbd2d9d63d))


### Chores

* **api:** mark some methods as deprecated ([9d06e4a](https://github.com/lithic-com/lithic-go/commit/9d06e4a5a43feccd874d2951172672bfc242b61e))
* **ci:** enable for pull requests ([13e25ed](https://github.com/lithic-com/lithic-go/commit/13e25edf26288c74571afa6aede47c761f3c1ed8))
* **docs:** grammar improvements ([e215a47](https://github.com/lithic-com/lithic-go/commit/e215a475ffe5414ee77cf1d7b647d8aebbd67d6f))
* improve devcontainer setup ([1edb00d](https://github.com/lithic-com/lithic-go/commit/1edb00df3ef8f2f2a8d4c6dfd793da5b84f8c568))
* make go mod tidy continue on error ([20d4676](https://github.com/lithic-com/lithic-go/commit/20d4676b3c0d62574fce37d1485038c43fcaef5e))

## 0.78.0 (2025-05-15)

Full Changelog: [v0.77.0...v0.78.0](https://github.com/lithic-com/lithic-go/compare/v0.77.0...v0.78.0)

### Features

* **api:** new Funding Events and Card Web Provision API's ([d8c8675](https://github.com/lithic-com/lithic-go/commit/d8c867508174aa82dc445951950427d65b79a356))
* **client:** add support for endpoint-specific base URLs in python ([958dddd](https://github.com/lithic-com/lithic-go/commit/958dddd491fda1ead9aa67844d4053e274aae2c4))

## 0.77.0 (2025-05-12)

Full Changelog: [v0.76.5...v0.77.0](https://github.com/lithic-com/lithic-go/compare/v0.76.5...v0.77.0)

### Features

* **api:** manual updates ([447255f](https://github.com/lithic-com/lithic-go/commit/447255f2ad25c9c5fe52b4259243e0bc0df01535))


### Documentation

* remove or fix invalid readme examples ([df5fc3e](https://github.com/lithic-com/lithic-go/commit/df5fc3e6f3be03bc1ff8d52321ced910c4765930))

## 0.76.5 (2025-05-06)

Full Changelog: [v0.76.4...v0.76.5](https://github.com/lithic-com/lithic-go/compare/v0.76.4...v0.76.5)

### Bug Fixes

* **client:** clean up reader resources ([82aaec8](https://github.com/lithic-com/lithic-go/commit/82aaec8bd1852f7c18fa2c019bead7d8e994dea2))

## 0.76.4 (2025-05-06)

Full Changelog: [v0.76.3...v0.76.4](https://github.com/lithic-com/lithic-go/compare/v0.76.3...v0.76.4)

### Bug Fixes

* **client:** correctly update body in WithJSONSet ([0751972](https://github.com/lithic-com/lithic-go/commit/07519720cff659cd7c9a561b38c5a7fc5c89f013))

## 0.76.3 (2025-05-05)

Full Changelog: [v0.76.2...v0.76.3](https://github.com/lithic-com/lithic-go/compare/v0.76.2...v0.76.3)

### Bug Fixes

* **internals:** fix servers entry for /v2/auth_rules.get ([c4becf6](https://github.com/lithic-com/lithic-go/commit/c4becf61caff760a0072fc867281eca7d9fb08e2))

## 0.76.2 (2025-04-30)

Full Changelog: [v0.76.1...v0.76.2](https://github.com/lithic-com/lithic-go/compare/v0.76.1...v0.76.2)

### Bug Fixes

* **pagination:** handle errors when applying options ([97ab73f](https://github.com/lithic-com/lithic-go/commit/97ab73f6fecc937227f8b7dd2928f2bd2a3391e1))

## 0.76.1 (2025-04-29)

Full Changelog: [v0.76.0...v0.76.1](https://github.com/lithic-com/lithic-go/compare/v0.76.0...v0.76.1)

### Bug Fixes

* handle empty bodies in WithJSONSet ([797902e](https://github.com/lithic-com/lithic-go/commit/797902e763686bd05f78b5dce45db7612b2fd33e))

## 0.76.0 (2025-04-29)

Full Changelog: [v0.75.0...v0.76.0](https://github.com/lithic-com/lithic-go/compare/v0.75.0...v0.76.0)

### Features

* **api:** adds new merchant lock Auth Rule ([fb8e53b](https://github.com/lithic-com/lithic-go/commit/fb8e53b7766aa11b965ef388d59980b74cb6f741))


### Chores

* **ci:** add timeout thresholds for CI jobs ([bf2acdb](https://github.com/lithic-com/lithic-go/commit/bf2acdb6c465016d3c92ef61b3ea847cdbfc83a5))
* **ci:** only use depot for staging repos ([9e57f70](https://github.com/lithic-com/lithic-go/commit/9e57f70ef505d9480441c559d1eadba8a5fe0bab))
* **ci:** run on more branches and use depot runners ([66dc16f](https://github.com/lithic-com/lithic-go/commit/66dc16f3d8d3db69d147faffd64d244114a58282))

## 0.75.0 (2025-04-21)

Full Changelog: [v0.74.0...v0.75.0](https://github.com/lithic-com/lithic-go/compare/v0.74.0...v0.75.0)

### Features

* **api:** updates to Card definition for PCI clarity ([dd32713](https://github.com/lithic-com/lithic-go/commit/dd327135f437a317cd19697768668bc1360aa04e))
* **client:** add support for reading base URL from environment variable ([5642ecb](https://github.com/lithic-com/lithic-go/commit/5642ecbf539f20a354349635de38ff365011c67f))


### Bug Fixes

* **docs:** fix Card in HTML example ([0586d2f](https://github.com/lithic-com/lithic-go/commit/0586d2f885c4d1f0fa56947ca577f102b37d760b))
* **internal:** refresh schemas ([bf2256d](https://github.com/lithic-com/lithic-go/commit/bf2256d9d38e3560a2ec0ed4c43d360e1af75bdc))
* **internals:** fix Card schema definition ([1f3534c](https://github.com/lithic-com/lithic-go/commit/1f3534c43ed127e8457d9918fba7bfbcf8ff0c54))


### Chores

* **docs:** document pre-request options ([d1d78cb](https://github.com/lithic-com/lithic-go/commit/d1d78cbd4a74e96ad2566601acbd067bfc9fd36e))
* **internal:** codegen related update ([f7d5244](https://github.com/lithic-com/lithic-go/commit/f7d5244ee953a29d2b748d9e0dd3a1a93f70d3e3))
* **internal:** reduce CI branch coverage ([628a86c](https://github.com/lithic-com/lithic-go/commit/628a86c6da9466df2d1810b9d23c8a87b243a55b))


### Documentation

* update documentation links to be more uniform ([cbb3f52](https://github.com/lithic-com/lithic-go/commit/cbb3f528661b87c444281849a586a5522045020f))

## 0.74.0 (2025-04-09)

Full Changelog: [v0.73.0...v0.74.0](https://github.com/lithic-com/lithic-go/compare/v0.73.0...v0.74.0)

### Features

* **api:** manual updates ([2ecf324](https://github.com/lithic-com/lithic-go/commit/2ecf324375bdcdb22936c7f7c7f39691e979fc76))


### Chores

* configure new SDK language ([edf97d0](https://github.com/lithic-com/lithic-go/commit/edf97d0f30919ac51b052a92036ab21a8249fd81))
* **internal:** expand CI branch coverage ([#495](https://github.com/lithic-com/lithic-go/issues/495)) ([c50cc15](https://github.com/lithic-com/lithic-go/commit/c50cc15de9de14095862e31320d552f83c7b70e9))

## 0.73.0 (2025-04-08)

Full Changelog: [v0.72.0...v0.73.0](https://github.com/lithic-com/lithic-go/compare/v0.72.0...v0.73.0)

### Features

* **api:** introduce TransactionSeries and update ShippingMethod fields ([#493](https://github.com/lithic-com/lithic-go/issues/493)) ([ecf8985](https://github.com/lithic-com/lithic-go/commit/ecf8985c28c54c79b58cfc9517f8618438ad5dd4))
* **client:** support custom http clients ([#491](https://github.com/lithic-com/lithic-go/issues/491)) ([ef921bb](https://github.com/lithic-com/lithic-go/commit/ef921bb32a5c383ed8d3f208eaa775e992662dfe))


### Chores

* **tests:** improve enum examples ([#494](https://github.com/lithic-com/lithic-go/issues/494)) ([f3b6d31](https://github.com/lithic-com/lithic-go/commit/f3b6d316eb0d1b0bfc665daa7878791505127381))

## 0.72.0 (2025-04-07)

Full Changelog: [v0.71.1...v0.72.0](https://github.com/lithic-com/lithic-go/compare/v0.71.1...v0.72.0)

### Features

* **api:** new resend endpoint for Event Subscriptions ([#488](https://github.com/lithic-com/lithic-go/issues/488)) ([770514b](https://github.com/lithic-com/lithic-go/commit/770514bf6e0792123ef985333a9586212579919b))

## 0.71.1 (2025-04-02)

Full Changelog: [v0.71.0...v0.71.1](https://github.com/lithic-com/lithic-go/compare/v0.71.0...v0.71.1)

### Bug Fixes

* **client:** return error on bad custom url instead of panic ([#486](https://github.com/lithic-com/lithic-go/issues/486)) ([1c43550](https://github.com/lithic-com/lithic-go/commit/1c43550452db2bdc5f92d53587e26b4eb2bd5bb5))


### Chores

* fix typos ([#482](https://github.com/lithic-com/lithic-go/issues/482)) ([885d231](https://github.com/lithic-com/lithic-go/commit/885d23189694ceefbbe064d40c0253274ff562ce))
* internal codegen changes ([7f19e3a](https://github.com/lithic-com/lithic-go/commit/7f19e3ac6968eabb3d07bc03069f512319d29e6c))
* internal codegen changes ([9b25269](https://github.com/lithic-com/lithic-go/commit/9b25269e63768dc824d5014999624561e41fba0c))
* **internal:** remove workflow condition ([#485](https://github.com/lithic-com/lithic-go/issues/485)) ([0a6bdd8](https://github.com/lithic-com/lithic-go/commit/0a6bdd83ed71986e52e943b9c63e0e4890885cc6))

## 0.71.0 (2025-03-25)

Full Changelog: [v0.70.0...v0.71.0](https://github.com/lithic-com/lithic-go/compare/v0.70.0...v0.71.0)

### Features

* **client:** support v2 ([#477](https://github.com/lithic-com/lithic-go/issues/477)) ([bc010e2](https://github.com/lithic-com/lithic-go/commit/bc010e2aab8e6ede9e5794b9ec5649f3c8e9d0fc))


### Bug Fixes

* **test:** return early after test failure ([#481](https://github.com/lithic-com/lithic-go/issues/481)) ([db2e73f](https://github.com/lithic-com/lithic-go/commit/db2e73ffabe7b4c7fcf2921c03e4eedb22c17219))


### Chores

* add request options to client tests ([#480](https://github.com/lithic-com/lithic-go/issues/480)) ([03d8154](https://github.com/lithic-com/lithic-go/commit/03d8154625dbd600f48da1aeda373546828c2ed5))
* **api:** new attribute targets for Auth Rules and new Financial Account State schema ([#479](https://github.com/lithic-com/lithic-go/issues/479)) ([2e8ec92](https://github.com/lithic-com/lithic-go/commit/2e8ec924be41c370f5d7b009dd2de4eebdab6084))
* **internal:** update .stats.yml ([#475](https://github.com/lithic-com/lithic-go/issues/475)) ([e0c2065](https://github.com/lithic-com/lithic-go/commit/e0c20655be86b2c3f32fe6e00352dbd569477691))

## 0.70.0 (2025-03-18)

Full Changelog: [v0.69.0...v0.70.0](https://github.com/lithic-com/lithic-go/compare/v0.69.0...v0.70.0)

### Features

* **api:** updates to 2 `FinancialAccounts` endpoints and new `ExpireAuthorization` endpoint ([#474](https://github.com/lithic-com/lithic-go/issues/474)) ([7c08b54](https://github.com/lithic-com/lithic-go/commit/7c08b54e3327e4f614d436387d089446fc13f776))
* **client:** improve default client options support ([#471](https://github.com/lithic-com/lithic-go/issues/471)) ([dddd5f9](https://github.com/lithic-com/lithic-go/commit/dddd5f97b45737bd4985f0a9990a99d7506df656))


### Chores

* **internal:** remove extra empty newlines ([#473](https://github.com/lithic-com/lithic-go/issues/473)) ([596060e](https://github.com/lithic-com/lithic-go/commit/596060e680f963368c91f5bdc1d0e5923787768b))

## 0.69.0 (2025-03-11)

Full Changelog: [v0.68.0...v0.69.0](https://github.com/lithic-com/lithic-go/compare/v0.68.0...v0.69.0)

### Features

* add SKIP_BREW env var to ./scripts/bootstrap ([#466](https://github.com/lithic-com/lithic-go/issues/466)) ([72d2f6d](https://github.com/lithic-com/lithic-go/commit/72d2f6d155ec664667c887d0d46694c035207878))
* **client:** accept RFC6838 JSON content types ([#467](https://github.com/lithic-com/lithic-go/issues/467)) ([26250d6](https://github.com/lithic-com/lithic-go/commit/26250d6143f90e520c736b3fca8831fbd7f021e8))
* **client:** allow custom baseurls without trailing slash ([#464](https://github.com/lithic-com/lithic-go/issues/464)) ([5bd2500](https://github.com/lithic-com/lithic-go/commit/5bd2500c5b39d22d751a5b7141d90c9e518f9169))
* **client:** update currency data type ([#470](https://github.com/lithic-com/lithic-go/issues/470)) ([011d635](https://github.com/lithic-com/lithic-go/commit/011d635da782ed92b76fd2788783d8855d0c0adf))


### Chores

* **api:** release of Network Totals reporting and new filters for Velocity Limit Rules ([#469](https://github.com/lithic-com/lithic-go/issues/469)) ([7047b1d](https://github.com/lithic-com/lithic-go/commit/7047b1dbc776d11541a00232e3ede7d5af069aa8))
* **client:** deprecate some fields ([011d635](https://github.com/lithic-com/lithic-go/commit/011d635da782ed92b76fd2788783d8855d0c0adf))


### Documentation

* update some descriptions ([011d635](https://github.com/lithic-com/lithic-go/commit/011d635da782ed92b76fd2788783d8855d0c0adf))


### Refactors

* tidy up dependencies ([#468](https://github.com/lithic-com/lithic-go/issues/468)) ([b063b41](https://github.com/lithic-com/lithic-go/commit/b063b41c082b43defe76584b0cfe9b903dc9c781))

## 0.68.0 (2025-03-04)

Full Changelog: [v0.67.3...v0.68.0](https://github.com/lithic-com/lithic-go/compare/v0.67.3...v0.68.0)

### Features

* **api:** new Settlement API endpoints and changes to update Account Holder endpoint ([#463](https://github.com/lithic-com/lithic-go/issues/463)) ([ba9317e](https://github.com/lithic-com/lithic-go/commit/ba9317e7236d6fe06587a868774d5803f810dff2))


### Chores

* **api:** adds new `Internal` Category for FinancialTransactions ([#461](https://github.com/lithic-com/lithic-go/issues/461)) ([0d75f20](https://github.com/lithic-com/lithic-go/commit/0d75f2031129724e6ed6ea8c55001afba748e521))
* **internal:** fix devcontainers setup ([#459](https://github.com/lithic-com/lithic-go/issues/459)) ([93f5ea2](https://github.com/lithic-com/lithic-go/commit/93f5ea2b819b2fbd1350b6c1928d7d33b8d5fb39))


### Documentation

* update URLs from stainlessapi.com to stainless.com ([#462](https://github.com/lithic-com/lithic-go/issues/462)) ([579a8fc](https://github.com/lithic-com/lithic-go/commit/579a8fc26087b8a2b279ffaa1f1db45eaee9c1e9))

## 0.67.3 (2025-02-20)

Full Changelog: [v0.67.2...v0.67.3](https://github.com/lithic-com/lithic-go/compare/v0.67.2...v0.67.3)

### Bug Fixes

* **client:** mark some request bodies as optional ([#457](https://github.com/lithic-com/lithic-go/issues/457)) ([7d80ac3](https://github.com/lithic-com/lithic-go/commit/7d80ac374c8637e09072a26d0c8f35821c8a3b1e))

## 0.67.2 (2025-02-14)

Full Changelog: [v0.67.1...v0.67.2](https://github.com/lithic-com/lithic-go/compare/v0.67.1...v0.67.2)

### Bug Fixes

* **client:** don't truncate manually specified filenames ([#456](https://github.com/lithic-com/lithic-go/issues/456)) ([2d769b5](https://github.com/lithic-com/lithic-go/commit/2d769b5c4dc14ff44b719fd8767729a51e186558))


### Chores

* **internal:** update test values ([#454](https://github.com/lithic-com/lithic-go/issues/454)) ([f7bfb18](https://github.com/lithic-com/lithic-go/commit/f7bfb18917b43f831ef4c29f670df8d837a1d06b))

## 0.67.1 (2025-02-11)

Full Changelog: [v0.67.0...v0.67.1](https://github.com/lithic-com/lithic-go/compare/v0.67.0...v0.67.1)

### Bug Fixes

* do not call path.Base on ContentType ([#451](https://github.com/lithic-com/lithic-go/issues/451)) ([3310645](https://github.com/lithic-com/lithic-go/commit/331064504c7fc903948563463853db141b0b9e0d))


### Chores

* **api:** new 3DS Event and new `challenge_metadata` property on Authentications ([#453](https://github.com/lithic-com/lithic-go/issues/453)) ([7abae71](https://github.com/lithic-com/lithic-go/commit/7abae71aacf6f9d9e56ccacbf04588a4abeef617))

## 0.67.0 (2025-02-07)

Full Changelog: [v0.66.1...v0.67.0](https://github.com/lithic-com/lithic-go/compare/v0.66.1...v0.67.0)

### Features

* **client:** send `X-Stainless-Timeout` header ([#445](https://github.com/lithic-com/lithic-go/issues/445)) ([41ef2f1](https://github.com/lithic-com/lithic-go/commit/41ef2f1f3d8158b4244a7a53a9b6ee97a315b35a))
* **pagination:** avoid fetching when has_more: false ([#449](https://github.com/lithic-com/lithic-go/issues/449)) ([5de31e5](https://github.com/lithic-com/lithic-go/commit/5de31e5f6bdf08b7068084d96c7e58e75ac221f4))


### Bug Fixes

* fix early cancel when RequestTimeout is provided for streaming requests ([#450](https://github.com/lithic-com/lithic-go/issues/450)) ([f165e52](https://github.com/lithic-com/lithic-go/commit/f165e52fba83b7efa72dcc7df21a89d06ce14cd0))


### Chores

* add UnionUnmarshaler for responses that are interfaces ([#448](https://github.com/lithic-com/lithic-go/issues/448)) ([5af84eb](https://github.com/lithic-com/lithic-go/commit/5af84eb0f6db1f21c19f139c7f80b62376e80c05))
* **api:** new PaymentEventType for ACH Returns and small updates to 3DS AuthenticationResult ([#447](https://github.com/lithic-com/lithic-go/issues/447)) ([9ba6cbb](https://github.com/lithic-com/lithic-go/commit/9ba6cbb1c4f17670e3006d2b87100ba0b7ec03f5))

## 0.66.1 (2025-01-31)

Full Changelog: [v0.66.0...v0.66.1](https://github.com/lithic-com/lithic-go/compare/v0.66.0...v0.66.1)

### Bug Fixes

* fix unicode encoding for json ([#443](https://github.com/lithic-com/lithic-go/issues/443)) ([59773ed](https://github.com/lithic-com/lithic-go/commit/59773ed1883db7f61a2551e41e4f3e83ee0a25e7))


### Chores

* refactor client tests ([#441](https://github.com/lithic-com/lithic-go/issues/441)) ([14606ef](https://github.com/lithic-com/lithic-go/commit/14606eff396afde7ab77f9830005d309615bcae7))


### Documentation

* document raw responses ([#444](https://github.com/lithic-com/lithic-go/issues/444)) ([7dd3568](https://github.com/lithic-com/lithic-go/commit/7dd356843bd6e00a2f313e76acfe969b22778ab1))

## 0.66.0 (2025-01-28)

Full Changelog: [v0.65.0...v0.66.0](https://github.com/lithic-com/lithic-go/compare/v0.65.0...v0.66.0)

### Features

* **api:** adds additional request types for updating an Auth Rule ([#438](https://github.com/lithic-com/lithic-go/issues/438)) ([eda879f](https://github.com/lithic-com/lithic-go/commit/eda879f4e8be7bc18dfcbf2ae19715b334e79c97))


### Bug Fixes

* fix interface implementation stub names for unions ([#440](https://github.com/lithic-com/lithic-go/issues/440)) ([b0b3e45](https://github.com/lithic-com/lithic-go/commit/b0b3e456f92720fda3681a1e576c4f03adaa1e30))

## 0.65.0 (2025-01-24)

Full Changelog: [v0.64.0...v0.65.0](https://github.com/lithic-com/lithic-go/compare/v0.64.0...v0.65.0)

### Features

* **api:** adds additional fields to TransactionEvents ([#437](https://github.com/lithic-com/lithic-go/issues/437)) ([6dffc6d](https://github.com/lithic-com/lithic-go/commit/6dffc6d33ab928b9fa66d777f676b623c8b154c4))


### Chores

* **api:** additional field added to 3DS Responses and Tokenization ([#435](https://github.com/lithic-com/lithic-go/issues/435)) ([237c922](https://github.com/lithic-com/lithic-go/commit/237c92222cb24dd37747309d13600e76e688c3c6))

## 0.64.0 (2025-01-21)

Full Changelog: [v0.63.0...v0.64.0](https://github.com/lithic-com/lithic-go/compare/v0.63.0...v0.64.0)

### ⚠ BREAKING CHANGES

* **types:** improve auth rules types ([#428](https://github.com/lithic-com/lithic-go/issues/428))
* **api:** removes AccountHolder `resubmit` endpoint and `KYC_ADVANCED` workflow ([#422](https://github.com/lithic-com/lithic-go/issues/422))

### Features

* **api:** adds EventRuleResult to Transaction Events ([#420](https://github.com/lithic-com/lithic-go/issues/420)) ([c7a271e](https://github.com/lithic-com/lithic-go/commit/c7a271edc42cc0103184ffab170bf5d98c53a628))
* **api:** removes AccountHolder `resubmit` endpoint and `KYC_ADVANCED` workflow ([#422](https://github.com/lithic-com/lithic-go/issues/422)) ([ee46446](https://github.com/lithic-com/lithic-go/commit/ee4644639e08df0837aacddcb64c8e567ab42097))
* **api:** updates to Auth Rules numeric types, new Card Types and Authorization Rule Backtests ([bf025e3](https://github.com/lithic-com/lithic-go/commit/bf025e3a7e0cf9ab9a295715626d1de713d35e8b))
* support deprecated markers ([#434](https://github.com/lithic-com/lithic-go/issues/434)) ([7dcdf7d](https://github.com/lithic-com/lithic-go/commit/7dcdf7d2b03b07fb964c14625d1627245afae32c))
* **types:** improve auth rules types ([#428](https://github.com/lithic-com/lithic-go/issues/428)) ([c90f44e](https://github.com/lithic-com/lithic-go/commit/c90f44e591e25deffa2bf0aae34245cbfb6b9899))


### Bug Fixes

* fix apijson.Port for embedded structs ([#431](https://github.com/lithic-com/lithic-go/issues/431)) ([9162400](https://github.com/lithic-com/lithic-go/commit/9162400a9b1cf570af9a0c79686892bfea1f160b))
* fix apijson.Port for embedded structs ([#432](https://github.com/lithic-com/lithic-go/issues/432)) ([87bfd6f](https://github.com/lithic-com/lithic-go/commit/87bfd6ffa8b1a94a1a0d6ebbf3df678d04b92657))
* **internal:** update next ([88a36f9](https://github.com/lithic-com/lithic-go/commit/88a36f95633138f23af7d28014390c03b699b5fb))
* reuse model in pagination items type ([#433](https://github.com/lithic-com/lithic-go/issues/433)) ([3c5bd15](https://github.com/lithic-com/lithic-go/commit/3c5bd159ff07a68855636ec8c429e50210cf2351))


### Chores

* **api:** add backtest methods to AuthRules ([#419](https://github.com/lithic-com/lithic-go/issues/419)) ([4d63e87](https://github.com/lithic-com/lithic-go/commit/4d63e87a0c7cd01c5d4e65541c0741f6253ab859))
* **api:** adds `dpan` property to Tokenization ([#429](https://github.com/lithic-com/lithic-go/issues/429)) ([5b07971](https://github.com/lithic-com/lithic-go/commit/5b07971752446560331b39267009084eda079bb8))
* **api:** new ConvertPhysical endpoint to convert a virtual card to a physical card ([#421](https://github.com/lithic-com/lithic-go/issues/421)) ([eea41f0](https://github.com/lithic-com/lithic-go/commit/eea41f03f7cd3e6b0776008e9162bf2c27fdbd28))
* **api:** updates to documentation and additional filter for status on Transactions ([#427](https://github.com/lithic-com/lithic-go/issues/427)) ([ef8d694](https://github.com/lithic-com/lithic-go/commit/ef8d694095607c0252827bc27b1aac6fd8533b3b))
* bump license year ([#424](https://github.com/lithic-com/lithic-go/issues/424)) ([d1f5120](https://github.com/lithic-com/lithic-go/commit/d1f5120dce6743f01cc0ff87a8a32800e56e3f29))
* **docs:** updates documentation for DPANs ([#430](https://github.com/lithic-com/lithic-go/issues/430)) ([35260e6](https://github.com/lithic-com/lithic-go/commit/35260e65910787a960ab6f832a3e580859a321d9))
* **internal:** update examples ([#425](https://github.com/lithic-com/lithic-go/issues/425)) ([69db4a6](https://github.com/lithic-com/lithic-go/commit/69db4a6c9e439449546e273f6cea28e9253f376f))


### Documentation

* **readme:** fix misplaced period ([#426](https://github.com/lithic-com/lithic-go/issues/426)) ([7908a0f](https://github.com/lithic-com/lithic-go/commit/7908a0f34301bcd27fd8f0a94538594e5045d723))
* **readme:** fix typo ([#423](https://github.com/lithic-com/lithic-go/issues/423)) ([d46e23f](https://github.com/lithic-com/lithic-go/commit/d46e23fef17323800012f1cc099a3ae0de3c8ddf))

## 0.63.0 (2024-11-19)

Full Changelog: [v0.62.3...v0.63.0](https://github.com/lithic-com/lithic-go/compare/v0.62.3...v0.63.0)

### Features

* **api:** adds PrimeRates API ([#413](https://github.com/lithic-com/lithic-go/issues/413)) ([f8ec404](https://github.com/lithic-com/lithic-go/commit/f8ec404c7d2377436b000612d15fa145d0cb0aa9))


### Chores

* **tests:** limit array example length ([#415](https://github.com/lithic-com/lithic-go/issues/415)) ([022b222](https://github.com/lithic-com/lithic-go/commit/022b2224e9a6737a046d0ad47213776f6ce11d9e))

## 0.62.3 (2024-11-11)

Full Changelog: [v0.62.2...v0.62.3](https://github.com/lithic-com/lithic-go/compare/v0.62.2...v0.62.3)

### Bug Fixes

* **client:** no panic on missing BaseURL ([#411](https://github.com/lithic-com/lithic-go/issues/411)) ([fd4d510](https://github.com/lithic-com/lithic-go/commit/fd4d510d400b78683968c1d3707de2c8dc85e533))

## 0.62.2 (2024-11-11)

Full Changelog: [v0.62.1...v0.62.2](https://github.com/lithic-com/lithic-go/compare/v0.62.1...v0.62.2)

### Bug Fixes

* correct required fields for flattened unions ([#410](https://github.com/lithic-com/lithic-go/issues/410)) ([b42cfdb](https://github.com/lithic-com/lithic-go/commit/b42cfdb6bf83bfdb5e630b8e97f56c034cdb8f5a))


### Chores

* **api:** add business_account_token param for listing Balances ([#408](https://github.com/lithic-com/lithic-go/issues/408)) ([9c5c9db](https://github.com/lithic-com/lithic-go/commit/9c5c9db42f29817f12fc1e3337865cbb9409328f))

## 0.62.1 (2024-11-08)

Full Changelog: [v0.62.0...v0.62.1](https://github.com/lithic-com/lithic-go/compare/v0.62.0...v0.62.1)

### Bug Fixes

* **api:** escape key values when encoding maps ([#407](https://github.com/lithic-com/lithic-go/issues/407)) ([fc95aad](https://github.com/lithic-com/lithic-go/commit/fc95aadd2a99b0e5e8fa8afcf14c3d95d68e1b17))


### Chores

* **api:** adds replacement_account_token to Card create parameters ([#406](https://github.com/lithic-com/lithic-go/issues/406)) ([dd703be](https://github.com/lithic-com/lithic-go/commit/dd703be858ad4700dcb752849be4b98d47eac8e8))


### Refactors

* sort fields for squashed union structs ([#404](https://github.com/lithic-com/lithic-go/issues/404)) ([635b5dd](https://github.com/lithic-com/lithic-go/commit/635b5dda2307d1da4b093f3199f4ea60dd93dd41))

## 0.62.0 (2024-11-05)

Full Changelog: [v0.61.0...v0.62.0](https://github.com/lithic-com/lithic-go/compare/v0.61.0...v0.62.0)

### ⚠ BREAKING CHANGES

* **api:** removes AuthRules V1 ([#403](https://github.com/lithic-com/lithic-go/issues/403))

### Features

* **api:** removes AuthRules V1 ([#403](https://github.com/lithic-com/lithic-go/issues/403)) ([347ca15](https://github.com/lithic-com/lithic-go/commit/347ca157e5acb67d507f6044b8980b75b52c13fa))


### Chores

* **api:** adds `charge_off` functionality to FinancialAccounts ([#402](https://github.com/lithic-com/lithic-go/issues/402)) ([1935628](https://github.com/lithic-com/lithic-go/commit/19356282d48b9743c6360d49cfdd56ebd0eb238c))
* **docs:** updates to documentation for V2 AuthRules ([#400](https://github.com/lithic-com/lithic-go/issues/400)) ([fbc8377](https://github.com/lithic-com/lithic-go/commit/fbc837786077ee053167b0fcaf904d86ed9fbe71))

## 0.61.0 (2024-10-28)

Full Changelog: [v0.60.0...v0.61.0](https://github.com/lithic-com/lithic-go/compare/v0.60.0...v0.61.0)

### Features

* **api:** updates ([#399](https://github.com/lithic-com/lithic-go/issues/399)) ([4203853](https://github.com/lithic-com/lithic-go/commit/4203853bde9c3f10c767a216347da68bf4352949))


### Chores

* **api:** add `PIN_BLOCKED` to `detailed_results` property on Event ([#396](https://github.com/lithic-com/lithic-go/issues/396)) ([64d9116](https://github.com/lithic-com/lithic-go/commit/64d911658dc866ba9604823766a29b9d5eff43a5))
* **api:** adds new result types to Transactions and Events ([#398](https://github.com/lithic-com/lithic-go/issues/398)) ([47a8015](https://github.com/lithic-com/lithic-go/commit/47a801526d37a882f5e1148a6c135d80af9b91f5))

## 0.60.0 (2024-10-23)

Full Changelog: [v0.59.0...v0.60.0](https://github.com/lithic-com/lithic-go/compare/v0.59.0...v0.60.0)

### Features

* **api:** add `interest_details` properties to LoanTapes ([#394](https://github.com/lithic-com/lithic-go/issues/394)) ([98f10bc](https://github.com/lithic-com/lithic-go/commit/98f10bc304d0bad42719fbe3e497066454f5ec64))

## 0.59.0 (2024-10-22)

Full Changelog: [v0.58.0...v0.59.0](https://github.com/lithic-com/lithic-go/compare/v0.58.0...v0.59.0)

### Features

* **api:** removes `transfer_transaction.created` webhook and updates to VerificationApplication ([#393](https://github.com/lithic-com/lithic-go/issues/393)) ([5658bfd](https://github.com/lithic-com/lithic-go/commit/5658bfd250b45dbea868dbbfbac8bbab80317e18))
* move pagination package from internal to packages ([#391](https://github.com/lithic-com/lithic-go/issues/391)) ([4d34239](https://github.com/lithic-com/lithic-go/commit/4d34239d575fcff51017b642cef309b77ddca7aa))

## 0.58.0 (2024-10-11)

Full Changelog: [v0.57.0...v0.58.0](https://github.com/lithic-com/lithic-go/compare/v0.57.0...v0.58.0)

### Features

* **api:** updates to documentation and addition of new 3DS simulation methods ([#390](https://github.com/lithic-com/lithic-go/issues/390)) ([922e670](https://github.com/lithic-com/lithic-go/commit/922e6708668ef16a32360010f2f05da0937cce0b))


### Chores

* fix GetNextPage docstring ([#388](https://github.com/lithic-com/lithic-go/issues/388)) ([eec6cc7](https://github.com/lithic-com/lithic-go/commit/eec6cc72d16d63aa439efa508c67cab2fc8ac9cb))

## 0.57.0 (2024-10-09)

Full Changelog: [v0.56.0...v0.57.0](https://github.com/lithic-com/lithic-go/compare/v0.56.0...v0.57.0)

### Features

* **api:** small updates to Documents, AccountHolders and LoanTapes ([#387](https://github.com/lithic-com/lithic-go/issues/387)) ([20cb506](https://github.com/lithic-com/lithic-go/commit/20cb506fb9094a2efd7275ca728264328e24dca0))


### Chores

* **api:** small updates to verification addresses and Statement and LoanTape fields ([#385](https://github.com/lithic-com/lithic-go/issues/385)) ([bd05727](https://github.com/lithic-com/lithic-go/commit/bd0572705814f44a6436247339dee6c594de02fb))

## 0.56.0 (2024-10-01)

Full Changelog: [v0.55.0...v0.56.0](https://github.com/lithic-com/lithic-go/compare/v0.55.0...v0.56.0)

### Features

* **api:** rename `loan_tape_response.statement_balance` to `previous_statement_balance` ([#384](https://github.com/lithic-com/lithic-go/issues/384)) ([43ab10a](https://github.com/lithic-com/lithic-go/commit/43ab10a2122d6b5955e80398900bea0c5bada633))


### Documentation

* improve and reference contributing documentation ([#382](https://github.com/lithic-com/lithic-go/issues/382)) ([c1f5162](https://github.com/lithic-com/lithic-go/commit/c1f5162de15cb3c7ed0cd7baa4af326d12bcee68))

## 0.55.0 (2024-10-01)

Full Changelog: [v0.54.0...v0.55.0](https://github.com/lithic-com/lithic-go/compare/v0.54.0...v0.55.0)

### Features

* **api:** add Management Operations and Loan Tapes API ([#380](https://github.com/lithic-com/lithic-go/issues/380)) ([06b39cf](https://github.com/lithic-com/lithic-go/commit/06b39cfe31e940439abc952c745c2c039acbeeec))

## 0.54.0 (2024-09-25)

Full Changelog: [v0.53.0...v0.54.0](https://github.com/lithic-com/lithic-go/compare/v0.53.0...v0.54.0)

### Features

* **api:** adds endpoint for migrating auth rules from v1 to V2. marks v1 auth rules as deprecated ([#379](https://github.com/lithic-com/lithic-go/issues/379)) ([4af648c](https://github.com/lithic-com/lithic-go/commit/4af648c6ef59af0bcf503eccd068ccff483666b6))
* **client:** send retry count header ([#377](https://github.com/lithic-com/lithic-go/issues/377)) ([741d4db](https://github.com/lithic-com/lithic-go/commit/741d4dbe323114d3b2cff9e7cafcbb2511fe272a))

## 0.53.0 (2024-09-24)

Full Changelog: [v0.52.0...v0.53.0](https://github.com/lithic-com/lithic-go/compare/v0.52.0...v0.53.0)

### Features

* **api:** add `ACCOUNT_DELINQUENT` to `detailed_results` enum ([#375](https://github.com/lithic-com/lithic-go/issues/375)) ([d0bb73f](https://github.com/lithic-com/lithic-go/commit/d0bb73f7f6cb6582d06c01c45132cc3d9cb397f9))

## 0.52.0 (2024-09-23)

Full Changelog: [v0.51.1...v0.52.0](https://github.com/lithic-com/lithic-go/compare/v0.51.1...v0.52.0)

### Features

* **api:** add `canceled` to `transaction_status` enum values ([#373](https://github.com/lithic-com/lithic-go/issues/373)) ([2628d65](https://github.com/lithic-com/lithic-go/commit/2628d65737c9587dfd592358d1c33c31f568387e))

## 0.51.1 (2024-09-20)

Full Changelog: [v0.51.0...v0.51.1](https://github.com/lithic-com/lithic-go/compare/v0.51.0...v0.51.1)

### Bug Fixes

* remove use of 'CreditProductService' type that doesn't exist ([6e4386d](https://github.com/lithic-com/lithic-go/commit/6e4386d8fa681501973209cc70e7b6519c667393))

## 0.51.0 (2024-09-20)

Full Changelog: [v0.50.1...v0.51.0](https://github.com/lithic-com/lithic-go/compare/v0.50.1...v0.51.0)

### ⚠ BREAKING CHANGES

* **api:** update model `FinancialAccount` ([#369](https://github.com/lithic-com/lithic-go/issues/369))

### Features

* **api:** update model `FinancialAccount` ([#369](https://github.com/lithic-com/lithic-go/issues/369)) ([d7d3d47](https://github.com/lithic-com/lithic-go/commit/d7d3d473ecf8ce1ebfea523d8a22b288c0e6494c))

## 0.50.1 (2024-09-18)

Full Changelog: [v0.50.0...v0.50.1](https://github.com/lithic-com/lithic-go/compare/v0.50.0...v0.50.1)

### Chores

* **internal:** specify API version for each endpoints instead of hardcoded in base URLs ([#366](https://github.com/lithic-com/lithic-go/issues/366)) ([4331c84](https://github.com/lithic-com/lithic-go/commit/4331c84d281155fd91b9d79b16bf8648ddb3e454))
* **tests:** fix GetEmbedURL to specify /v1/ prefix ([d6defc2](https://github.com/lithic-com/lithic-go/commit/d6defc2de23efe60003b7d67f202e6f170cfacf4))

## 0.50.0 (2024-09-17)

Full Changelog: [v0.49.1...v0.50.0](https://github.com/lithic-com/lithic-go/compare/v0.49.1...v0.50.0)

### ⚠ BREAKING CHANGES

* **api:** updates book transfer status, updates to transactions, add currency model ([#365](https://github.com/lithic-com/lithic-go/issues/365))

### Features

* **api:** updates book transfer status, updates to transactions, add currency model ([#365](https://github.com/lithic-com/lithic-go/issues/365)) ([611b4b2](https://github.com/lithic-com/lithic-go/commit/611b4b2617aa310f5146a06e7d7495cf52fbf31e))


### Documentation

* update CONTRIBUTING.md ([#363](https://github.com/lithic-com/lithic-go/issues/363)) ([0f35602](https://github.com/lithic-com/lithic-go/commit/0f3560234b1cbd9876960a682ecebeae89b3db00))

## 0.49.1 (2024-09-10)

Full Changelog: [v0.49.0...v0.49.1](https://github.com/lithic-com/lithic-go/compare/v0.49.0...v0.49.1)

### Bug Fixes

* **requestconfig:** copy over more fields when cloning ([#361](https://github.com/lithic-com/lithic-go/issues/361)) ([a205219](https://github.com/lithic-com/lithic-go/commit/a205219514f80ad9aff5f56d019a72ecff208b22))

## 0.49.0 (2024-09-06)

Full Changelog: [v0.48.0...v0.49.0](https://github.com/lithic-com/lithic-go/compare/v0.48.0...v0.49.0)

### Features

* **api:** add tier and state to financial_accounts ([#360](https://github.com/lithic-com/lithic-go/issues/360)) ([19ef005](https://github.com/lithic-com/lithic-go/commit/19ef0055948ebd66948615f1400598f48a711c04))


### Chores

* **docs:** update description for postal codes ([#358](https://github.com/lithic-com/lithic-go/issues/358)) ([b90dc4d](https://github.com/lithic-com/lithic-go/commit/b90dc4df890e71a3f87155bb6c358af25cc35fb1))

## 0.48.0 (2024-09-03)

Full Changelog: [v0.47.0...v0.48.0](https://github.com/lithic-com/lithic-go/compare/v0.47.0...v0.48.0)

### ⚠ BREAKING CHANGES

* **api:** add shared model Document ([#356](https://github.com/lithic-com/lithic-go/issues/356))

### Features

* **api:** add 'pin status' and 'pending_commands' to Card model ([#355](https://github.com/lithic-com/lithic-go/issues/355)) ([fca6d00](https://github.com/lithic-com/lithic-go/commit/fca6d00715bc0fd002d4cc4c9e1ea47518022dee))
* **api:** add shared model Document ([#356](https://github.com/lithic-com/lithic-go/issues/356)) ([a117730](https://github.com/lithic-com/lithic-go/commit/a117730913073cd0f76de5eee4806b6fb7e88fb0))
* **api:** declare AccountHolderBusinessResponse and remove entity_token from BusinessEntity ([#357](https://github.com/lithic-com/lithic-go/issues/357)) ([9dea351](https://github.com/lithic-com/lithic-go/commit/9dea3517db99c8c44f3e62a55c207dc1f8b21cc0))


### Chores

* **docs:** minor edits ([#353](https://github.com/lithic-com/lithic-go/issues/353)) ([481b68b](https://github.com/lithic-com/lithic-go/commit/481b68b2228b5456ede57a9bb4eb405359a128c7))

## 0.47.0 (2024-08-23)

Full Changelog: [v0.46.0...v0.47.0](https://github.com/lithic-com/lithic-go/compare/v0.46.0...v0.47.0)

### Features

* **api:** add endpoints and webhooks for 3DS challenge decisions and challenges ([#351](https://github.com/lithic-com/lithic-go/issues/351)) ([e1a87ef](https://github.com/lithic-com/lithic-go/commit/e1a87efebd4628add40792b07818c06526f4a652))

## 0.46.0 (2024-08-23)

Full Changelog: [v0.45.0...v0.46.0](https://github.com/lithic-com/lithic-go/compare/v0.45.0...v0.46.0)

### Features

* **api:** new book_transfer_transaction events and Settlement Report field deprecations ([#349](https://github.com/lithic-com/lithic-go/issues/349)) ([caf2767](https://github.com/lithic-com/lithic-go/commit/caf276753f491d11f98216c58ec4eb369ed5fdbd))

## 0.45.0 (2024-08-20)

Full Changelog: [v0.44.0...v0.45.0](https://github.com/lithic-com/lithic-go/compare/v0.44.0...v0.45.0)

### Features

* **api:** add property `next_payment_end_date` and `next_payment_due_date` to Statement model ([#348](https://github.com/lithic-com/lithic-go/issues/348)) ([02cef9a](https://github.com/lithic-com/lithic-go/commit/02cef9a8c8040130445cffb134fd2256ff3050aa))


### Chores

* **docs:** update state description on Card ([#346](https://github.com/lithic-com/lithic-go/issues/346)) ([77b0dfd](https://github.com/lithic-com/lithic-go/commit/77b0dfd8b1b27bb9bab2d31d9bdf96adc1dfd7a8))

## 0.44.0 (2024-08-16)

Full Changelog: [v0.43.0...v0.44.0](https://github.com/lithic-com/lithic-go/compare/v0.43.0...v0.44.0)

### Features

* **api:** add StatementListParams property include_initial_statements ([#344](https://github.com/lithic-com/lithic-go/issues/344)) ([422a2ce](https://github.com/lithic-com/lithic-go/commit/422a2ce1be046d7f148690da77a7aaa98b8b5bab))

## 0.43.0 (2024-08-14)

Full Changelog: [v0.42.0...v0.43.0](https://github.com/lithic-com/lithic-go/compare/v0.42.0...v0.43.0)

### Features

* **api:** add SettlementReport property `is_complete` ([#343](https://github.com/lithic-com/lithic-go/issues/343)) ([528dfbe](https://github.com/lithic-com/lithic-go/commit/528dfbed1f552567eff626800e922e7c9f6670d5))


### Chores

* bump Go to v1.21 ([#340](https://github.com/lithic-com/lithic-go/issues/340)) ([8ba9105](https://github.com/lithic-com/lithic-go/commit/8ba91052ca32f7994ec66fba999aa531a15b91a5))
* **examples:** minor formatting changes ([#342](https://github.com/lithic-com/lithic-go/issues/342)) ([6326899](https://github.com/lithic-com/lithic-go/commit/6326899066cbc2b562158c0625ee1ea274ddcf82))

## 0.42.0 (2024-08-12)

Full Changelog: [v0.41.1...v0.42.0](https://github.com/lithic-com/lithic-go/compare/v0.41.1...v0.42.0)

### Features

* **api:** add property `Account.CardholderCurrency` ([#338](https://github.com/lithic-com/lithic-go/issues/338)) ([7b97846](https://github.com/lithic-com/lithic-go/commit/7b97846987624352af944d09cf9c48aef4849bcd))
* **api:** add property `Card.CardholderCurrency` ([7b97846](https://github.com/lithic-com/lithic-go/commit/7b97846987624352af944d09cf9c48aef4849bcd))
* **api:** add property `CardProgram.CardholderCurrency` ([7b97846](https://github.com/lithic-com/lithic-go/commit/7b97846987624352af944d09cf9c48aef4849bcd))
* **api:** add property `CardProgram.SettlementCurrencies` ([7b97846](https://github.com/lithic-com/lithic-go/commit/7b97846987624352af944d09cf9c48aef4849bcd))

## 0.41.1 (2024-08-09)

Full Changelog: [v0.41.0...v0.41.1](https://github.com/lithic-com/lithic-go/compare/v0.41.0...v0.41.1)

### Bug Fixes

* deserialization of struct unions that implement json.Unmarshaler ([#337](https://github.com/lithic-com/lithic-go/issues/337)) ([416dea1](https://github.com/lithic-com/lithic-go/commit/416dea1c14352eb0284267d30768dfd861317a88))


### Chores

* **ci:** bump prism mock server version ([#335](https://github.com/lithic-com/lithic-go/issues/335)) ([c9ac55e](https://github.com/lithic-com/lithic-go/commit/c9ac55ec54ad23888bb5ffaf0f40c4f7ee4ea29d))

## 0.41.0 (2024-08-09)

Full Changelog: [v0.40.1...v0.41.0](https://github.com/lithic-com/lithic-go/compare/v0.40.1...v0.41.0)

### ⚠ BREAKING CHANGES

* **api:** rename model property 'StatementAccountStanding.State' to 'PeriodState' ([#334](https://github.com/lithic-com/lithic-go/issues/334))

### Features

* **api:** add event type 'card.reissued' ([#331](https://github.com/lithic-com/lithic-go/issues/331)) ([63bef3b](https://github.com/lithic-com/lithic-go/commit/63bef3b5b210c40e571d55a39eb56982064799af))
* **api:** add event type 'statements.created' ([#330](https://github.com/lithic-com/lithic-go/issues/330)) ([df398bc](https://github.com/lithic-com/lithic-go/commit/df398bc8be0f4e3e41d2dd8b13ef9882135b6c82))
* **api:** add methods to simulate enrollment review and enrollment document review ([#332](https://github.com/lithic-com/lithic-go/issues/332)) ([9265daf](https://github.com/lithic-com/lithic-go/commit/9265daf66c81ee07788a139504abae7705b18341))
* **api:** rename model property 'StatementAccountStanding.State' to 'PeriodState' ([#334](https://github.com/lithic-com/lithic-go/issues/334)) ([d4754a6](https://github.com/lithic-com/lithic-go/commit/d4754a6110b71c68f5de87a95b08335c43a2c55c))

## 0.40.1 (2024-07-31)

Full Changelog: [v0.40.0...v0.40.1](https://github.com/lithic-com/lithic-go/compare/v0.40.0...v0.40.1)

### Bug Fixes

* handle nil pagination responses when HTTP status is 200 ([#328](https://github.com/lithic-com/lithic-go/issues/328)) ([d53c62f](https://github.com/lithic-com/lithic-go/commit/d53c62f2d38181f6b40fe5b6accf04e406f78f07))

## 0.40.0 (2024-07-23)

Full Changelog: [v0.39.0...v0.40.0](https://github.com/lithic-com/lithic-go/compare/v0.39.0...v0.40.0)

### ⚠ BREAKING CHANGES

* **api:** deprecate 'auth rule token' in 'card' and 'account holder' models ([#325](https://github.com/lithic-com/lithic-go/issues/325))

### Features

* **api:** deprecate 'auth rule token' in 'card' and 'account holder' models ([#325](https://github.com/lithic-com/lithic-go/issues/325)) ([364e58b](https://github.com/lithic-com/lithic-go/commit/364e58bfefd38d388b04e010c6cade77ec98f1ad))


### Chores

* **ci:** remove unused release doctor ([#322](https://github.com/lithic-com/lithic-go/issues/322)) ([3a3fe06](https://github.com/lithic-com/lithic-go/commit/3a3fe06eb1f02d7d9c27a823c29489a759df3ced))
* **tests:** update prism version ([#324](https://github.com/lithic-com/lithic-go/issues/324)) ([2b65acd](https://github.com/lithic-com/lithic-go/commit/2b65acdb5ec1c6fa295326cf97f362b2f6502f59))

## 0.39.0 (2024-07-19)

Full Changelog: [v0.38.0...v0.39.0](https://github.com/lithic-com/lithic-go/compare/v0.38.0...v0.39.0)

### Features

* **api:** add method to retrieve a transaction's enhanced commercial data ([#321](https://github.com/lithic-com/lithic-go/issues/321)) ([0f46dd0](https://github.com/lithic-com/lithic-go/commit/0f46dd092e69eb46a7cdd8ff8a557f68ed2ae348))


### Chores

* **ci:** limit release doctor target branches ([#319](https://github.com/lithic-com/lithic-go/issues/319)) ([3254f11](https://github.com/lithic-com/lithic-go/commit/3254f1126beea5cf28b0ce503bc55108d1b201a8))

## 0.38.0 (2024-07-17)

Full Changelog: [v0.37.0...v0.38.0](https://github.com/lithic-com/lithic-go/compare/v0.37.0...v0.38.0)

### Features

* **api:** updates ([#317](https://github.com/lithic-com/lithic-go/issues/317)) ([ed54c59](https://github.com/lithic-com/lithic-go/commit/ed54c597883f6ca3a71b52e8b4267ff566cdfbac))

## 0.37.0 (2024-07-11)

Full Changelog: [v0.36.3...v0.37.0](https://github.com/lithic-com/lithic-go/compare/v0.36.3...v0.37.0)

### Features

* **api:** param 'FinancialAccountToken' for 'ExternalBankAccountService.New()' is now required ([#315](https://github.com/lithic-com/lithic-go/issues/315)) ([76303f0](https://github.com/lithic-com/lithic-go/commit/76303f0e8ff486d69356fe6e25feb3c1eb37e034))

## 0.36.3 (2024-07-11)

Full Changelog: [v0.36.2...v0.36.3](https://github.com/lithic-com/lithic-go/compare/v0.36.2...v0.36.3)

### Chores

* **ci:** also run workflows for PRs targeting `next` ([#312](https://github.com/lithic-com/lithic-go/issues/312)) ([7f78938](https://github.com/lithic-com/lithic-go/commit/7f789384e0d13aa8f752ac23cbc1073b85e9302d))


### Documentation

* **examples:** update example values ([#314](https://github.com/lithic-com/lithic-go/issues/314)) ([d998e57](https://github.com/lithic-com/lithic-go/commit/d998e579c22aa15fe92128070d70f7829782bab1))

## 0.36.2 (2024-07-07)

Full Changelog: [v0.36.1...v0.36.2](https://github.com/lithic-com/lithic-go/compare/v0.36.1...v0.36.2)

### Bug Fixes

* **internal:** fix MarshalJSON logic for interface elemnets ([#311](https://github.com/lithic-com/lithic-go/issues/311)) ([6663ba1](https://github.com/lithic-com/lithic-go/commit/6663ba166c8c44d5f49a8f29fc8580b7c3b6cb81))
* use slice instead of appending to r.Options ([#309](https://github.com/lithic-com/lithic-go/issues/309)) ([82edf46](https://github.com/lithic-com/lithic-go/commit/82edf46b49df41c5e1ce7bc9377c0fde3420b204))


### Chores

* gitignore test server logs ([#307](https://github.com/lithic-com/lithic-go/issues/307)) ([e0076c5](https://github.com/lithic-com/lithic-go/commit/e0076c5f9efcbf284f65bb5ea2cb6320b5f98779))
* **internal:** improve deserialization of embedded structs ([#310](https://github.com/lithic-com/lithic-go/issues/310)) ([5abc98f](https://github.com/lithic-com/lithic-go/commit/5abc98fcb88479a111a7e598edea265e0d262d9b))

## 0.36.1 (2024-06-21)

Full Changelog: [v0.36.0...v0.36.1](https://github.com/lithic-com/lithic-go/compare/v0.36.0...v0.36.1)

### Bug Fixes

* fix ExtraFields serialization / deserialization ([#305](https://github.com/lithic-com/lithic-go/issues/305)) ([7ccfaeb](https://github.com/lithic-com/lithic-go/commit/7ccfaeb5f53a5aa6a5b6da0707cd702eca57b5a2))

## 0.36.0 (2024-06-21)

Full Changelog: [v0.35.0...v0.36.0](https://github.com/lithic-com/lithic-go/compare/v0.35.0...v0.36.0)

### ⚠ BREAKING CHANGES

* **api:** remove unused event type 'statement.created'
* **api:** remove unused business account type
* **api:** remove unused embed request params type
* **api:** updates ([#303](https://github.com/lithic-com/lithic-go/issues/303))

### Features

* **api:** add 'reverse' method for book transfers ([ab7fa77](https://github.com/lithic-com/lithic-go/commit/ab7fa7774fd5b8691dd11bc28ad8a1d259a2802c))
* **api:** add field 'trace numbers' to payment method attribute model ([ab7fa77](https://github.com/lithic-com/lithic-go/commit/ab7fa7774fd5b8691dd11bc28ad8a1d259a2802c))
* **api:** remove unused business account type ([ab7fa77](https://github.com/lithic-com/lithic-go/commit/ab7fa7774fd5b8691dd11bc28ad8a1d259a2802c))
* **api:** remove unused embed request params type ([ab7fa77](https://github.com/lithic-com/lithic-go/commit/ab7fa7774fd5b8691dd11bc28ad8a1d259a2802c))
* **api:** remove unused event type 'statement.created' ([ab7fa77](https://github.com/lithic-com/lithic-go/commit/ab7fa7774fd5b8691dd11bc28ad8a1d259a2802c))
* **api:** updates ([#303](https://github.com/lithic-com/lithic-go/issues/303)) ([ab7fa77](https://github.com/lithic-com/lithic-go/commit/ab7fa7774fd5b8691dd11bc28ad8a1d259a2802c))

## 0.35.0 (2024-06-12)

Full Changelog: [v0.34.1...v0.35.0](https://github.com/lithic-com/lithic-go/compare/v0.34.1...v0.35.0)

### Features

* **api:** updates ([#301](https://github.com/lithic-com/lithic-go/issues/301)) ([f6b09d4](https://github.com/lithic-com/lithic-go/commit/f6b09d426a5beaba3c385cd0edef3018542fbc34))

## 0.34.1 (2024-06-06)

Full Changelog: [v0.34.0...v0.34.1](https://github.com/lithic-com/lithic-go/compare/v0.34.0...v0.34.1)

### Bug Fixes

* fix port function for interface{} types ([#299](https://github.com/lithic-com/lithic-go/issues/299)) ([6510ee8](https://github.com/lithic-com/lithic-go/commit/6510ee8a4a95381baf5d2fdbb41f77ec4ab41604))

## 0.34.0 (2024-06-05)

Full Changelog: [v0.33.1...v0.34.0](https://github.com/lithic-com/lithic-go/compare/v0.33.1...v0.34.0)

### ⚠ BREAKING CHANGES

* **api:** remove some endpoints and other API updates ([#297](https://github.com/lithic-com/lithic-go/issues/297))

### Features

* **api:** remove some endpoints and other API updates ([#297](https://github.com/lithic-com/lithic-go/issues/297)) ([0fdb299](https://github.com/lithic-com/lithic-go/commit/0fdb299059fba0542cc65ec4c156791d46b55852))

## 0.33.1 (2024-06-03)

Full Changelog: [v0.33.0...v0.33.1](https://github.com/lithic-com/lithic-go/compare/v0.33.0...v0.33.1)

### Bug Fixes

* **internal:** fix the way that unions are deserialized in nested arrays ([#295](https://github.com/lithic-com/lithic-go/issues/295)) ([42ba4ad](https://github.com/lithic-com/lithic-go/commit/42ba4ad8b02dfa4482ec0dbecae5a3a74a9c5c87))

## 0.33.0 (2024-05-30)

Full Changelog: [v0.32.0...v0.33.0](https://github.com/lithic-com/lithic-go/compare/v0.32.0...v0.33.0)

### Features

* **api:** update detailed_results enum values ([#293](https://github.com/lithic-com/lithic-go/issues/293)) ([e6196d0](https://github.com/lithic-com/lithic-go/commit/e6196d0e2e73bb6a05c40f41e1b8c84b63dd9f73))

## 0.32.0 (2024-05-29)

Full Changelog: [v0.31.0...v0.32.0](https://github.com/lithic-com/lithic-go/compare/v0.31.0...v0.32.0)

### Features

* **api:** add simulate_receipt and simulate_action endpoints ([#291](https://github.com/lithic-com/lithic-go/issues/291)) ([7280fe3](https://github.com/lithic-com/lithic-go/commit/7280fe31cd84fa05b5aeef4cadee31796e9eb70d))

## 0.31.0 (2024-05-29)

Full Changelog: [v0.30.0...v0.31.0](https://github.com/lithic-com/lithic-go/compare/v0.30.0...v0.31.0)

### Features

* **api:** updates ([#290](https://github.com/lithic-com/lithic-go/issues/290)) ([4ade761](https://github.com/lithic-com/lithic-go/commit/4ade761a4a1def031fe2ff457987e04425c4a82b))
* better validation of path params ([#287](https://github.com/lithic-com/lithic-go/issues/287)) ([bfbf2f5](https://github.com/lithic-com/lithic-go/commit/bfbf2f53a1247b4a0c4f4c290e5ffc9ce4e52eb7))


### Chores

* **internal:** fix format script ([#289](https://github.com/lithic-com/lithic-go/issues/289)) ([4a68229](https://github.com/lithic-com/lithic-go/commit/4a68229f455a96c7b555555af82a52ce04c1665c))
* **internal:** support parsing other json content types ([#284](https://github.com/lithic-com/lithic-go/issues/284)) ([7dd0761](https://github.com/lithic-com/lithic-go/commit/7dd0761e35c245ef806ad817a0688d5158d17435))
* **tests:** update some example values ([#286](https://github.com/lithic-com/lithic-go/issues/286)) ([d97dc10](https://github.com/lithic-com/lithic-go/commit/d97dc105214fd08b388ec984f19c981decb5734e))

## 0.30.0 (2024-05-15)

Full Changelog: [v0.29.0...v0.30.0](https://github.com/lithic-com/lithic-go/compare/v0.29.0...v0.30.0)

### Features

* propagate resource description field from stainless config to SDK docs ([#280](https://github.com/lithic-com/lithic-go/issues/280)) ([4f9d6c1](https://github.com/lithic-com/lithic-go/commit/4f9d6c1e0e23c946f8ca254cd65a8f9ccd33d177))


### Bug Fixes

* fix reading the error body more than once ([#283](https://github.com/lithic-com/lithic-go/issues/283)) ([301e35b](https://github.com/lithic-com/lithic-go/commit/301e35b5a1577f394b45f574df61ed6e6efb325d))


### Chores

* **docs:** add SECURITY.md ([#281](https://github.com/lithic-com/lithic-go/issues/281)) ([4fb5392](https://github.com/lithic-com/lithic-go/commit/4fb5392f86a7d0ea73a238919e0024dcc9afaed7))
* **internal:** add slightly better logging to scripts ([#282](https://github.com/lithic-com/lithic-go/issues/282)) ([a646ba8](https://github.com/lithic-com/lithic-go/commit/a646ba8cf8d57b417fa88ffa14886d0c8322111a))
* **internal:** fix bootstrap script ([#277](https://github.com/lithic-com/lithic-go/issues/277)) ([80006cf](https://github.com/lithic-com/lithic-go/commit/80006cf47d3a104a4fee0dfdbbb58ae0801374d5))

## 0.29.0 (2024-05-01)

Full Changelog: [v0.28.0...v0.29.0](https://github.com/lithic-com/lithic-go/compare/v0.28.0...v0.29.0)

### Features

* **api:** changes to balance-related return types and other API changes ([#272](https://github.com/lithic-com/lithic-go/issues/272)) ([8fd8a7c](https://github.com/lithic-com/lithic-go/commit/8fd8a7c2eed94a8a354206ca2dd6a1b0b45a81fd))
* **api:** updates ([#264](https://github.com/lithic-com/lithic-go/issues/264)) ([6442564](https://github.com/lithic-com/lithic-go/commit/644256495e9b85d33a38ef81a2d0c8b523a566e9))
* **api:** updates ([#269](https://github.com/lithic-com/lithic-go/issues/269)) ([0562c47](https://github.com/lithic-com/lithic-go/commit/0562c47d4c685ecf7d4c9aa3f3be5377026e144f))
* **api:** updates ([#276](https://github.com/lithic-com/lithic-go/issues/276)) ([fa52e34](https://github.com/lithic-com/lithic-go/commit/fa52e34c82997485dd5b33e8db023f471d89c86b))
* **option:** add option to provide a raw request body ([#267](https://github.com/lithic-com/lithic-go/issues/267)) ([071d6e6](https://github.com/lithic-com/lithic-go/commit/071d6e653ce9709c8ee04e7fc5afd0f65e0e932a))
* update model params behavior ([#262](https://github.com/lithic-com/lithic-go/issues/262)) ([05a3532](https://github.com/lithic-com/lithic-go/commit/05a3532bc919a455a960f9f7d233766b1062f283))


### Bug Fixes

* make shared package public ([#273](https://github.com/lithic-com/lithic-go/issues/273)) ([00a7799](https://github.com/lithic-com/lithic-go/commit/00a7799ffbff16f8f906651cd8ea774c716e0680))
* **test:** fix test github actions job ([#275](https://github.com/lithic-com/lithic-go/issues/275)) ([0e4ccdd](https://github.com/lithic-com/lithic-go/commit/0e4ccddebba350ed6431ff68427c7d286d2c3f49))


### Chores

* change test names ([#265](https://github.com/lithic-com/lithic-go/issues/265)) ([22a01b7](https://github.com/lithic-com/lithic-go/commit/22a01b74b9b89e07eaed009f6231565a68a5d0b9))
* **internal:** add scripts/test, scripts/mock and add ci job ([#274](https://github.com/lithic-com/lithic-go/issues/274)) ([13d5670](https://github.com/lithic-com/lithic-go/commit/13d5670f6a0e36aa6a457599302d6f04ab542768))
* **internal:** fix Port function for number and boolean enums ([#271](https://github.com/lithic-com/lithic-go/issues/271)) ([c37e9d6](https://github.com/lithic-com/lithic-go/commit/c37e9d63e2114a011ccfd34e9f5733ca03014e9c))
* **internal:** formatting ([#266](https://github.com/lithic-com/lithic-go/issues/266)) ([c453766](https://github.com/lithic-com/lithic-go/commit/c4537667071f9af0e98f12609d745081eebd0734))
* **internal:** use actions/checkout@v4 for codeflow ([#270](https://github.com/lithic-com/lithic-go/issues/270)) ([429a92f](https://github.com/lithic-com/lithic-go/commit/429a92fd2ef06c5e71268ec7cf964c7afac1d2a4))


### Build System

* configure UTF-8 locale in devcontainer ([#268](https://github.com/lithic-com/lithic-go/issues/268)) ([a34339a](https://github.com/lithic-com/lithic-go/commit/a34339a656e9f88244e06955df7bc3edd2649526))

## 0.28.0 (2024-04-05)

Full Changelog: [v0.27.0...v0.28.0](https://github.com/lithic-com/lithic-go/compare/v0.27.0...v0.28.0)

### Features

* **api:** add detailed result CARD_NOT_ACTIVATED ([#259](https://github.com/lithic-com/lithic-go/issues/259)) ([ffcb5e7](https://github.com/lithic-com/lithic-go/commit/ffcb5e794936921c69c09b4fbffe08524d49fee8))
* **api:** add event type digital_wallet.tokenization_two_factor_authentication_code_sent ([#257](https://github.com/lithic-com/lithic-go/issues/257)) ([787ff07](https://github.com/lithic-com/lithic-go/commit/787ff07d9b3d3b9c873cde5660e98ba32916c5e8))
* **api:** add params spend_limit and spend_velocity ([#258](https://github.com/lithic-com/lithic-go/issues/258)) ([df6010a](https://github.com/lithic-com/lithic-go/commit/df6010a9a40d5cf5f6647ca59967d51d3dd5dee5))
* **api:** add settlement_report.updated enum ([#248](https://github.com/lithic-com/lithic-go/issues/248)) ([4ffb933](https://github.com/lithic-com/lithic-go/commit/4ffb93337f866631f7f15fce98d48e2cb0831414))
* **api:** update financial transaction status enum ([#254](https://github.com/lithic-com/lithic-go/issues/254)) ([1f21e5b](https://github.com/lithic-com/lithic-go/commit/1f21e5b12b057eec4be1d9200e69520707ef4389))
* **api:** update link to encrypted PIN block docs ([#261](https://github.com/lithic-com/lithic-go/issues/261)) ([e2c18b3](https://github.com/lithic-com/lithic-go/commit/e2c18b3789fc877348fbe7611a108bf66ae788e7))
* **client:** implement raw requests methods on client ([#252](https://github.com/lithic-com/lithic-go/issues/252)) ([445089d](https://github.com/lithic-com/lithic-go/commit/445089d567cff012c9f1de5acf1a993954ca0242))


### Chores

* **internal:** implement Port function in apijson ([#260](https://github.com/lithic-com/lithic-go/issues/260)) ([f6b0ce2](https://github.com/lithic-com/lithic-go/commit/f6b0ce282a82e431c2749ded09457f5468426b0b))
* **internal:** move pagination types to pagination package ([#253](https://github.com/lithic-com/lithic-go/issues/253)) ([c9dcf15](https://github.com/lithic-com/lithic-go/commit/c9dcf1598bd15c33816157c8ca8ebc4edf435fab))
* **internal:** use a time zone less likely to conflict with the local one ([#256](https://github.com/lithic-com/lithic-go/issues/256)) ([d62266f](https://github.com/lithic-com/lithic-go/commit/d62266febe9f804d765e77647fc66dc0a506b1b5))


### Documentation

* fix typo in docstring for Null() ([#251](https://github.com/lithic-com/lithic-go/issues/251)) ([9787ff1](https://github.com/lithic-com/lithic-go/commit/9787ff10c0c2600dcc93d9e4c2def571324b8f75))
* **readme:** document file uploads ([#250](https://github.com/lithic-com/lithic-go/issues/250)) ([0d7e97c](https://github.com/lithic-com/lithic-go/commit/0d7e97c9ab557f68e226857010e36ed22e4aab15))

## 0.27.0 (2024-03-21)

Full Changelog: [v0.26.1...v0.27.0](https://github.com/lithic-com/lithic-go/compare/v0.26.1...v0.27.0)

### Features

* add IsKnown method to enums ([#244](https://github.com/lithic-com/lithic-go/issues/244)) ([40a5087](https://github.com/lithic-com/lithic-go/commit/40a5087aed7e1837963ec6b4ed9cf60cf753a730))
* **api:** adds closed state ([#247](https://github.com/lithic-com/lithic-go/issues/247)) ([4d2c127](https://github.com/lithic-com/lithic-go/commit/4d2c1272d29d85396a6761e7fae3948e8a3cce73))
* **api:** updates ([#246](https://github.com/lithic-com/lithic-go/issues/246)) ([57dab3a](https://github.com/lithic-com/lithic-go/commit/57dab3ad77824e4b13fff8efc7e2320f773993bc))
* set user-agent header by default when making requests ([#238](https://github.com/lithic-com/lithic-go/issues/238)) ([58da383](https://github.com/lithic-com/lithic-go/commit/58da3834006479f1b9fd1c4f8e26062957de61fc))


### Chores

* add back examples ([dc9c260](https://github.com/lithic-com/lithic-go/commit/dc9c260a686eb9ca92ed4400eb6b676a63140ba4))
* add back removed code ([c46da60](https://github.com/lithic-com/lithic-go/commit/c46da609cd7a9f2b514e9c4d2451824237eef986))
* **internal:** update generated pragma comment ([#243](https://github.com/lithic-com/lithic-go/issues/243)) ([4671964](https://github.com/lithic-com/lithic-go/commit/4671964bb0355d3b4c05f1a9d865f4967a402079))
* temporarily remove examples for migration ([0fe6406](https://github.com/lithic-com/lithic-go/commit/0fe64063882e32404db75192517c2f1528c96b24))
* temporarily remove various code as part of refactor ([#241](https://github.com/lithic-com/lithic-go/issues/241)) ([9766a3a](https://github.com/lithic-com/lithic-go/commit/9766a3a6839cdf63f55c5b9818c5e95796aa2474))


### Documentation

* fix typo in CONTRIBUTING.md ([#242](https://github.com/lithic-com/lithic-go/issues/242)) ([7d03703](https://github.com/lithic-com/lithic-go/commit/7d03703f3725f3516aeddef2d7bcf7efda851896))
* **readme:** consistent use of sentence case in headings ([#245](https://github.com/lithic-com/lithic-go/issues/245)) ([526f33f](https://github.com/lithic-com/lithic-go/commit/526f33fb3606261cc2accda2a6f0a45c9825e873))

## 0.26.1 (2024-03-12)

Full Changelog: [v0.26.0...v0.26.1](https://github.com/lithic-com/lithic-go/compare/v0.26.0...v0.26.1)

### Bug Fixes

* **client:** don't include ? in path unless necessary ([#236](https://github.com/lithic-com/lithic-go/issues/236)) ([c3ab277](https://github.com/lithic-com/lithic-go/commit/c3ab277a354e094bf3ad8f2d4cfa94ebbbf9704f))

## 0.26.0 (2024-03-12)

Full Changelog: [v0.25.0...v0.26.0](https://github.com/lithic-com/lithic-go/compare/v0.25.0...v0.26.0)

### Features

* implement public RawJSON of response structs ([#231](https://github.com/lithic-com/lithic-go/issues/231)) ([df76ab0](https://github.com/lithic-com/lithic-go/commit/df76ab0abebdda1ee03e85288d051f4eef23b670))


### Bug Fixes

* fix String() behavior of param.Field ([#235](https://github.com/lithic-com/lithic-go/issues/235)) ([df2d179](https://github.com/lithic-com/lithic-go/commit/df2d179c5a4b6899816cc45cd57ca826a8edfd0c))


### Chores

* **internal:** improve union deserialization logic ([#233](https://github.com/lithic-com/lithic-go/issues/233)) ([b969527](https://github.com/lithic-com/lithic-go/commit/b969527514f57b8ec7abff1da1d0d0ed50f5ab88))


### Documentation

* **contributing:** add a CONTRIBUTING.md ([#234](https://github.com/lithic-com/lithic-go/issues/234)) ([a3347c8](https://github.com/lithic-com/lithic-go/commit/a3347c8e42a0997070f56c87f9fabcc4b4cc8a7b))

## 0.25.0 (2024-02-29)

Full Changelog: [v0.24.0...v0.25.0](https://github.com/lithic-com/lithic-go/compare/v0.24.0...v0.25.0)

### Features

* **api:** create financial account and retry microdeposits endpoints ([#226](https://github.com/lithic-com/lithic-go/issues/226)) ([c52f602](https://github.com/lithic-com/lithic-go/commit/c52f602fbc00e252a693cf01306eebb707ef0278))
* **api:** tokenizations ([#228](https://github.com/lithic-com/lithic-go/issues/228)) ([957d974](https://github.com/lithic-com/lithic-go/commit/957d974fa6a613ed73bca32913a8dcd56de2f69c))
* **api:** update financial_account_type and documentation ([#225](https://github.com/lithic-com/lithic-go/issues/225)) ([e81a342](https://github.com/lithic-com/lithic-go/commit/e81a342fa9f1450b53ef6e4749405ef72e3072ed))
* **api:** updates ([#229](https://github.com/lithic-com/lithic-go/issues/229)) ([825ff7e](https://github.com/lithic-com/lithic-go/commit/825ff7e599dfa1b03b39e87ab74c7f64f6dcf9a1))


### Chores

* **internal:** bump timeout threshold in tests ([#221](https://github.com/lithic-com/lithic-go/issues/221)) ([87470fd](https://github.com/lithic-com/lithic-go/commit/87470fdbb0c4d8a25710a9d39a28cdd1e8c4bce5))
* **internal:** refactor release environment script ([#223](https://github.com/lithic-com/lithic-go/issues/223)) ([5dfab6d](https://github.com/lithic-com/lithic-go/commit/5dfab6d5879ec2c9e74738963918dece70eb82d2))
* **internal:** update deps ([#227](https://github.com/lithic-com/lithic-go/issues/227)) ([c9fc50f](https://github.com/lithic-com/lithic-go/commit/c9fc50f92bd758a2e5f699ad78715cbac130ce2e))


### Documentation

* **readme:** improve wording ([#230](https://github.com/lithic-com/lithic-go/issues/230)) ([dc0dceb](https://github.com/lithic-com/lithic-go/commit/dc0dcebcfed1775186543dac372f63c4ca3b43a8))

## 0.24.0 (2024-02-08)

Full Changelog: [v0.23.0...v0.24.0](https://github.com/lithic-com/lithic-go/compare/v0.23.0...v0.24.0)

### Features

* **api:** updates ([#218](https://github.com/lithic-com/lithic-go/issues/218)) ([88f852f](https://github.com/lithic-com/lithic-go/commit/88f852f31286177ef8ed19053cd8601b40778f76))


### Chores

* **tests:** add integration test for pagination ([#220](https://github.com/lithic-com/lithic-go/issues/220)) ([95776ad](https://github.com/lithic-com/lithic-go/commit/95776ad7a03481054d52a70ebb00c4d32a361148))

## 0.23.0 (2024-02-06)

Full Changelog: [v0.22.0...v0.23.0](https://github.com/lithic-com/lithic-go/compare/v0.22.0...v0.23.0)

### Features

* **api:** add `account_token` and `card_program_token` to `Card` ([#214](https://github.com/lithic-com/lithic-go/issues/214)) ([4b08af3](https://github.com/lithic-com/lithic-go/commit/4b08af38f6055c6f16f363ea11ac6789c13a64e4))


### Chores

* **interal:** make link to api.md relative ([#216](https://github.com/lithic-com/lithic-go/issues/216)) ([a8187ea](https://github.com/lithic-com/lithic-go/commit/a8187ea13cdda8aab9c26fdb1da55f70b41d8505))
* **internal:** adjust formatting ([#217](https://github.com/lithic-com/lithic-go/issues/217)) ([db8cb51](https://github.com/lithic-com/lithic-go/commit/db8cb512e118aa8d46de5b14c4a517ce2d71f350))

## 0.22.0 (2024-01-31)

Full Changelog: [v0.21.0...v0.22.0](https://github.com/lithic-com/lithic-go/compare/v0.21.0...v0.22.0)

### Features

* remove idempotency headers ([#213](https://github.com/lithic-com/lithic-go/issues/213)) ([6847554](https://github.com/lithic-com/lithic-go/commit/68475543a479ce56c8fadfcec99326949f16c04a))


### Chores

* **internal:** support pre-release versioning ([#211](https://github.com/lithic-com/lithic-go/issues/211)) ([4feaa28](https://github.com/lithic-com/lithic-go/commit/4feaa28aa0df2ab2bcb55e322eff4c570bcdef42))

## 0.21.0 (2024-01-29)

Full Changelog: [v0.20.0...v0.21.0](https://github.com/lithic-com/lithic-go/compare/v0.20.0...v0.21.0)

### Features

* **api:** add search_by_pan endpoint ([#208](https://github.com/lithic-com/lithic-go/issues/208)) ([468d95b](https://github.com/lithic-com/lithic-go/commit/468d95b6f654a47d2bf1dac018ac67d52632f798))


### Bug Fixes

* parse date-time strings more leniently ([#210](https://github.com/lithic-com/lithic-go/issues/210)) ([96b2359](https://github.com/lithic-com/lithic-go/commit/96b2359c878ac95fc7c5143febed0f1824c6ead0))

## 0.20.0 (2024-01-23)

Full Changelog: [v0.19.2...v0.20.0](https://github.com/lithic-com/lithic-go/compare/v0.19.2...v0.20.0)

### ⚠ BREAKING CHANGES

* **api:** change account holder creation response, new settlement detail type ([#207](https://github.com/lithic-com/lithic-go/issues/207))

### Features

* **api:** change account holder creation response, new settlement detail type ([#207](https://github.com/lithic-com/lithic-go/issues/207)) ([fe8b9f5](https://github.com/lithic-com/lithic-go/commit/fe8b9f541612fbc7a4ee0d299a47721516475e1f))


### Chores

* **ci:** rely on Stainless GitHub App for releases ([#205](https://github.com/lithic-com/lithic-go/issues/205)) ([a249b28](https://github.com/lithic-com/lithic-go/commit/a249b28e94adbc63ce68aaea25780b7753762e56))

## 0.19.2 (2024-01-17)

Full Changelog: [v0.19.1...v0.19.2](https://github.com/lithic-com/lithic-go/compare/v0.19.1...v0.19.2)

### Bug Fixes

* **test:** avoid test failures when SKIP_MOCK_TESTS is not set ([#204](https://github.com/lithic-com/lithic-go/issues/204)) ([e100ac3](https://github.com/lithic-com/lithic-go/commit/e100ac3662f42c6b9ea3e1058278b7dbf58ff3cd))


### Chores

* **internal:** speculative retry-after-ms support ([#203](https://github.com/lithic-com/lithic-go/issues/203)) ([aa805ee](https://github.com/lithic-com/lithic-go/commit/aa805eecb9d1c023d3128a00ddef9ed65cdb6ffc))

## 0.19.1 (2024-01-17)

Full Changelog: [v0.19.0...v0.19.1](https://github.com/lithic-com/lithic-go/compare/v0.19.0...v0.19.1)

### Features

* **api:** updates ([#201](https://github.com/lithic-com/lithic-go/issues/201)) ([0be0a85](https://github.com/lithic-com/lithic-go/commit/0be0a85d06c1d4ec377a96d47726b990d5ca42a7))


### Documentation

* **readme:** improve api reference ([#199](https://github.com/lithic-com/lithic-go/issues/199)) ([1cecf89](https://github.com/lithic-com/lithic-go/commit/1cecf89c28f7dd6e343ea5cc66273860862ee776))

## 0.19.0 (2024-01-09)

Full Changelog: [v0.18.0...v0.19.0](https://github.com/lithic-com/lithic-go/compare/v0.18.0...v0.19.0)

### Features

* **api:** add card renew endpoint ([#198](https://github.com/lithic-com/lithic-go/issues/198)) ([c37e540](https://github.com/lithic-com/lithic-go/commit/c37e540afcb9799aa1de648898c86a77cb75cb05))


### Chores

* add .keep files for examples and custom code directories ([#197](https://github.com/lithic-com/lithic-go/issues/197)) ([182d57a](https://github.com/lithic-com/lithic-go/commit/182d57a9996c02db2ed592615322f3b69e485cb6))
* **internal:** bump license ([#194](https://github.com/lithic-com/lithic-go/issues/194)) ([1267146](https://github.com/lithic-com/lithic-go/commit/1267146acf1efd9971287c036848e2d36d998ac5))
* **internal:** minor updates to pagination ([#195](https://github.com/lithic-com/lithic-go/issues/195)) ([80148a3](https://github.com/lithic-com/lithic-go/commit/80148a3aa0025ebda035e072cd4d93b55aa90242))


### Documentation

* **options:** fix link to readme ([#192](https://github.com/lithic-com/lithic-go/issues/192)) ([37f4590](https://github.com/lithic-com/lithic-go/commit/37f45903423d68297c5f415338527af5b4b6e2ec))


### Refactors

* remove excess whitespace ([#196](https://github.com/lithic-com/lithic-go/issues/196)) ([492ca26](https://github.com/lithic-com/lithic-go/commit/492ca26551b95231bc96900f87d5eb8ab2c92fee))

## 0.18.0 (2023-12-18)

Full Changelog: [v0.17.0...v0.18.0](https://github.com/lithic-com/lithic-go/compare/v0.17.0...v0.18.0)

### Features

* **api:** remove /auth_stream enrollment endpoints ([#191](https://github.com/lithic-com/lithic-go/issues/191)) ([72e530b](https://github.com/lithic-com/lithic-go/commit/72e530b17745df6fcc4b3dc52f12bce0aad0242b))


### Chores

* **ci:** run release workflow once per day ([#189](https://github.com/lithic-com/lithic-go/issues/189)) ([ee96175](https://github.com/lithic-com/lithic-go/commit/ee96175b780f4994810e4228eaa20234894b573b))

## 0.17.0 (2023-12-15)

Full Changelog: [v0.16.0...v0.17.0](https://github.com/lithic-com/lithic-go/compare/v0.16.0...v0.17.0)

### Features

* **api:** rename `token` and `type` to `financial_account_token` and `financial_account_type` ([#188](https://github.com/lithic-com/lithic-go/issues/188)) ([e031830](https://github.com/lithic-com/lithic-go/commit/e031830fa7295d76f449d1becf4bd83dc5f76003))
* **internal:** fallback to json serialization if no serialization methods are defined ([#187](https://github.com/lithic-com/lithic-go/issues/187)) ([7a227de](https://github.com/lithic-com/lithic-go/commit/7a227de3c83785068395225f22ead2fb48e74d77))

## 0.16.0 (2023-12-05)

Full Changelog: [v0.15.0...v0.16.0](https://github.com/lithic-com/lithic-go/compare/v0.15.0...v0.16.0)

### Features

* **api:** remove `CLOSED` account enum and update docstrings ([#184](https://github.com/lithic-com/lithic-go/issues/184)) ([60b3df2](https://github.com/lithic-com/lithic-go/commit/60b3df2099fac7f0932d1e62799c742483efa0c7))

## 0.15.0 (2023-11-28)

Full Changelog: [v0.14.1...v0.15.0](https://github.com/lithic-com/lithic-go/compare/v0.14.1...v0.15.0)

### Features

* **api:** add `get spend_limits` endpoints to `cards` and `accounts` ([#180](https://github.com/lithic-com/lithic-go/issues/180)) ([134e699](https://github.com/lithic-com/lithic-go/commit/134e699e8a32113ba3f894a153d3d37403b22c79))

## 0.14.1 (2023-11-17)

Full Changelog: [v0.14.0...v0.14.1](https://github.com/lithic-com/lithic-go/compare/v0.14.0...v0.14.1)

### Bug Fixes

* stop sending default idempotency headers with GET requests ([#179](https://github.com/lithic-com/lithic-go/issues/179)) ([6dc4ba1](https://github.com/lithic-com/lithic-go/commit/6dc4ba1eea0404c372f1892117a175816c354c5a))


### Chores

* **internal:** update stats file ([#177](https://github.com/lithic-com/lithic-go/issues/177)) ([8f78112](https://github.com/lithic-com/lithic-go/commit/8f7811238c22c2a97cf705dbfdc5e3ef16ea1dd1))

## 0.14.0 (2023-11-16)

Full Changelog: [v0.13.0...v0.14.0](https://github.com/lithic-com/lithic-go/compare/v0.13.0...v0.14.0)

### Features

* **api:** updates ([#176](https://github.com/lithic-com/lithic-go/issues/176)) ([341e188](https://github.com/lithic-com/lithic-go/commit/341e1884699b2073ac93266a1066fee86f5a3df0))


### Refactors

* do not include `JSON` fields when serialising back to json ([#174](https://github.com/lithic-com/lithic-go/issues/174)) ([62660b3](https://github.com/lithic-com/lithic-go/commit/62660b3b27a5a2d09e5067ebef13fe26f8f5e3de))

## 0.13.0 (2023-11-09)

Full Changelog: [v0.12.1...v0.13.0](https://github.com/lithic-com/lithic-go/compare/v0.12.1...v0.13.0)

### Features

* **api:** updates ([#172](https://github.com/lithic-com/lithic-go/issues/172)) ([f5f964b](https://github.com/lithic-com/lithic-go/commit/f5f964be2caa9118feebe77dac4458ba7e1f41a9))

## 0.12.1 (2023-11-08)

Full Changelog: [v0.12.0...v0.12.1](https://github.com/lithic-com/lithic-go/compare/v0.12.0...v0.12.1)

### Bug Fixes

* make options.WithHeader utils case-insensitive ([#170](https://github.com/lithic-com/lithic-go/issues/170)) ([d22eb1f](https://github.com/lithic-com/lithic-go/commit/d22eb1f24c6e012183d97a68ab82f8e68b6336c2))

## 0.12.0 (2023-11-08)

Full Changelog: [v0.11.0...v0.12.0](https://github.com/lithic-com/lithic-go/compare/v0.11.0...v0.12.0)

### Features

* **client:** allow binary returns ([#165](https://github.com/lithic-com/lithic-go/issues/165)) ([b291e7a](https://github.com/lithic-com/lithic-go/commit/b291e7a351c26ef3271be706e7befbb8b708b73b))


### Bug Fixes

* **api:** correct type for other fees details ([#169](https://github.com/lithic-com/lithic-go/issues/169)) ([9b24f3f](https://github.com/lithic-com/lithic-go/commit/9b24f3f67b5a0e254d010cf76998e732652be808))


### Documentation

* improve account holder control person documentation ([#167](https://github.com/lithic-com/lithic-go/issues/167)) ([99615cd](https://github.com/lithic-com/lithic-go/commit/99615cdec543967c9e2c28234d29f8dd1914afa9))
* **readme:** improve example snippets ([#168](https://github.com/lithic-com/lithic-go/issues/168)) ([4d6add2](https://github.com/lithic-com/lithic-go/commit/4d6add26c820292d762090ffe6b615711f2ca9b9))

## 0.11.0 (2023-11-02)

Full Changelog: [v0.10.0...v0.11.0](https://github.com/lithic-com/lithic-go/compare/v0.10.0...v0.11.0)

### Features

* **api:** add verification_attempts response property ([#164](https://github.com/lithic-com/lithic-go/issues/164)) ([d2ae13c](https://github.com/lithic-com/lithic-go/commit/d2ae13c10acee6397896751040da3f8e81fff059))
* **github:** include a devcontainer setup ([#163](https://github.com/lithic-com/lithic-go/issues/163)) ([d4f0c8a](https://github.com/lithic-com/lithic-go/commit/d4f0c8a08fdf99569c327adfda9eb92e2837938e))


### Chores

* **internal:** update gitignore ([#161](https://github.com/lithic-com/lithic-go/issues/161)) ([74c6247](https://github.com/lithic-com/lithic-go/commit/74c6247a00f12b4b6559ffa7ea09c55d65456a23))

## 0.10.0 (2023-10-26)

Full Changelog: [v0.9.0...v0.10.0](https://github.com/lithic-com/lithic-go/compare/v0.9.0...v0.10.0)

### Features

* **api:** add CardProgram and DigitalCardArt resources ([#159](https://github.com/lithic-com/lithic-go/issues/159)) ([b7fd9fd](https://github.com/lithic-com/lithic-go/commit/b7fd9fd605c93c525312835ed6e088c123ab5440))

## 0.9.0 (2023-10-24)

Full Changelog: [v0.8.3...v0.9.0](https://github.com/lithic-com/lithic-go/compare/v0.8.3...v0.9.0)

### Features

* **api:** add AUTH_STREAM_ACCESS to responder endpoints ([#154](https://github.com/lithic-com/lithic-go/issues/154)) ([479ed5c](https://github.com/lithic-com/lithic-go/commit/479ed5cbbb145f12dd99fb2eaa867467598083f9))
* **api:** add verification_failed_reason ([#153](https://github.com/lithic-com/lithic-go/issues/153)) ([21318a2](https://github.com/lithic-com/lithic-go/commit/21318a2f4112fbfc7985ff88ba0ba424c64b2950))
* **api:** updates ([#152](https://github.com/lithic-com/lithic-go/issues/152)) ([f04846c](https://github.com/lithic-com/lithic-go/commit/f04846c1b17dc8a37d9febb64a7b2a7fd68c149e))
* **client:** adjust retry behavior ([#155](https://github.com/lithic-com/lithic-go/issues/155)) ([da9d8df](https://github.com/lithic-com/lithic-go/commit/da9d8df3aa6e44b0c1dd0fb28acb3f13ce7d99b9))


### Chores

* **internal:** rearrange client arguments ([#147](https://github.com/lithic-com/lithic-go/issues/147)) ([1d6367b](https://github.com/lithic-com/lithic-go/commit/1d6367be119cc184e3bcbe17d946a940bd9bf1ae))
* **internal:** reorder code ([#150](https://github.com/lithic-com/lithic-go/issues/150)) ([19d089b](https://github.com/lithic-com/lithic-go/commit/19d089b19af5cbe0407eef8957982470af0f2673))
* update README ([#145](https://github.com/lithic-com/lithic-go/issues/145)) ([0db60d6](https://github.com/lithic-com/lithic-go/commit/0db60d6f126e8178637444ac7a0afe4510624963))


### Documentation

* **api.md:** improve formatting of webhook helpers ([#149](https://github.com/lithic-com/lithic-go/issues/149)) ([1181762](https://github.com/lithic-com/lithic-go/commit/11817620261cbb0a8797665890254f94202cdccb))
* organisation -&gt; organization (UK to US English) ([#151](https://github.com/lithic-com/lithic-go/issues/151)) ([3741c37](https://github.com/lithic-com/lithic-go/commit/3741c37d66794baa44cfcb348df185f6724ff943))

## 0.8.3 (2023-10-11)

Full Changelog: [v0.8.2...v0.8.3](https://github.com/lithic-com/lithic-go/compare/v0.8.2...v0.8.3)

## 0.8.2 (2023-10-05)

Full Changelog: [v0.8.1...v0.8.2](https://github.com/lithic-com/lithic-go/compare/v0.8.1...v0.8.2)

### Features

* **api:** updates ([#141](https://github.com/lithic-com/lithic-go/issues/141)) ([8d31db7](https://github.com/lithic-com/lithic-go/commit/8d31db726756dc1e3450a3ef4ab0f9a85ec74e93))

## 0.8.1 (2023-10-03)

Full Changelog: [v0.8.0...v0.8.1](https://github.com/lithic-com/lithic-go/compare/v0.8.0...v0.8.1)

### Bug Fixes

* prevent index out of range bug during auto-pagination ([#139](https://github.com/lithic-com/lithic-go/issues/139)) ([84ad5e7](https://github.com/lithic-com/lithic-go/commit/84ad5e7025ca45e1b76354930f5f723e06f9a610))


### Chores

* **ci:** remove reviewer ([#137](https://github.com/lithic-com/lithic-go/issues/137)) ([3aa48ba](https://github.com/lithic-com/lithic-go/commit/3aa48bad524652597b418d4dcbbad4373ecf712e))
* **tests:** update test examples ([#140](https://github.com/lithic-com/lithic-go/issues/140)) ([805a28b](https://github.com/lithic-com/lithic-go/commit/805a28b29355776ce1e6a404133e1bda5ea0163d))

## 0.8.0 (2023-09-29)

Full Changelog: [v0.7.4...v0.8.0](https://github.com/lithic-com/lithic-go/compare/v0.7.4...v0.8.0)

### ⚠ BREAKING CHANGES

* **api:** remove `post /webhooks/account_holders` endpoint ([#133](https://github.com/lithic-com/lithic-go/issues/133))

### Refactors

* **api:** remove `post /webhooks/account_holders` endpoint ([#133](https://github.com/lithic-com/lithic-go/issues/133)) ([039145c](https://github.com/lithic-com/lithic-go/commit/039145c76c5e7b834df276e3fadf9f0e9d310c21))

## 0.7.4 (2023-09-25)

Full Changelog: [v0.7.3...v0.7.4](https://github.com/lithic-com/lithic-go/compare/v0.7.3...v0.7.4)

### Features

* **api:** add simulation endpoints, event types, fix transfer request AuthRule ([#129](https://github.com/lithic-com/lithic-go/issues/129)) ([424b35d](https://github.com/lithic-com/lithic-go/commit/424b35d6fe03f5fa9b60cbd811b163256916c815))
* improve retry behavior on context deadline ([#132](https://github.com/lithic-com/lithic-go/issues/132)) ([099165c](https://github.com/lithic-com/lithic-go/commit/099165c14901bb74d07445a1b98f157404041acc))


### Documentation

* **api.md:** rename Top Level to client name ([#130](https://github.com/lithic-com/lithic-go/issues/130)) ([68a64bd](https://github.com/lithic-com/lithic-go/commit/68a64bdf4d35f0ea6f5a63ca01a1419b24862c60))

## 0.7.3 (2023-09-15)

Full Changelog: [v0.7.2...v0.7.3](https://github.com/lithic-com/lithic-go/compare/v0.7.2...v0.7.3)

### Features

* retry on 408 Request Timeout ([#125](https://github.com/lithic-com/lithic-go/issues/125)) ([09f2dc7](https://github.com/lithic-com/lithic-go/commit/09f2dc765bd3e090f5efca803a34f56467977c11))


### Bug Fixes

* **core:** improve retry behavior and related docs ([#126](https://github.com/lithic-com/lithic-go/issues/126)) ([5b18ec6](https://github.com/lithic-com/lithic-go/commit/5b18ec69dbf9ef128961aa03abef986ca42ecaeb))

## 0.7.2 (2023-09-12)

Full Changelog: [v0.7.1...v0.7.2](https://github.com/lithic-com/lithic-go/compare/v0.7.1...v0.7.2)

### Bug Fixes

* **core:** add null check to prevent segfault when canceling context ([#120](https://github.com/lithic-com/lithic-go/issues/120)) ([91276bc](https://github.com/lithic-com/lithic-go/commit/91276bcc574b4e5c2ffe1c3501142974b7b95dde))


### Chores

* **internal:** improve reliability of cancel delay test ([#122](https://github.com/lithic-com/lithic-go/issues/122)) ([69cbd7c](https://github.com/lithic-com/lithic-go/commit/69cbd7cb296670f4faf85da170e709ece9e2d4ad))

## 0.7.1 (2023-09-11)

Full Changelog: [v0.7.0...v0.7.1](https://github.com/lithic-com/lithic-go/compare/v0.7.0...v0.7.1)

### Features

* **api:** add Simulate Return Payment endpoint ([#119](https://github.com/lithic-com/lithic-go/issues/119)) ([5e24144](https://github.com/lithic-com/lithic-go/commit/5e24144ad980f4f15e2577607fdeebe392ed1518))
* **api:** add tokenizations.simulate and correct typo'd enum  ([#117](https://github.com/lithic-com/lithic-go/issues/117)) ([773c215](https://github.com/lithic-com/lithic-go/commit/773c2157cc66177fa08c175eac9bd85c50a767ec))
* **api:** add user defined id ([#114](https://github.com/lithic-com/lithic-go/issues/114)) ([18b2fd6](https://github.com/lithic-com/lithic-go/commit/18b2fd60a1af8ee9d21e311dae2a6a1b731f8363))
* fixes tests where an array has to have unique enum values ([#115](https://github.com/lithic-com/lithic-go/issues/115)) ([2d9beb3](https://github.com/lithic-com/lithic-go/commit/2d9beb3d3ba5625648f559d8fa19ddabbe4c3841))


### Chores

* **ci:** setup workflows to create releases and release PRs ([#109](https://github.com/lithic-com/lithic-go/issues/109)) ([5a5ac6d](https://github.com/lithic-com/lithic-go/commit/5a5ac6d39ce1df0d73b271152fa163802f83f3b3))
* **internal:** cleanup test params ([#118](https://github.com/lithic-com/lithic-go/issues/118)) ([cfb99ae](https://github.com/lithic-com/lithic-go/commit/cfb99ae1aa764465194d53909073bbc894c04e9c))
* **internal:** implement inline json unmarshalling ([#113](https://github.com/lithic-com/lithic-go/issues/113)) ([2fd86e1](https://github.com/lithic-com/lithic-go/commit/2fd86e1f564eb52417d30089c963b79fb959cf75))


### Documentation

* **readme:** add link to api.md ([#116](https://github.com/lithic-com/lithic-go/issues/116)) ([1aebf6b](https://github.com/lithic-com/lithic-go/commit/1aebf6bac01228564cbc8e84b9b216bc92c2d46e))

## [0.7.0](https://github.com/lithic-com/lithic-go/compare/v0.6.8...v0.7.0) (2023-08-15)


### ⚠ BREAKING CHANGES

* **api:** change `key` to `secret` ([#102](https://github.com/lithic-com/lithic-go/issues/102))

### Features

* **api:** change `key` to `secret` ([#102](https://github.com/lithic-com/lithic-go/issues/102)) ([66a2271](https://github.com/lithic-com/lithic-go/commit/66a227152f0bb1db938c256db1764114137ae550))


### Chores

* assign default reviewers to release PRs ([#104](https://github.com/lithic-com/lithic-go/issues/104)) ([6f95aaa](https://github.com/lithic-com/lithic-go/commit/6f95aaaca4aed01adeb217b31ad80ce4454e2028))
* **client:** send Idempotency-Key header ([#105](https://github.com/lithic-com/lithic-go/issues/105)) ([68b7e7f](https://github.com/lithic-com/lithic-go/commit/68b7e7fd330dbfac504398250ee9a4fce7976a17))

## [0.6.8](https://github.com/lithic-com/lithic-go/compare/v0.6.7...v0.6.8) (2023-08-11)


### Features

* allOf models now have toXxx methods to access the separate allOf models ([#100](https://github.com/lithic-com/lithic-go/issues/100)) ([3018520](https://github.com/lithic-com/lithic-go/commit/3018520eb3c3d720cb15cb905de6c3e1e31241e9))
* **api:** add card reissue shipping options ([#99](https://github.com/lithic-com/lithic-go/issues/99)) ([8aaa9d3](https://github.com/lithic-com/lithic-go/commit/8aaa9d34312ff43d6e96630b4584f93c67e2af63))


### Bug Fixes

* **client:** correctly set multipart form data boundary ([#97](https://github.com/lithic-com/lithic-go/issues/97)) ([5785e31](https://github.com/lithic-com/lithic-go/commit/5785e31de9b183ed55763f4b0d790e94d502ce4e))

## [0.6.7](https://github.com/lithic-com/lithic-go/compare/v0.6.6...v0.6.7) (2023-08-08)


### Features

* **api:** add carrier property to card create and reissue params ([#95](https://github.com/lithic-com/lithic-go/issues/95)) ([89f43dc](https://github.com/lithic-com/lithic-go/commit/89f43dcb4bae8fa556fe378742631555b7c8c71a))


### Documentation

* **readme:** remove beta status + document versioning policy ([#93](https://github.com/lithic-com/lithic-go/issues/93)) ([c622205](https://github.com/lithic-com/lithic-go/commit/c622205f8bbdab23116ef76608460bd5bcb5101e))

## [0.6.6](https://github.com/lithic-com/lithic-go/compare/v0.6.5...v0.6.6) (2023-08-01)


### Features

* **api:** updates ([#90](https://github.com/lithic-com/lithic-go/issues/90)) ([7411302](https://github.com/lithic-com/lithic-go/commit/741130245a9146e443a76c9d5e9ce5aa1a885ef1))


### Bug Fixes

* adjust typo of 'descisioning' to 'decisioning' ([#91](https://github.com/lithic-com/lithic-go/issues/91)) ([a8a36a7](https://github.com/lithic-com/lithic-go/commit/a8a36a7df2f8955f819bcabd75a4911975536622))


### Chores

* **internal:** minor reformatting of code ([#88](https://github.com/lithic-com/lithic-go/issues/88)) ([f499c61](https://github.com/lithic-com/lithic-go/commit/f499c61c4a11c274a31bc86aa0abb5446764171c))

## [0.6.5](https://github.com/lithic-com/lithic-go/compare/v0.6.4...v0.6.5) (2023-07-27)


### Features

* add `Bool` param field helper ([#86](https://github.com/lithic-com/lithic-go/issues/86)) ([847e53d](https://github.com/lithic-com/lithic-go/commit/847e53d771cbe02110590b0c4bf609d5212945d0))
* **api:** add payment and external bank accounts resource ([#84](https://github.com/lithic-com/lithic-go/issues/84)) ([98a36d5](https://github.com/lithic-com/lithic-go/commit/98a36d508e45f08767d480a53a6f5440f602a9f7))

## [0.6.4](https://github.com/lithic-com/lithic-go/compare/v0.6.3...v0.6.4) (2023-07-21)


### Features

* **api:** add `with_content` param ([#81](https://github.com/lithic-com/lithic-go/issues/81)) ([004cf68](https://github.com/lithic-com/lithic-go/commit/004cf68be7b1368a8288e72a41556a57fe42614f))

## [0.6.3](https://github.com/lithic-com/lithic-go/compare/v0.6.2...v0.6.3) (2023-07-18)


### Features

* **api:** add event message attempts ([#78](https://github.com/lithic-com/lithic-go/issues/78)) ([2e70c1b](https://github.com/lithic-com/lithic-go/commit/2e70c1b62a32fabe67adbb40c8d8b956e0f522bd))

## [0.6.2](https://github.com/lithic-com/lithic-go/compare/v0.6.1...v0.6.2) (2023-07-17)


### Features

* **api:** add more enum members to event types ([#73](https://github.com/lithic-com/lithic-go/issues/73)) ([7154eaa](https://github.com/lithic-com/lithic-go/commit/7154eaa9483bdf5735193b1d53651e2474bd30db))
* **api:** no longer require `website_url` property on KYB object ([#76](https://github.com/lithic-com/lithic-go/issues/76)) ([929bb45](https://github.com/lithic-com/lithic-go/commit/929bb45ec6dc98c63b8f09de59688f40f19cee7f))


### Chores

* **internal:** add `codegen.log` to `.gitignore` ([#75](https://github.com/lithic-com/lithic-go/issues/75)) ([21eb800](https://github.com/lithic-com/lithic-go/commit/21eb800d9c7e63b14a43c6111269a49c6a17aa2d))

## [0.6.1](https://github.com/lithic-com/lithic-go/compare/v0.6.0...v0.6.1) (2023-07-12)


### Features

* **api:** add digital wallet tokenization result event type ([#70](https://github.com/lithic-com/lithic-go/issues/70)) ([37a2a2d](https://github.com/lithic-com/lithic-go/commit/37a2a2d76b3ce7e3f44c3a102fb6786eead73f37))

## [0.6.0](https://github.com/lithic-com/lithic-go/compare/v0.5.0...v0.6.0) (2023-07-07)


### ⚠ BREAKING CHANGES

* **api:** remove previous_auth_rule_tokens from auth rules ([#64](https://github.com/lithic-com/lithic-go/issues/64))

### Features

* **api:** add `state` query param for cards ([#67](https://github.com/lithic-com/lithic-go/issues/67)) ([6175a18](https://github.com/lithic-com/lithic-go/commit/6175a183cbbfead69e15623069fe9e7b68cc013b))


### Refactors

* **api:** remove previous_auth_rule_tokens from auth rules ([#64](https://github.com/lithic-com/lithic-go/issues/64)) ([4a81426](https://github.com/lithic-com/lithic-go/commit/4a814263872defd55597162dcc7500d437f2b27b))


### Chores

* **internal:** rename some parameter names ([#69](https://github.com/lithic-com/lithic-go/issues/69)) ([14fb9df](https://github.com/lithic-com/lithic-go/commit/14fb9dfc662fff39db9fb78985839baed70c8eb4))

## [0.5.0](https://github.com/lithic-com/lithic-go/compare/v0.4.1...v0.5.0) (2023-06-29)


### ⚠ BREAKING CHANGES

* **types:** singularize array item types ([#63](https://github.com/lithic-com/lithic-go/issues/63))
* rename some response types and remove unnecessary types from paginated endpoints ([#60](https://github.com/lithic-com/lithic-go/issues/60))

### Features

* generate `api.md` file ([#57](https://github.com/lithic-com/lithic-go/issues/57)) ([308263b](https://github.com/lithic-com/lithic-go/commit/308263b05e16a3643f6cfb7d69d97cfd2369337c))


### Chores

* **tests:** minor reformatting of docs and tests ([#52](https://github.com/lithic-com/lithic-go/issues/52)) ([4866ab5](https://github.com/lithic-com/lithic-go/commit/4866ab5ea5f8d22e96e6b205af481b1478830f1d))


### Documentation

* add comments to alias types ([#58](https://github.com/lithic-com/lithic-go/issues/58)) ([da81689](https://github.com/lithic-com/lithic-go/commit/da8168969e06c6d7a1244f5c61826cde5aa84aad))
* add trailing newlines ([#61](https://github.com/lithic-com/lithic-go/issues/61)) ([0008e35](https://github.com/lithic-com/lithic-go/commit/0008e359774415942a67283ebb34e45d2cccef2e))
* **api:** update account limits docstrings ([#55](https://github.com/lithic-com/lithic-go/issues/55)) ([d9efdfc](https://github.com/lithic-com/lithic-go/commit/d9efdfca37f8472cf0dee9edef229dd0bbf54a22))
* **api:** update limits docstrings ([#59](https://github.com/lithic-com/lithic-go/issues/59)) ([4cd42ba](https://github.com/lithic-com/lithic-go/commit/4cd42baab7f9b7240324347b5393baaefcd93b92))


### Styles

* minor reordering of types and properties ([#62](https://github.com/lithic-com/lithic-go/issues/62)) ([89c502e](https://github.com/lithic-com/lithic-go/commit/89c502ec83740ab78f59bc39d2ab2a7dee110ff6))


### Refactors

* rename some response types and remove unnecessary types from paginated endpoints ([#60](https://github.com/lithic-com/lithic-go/issues/60)) ([7ada707](https://github.com/lithic-com/lithic-go/commit/7ada707cb5eb0365f7ae71ca3cefd47da9d85bcf))
* **types:** singularize array item types ([#63](https://github.com/lithic-com/lithic-go/issues/63)) ([ac26936](https://github.com/lithic-com/lithic-go/commit/ac269367dee47d42267f26d10497deb4499f9d1c))

## [0.4.1](https://github.com/lithic-com/lithic-go/compare/v0.4.0...v0.4.1) (2023-06-19)


### Documentation

* **api:** clarify dispute evidence filename docstring ([#50](https://github.com/lithic-com/lithic-go/issues/50)) ([bee16d8](https://github.com/lithic-com/lithic-go/commit/bee16d8d297776b78d4cac21e002702953976af8))

## [0.4.0](https://github.com/lithic-com/lithic-go/compare/v0.3.2...v0.4.0) (2023-06-15)


### ⚠ BREAKING CHANGES

* **api:** add dispute evidence filename ([#46](https://github.com/lithic-com/lithic-go/issues/46))

### Features

* **api:** add dispute evidence filename ([#46](https://github.com/lithic-com/lithic-go/issues/46)) ([78f70af](https://github.com/lithic-com/lithic-go/commit/78f70afe9e7d54d5c1640787109fca90b7afbf5c))
* respect `x-should-retry` header ([#45](https://github.com/lithic-com/lithic-go/issues/45)) ([875dd50](https://github.com/lithic-com/lithic-go/commit/875dd5072eb0574aa499a3fb32d1b136c42b9bfc))


### Refactors

* improve `time.Time` encoding and decoding ([#43](https://github.com/lithic-com/lithic-go/issues/43)) ([cb81762](https://github.com/lithic-com/lithic-go/commit/cb8176278a71c2628704d5aa6acb3a9f168e6984))

## [0.3.2](https://github.com/lithic-com/lithic-go/compare/v0.3.1...v0.3.2) (2023-06-13)


### Features

* implement middleware ([#40](https://github.com/lithic-com/lithic-go/issues/40)) ([2772808](https://github.com/lithic-com/lithic-go/commit/277280844c3ee4cc9627e87f3d5370be6167f94a))


### Documentation

* point to github repo instead of email contact ([#41](https://github.com/lithic-com/lithic-go/issues/41)) ([a2fd417](https://github.com/lithic-com/lithic-go/commit/a2fd41764d365816513e5a647f348d9f3cfb6675))

## [0.3.1](https://github.com/lithic-com/lithic-go/compare/v0.3.0...v0.3.1) (2023-06-12)


### Features

* **api:** update docs ([#26](https://github.com/lithic-com/lithic-go/issues/26)) ([acede1c](https://github.com/lithic-com/lithic-go/commit/acede1ceb6164d14c7889ef58ae248216ba15301))
* make tests give better error message on missing prism server ([#36](https://github.com/lithic-com/lithic-go/issues/36)) ([73d293e](https://github.com/lithic-com/lithic-go/commit/73d293e34cc30c76dc993f9c844a9bfea69b5534))


### Refactors

* improve service types ordering ([#28](https://github.com/lithic-com/lithic-go/issues/28)) ([a0c7143](https://github.com/lithic-com/lithic-go/commit/a0c7143fe09ac3f440a7e2d2ca5859b0c5f9a02b))

## [0.3.0](https://github.com/lithic-com/lithic-go/compare/v0.2.2...v0.3.0) (2023-05-12)


### ⚠ BREAKING CHANGES

* **api:** replace `TransactionToken` param in favour of `TransactionTokens` ([#23](https://github.com/lithic-com/lithic-go/issues/23))

### Refactors

* **api:** replace `TransactionToken` param in favour of `TransactionTokens` ([#23](https://github.com/lithic-com/lithic-go/issues/23)) ([ee26919](https://github.com/lithic-com/lithic-go/commit/ee2691988d3efe2bdf6c9bbe91029d297a8559ee))

## [0.2.2](https://github.com/lithic-com/lithic-go/compare/v0.2.1...v0.2.2) (2023-05-12)


### Refactors

* change `event_types[]` param ([#18](https://github.com/lithic-com/lithic-go/issues/18)) ([d05f43f](https://github.com/lithic-com/lithic-go/commit/d05f43f82e9ea5553bb84c79580f0dd344e9e8ed))

## [0.2.1](https://github.com/lithic-com/lithic-go/compare/v0.2.0...v0.2.1) (2023-05-11)


### Features

* **api:** add support for new `transaction_tokens` query param ([#14](https://github.com/lithic-com/lithic-go/issues/14)) ([d5fa50f](https://github.com/lithic-com/lithic-go/commit/d5fa50f257793794b44e4469b1ad1129eff8ba53))
* **api:** updates ([#12](https://github.com/lithic-com/lithic-go/issues/12)) ([c8fbf7d](https://github.com/lithic-com/lithic-go/commit/c8fbf7de0006f048fcde7853ab5177cc94bb5174))


### Bug Fixes

* **client:** correctly serialise array query params ([#16](https://github.com/lithic-com/lithic-go/issues/16)) ([ad3a4b2](https://github.com/lithic-com/lithic-go/commit/ad3a4b2ed433f0aa68ce2e95193c2003d0dc81ae))

## [0.2.0](https://github.com/lithic-com/lithic-go/compare/v0.1.1...v0.2.0) (2023-05-04)


### ⚠ BREAKING CHANGES

* rename `.JSON.Extras` -> `.JSON.ExtraFields` ([#9](https://github.com/lithic-com/lithic-go/issues/9))

### Code Refactoring

* rename `.JSON.Extras` -&gt; `.JSON.ExtraFields` ([#9](https://github.com/lithic-com/lithic-go/issues/9)) ([4366932](https://github.com/lithic-com/lithic-go/commit/4366932344970e5bf8899cfd7ffba14c42d2382c))

## [0.1.1](https://github.com/lithic-com/lithic-go/compare/v0.1.0...v0.1.1) (2023-05-04)


### Bug Fixes

* **webhooks:** correct parsing of timestamp header ([#6](https://github.com/lithic-com/lithic-go/issues/6)) ([a52ac0a](https://github.com/lithic-com/lithic-go/commit/a52ac0ad7f99f954f88b5927f18ab2de9bc77ff9)), closes [#2](https://github.com/lithic-com/lithic-go/issues/2)

## [0.1.0](https://github.com/lithic-com/lithic-go/compare/v0.0.1...v0.1.0) (2023-05-04)


### ⚠ BREAKING CHANGES

* rename `field.Field` -> `param.Field`
* make JSON structs private, rename Metadata->Field, improve docs
* remove _ in DisputeResolutionReasonNoDisputeRights_3Ds
* **api:** rename _3dsVersion to ThreeDSVersion
* **api:** add tokenization decisioning endpoints and remove unused funding sources API

### Features

* add new services and misc api updates, fix identifier namespacing ([1fb606d](https://github.com/lithic-com/lithic-go/commit/1fb606de6797976367ee177b9aea89c9642f5cd0))
* **api:** add download_url property to dispute evidence ([90fe998](https://github.com/lithic-com/lithic-go/commit/90fe99806180ed20886a3679562076e12cde9da7))
* **api:** add tokenization decisioning endpoints and remove unused funding sources API ([4b89f0a](https://github.com/lithic-com/lithic-go/commit/4b89f0abb56862921f377fa80c5dad98012df25f))
* **api:** more detailed `post /disputes/{dispute_token}/evidences` response ([24e6b12](https://github.com/lithic-com/lithic-go/commit/24e6b12346b4337e6091cd80cdd7b089f1f7e45d))
* better errors ([b4ca8ea](https://github.com/lithic-com/lithic-go/commit/b4ca8ea415652dad20cbc347b2af640c437425c7))
* **docs:** include version references in the README ([7c0f82a](https://github.com/lithic-com/lithic-go/commit/7c0f82ac58ef76d934da75f28dfbf2351915e4c9))
* implement bikesheds ([373d44b](https://github.com/lithic-com/lithic-go/commit/373d44b8decab27a8747b062c1d4a8ee927d6a85))
* implement improved auto-pagination ([ed424a2](https://github.com/lithic-com/lithic-go/commit/ed424a24b71dc0986e486efb153ae801ffcfdb18))
* implement unions ([b6729aa](https://github.com/lithic-com/lithic-go/commit/b6729aaced38a0ee2130559afdcc26647002bc2a))
* implement unions ([b6729aa](https://github.com/lithic-com/lithic-go/commit/b6729aaced38a0ee2130559afdcc26647002bc2a))
* lift fields helpers to main class ([30fa1b7](https://github.com/lithic-com/lithic-go/commit/30fa1b74e6ad8ed8a044e3bdd15417a8b8ee3bdb))
* send package version in X-Stainless-Package-Version ([bbccf72](https://github.com/lithic-com/lithic-go/commit/bbccf72e0785419c000cf1cd9e3e12cbcef4721e))


### Bug Fixes

* **event &gt; payload** type is now any object instead of unknown ([d4c760d](https://github.com/lithic-com/lithic-go/commit/d4c760d271df2ff6b7a7d92612f96a5509d767db))
* add missing properties to AuthRule ([6bc291b](https://github.com/lithic-com/lithic-go/commit/6bc291b19a3216eb4507c1cd2e97aa92c1f03c36))
* **api:** rename _3dsVersion to ThreeDSVersion ([b7c9008](https://github.com/lithic-com/lithic-go/commit/b7c90081cc51cc41dcff660fe03acbfda8d325ba))
* change unknown type generation to `interface{}` ([01976c3](https://github.com/lithic-com/lithic-go/commit/01976c34f76cf4725fcf72073def8ad2eddb094a))
* error that can occur during pagination when there are zero items in the response ([a49d3e1](https://github.com/lithic-com/lithic-go/commit/a49d3e19edff9b6ccc8e4df02c8a077ea8619661))
* error that can occur during pagination when there are zero items in the response ([a49d3e1](https://github.com/lithic-com/lithic-go/commit/a49d3e19edff9b6ccc8e4df02c8a077ea8619661))
* pagination return non-nil on error ([b7d9576](https://github.com/lithic-com/lithic-go/commit/b7d957691767802bbc145c3e79f28c164678236e))
* pagination return non-nil on error ([b7d9576](https://github.com/lithic-com/lithic-go/commit/b7d957691767802bbc145c3e79f28c164678236e))
* remove _ in DisputeResolutionReasonNoDisputeRights_3Ds ([0356df0](https://github.com/lithic-com/lithic-go/commit/0356df02df957ff6afdf3e070f80df0df2da38d2))
* segfault when getting next page if request has no body ([c02a2fd](https://github.com/lithic-com/lithic-go/commit/c02a2fdba60552233a87ba485bd9885d8837d581))
* segfault when getting next page if request has no body ([c02a2fd](https://github.com/lithic-com/lithic-go/commit/c02a2fdba60552233a87ba485bd9885d8837d581))
* segfault when getting next page if request has no body ([3e71bef](https://github.com/lithic-com/lithic-go/commit/3e71bef4b8cce4b4e82d1ac135a595ea1bf68a46))
* update outdate docs in README ([f37232f](https://github.com/lithic-com/lithic-go/commit/f37232f1e65677a778e19d9d6bb2663382209b6c))


### Code Refactoring

* make JSON structs private, rename Metadata-&gt;Field, improve docs ([f6e7936](https://github.com/lithic-com/lithic-go/commit/f6e793680152e9deb9abdd52eaade3e7c7020664))
* rename `field.Field` -&gt; `param.Field` ([97d7533](https://github.com/lithic-com/lithic-go/commit/97d75334d985df2b775414580568f6d9a854e2a5))
