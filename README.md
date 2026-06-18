# VelugaCLIProxyAPI

CLI용 OpenAI/Gemini/Claude/Codex/Grok 호환 API 인터페이스를 제공하는 프록시 서버입니다.

OAuth를 통해 OpenAI Codex(GPT 모델)와 Claude Code도 지원합니다.

OpenAI(Responses 포함)/Gemini/Claude 호환 클라이언트와 SDK에서 로컬 또는 다중 계정 CLI 접근을 사용할 수 있습니다.

## 개요

- CLI 모델용 OpenAI/Gemini/Claude/Grok 호환 API 엔드포인트
- OAuth 로그인을 통한 OpenAI Codex(GPT 모델) 지원
- OAuth 로그인을 통한 Claude Code 지원
- OAuth 로그인을 통한 Grok Build 지원
- 지원되는 경우 스트리밍, 비스트리밍, WebSocket 응답 제공
- 함수 호출 및 도구 지원
- 멀티모달 입력 지원(텍스트 및 이미지)
- 다중 계정 라운드로빈 부하 분산(Gemini, OpenAI, Claude, Grok)
- 간단한 CLI 인증 흐름(Gemini, OpenAI, Claude, Grok)
- Generative Language API 키 지원
- AI Studio Build 다중 계정 부하 분산
- Gemini CLI 다중 계정 부하 분산
- Claude Code 다중 계정 부하 분산
- OpenAI Codex 다중 계정 부하 분산
- Grok Build 다중 계정 부하 분산
- 설정을 통한 OpenAI 호환 업스트림 공급자 지원(예: OpenRouter)
- 프록시 임베딩에 사용할 수 있는 재사용 가능한 Go SDK(`docs/sdk-usage.md` 참고)

## 시작하기

설정 예시는 `config.example.yaml`을 참고하세요.

## 관리 API

관리 API 관련 문서는 `docs` 디렉터리를 참고하세요.

## 관리 UI

- 내장 Go 렌더링 UI: `/management/*`

내장 UI가 릴리스 대상 경로입니다. 기존 CPAMC `/management.html` 단일 파일 UI 호환 라우트는 제거되었습니다.
[docs/management-ui-release.md](docs/management-ui-release.md)를 참고하세요.

## SDK 문서

- 사용법: [docs/sdk-usage.md](docs/sdk-usage.md)
- 고급 기능(실행기 및 변환기): [docs/sdk-advanced.md](docs/sdk-advanced.md)
- 접근 제어: [docs/sdk-access.md](docs/sdk-access.md)
- 감시자: [docs/sdk-watcher.md](docs/sdk-watcher.md)
- 사용자 지정 공급자 예시: `examples/custom-provider`

