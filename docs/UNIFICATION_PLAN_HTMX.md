# 통합 구현 계획서 — 시나리오 C: Go + htmx + templ

> 실행 상태: 이 문서는 아키텍처/의사결정 원본으로 유지한다.
> 실제 구현 순서, 로컬 PR 분할, 리뷰/머지 절차는
> 완료된 실행 기록인 `docs/archive/htmx-unification/00-overview.md`에 보관한다.

> 본 문서는 `UNIFICATION_PLAN.md`(두 프로젝트 보존 통합)의 대안 시나리오이다.
> webui를 Go로 재작성하여 단일 코드베이스로 통합하는 방향이며,
> `Cli-Proxy-API-Management-Center-main` 저장소는 deprecate한다.

- **버전**: 0.1 (초안)
- **대상 범위**: webui 12개 화면 중 **8~9개 수준으로 이식**, 무거운 클라이언트 인터랙션 단순화
- **예상 일정**: 5~8주 (2인, Go 담당 + WebUI/릴리스 담당)
- **이 문서의 결론이 받아들여지지 않을 경우**: `UNIFICATION_PLAN.md` (원래 계획) 로 회귀

---

## 0. 의사결정 요약

| 항목 | 결정 | 근거 |
|---|---|---|
| webui 언어 | **TypeScript/React → Go (templ + htmx)** | 단일 코드베이스, JS 의존성 0% |
| 서버 언어 | **유지 (Go)** | CLI 프록시 특성상 Go가 최적 |
| 보조 JS | **htmx 2.x (필수) + Alpine.js (선택, ~5KB)** | 모달/드래그 단순 보강용 |
| CSS | **기존 SCSS 컴파일 후 임베드 (또는 순수 CSS 재작성)** | 디자인 시스템 재구축 비용 회피 |
| i18n | **golang.org/x/text/language + embed.FS** | 표준 라이브러리 + 임베드 |
| 상태 관리 | **Zustand 제거, 서버 측 세션 + htmx partial render** | 클라이언트 상태 라이브러리 의존성 0% |
| 라우터 | **net/http (Go 1.22+ ServeMux)** | 표준 라이브러리로 충분 |
| 빌드 | `templ generate` + `go build` | 도구 1개(templ) 추가 |
| 임베드 | `//go:embed` 단일 FS | `managementasset` 패키지 deprecate |
| Release | 단일 `release.yaml`, webui 빌드 단계 없음 | 파이프라인 단순화 |
| 저장소 | `Cli-Proxy-API-Management-Center-main` deprecate (archive) | 단일 저장소 |

---

## 1. 배경 — 왜 시나리오 C인가

### 1-1. 원래 통합 계획의 비용

`UNIFICATION_PLAN.md`에서는 두 프로젝트를 **각각의 기술 스택을 유지**한 채 통합한다.
이 경우:
- webui 코드 200KB(TSX) + 100KB(SCSS)는 **영구 유지**
- `webui/`, `bun.lock`, `vite.config.ts`, `package.json` 등 **별도 빌드 시스템 유지**
- React/Vite/Bun 업데이트 추적 **지속 필요**
- 두 저장소의 릴리스 동기화 지속
- **TSX 200KB의 영구 유지보수 비용**이 미정량화 채로 남음

### 1-2. webui 분석 결과

`src/` 총 200KB TSX + 100KB SCSS, 12개 화면:

| 화면 | TSX 크기 | 인터랙션 복잡도 | 이식 난이도 |
|---|---:|---|---|
| `LogsPage.tsx` | 48KB | **상 (실시간 tail, 가상 스크롤, 복합 필터)** | ✕ 단순화 필수 |
| `AuthFilesPage.tsx` | 34KB | 상 (모달, 다중 선택, 드래그) | △ 단순화 |
| `OAuthPage.tsx` | 26KB | 상 (다단계 OAuth 플로우) | △ 단순화 |
| `ConfigPage.tsx` | 23KB | 중 (조건부 폼 검증) | ○ 그대로 |
| `SystemPage.tsx` | 19KB | 중 | ○ 그대로 |
| `AuthFilesOAuthModelAliasEditPage.tsx` | 16KB | 중 | ○ |
| `AuthFilesOAuthExcludedEditPage.tsx` | 14KB | 중 | ○ |
| `LoginPage.tsx` | 12KB | 하 | ◎ 그대로 |
| `DashboardPage.tsx` | 12KB | 중 (통계/차트) | ○ |
| `QuotaPage.tsx` | 2.6KB | 하 | ◎ |
| `PlaceholderPage.tsx` | 0.3KB | 없음 | ◎ |

**합계 ~200KB TSX**. 단순화 가능하다는 가정 하에 **8~9개 화면 수준**(저/중 복잡도) + Logs/AuthFiles/OAuth는 단순화 이식이 현실적.

### 1-3. 무엇을 잃고 무엇을 얻는가

