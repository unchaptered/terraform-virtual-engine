# Architecture

## Product Goal

Terraform 코드를 실제 클라우드에 적용하지 않아도, 생성될 리소스를 Web GUI에서 빠르게 이해할 수 있게 만든다.
초기 목표는 참조 관계 분석이 아니라 단순 리소스 시각화다.

## Non-Goals for MVP

- 실제 클라우드 리소스 생성 보장
- Terraform apply 대체
- 리소스 간 참조 관계/의존성 분석
- 보안/컴플라이언스 검사

## Folder Responsibilities

- `cmd/tve/`: CLI 진입점. 인자 처리와 워크플로 트리거만 담당한다.
- `pkg/terraform/`: Terraform HCL 파싱과 시각화용 리소스 모델 생성을 담당한다.
- `pkg/dashboard/`: parse/export/watch/dashboard 실행 흐름을 조립한다.
- `app/`: Web GUI. JSON 모델을 받아 시각화만 담당한다.
- `test/`: 예시 Terraform 코드와 검증용 fixture를 둔다.

## Core Design Principles

1. CLI는 orchestration만 담당한다.
   - CLI 내부에 Terraform 파싱이나 대시보드 세부 로직을 넣지 않는다.

2. `pkg/terraform`은 parsing만 담당한다.
   - `.tf` 파일을 읽고 resource/provider/variable 같은 Terraform 구성요소를 정규화한다.

3. `pkg/dashboard`는 workflow만 담당한다.
   - parse 결과 저장, watch, app 실행 같은 흐름을 조립한다.

4. `app`은 visualization만 담당한다.
   - React 쪽에 Terraform HCL 파싱 로직을 넣지 않는다.
   - app은 안정적인 JSON 모델만 소비한다.

5. 구조적 건전성을 우선한다.
   - 문제가 생겼을 때 책임이 있는 폴더/패키지/Class를 명확히 식별할 수 있어야 한다.
   - 임시 if/else 분기를 계속 추가하지 않고, 책임 경계 안에서 작게 수정한다.

## Planned CLI Workflow

1. `tve parse <terraform-dir>`
   - Terraform 디렉토리를 읽고 JSON을 stdout으로 출력한다.

2. `tve export <terraform-dir> --out <file>`
   - Terraform 디렉토리를 읽고 JSON 파일로 저장한다.

3. `tve dashboard`
   - 기본 예제 Terraform 디렉토리(`test/terraform/aws-vpc-basic`)를 사용해 Web GUI 실행을 트리거한다.
   - 기본 주소는 `127.0.0.1:8174`다.
   - 기존 대시보드 프로세스가 같은 포트를 사용 중이면 재시작한다.
   - 사용자 Terraform 디렉토리는 `tve dashboard <terraform-dir>`로 지정한다.

4. `tve watch <terraform-dir>`
   - `.tf` 변경을 감지하고 JSON 모델을 갱신한다.
