# Repository Guide

## Required Reading

- 설계/구현 판단 전에 반드시 `docs/architecture.md`를 먼저 확인한다.
- 대시보드 작업 전에는 `docs/architecture.md`의 `Dashboard Visualization Direction`을 반드시 따른다.
- 대시보드는 AWS 전용 아이콘/서비스명 기반 그래프가 아니라, Provider/Region/Network(VPC)/Subnet/Zone/Resource 같은 벤더 중립 containment layout을 우선한다.
- 단순 resource card 목록, 선택 리소스 upstream/downstream 패널, generic DAG/ERD 노드 그래프를 대시보드 메인 UX로 만들지 않는다.

## Folders

- `cmd/`: CLI 엔트리포인트를 두는 폴더.
- `app/`: Web GUI 애플리케이션 구현체를 두는 폴더.
- `pkg/`: Terraform 파싱/변환 등 재사용 가능한 핵심 로직을 두는 폴더.
- `test/`: 예시 Terraform 코드와 검증용 테스트 자산을 두는 폴더.
- `docs/`: 장기 설계 원칙과 아키텍처 문서를 두는 폴더.
