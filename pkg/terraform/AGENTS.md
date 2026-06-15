# pkg/terraform/

Terraform HCL 파일을 읽고 시각화용 리소스 모델로 변환하는 패키지다.
초기 범위는 참조 관계 분석 없이 `resource` 블록의 type/name/provider 추출만 담당한다.
UI가 Terraform 문법을 직접 알지 않도록 안정적인 JSON 계약을 제공한다.
