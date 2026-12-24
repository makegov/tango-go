### Added

- **`DeadlineSuspect`, `DeadlineSuspectReason`, `NAICSSource`, and `ResponseTimezone` on `OpportunityRecord` and `NoticeRecord`**, typed from the Tango API 5.29.0 filter/shape contract.
- **`ContainsCUI` on `EbuyRequestRecord`, and `CUIMarking` and `CUIStatus` on `EbuyRequestAttachment`**, the eBuy CUI screening fields.
- **`ApprovedSources`, `Details`, `ProcurementHistory`, `ReferenceDrawings`, and `Text` on `DibbsRfqRecord`**, with their models `DibbsRfqApprovedSource`, `DibbsRfqDetails`, `DibbsRfqProcurementHistory`, `DibbsRfqReferenceDrawing`, and `DibbsRfqText`; a single-object expand (`details`, `text`) is a pointer and a list expand a slice.
- **`Name` and `ProgramAcronym` on `ContractVehicle`**, the `vehicle` expand of a contract.

### Changed

- **The eBuy default shapes request `contains_cui`, and `GetEbuyRequest`'s also requests each attachment's `cui_status` and `cui_marking`**, so a call with no shape fills the new CUI fields; the list preset again matches the API's own default shape.
- **The IT Dashboard default shapes request `organization(*)`**, so `ItDashboardInvestmentRecord.Organization` is filled on a call with no shape; both presets now match the API's own default list and detail shapes.

### Internal / Infra

- **The model generator's pinned contract is the Tango API 5.29.0 filter/shape contract**, which publishes response types. Every field already typed keeps its Go type; four fields prod has not sent a value for yet take their `unobserved.json` type.
