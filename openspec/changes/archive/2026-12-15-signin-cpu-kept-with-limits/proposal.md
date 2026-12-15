## Why

Stage 2's Apply ([run 49432524672](https://github.com/tunnel49/tackler/actions/runs/49432524672)) recorded the live service: its container has `cpu_idle = true`, although the code sets it to false, so every Apply plans `cpu_idle: true -> false` and nothing changes. The google provider (8.12, `expandCloudRunV2ServiceTemplateContainersResourcesCpuIdle`) never sends an empty value, and false is empty, so `cpuIdle` is left out of the request. With a `resources` block that holds nothing else, the request carries no resources, and Cloud Run's default applies: CPU idles. The provider's own description says that when `resources` is set, CPU idling is on only if `cpu_idle` is true. So the service needs limits in `resources` for its CPU to be kept.

## What Changes

- The service's container sets CPU and memory limits (`cpu = "1000m"`, `memory = "512Mi"`, Cloud Run's defaults, in the form Cloud Run reports them), so the provider sends `resources` and Cloud Run keeps the CPU.
- Scenario "CPU is kept between requests" also checks the limits.

## Capabilities

### Modified Capabilities

- `signin-service`: how the service keeps its CPU.

## Impact

`tofu/2-workloads/signin.tf`; the stage 2 test. Stage 2 is planned and applied again (an in-place update of the service).
