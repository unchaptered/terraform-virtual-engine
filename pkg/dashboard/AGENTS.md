# pkg/dashboard/

CLI에서 호출할 parse/export/watch/dashboard 실행 흐름을 조립하는 패키지다.
Terraform HCL 해석 자체는 `pkg/terraform`에 위임하고, 결과 저장과 워크플로 제어만 담당한다.
Web GUI 구현 세부사항을 직접 알지 않도록 app 실행 트리거 경계만 관리한다.
