# cmd/tve/

`tve` CLI 엔트리포인트를 두는 폴더다.
인자 처리와 사용자 출력만 담당하고, Terraform 파싱/대시보드 워크플로 로직은 `pkg/`로 위임한다.
새 subcommand를 추가할 때도 CLI 내부에 비즈니스 로직을 누적하지 않는다.
