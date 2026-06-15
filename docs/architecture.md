# Architecture

## Product Goal

Terraform 코드를 실제 클라우드에 적용하지 않아도, 생성될 리소스를 Web GUI에서 빠르게 이해할 수 있게 만든다.
초기 목표는 리소스 목록과 Terraform 표현식에서 추출 가능한 직접 참조 관계를 바탕으로, 클라우드 공통 토폴로지 구조를 시각화하는 것이다.

## Non-Goals for MVP

- 실제 클라우드 리소스 생성 보장
- Terraform apply 대체
- 실제 Terraform graph 수준의 완전한 의존성 분석
- 보안/컴플라이언스 검사

## Folder Responsibilities

- `cmd/tve/`: CLI 진입점. 인자 처리와 워크플로 트리거만 담당한다.
- `pkg/terraform/`: Terraform HCL 파싱, 직접 resource 참조 추출, 시각화용 리소스 모델 생성을 담당한다.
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

## Dashboard Visualization Direction

대시보드는 특정 벤더(AWS/GCP/Azure 등)의 아이콘이나 서비스명에 강하게 종속된 다이어그램을 목표로 하지 않는다.
목표는 Terraform 코드에서 공통 인프라 토폴로지를 추론해, 사용자가 리소스의 배치와 경계를 한눈에 이해하게 만드는 것이다.

1. 벤더 중립적인 containment layout을 우선한다.
   - `Provider / Cloud` → `Region` → `Network / VPC` → `Subnet / Zone` → `Resource` 순서의 박스 계층을 기본 모델로 본다.
   - AWS의 VPC/Subnet, GCP의 VPC Network/Subnetwork, Azure의 Virtual Network/Subnet처럼 이름은 달라도 역할이 같은 개념을 같은 시각 계층으로 매핑한다.

2. 참조선보다 영역 배치를 우선한다.
   - 모든 Terraform dependency를 선으로 그리는 low-level graph는 메인 UX가 아니다.
   - 리소스가 어느 Region/Network/Subnet/Zone 경계 안에 속하는지를 박스로 보여주는 것이 우선이다.
   - 선은 traffic, attachment, database access, route, deployment flow처럼 아키텍처 의미가 있는 관계만 보조적으로 표시한다.

3. 리소스 분류기는 provider별 구현체를 둘 수 있지만, UI 모델은 공통 개념으로 정규화한다.
   - 예: `aws_vpc`, `google_compute_network`, `azurerm_virtual_network`는 모두 `Network` 계층으로 정규화한다.
   - 예: `aws_subnet`, `google_compute_subnetwork`, `azurerm_subnet`은 모두 `Subnet` 계층으로 정규화한다.
   - 특정 경계에 매핑되지 않는 리소스는 `Global`, `External`, `Managed Services`, `Unplaced` 같은 별도 영역에 둔다.

4. Dashboard 작업 시 금지되는 기본 방향
   - 단순 resource card 목록만 늘리는 방식.
   - 선택한 리소스의 upstream/downstream 목록만 보여주는 방식.
   - generic DAG/ERD처럼 노드와 dependency edge를 무작위로 배치하는 방식.
   - AWS 전용 아이콘/색상/서비스명에 UI 구조를 고정하는 방식.

5. Dashboard 작업 시 선호되는 기본 방향
   - 큰 박스 경계와 내부 배치가 먼저 보이는 구조도.
   - Provider/Region/Network/Subnet 같은 공통 경계 안에 리소스를 넣는 구조.
   - 리소스 참조 관계는 containment 추론과 의미 있는 연결선 생성에 사용한다.
   - 상세 inspector나 선택 강조는 보조 기능으로 두고, 메인 화면은 전체 토폴로지 이해에 집중한다.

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
