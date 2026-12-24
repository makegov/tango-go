### Added

- **`ListDibbsRfqsOptions.ApprovedSourceCAGECode`, `ApprovedPartNumber`, `ReferenceCAGECode`, and `PriorAwardeeCAGECode`**, sent as `approved_source_cage_code`, `approved_part_number`, `reference_cage_code`, and `prior_awardee_cage_code` (`|`-joined); below the Small plan the API returns 403 `tier_required`.

### Changed

- **The DIBBS RFQ solicitation-document expand models say what each holds and that it needs a Small plan or above**, and `DibbsRfqText`, `ListDibbsRfqs`, `GetDibbsRfq`, and the API reference say `ExtractedText` comes only from `GetDibbsRfq`: `ListDibbsRfqs` returns 400 for `text(extracted_text)`.

### Internal / Infra

- **The pinned OR-filter classification lists the four new DIBBS RFQ filters as `|`-joined.**
