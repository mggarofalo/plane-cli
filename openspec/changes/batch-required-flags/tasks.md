## 1. Behaviour

- [ ] 1.1 Replace `MarkFlagRequired` in `BuildEndpointCommand` with an in-command required check skipped under `--batch`, with unit tests: batch without the flag runs, non-batch without the flag fails with the Cobra-format message, placeholder flag still ignored
- [ ] 1.2 Check against the real spec cache that `plane label create -p <project> --batch` with empty stdin no longer reports a missing required flag
