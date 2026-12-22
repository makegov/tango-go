### Added

- **DIBBS RFQ solicitation-document expands** (Tango API 5.25.0, Small plan and above): `DibbsRfqRecord` gains `Details` (`*DibbsRfqDetails`: buyer, CLIN, DPAS rating, delivery, FOB, inspection, packaging, clause codes and an excerpt), `ApprovedSources`, `ReferenceDrawings`, and `ProcurementHistory` (the NSN's prior awards), filled by the `details`, `approved_sources`, `reference_drawings`, and `procurement_history` expands.
- **`DibbsRfqRecord.Text`** (`*DibbsRfqText`, Tango API 5.26.0, Small plan and above): the `text` expand's character and page counts, extraction status and time, and `ExtractedText`, the solicitation PDF's full text. `ExtractedText` comes only from `GetDibbsRfq`; `ListDibbsRfqs` returns 400 for `text(extracted_text)`.
- **`ListDibbsRfqsOptions.ApprovedSourceCAGECode`, `ApprovedPartNumber`, `ReferenceCAGECode`, and `PriorAwardeeCAGECode`**, sent as `approved_source_cage_code`, `approved_part_number`, `reference_cage_code`, and `prior_awardee_cage_code` (`|`-joined); below the Small plan the API returns 403 `tier_required`.
- **Fields the refreshed contract adds elsewhere**: `ContractVehicle.Name` and `ProgramAcronym` on the `vehicle` expand (Tango API 5.23.0), and `DeadlineSuspect`, `DeadlineSuspectReason`, `NAICSSource`, and `ResponseTimezone` on `OpportunityRecord` and `NoticeRecord` (Tango API 5.24.0).

### Internal / Infra

- **The pinned shape contract is Tango API 5.26.0** (`internal/gen/models/contract.json`), and the pinned OR-filter classification lists the four new DIBBS RFQ filters as `|`-joined.