**잃는 것**:
- LogsPage의 가상 스크롤·실시간 tail 정밀도 (단순 페이지네이션 + SSE로 대체)
- AuthFilesPage의 다중 선택·드래그·일괄 작업
- OAuthPage의 클라이언트 측 다단계 전환 (서버 측 단계 전환으로 단순화)
- 클라이언트 상태 라이브러리 (Zustand) 기반의 즉각 반응
- TypeScript 타입 공유 (서버↔클라이언트)

**얻는 것**:
- **단일 코드베이스, 단일 언어** (Go 100%)
- **JS 번들 ~0KB** (htmx 5KB + Alpine.js 5KB 정도만 선택적)
- **단일 바이너리**에 모든 것 포함 (`embed.FS`)
- webui release 파이프라인 / Bun 워크플로우 / 별도 저장소 모두 제거
- TSX 200KB의 **영구 유지보수 비용 0**
- React/Vite/Bun/npm 업데이트 추적 비용 0
- TypeScript/SCSS 빌드 의존성 0

---

## 2. 목표 아키텍처

### 2-1. 단일 저장소 + 단일 언어

```
┌──────────────────────────────────────────┐
│   VelugaCLIProxyAPI  (단일 저장소)         │
│                                          │
│   ┌────────────┐    ┌─────────────────┐  │
│   │  cmd/      │    │ internal/        │  │
│   │  server    │───▶│ management/      │  │
│   └────────────┘    │  ├ handlers/     │  │
│        │            │  ├ pages/  (.templ)│  │
│        │            │  ├ templates/    │  │
│        │            │  │  (생성된 .go)  │  │
│        │            │  ├ static/       │  │
│        │            │  │  htmx.min.js  │  │
│        │            │  │  alpine.min.js│  │
│        │            │  │  app.css      │  │
│        │            │  └ i18n/         │  │
│        │            └─────────────────┘  │
│        │                                  │
│        │            ┌─────────────────┐  │
│        └───────────▶│ internal/        │  │
│                     │  proxy, sdk, ... │  │
│                     └─────────────────┘  │
│                              │            │
│                     ┌─────────────────┐  │
│                     │ embed.FS        │  │
│                     │  ├ templates/   │  │
│                     │  ├ static/      │  │
│                     │  └ i18n/        │  │
│                     └─────────────────┘  │
│                                          │
│                  ↓ go build                │
│         ┌──────────────────────────┐      │
│         │  단일 바이너리 (모든 자산)   │      │
│         └──────────────────────────┘      │
└──────────────────────────────────────────┘
```

### 2-2. 요청 흐름 (로그인 후 일반 페이지)

```
[Browser]
   │ GET /management/dashboard
   ▼
[Go http.ServeMux]
   │
   ▼
[management.Handler.Dashboard] ── 인증/세션 확인
   │
   ▼
[management.Handler] ──── DB 조회 (proxy, sdk)
   │
   ▼
[management/templates.Dashboard(stats)] ── templ 렌더
   │
   ▼
[HTML 응답 (full page)]
   │
[htmx가 페이지 로드 후, SSE 구독 시작]
   │ <div hx-ext="sse" sse-connect="/management/logs/stream">
   ▼
[Server-Sent Events] ←── 로그/통계 push
```

### 2-3. 부분 갱신 흐름 (htmx partial render)

```
[Browser] 로그 페이지에서 필터 변경
   │ GET /management/logs?level=error (htmx 요청)
   │ HX-Request: true
   ▼
[management.Handler.Logs]
   │
   ▼
필터링된 로그만 렌더 (templ.Render — full layout X)
   │
   ▼
[HTML fragment 응답]
   │
[htmx: outerHTML swap → 페이지 일부만 갱신]
```

---

## 3. 디렉토리 구조 (목표)

```
VelugaCLIProxyAPI/
├── cmd/
│   └── server/                       # 기존
│       └── main.go
├── internal/
│   ├── management/                   # ★ 신규 패키지
│   │   ├── handler.go                # 라우트 등록 (ServeMux)
│   │   ├── auth.go                   # 세션/로그인
│   │   ├── middleware.go             # 인증 미들웨어
│   │   ├── sse.go                    # Server-Sent Events
│   │   ├── i18n.go                   # i18n 헬퍼
│   │   ├── pages/                    # .templ 원본
│   │   │   ├── layout.templ
│   │   │   ├── login.templ
│   │   │   ├── dashboard.templ
│   │   │   ├── config.templ
│   │   │   ├── authfiles.templ
│   │   │   ├── authfiles_oauth_excluded.templ
│   │   │   ├── authfiles_oauth_model_alias.templ
│   │   │   ├── oauth.templ
│   │   │   ├── logs.templ
│   │   │   ├── quota.templ
│   │   │   ├── system.templ
│   │   │   └── placeholder.templ
│   │   ├── templates/                # 생성된 .go (git ignore 또는 커밋)
│   │   │   ├── layout_templ.go
│   │   │   └── ...
│   │   ├── static/                   # htmx, alpine, css
│   │   │   ├── htmx.min.js
│   │   │   ├── alpine.min.js
│   │   │   └── app.css
│   │   └── i18n/
│   │       ├── en.json
│   │       └── zh.json
│   ├── managementasset/              # 기존: deprecate, 제거
│   ├── proxy/                        # 기존
│   ├── sdk/                          # 기존
│   └── ...                           # 기존 패키지
├── web/                              # (선택) 빌드 산출물
│   └── dist/                         # (없어도 됨, embed FS 사용)
├── docs/
│   ├── UNIFICATION_PLAN.md           # 원래 계획 (참고용 보관)
│   └── UNIFICATION_PLAN_HTMX.md      # 본 문서
├── go.mod
├── go.sum
├── Makefile                          # ★ 신규: templ generate 통합
├── tools.go                          # templ 도구 import
└── README.md
```

