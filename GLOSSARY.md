# Fitness Metrics API

The Fitness Metrics API records a single person's health and activity values by
UTC calendar date.

## Language

**Daily Record**:
A date-keyed aggregate of Metric Values observed at any time during one UTC
calendar day; its values need not share an observation time. It represents the
current state rather than a history of amendments.
_Avoid_: Metric, measurement, entry

**Metric Value**:
One recorded quantity within a Daily Record, such as Weight, Muscle Mass, steps,
or a Sleep Score. Metric Values have no source or measurement-method metadata
in v1. The v1 catalog is limited to Weight, Muscle Mass, steps, and Sleep
Score.
_Avoid_: Daily record, measurement

**Weight**:
Body weight, recorded in kilograms as `weight_kg`.
_Avoid_: Weight measurement

**Muscle Mass**:
A source-defined estimate of muscle mass, recorded in kilograms as
`muscle_mass_kg`.
_Avoid_: Lean mass

**Sleep Score**:
A source-defined integer score for a sleep period. It belongs to the Daily
Record dated by that source's reported date.
_Avoid_: Night score
