### Added

- **`DeadlineSuspect`, `DeadlineSuspectReason`, `NAICSSource`, and `ResponseTimezone` on `OpportunityRecord` and `NoticeRecord`**, typed from the Tango API 5.29.0 filter/shape contract.
- **`ContainsCui` on `EbuyRequestRecord`, and `CuiMarking` and `CuiStatus` on `EbuyRequestAttachment`**, the eBuy CUI screening fields.
- **`ApprovedSources`, `Details`, `ProcurementHistory`, `ReferenceDrawings`, and `Text` on `DibbsRfqRecord`**, with their models `DibbsRfqApprovedSource`, `DibbsRfqDetails`, `DibbsRfqProcurementHistory`, `DibbsRfqReferenceDrawing`, and `DibbsRfqText`; a single-object expand (`details`, `text`) is a pointer and a list expand a slice.
- **`Name` and `ProgramAcronym` on `ContractVehicle`**, the `vehicle` expand of a contract.

### Internal / Infra

- **The model generator's pinned contract is the Tango API 5.29.0 filter/shape contract**, which publishes response types. Every field already typed keeps its Go type; four fields prod has not sent a value for yet take their `unobserved.json` type.