> **제거되는 것**: `webui/`, `Cli-Proxy-API-Management-Center-main/`, `bun.lock`, `package.json`, `vite.config.ts`, `tsconfig.*.json`, `eslint.config.js`, `webui/`, `internal/managementasset/`

---

## 4. 기술 스택 결정

### 4-1. 웹 프레임워크

| 후보 | 채택 | 비고 |
|---|---|---|
| **net/http + Go 1.22+ ServeMux** | ✅ | 표준, 의존성 0, Go 1.22부터 path pattern 지원 |
| chi | △ | 미들웨어 풍부, 하지만 표준으로 충분 |
| echo/gin | ✕ | 과함 |

**결정**: `net/http` + Go 1.22+ ServeMux. 미들웨어는 `http.Handler` 래퍼로 자체 작성.

### 4-2. 템플릿 엔진

| 후보 | 채택 | 비고 |
|---|---|---|
| **templ** | ✅ | Go-native, 컴파일 시 타입 체크, hot reload, autocompletion |
| html/template | △ | 표준이지만 타입 안전 X |
| Jet/Pongo | ✕ | 생태계 약함 |

**결정**: `github.com/a-h/templ`. 이유: Go 네이티브, 컴파일 타임 타입 체크로 React와 유사한 DX 제공.

### 4-3. 클라이언트 JS

| 후보 | 채택 | 비고 |
|---|---|---|
| **htmx 2.x** | ✅ 필수 | ~14KB, AJAX + partial render 표준 |
| **Alpine.js 3.x** | ✅ 권장 | ~15KB, 모달/드롭다운/단순 상태 |
| Vanilla JS | △ | Alpine.js이 더 간결 |
| React/Vue | ✕ | 본 시나리오의 취지와 반대 |

**결정**: htmx 필수, Alpine.js는 모달·드래그 단순 보강용으로 채택. 둘 다 단일 `.min.js` 파일, embed FS로 포함.

### 4-4. CSS

| 후보 | 채택 | 비고 |
|---|---|---|
| **기존 SCSS 컴파일 후 임베드** | ✅ 1차 | 기존 디자인 재사용, 학습 비용 0 |
| 순수 CSS (재작성) | △ | 시간이 더 듦 |
| Tailwind | ✕ | 디자인 시스템 일관성 깨짐, 작업량 ↑ |

**결정**: 기존 SCSS 모듈을 그대로 `app.scss`로 합쳐 컴파일, `static/app.css`로 임베드. SCSS 문법은 유지하되 빌드 도구 1개(sass) 추가.

**대안**: SCSS 빌드 도구 추가가 부담이면, `sass` 빌드를 Go 빌드 직전에 Makefile로 묶음.

### 4-5. i18n

`golang.org/x/text/language` + 자체 로더. `embed.FS`로 JSON 번역 파일 임베드.

```go
// internal/management/i18n/i18n.go
//go:embed *.json
var translations embed.FS

func T(lang, key string, args ...any) string { ... }
```

### 4-6. 세션/인증

| 후보 | 채택 | 비고 |
|---|---|---|
| **gorilla/sessions** | ✅ | 검증된 표준, 쿠키 저장 |
| 자체 구현 | △ | 보안 위험 |
| JWT | ✕ | 서버 측 무효화 어려움 |

**결정**: `github.com/gorilla/sessions` (또는 Go 1.22+ 표준 `net/http` 쿠키 핸들링). 쿠키 기반 세션, 서버 측 상태로 단순화.

### 4-7. 실시간 통신 (Logs)

| 후보 | 채택 | 비고 |
|---|---|---|
| **Server-Sent Events (SSE)** | ✅ | htmx `sse` ext, 단방향, 가벼움 |
| WebSocket | △ | 양방향 필요 시, htmx `ws` ext로 가능 |
| Polling | ✕ | 비효율 |

**결정**: SSE. htmx의 `sse-connect`, `hx-ext="sse"`로 구독. LogsPage 단순화와 맞물려 동작.

### 4-8. 데이터 교환 포맷

- **HTML fragment** (htmx 응답): templ의 partial render
- **JSON**: API endpoint (필요 시, 외부 클라이언트용)

---

## 5. 화면별 이식 매트릭스

