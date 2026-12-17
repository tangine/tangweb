# 서버에서 세션을 폐기한 뒤 로그아웃 응답 보내기

## tango:주제
- 이 문서는 `webdemo` 의 `Logout` 이다

## tango:참조
- `response` 는 `tangostd/response` 에서 참조한다

## tango:업무
- `LogoutResponse` 를 한다면
  1. {name: "sid"} 로 `response`.`ClearCookie` 한다
  2. {loggedOut: true} 로 `response`.`JSON` 한다
