# Terraform Virtual Engine MVP

```yaml
serial_codes:
  - 20260615-001
codex_resume_id: 20260615_190549_f90456
commit_sha: self; resolve with `git log -1 --format=%H` after commit
repository: terraform-virtual-engine
files:
  - .gitignore
  - AGENTS.md
  - Makefile
  - app/AGENTS.md
  - app/dashboard/app.js
  - app/dashboard/index.html
  - app/dashboard/styles.css
  - cmd/tve/AGENTS.md
  - cmd/tve/main.go
  - cmd/tve/main_test.go
  - docs/architecture.md
  - go.mod
  - go.sum
  - pkg/AGENTS.md
  - pkg/dashboard/AGENTS.md
  - pkg/dashboard/export.go
  - pkg/dashboard/export_test.go
  - pkg/dashboard/restart.go
  - pkg/dashboard/restart_test.go
  - pkg/dashboard/server.go
  - pkg/dashboard/server_test.go
  - pkg/terraform/AGENTS.md
  - pkg/terraform/parse.go
  - pkg/terraform/parse_test.go
  - scripts/watch-build.py
  - test/AGENTS.md
  - test/terraform/aws-vpc-basic/expected.resources.json
  - test/terraform/aws-vpc-basic/main.tf
  - test/terraform/aws-vpc-network/expected.resources.json
  - test/terraform/aws-vpc-network/main.tf
```

## Summary

Terraform Virtual Engine의 초기 MVP를 구성했다.
Go 기반 CLI, Terraform HCL 파서, static Web dashboard, 테스트 fixture, Makefile 진입점, 설계 문서를 추가했다.

## Background

사용자는 Terraform 코드를 실제 클라우드에 apply하지 않고도 생성될 리소스를 Web GUI로 확인하고 싶어 했다.
초기 목표는 참조 관계 분석이 아니라 단순 리소스 시각화로 확정했다.

## Purpose

- `./tve dashboard` 또는 `make dashboard`로 로컬 대시보드를 실행한다.
- Terraform 예제 디렉토리를 파싱해 JSON 리소스 모델을 생성한다.
- Web GUI는 JSON 모델만 소비하고 HCL 파싱 책임은 Go 패키지에 둔다.
- 같은 포트에 기존 대시보드가 떠 있으면 재시작 가능하게 한다.

## Changes

- `cmd/tve` CLI 추가: parse/export/dashboard 명령 구현.
- `pkg/terraform` 추가: HCL resource block 추출 및 JSON 모델 변환.
- `pkg/dashboard` 추가: export, static dashboard server, port restart workflow 구현.
- `app/dashboard` 추가: 리소스 수/provider 수/리소스 카드 표시 static dashboard 구현.
- `test/terraform/aws-vpc-basic` 추가: VPC 단일 fixture.
- `test/terraform/aws-vpc-network` 추가: VPC, IGW, NAT, subnet, route table 구성 fixture.
- `Makefile` 추가: 필수/보조/고급 command help 구분, root `./tve` build, interactive watch-build 지원.
- `scripts/watch-build.py` 추가: Go source 변경 감지 후 재빌드.
- `docs/architecture.md`와 `AGENTS.md` 추가: 책임 경계와 설계 원칙 기록.
- `.gitignore` 추가: local binary와 `.tve/` runtime artifacts 제외.

## Verification

- `make test` 통과.
- `go test ./...` 통과.
- `make build`로 `./tve` 생성 확인.
- `./tve dashboard`가 기본 포트 `127.0.0.1:8174`에서 대시보드 실행하도록 확인.
- `./tve parse test/terraform/aws-vpc-network`로 network fixture 리소스 10개 추출 확인.
- dashboard 재실행 시 기존 포트 listener가 종료되고 새 프로세스가 실행되는 흐름 확인.
- browser/curl로 dashboard HTML과 resources JSON 응답 확인.

## Error Messages Or Symptoms

- 초기 dashboard 재실행 시 `bind: address already in use`가 발생했다.
- `pkg/dashboard.FreeAddr`를 추가해 같은 포트 listener를 종료한 뒤 dashboard를 실행하도록 수정했다.

## Recovery Notes

- `./tve dashboard --restart=false`를 사용하면 자동 포트 재시작을 비활성화할 수 있다.
- local runtime 산출물은 `.tve/`에 생성되며 git에는 포함하지 않는다.