| React 화면 | templ 페이지 | 단순화 내용 | 사용 htmx 패턴 |
|---|---|---|---|
| `LoginPage` | `login.templ` | 없음 | 표준 form submit |
| `DashboardPage` | `dashboard.templ` | 차트는 SVG 정적 렌더 또는 Chart.js CDN | `hx-get` 주기적 갱신 |
| `ConfigPage` | `config.templ` | 클라이언트 검증 최소화, 서버 검증 | `hx-post`, `hx-target` |
| `AuthFilesPage` | `authfiles.templ` | **다중 선택/드래그 제거**, 단일 작업만 | `hx-delete`, `hx-confirm` |
| `AuthFilesOAuthExcludedEditPage` | `authfiles_oauth_excluded.templ` | 그대로 | `hx-post` |
| `AuthFilesOAuthModelAliasEditPage` | `authfiles_oauth_model_alias.templ` | 그대로 | `hx-post` |
| `OAuthPage` | `oauth.templ` | **다단계 모달 제거**, 페이지 단계 전환 | `hx-get` 단계별 |
| `LogsPage` | `logs.templ` | **가상 스크롤 제거, 페이지네이션**, SSE로 tail | `sse-connect`, `hx-get` 페이지 |
| `QuotaPage` | `quota.templ` | 그대로 | 표준 table |
| `SystemPage` | `system.templ` | 그대로 | `hx-post` |
| `PlaceholderPage` | `placeholder.templ` | 그대로 | (정적) |

**단순화로 사라지는 기능**:
- LogsPage: 가상 스크롤, 무한 스크롤, 복합 클라이언트 필터 (서버 측 필터로 단순화)
- AuthFilesPage: 다중 파일 선택, 드래그 앤 드롭, 일괄 작업 (개별 작업만)
- OAuthPage: 클라이언트 측 단계 전환 (서버 측 multi-step form)
- 모든 화면: 클라이언트 측 즉각 반응 (Zustand) → 서버 응답 후 htmx swap

---

## 6. 빌드 파이프라인

### 6-1. Makefile (신규)

```makefile
.PHONY: all build web clean test

# 1) webui 정적 자산 빌드 (CSS)
# 2) templ generate
# 3) go build

WEB_SCSS := internal/management/static/app.scss
WEB_CSS  := internal/management/static/app.css

all: build

web: $(WEB_CSS)

$(WEB_CSS): $(WEB_SCSS) $(shell find internal/management/static -name '*.scss')
	sass --no-source-map --style=compressed $(WEB_SCSS) $(WEB_CSS)

templ:
	templ generate

build: web templ
	CGO_ENABLED=1 go build -tags netgo,osusergo -ldflags '-s -w' -o bin/veluga ./cmd/server

clean:
	rm -f $(WEB_CSS)
	rm -rf internal/management/templates/*
	rm -rf bin/

test:
	go test ./...
```

### 6-2. tools.go (신규, templ 추적용)

```go
//go:build tools
// +build tools

package tools

import (
    _ "github.com/a-h/templ/cmd/templ"
)
```

### 6-3. 임베드 (handler.go 일부)

```go
package management

import "embed"

//go:embed static/*
var staticFS embed.FS

//go:embed i18n/*.json
var i18nFS embed.FS

func StaticHandler() http.Handler {
    return http.FileServer(http.FS(staticFS))
}
```

### 6-4. 핸들러 등록 (handler.go)

```go
func RegisterRoutes(mux *http.ServeMux, authMW func(http.Handler) http.Handler) {
    // 정적 자산
    mux.Handle("GET /static/", http.StripPrefix("/static/", StaticHandler()))

    // 페이지 라우트
    mux.Handle("GET /management", authMW(http.HandlerFunc(handleRedirect)))
    mux.Handle("GET /management/login", http.HandlerFunc(handleLoginPage))
    mux.Handle("POST /management/login", http.HandlerFunc(handleLoginSubmit))
    mux.Handle("POST /management/logout", authMW(http.HandlerFunc(handleLogout)))

    // 인증 필요
    mux.Handle("GET /management/dashboard", authMW(http.HandlerFunc(handleDashboard)))
    mux.Handle("GET /management/config", authMW(http.HandlerFunc(handleConfigPage)))
    mux.Handle("POST /management/config", authMW(http.HandlerFunc(handleConfigSave)))
    mux.Handle("GET /management/authfiles", authMW(http.HandlerFunc(handleAuthFilesPage)))
    mux.Handle("GET /management/oauth", authMW(http.HandlerFunc(handleOAuthPage)))
    mux.Handle("GET /management/logs", authMW(http.HandlerFunc(handleLogsPage)))
    mux.Handle("GET /management/logs/stream", authMW(http.HandlerFunc(handleLogsSSE)))
    mux.Handle("GET /management/quota", authMW(http.HandlerFunc(handleQuotaPage)))
    mux.Handle("GET /management/system", authMW(http.HandlerFunc(handleSystemPage)))
}
```

### 6-5. server.go 통합

```go
// cmd/server/main.go 또는 internal/server/server.go
func buildManagementHandler() http.Handler {
    mux := http.NewServeMux()
    management.RegisterRoutes(mux, management.AuthMiddleware)
    return mux
}
```

