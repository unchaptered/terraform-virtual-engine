# AWS topology display names and route connectors

```yaml
serial_codes:
  - 20260615-003
codex_resume_id: 20260615_232002_b318e5
commit_sha: self; resolve with `git log -1 --format=%H` after commit
repository: terraform-virtual-engine
files:
  - app/dashboard/app.js
  - app/dashboard/styles.css
  - pkg/dashboard/export_test.go
  - pkg/terraform/parse.go
  - test/terraform/aws-vpc-basic/expected.resources.json
  - test/terraform/aws-vpc-network/expected.resources.json
```

## Summary
- AWS topology preview now uses human-readable resource display names from `tags.Name` before falling back to Terraform identifiers.
- Subnet metadata is shown as compact inline context rather than separate internal cards.
- Route-derived relationships are rendered as dashed SVG connectors between the actual subnet boundary and NAT/IGW resource cards.

## Background
The dashboard was using Terraform addresses such as `aws_vpc.main` as primary labels and showed subnet configuration as card-like blocks. The user clarified that operational recognition should prioritize names/tags/IDs, while resources such as NAT and IGW should remain real cards and connections should join the already-rendered boxes directly.

## Purpose
Make the topology more readable for real AWS work without requiring `terraform apply`: boundary resources should read like VPC/Subnet names, network resources should stay as cards, and route relationships should be visually connected instead of repeated as text rows.

## Changes
- Added parser metadata extraction for AWS region, `tags.Name`, subnet CIDR/AZ/public IP setting, and route table default route target.
- Updated dashboard labels to prefer tag names and shorten boundary taxonomy to hover/title context.
- Replaced subnet metadata cards with compact subtitle metadata.
- Hid route table and route association implementation resources from subnet child cards when their meaning is reflected in route metadata.
- Added SVG connection overlay that draws dashed lines from subnet boundaries to target NAT/IGW resource cards based on default routes.
- Updated fixtures and dashboard export test expectations for the enriched JSON contract.

## Verification
- `node --check app/dashboard/app.js`
- `go test ./...`
- `go build -o ./tve ./cmd/tve`
- `./tve dashboard test/terraform/aws-vpc-network --out ./.tve/demo/resources.json --serve=false`
- Browser visual check confirmed:
  - no separate textual connection rows remain
  - `Subnet "network-private-subnet"` connects to `NAT network-nat-gateway`
  - `Subnet "network-public-subnet"` connects to `IGW network-igw`

## Error Messages Or Symptoms
- Earlier connector row implementation showed relationships as text lines instead of connecting rendered boxes.
- Initial SVG connector attempt was too subtle/misaligned; endpoint anchors and card sizing were adjusted so lines visibly attach to the intended boxes.
