## [0.9.0] - 2026-12-28

### 🚀 Features

- *(me)* Add GET /me/entitlements for the caller's own entitlements

### 🐛 Bug Fixes

- *(me)* Warn when the entitlement listing hits the key cap

### ⚙️ Miscellaneous Tasks

- Prepare release workflows for the release environment
- *(release)* Merge master into develop after v0.8.2
- Tag releases on the master push only
- Grant id-token to release and deploy workflow callers
## [0.8.2] - 2026-12-11

### 🐛 Bug Fixes

- *(k8s)* Set ndots 2 on API pods
- *(docker)* Build the entitlements-api package
- *(ci)* Require a green image build before preparing a release

### 📚 Documentation

- Add the feature work checkpoint pointer

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.8.1
- Test on MongoDB 8.0 in CI, PR validation, and release
## [0.8.1] - 2026-11-19

### 🐛 Bug Fixes

- *(ingress)* Request sweetrpg-dev-tls in the entitlements namespace

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.8.0
- Update Go to 1.26.10
## [0.8.0] - 2026-11-03

### 🚀 Features

- *(billing)* Record the charge behind payment grants

### 🐛 Bug Fixes

- *(ci)* Limit the debug workflow token to read access

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.7.0
## [0.7.0] - 2026-11-03

### 🚀 Features

- *(admin)* List a user's override audit entries

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.6.0
## [0.6.0] - 2026-11-03

### 🚀 Features

- *(resolve)* Add administrator override grant mode
- *(admin)* Set, remove and list user overrides
- *(admin)* Explain a user's entitlements with paid values
- *(admin)* Require acknowledgment to reduce a paid value

### 🐛 Bug Fixes

- *(data)* Give every index its own options value

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.5.2
## [0.5.2] - 2026-10-30

### 🐛 Bug Fixes

- *(data)* Tolerate an equivalent index that already exists

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.5.1
## [0.5.1] - 2026-10-30

### 🐛 Bug Fixes

- *(billing)* Cancel the subscription when a refund or dispute revokes it

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.5.0
## [0.5.0] - 2026-10-30

### 🚀 Features

- *(billing)* Charge plan upgrades immediately and fail cleanly
- *(billing)* Quote plan changes and require confirmation to switch

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.4.3
- *(docker)* Deploy new release tags to dev via ArgoCD update job
## [0.4.3] - 2026-10-29

### 🐛 Bug Fixes

- *(billing)* Stop sending a nil list to MongoDB on plan-group checkout

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.4.2
## [0.4.2] - 2026-10-29

### 🐛 Bug Fixes

- *(billing)* Return a typed 502 for payment provider failures

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.4.1
## [0.4.1] - 2026-10-29

### 🐛 Bug Fixes

- *(kubernetes)* Set explicit rate-limit values in dev and local overlays

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.4.0
- *(seed)* Drop the in-repo loader in favor of the CLI command
## [0.4.0] - 2026-10-29

### 🚀 Features

- *(catalog)* Add add and at_least entitlement modes
- *(billing)* Add plan groups that switch a subscription
- *(seed)* Add a per-environment Stripe price overlay

### 🐛 Bug Fixes

- *(seed)* Treat Stripe price IDs as opaque and add Members 10
- *(data)* Use a partial index filter MongoDB accepts

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.3.0
## [0.3.0] - 2026-10-28

### 🚀 Features

- *(checks)* Add key-level grants to the tier value
- *(catalog)* Add a per-key maximum on limit keys
- *(catalog)* Add purchasable products
- *(seed)* Add the Initiative catalog seed and a loader

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.2.1
## [0.2.1] - 2026-10-28

### 🐛 Bug Fixes

- *(checks)* Make batch check a GET with query parameters

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.2.0
## [0.2.0] - 2026-10-28

### 🚀 Features

- *(billing)* Add Stripe checkout, billing portal, and signed webhook

### 🧪 Testing

- *(data)* Cover grant, customer, and event methods of the in-memory store

### ⚙️ Miscellaneous Tasks

- *(release)* Merge master into develop after v0.1.0
## [0.1.0] - 2026-10-28

### 🚀 Features

- *(entitlements)* Add catalog, effective-value checks, and service scaffold
- *(kubernetes)* Add entitlements-api base and dev/local overlays

### 🐛 Bug Fixes

- *(catalog)* Log failed audit appends instead of failing the write
- *(kubernetes)* Drop SERVICE_TOKENS secret from entitlements-api

### 🚜 Refactor

- *(checks)* Authenticate checks with the end user's token

### ⚙️ Miscellaneous Tasks

- Scaffold repository baseline (CI, release, Docker, docs)
- *(release)* Set prepare-release project board to Entitlements Service
# Changelog

## [Unreleased]

- Repository scaffolding: CI, PR validation, release workflows, Docker build, dependabot, and docs.
