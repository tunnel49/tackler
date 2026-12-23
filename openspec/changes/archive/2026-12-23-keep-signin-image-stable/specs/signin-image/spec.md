## ADDED Requirements

### Requirement: Only a change to the sign-in program changes the image
The built image SHALL keep its digest when a commit changes only parts of Tackler that the sign-in
service doesn't need, such as Plan, Apply, the image build itself or the GitHub provider.

#### Scenario: A change to the rest of Tackler keeps the digest
- **WHEN** a valid build is made, and again after a change to the code of Plan, of Apply and of every other part of Tackler that the sign-in service doesn't need
- **THEN** both builds name the same digest
