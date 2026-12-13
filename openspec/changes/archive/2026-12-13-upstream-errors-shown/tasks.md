## 1. Tests (from the scenarios)

- [x] 1.1 A key ring Google won't open keeps the code (listing refused, import job refused)
- [x] 1.2 No key labelled for the App stops without calling GitHub
- [x] 1.3 Refusals import nothing (after the Cloud KMS read)
- [x] 1.4 Google's refusal reaches the log; GitHub's refusal reaches the log
- [x] 1.5 A message of several lines stays whole
- [x] 1.6 A credential that can't be obtained shows the upstream reason (read and write)

## 2. Guidance

- [x] 2.1 CLAUDE.md: the rule that upstream errors are passed on, never replaced
