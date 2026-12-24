### Added

- **`Active`, `Listed`, `DelistedOn`, and `CurrentOptionPeriodEndDate` on `GsaElibraryContractRecord` and `IDVGsaElibrary`** (Tango API 5.27.0), also in `ShapeGsaElibraryContractsMinimal`. A contract is active while GSA lists it and its current option period has not ended.
- **`Active` and `Delisted` filters on `ListGsaElibraryContractsOptions`**, as `*bool` so false is a real filter value.

### Changed

- **`ListGsaElibraryContracts` returns only active contracts by default** (Tango API 5.27.0); setting `Active` or `Delisted` replaces that default. `GetGsaElibraryContract` and the `gsa_elibrary` expand are not filtered.
