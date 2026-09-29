# Daily Records store current state

The API stores one mutable Daily Record per observed UTC date and atomically
merges submitted Metric Values into it. It retains only the current values and
`updated_at`, rather than an append-only history of observations or amendments,
because v1 is a personal daily tracker rather than an audit system.
