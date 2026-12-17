## 1. Stage 1 grants nothing

- [x] 1.1 Scenario "Stage 1 grants no role": tofu/1-resman/ declares no grant resource

## 2. Only 2-project-factory reads the handed-on values

- [x] 2.1 Scenario "Stage 2's read-only identity reads the handed-on values": `tackler-workloads-ro` reads nothing under `outputs/`
- [x] 2.2 Scenario "Stage 1 writes the handed-on values and stage 2 reads them": `tackler-workloads-rw` reads nothing under `outputs/`
