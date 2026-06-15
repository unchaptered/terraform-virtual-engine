# Dashboard containment source and interactive workflow

```yaml
serial_codes:
  - 20260615-002
codex_resume_id: 20260615_203737_d93a47
commit_sha: self; resolve with `git log -1 --format=%H` after commit
repository: terraform-virtual-engine
files:
  - AGENTS.md
  - Makefile
  - app/dashboard/app.js
  - app/dashboard/index.html
  - app/dashboard/styles.css
  - docs/architecture.md
  - pkg/dashboard/export_test.go
  - pkg/dashboard/server.go
  - pkg/dashboard/server_test.go
  - pkg/terraform/parse.go
  - pkg/terraform/parse_test.go
  - scripts/select-demo-dir.sh
  - scripts/watch-build.py
  - test/terraform/aws-vpc-basic/expected.resources.json
  - test/terraform/aws-vpc-network/expected.resources.json
```

## Summary

대시보드를 벤더 중립 containment topology 중심으로 정리하고, 어떤 Terraform 디렉토리와 resources JSON을 읽는지 UI에 표시했다.
`make build` / `make dashboard`의 대화형 흐름에 Terraform 테스트 디렉토리 선택 단계를 추가하고, watcher 재빌드 후에도 선택을 다시 묻도록 했다.

## Background

실제 Terraform apply 없이 리소스 구조를 확인하는 과정에서 단순 리소스 목록이나 generic DAG보다 Provider / Region / Network / Subnet 경계 중심의 시각화가 필요했다.
또한 dashboard가 `/resources.json`만 표시해 실제 어떤 Terraform fixture가 입력인지 추적하기 어려웠다.

## Purpose

- dashboard 메인 UX를 containment layout으로 고정한다.
- UI 노이즈와 중복 resource card를 줄인다.
- resources JSON 생성 원천과 Terraform source path를 명확히 드러낸다.
- 로컬 개발 시 테스트 Terraform 디렉토리를 대화형으로 선택하고, 코드 변경 후에도 다시 고를 수 있게 한다.

## Changes

- `docs/architecture.md`와 `AGENTS.md`에 dashboard visualization direction을 명시했다.
- Terraform parser가 resource 간 직접 참조를 추출하고 `sourcePath`를 JSON 모델에 포함하도록 확장했다.
- dashboard UI를 Provider / Region / Network / Subnet / Resource containment layout으로 변경했다.
- VPC/Subnet boundary 내부의 자기 자신 중복 카드와 과도한 role/type/ref 뱃지를 제거했다.
- dashboard 서버에 `/metadata.json`을 추가해 실제 resources JSON 파일 경로를 노출했다.
- UI header에 Terraform source path와 JSON path를 표시하도록 했다.
- `make build`와 `make dashboard`에 Terraform test dir 선택 흐름을 추가했다.
- build watcher 기본값을 `[Y/n]`로 바꾸고, 코드 변경 후 rebuild 성공 시 테스트 디렉토리를 다시 선택하게 했다.
- 관련 fixture와 테스트를 갱신했다.

## Verification

- `node --check app/dashboard/app.js`
- `go test ./...`
- `go run ./cmd/tve parse test/terraform/aws-vpc-basic`
- `make help`
- `make -n build`
- `make -n dashboard`
- PTY 기반 `make build` 대화형 입력 검증
- PTY 기반 watcher 파일 변경 후 Terraform dir 재선택 검증

## Error Messages Or Symptoms

- 기존 UI는 `Source: /resources.json`만 표시해 실제 입력 Terraform 디렉토리를 알 수 없었다.
- VPC/Subnet boundary 안에 동일 리소스 카드가 중복 표시되어 정보가 과했다.
- watcher 기본값이 `[y/N]`라 active development 흐름에서 한 번 더 입력이 필요했다.

## Recovery Notes

프로젝트에 별도 git commit 규칙 파일은 없었고, 직전 커밋의 `.history/commits/YYYY/MM/...` body convention을 따라 history file을 추가했다.