기존 `serveManagementControlPanel`(내부 `managementasset`) 호출은 deprecate하고, 새 `/management/*` 라우트로 대체.

---

## 7. 단계별 마이그레이션

### Phase 0: 준비 및 의사결정 (1주)

**목표**: 기술 검증, 디렉토리 청소, 도구 설치, 첫 번째 화면 완성

| 작업 | 산출물 | 검증 |
|---|---|---|
| `templ` 설치 및 첫 hello-world | `pages/hello.templ` → 컴파일 확인 | `templ generate` 성공 |
| htmx 2.x / Alpine.js 다운로드 | `static/htmx.min.js`, `static/alpine.min.js` | 정적 서빙 확인 |
| SCSS 빌드 도구 설치 (sass) | `static/app.css` 생성 | `make web` 성공 |
| `internal/management` 골격 패키지 생성 | `handler.go`, `middleware.go` | `go build` 성공 |
| 첫 화면: `login.templ` 이식 | 로그인 화면 동작 | 브라우저에서 로그인 시도 |
| `Cli-Proxy-API-Management-Center-main` 읽기 전용 archive (또는 deprecate notice) | GitHub archive | - |

### Phase 1: 디자인 시스템 + Layout (1주)

| 작업 | 산출물 |
|---|---|
| 기존 SCSS 통합 (`sass --watch` 결과물 임베드) | `static/app.css` |
| `layout.templ` (사이드바, 헤더, 네비게이션) | 모든 페이지에서 재사용 |
| i18n 인프라 (en, zh) | `i18n.T("en", "nav.dashboard")` |
| 세션/인증 미들웨어 | `middleware.go` |
| Dashboard 단순 버전 (placeholder + 통계 카드) | `dashboard.templ` |

**검증**: 1개 화면(Login + Dashboard)이 디자인 시스템 적용 상태로 동작.

### Phase 2: 단순 CRUD 화면 이식 (1.5주)

| 화면 | 복잡도 | 작업 |
|---|---|---|
| `ConfigPage` | 중 | 폼 + htmx `hx-post` |
| `QuotaPage` | 하 | 테이블 |
| `SystemPage` | 중 | 폼 |
| `PlaceholderPage` | 없음 | 정적 |

**검증**: 모든 단순 화면이 동작, 폼 검증 서버 측.

### Phase 3: AuthFiles + OAuth 단순화 이식 (1.5주)

| 화면 | 단순화 |
|---|---|
| `AuthFilesPage` | 다중 선택·드래그 제거, 단일 작업만 |
| `AuthFilesOAuthExcludedEditPage` | 그대로 |
| `AuthFilesOAuthModelAliasEditPage` | 그대로 |
| `OAuthPage` | 다단계 모달 → 페이지 단계 전환 |

**검증**: 파일 CRUD, OAuth 플로우 단계별 동작.

### Phase 4: LogsPage 단순화 + 임베드 + release 통합 (1주)

| 작업 |
|---|
| `logs.templ` (페이지네이션 + SSE) |
| SSE 핸들러 (`sse.go`) |
| `embed.FS`로 모든 자산 단일 바이너리 통합 |
| `internal/managementasset` deprecate 처리 (또는 제거) |
| `release.yaml` 단순화 (webui 빌드 단계 삭제) |
| 기존 CPAMC release의 `management.html` 후방 호환 코드 제거 검토 |

**검증**: 단일 바이너리로 로그 페이지 + SSE 동작, release 자산에 `management.html` 불포함.

### Phase 5: 회귀/문서/마무리 (1주)

| 작업 |
|---|
| 멀티 OS matrix 회귀 (Windows, Linux-glibc, Linux-musl, FreeBSD × amd64, arm64) |
| E2E 테스트 (htmx 헤더 시뮬레이션) |
| `README.md` 업데이트 (단일 빌드 명령, webui 접근 경로) |
| CHANGELOG 작성 (deprecation 공지 포함) |
| 외부 사용자에게 deprecation 공지 (CPAMC release에 공지 게시) |

**합계: 7주 (35 영업일)**, 2인 기준.

---

## 8. 화면별 코드 예시 (대표 사례)

### 8-1. layout.templ

```go
package pages

import "github.com/a-h/templ"

templ Layout(title string, lang string) {
    <!DOCTYPE html>
    <html lang={ lang }>
    <head>
        <meta charset="utf-8"/>
        <title>{ title }</title>
        <link rel="stylesheet" href="/static/app.css"/>
        <script src="/static/htmx.min.js"></script>
        <script src="/static/alpine.min.js" defer></script>
    </head>
    <body>
        <aside class="sidebar">
            <h1>Veluga Proxy</h1>
            <nav>
                <a href="/management/dashboard" hx-boost="true">Dashboard</a>
                <a href="/management/config" hx-boost="true">Config</a>
                <a href="/management/authfiles" hx-boost="true">Auth Files</a>
                <a href="/management/oauth" hx-boost="true">OAuth</a>
                <a href="/management/logs" hx-boost="true">Logs</a>
                <a href="/management/quota" hx-boost="true">Quota</a>
                <a href="/management/system" hx-boost="true">System</a>
            </nav>
        </aside>
        <main>
            { children... }
        </main>
    </body>
    </html>
}
```

