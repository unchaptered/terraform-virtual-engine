# pkg/

Terraform HCL 파싱과 내부 데이터 모델 변환 로직을 두는 폴더다.
`resource`, `provider`, `variable` 같은 Terraform 구성요소를 추출하고 정규화한다.
Web GUI가 직접 HCL 세부 구조를 알지 않도록 재사용 가능한 패키지 형태로 관리한다.
