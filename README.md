# tangweb

[![version](https://img.shields.io/badge/version-v1.0.1-blue)](https://github.com/tangine/tangweb/releases)

TANGDOWN 업무에서 응답을 구성하고 클라이언트 정보를 요약하는 Go 라이브러리다. 서버나 CLI에서 호스트가 결과를 읽어 전송한다.

## 설치와 확인

Go 1.27.5 기준이다. [go.mod](go/go.mod)의 상대 경로를 유지하도록 같은 상위 폴더에서 다음 명령을 실행한다.

```sh
git clone https://github.com/tangine/tangine.git
git clone https://github.com/tangine/tangweb.git
cd tangweb/go
GOWORK=off go test ./pkg/client ./pkg/response -run '^Test(JSON|Describe)$'
```

Go에서 가져올 때는 `github.com/tangine/tangweb/go/pkg/client`처럼 패키지까지 지정한다. 다른 프로젝트에서 로컬 판본을 사용할 때는 호스트의 Go 워크스페이스에 각 저장소의 `go` 디렉터리를 등록한다. 예제 문서의 `tangstd/…`는 TANGDOWN 참조 이름이다.

## 패키지

- [response](go/pkg/response/README.md)는 JSON, 본문 없는 응답, 리다이렉트, 파일, 헤더와 쿠키를 처리한다.
- [client](go/pkg/client/README.md)의 `Describe`는 IP와 User-Agent를 바탕으로 브라우저, 운영체제, 기기 정보를 요약한다. 이 값만으로 사용자를 인증할 수 없다.
- [pagination](go/pkg/pagination/README.md)은 오프셋 방식의 `Page[T]`와 커서 방식의 `Cursor[T]` 응답 타입을 제공한다. 조회는 호출자가 담당한다.

## 사용 예

[로그아웃 응답](tangdown/webdemo/Logout.tangdown.md)은 서버의 세션 폐기를 마친 뒤 호출한다.

```markdown
1. {name: "sid"} 로 `response`.`ClearCookie` 한다
2. {loggedOut: true} 로 `response`.`JSON` 한다
```

`JSON`은 앞에서 설정한 쿠키를 유지하고 `맥락["response"]`에 본문을 기록한다. 호출 뒤에도 업무는 계속된다. Go 호스트는 `response.From(ctx)`로 결과를 읽는다. HTTP 상태가 0이면 호스트가 명세의 성공 상태 코드를 선택한다.

## 기여자

[박준우](https://github.com/park-jun-woo)가 설계와 개발을 주도하고, [OpenAI Codex](https://github.com/codex)가 구현과 문서 작성에 참여했다.

## 라이선스

[MIT](LICENSE)로 배포한다. 출처와 의존성 고지는 [NOTICE](NOTICE)에 정리했다.