### 8-2. dashboard.templ

```go
package pages

templ Dashboard(stats DashboardStats) {
    @Layout("Dashboard", "en") {
        <div class="dashboard">
            <div class="stat-card">
                <h3>Active Providers</h3>
                <p class="big">{ stats.ActiveProviders }</p>
            </div>
            <div class="stat-card" hx-get="/management/dashboard/requests"
                hx-trigger="every 5s" hx-swap="innerHTML">
                <h3>Requests / 5s</h3>
                <p class="big">{ stats.RequestsRecent }</p>
            </div>
            <div class="stat-card">
                <h3>Errors (24h)</h3>
                <p class="big">{ stats.Errors24h }</p>
            </div>
        </div>
    }
}
```

### 8-3. logs.templ (단순화된 페이지네이션 + SSE)

```go
package pages

templ LogsPage(initial LogsPageData) {
    @Layout("Logs", initial.Lang) {
        <div class="logs-page">
            <form hx-get="/management/logs" hx-target="#log-list" hx-trigger="change">
                <select name="level">
                    <option value="">all</option>
                    <option value="info">info</option>
                    <option value="warn">warn</option>
                    <option value="error">error</option>
                </select>
                <input type="text" name="q" placeholder="search..."/>
            </form>

            <div id="log-list"
                 hx-ext="sse"
                 sse-connect="/management/logs/stream"
                 sse-swap="new-log"
                 hx-swap="afterend">
                for _, log := range initial.Logs {
                    <div class="log-line level-{ log.Level }">{ log.Message }</div>
                }
            </div>

            <nav class="pagination">
                if initial.HasPrev {
                    <a hx-get={ templ.URL("/management/logs?page=" + strconv.Itoa(initial.Page-1)) }
                       hx-target="#log-list">← prev</a>
                }
                <span>Page { strconv.Itoa(initial.Page) }</span>
                if initial.HasNext {
                    <a hx-get={ templ.URL("/management/logs?page=" + strconv.Itoa(initial.Page+1)) }
                       hx-target="#log-list">next →</a>
                }
            </nav>
        </div>
    }
}
```

### 8-4. sse.go (SSE 핸들러)

```go
package management

import (
    "fmt"
    "net/http"
)

func handleLogsSSE(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")

    flusher, ok := w.(http.Flusher)
    if !ok {
        http.Error(w, "streaming unsupported", http.StatusInternalServerError)
        return
    }

    ch := logBroker.Subscribe(r.Context())
    defer logBroker.Unsubscribe(ch)

    for {
        select {
        case <-r.Context().Done():
            return
        case log := <-ch:
            fmt.Fprintf(w, "event: new-log\ndata: <div class=\"log-line level-%s\">%s</div>\n\n",
                log.Level, template.HTMLEscapeString(log.Message))
            flusher.Flush()
        }
    }
}
```

### 8-5. 부분 갱신 응답 (htmx 요청 처리)

```go
func handleLogsPage(w http.ResponseWriter, r *http.Request) {
    if r.Header.Get("HX-Request") == "true" {
        // htmx 요청 → fragment만
        page := getLogsPage(r)
        templ.Render(r.Context(), w, pages.LogsList(page))
        return
    }
    // 일반 요청 → full page
    data := getLogsInitialData(r)
    templ.Render(r.Context(), w, pages.LogsPage(data))
}
```

---

## 9. release 파이프라인 단순화

### Before (현재)

```
VelugaCLIProxyAPI/release.yaml
  └ build (multi-OS)
      └ go build
      └ [asset] management.html (별도 release에서 다운로드)

Cli-Proxy-API-Management-Center-main/release.yaml
  └ build webui
      └ bun install
      └ bun run build (Vite)
  └ release: management.html 첨부
```

### After (시나리오 C)

```
VelugaCLIProxyAPI/release.yaml
  └ build (multi-OS)
      └ make web      # sass compile
      └ make templ    # templ generate
      └ go build      # embed FS로 모든 자산 포함

Cli-Proxy-API-Management-Center-main/release.yaml
  (deprecate, archive)
```

**자산 첨부 단순화**: `management.html` 별도 첨부 불필요, 단일 바이너리에 임베드됨.

---

## 10. 위험 요소 및 완화

