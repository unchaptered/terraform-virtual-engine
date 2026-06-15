# Dashboard elbow connectors and compact typography

```yaml
serial_codes:
  - 20260615-004
codex_resume_id: 20260615_232002_b318e5
commit_sha: self; resolve with `git log -1 --format=%H` after commit
repository: terraform-virtual-engine
files:
  - app/dashboard/app.js
  - app/dashboard/styles.css
```

## Summary
- Removed the visible network-level resource wrapper for VPC-level resources.
- Changed route connectors from curved lines to orthogonal elbow-style dashed lines.
- Reduced topology typography and empty-state sizing for a calmer visual tone.

## Background
After the AWS topology pass, the user wanted IGW to sit as a loose VPC-level resource instead of inside a `Network-level Resources` box. The user also noted that connector lines should look cleaner and that `No workload resources` and other text felt oversized.

## Purpose
Make the dashboard feel more diagram-like and less like stacked UI sections: resources should sit naturally in the VPC, connector lines should avoid crossing cards where possible, and small status text should match the dashboard tone.

## Changes
- Rendered VPC-level resources as loose resource cards instead of a titled resource shelf.
- Sorted topology resources so NAT appears before EIP, reducing private-subnet-to-NAT line crossing.
- Switched SVG route connectors to elbow-style orthogonal paths.
- Added compact styling for `.empty-note`.
- Reduced boundary title, subtitle, resource badge, and resource label sizes.
- Added spacing around subnet and loose VPC-level resources to reduce connector/card collisions.

## Verification
- `node --check app/dashboard/app.js`
- `go test ./...`
- Browser checked the updated topology after serving `test/terraform/aws-vpc-network` resources.

## Error Messages Or Symptoms
- No command errors in the final verification pass.
- Visual feedback from the user: `No workload resources` was too large, and overall topology text felt too large.
