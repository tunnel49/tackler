## MODIFIED Requirements

### Requirement: Apply pushes the image the agreed plan deploys, before applying
When the plans agree and the new plan creates or updates a Cloud Run service, `stage apply` SHALL,
before OpenTofu applies, push the built image to the seed project's repository the plan names,
with the stage's read-write access only. It SHALL stop, applying and pushing nothing, when the
plan deploys any other image, deploys an image that is known only after apply, or creates or
updates a Cloud Run resource of a type other than `google_cloud_run_v2_service`.

#### Scenario: The image is pushed before the stage is applied
- **WHEN** a valid stage 2 apply is made in which both plans create the sign-in service with image `<registry>/example-seed/tackler/signin@<digest>`, `<registry>` being a stand-in Artifact Registry and `<digest>` the digest `SIGNIN_IMAGE` gives, and `SIGNIN_IMAGE_LAYOUT` names the built image's layout
- **THEN** the stage is applied, and before OpenTofu applies, the stand-in registry holds, in repository `example-seed/tackler/signin`, the manifest `<digest>` and every blob it refers to, byte-identical to the layout's
- **AND** every request to the stand-in registry carries the read-write access `ya29.token-rw` as its credential, and none names a tag

#### Scenario: What the repository holds is not uploaded again
- **WHEN** the image is pushed as in "The image is pushed before the stage is applied", but the stand-in registry already holds the base image's layers
- **THEN** no layer the registry already holds is uploaded, and the stage is applied

#### Scenario: Plans that differ push nothing
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but the new plan proposes a change the approved plan doesn't
- **THEN** it is refused for a difference, as for stage `2-workloads`, and no request writes to the stand-in registry

#### Scenario: The plan deploys another image
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but both plans name an image of another digest, and again an image in a repository outside `example-seed`, an image whose path holds a `..` segment, and one whose path holds an empty segment
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and names the image the plan deploys and the digest `SIGNIN_IMAGE` gives (the first time) or the image (the others)
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The plan makes another Cloud Run resource
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but both plans also create a `google_cloud_run_v2_job`, and again a `google_cloud_run_service`, and again a `google_cloud_run_v2_worker_pool`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and names the resource's address
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The plan's image is known only after apply
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but in both plans the service's image is known only after apply
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads`, names the service's address and says its image is not known
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The push fails
- **WHEN** the image is pushed as in "The image is pushed before the stage is applied", but the stand-in registry refuses an upload with an error and a message of its own
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and the registry's message, and the stage is not applied
- **AND** `ya29.token-rw` appears nowhere in stdout, stderr or `GITHUB_STEP_SUMMARY`

#### Scenario: A plan that deploys no image pushes nothing
- **WHEN** a valid stage 2 apply is made (both plans change a label only), and again a valid apply of stage `1-resman`
- **THEN** the stage is applied, and no request is made to any registry