| # | 위험 | 영향 | 완화 |
|---|---|---|---|
| 1 | **UI 회귀** (단순화로 사용자 불만) | 중 | 베타 채널로 먼저 배포, 사용성 회귀 테스트, deprecation 6개월 유예 |
| 2 | **LogsPage 단순화**로 인한 사용성 저하 (가상 스크롤 손실) | 중 | 페이지네이션 + 5초 SSE로 대체, 충분한 검토 |
| 3 | **일정 리스크** (templ 학습 곡선 + 8개 화면 이식) | 상 | Phase 0에서 1개 화면(Login) PoC, Phase 1 말에 디자인 시스템 freeze |
| 4 | **외부 사용자가 `management.html` 별도 호스팅**하던 케이스 | 중 | deprecation 6개월, 설정 옵션으로 외부 호스팅 URL 유지 가능 (`MANAGEMENT_URL` env) |
| 5 | **CPAMC 저장소**의 외부 컨트리뷰터 | 중 | README에 "이 저장소는 archive, 본체 저장소로 PR 보내주세요" 명시 |
| 6 | **templ/htmx/Alpine 생태계 안정성** | 중 | 모두 활발히 유지보수 중 (templ 2024~ 안정, htmx 2.x stable, Alpine 3.x stable) |
| 7 | **i18n 재구현** 시 중국어/영어 외 누락 | 중 | Phase 1에서 번역 파일 freeze, 추가 언어는 점진 |
| 8 | **SCSS 빌드 도구(sass) 추가** | 하 | Makefile에 통합, dev container에 포함 |
| 9 | **세션/쿠키 방식** 보안 검증 | 중 | gorilla/sessions 표준 사용, `Secure`/`HttpOnly`/`SameSite` 강제 |
| 10 | **SSE가 reverse proxy (nginx 등) 뒤에서 동작 안 함** | 중 | `X-Accel-Buffering: no` 헤더 추가, 프록시 설정 가이드 문서화 |
| 11 | **embed FS로 인한 바이너리 크기 증가** | 하 | htmx+alpine+CSS 합쳐 ~30KB, 무시 가능 |
| 12 | **디자인 시스템 SCSS가 class name 기반**이라 templ에 그대로 매핑 어려움 | 중 | Phase 1 시작 시 class name 매핑 표 작성 |

---

## 11. 테스트/검증 계획

### 11-1. 단위 테스트

- `templ` 컴파일: `templ generate`가 모든 .templ을 .go로 변환
- 핸들러: `net/http/httptest`로 각 라우트 응답 코드/내용 검증
- i18n: 언어별 번역 키 누락 테스트

### 11-2. 통합 테스트

- E2E: `chromedp` 또는 `playwright`로 로그인 → 각 페이지 이동 → 폼 제출 → htmx swap 검증
- SSE: 클라이언트가 `event-stream` 수신 확인
- 멀티 OS: macOS, Linux, Windows 로컬 + FreeBSD QEMU

### 11-3. 회귀 테스트

- 기존 `internal/managementasset` 기능(이전 버전 다운로드)이 새 코드에서도 동작하는지 (또는 deprecation 시 깨지는지 의도적 확인)

### 11-4. 성능/용량 테스트

- 단일 바이너리 크기: 50MB 이하 목표
- 첫 페이지 응답: < 200ms
- htmx swap 응답: < 100ms
- SSE 메시지 처리: 초당 100개 이상 지연 없음

---

## 12. 일정 (현실적 추정)

| Phase | 기간 | 누적 | 산출물 |
|---|---|---|---|
| Phase 0: 준비/PoC | 1주 | 1주 | templ/hello + login 화면 동작 |
| Phase 1: 디자인 시스템 + Layout | 1주 | 2주 | layout, i18n, dashboard 동작 |
| Phase 2: 단순 CRUD 이식 | 1.5주 | 3.5주 | config, quota, system, placeholder |
| Phase 3: AuthFiles + OAuth 이식 | 1.5주 | 5주 | authfiles, oauth 페이지 |
| Phase 4: Logs + 임베드 + release | 1주 | 6주 | logs SSE, embed FS, release 단순화 |
| Phase 5: 회귀/문서/마무리 | 1주 | **7주** | 멀티 OS 매트릭스, README, deprecation 공지 |

**1인 풀타임**: 7~8주
**2인 (Go + WebUI 분담)**: 5~6주

---

## 13. 의사결정 체크리스트 (시작 전 확정)

| # | 항목 | 결정 필요 | 기본값 |
|---|---|---|---|
| 1 | `Cli-Proxy-API-Management-Center-main` 저장소 처리 | archive / public 유지 / private | archive |
| 2 | webui 저장소에 deprecation 공지 | 언제 / 어떤 내용 | Phase 4 시작 시 공지 게시 |
| 3 | 외부 `management.html` 호스팅 옵션 (`MANAGEMENT_URL` env) | 유지 / 제거 | 유지 (6개월 유예) |
| 4 | CPAMC release 후방 호환 | 마지막 release에 "이제 다운로드하지 마세요" 표시 | 표시 |
| 5 | 첫 통합 release 버전 | v?.0.0 | v0.7.0 (의논) |
| 6 | SCSS 빌드 도구 위치 | `make web` / dev container / CI만 | `make web` + CI |
| 7 | 디자인 시스템 | SCSS 그대로 / CSS 재작성 / Tailwind | SCSS 그대로 |
| 8 | Alpine.js 채택 | 채택 / 미채택 (htmx만) | 채택 (5KB로 모달 보강) |
| 9 | 템플릿 디렉토리 커밋 여부 | `internal/management/templates/*.go` git 추적 | 추적 안 함 (CI/개발자 로컬에서 generate) |
| 10 | 외부 컨트리뷰터 영향 | 별도 안내 페이지 / 그냥 archive | archive + README 안내 |

---

## 14. 비교 요약 (원래 계획 vs 시나리오 C)

| | UNIFICATION_PLAN (원래) | **시나리오 C (htmx)** |
|---|---|---|
| 통합 후 언어 | Go + TypeScript (이중) | **Go (단일)** |
| webui 디렉토리 | 유지 (webui/) | **제거** |
| webui 의존성 | Bun, Vite, React, Zustand, i18n, ... | **htmx, Alpine.js (2개)** |
| 빌드 단계 | webui build + go build (2단계) | **templ generate + go build (1단계)** |
| Release 파이프라인 | 2개 (CPAMC + Veluga) | **1개 (Veluga)** |
| 단일 바이너리 가능 | △ (임베드는 가능) | **◎ (네이티브 embed.FS)** |
| webui 회귀 위험 | 없음 (그대로 통합) | **있음 (단순화로 인한)** |
| webui 영구 유지보수 | 필요 (200KB TSX) | **불필요** |
| 코드량 변화 | +500 LOC | **+5,000~8,000 LOC** (templ) |
| 1인 기준 일정 | 7~10일 | **7~8주** |
| 외부 호환성 부담 | deprecation 1회 | **deprecation + UI 사용성 회귀 공지** |
| 신규 기능 추가 비용 | React + TS | **templ + htmx (덜 익숙함)** |
| 장기 ROI | 중 (두 코드베이스 유지) | **상 (단일 코드베이스)** |

---

## 15. 결론 및 권장

**권장**: 본 시나리오 C로 진행한다.

근거:
1. **webui는 frozen 상태에 가까울 가능성이 큼** (사용자가 "단순화 가능" 답변)
2. **TSX 200KB의 영구 유지보수 비용**은 6~12개월 후 누적될수록 정당화
3. **단일 바이너리, 단일 언어, 단일 저장소**의 운영 단순화는 무형의 큰 가치
4. templ + htmx 조합은 **충분히 성숙** (templ 1.x, htmx 2.x stable)
5. 단순화로 잃는 인터랙션은 **대부분 관리 UI에서 acceptable** (CRUD + 로그 tail이 핵심)

**이 시나리오를 거부할 시그널**:
- webui에 곧 **복잡한 인터랙티브 기능(실시간 차트, 인라인 편집기 등)이 추가될 예정**
- 사용자가 **LogsPage의 가상 스크롤이 필수**라고 강하게 요구
- **2주 안에 통합 완료**가 필요한 일정 압박 (시나리오 A 또는 원래 계획이 적합)

---

## 부록 A: webui 화면 → templ 페이지 Rename Map

| React | templ |
|---|---|
| `pages/LoginPage.tsx` | `pages/login.templ` |
| `pages/DashboardPage.tsx` | `pages/dashboard.templ` |
| `pages/ConfigPage.tsx` | `pages/config.templ` |
| `pages/AuthFilesPage.tsx` | `pages/authfiles.templ` |
| `pages/AuthFilesOAuthExcludedEditPage.tsx` | `pages/authfiles_oauth_excluded.templ` |
| `pages/AuthFilesOAuthModelAliasEditPage.tsx` | `pages/authfiles_oauth_model_alias.templ` |
| `pages/OAuthPage.tsx` | `pages/oauth.templ` |
| `pages/LogsPage.tsx` | `pages/logs.templ` |
| `pages/QuotaPage.tsx` | `pages/quota.templ` |
| `pages/SystemPage.tsx` | `pages/system.templ` |
| `pages/PlaceholderPage.tsx` | `pages/placeholder.templ` |
| `components/layout/...` | `pages/layout.templ` (통합) |
| `components/common/...` | `pages/components/*.templ` (필요 시) |
| `services/api.ts` | `internal/management/handler.go` (직접 처리) |
| `stores/*.ts` | **제거** (서버 측 상태) |
| `i18n/*.json` | `internal/management/i18n/*.json` |

## 부록 B: 통합 후 빌드 명령어

```bash
# 의존성
go install github.com/a-h/templ/cmd/templ@latest
npm install -g sass     # 또는 brew install sass

# 개발
make web       # SCSS → CSS
templ generate # .templ → .go
templ --watch  # 개발 중 자동 재생성
sass --watch   # 개발 중 SCSS 자동 컴파일

# 빌드
make build     # web + templ + go build
# → bin/veluga (모든 자산 임베드)

# 테스트
make test

# 릴리스
git tag v0.7.0
git push origin v0.7.0
# → GitHub Actions가 멀티 OS 매트릭스로 빌드 및 release 게시
```

## 부록 C: 참고 자료

- templ: https://templ.guide
- htmx: https://htmx.org
- Alpine.js: https://alpinejs.dev
- gorilla/sessions: https://github.com/gorilla/sessions
- golang.org/x/text/language: https://pkg.go.dev/golang.org/x/text/language
- Go 1.22 ServeMux: https://pkg.go.dev/net/http#ServeMux
